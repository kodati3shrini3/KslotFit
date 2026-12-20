// Step G-3.3 (updated in G-3.6b): kslotfit read state
// Simple description: reads the current GPU slot and memory situation.
// Everything in this file is read-only. It never reads Kubernetes Secrets.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"bytes"         // bytes collects error text of called programs
	"context"       // context stops a called program after the timeout
	"encoding/json" // json reads kubectl output
	"errors"        // errors builds error messages
	"fmt"           // fmt builds error messages
	"os"            // os reads /proc files
	"os/exec"       // exec calls kubectl and nvidia-smi
	"regexp"        // regexp finds the replicas line and the pod id
	"strconv"       // strconv turns text into numbers
	"strings"       // strings splits text into lines and fields
	"sync/atomic"   // atomic counts the started programs from several requests at once
	"time"          // time measures the timeout
)

// GpuNode describes one cluster node that offers GPU slots
type GpuNode struct {
	Name          string // node name
	Allocatable   int    // GPU slots the node offers right now
	ReplicasLabel string // value of the nvidia.com/gpu.replicas label
	GpuCount      string // value of the nvidia.com/gpu.count label (physical GPUs)
}

// GpuPod describes one pod that asks for GPU slots
type GpuPod struct {
	Namespace string  // namespace of the pod
	Name      string  // name of the pod
	UID       string  // unique id of the pod
	Phase     string  // Running, Pending and so on
	Slots     int     // GPU slots the pod asks for
	Restarts  int     // sum of container restarts
	MemGiB    float64 // GPU memory measured for this pod (0 when unknown)
	Label     string  // the readable name the window shows (an alias or the short name); the real names above are never changed
}

// GpuProc describes one process that uses GPU memory
type GpuProc struct {
	PID    int     // process id on the host
	Name   string  // process name from nvidia-smi
	MemGiB float64 // GPU memory used by the process
	PodUID string  // id of the pod the process belongs to (empty when unknown)
}

// GpuInfo describes one physical GPU
type GpuInfo struct {
	Index       int     // number of the GPU on the machine
	Name        string  // model name
	UtilPercent float64 // compute utilization in percent (-1 when not reported)
	MemTotalGiB float64 // own memory of the GPU (0 when it shares the machine memory)
}

// State is the full picture kslotfit works with
type State struct {
	Nodes      []GpuNode // nodes with GPU slots
	Pods       []GpuPod  // pods that ask for GPU slots
	Procs      []GpuProc // processes that use GPU memory
	Gpus       []GpuInfo // physical GPUs with their compute utilization
	Replicas   int       // replicas configured in the ConfigMap
	GpuName    string    // GPU model name from nvidia-smi
	MemSource  string    // unified or gpu
	PoolGiB    float64   // total memory pool
	AvailGiB   float64   // memory available right now (unified pool only)
	SlotsInUse int       // slots held by running or pending pods
	RunningGiB float64   // GPU memory used by all GPU processes
}

// mibPerGiB converts MiB to GiB
const mibPerGiB = 1024.0

// replicasLine finds a line of the form "replicas: 2" and keeps the text before and after the number
var replicasLine = regexp.MustCompile(`(?m)^(\s*replicas:\s*)(\d+)(\s*)$`)

// podUIDInCgroup finds a pod id inside a /proc/<pid>/cgroup line
var podUIDInCgroup = regexp.MustCompile(`pod([0-9a-f]{8}[-_][0-9a-f]{4}[-_][0-9a-f]{4}[-_][0-9a-f]{4}[-_][0-9a-f]{12})`)

// runCmd is the function that really calls a program; tests replace it with a fake cluster
var runCmd = execRun

// readFile is the function that really reads a file; tests replace it for /proc/meminfo
var readFile = os.ReadFile

// run calls one program with the normal timeout from the settings
func run(cfg Config, program string, args ...string) ([]byte, error) {
	// A normal user reads the cluster with the read-only account: its kubeconfig goes in front of the kubectl arguments
	args = withViewKubeconfig(cfg, program, args)
	// Hand over to the runner with the configured timeout
	return runCmd(cfg.CommandTimeoutSeconds, program, args...)
}

