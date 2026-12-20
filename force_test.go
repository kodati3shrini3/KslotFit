// Step G-13: unit tests for Force load and the memory alarm
// Simple description: proves that Force load is offered only when the green limit alone refuses a model
// and the ceiling holds, that the force route needs its own word, and that the alarm sounds only while
// a model loads or unloads and memory is low.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"encoding/json" // json turns an answer into text to search in
	"os"            // os writes the fake process files
	"path/filepath" // filepath builds their paths
	"strconv"       // strconv writes the numbers of the fake files
	"strings"       // strings looks into the texts
	"testing"       // testing is the Go unit test framework
)

// deskState is a big unified-memory machine: 121.7 GiB pool, 2 slots of which 1 is used
func deskState() State {
	// The pool, the slots and one small running workload
	return State{PoolGiB: 121.7, Replicas: 2, SlotsInUse: 1, Pods: []GpuPod{{Namespace: "cache", Name: "cache-abc-1", UID: "u9", Phase: "Running", Slots: 1, MemGiB: 0.2}}}
}

// deskBudget is the memory picture with the given amount in use (the green room and the reserve room follow from it)
func deskBudget(cfg Config, usedGiB float64) BudgetResult {
	// The pool of deskState
	pool := 121.7
	// The two rooms as the budget calculates them
	green, reserve := cfg.GreenPercent/100*pool-usedGiB, pool-usedGiB-cfg.ReserveGiB
	// The result
	b := BudgetResult{UsedGiB: usedGiB, UsedPercent: 100 * usedGiB / pool, RoomGreenGiB: green, RoomReserveGiB: reserve, FreeGiB: green}
	// The stricter room is what new pods may use
	if reserve < green {
		// The reserve decides
		b.FreeGiB = reserve
	}
	// The zone
	b.Zone = zoneOf(b.UsedPercent, cfg.GreenPercent, cfg.RedPercent)
	// Done
	return b
}

// TestForceBand checks the three zones with the real numbers: safe (normal Load), force band (red button), too big (no button)
func TestForceBand(t *testing.T) {
	// Default settings: green 70, red 80, reserve 20, margin 0.5, overhead 7 percent
	cfg := defaultConfig()
	// A stopped model with the given need
	mk := func(need float64) []Model {
		return []Model{{Name: "big", State: "stopped", Setting: need / 121.7, NeedGiB: need}}
	}
	// Zone 1: a model that fits under green loads normally and needs no force
	ms := mk(30)
	// Judge it
	applyCanLoad(cfg, deskState(), deskBudget(cfg, 21), ms, "")
	// A normal load, no force
	if !ms[0].CanLoad || ms[0].CanForce {
		// Report
		t.Fatalf("zone 1: want a normal load without force, got can=%v force=%v", ms[0].CanLoad, ms[0].CanForce)
	}
	// Zone 2: 64 GiB with 21 GiB in use: 64.5 GiB is just over the 64.2 GiB room under green; with 7 percent overhead the machine ends at 90.0 GiB, under the ceiling of 97.4 GiB
	ms = mk(64)
	// Judge it
	applyCanLoad(cfg, deskState(), deskBudget(cfg, 21), ms, "")
	// Refused normally, forced allowed, with the numbers in plain words
	if ms[0].CanLoad || !ms[0].CanForce || !strings.Contains(ms[0].ForceNote, "90.0 GiB") || !strings.Contains(ms[0].ForceNote, "97.4 GiB") || !strings.Contains(ms[0].ForceNote, "7% overhead") {
		// Report
		t.Fatalf("zone 2: want force offered with numbers, got can=%v force=%v note=%q", ms[0].CanLoad, ms[0].CanForce, ms[0].ForceNote)
	}
	// Zone 3: 73 GiB with 21 GiB in use needs 78.1 GiB with the overhead and would end at 99.6 GiB: over the ceiling, so no button, and the reason says how much to free
	ms = mk(73)
	// Judge it
	applyCanLoad(cfg, deskState(), deskBudget(cfg, 21), ms, "")
	// No force, and the reason says why
	if ms[0].CanForce || !strings.Contains(ms[0].WhyNot, "Force load is not offered") || !strings.Contains(ms[0].WhyNot, "99.6 GiB") || !strings.Contains(ms[0].WhyNot, "Freeing about") {
		// Report
		t.Fatalf("zone 3: want no force and a reason, got force=%v why=%q", ms[0].CanForce, ms[0].WhyNot)
	}
	// Zone 3 with more in use: far over the ceiling
	ms = mk(64)
	// Judge it
	applyCanLoad(cfg, deskState(), deskBudget(cfg, 40), ms, "")
	// No force
	if ms[0].CanForce || !strings.Contains(ms[0].WhyNot, "97.4 GiB") {
		// Report
		t.Fatalf("zone 3b: want no force, got force=%v why=%q", ms[0].CanForce, ms[0].WhyNot)
	}
}

