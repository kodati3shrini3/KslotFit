// Step G-11.1: Load vLLM / Unload vLLM (port of the Start/Stop vLLM scripts of sparkToolset)
// Simple description: lists the installed vLLM models, reads each model's memory setting,
// and starts (1 pod) or stops (0 pods) a model with the same kubectl calls, the same waits
// and the same lock file as the Start vLLM and Stop vLLM icons, so the two never clash.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"encoding/json" // json reads the Deployment list
	"fmt"           // fmt builds texts
	"io"            // io reads the metrics answer
	"math"          // math rounds the number of wait rounds
	"net/http"      // http reads the model's metrics
	"os"            // os opens the lock file
	"path/filepath" // filepath builds the lock path
	"regexp"        // regexp finds the memory setting in the model's command
	"sort"          // sort orders the models by name
	"strconv"       // strconv reads numbers
	"strings"       // strings cuts and joins texts
	"sync"          // sync protects the job log
	"syscall"       // syscall takes the file lock (flock, like the scripts)
	"time"          // time stamps the log and spaces the checks
	"unicode"       // unicode tells which characters can be shown
)

// modelStartPoll and modelStopPoll are the seconds between two checks (5 and 3 in the scripts); tests shorten them
var (
	modelStartPoll = 5 * time.Second // pause between two checks while a model loads
	modelStopPoll  = 3 * time.Second // pause between two checks while a model stops
)

// httpGetText reads a web address and returns its text; tests replace it
var httpGetText = func(url string) (string, error) {
	// A short timeout, like curl -m 3 in the scripts
	c := http.Client{Timeout: 3 * time.Second}
	// Ask for the page
	resp, err := c.Get(url)
	// A failed call is an error
	if err != nil {
		// Report it
		return "", err
	}
	// Close the answer at the end
	defer resp.Body.Close()
	// Read at most 4 MiB
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	// Return the text
	return string(b), err
}

// memSettingRe finds the memory setting in the text of a model's command (same pattern as model_mem in vllmCommon.sh)
var memSettingRe = regexp.MustCompile(`(?i)gpu[-_]memory[-_]utilization[= ]+"?([0-9.]+)`)

// Model is one installed vLLM model server
type Model struct {
	Name       string  `json:"name"`       // the namespace, which is the model name
	Deployment string  `json:"deployment"` // name of its Deployment
	Instance   string  `json:"instance"`   // value of its instance label (finds its pods)
	Wanted     int     `json:"wanted"`     // pods that are wanted now
	Ready      int     `json:"ready"`      // pods that are ready now
	State      string  `json:"state"`      // running, starting, stopping (unloading, not gone yet) or stopped
	Setting    float64 `json:"setting"`    // memory setting (a share of the pool); 0 when it cannot be read
	NeedGiB    float64 `json:"needGiB"`    // setting times the pool; 0 when unknown
	CanLoad    bool    `json:"canLoad"`    // true when a load would pass every check right now (the window greys the Load buttons when false)
	WhyNot     string  `json:"whyNot"`     // plain words for the user when CanLoad is false (empty otherwise)
	CanForce   bool    `json:"canForce"`   // true when only the green limit refuses the load and the ceiling still holds: the window may offer Force load
	ForceNote  string  `json:"forceNote"`  // plain words with the numbers of a forced load (empty when CanForce is false)
	Label      string  `json:"label"`      // the readable name the window shows (an alias or the name); the name stays the key for every action
}

// unloadHold remembers the models whose unload job still waits for the pod and the GPU memory to be gone
var unloadHold = struct {
	mu    sync.Mutex      // protects the set
	names map[string]bool // model names that are held
}{names: map[string]bool{}}

// setUnloadHold marks a model as still unloading (on) or as done (off)
func setUnloadHold(name string, on bool) {
	// Protect the set
	unloadHold.mu.Lock()
	// Release at the end
	defer unloadHold.mu.Unlock()
	// Mark or clear
	if on {
		// Still unloading
		unloadHold.names[name] = true
	} else {
		// Done
		delete(unloadHold.names, name)
	}
}

// isUnloadHeld tells whether an unload job of this model still waits
func isUnloadHeld(name string) bool {
	// Protect the set
	unloadHold.mu.Lock()
	// Release at the end
	defer unloadHold.mu.Unlock()
	// Is it in the set
	return unloadHold.names[name]
}

// podsOfModel lists the GPU pods that belong to a model: its namespace, and a pod name that starts with the Deployment name
func podsOfModel(st State, m Model) []GpuPod {
	// The pods to hand back
	var out []GpuPod
	// Look at every GPU pod
	for _, p := range st.Pods {
		// Same namespace as the model
		if p.Namespace != m.Name {
			// Next pod
			continue
		}
		// A pod of the Deployment has the Deployment name in front (an unknown Deployment matches the whole namespace)
		if m.Deployment == "" || strings.HasPrefix(p.Name, m.Deployment+"-") {
			// Keep it
			out = append(out, p)
		}
	}
	// The list
	return out
}

// applyStopping turns a model whose pods are wanted at 0 into "stopping" while a pod of it still exists or its unload job still waits
func applyStopping(ms []Model, st State) {
	// Look at every model
	for i := range ms {
		// Only a model that is stopped on paper can still be unloading
		if ms[i].State != "stopped" {
			// Next model
			continue
		}
		// A job of ours still waits for it
		busy := isUnloadHeld(ms[i].Name)
		// A pod that is not gone yet (a closing pod still has the phase Running)
		for _, p := range podsOfModel(st, ms[i]) {
			// Running or waiting pods count
			if p.Phase == "Running" || p.Phase == "Pending" {
				// Still there
				busy = true
			}
		}
		// Say so
		if busy {
			// Unloading is not finished
			ms[i].State = "stopping"
		}
	}
}

// listModelsNow reads the models and marks the ones that are still unloading (needs the live state)
func listModelsNow(cfg Config, st State) ([]Model, error) {
	// Read the models
	ms, err := listModels(cfg, st.PoolGiB)
	// A failed list is an error
	if err != nil {
		// Report it
		return nil, err
	}
	// Mark the ones that are still unloading
	applyStopping(ms, st)
	// Give every model its readable name
	labelModels(cfg, ms)
	// Hand them back
	return ms, nil
}

// modelState turns wanted and ready pods into a word (same as model_state in the scripts)
func modelState(wanted, ready int) string {
	// At least one pod is wanted
	if wanted >= 1 {
		// A ready pod means running
		if ready >= 1 {
			// Running
			return "running"
		}
		// Still loading
		return "starting"
	}
	// No pod wanted
	return "stopped"
}

