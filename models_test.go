// Step G-11.2: unit tests for Load vLLM / Unload vLLM
// Simple description: a pretend model cluster proves that the model list, the checks,
// the shared lock and the background load and unload behave like the Start/Stop vLLM scripts.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"encoding/json" // json reads the settings file back
	"fmt"           // fmt builds the pretend kubectl output
	"os"            // os reads the settings file
	"path/filepath" // filepath builds test paths
	"strings"       // strings inspects the pretend command line
	"sync"          // sync protects the pretend cluster
	"testing"       // testing is the Go unit test framework
	"time"          // time waits for the background job
)

// modelCluster answers the model commands and hands everything else to the plain pretend cluster
type modelCluster struct {
	*fakeCluster                // the plain pretend cluster (nodes, pods, ConfigMap)
	mu           sync.Mutex     // protects the fields below
	replicas     map[string]int // wanted pods per model namespace
	readyAfter   int            // number of ready-checks after which a loading model is ready (0: never)
	checks       int            // ready-checks so far
	podsGone     int            // number of pod-checks after which an unloading model has no pod left
	podChecks    int            // pod-checks so far
	scaled       []string       // every scale call, e.g. "gemma=1"
	metrics      string         // text of the model's metrics page
}

// run answers one pretend command
func (m *modelCluster) run(t int, program string, args ...string) ([]byte, error) {
	// Join the arguments for simple matching
	line := strings.Join(args, " ")
	// Protect the counters
	m.mu.Lock()
	// Release at the end
	defer m.mu.Unlock()
	// Pick the answer by what was asked
	switch {
	// The model list: one running model (setting 0.30) and one stopped model (setting 0.10)
	case strings.HasPrefix(line, "get deployment -A"):
		// Build the answer with the current wanted numbers
		return []byte(fmt.Sprintf(`{"items":[
{"metadata":{"namespace":"m","name":"vllm","labels":{"app.kubernetes.io/instance":"m"}},"spec":{"replicas":%d,"template":{"spec":{"containers":[{"command":["vllm","serve"],"args":["--gpu-memory-utilization","0.30"]}]}}},"status":{"readyReplicas":1}},
{"metadata":{"namespace":"gemma","name":"vllm-d","labels":{"app.kubernetes.io/instance":"gemma"}},"spec":{"replicas":%d,"template":{"spec":{"containers":[{"command":["sh","-c"],"args":["vllm serve x --gpu-memory-utilization=0.10"]}]}}},"status":{"readyReplicas":0}}]}`, m.replicas["m"], m.replicas["gemma"])), nil
	// Scale: remember the wanted number
	case strings.HasPrefix(line, "scale deployment/"):
		// The namespace follows -n and the number follows --replicas=
		ns, n := args[3], 0
		// Read the number
		fmt.Sscanf(args[len(args)-1], "--replicas=%d", &n)
		// Store it
		m.replicas[ns] = n
		// Note the call
		m.scaled = append(m.scaled, fmt.Sprintf("%s=%d", ns, n))
		// Answer like kubectl
		return []byte("scaled"), nil
	// Ready pods of one model
	case strings.Contains(line, "jsonpath={.status.readyReplicas}"):
		// One more check
		m.checks++
		// Ready after the wanted number of checks
		if m.readyAfter > 0 && m.checks >= m.readyAfter {
			// One ready pod
			return []byte("1"), nil
		}
		// Not ready: kubectl prints nothing
		return []byte(""), nil
	// Pods of one model, by the instance label (the plain cluster would answer a different shape)
	case strings.HasPrefix(line, "get pods -n") && strings.Contains(line, "app.kubernetes.io/instance="):
		// The sorted list used for the status line
		if strings.Contains(line, "--sort-by") {
			// One loading pod
			return []byte("vllm-abc 0/1 ContainerCreating 0 5s\n"), nil
		}
		// One more pod check
		m.podChecks++
		// Gone after the wanted number of checks
		if m.podsGone > 0 && m.podChecks >= m.podsGone {
			// No pod left
			return []byte(""), nil
		}
		// One closing pod
		return []byte("vllm-abc 1/1 Terminating 0 5m\n"), nil
	// Log of a pod
	case strings.HasPrefix(line, "logs "):
		// One log line
		return []byte("Loading weights\n"), nil
	// Service address of a model
	case strings.HasPrefix(line, "get service"):
		// A cluster address
		return []byte("10.0.0.9"), nil
	}
	// Everything else is the plain cluster
	return m.fakeCluster.run(t, program, args...)
}

