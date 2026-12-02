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
	State      string  `json:"state"`      // running, starting or stopped
	Setting    float64 `json:"setting"`    // memory setting (a share of the pool); 0 when it cannot be read
	NeedGiB    float64 `json:"needGiB"`    // setting times the pool; 0 when unknown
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
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o666)
	// A file that cannot be opened is an error
	if err != nil {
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
		// One line, at most 90 characters
		l := strings.TrimSpace(string(lg))
		// Cut
		if len(l) > 90 {
			// Shorten
			l = l[:90]
		}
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
		// Already on
		add("Model is stopped", "it is "+m.State+" already", "fail")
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
	v := &JobView{ID: j.ID, Action: j.Action, Model: j.Model, Models: append([]string{}, j.Models...), Closing: j.Closing, State: j.State, Lines: append([]string{}, j.Lines...), Started: j.Started.Format("15:04:05")}
	// Add the end time when there is one
	if !j.Ended.IsZero() {
		// Show it
		v.Ended = j.Ended.Format("15:04:05")
	}
	// The copy
	return v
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

// stopModel stops one model and waits until its pods are gone (same steps as stop_model); it logs but does not end the job
func stopModel(cfg Config, m Model, lk *vllmLock, j *Job) bool {
	// Show the model in the lock file
	lk.setModel(m.Name)
	// Heading
	j.logf("=== Stopping vLLM: %s ===", m.Name)
	// Ask for 0 pods
	if err := scaleModel(cfg, m, 0); err != nil {
		// The scale failed
		j.logf("FAILED: could not scale %s: %v", m.Name, err)
		// Not stopped
		return false
	}
	// Check every 3 seconds for up to modelStopSeconds
	for i := 0; i < rounds(cfg.ModelStopSeconds, 3); i++ {
		// Pods left
		left := podsLeft(cfg, m)
		// One status line
		j.logf("%s pods left: %d", m.Name, left)
		// None left: done
		if left == 0 {
			// Report
			j.logf("=== STOPPED: %s ===", m.Name)
			// Stopped
			return true
		}
		// Wait before the next check
		time.Sleep(modelStopPoll)
	}
	// Still closing: Kubernetes finishes it by itself
	j.logf("STILL STOPPING after %d s. Kubernetes finishes it by itself; nothing was forced.", cfg.ModelStopSeconds)
	// Not stopped in time
	return false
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
	ms, _ := listModels(cfg, st.PoolGiB)
	// The plain input
	in := budgetInputFrom(cfg, st)
	// Add the needs
	applyModelNeeds(&in, st, ms)
	// Calculate
	return ComputeBudget(in)
}
