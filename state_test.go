// Step G-3.3 (updated in G-3.6b): unit tests for the kslotfit read-state parsers
// Simple description: proves with sample text that kslotfit reads kubectl,
// nvidia-smi and /proc output correctly, without touching a live system.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"math"    // math compares decimal numbers with a small tolerance
	"testing" // testing is the Go unit test framework
)

// near tells whether two decimal numbers are practically equal
func near(a, b float64) bool {
	// Allow a tiny rounding difference
	return math.Abs(a-b) < 0.01
}

// TestParseNodes checks that only GPU nodes are kept and labels are read
func TestParseNodes(t *testing.T) {
	// Sample of two nodes: one with GPU slots and one without
	data := []byte(`{"items":[{"metadata":{"name":"spark-5f81","labels":{"nvidia.com/gpu.replicas":"2","nvidia.com/gpu.count":"1"}},"status":{"allocatable":{"cpu":"20","nvidia.com/gpu":"2"}}},{"metadata":{"name":"plain"},"status":{"allocatable":{"cpu":"4"}}}]}`)
	// Read the sample
	nodes, err := parseNodes(data, "nvidia.com/gpu")
	// Exactly the GPU node must come back with its values
	if err != nil || len(nodes) != 1 || nodes[0].Allocatable != 2 || nodes[0].ReplicasLabel != "2" || nodes[0].GpuCount != "1" {
		// Report the wrong result
		t.Fatalf("unexpected: %+v %v", nodes, err)
	}
}

// TestParsePods checks slot counting, restart counting and skipping of non-GPU pods
func TestParsePods(t *testing.T) {
	// Sample of two pods: one model pod with a GPU slot and one pod without GPU
	data := []byte(`{"items":[{"metadata":{"namespace":"m","name":"vllm","uid":"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"},"spec":{"containers":[{"resources":{"limits":{"nvidia.com/gpu":"1"}}}]},"status":{"phase":"Running","containerStatuses":[{"restartCount":1}]}},{"metadata":{"namespace":"x","name":"web","uid":"u2"},"spec":{"containers":[{"resources":{}}]},"status":{"phase":"Running"}}]}`)
	// Read the sample
	pods, err := parsePods(data, "nvidia.com/gpu")
	// Exactly the GPU pod must come back with 1 slot and 1 restart
	if err != nil || len(pods) != 1 || pods[0].Slots != 1 || pods[0].Restarts != 1 || pods[0].Name != "vllm" {
		// Report the wrong result
		t.Fatalf("unexpected: %+v %v", pods, err)
	}
}

// sampleSlicing is the time-slicing text found on the DGX
const sampleSlicing = "version: v1\nflags:\n  migStrategy: none\nsharing:\n  timeSlicing:\n    renameByDefault: false\n    failRequestsGreaterThanOne: false\n    resources:\n      - name: nvidia.com/gpu\n        replicas: 2\n"

// TestParseReplicas checks the single replicas line and the refusal of two lines
func TestParseReplicas(t *testing.T) {
	// Read the DGX sample
	n, err := parseReplicas(sampleSlicing)
	// The value must be 2
	if err != nil || n != 2 {
		// Report the wrong result
		t.Fatalf("unexpected: %d %v", n, err)
	}
	// Two replicas lines must be refused because kslotfit never guesses
	if _, err := parseReplicas(sampleSlicing + "        replicas: 4\n"); err == nil {
		// Report the missing refusal
		t.Fatal("two replicas lines should be refused")
	}
}

// TestParseConfigMapKey checks reading one data key and the error for a missing key
func TestParseConfigMapKey(t *testing.T) {
	// Sample ConfigMap with the key "any"
	data := []byte(`{"data":{"any":"replicas: 2\n"}}`)
	// Read the existing key
	text, err := parseConfigMapKey(data, "any")
	// The text must come back unchanged
	if err != nil || text != "replicas: 2\n" {
		// Report the wrong result
		t.Fatalf("unexpected: %q %v", text, err)
	}
	// A missing key must give an error
	if _, err := parseConfigMapKey(data, "other"); err == nil {
		// Report the missing error
		t.Fatal("missing key should be an error")
	}
}