// TestForceOverheadCounts checks that the overhead decides: without it the 73 GiB model would be offered, with it the model is not
func TestForceOverheadCounts(t *testing.T) {
	// Default settings
	cfg := defaultConfig()
	// The model of the measurement
	ms := []Model{{Name: "big", State: "stopped", Setting: 0.6, NeedGiB: 73}}
	// With the overhead: not offered (99.6 GiB after loading)
	applyCanLoad(cfg, deskState(), deskBudget(cfg, 21), ms, "")
	// Check
	if ms[0].CanForce {
		// Report
		t.Fatal("with 7 percent overhead the model must not be offered")
	}
	// Without the overhead it would end at 94.5 GiB: offered
	cfg.ForceOverheadPercent = 0
	// Judge again
	applyCanLoad(cfg, deskState(), deskBudget(cfg, 21), ms, "")
	// Check
	if !ms[0].CanForce || !strings.Contains(ms[0].ForceNote, "94.5 GiB") {
		// Report
		t.Fatalf("without overhead the model must be offered, got force=%v note=%q", ms[0].CanForce, ms[0].ForceNote)
	}
}

// TestForceCeiling checks that the ceiling is the smaller of the red limit and the pool minus the reserve
func TestForceCeiling(t *testing.T) {
	// Default settings
	cfg := defaultConfig()
	// Red 80% of 121.7 = 97.36 is smaller than 121.7 - 20 = 101.7
	if got := forceCeilingGiB(cfg, 121.7); got < 97.3 || got > 97.4 {
		// Report
		t.Fatalf("red limit must decide, got %.2f", got)
	}
	// A red limit of 95% would allow 115.6 GiB, but the reserve keeps 20 GiB free: 101.7
	cfg.RedPercent = 95
	// Compare
	if got := forceCeilingGiB(cfg, 121.7); got < 101.6 || got > 101.8 {
		// Report
		t.Fatalf("reserve must decide, got %.2f", got)
	}
}

// TestForceOnlyOverridesGreen checks that every other refusal still blocks Force load
func TestForceOnlyOverridesGreen(t *testing.T) {
	// Default settings
	cfg := defaultConfig()
	// The model of the example
	mk := func(state string) []Model { return []Model{{Name: "big", State: state, Setting: 0.5, NeedGiB: 64}} }
	// The cases: what changes, and why force must stay off
	cases := []struct {
		name   string       // what is tested
		cfg    Config       // the settings
		st     State        // the state
		holder string       // who holds the lock
		model  string       // the model state
		b      BudgetResult // the memory picture
	}{
		{"no free slot", cfg, State{PoolGiB: 121.7, Replicas: 2, SlotsInUse: 2}, "", "stopped", deskBudget(cfg, 21)},
		{"another action runs", cfg, deskState(), "stop (started 10:00:00)", "stopped", deskBudget(cfg, 21)},
		{"model is unloading", cfg, deskState(), "", "stopping", deskBudget(cfg, 21)},
		{"model is running", cfg, deskState(), "", "running", deskBudget(cfg, 21)},
		{"switched off in the settings", func() Config { c := cfg; c.AllowForceLoad = false; return c }(), deskState(), "", "stopped", deskBudget(cfg, 21)},
	}
	// Run each case
	for _, c := range cases {
		// One model
		ms := mk(c.model)
		// Judge it
		applyCanLoad(c.cfg, c.st, c.b, ms, c.holder)
		// Force must be off
		if ms[0].CanForce {
			// Report
			t.Errorf("%s: Force load must not be offered", c.name)
		}
	}
}