// programsStarted counts every program this window really started (kubectl, nvidia-smi and so on), so the saving of a speed change can be measured
var programsStarted atomic.Int64

// execRun calls one program with a timeout in seconds and returns what it printed
func execRun(timeoutSeconds int, program string, args ...string) ([]byte, error) {
	// Count this start before it happens
	programsStarted.Add(1)
	// Create a timer that stops the program after the timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	// Release the timer when this function ends
	defer cancel()
	// Prepare the program call
	cmd := exec.CommandContext(ctx, program, args...)
	// Collect the error text of the program separately
	var stderr bytes.Buffer
	// Connect the collector to the program
	cmd.Stderr = &stderr
	// Run the program and read its normal output
	out, err := cmd.Output()
	// Report a failed call with the first line of its error text
	if err != nil {
		// Build a short, readable error
		return nil, fmt.Errorf("%s failed: %v: %s", program, err, firstLine(stderr.String()))
	}
	// Return the normal output
	return out, nil
}

// firstLine returns the first line of a text without surrounding spaces
func firstLine(s string) string {
	// Cut the text at the first line break
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	// Return that line
	return line
}

// parseNodes reads "kubectl get nodes -o json" and keeps the nodes that offer GPU slots
func parseNodes(data []byte, resource string) ([]GpuNode, error) {
	// Describe only the JSON fields that are needed
	var list struct {
		Items []struct {
			Metadata struct {
				Name   string            `json:"name"`   // node name
				Labels map[string]string `json:"labels"` // node labels
			} `json:"metadata"` // metadata block
			Status struct {
				Allocatable map[string]string `json:"allocatable"` // resources the node offers
			} `json:"status"` // status block
		} `json:"items"` // list of nodes
	}
	// Read the JSON text
	if err := json.Unmarshal(data, &list); err != nil {
		// Report unreadable output
		return nil, fmt.Errorf("cannot read node list: %w", err)
	}
	// Prepare the result list
	var nodes []GpuNode
	// Look at every node
	for _, it := range list.Items {
		// Take the GPU slot count as text
		text, ok := it.Status.Allocatable[resource]
		// Skip nodes without the GPU resource
		if !ok {
			// Go to the next node
			continue
		}
		// Turn the text into a number
		n, err := strconv.Atoi(text)
		// Report a value that is not a whole number
		if err != nil {
			// Stop with a clear error
			return nil, fmt.Errorf("node %s: GPU slot count %q is not a number", it.Metadata.Name, text)
		}
		// Add the node with its slot count and labels
		nodes = append(nodes, GpuNode{Name: it.Metadata.Name, Allocatable: n, ReplicasLabel: it.Metadata.Labels[resource+".replicas"], GpuCount: it.Metadata.Labels[resource+".count"]})
	}
	// Return the GPU nodes
	return nodes, nil
}