// TestParseGpuProcs checks the nvidia-smi process list as seen on the DGX
func TestParseGpuProcs(t *testing.T) {
	// Sample with one model process and one unreadable line
	procs := parseGpuProcs("89892, VLLM::EngineCore, 34987\n123, other, [N/A]\n")
	// Exactly the readable process must come back with about 34.17 GiB
	if len(procs) != 1 || procs[0].PID != 89892 || procs[0].Name != "VLLM::EngineCore" || !near(procs[0].MemGiB, 34.17) {
		// Report the wrong result
		t.Fatalf("unexpected: %+v", procs)
	}
}

// TestParseGpus checks unified memory (no own figure) and a normal GPU
func TestParseGpus(t *testing.T) {
	// A unified-memory GPU reports its utilization but no own total
	gpus, _, own := parseGpus("0, NVIDIA GB10, 6, [N/A]\n")
	// One GPU with 6 percent utilization and no own memory figure
	if len(gpus) != 1 || own || gpus[0].Name != "NVIDIA GB10" || gpus[0].UtilPercent != 6 {
		// Report the wrong result
		t.Fatalf("unexpected: %+v %v", gpus, own)
	}
	// Two normal GPUs report their totals in MiB; one hides its utilization
	gpus, gib, own := parseGpus("0, NVIDIA RTX A6000, 55, 49140\n1, NVIDIA RTX A6000, [N/A], 49140\n")
	// Two GPUs, about 96 GiB together, and the hidden utilization is -1
	if len(gpus) != 2 || !own || !near(gib, 95.98) || gpus[1].UtilPercent != -1 || gpus[1].Index != 1 {
		// Report the wrong result
		t.Fatalf("unexpected: %+v %.2f %v", gpus, gib, own)
	}
}

// TestParseMeminfo checks reading total and available memory
func TestParseMeminfo(t *testing.T) {
	// Sample with 121.7 GiB total and 65 GiB available, in kB
	total, avail, err := parseMeminfo("MemTotal:       127611699 kB\nMemFree:  1 kB\nMemAvailable:   68157440 kB\n")
	// Both values must be converted to GiB
	if err != nil || !near(total, 121.7) || !near(avail, 65.0) {
		// Report the wrong result
		t.Fatalf("unexpected: %.2f %.2f %v", total, avail, err)
	}
}

// TestPodUIDFromCgroup checks both ways Kubernetes writes the pod id
func TestPodUIDFromCgroup(t *testing.T) {
	// The systemd style uses underscores
	a := podUIDFromCgroup("0::/kubepods.slice/kubepods-burstable.slice/kubepods-burstable-podaaaaaaaa_bbbb_cccc_dddd_eeeeeeeeeeee.slice/cri-containerd-123.scope")
	// The cgroupfs style uses hyphens
	b := podUIDFromCgroup("0::/kubepods/burstable/podaaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/123")
	// Both must give the same id and a host process must give none
	if a != "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee" || b != a || podUIDFromCgroup("0::/user.slice") != "" {
		// Report the wrong result
		t.Fatalf("unexpected: %q %q", a, b)
	}
}

// TestSummarise checks slot and memory totals and the memory per pod
func TestSummarise(t *testing.T) {
	// One running model pod, one finished pod and one process that belongs to the model pod
	st := State{
		Pods:  []GpuPod{{UID: "u1", Phase: "Running", Slots: 1}, {UID: "u2", Phase: "Succeeded", Slots: 1}}, // two pods
		Procs: []GpuProc{{PID: 1, MemGiB: 34.2, PodUID: "u1"}},                                              // one GPU process
	}
	// Fill the totals
	summarise(&st)
	// Only the running pod holds a slot and it owns the 34.2 GiB
	if st.SlotsInUse != 1 || !near(st.RunningGiB, 34.2) || !near(st.Pods[0].MemGiB, 34.2) {
		// Report the wrong result
		t.Fatalf("unexpected: %+v", st)
	}
}