// TestAlarmRules checks when the alarm sounds
func TestAlarmRules(t *testing.T) {
	// Default settings: floor 15 GiB, sound on
	cfg := defaultConfig()
	// The machine
	st := deskState()
	// Not busy: quiet even when memory is low
	if a := memoryAlarm(cfg, st, deskBudget(cfg, 115), false); a.Active {
		// Report
		t.Fatal("no model loads or unloads: the alarm must be quiet")
	}
	// Busy and plenty free (30 GiB): quiet
	if a := memoryAlarm(cfg, st, deskBudget(cfg, 91.7), true); a.Active {
		// Report
		t.Fatalf("30 GiB free is above the floor, got %+v", a)
	}
	// Busy and 8 GiB free: the alarm sounds with the figures in the headline
	a := memoryAlarm(cfg, st, deskBudget(cfg, 113.7), true)
	// Check
	if !a.Active || !strings.Contains(a.Why, "8.0 GiB free (floor 15.0 GiB)") || !a.Sound {
		// Report
		t.Fatalf("8 GiB free must sound the alarm, got %+v", a)
	}
	// The red zone sounds it too, even with the floor met: 82% used leaves 21.9 GiB free
	if a := memoryAlarm(cfg, st, deskBudget(cfg, 99.8), true); !a.Active || !strings.Contains(a.Why, "red zone") {
		// Report
		t.Fatalf("the red zone must sound the alarm, got %+v", a)
	}
	// A floor of 0 switches the alarm off
	cfg.AlarmFloorGiB = 0
	// Quiet
	if a := memoryAlarm(cfg, st, deskBudget(cfg, 118), true); a.Active {
		// Report
		t.Fatal("floor 0 must switch the alarm off")
	}
	// Sound off in the settings: the alarm still shows, without the beep
	cfg = defaultConfig()
	// Switch the sound off
	cfg.AlarmSound = false
	// Check
	if a := memoryAlarm(cfg, st, deskBudget(cfg, 113.7), true); !a.Active || a.Sound {
		// Report
		t.Fatalf("sound off: the band must show without the beep, got %+v", a)
	}
}

// fakeProc writes one fake process folder: its name, its memory in KiB (0 = none, like a kernel thread) and its cgroup text
func fakeProc(t *testing.T, root, pid, name string, kib int, cgroup string) {
	// The folder
	d := filepath.Join(root, pid)
	// Create it
	if err := os.MkdirAll(d, 0o755); err != nil {
		// Report
		t.Fatal(err)
	}
	// The status file
	text := "Name:\t" + name + "\nState:\tS (sleeping)\n"
	// Kernel threads have no VmRSS line
	if kib > 0 {
		// Add the memory line
		text += "VmRSS:\t" + strconv.Itoa(kib) + " kB\n"
	}
	// Write it
	if err := os.WriteFile(filepath.Join(d, "status"), []byte(text), 0o644); err != nil {
		// Report
		t.Fatal(err)
	}
	// The cgroup file
	if err := os.WriteFile(filepath.Join(d, "cgroup"), []byte(cgroup), 0o644); err != nil {
		// Report
		t.Fatal(err)
	}
}

// toJSON turns a value of an answer into text, so that a test can search in it
func toJSON(v any) string {
	// Encode it (an error cannot happen for values that came from JSON)
	b, _ := json.Marshal(v)
	// As text
	return string(b)
}