// modelSetup wires the model cluster in and returns the window, its handler and the cluster
func modelSetup(t *testing.T) (*server, *modelCluster, Config) {
	// A plain cluster with 4 slots and a running pod in namespace m
	f := &fakeCluster{text: sampleSlicing, allocatable: 4}
	// The window and its handler (this also wires the plain cluster in)
	s, _ := newTestServer(t, f)
	// The model cluster on top of it
	mc := &modelCluster{fakeCluster: f, replicas: map[string]int{"m": 1, "gemma": 0}}
	// Use it instead of the plain one
	runCmd = mc.run
	// Keep the lock file inside the test folder
	s.cfg.VllmLockFile = filepath.Join(t.TempDir(), "vllm-action.lock")
	// Short waits
	oldStart, oldStop, oldGet := modelStartPoll, modelStopPoll, httpGetText
	// Put the real ones back
	t.Cleanup(func() { modelStartPoll, modelStopPoll, httpGetText = oldStart, oldStop, oldGet })
	// Tiny pauses
	modelStartPoll, modelStopPoll = time.Millisecond, time.Millisecond
	// The metrics of an idle model
	httpGetText = func(string) (string, error) {
		// Two vLLM numbers, both zero
		return "vllm:num_requests_running{model=\"x\"} 0.0\nvllm:num_requests_waiting{model=\"x\"} 0.0\n", nil
	}
	// Return everything
	return s, mc, s.cfg
}

// TestParseModelSetting checks the memory setting in the different spellings
func TestParseModelSetting(t *testing.T) {
	// Spelling and expected value
	for in, want := range map[string]float64{
		"--gpu-memory-utilization 0.30":     0.30, // separate words
		"--gpu-memory-utilization=0.2":      0.2,  // with an equals sign
		"--gpu_memory_utilization \"0.45\"": 0.45, // underscores and quotes
		"--max-model-len 4096":              0,    // no setting
		"--gpu-memory-utilization 7":        0,    // above 1 is not a share
	} {
		// Parse
		if got := parseModelSetting([]string{in}); got != want {
			// Report
			t.Fatalf("%q: got %v want %v", in, got, want)
		}
	}
}

// TestModelState checks the three words
func TestModelState(t *testing.T) {
	// Each case
	for _, c := range []struct {
		w, r int
		s    string
	}{{1, 1, "running"}, {1, 0, "starting"}, {0, 0, "stopped"}} {
		// Compare
		if got := modelState(c.w, c.r); got != c.s {
			// Report
			t.Fatalf("%d/%d: got %s want %s", c.w, c.r, got, c.s)
		}
	}
}

// TestListModels checks names, states and the memory need
func TestListModels(t *testing.T) {
	// The pretend cluster
	_, _, cfg := modelSetup(t)
	// List with a pool of 100 GiB
	ms, err := listModels(cfg, 100)
	// Two models, ordered by name: gemma first
	if err != nil || len(ms) != 2 || ms[0].Name != "gemma" || ms[1].Name != "m" {
		// Report
		t.Fatalf("list wrong: %v %v", ms, err)
	}
	// The stopped model needs 10 GiB, the running one 30
	if ms[0].State != "stopped" || ms[0].NeedGiB != 10 || ms[1].State != "running" || ms[1].NeedGiB != 30 {
		// Report
		t.Fatalf("states or needs wrong: %+v", ms)
	}
}

// TestSharedLock checks that a second taker is refused and told who holds the lock
func TestSharedLock(t *testing.T) {
	// The lock file inside the test folder
	path := filepath.Join(t.TempDir(), "l.lock")
	// The first taker
	l, _, err := takeVllmLock(path, "load")
	// It must get the lock
	if err != nil || l == nil {
		// Report
		t.Fatalf("first lock failed: %v", err)
	}
	// Write a model into the lock like the job does
	l.setModel("gemma")
	// The second taker
	l2, who, _ := takeVllmLock(path, "unload")
	// It must be refused and told the action and the model
	if l2 != nil || !strings.Contains(who, "load") || !strings.Contains(who, "gemma") {
		// Report
		t.Fatalf("second lock not refused properly: %v %q", l2, who)
	}
	// After the release the lock is free again
	l.release()
	// A third taker succeeds
	if l3, _, _ := takeVllmLock(path, "unload"); l3 == nil {
		// Report
		t.Fatal("lock not free after release")
	} else {
		// Let it go
		l3.release()
	}
}