// parseModelSetting finds the memory setting in a command and its arguments (0 when there is none)
func parseModelSetting(words []string) float64 {
	// Join the command and its arguments into one text
	m := memSettingRe.FindStringSubmatch(strings.Join(words, " "))
	// No setting found
	if m == nil {
		// Unknown
		return 0
	}
	// Read the number
	v, err := strconv.ParseFloat(strings.TrimRight(m[1], "."), 64)
	// A broken number counts as unknown
	if err != nil || v <= 0 || v > 1 {
		// Unknown
		return 0
	}
	// The setting
	return v
}

// listModels reads the installed models with one kubectl call (same labels as list_models in the scripts)
func listModels(cfg Config, poolGiB float64) ([]Model, error) {
	// Read all Deployments that carry the model labels
	out, err := run(cfg, cfg.KubectlPath, "get", "deployment", "-A", "-l", cfg.VllmSelector, "-o", "json")
	// A failed call is an error
	if err != nil {
		// Report it
		return nil, err
	}
	// Describe only the JSON fields that are needed
	var list struct {
		Items []struct {
			Metadata struct {
				Namespace string            `json:"namespace"` // the model name
				Name      string            `json:"name"`      // Deployment name
				Labels    map[string]string `json:"labels"`    // labels
			} `json:"metadata"`
			Spec struct {
				Replicas *int `json:"replicas"` // pods wanted (missing means 1)
				Template struct {
					Spec struct {
						Containers []struct {
							Command []string `json:"command"` // command of the container
							Args    []string `json:"args"`    // arguments of the container
						} `json:"containers"`
					} `json:"spec"`
				} `json:"template"`
			} `json:"spec"`
			Status struct {
				ReadyReplicas int `json:"readyReplicas"` // pods ready
			} `json:"status"`
		} `json:"items"`
	}
	// Read the JSON
	if err := json.Unmarshal(out, &list); err != nil {
		// Report it
		return nil, fmt.Errorf("model list not understood: %v", err)
	}
	// The result
	models := []Model{}
	// One model per Deployment
	for _, it := range list.Items {
		// Pods wanted: a missing value means 1
		wanted := 1
		// A given value replaces it
		if it.Spec.Replicas != nil {
			// Take it
			wanted = *it.Spec.Replicas
		}
		// The model
		m := Model{Name: it.Metadata.Namespace, Deployment: it.Metadata.Name, Instance: it.Metadata.Labels["app.kubernetes.io/instance"], Wanted: wanted, Ready: it.Status.ReadyReplicas}
		// Its state
		m.State = modelState(m.Wanted, m.Ready)
		// The memory setting from the first container
		if len(it.Spec.Template.Spec.Containers) > 0 {
			// Read it
			c := it.Spec.Template.Spec.Containers[0]
			// Parse command and arguments together
			m.Setting = parseModelSetting(append(append([]string{}, c.Command...), c.Args...))
		}
		// The memory it needs: setting times the pool
		if m.Setting > 0 && poolGiB > 0 {
			// Calculate
			m.NeedGiB = m.Setting * poolGiB
		}
		// Keep it
		models = append(models, m)
	}
	// Order by name so the page does not jump
	sort.Slice(models, func(i, j int) bool { return models[i].Name < models[j].Name })
	// Hand them back
	return models, nil
}

// vllmLockPath finds the lock file of the Start/Stop vLLM icons
func vllmLockPath(cfg Config) string {
	// A path in the settings wins
	if cfg.VllmLockFile != "" {
		// Use it
		return cfg.VllmLockFile
	}
	// When started with sudo, the icons run as the user who ran sudo
	if uid := os.Getenv("SUDO_UID"); uid != "" {
		// That user's runtime folder
		dir := "/run/user/" + uid
		// Use it when it exists
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			// Same file name as LOCK in vllmCommon.sh
			return filepath.Join(dir, "vllm-action.lock")
		}
	}
	// Otherwise the runtime folder of this process
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		// Use it
		return filepath.Join(dir, "vllm-action.lock")
	}
	// The scripts' own fallback
	return "/tmp/vllm-action.lock"
}

// vllmLock is the lock that all vLLM icons share; only one action runs at a time
type vllmLock struct {
	f      *os.File // the open lock file (the lock lives as long as it is open)
	action string   // action name written into the file
	start  int64    // start time (epoch seconds) written into the file
}

// lockText reads "action|start|model" from the lock file and describes it in words
func lockText(path string) string {
	// Read the file
	b, _ := os.ReadFile(path)
	// Split the three parts
	p := strings.Split(strings.TrimSpace(string(b)), "|")
	// Nothing readable
	if len(p) == 0 || p[0] == "" {
		// A neutral text
		return "another vLLM action"
	}
	// Start with the action name
	t := p[0]
	// Add the start time when it is a number
	if len(p) > 1 {
		// Read the epoch
		if e, err := strconv.ParseInt(p[1], 10, 64); err == nil {
			// Show the clock time
			t += " (started " + time.Unix(e, 0).Format("15:04:05") + ")"
		}
	}
	// Add the model when known
	if len(p) > 2 && p[2] != "" {
		// Show it
		t += " for " + p[2]
	}
	// Done
	return t
}

// takeVllmLock takes the shared lock without waiting; busy is the description of the holder when it is taken
func takeVllmLock(path, action string) (*vllmLock, string, error) {
	// Open for appending, like exec 9>>$LOCK in the scripts (appending does not wipe the holder's text)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND|syscall.O_NOFOLLOW, 0o666)
	// A file that cannot be opened is an error
	if err != nil {
		// A symbolic link in place of the lock file is refused: root would change the rights of whatever it points to
		if isLinkError(err) {
			// Say what to do
			return nil, "", fmt.Errorf("the lock file %s is a symbolic link, which KslotFit does not follow: remove the link and try again", path)
		}
		// Report it
		return nil, "", err
	}
	// The icons run as the user, so the file must be usable by that user too
	_ = f.Chmod(0o666)
	// When running as root for the user who ran sudo, give the file to that user
	if os.Geteuid() == 0 {
		// Read the user and group ids
		u, e1 := strconv.Atoi(os.Getenv("SUDO_UID"))
		g, e2 := strconv.Atoi(os.Getenv("SUDO_GID"))
		// Only when both are numbers
		if e1 == nil && e2 == nil {
			// Change the owner (a failure is harmless)
			_ = f.Chown(u, g)
		}
	}
	// Try to take the lock at once (LOCK_NB = do not wait)
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		// Close the file
		f.Close()
		// Someone else holds it
		return nil, lockText(path), nil
	}
	// Record the action name and the start time, like take_lock does
	l := &vllmLock{f: f, action: action, start: time.Now().Unix()}
	// Wipe the old text
	_ = f.Truncate(0)
	// Write the new text
	_, _ = f.WriteString(fmt.Sprintf("%s|%d|", l.action, l.start))
	// The lock is ours
	return l, "", nil
}