// TestTopPrograms checks the list: programs add up, pods and kernel threads are left out, small ones are dropped, biggest first
func TestTopPrograms(t *testing.T) {
	// A fake process folder
	root := t.TempDir()
	// Put it in place of the real one
	old := procRoot
	// Put the real one back
	t.Cleanup(func() { procRoot = old })
	// Use the fake one
	procRoot = root
	// Two processes of one program: 2 GiB + 1 GiB
	fakeProc(t, root, "101", "browser", 2*1024*1024, "0::/user.slice/app.scope\n")
	// The second process of the same program
	fakeProc(t, root, "102", "browser", 1*1024*1024, "0::/user.slice/app.scope\n")
	// A model process inside a pod: not an "other program"
	fakeProc(t, root, "201", "python3", 50*1024*1024, "0::/kubepods.slice/kubepods-burstable.slice/pod1\n")
	// A kernel thread: no memory of its own
	fakeProc(t, root, "2", "kthreadd", 0, "0::/\n")
	// A tiny program: below 0.1 GiB
	fakeProc(t, root, "301", "tiny", 1000, "0::/user.slice\n")
	// A middle one: 0.5 GiB
	fakeProc(t, root, "401", "editor", 512*1024, "0::/user.slice\n")
	// Read the list
	got := topPrograms(8)
	// Two programs, biggest first
	if len(got) != 2 || got[0].Name != "browser" || got[0].GiB < 2.99 || got[0].GiB > 3.01 || got[1].Name != "editor" {
		// Report
		t.Fatalf("unexpected list: %+v", got)
	}
	// The limit cuts the list
	if one := topPrograms(1); len(one) != 1 || one[0].Name != "browser" {
		// Report
		t.Fatalf("limit not applied: %+v", one)
	}
}

// TestAlarmSettings checks the new settings: defaults and the check of the floor
func TestAlarmSettings(t *testing.T) {
	// Defaults
	cfg := defaultConfig()
	// Force on, overhead 7 percent, sound on, floor 15
	if !cfg.AllowForceLoad || !cfg.AlarmSound || cfg.AlarmFloorGiB != 15 || cfg.ForceOverheadPercent != 7 {
		// Report
		t.Fatalf("unexpected defaults: %v %v %v %v", cfg.AllowForceLoad, cfg.AlarmSound, cfg.AlarmFloorGiB, cfg.ForceOverheadPercent)
	}
	// A negative floor is refused
	cfg.AlarmFloorGiB = -1
	// Check
	if cfg.validate() == nil {
		// Report
		t.Fatal("a negative floor must be refused")
	}
	// An absurd floor is refused
	cfg.AlarmFloorGiB = 5000
	// Check
	if cfg.validate() == nil {
		// Report
		t.Fatal("an absurd floor must be refused")
	}
	// An overhead above 50 percent or below 0 is refused
	cfg = defaultConfig()
	// Too big
	cfg.ForceOverheadPercent = 60
	// Check
	if cfg.validate() == nil {
		// Report
		t.Fatal("an overhead of 60 percent must be refused")
	}
	// Negative
	cfg.ForceOverheadPercent = -1
	// Check
	if cfg.validate() == nil {
		// Report
		t.Fatal("a negative overhead must be refused")
	}
	// Zero (alarm off) is fine
	cfg = defaultConfig()
	// Alarm off
	cfg.AlarmFloorGiB = 0
	// Check
	if err := cfg.validate(); err != nil {
		// Report
		t.Fatalf("floor 0 must be allowed: %v", err)
	}
}