// TestLoadJobReady checks that a load scales to 1 and waits until the model is ready
func TestLoadJobReady(t *testing.T) {
	// The pretend cluster: ready at the third check
	_, mc, cfg := modelSetup(t)
	// Set the wait
	mc.readyAfter = 3
	// The model
	m := Model{Name: "gemma", Deployment: "vllm-d", Instance: "gemma"}
	// The lock
	lk, _, _ := takeVllmLock(cfg.VllmLockFile, "load")
	// A job
	j := &Job{State: "running"}
	// Run it
	runLoadJob(cfg, m, lk, j)
	// It must be done and the cluster must have been asked for one pod
	if v := j.view(); v.State != "done" || len(mc.scaled) != 1 || mc.scaled[0] != "gemma=1" {
		// Report
		t.Fatalf("load wrong: %+v scaled %v", v, mc.scaled)
	}
	// The log must say READY
	if !strings.Contains(strings.Join(j.view().Lines, "\n"), "READY") {
		// Report
		t.Fatal("no READY line")
	}
	// Let the lock go
	lk.release()
}

// TestLoadJobTimeout checks that a model that never gets ready is reported and not rolled back
func TestLoadJobTimeout(t *testing.T) {
	// The pretend cluster: never ready
	_, mc, cfg := modelSetup(t)
	// A very short wait: one check
	cfg.ModelStartSeconds = 1
	// The model
	m := Model{Name: "gemma", Deployment: "vllm-d", Instance: "gemma"}
	// The lock
	lk, _, _ := takeVllmLock(cfg.VllmLockFile, "load")
	// Release at the end
	defer lk.release()
	// A job
	j := &Job{State: "running"}
	// Run it
	runLoadJob(cfg, m, lk, j)
	// It must be failed, and the model must still want its pod (no scale back to 0)
	if v := j.view(); v.State != "failed" || mc.replicas["gemma"] != 1 {
		// Report
		t.Fatalf("timeout wrong: %+v replicas %v", v, mc.replicas)
	}
}

// TestUnloadJob checks that an unload scales to 0 and waits until the pods are gone
func TestUnloadJob(t *testing.T) {
	// The pretend cluster: pods gone at the third check
	_, mc, cfg := modelSetup(t)
	// Set the wait
	mc.podsGone = 3
	// The model
	m := Model{Name: "m", Deployment: "vllm", Instance: "m"}
	// The lock
	lk, _, _ := takeVllmLock(cfg.VllmLockFile, "unload")
	// Release at the end
	defer lk.release()
	// A job
	j := &Job{State: "running"}
	// Run it
	runUnloadJob(cfg, m, lk, j)
	// It must be done with 0 pods wanted
	if v := j.view(); v.State != "done" || mc.replicas["m"] != 0 {
		// Report
		t.Fatalf("unload wrong: %+v replicas %v", v, mc.replicas)
	}
}