// parsePods reads "kubectl get pods -A -o json" and keeps the pods that ask for GPU slots
func parsePods(data []byte, resource string) ([]GpuPod, error) {
	// Describe the resource block of one container
	type res struct {
		Limits   map[string]string `json:"limits"`   // upper limits
		Requests map[string]string `json:"requests"` // requested amounts
	}
	// Describe only the JSON fields that are needed
	var list struct {
		Items []struct {
			Metadata struct {
				Namespace string `json:"namespace"` // pod namespace
				Name      string `json:"name"`      // pod name
				UID       string `json:"uid"`       // pod id
			} `json:"metadata"` // metadata block
			Spec struct {
				Containers []struct {
					Resources res `json:"resources"` // resources of one container
				} `json:"containers"` // containers of the pod
			} `json:"spec"` // spec block
			Status struct {
				Phase             string `json:"phase"` // pod phase
				ContainerStatuses []struct {
					RestartCount int `json:"restartCount"` // restarts of one container
				} `json:"containerStatuses"` // status of each container
			} `json:"status"` // status block
		} `json:"items"` // list of pods
	}
	// Read the JSON text
	if err := json.Unmarshal(data, &list); err != nil {
		// Report unreadable output
		return nil, fmt.Errorf("cannot read pod list: %w", err)
	}
	// Prepare the result list
	var pods []GpuPod
	// Look at every pod
	for _, it := range list.Items {
		// Count the GPU slots of this pod
		slots := 0
		// Look at every container of the pod
		for _, c := range it.Spec.Containers {
			// Prefer the limit and fall back to the request
			text := c.Resources.Limits[resource]
			// Use the request when no limit is set
			if text == "" {
				// Take the requested amount
				text = c.Resources.Requests[resource]
			}
			// Skip containers without GPU slots
			if text == "" {
				// Go to the next container
				continue
			}
			// Turn the text into a number
			n, err := strconv.Atoi(text)
			// Report a value that is not a whole number
			if err != nil {
				// Stop with a clear error
				return nil, fmt.Errorf("pod %s/%s: GPU slot count %q is not a number", it.Metadata.Namespace, it.Metadata.Name, text)
			}
			// Add the slots of this container
			slots += n
		}
		// Skip pods that ask for no GPU slot
		if slots == 0 {
			// Go to the next pod
			continue
		}
		// Sum the restarts of all containers
		restarts := 0
		// Look at every container status
		for _, cs := range it.Status.ContainerStatuses {
			// Add the restarts of this container
			restarts += cs.RestartCount
		}
		// Add the pod to the result
		pods = append(pods, GpuPod{Namespace: it.Metadata.Namespace, Name: it.Metadata.Name, UID: it.Metadata.UID, Phase: it.Status.Phase, Slots: slots, Restarts: restarts})
	}
	// Return the GPU pods
	return pods, nil
}

// parseConfigMapKey reads "kubectl get configmap -o json" and returns the text under one data key
func parseConfigMapKey(data []byte, key string) (string, error) {
	// Describe only the JSON field that is needed
	var cm struct {
		Data map[string]string `json:"data"` // data keys of the ConfigMap
	}
	// Read the JSON text
	if err := json.Unmarshal(data, &cm); err != nil {
		// Report unreadable output
		return "", fmt.Errorf("cannot read ConfigMap: %w", err)
	}
	// Take the text under the wanted key
	text, ok := cm.Data[key]
	// Report a missing key
	if !ok {
		// Stop with a clear error
		return "", fmt.Errorf("ConfigMap has no data key %q", key)
	}
	// Return the text
	return text, nil
}

// parseReplicas finds the single "replicas: N" line and returns N
func parseReplicas(text string) (int, error) {
	// Find all replicas lines
	found := replicasLine.FindAllStringSubmatch(text, -1)
	// Exactly one line is expected, otherwise kslotfit refuses to guess
	if len(found) != 1 {
		// Stop with a clear error
		return 0, fmt.Errorf("expected exactly 1 replicas line, found %d", len(found))
	}
	// Turn the number text into a number
	n, err := strconv.Atoi(found[0][2])
	// Report a number that is too large to read
	if err != nil {
		// Stop with a clear error
		return 0, fmt.Errorf("replicas value %q is not a number", found[0][2])
	}
	// Return the replicas value
	return n, nil
}

// parseGpuProcs reads the nvidia-smi process list (csv, no header, no units: pid, name, MiB)
func parseGpuProcs(text string) []GpuProc {
	// Prepare the result list
	var procs []GpuProc
	// Look at every line
	for _, line := range strings.Split(text, "\n") {
		// Split the line into its three fields
		f := strings.Split(line, ",")
		// Skip empty or unexpected lines
		if len(f) < 3 {
			// Go to the next line
			continue
		}
		// Read the process id from the first field
		pid, err1 := strconv.Atoi(strings.TrimSpace(f[0]))
		// Read the memory in MiB from the last field
		mib, err2 := strconv.ParseFloat(strings.TrimSpace(f[len(f)-1]), 64)
		// Skip lines whose numbers cannot be read (for example "[N/A]")
		if err1 != nil || err2 != nil {
			// Go to the next line
			continue
		}
		// Join the middle fields again in case the name contains a comma
		name := strings.TrimSpace(strings.Join(f[1:len(f)-1], ","))
		// Add the process with its memory in GiB
		procs = append(procs, GpuProc{PID: pid, Name: name, MemGiB: mib / mibPerGiB})
	}
	// Return the GPU processes
	return procs
}