// TestForceRoute walks through the window: the normal load is refused by the green limit, the force route needs its own word, then loads and is logged
func TestForceRoute(t *testing.T) {
	// The window with the model cluster
	s, mc, _ := modelSetup(t)
	// Its handler
	h := s.routes()
	// The address and the token the window itself uses (no literal copies in the test)
	host, tok := defaultConfig().ListenAddress, s.token
	// The stopped model of the pretend cluster (the one with no pod wanted)
	name := ""
	// Look through the models
	for n, r := range mc.replicas {
		// The stopped one
		if r == 0 {
			// Keep its name
			name = n
		}
	}
	// Make the load work: ready at once
	mc.readyAfter, mc.podsGone = 1, 1
	// A very small green limit: every model is refused by green alone; the red limit and the reserve still leave a ceiling
	s.cfg.GreenPercent, s.cfg.RedPercent, s.cfg.ReserveGiB = 1, 100, 1
	// The normal load is refused
	if code, _ := call(h, "POST", "/api/model-load", host, tok, `{"word":"load","name":"`+name+`"}`); code != 409 {
		// Report
		t.Fatalf("the normal load must be refused by green, got %d", code)
	}
	// The state offers Force load for the model
	_, st := call(h, "GET", "/api/state", host, tok, "")
	// Find the stopped model
	found := false
	// Look at every model
	for _, m := range st["models"].([]any) {
		// The model as a map
		mm := m.(map[string]any)
		// The stopped one
		if mm["name"] == name {
			// Force must be offered with a note
			found = mm["canForce"] == true && strings.Contains(mm["forceNote"].(string), "ceiling")
		}
	}
	// Check
	if !found {
		// Report
		t.Fatalf("the state must offer Force load for the stopped model: %v", st["models"])
	}
	// The check for a forced load is allowed and shows the ceiling line
	_, ck := call(h, "GET", "/api/model-check?action=force&name="+name, host, tok, "")
	// Check
	if ck["allowed"] != true || !strings.Contains(toJSON(ck["checks"]), "Ceiling for a forced load") {
		// Report
		t.Fatalf("force check wrong: %v", ck)
	}
	// The force route refuses the word of a normal load
	if code, _ := call(h, "POST", "/api/model-force", host, tok, `{"word":"load","name":"`+name+`"}`); code != 400 {
		// Report
		t.Fatalf("wrong word: %d", code)
	}
	// And needs the secret like every change
	if code, _ := call(h, "POST", "/api/model-force", host, "", `{"word":"force","name":"`+name+`"}`); code != 403 {
		// Report
		t.Fatalf("no secret: %d", code)
	}
	// Switched off in the settings: refused
	s.cfg.AllowForceLoad = false
	// Check
	if code, _ := call(h, "POST", "/api/model-force", host, tok, `{"word":"force","name":"`+name+`"}`); code != 409 {
		// Report
		t.Fatalf("force switched off must be refused, got %d", code)
	}
	// Switched on again
	s.cfg.AllowForceLoad = true
	// The forced load starts
	code, out := call(h, "POST", "/api/model-force", host, tok, `{"word":"force","name":"`+name+`"}`)
	// Check
	if code != 200 || out["started"] != true {
		// Report
		t.Fatalf("force load not started: %d %v", code, out)
	}
	// Wait for the job
	waitJob(t, s)
	// The cluster was asked for one pod
	if len(mc.scaled) != 1 || mc.scaled[0] != name+"=1" {
		// Report
		t.Fatalf("scaled: %v", mc.scaled)
	}
	// The job says it was forced, and its log starts with the warning
	_, st = call(h, "GET", "/api/state", host, tok, "")
	// The job
	j, _ := st["job"].(map[string]any)
	// Check
	if j == nil || j["forced"] != true || !strings.Contains(toJSON(j["lines"]), "FORCED LOAD") {
		// Report
		t.Fatalf("the job must say it was forced: %v", j)
	}
	// The audit log names the forced load with its numbers
	raw, _ := os.ReadFile(s.cfg.LogFile)
	// Check
	if !strings.Contains(string(raw), "action=force-load-model model="+name+" used-after=") || !strings.Contains(string(raw), "ceiling=") {
		// Report
		t.Fatalf("the audit log must name the forced load: %s", raw)
	}
}