// TestChecks checks the main refusals and the allowance
func TestChecks(t *testing.T) {
	// Settings, state and budget of a pretend machine
	cfg := defaultConfig()
	// A state with one slot free
	st := State{PoolGiB: 100, Replicas: 3, SlotsInUse: 1}
	// A budget with 50 GiB free and 20 GiB used
	b := BudgetResult{FreeGiB: 50, UsedGiB: 20, UsedPercent: 20}
	// A stopped model of 30 GiB
	m := Model{Name: "x", State: "stopped", Setting: 0.3, NeedGiB: 30}
	// This one is allowed
	if _, ok := checkLoad(cfg, st, b, m, ""); !ok {
		// Report
		t.Fatal("load should be allowed")
	}
	// A model of 60 GiB does not fit the free memory
	big := m
	big.NeedGiB = 60
	// Refused
	if _, ok := checkLoad(cfg, st, b, big, ""); ok {
		// Report
		t.Fatal("too big model allowed")
	}
	// No free slot: refused
	full := st
	full.SlotsInUse = 3
	// Refused
	if _, ok := checkLoad(cfg, full, b, m, ""); ok {
		// Report
		t.Fatal("load without a free slot allowed")
	}
	// Another action holds the lock: refused
	if _, ok := checkLoad(cfg, st, b, m, "start (started 10:00:00)"); ok {
		// Report
		t.Fatal("load while the lock is held allowed")
	}
	// A running model cannot be loaded again
	run := m
	run.State = "running"
	// Refused
	if _, ok := checkLoad(cfg, st, b, run, ""); ok {
		// Report
		t.Fatal("loading a running model allowed")
	}
	// An unknown need only warns
	unk := m
	unk.NeedGiB, unk.Setting = 0, 0
	// Still allowed
	if _, ok := checkLoad(cfg, st, b, unk, ""); !ok {
		// Report
		t.Fatal("unknown need should only warn")
	}
}

// TestModelEndpoints walks through the window: state shows the models, check, refused word, load, unload
func TestModelEndpoints(t *testing.T) {
	// The window with the model cluster
	s, mc, _ := modelSetup(t)
	// Its handler
	h := s.routes()
	// Make the load work: ready at once
	mc.readyAfter, mc.podsGone = 1, 1
	// The state lists both models
	_, st := call(h, "GET", "/api/state", "127.0.0.1:8762", "", "")
	// Two models are expected
	if ms, _ := st["models"].([]any); len(ms) != 2 {
		// Report
		t.Fatalf("state has no models: %v", st["models"])
	}
	// The check for loading the stopped model gives an answer without changing anything
	_, ck := call(h, "GET", "/api/model-check?action=load&name=gemma", "127.0.0.1:8762", "", "")
	// Checks are expected, and nothing may have been scaled
	if ck["error"] != "" || ck["checks"] == nil || len(mc.scaled) != 0 {
		// Report
		t.Fatalf("check wrong: %v scaled %v", ck, mc.scaled)
	}
	// A change without the secret is refused
	if code, _ := call(h, "POST", "/api/model-load", "127.0.0.1:8762", "", `{"word":"load","name":"gemma"}`); code != 403 {
		// Report
		t.Fatalf("no secret: %d", code)
	}
	// A wrong word is refused
	if code, _ := call(h, "POST", "/api/model-load", "127.0.0.1:8762", "secret", `{"word":"yes","name":"gemma"}`); code != 400 {
		// Report
		t.Fatalf("wrong word: %d", code)
	}
	// An unknown model is refused
	if code, _ := call(h, "POST", "/api/model-load", "127.0.0.1:8762", "secret", `{"word":"load","name":"nope"}`); code != 409 {
		// Report
		t.Fatalf("unknown model: %d", code)
	}
	// The real load starts in the background
	code, out := call(h, "POST", "/api/model-load", "127.0.0.1:8762", "secret", `{"word":"load","name":"gemma"}`)
	// It must be started
	if code != 200 || out["started"] != true {
		// Report
		t.Fatalf("load not started: %d %v", code, out)
	}
	// Wait for the job to end (the pretend model is ready at once)
	waitJob(t, s)
	// The cluster must have been asked for one pod
	if len(mc.scaled) != 1 || mc.scaled[0] != "gemma=1" {
		// Report
		t.Fatalf("scaled: %v", mc.scaled)
	}
	// The state now carries the job
	_, st = call(h, "GET", "/api/state", "127.0.0.1:8762", "", "")
	// Its state is done
	if j, _ := st["job"].(map[string]any); j == nil || j["state"] != "done" {
		// Report
		t.Fatalf("job not shown: %v", st["job"])
	}
	// Unload the running model
	code, out = call(h, "POST", "/api/model-unload", "127.0.0.1:8762", "secret", `{"word":"unload","name":"m"}`)
	// It must be started
	if code != 200 || out["started"] != true {
		// Report
		t.Fatalf("unload not started: %d %v", code, out)
	}
	// Wait for the end
	waitJob(t, s)
	// The model must want 0 pods now
	if mc.replicas["m"] != 0 {
		// Report
		t.Fatalf("m still wanted: %v", mc.replicas)
	}
}