// parseGpus reads the nvidia-smi GPU list (csv, no header, no units: index, name, utilization %, total MiB)
func parseGpus(text string) (gpus []GpuInfo, totalGiB float64, hasOwnMemory bool) {
	// Assume the GPUs report their own memory until one does not
	hasOwnMemory = true
	// Look at every line (one line per GPU)
	for _, line := range strings.Split(text, "\n") {
		// Split the line into its fields
		f := strings.Split(line, ",")
		// Skip empty or unexpected lines
		if len(f) < 4 {
			// Go to the next line
			continue
		}
		// Read the GPU number from the first field
		idx, err := strconv.Atoi(strings.TrimSpace(f[0]))
		// Skip lines without a GPU number
		if err != nil {
			// Go to the next line
			continue
		}
		// Join the middle fields again in case the name contains a comma
		g := GpuInfo{Index: idx, Name: strings.TrimSpace(strings.Join(f[1:len(f)-2], ",")), UtilPercent: -1}
		// Read the compute utilization; "[N/A]" keeps the value at -1
		if u, err := strconv.ParseFloat(strings.TrimSpace(f[len(f)-2]), 64); err == nil {
			// Store the utilization
			g.UtilPercent = u
		}
		// Read the total memory in MiB
		mib, err := strconv.ParseFloat(strings.TrimSpace(f[len(f)-1]), 64)
		// A GPU without its own memory figure uses the shared pool (unified memory)
		if err != nil {
			// Remember that the GPU memory is not reported
			hasOwnMemory = false
		} else {
			// Store and add the memory of this GPU in GiB
			g.MemTotalGiB = mib / mibPerGiB
			// Add it to the total
			totalGiB += g.MemTotalGiB
		}
		// Add the GPU to the list
		gpus = append(gpus, g)
	}
	// No GPU line at all also means no own memory figure
	if len(gpus) == 0 {
		// Remember that nothing was reported
		hasOwnMemory = false
	}
	// Return the GPUs, their total memory and the own-memory flag
	return gpus, totalGiB, hasOwnMemory
}

// parseMeminfo reads /proc/meminfo and returns total and available memory in GiB
func parseMeminfo(text string) (totalGiB, availGiB float64, err error) {
	// Remember which values were found
	gotTotal, gotAvail := false, false
	// Look at every line
	for _, line := range strings.Split(text, "\n") {
		// Split the line into words, for example "MemTotal:", "127000000", "kB"
		f := strings.Fields(line)
		// Skip lines that are too short
		if len(f) < 2 {
			// Go to the next line
			continue
		}
		// Read the value in kB
		kb, perr := strconv.ParseFloat(f[1], 64)
		// Skip values that cannot be read
		if perr != nil {
			// Go to the next line
			continue
		}
		// Pick the two lines that are needed
		switch f[0] {
		// Total memory of the machine
		case "MemTotal:":
			// Store it in GiB and remember that it was found
			totalGiB, gotTotal = kb/1024/1024, true
		// Memory available for new programs
		case "MemAvailable:":
			// Store it in GiB and remember that it was found
			availGiB, gotAvail = kb/1024/1024, true
		}
	}
	// Both values are required
	if !gotTotal || !gotAvail {
		// Stop with a clear error
		return 0, 0, errors.New("MemTotal or MemAvailable not found in /proc/meminfo")
	}
	// Return both values
	return totalGiB, availGiB, nil
}

// podUIDFromCgroup finds the pod id in the content of /proc/<pid>/cgroup
func podUIDFromCgroup(text string) string {
	// Search for the pod id pattern
	m := podUIDInCgroup.FindStringSubmatch(text)
	// No match means the process does not belong to a pod
	if m == nil {
		// Return an empty id
		return ""
	}
	// Kubernetes writes the id with underscores in some setups, so normalise to hyphens
	return strings.ReplaceAll(m[1], "_", "-")
}