// setModel writes the model into the lock file, so a second click of an icon can show that model's live status
func (l *vllmLock) setModel(name string) {
	// Wipe the text
	_ = l.f.Truncate(0)
	// Write action, start and model
	_, _ = l.f.WriteString(fmt.Sprintf("%s|%d|%s", l.action, l.start, name))
}

// release lets the lock go
func (l *vllmLock) release() {
	// Unlock
	_ = syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	// Close the file
	l.f.Close()
}

// lockHolder tells who holds the lock now (empty when it is free); it takes and drops the lock to find out
func lockHolder(path string) string {
	// Try to take it
	l, busy, err := takeVllmLock(path, "check")
	// A file that cannot be opened is not a holder
	if err != nil {
		// Nobody known
		return ""
	}
	// Someone holds it
	if l == nil {
		// Say who
		return busy
	}
	// Free again: give it back and clear our text
	_ = l.f.Truncate(0)
	// Release
	l.release()
	// Nobody
	return ""
}

// scaleModel asks Kubernetes for n pods of a model (same call as the scripts)
func scaleModel(cfg Config, m Model, n int) error {
	// kubectl scale deployment/NAME -n NAMESPACE --replicas=N
	_, err := run(cfg, cfg.KubectlPath, "scale", "deployment/"+m.Deployment, "-n", m.Name, "--replicas="+strconv.Itoa(n))
	// Hand back the result
	return err
}

// readyCount reads how many pods of a model are ready (0 when none or unreadable)
func readyCount(cfg Config, m Model) int {
	// Ask for the ready number only
	out, err := run(cfg, cfg.KubectlPath, "get", "deployment/"+m.Deployment, "-n", m.Name, "-o", "jsonpath={.status.readyReplicas}")
	// A failed call counts as 0
	if err != nil {
		// Not ready
		return 0
	}
	// An empty answer means 0
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	// The number
	return n
}

// podsLeft counts the pods of a model that still exist, including closing ones (-1 when unreadable)
func podsLeft(cfg Config, m Model) int {
	// Pods of this model by its instance label
	out, err := run(cfg, cfg.KubectlPath, "get", "pods", "-n", m.Name, "-l", "app.kubernetes.io/instance="+m.Instance, "--no-headers")
	// A failed call is unknown
	if err != nil {
		// Unknown
		return -1
	}
	// Count the non-empty lines
	n := 0
	// Look at every line
	for _, l := range strings.Split(string(out), "\n") {
		// Count it
		if strings.TrimSpace(l) != "" {
			// One pod
			n++
		}
	}
	// The count
	return n
}