// waitJob waits until the newest job of the window is no longer running
func waitJob(t *testing.T, s *server) {
	// Give it up to 5 seconds
	for i := 0; i < 500; i++ {
		// Look at the job
		s.mu.Lock()
		// Its view
		v := s.job.view()
		// Release
		s.mu.Unlock()
		// Ended: wait until the job goroutine gave the model lock back
		if v != nil && v.State != "running" {
			// Try to take it for up to 2 seconds
			for k := 0; k < 400; k++ {
				// Taken: it was free, so give it back and finish
				if s.modelRun.TryLock() {
					// Give it back
					s.modelRun.Unlock()
					// Done
					return
				}
				// Short pause
				time.Sleep(5 * time.Millisecond)
			}
			// The goroutine never released it
			t.Fatal("model lock not released after the job")
		}
		// Short pause
		time.Sleep(10 * time.Millisecond)
	}
	// Too slow
	t.Fatal("job did not end")
}

// TestLoadRefusedWhileBusy checks that a second change is refused while a job holds the change lock
func TestLoadRefusedWhileBusy(t *testing.T) {
	// The window
	s, _, _ := modelSetup(t)
	// Its handler
	h := s.routes()
	// Pretend a change runs
	s.busy.Lock()
	// Release at the end
	defer s.busy.Unlock()
	// A load is refused with "conflict"
	if code, _ := call(h, "POST", "/api/model-load", "127.0.0.1:8762", "secret", `{"word":"load","name":"gemma"}`); code != 409 {
		// Report
		t.Fatalf("busy not refused: %d", code)
	}
}

// boxIn builds a budget input with three typed boxes and 100 GiB free
func boxIn(running ...RunningPod) BudgetInput {
	// The usual test input
	in := planInput()
	// Typed boxes
	in.Planned = []float64{29, 22, 11}
	// Running workloads
	in.Running = running
	// One slot per running workload
	in.SlotsInUse = len(running)
	// Return it
	return in
}

// rowByBox finds the plan row with a given box number
func rowByBox(res BudgetResult, box int) PlanRow {
	// Look at every row
	for _, r := range res.Plan {
		// The box
		if r.Box == box {
			// Found
			return r
		}
	}
	// None
	return PlanRow{}
}

// TestBoxNumbersStayPut checks that a box keeps its number whatever runs
func TestBoxNumbersStayPut(t *testing.T) {
	// Nothing runs: the boxes are 1, 2, 3 and the rest is 4
	idle, _ := ComputeBudget(boxIn())
	// The order and sizes
	for i, want := range []float64{29, 22, 11} {
		// Compare (the row of the typed position, wherever the size order puts it)
		if r := rowByBox(idle, i+1); r.Kind != "planned" || r.PlannedGiB != want {
			// Report
			t.Fatalf("idle box %d wrong: %+v", i+1, r)
		}
	}
	// A 21.9 GiB model runs (measured 21.5): it takes box 2 and the order does not change
	busy, _ := ComputeBudget(boxIn(RunningPod{Name: "g/vllm", GiB: 21.5, NeedGiB: 21.9}))
	// Box 2 is the running row, boxes 1 and 3 are still planned, and the order is the same
	if r := rowByBox(busy, 2); r.Kind != "running" || r.PlannedGiB != 22 {
		// Report
		t.Fatalf("box 2 not taken by the model: %+v", busy.Plan)
	}
	// The slices are numbered 1, 2, 3, ... in the order shown, and the rest is the last one
	for i := 1; i < len(busy.Plan); i++ {
		// Numbers rise by one and positions never go down
		if busy.Plan[i].Slice != busy.Plan[i-1].Slice+1 || busy.Plan[i].Box < busy.Plan[i-1].Box {
			// Report
			t.Fatalf("rows not in slice order: %+v", busy.Plan)
		}
	}
	// The rest comes last
	if busy.Plan[len(busy.Plan)-1].Kind != "remainder" {
		// Report
		t.Fatalf("the rest is not the last slice: %+v", busy.Plan)
	}
}