// errNoKubernetes marks a failed kubectl call: Kubernetes is missing or not reachable (the window then runs in monitor mode)
var errNoKubernetes = errors.New("Kubernetes is not reachable")

// readNodes asks the cluster for the nodes with GPU slots
func readNodes(cfg Config) ([]GpuNode, error) {
	// Call kubectl for the node list in JSON
	out, err := run(cfg, cfg.KubectlPath, "get", "nodes", "-o", "json")
	// A failed call means that Kubernetes cannot be used right now
	if err != nil {
		// Return the error, marked so that the window can fall back to monitor mode
		return nil, fmt.Errorf("%w: %v", errNoKubernetes, err)
	}
	// Keep the nodes with GPU slots
	return parseNodes(out, cfg.ResourceName)
}

// readPods asks the cluster for the pods that ask for GPU slots
func readPods(cfg Config) ([]GpuPod, error) {
	// Call kubectl for all pods in JSON (pods only, never Secrets)
	out, err := run(cfg, cfg.KubectlPath, "get", "pods", "-A", "-o", "json")
	// Pass a failed call on
	if err != nil {
		// Return the error
		return nil, err
	}
	// Keep the pods with GPU slots
	return parsePods(out, cfg.ResourceName)
}

// readConfigMapText asks the cluster for the time-slicing text under the configured key
func readConfigMapText(cfg Config) (string, error) {
	// Call kubectl for the ConfigMap in JSON
	out, err := run(cfg, cfg.KubectlPath, "get", "configmap", cfg.ConfigMapName, "-n", cfg.Namespace, "-o", "json")
	// Pass a failed call on
	if err != nil {
		// Return the error
		return "", err
	}
	// Return the text under the configured key
	return parseConfigMapKey(out, cfg.ConfigMapKey)
}

// readMemory works out the memory pool from the GPU or from the shared pool
func readMemory(cfg Config, st *State) error {
	// Ask nvidia-smi for number, name, compute utilization and total memory of each GPU
	out, err := run(cfg, cfg.NvidiaSmiPath, "--query-gpu=index,name,utilization.gpu,memory.total", "--format=csv,noheader,nounits")
	// Pass a failed call on
	if err != nil {
		// Return the error
		return err
	}
	// Read the GPUs, their total memory and whether they report their own memory
	gpus, gpuGiB, hasOwn := parseGpus(string(out))
	// Keep the GPU list for the gauges
	st.Gpus = gpus
	// Keep the name of the first GPU for the report
	if len(gpus) > 0 {
		// Store the name
		st.GpuName = gpus[0].Name
	}
	// Read the shared memory of the machine
	mem, err := readFile("/proc/meminfo")
	// Pass a failed read on
	if err != nil {
		// Return the error
		return fmt.Errorf("cannot read /proc/meminfo: %w", err)
	}
	// Take total and available memory in GiB
	total, avail, err := parseMeminfo(string(mem))
	// Pass a failed parse on
	if err != nil {
		// Return the error
		return err
	}
	// Start from the configured memory source
	source := cfg.MemorySource
	// In auto mode use the GPU's own memory when it reports one, otherwise the shared pool
	if source == "auto" {
		// Choose by what the GPU reports
		if hasOwn {
			// The GPU has its own memory
			source = "gpu"
		} else {
			// The GPU shares the machine memory (for example DGX Spark)
			source = "unified"
		}
	}
	// A forced gpu source needs a GPU memory figure
	if source == "gpu" && !hasOwn {
		// Stop with a clear error
		return errors.New("memorySource is gpu but nvidia-smi reports no GPU memory total")
	}
	// Store the chosen source
	st.MemSource = source
	// Fill the pool from the chosen source
	if source == "gpu" {
		// Use the summed GPU memory
		st.PoolGiB = gpuGiB
	} else {
		// Use the shared machine memory
		st.PoolGiB, st.AvailGiB = total, avail
	}
	// Memory was read successfully
	return nil
}