// colourCodeRe finds the codes that programs write for a terminal: colours and cursor moves, window titles, and single two-character codes
var colourCodeRe = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[ -/]*[0-~]`)

// cleanLogLine makes one line of a model log readable in the window: no terminal codes, no invisible characters, at most max characters
func cleanLogLine(s string, max int) string {
	// Take the terminal codes out first, while they are still complete
	s = colourCodeRe.ReplaceAllString(s, "")
	// A progress bar writes over itself with carriage returns: only its newest state counts
	s = strings.TrimSpace(s)
	// The start of the newest state
	if i := strings.LastIndex(s, "\r"); i >= 0 {
		// Keep what comes after it
		s = s[i+1:]
	}
	// Go through the characters
	s = strings.Map(func(r rune) rune {
		// A tab or another kind of space becomes a plain space
		if unicode.IsSpace(r) {
			// Plain space
			return ' '
		}
		// Invisible characters and broken bytes are left out
		if !unicode.IsPrint(r) || r == unicode.ReplacementChar {
			// Leave out
			return -1
		}
		// Everything else stays
		return r
	}, s)
	// Cut by characters, so that a letter like ü is never cut in half
	c := []rune(strings.TrimSpace(s))
	// Too long
	if len(c) > max {
		// Shorten
		c = c[:max]
	}
	// The readable line
	return string(c)
}

// newestPodLine describes the newest pod of a model and its last log line (like the status line in start_model_wait)
func newestPodLine(cfg Config, m Model) string {
	// Pods of this model, oldest first
	out, err := run(cfg, cfg.KubectlPath, "get", "pods", "-n", m.Name, "-l", "app.kubernetes.io/instance="+m.Instance, "--sort-by=.metadata.creationTimestamp", "--no-headers")
	// Nothing readable
	if err != nil {
		// No information
		return "pod=?"
	}
	// The last non-empty line is the newest pod
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	// Its columns: name, ready, status
	f := strings.Fields(lines[len(lines)-1])
	// No pod yet
	if len(f) < 3 {
		// Say so
		return "pod=none yet"
	}
	// State of the pod
	s := "pod=" + f[1] + " " + f[2]
	// Its last log line, cut short
	if lg, err := run(cfg, cfg.KubectlPath, "logs", f[0], "-n", m.Name, "--tail=1"); err == nil {
		// One readable line without colour codes, at most 90 characters
		l := cleanLogLine(string(lg), 90)
		// Add it
		if l != "" {
			// Show it
			s += "  " + l
		}
	}
	// The line
	return s
}

// zeroCount tells whether a metric value means "none": vLLM prints idle counts as 0.0, the scripts as 0
func zeroCount(v string) bool {
	// Read the number
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	// Anything that is not a number is not "none"
	return err == nil && f == 0
}

// requestCounts reads the running and waiting requests of a model from its metrics ("unknown" when unreadable)
func requestCounts(cfg Config, m Model) (string, string) {
	// The cluster address of the model's service
	out, err := run(cfg, cfg.KubectlPath, "get", "service", "-n", m.Name, "-l", cfg.VllmSelector, "-o", "jsonpath={.items[0].spec.clusterIP}")
	// No address: unknown
	if err != nil || strings.TrimSpace(string(out)) == "" {
		// Unknown
		return "unknown", "unknown"
	}
	// Read the metrics
	txt, err := httpGetText("http://" + strings.TrimSpace(string(out)) + "/metrics")
	// Unreadable: unknown
	if err != nil {
		// Unknown
		return "unknown", "unknown"
	}
	// Start unknown
	running, waiting := "unknown", "unknown"
	// Look at every line
	for _, l := range strings.Split(txt, "\n") {
		// The last word is the value
		f := strings.Fields(l)
		// Skip lines without a value
		if len(f) < 2 {
			// Next
			continue
		}
		// The two numbers the scripts read
		switch {
		// Requests being answered
		case strings.HasPrefix(l, "vllm:num_requests_running"):
			// Take the value
			running = f[len(f)-1]
		// Requests waiting
		case strings.HasPrefix(l, "vllm:num_requests_waiting"):
			// Take the value
			waiting = f[len(f)-1]
		}
	}
	// The counts
	return running, waiting
}

// ModelCheck is one line of the checks shown before a load or an unload
type ModelCheck struct {
	Name   string `json:"name"`   // what is checked
	Detail string `json:"detail"` // the numbers
	Status string `json:"status"` // ok, warn, fail or info
}

// bestSlice finds the smallest free slice that holds a model (false when none)
func bestSlice(plan []PlanRow, need float64) (PlanRow, bool) {
	// The best row so far
	var best PlanRow
	// Whether there is one
	found := false
	// Nothing to compare without a need
	if need <= 0 {
		// Unknown
		return best, false
	}
	// Look at the planned rows that fit and at the remainder
	for _, r := range plan {
		// Running rows are taken already
		if r.Kind == "running" || !r.Fits || r.PlannedGiB < need {
			// Next
			continue
		}
		// Keep the smallest one (the first of equal sizes)
		if !found || r.PlannedGiB < best.PlannedGiB {
			// A better slice
			best, found = r, true
		}
	}
	// The slice
	return best, found
}

// bestBox returns the size of the smallest free planned box that holds a model (0 when none)
func bestBox(plan []PlanRow, need float64) float64 {
	// Same search, only the size is wanted
	r, _ := bestSlice(plan, need)
	// The size
	return r.PlannedGiB
}

// sliceLabel is the name of a slice for the user: "Slot 2 (the rest)"
func sliceLabel(r PlanRow) string {
	// The number
	label := fmt.Sprintf("Slot %d", r.Slice)
	// The rest is the last split
	if r.Kind == "remainder" || r.Rest {
		// Say so
		label += " (the rest)"
	}
	// The name
	return label
}

// checkLoad runs the checks before a load; allowed is false when one of them fails
func checkLoad(cfg Config, st State, b BudgetResult, m Model, holder string) ([]ModelCheck, bool) {
	// The checks
	cs := []ModelCheck{}
	// Add one check
	add := func(name, detail, status string) { cs = append(cs, ModelCheck{name, detail, status}) }
	// 1. The model must be stopped
	if m.State != "stopped" {
		// Still unloading: say so in plain words
		if m.State == "stopping" {
			// The pod or its memory is not gone yet
			add("Model is stopped", "it is still unloading: its pod or its GPU memory is not gone yet", "fail")
		} else {
			// Already on
			add("Model is stopped", "it is "+m.State+" already", "fail")
		}
	} else {
		// Fine
		add("Model is stopped", "yes", "ok")
	}
	// 2. Its memory setting
	if m.NeedGiB > 0 {
		// Known
		add("Memory the model needs", fmt.Sprintf("setting %.2f x pool %.1f GiB = about %.1f GiB", m.Setting, st.PoolGiB, m.NeedGiB), "ok")
	} else {
		// Unknown: the scripts also only warn
		add("Memory the model needs", "unknown: its memory setting cannot be read", "warn")
	}
	// 3. Free memory covers the need plus the margin
	if m.NeedGiB > 0 {
		// Memory asked from the free memory
		need := m.NeedGiB + cfg.MarginGiB
		// Compare
		if need <= b.FreeGiB+1e-9 {
			// Fits
			add(fmt.Sprintf("Free memory covers it (+%.1f GiB margin)", cfg.MarginGiB), fmt.Sprintf("%.1f GiB free, %.1f GiB left after", b.FreeGiB, b.FreeGiB-need), "ok")
		} else {
			// Does not fit
			add(fmt.Sprintf("Free memory covers it (+%.1f GiB margin)", cfg.MarginGiB), fmt.Sprintf("needs %.1f GiB, only %.1f GiB free", need, b.FreeGiB), "fail")
		}
		// 4. Zone after loading
		after := 0.0
		// Share of the pool in use after the load
		if st.PoolGiB > 0 {
			// Calculate
			after = 100 * (b.UsedGiB + m.NeedGiB) / st.PoolGiB
		}
		// Compare with the green limit
		if after <= cfg.GreenPercent {
			// Green
			add("Memory zone after loading", fmt.Sprintf("%.0f%% -> %.0f%% (green up to %.0f%%)", b.UsedPercent, after, cfg.GreenPercent), "ok")
		} else {
			// Not green
			add("Memory zone after loading", fmt.Sprintf("%.0f%% -> %.0f%% (green up to %.0f%%)", b.UsedPercent, after, cfg.GreenPercent), "fail")
		}
	}
	// 5. A free slot
	if st.SlotsInUse < st.Replicas {
		// Free slot
		add("A free slot exists", fmt.Sprintf("%d of %d slots in use", st.SlotsInUse, st.Replicas), "ok")
	} else {
		// No free slot: the pod would stay Pending
		add("A free slot exists", fmt.Sprintf("all %d slots are in use: the pod would stay Pending", st.Replicas), "fail")
	}
	// 6. A planned box that holds it
	if row, ok := bestSlice(b.Plan, m.NeedGiB); ok {
		// The label says which slice, so the user knows where the model will sit
		label, box := sliceLabel(row), row.PlannedGiB
		add("A planned slot holds it", fmt.Sprintf("%s, %.1f GiB (the smallest free slot that holds it)", label, box), "ok")
	} else if m.NeedGiB > 0 {
		// No box: only a hint, the memory checks decide
		add("A planned slot holds it", "no slot is big enough. The model would run in a slot called Extra, outside your plan. It still works when the memory checks pass. To keep it inside the plan, make one slot at least that big (see the No slot line in the Slot plan)", "warn")
	}
	// 7. Compute is shared
	if n := len(runningPods(st)); n > 0 {
		// Say so
		add("Compute is shared equally", fmt.Sprintf("%d other workload(s) running: GPU time is split in equal turns", n), "info")
	}
	// 8. The lock
	if holder != "" {
		// Another action runs
		add("No other vLLM action runs", holder+" holds the lock", "fail")
	} else {
		// Free
		add("No other vLLM action runs", "the lock is free", "ok")
	}
	// Allowed unless one check failed
	for _, c := range cs {
		// A failure blocks
		if c.Status == "fail" {
			// Not allowed
			return cs, false
		}
	}
	// Allowed
	return cs, true
}

// forceCeilingGiB is the most memory that may be in use after a forced load: the red limit, and the pool minus the reserve, whichever is smaller
func forceCeilingGiB(cfg Config, poolGiB float64) float64 {
	// The red limit as GiB
	red := cfg.RedPercent / 100 * poolGiB
	// The pool without the reserve (the reserve must always stay free)
	rest := poolGiB - cfg.ReserveGiB
	// The smaller one is the ceiling
	return math.Min(red, rest)
}

// forceAfterGiB is the memory in use after a forced load: now, plus held-back memory, plus the model's need with its measured overhead, plus the margin
func forceAfterGiB(cfg Config, b BudgetResult, m Model) float64 {
	// The need grows by the overhead share (a real load used a little more than its setting says)
	need := m.NeedGiB * (1 + cfg.ForceOverheadPercent/100)
	// Everything together
	return b.UsedGiB + cfg.HeldBackGiB + need + cfg.MarginGiB
}

// forceCheck says whether Force load may be offered for a stopped model that checkLoad refused (cs are its checks), with a plain note either way.
// Force load overrides only the green limit: every other check must pass, and the memory after loading must stay under the ceiling.
func forceCheck(cfg Config, st State, b BudgetResult, m Model, cs []ModelCheck) (bool, string) {
	// Switched off in the settings, not stopped or size unknown: nothing to say
	if !cfg.AllowForceLoad || m.State != "stopped" || m.NeedGiB <= 0 {
		// Not offered
		return false, ""
	}
	// Count the failed checks: only the two memory checks may fail
	failed := 0
	// Look at every check
	for _, c := range cs {
		// Only failures matter
		if c.Status != "fail" {
			// Next check
			continue
		}
		// One more failure
		failed++
		// A failure of any other check (slot, lock, state) cannot be forced
		if !strings.HasPrefix(c.Name, "Free memory covers") && !strings.HasPrefix(c.Name, "Memory zone") {
			// Not offered, and nothing to explain here: the normal reason says it
			return false, ""
		}
	}
	// Nothing failed: a normal Load works, no force is needed
	if failed == 0 {
		// Not offered
		return false, ""
	}
	// Memory in use after the load, with the measured overhead
	after := forceAfterGiB(cfg, b, m)
	// The ceiling
	ceil := forceCeilingGiB(cfg, st.PoolGiB)
	// The share of the pool after the load
	pct := 0.0
	// Avoid dividing by zero
	if st.PoolGiB > 0 {
		// Calculate
		pct = 100 * after / st.PoolGiB
	}
	// Over the ceiling: say so in plain words (what the user can do is in the normal reason)
	if after > ceil+1e-9 {
		// The sentence
		return false, fmt.Sprintf("Force load is not offered: after loading, about %.1f GiB (%.0f%%) would be in use (the model's need plus %.0f%% overhead) and only %.1f GiB may be (the red limit %.0f%%, and the %.0f GiB reserve must stay free). Freeing about %.1f GiB (unload a model or close other programs) would make it possible.", after, pct, cfg.ForceOverheadPercent, ceil, cfg.RedPercent, cfg.ReserveGiB, after-ceil)
	}
	// Offered: the numbers the user must accept
	return true, fmt.Sprintf("After loading, about %.1f GiB (%.0f%%) would be in use (the model's need plus %.0f%% overhead), above the green limit (%.0f%%) but under the ceiling of %.1f GiB (the red limit %.0f%%, and the %.0f GiB reserve stays free). About %.1f GiB would stay free.", after, pct, cfg.ForceOverheadPercent, cfg.GreenPercent, ceil, cfg.RedPercent, cfg.ReserveGiB, st.PoolGiB-after)
}

// biggestRunning finds the workload that holds the most GPU memory (empty name when none shows memory)
func biggestRunning(st State) (string, float64) {
	// Nothing found yet
	name, gib := "", 0.0
	// Look at every running workload that shows memory
	for _, p := range st.Pods {
		// A bigger one replaces the biggest so far
		if p.Phase == "Running" && p.MemGiB > gib {
			// The readable name when there is one, else the namespace
			name, gib = p.Namespace, p.MemGiB
			// A label wins
			if p.Label != "" {
				// Use it
				name = p.Label
			}
		}
	}
	// The biggest
	return name, gib
}

// plainLoadReason tells in plain words why a model cannot be loaded now (first the issue, then what to do); empty when it can be loaded
func plainLoadReason(cfg Config, st State, b BudgetResult, m Model, cs []ModelCheck) string {
	// A model that is not stopped has its own reasons
	switch m.State {
	// Unloading is not finished
	case "stopping":
		// Wait
		return "Not now: " + nameOf(m) + " is still unloading. Its pod or its GPU memory is not gone yet. Wait until it shows stopped."
	// Loading
	case "starting":
		// Wait
		return "Not now: " + nameOf(m) + " is loading."
	// Running
	case "running":
		// Nothing to load
		return "Not now: " + nameOf(m) + " is running already."
	}
	// The first failed check decides
	for _, c := range cs {
		// Only failures count
		if c.Status != "fail" {
			// Next check
			continue
		}
		// Pick the words by the check
		switch {
		// Not enough free memory
		case strings.HasPrefix(c.Name, "Free memory covers"):
			// What the running workloads hold together
			running := 0.0
			// Add them up
			for _, p := range st.Pods {
				// Only running workloads count
				if p.Phase == "Running" {
					// Add its memory
					running += p.MemGiB
				}
			}
			// What the load asks from the free memory
			ask := m.NeedGiB + cfg.MarginGiB
			// Unloading everything would not help: the limit itself is too small for this model
			if b.FreeGiB+running+1e-9 < ask {
				// Name the limit that decides
				limit := fmt.Sprintf("the green zone limit (greenPercent %.0f%%)", cfg.GreenPercent)
				// The reserve decides when its room is the smaller one
				if b.RoomReserveGiB < b.RoomGreenGiB {
					// Name the reserve
					limit = fmt.Sprintf("the memory reserve (reserveGiB %.0f GiB)", cfg.ReserveGiB)
				}
				// The sentence: the issue first, then what can be done
				return fmt.Sprintf("Not now: at most %.1f GiB can be used for new workloads under %s, and %s needs %.1f GiB. Unloading running models will not help. Raise the limit in Settings, or use a smaller model.", math.Max(0, b.FreeGiB+running), limit, nameOf(m), ask)
			}
			// Name the biggest user of memory when it is big enough to matter
			who := ""
			// The biggest running workload
			if n, g := biggestRunning(st); n != "" && g >= 1 {
				// Say it first
				who = fmt.Sprintf("%s holds %.0f GiB, ", n, g)
			}
			// The sentence
			return fmt.Sprintf("Not now: %sonly %.1f GiB are free and %s needs %.1f GiB. Unload a running model first.", who, math.Max(0, b.FreeGiB), nameOf(m), m.NeedGiB)
		// The memory zone would be left
		case strings.HasPrefix(c.Name, "Memory zone"):
			// The sentence with the check's own numbers
			return "Not now: loading " + nameOf(m) + " would leave the green memory zone (" + c.Detail + "). Unload a running model first."
		// No free slot
		case strings.HasPrefix(c.Name, "A free slot"):
			// The sentence
			return "Not now: every slot is in use (" + c.Detail + "). Unload a running workload first."
		// Another action runs
		case strings.HasPrefix(c.Name, "No other vLLM action"):
			// The sentence
			return "Not now: " + c.Detail + ". Wait until it finishes."
		}
		// Any other failure: show the check
		return "Not now: " + c.Name + ": " + c.Detail + "."
	}
	// Nothing failed
	return ""
}

// applyCanLoad sets CanLoad and WhyNot of every model with the same checks as the Load dialog (one rule, so buttons and dialog agree)
func applyCanLoad(cfg Config, st State, b BudgetResult, ms []Model, holder string) {
	// Every model
	for i := range ms {
		// The same checks as the dialog and the load handler
		cs, ok := checkLoad(cfg, st, b, ms[i], holder)
		// The answer
		ms[i].CanLoad = ok
		// The words: empty when it can be loaded
		ms[i].WhyNot = ""
		// Force load is offered only after a refusal
		ms[i].CanForce, ms[i].ForceNote = false, ""
		// A refusal gets its reason
		if !ok {
			// Plain words
			ms[i].WhyNot = plainLoadReason(cfg, st, b, ms[i], cs)
			// Would a forced load be possible, and what does it mean in numbers
			can, note := forceCheck(cfg, st, b, ms[i], cs)
			// Offered: keep the numbers for the button and the dialog
			if can {
				// The numbers
				ms[i].CanForce, ms[i].ForceNote = true, note
			} else if note != "" {
				// Not offered because of the ceiling: say it after the reason
				ms[i].WhyNot += " " + note
			}
		}
	}
}

// sliceOf names the slice that a model holds in the plan ("not matched to a slot" when none)
func sliceOf(plan []PlanRow, model string) string {
	// Look at the running rows
	for _, r := range plan {
		// The pod belongs to the model when it is in the model's namespace
		if r.Kind == "running" && strings.SplitN(r.Name, "/", 2)[0] == model {
			// A numbered slice
			if r.Slice > 0 {
				// Name it with its size
				return fmt.Sprintf("%s, %.1f GiB", sliceLabel(r), r.PlannedGiB)
			}
		}
	}
	// No slice holds it
	return "not matched to a slot"
}

// checkUnload runs the checks before an unload (the plan tells which slice the model frees)
func checkUnload(cfg Config, st State, plan []PlanRow, m Model, holder string) ([]ModelCheck, bool) {
	// The checks
	cs := []ModelCheck{}
	// Add one check
	add := func(name, detail, status string) { cs = append(cs, ModelCheck{name, detail, status}) }
	// 1. The model must be on
	if m.State == "stopped" {
		// Nothing to stop
		add("Model is running or starting", "it is stopped already", "fail")
	} else if m.State == "stopping" {
		// Already on its way down
		add("Model is running or starting", "it is unloading already: wait until it shows stopped", "fail")
	} else {
		// Fine
		add("Model is running or starting", m.State, "ok")
	}
	// 2. Memory it holds now
	held := 0.0
	// Add up its pods
	for _, p := range st.Pods {
		// Pods of this model are in its namespace
		if p.Namespace == m.Name {
			// Count them
			held += p.MemGiB
		}
	}
	// Show it
	add("Memory it frees", fmt.Sprintf("%.1f GiB held now", held), "info")
	// The slice it frees
	add("Slot it frees", sliceOf(plan, m.Name), "info")
	// 3. Requests that would be cut off (same numbers as busy in the scripts)
	run1, wait1 := requestCounts(cfg, m)
	// Judge them
	switch {
	// Unknown
	case run1 == "unknown":
		// Warn: the user decides
		add("Requests being answered", "unknown (metrics not readable)", "warn")
	// Busy
	case !zeroCount(run1) || !zeroCount(wait1):
		// Warn: they are cut off
		add("Requests being answered", fmt.Sprintf("%s running, %s waiting: they are cut off", run1, wait1), "warn")
	// Idle
	default:
		// Fine
		add("Requests being answered", "none running, none waiting", "ok")
	}
	// 4. The lock
	if holder != "" {
		// Another action runs
		add("No other vLLM action runs", holder+" holds the lock", "fail")
	} else {
		// Free
		add("No other vLLM action runs", "the lock is free", "ok")
	}
	// Allowed unless one check failed
	for _, c := range cs {
		// A failure blocks
		if c.Status == "fail" {
			// Not allowed
			return cs, false
		}
	}
	// Allowed
	return cs, true
}

// Job is one load or unload that runs in the background and that the page follows
type Job struct {
	mu      sync.Mutex // protects the fields below
	ID      int        // running number
	Action  string     // load or unload
	Model   string     // model name (for a stop of several models: the one being stopped now)
	Models  []string   // every model of a stop of several models (empty for a single load or unload)
	Closing bool       // true when the window closes itself after the job
	State   string     // running, done or failed
	Lines   []string   // the log lines (the newest 300)
	Started time.Time  // when it began
	Ended   time.Time  // when it ended (zero while running)
	Trail   []string   // the finished stages of an unload with their seconds, for the one-line progress in the window
	Now     string     // the stage that is running now (empty when none)
	Forced  bool       // true when the load was forced past the green limit
}

// JobView is what the page receives about a job
type JobView struct {
	ID      int      `json:"id"`      // running number
	Action  string   `json:"action"`  // load or unload
	Model   string   `json:"model"`   // model name (the one being stopped now, for a stop of several)
	Models  []string `json:"models"`  // every model of a stop of several models
	Closing bool     `json:"closing"` // true when the window closes itself after the job
	State   string   `json:"state"`   // running, done or failed
	Lines   []string `json:"lines"`   // log lines
	Started string   `json:"started"` // start time as text
	Ended   string   `json:"ended"`   // end time as text, empty while running
	Seconds int      `json:"seconds"` // how long the job ran (until now while it runs)
	Steps   string   `json:"steps"`   // one line with the finished stages and the running one, for example "asked for 0 pods > pod gone after 6 s > waiting for GPU memory (19.8 GiB held)"
	Forced  bool     `json:"forced"`  // true when the load was forced past the green limit
}

// logf adds one time-stamped line to the job
func (j *Job) logf(format string, args ...any) {
	// Protect the lines
	j.mu.Lock()
	// Release at the end
	defer j.mu.Unlock()
	// Add the line with its time
	j.Lines = append(j.Lines, time.Now().Format("15:04:05")+" "+fmt.Sprintf(format, args...))
	// Keep only the newest 300
	if len(j.Lines) > 300 {
		// Drop the oldest
		j.Lines = j.Lines[len(j.Lines)-300:]
	}
}

// finish marks the job as done or failed
func (j *Job) finish(ok bool) {
	// Protect the fields
	j.mu.Lock()
	// Release at the end
	defer j.mu.Unlock()
	// The state
	j.State = map[bool]string{true: "done", false: "failed"}[ok]
	// The end time
	j.Ended = time.Now()
	// No stage runs any more
	j.Now = ""
}

// view copies the job for the page
func (j *Job) view() *JobView {
	// A missing job is nothing
	if j == nil {
		// Nothing
		return nil
	}
	// Protect the fields
	j.mu.Lock()
	// Release at the end
	defer j.mu.Unlock()
	// Build the copy
	v := &JobView{ID: j.ID, Action: j.Action, Model: j.Model, Models: append([]string{}, j.Models...), Closing: j.Closing, State: j.State, Lines: append([]string{}, j.Lines...), Started: j.Started.Format("15:04:05"), Forced: j.Forced}
	// The stages: the finished ones, then the one that runs now
	steps := append([]string{}, j.Trail...)
	// The running stage comes last
	if j.Now != "" {
		// Add it
		steps = append(steps, j.Now)
	}
	// One line
	v.Steps = strings.Join(steps, " > ")
	// How long it ran: until the end, or until now while it runs
	end := time.Now()
	// A finished job has its own end
	if !j.Ended.IsZero() {
		// Show the end time and use it
		v.Ended, end = j.Ended.Format("15:04:05"), j.Ended
	}
	// Whole seconds
	v.Seconds = int(end.Sub(j.Started).Seconds())
	// The copy
	return v
}

// stage records that a stage of the job has finished (done) and which one runs now (next); both are plain words for the window
func (j *Job) stage(done, next string) {
	// Protect the fields
	j.mu.Lock()
	// Release at the end
	defer j.mu.Unlock()
	// A finished stage joins the trail
	if done != "" {
		// Keep it
		j.Trail = append(j.Trail, done)
	}
	// The stage that runs now
	j.Now = next
}

// rounds turns a wait in seconds into a number of checks (one check per 5 seconds when loading, per 3 when stopping)
func rounds(seconds, perCheck int) int {
	// Round up so that the full wait is covered
	return int(math.Ceil(float64(seconds) / float64(perCheck)))
}

// runLoadJob starts a model and waits until it is ready (same steps as start_model_wait)
func runLoadJob(cfg Config, m Model, lk *vllmLock, j *Job) {
	// Show the model in the lock file, so a second click of an icon shows its live status
	lk.setModel(m.Name)
	// Heading
	j.logf("=== Starting vLLM: %s (the model loads from disk) ===", m.Name)
	// Ask for 1 pod
	if err := scaleModel(cfg, m, 1); err != nil {
		// The scale failed
		j.logf("FAILED: could not scale %s: %v", m.Name, err)
		// End
		j.finish(false)
		// Stop
		return
	}
	// Check every 5 seconds for up to modelStartSeconds
	for i := 0; i < rounds(cfg.ModelStartSeconds, 5); i++ {
		// Ready pods now
		ready := readyCount(cfg, m)
		// One status line
		j.logf("%s ready=%d  %s", m.Name, ready, newestPodLine(cfg, m))
		// Ready: done
		if ready >= 1 {
			// Report
			j.logf("=== READY: %s is serving the model ===", m.Name)
			// End
			j.finish(true)
			// Stop
			return
		}
		// Wait before the next check
		time.Sleep(modelStartPoll)
	}
	// Not ready in time: nothing is undone (limit 1 in the Start vLLM documentation)
	j.logf("NOT READY after %d s. The model still wants 1 pod; nothing was rolled back. Use Unload vLLM to stop it.", cfg.ModelStartSeconds)
	// End
	j.finish(false)
}

// gpuHeldBy tells how much GPU memory the given pods hold now and whether any GPU process still carries one of their ids
func gpuHeldBy(st State, uids map[string]bool) (float64, bool) {
	// Memory held and a flag for a process that is still there
	held, alive := 0.0, false
	// Look at every GPU process
	for _, pr := range st.Procs {
		// A process of one of the pods
		if pr.PodUID != "" && uids[pr.PodUID] {
			// It still holds memory
			held += pr.MemGiB
			// And it is alive
			alive = true
		}
	}
	// The result
	return held, alive
}

// stopModel stops one model and waits until its pods are gone and their GPU processes have let go of the memory (same first steps as stop_model); it logs but does not end the job
func stopModel(cfg Config, m Model, lk *vllmLock, j *Job) bool {
	// Show the model in the lock file
	lk.setModel(m.Name)
	// Heading
	j.logf("=== Stopping vLLM: %s ===", m.Name)
	// A new model starts with a fresh list of stages (a stop of several models goes one after the other)
	j.mu.Lock()
	// Forget the stages of the model before
	j.Trail, j.Now = nil, ""
	// Release
	j.mu.Unlock()
	// The start of this model's stop, for the seconds in the stages
	t0 := time.Now()
	// Seconds since the start, as text for the stages
	since := func() string { return fmt.Sprintf("%d s", int(time.Since(t0).Seconds())) }
	// Remember the pods and the memory they hold before they go (without the state the later memory test is skipped)
	uids, heldBefore := map[string]bool{}, 0.0
	// Read the state
	if st, err := readState(cfg); err == nil {
		// Every pod of the model
		for _, p := range podsOfModel(st, m) {
			// Keep its id and add its memory
			uids[p.UID], heldBefore = true, heldBefore+p.MemGiB
		}
	}
	// The model counts as unloading until the end of this function, whatever happens
	setUnloadHold(m.Name, true)
	// Clear the mark at the end
	defer setUnloadHold(m.Name, false)
	// The first stage: asking for 0 pods
	j.stage("", "asking for 0 pods")
	// Ask for 0 pods
	if err := scaleModel(cfg, m, 0); err != nil {
		// The scale failed
		j.logf("FAILED: could not scale %s: %v", m.Name, err)
		// Not stopped
		return false
	}
	// The ask is done: the pod is closing now
	j.stage("asked for 0 pods ("+since()+")", "waiting for the pod to close")
	// Step 1: wait for the pods; check every 3 seconds for up to modelStopSeconds
	gone := false
	// The checks
	for i := 0; i < rounds(cfg.ModelStopSeconds, 3) && !gone; i++ {
		// Pods left
		left := podsLeft(cfg, m)
		// One status line
		j.logf("%s pods left: %d", m.Name, left)
		// None left: this step is done
		if left == 0 {
			// Remember it
			gone = true
		} else {
			// Say how many pods are left and for how long
			j.stage("", fmt.Sprintf("waiting for the pod to close (pods left: %d, %s)", left, since()))
			// Wait before the next check
			time.Sleep(modelStopPoll)
		}
	}
	// The pods did not go in time
	if !gone {
		// Still closing: Kubernetes finishes it by itself
		j.logf("STILL STOPPING after %d s. Kubernetes finishes it by itself; nothing was forced.", cfg.ModelStopSeconds)
		// Not stopped in time
		return false
	}
	// The pod is gone
	j.stage("pod gone after "+since(), "")
	// Step 2: wait until no GPU process of the pods is left, so that the memory is really free (skipped when the pods held nothing or the state cannot be read)
	if len(uids) > 0 && heldBefore > 0 {
		// A fresh wait of the same length
		for i := 0; i < rounds(cfg.ModelStopSeconds, 3); i++ {
			// Read the state again
			st, err := readState(cfg)
			// A state that cannot be read: look again
			if err == nil {
				// What the old pods still hold
				held, alive := gpuHeldBy(st, uids)
				// One status line
				j.logf("%s GPU memory still held: %.1f GiB", m.Name, held)
				// No process left: the memory is free
				if !alive {
					// Report both facts
					j.logf("=== STOPPED: %s: pod gone, GPU memory free again (about %.1f GiB freed) ===", m.Name, heldBefore)
					// The last stage
					j.stage(fmt.Sprintf("GPU memory free after %s (about %.1f GiB)", since(), heldBefore), "")
					// Stopped
					return true
				}
				// Say how much memory is still held
				j.stage("", fmt.Sprintf("waiting for the GPU memory (%.1f GiB still held, %s)", held, since()))
			}
			// Wait before the next check
			time.Sleep(modelStopPoll)
		}
		// The pod is gone but a process still holds memory: say it plainly
		j.logf("POD GONE, BUT GPU MEMORY NOT FREE after %d s. A process of %s still holds GPU memory. Check nvidia-smi on the machine; nothing was forced.", cfg.ModelStopSeconds, m.Name)
		// Not fully unloaded
		return false
	}
	// Nothing to wait for: the pods held no GPU memory
	j.logf("=== STOPPED: %s: pod gone (it held no GPU memory) ===", m.Name)
	// Stopped
	return true
}

// runUnloadJob stops one model and ends the job
func runUnloadJob(cfg Config, m Model, lk *vllmLock, j *Job) {
	// Stop it and end the job with the result
	j.finish(stopModel(cfg, m, lk, j))
}

// runStopJob stops several models one after the other; the job is done only when every one of them stopped
func runStopJob(cfg Config, ms []Model, lk *vllmLock, j *Job) {
	// Every model must stop
	all := true
	// One after the other
	for _, m := range ms {
		// Show which one is being stopped now (the page follows it)
		j.mu.Lock()
		// The current model
		j.Model = m.Name
		// Release
		j.mu.Unlock()
		// Stop it; a failure is logged and the next model is still tried
		if !stopModel(cfg, m, lk, j) {
			// Remember it
			all = false
		}
	}
	// A summary line
	if all {
		// All stopped
		j.logf("=== ALL STOPPED: %d model(s) ===", len(ms))
	} else {
		// At least one is not stopped
		j.logf("NOT ALL STOPPED: see the lines above")
	}
	// End the job with the result
	j.finish(all)
}

// applyModelNeeds tells the plan how much memory each running model asks for by its own setting, so that a model keeps its box
// (a model that is still loading and shows no memory yet is added, so that its box is already taken)
func applyModelNeeds(in *BudgetInput, st State, ms []Model) {
	// The slices that were given at load time, and the room fixed while a model loads
	pins := applySlotPins(in, ms)
	// The models that are still starting
	loading := map[string]bool{}
	// The need of every model that is on
	need := map[string]float64{}
	// Collect them
	for _, m := range ms {
		// Only models that run or load and whose need is known
		if m.NeedGiB > 0 && m.State != "stopped" {
			// Keep it by namespace (the model name)
			need[m.Name] = m.NeedGiB
			// Remember a model that is still starting
			loading[m.Name] = m.State == "starting"
		}
	}
	// Pods that are in the plan already
	have := map[string]bool{}
	// Give each running workload the need of its model
	for i := range in.Running {
		// The namespace is the part before the slash
		ns := strings.SplitN(in.Running[i].Name, "/", 2)[0]
		// Set it when the namespace is a model
		if n, ok := need[ns]; ok {
			// Take it
			in.Running[i].NeedGiB = n
			// Is it still starting
			in.Running[i].Loading = loading[ns]
		}
		// The slice it was given at load time (0 when none)
		in.Running[i].PinBox = pins[ns]
		// Remember the pod
		have[in.Running[i].Name] = true
	}
	// Pods that hold a slot but show no memory yet
	for _, p := range st.Pods {
		// The pod's full name
		name := p.Namespace + "/" + p.Name
		// Skip pods already listed and pods that are neither running nor waiting
		if have[name] || (p.Phase != "Running" && p.Phase != "Pending") {
			// Next pod
			continue
		}
		// A pod of a model that is on: it takes its box already
		if n, ok := need[p.Namespace]; ok {
			// Add it with no measured memory
			in.Running = append(in.Running, RunningPod{Name: name, NeedGiB: n, Loading: loading[p.Namespace], PinBox: pins[p.Namespace]})
		}
	}
}

// budgetWithModels calculates the budget with the models' needs applied (a model list that cannot be read only costs the box matching)
func budgetWithModels(cfg Config, st State) (BudgetResult, error) {
	// Read the models; a failure is not fatal here
	ms, _ := listModelsNow(cfg, st)
	// The plain input
	in := budgetInputFrom(cfg, st)
	// Add the needs
	applyModelNeeds(&in, st, ms)
	// Calculate
	return ComputeBudget(in)
}