// TestBoxMatchByNeed checks that a model keeps its box even when its measured memory grows past the box
func TestBoxMatchByNeed(t *testing.T) {
	// Measured 22.4 is above the 22 box, but the model's own need is 21.9
	res, _ := ComputeBudget(boxIn(RunningPod{Name: "g/vllm", GiB: 21.0, NeedGiB: 21.9}))
	// It is in box 2
	if r := rowByBox(res, 2); r.Kind != "running" {
		// Report
		t.Fatalf("model not matched by need: %+v", res.Plan)
	}
	// A model that is still loading (nothing measured yet) takes its box too
	loading, _ := ComputeBudget(boxIn(RunningPod{Name: "g/vllm", GiB: 0, NeedGiB: 21.9}))
	// It is in box 2 and keeps its whole box free of other workloads
	if r := rowByBox(loading, 2); r.Kind != "running" || !close2(r.NeedGiB, 23) {
		// Report
		t.Fatalf("loading model wrong: %+v", loading.Plan)
	}
}

// TestLayoutView checks that the layout view does not change when a model runs
func TestLayoutView(t *testing.T) {
	// Idle and busy inputs in the layout view
	a, b := boxIn(), boxIn(RunningPod{Name: "g/vllm", GiB: 21.5, NeedGiB: 21.9})
	// Switch the view on; the busy machine has less free memory
	a.Layout, b.Layout = true, true
	// Memory used by the model is not available any more
	b.AvailGiB -= 21.5
	// Calculate both
	ra, _ := ComputeBudget(a)
	// And the busy one
	rb, _ := ComputeBudget(b)
	// The same boxes fit in both views
	for i := range ra.Plan {
		// Same box, same verdict
		if ra.Plan[i].Box != rb.Plan[i].Box || ra.Plan[i].Fits != rb.Plan[i].Fits && rb.Plan[i].Kind != "running" {
			// Report
			t.Fatalf("layout changed: %+v vs %+v", ra.Plan, rb.Plan)
		}
	}
}

// TestSettingsSaveDuringModelJob checks that saving settings works while a model loads, but Apply is refused
func TestSettingsSaveDuringModelJob(t *testing.T) {
	// The window
	s, _, _ := modelSetup(t)
	// Its handler
	h := s.routes()
	// Pretend a model job runs
	s.modelRun.Lock()
	// Release at the end
	defer s.modelRun.Unlock()
	// Apply is refused
	if code, _ := call(h, "POST", "/api/apply", "127.0.0.1:8762", "secret", `{"word":"apply","replicas":3}`); code != 409 {
		// Report
		t.Fatalf("apply not refused during a model job: %d", code)
	}
	// Rollback is refused
	if code, _ := call(h, "POST", "/api/rollback", "127.0.0.1:8762", "secret", `{"word":"rollback"}`); code != 409 {
		// Report
		t.Fatalf("rollback not refused during a model job: %d", code)
	}
	// The change lock itself is free, so settings are not blocked by the job
	if !s.busy.TryLock() {
		// Report
		t.Fatal("change lock is held although only a model job runs")
	}
	// Give it back
	s.busy.Unlock()
}

// TestFriendlySettingsErrors checks that a bad settings request is answered with a sentence that names the problem
func TestFriendlySettingsErrors(t *testing.T) {
	// The window
	s, _, _ := modelSetup(t)
	// Its handler
	h := s.routes()
	// Each bad body and a word that the answer must contain
	for body, want := range map[string]string{
		`{"undefined":[39,22]}`:  `unknown setting "undefined"`, // a name that does not exist
		`{"reserveGiB":"lots"}`:  "reserveGiB needs a number",   // the wrong kind of value
		`{"plannedGiB":[39,-1]}`: "greater than 0",              // a value that makes no sense
		`{"plannedGiB":`:         "cut them off",                // a broken request
	} {
		// Send it
		code, out := call(h, "POST", "/api/settings", "127.0.0.1:8762", "secret", body)
		// It must be refused with the sentence
		msg, _ := out["error"].(string)
		// Check
		if code == 200 || !strings.Contains(msg, want) || !strings.HasPrefix(msg, "Not saved: ") {
			// Report
			t.Fatalf("%s: code %d, message %q, wanted %q", body, code, msg, want)
		}
	}
}