// readProcs asks nvidia-smi for the GPU processes and links each to its pod
func readProcs(cfg Config) ([]GpuProc, error) {
	// Ask nvidia-smi for process id, name and memory of each GPU process
	out, err := run(cfg, cfg.NvidiaSmiPath, "--query-compute-apps=pid,process_name,used_memory", "--format=csv,noheader,nounits")
	// Pass a failed call on
	if err != nil {
		// Return the error
		return nil, err
	}
	// Read the process lines
	procs := parseGpuProcs(string(out))
	// Link every process to its pod
	for i := range procs {
		// Read the cgroup file of the process (it names the pod)
		cg, err := readFile(fmt.Sprintf("/proc/%d/cgroup", procs[i].PID))
		// A process that ended meanwhile is simply left without a pod
		if err != nil {
			// Go to the next process
			continue
		}
		// Store the pod id found in the cgroup text
		procs[i].PodUID = podUIDFromCgroup(string(cg))
	}
	// Return the GPU processes
	return procs, nil
}

// summarise fills the totals of a state from its lists
func summarise(st *State) {
	// Start the totals at zero
	st.SlotsInUse, st.RunningGiB = 0, 0
	// Reset the memory of every pod
	for i := range st.Pods {
		// Clear the measured memory
		st.Pods[i].MemGiB = 0
	}
	// Look at every GPU process
	for _, p := range st.Procs {
		// Add its memory to the total
		st.RunningGiB += p.MemGiB
		// Find the pod of this process
		for i := range st.Pods {
			// Compare the pod ids
			if p.PodUID != "" && st.Pods[i].UID == p.PodUID {
				// Add the memory to that pod
				st.Pods[i].MemGiB += p.MemGiB
			}
		}
	}
	// Look at every GPU pod
	for _, p := range st.Pods {
		// Only running and pending pods hold a slot
		if p.Phase == "Running" || p.Phase == "Pending" {
			// Add the slots of this pod
			st.SlotsInUse += p.Slots
		}
	}
}

// readMonitor reads only what needs no Kubernetes: the GPUs with their compute, the memory pool and the GPU processes
func readMonitor(cfg Config) (State, error) {
	// Prepare an empty state
	var st State
	// The GPU list and the memory pool are the minimum for monitoring
	if err := readMemory(cfg, &st); err != nil {
		// Without them there is nothing to show
		return st, err
	}
	// The GPU processes are a bonus: a failure only leaves the list empty
	st.Procs, _ = readProcs(cfg)
	// Add up the GPU memory of all processes
	for _, p := range st.Procs {
		// One process after the other
		st.RunningGiB += p.MemGiB
	}
	// Return what could be read
	return st, nil
}

// readState reads the full picture: nodes, pods, ConfigMap, memory and GPU processes
func readState(cfg Config) (State, error) {
	// Prepare an empty state
	var st State
	// Prepare one error variable for all steps
	var err error
	// Read the nodes with GPU slots
	if st.Nodes, err = readNodes(cfg); err != nil {
		// Stop at the first problem
		return st, err
	}
	// Read the pods that ask for GPU slots
	if st.Pods, err = readPods(cfg); err != nil {
		// Stop at the first problem
		return st, err
	}
	// Read the time-slicing text of the ConfigMap
	text, err := readConfigMapText(cfg)
	// Stop at the first problem
	if err != nil {
		// Return the error
		return st, err
	}
	// Find the replicas value in the text
	if st.Replicas, err = parseReplicas(text); err != nil {
		// Stop at the first problem
		return st, err
	}
	// Read the memory pool
	if err = readMemory(cfg, &st); err != nil {
		// Stop at the first problem
		return st, err
	}
	// Read the GPU processes
	if st.Procs, err = readProcs(cfg); err != nil {
		// Stop at the first problem
		return st, err
	}
	// Fill the totals
	summarise(&st)
	// Give every pod its readable name
	labelPods(cfg, &st)
	// Return the full picture
	return st, nil
}