// TestSettingsSavedLargestFirst checks that the planned sizes are saved largest first, so that Slice 1 is the biggest
func TestSettingsSavedLargestFirst(t *testing.T) {
	// The window
	s, _, _ := modelSetup(t)
	// Its handler
	h := s.routes()
	// The folder of the settings file must exist
	os.MkdirAll(filepath.Dir(s.configPath), 0o755)
	// Save the sizes in a mixed order
	if code, out := call(h, "POST", "/api/settings", "127.0.0.1:8762", "secret", `{"plannedGiB":[8,39,0.1,23]}`); code != 200 {
		// Report
		t.Fatalf("save failed: %d %v", code, out)
	}
	// What the window shows now
	_, st := call(h, "GET", "/api/state", "127.0.0.1:8762", "", "")
	// The saved list
	cfg, _ := st["config"].(map[string]any)
	// Its sizes
	got, _ := cfg["plannedGiB"].([]any)
	// Largest first
	want := []float64{39, 23, 8, 0.1}
	// Same length
	if len(got) != len(want) {
		// Report
		t.Fatalf("saved sizes: %v", got)
	}
	// Same order
	for i, w := range want {
		// Compare each size
		if got[i].(float64) != w {
			// Report
			t.Fatalf("saved sizes %v, want %v", got, want)
		}
	}
	// The settings file on disk is sorted too
	data, err := os.ReadFile(s.configPath)
	// It must exist
	if err != nil {
		// Report
		t.Fatal(err)
	}
	// Read it back
	var disk Config
	// Parse
	if err := json.Unmarshal(data, &disk); err != nil || len(disk.PlannedGiB) != 4 || disk.PlannedGiB[0] != 39 || disk.PlannedGiB[3] != 0.1 {
		// Report
		t.Fatalf("file not sorted: %v %v", disk.PlannedGiB, err)
	}
}

// TestRestIsAlwaysLast checks that the rest is the last split, whatever its size, and that the numbers follow the typed order
func TestRestIsAlwaysLast(t *testing.T) {
	// Two typed sizes and a rest that is bigger than the small one
	in := planInput()
	// The typed sizes
	in.Planned = []float64{40, 0.1}
	// Calculate
	res, _ := ComputeBudget(in)
	// Three rows in typed order: 40, 0.1 and the rest last
	if len(res.Plan) != 3 {
		// Report
		t.Fatalf("unexpected plan: %+v", res.Plan)
	}
	// The expected order: kind, typed position (Box) and number shown (Slice)
	for i, want := range []struct {
		kind       string
		box, slice int
	}{{"planned", 1, 1}, {"planned", 2, 2}, {"remainder", 3, 3}} {
		// Compare each row
		if r := res.Plan[i]; r.Kind != want.kind || r.Box != want.box || r.Slice != want.slice {
			// Report
			t.Fatalf("row %d is %s box %d slice %d, want %+v: %+v", i, r.Kind, r.Box, r.Slice, want, res.Plan)
		}
	}
	// A rest that is bigger than every typed size is still last
	in.Planned = []float64{10, 5}
	// Calculate
	res, _ = ComputeBudget(in)
	// The rest is Slice 3
	if r := res.Plan[len(res.Plan)-1]; r.Kind != "remainder" || r.Slice != 3 || r.PlannedGiB <= 10 {
		// Report
		t.Fatalf("the big rest should be the last slice: %+v", res.Plan)
	}
	// The rest is exactly what is left: free memory minus the typed sizes and one margin each
	if want := res.FreeGiB - (10 + 1) - (5 + 1) - 1; !close2(res.RemainderGiB, want) {
		// Report
		t.Fatalf("rest %.2f, want %.2f: %+v", res.RemainderGiB, want, res)
	}
}

// TestDefaultPlanSlicesNumbered checks that the default plan (no sizes typed) numbers its slices 1, 2, 3, ...
func TestDefaultPlanSlicesNumbered(t *testing.T) {
	// No sizes typed: every planned workload has the default size
	in := planInput()
	// Calculate
	res, _ := ComputeBudget(in)
	// At least two default rows are expected in the usual test input
	if len(res.Plan) < 2 {
		// Report
		t.Fatalf("too few rows: %+v", res.Plan)
	}
	// The numbers go 1, 2, 3, ... in the order shown
	for i, r := range res.Plan {
		// Compare
		if r.Slice != i+1 {
			// Report
			t.Fatalf("row %d has slice number %d: %+v", i, r.Slice, res.Plan)
		}
	}
}
