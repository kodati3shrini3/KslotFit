// Step G-10.2: unit tests for the plan (per-slot sizes), the automatic ceiling and the removed spare setting
// Simple description: proves the plan arithmetic with the user's own examples, the automatic ceiling,
// that old settings files with spareSlots still load, and the planned-size warning.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"net/url"       // net/url packs typed values into an address
	"os"            // os writes the temporary settings files
	"path/filepath" // filepath builds their paths
	"strings"       // strings checks texts
	"testing"       // testing is the Go unit test framework
)

// planInput returns a DGX Spark with nothing running: 19.9 GiB used by other programs, 65.3 GiB free for workloads
func planInput() BudgetInput {
	// Return one filled input that each test adjusts
	return BudgetInput{
		MarginGiB: 1,                                     // the margin the old expectations were written for
		PoolGiB:   121.7, Unified: true, AvailGiB: 101.8, // 19.9 GiB in use by other programs
		ReserveGiB: 20, GreenPercent: 70, RedPercent: 80, // the agreed limits
		PerPodGiB: 7, SlotsInUse: 0, CurrentReplicas: 2, // default size and current slots
		Ceiling: 0, HardMax: 6, // automatic ceiling, hard maximum 6
	}
}

// TestPlanUserExample checks the example 27+1, 8+1 and the remainder as the third slot
func TestPlanUserExample(t *testing.T) {
	// Two typed sizes
	in := planInput()
	// The sizes
	in.Planned = []float64{27, 8}
	// Run the calculation
	res, err := ComputeBudget(in)
	// It must not fail
	if err != nil {
		// Stop with the error
		t.Fatal(err)
	}
	// Free memory is about 65.3 GiB; 28 + 9 = 37 are planned; the rest minus its margin is the third slot
	if !close2(res.FreeGiB, 65.3) || res.ExtraPods != 3 || res.FitTotal != 3 || !close2(res.RemainderGiB, 27.3) {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
	// The ceiling is automatic, so the proposal is what fits (3, below the hard maximum 6)
	if !res.Auto || res.Proposed != 3 || res.Suggested != 3 {
		// Report the wrong values
		t.Fatalf("unexpected ceiling: %+v", res)
	}
	// Three rows: two planned and the remainder (shown in size order, so the remainder is not necessarily last)
	if rem := rowByBox(res, 3); len(res.Plan) != 3 || rem.Kind != "remainder" || !rem.Fits {
		// Report the wrong plan
		t.Fatalf("unexpected plan: %+v", res.Plan)
	}
}

// TestPlanBigModelsRunning checks both big models running: their headroom leaves no room for a third slot
func TestPlanBigModelsRunning(t *testing.T) {
	// Both models run: 63 GiB used on top of the 19.9 GiB of other programs
	in := planInput()
	// The system reports less available memory
	in.AvailGiB = 101.8 - 63
	// The measured sizes
	in.Running = []RunningPod{{Name: "a/apertus", GiB: 34.2}, {Name: "b/qwen", GiB: 28.8}}
	// Two slots are in use
	in.SlotsInUse = 2
	// Planned sizes copied from the measured ones (what the pre-fill does)
	in.Planned = []float64{34.2, 28.8}
	// Run the calculation
	res, _ := ComputeBudget(in)
	// Green room is about 2.3 GiB; the two margins take 2 GiB; 0.3 GiB is left: no extra slot
	if res.ExtraPods != 0 || res.FitTotal != 2 || res.Proposed != 2 || res.RemainderGiB != 0 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
	// Both running rows are matched to their planned size and keep only the margin as headroom
	if len(res.Plan) < 2 || !close2(res.Plan[0].NeedGiB, 1) || !close2(res.Plan[1].NeedGiB, 1) || res.Plan[0].PlannedGiB != 34.2 {
		// Report the wrong rows
		t.Fatalf("unexpected plan: %+v", res.Plan)
	}
}

// TestPlanRunningBiggerThanSizes checks that a workload bigger than every planned size is flagged
func TestPlanRunningBiggerThanSizes(t *testing.T) {
	// One model of 34.2 GiB runs and the plan holds 30 only
	in := planInput()
	// Memory in use grows by the model
	in.AvailGiB = 101.8 - 34.2
	// The running model
	in.Running = []RunningPod{{Name: "a/apertus", GiB: 34.2}}
	// One slot in use
	in.SlotsInUse = 1
	// A too small planned size
	in.Planned = []float64{30}
	// Run the calculation
	res, _ := ComputeBudget(in)
	// The running row (boxes come in order, so it is not the first row) carries the remark and only the margin as headroom
	var run PlanRow
	// Find it
	for _, r := range res.Plan {
		// The running row
		if r.Kind == "running" {
			// Keep it
			run = r
		}
	}
	// Check it
	if run.Note == "" || !close2(run.NeedGiB, 1) || run.Box != 0 {
		// Report the wrong row
		t.Fatalf("unexpected plan: %+v", res.Plan)
	}
}

// TestPlanSkipsWhatDoesNotFit checks that a big size that does not fit is skipped while a small one counts
func TestPlanSkipsWhatDoesNotFit(t *testing.T) {
	// 20 GiB are free after the reserve rules
	in := planInput()
	// Hold back memory so that only 20 GiB remain
	in.HeldBackGiB = 45.3
	// A big and a small planned size
	in.Planned = []float64{50, 5}
	// Run the calculation
	res, _ := ComputeBudget(in)
	// The skipped row points to the remainder slot
	if !strings.Contains(res.Plan[0].Note, "last slot") {
		// Report the missing hint
		t.Fatalf("skipped row has no hint: %+v", res.Plan[0])
	}
	// The 50 does not fit, the 5 (+1) does, and the rest (14, minus its margin) is the remainder slot
	if !close2(res.FreeGiB, 20) || res.ExtraPods != 2 || res.Plan[0].Fits || !res.Plan[1].Fits || !close2(res.RemainderGiB, 13) {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
}

// TestPlanNoRemainderWithoutTypedSizes checks that the default mode keeps the old behaviour: no remainder slot
func TestPlanNoRemainderWithoutTypedSizes(t *testing.T) {
	// Default size 7 + 1 margin in 65.3 GiB: 8 workloads fit (64 GiB), 1.3 GiB are left
	in := planInput()
	// Run the calculation
	res, _ := ComputeBudget(in)
	// Eight extra slots, no remainder slot, and the calculated ceiling is capped at the hard maximum
	if res.ExtraPods != 8 || res.RemainderGiB != 0 || res.Suggested != 6 || res.Proposed != 6 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
	// With 32 GiB per workload only one fits, and there is still no remainder slot
	in.PerPodGiB = 32
	// Run again
	res, _ = ComputeBudget(in)
	// One slot
	if res.ExtraPods != 1 || res.Proposed != 1 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
}

// TestCeilingCapAndAuto checks the typed cap against the automatic ceiling
func TestCeilingCapAndAuto(t *testing.T) {
	// Eight slots fit in memory
	in := planInput()
	// A typed cap of 3
	in.Ceiling = 3
	// Run the calculation
	res, _ := ComputeBudget(in)
	// The proposal stops at the cap, the calculated ceiling shows what memory allows, and the ceiling is not automatic
	if res.Auto || res.Proposed != 3 || res.Suggested != 6 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
	// Automatic: the proposal follows memory up to the hard maximum
	in.Ceiling = 0
	// Run again
	res, _ = ComputeBudget(in)
	// Automatic ceiling
	if !res.Auto || res.Proposed != 6 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
}

// TestOverCommittedPlan checks that nothing fits and nothing breaks when memory is already over the limit
func TestOverCommittedPlan(t *testing.T) {
	// A machine like the 32 GiB example with 19 GiB used by other programs
	in := BudgetInput{MarginGiB: 1, PoolGiB: 32, Unified: true, AvailGiB: 13, ReserveGiB: 20, GreenPercent: 70, RedPercent: 80, PerPodGiB: 7, Planned: []float64{5}, HardMax: 6}
	// Run the calculation
	res, err := ComputeBudget(in)
	// No error, no room
	if err != nil || !res.OverCommitted || res.ExtraPods != 0 || res.Proposed != 0 || res.RemainderGiB != 0 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v %v", res, err)
	}
}

// TestPlannedSizeMustBePositive checks the refusal of a zero or negative size
func TestPlannedSizeMustBePositive(t *testing.T) {
	// A bad size
	in := planInput()
	// Zero is refused
	in.Planned = []float64{8, 0}
	// Run the calculation
	if _, err := ComputeBudget(in); err == nil {
		// Report the missing refusal
		t.Fatal("a planned size of 0 must be refused")
	}
}

// TestCheckTargetAutomatic checks the refusal texts for the automatic ceiling and for a typed cap
func TestCheckTargetAutomatic(t *testing.T) {
	// Automatic ceiling, hard maximum 6, memory fits 8
	in := planInput()
	// Run the calculation
	res, _ := ComputeBudget(in)
	// 7 slots are above the hard maximum
	err := CheckTarget(in, res, 7)
	// The reason names the maximum
	if err == nil || !strings.Contains(err.Error(), "hardMaxSlots") {
		// Report the wrong refusal
		t.Fatalf("unexpected: %v", err)
	}
	// 5 slots are allowed
	if err := CheckTarget(in, res, 5); err != nil {
		// Report the wrong refusal
		t.Fatalf("5 slots must be allowed: %v", err)
	}
	// A typed cap of 3 refuses 4 with the old wording
	in.Ceiling = 3
	// Same memory
	err = CheckTarget(in, res, 4)
	// The reason names the ceiling
	if err == nil || !strings.Contains(err.Error(), "ceiling is 3") {
		// Report the wrong refusal
		t.Fatalf("unexpected: %v", err)
	}
}

// TestDefaultsAreAutomatic checks the new defaults
func TestDefaultsAreAutomatic(t *testing.T) {
	// The defaults
	cfg := defaultConfig()
	// Automatic ceiling and an empty, not null, list of sizes
	if cfg.SlotCeiling != 0 || cfg.PlannedGiB == nil || len(cfg.PlannedGiB) != 0 {
		// Report the wrong defaults
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

// TestOldSettingsFileWithSpareSlotsLoads checks that the removed spareSlots setting does not break an old file
func TestOldSettingsFileWithSpareSlotsLoads(t *testing.T) {
	// A file as an older KslotFit wrote it: a ceiling of 3, perPodGiB 32 and the removed spareSlots
	path := filepath.Join(t.TempDir(), "kslotfit.json")
	// Write it
	if err := os.WriteFile(path, []byte(`{"slotCeiling":3,"perPodGiB":32,"spareSlots":1}`), 0o644); err != nil {
		// Stop with the error
		t.Fatal(err)
	}
	// Load it
	cfg, fromFile, err := loadConfig(path)
	// It must load, keep the values and ignore spareSlots
	if err != nil || !fromFile || cfg.SlotCeiling != 3 || cfg.PerPodGiB != 32 || cfg.PlannedGiB == nil {
		// Report the problem
		t.Fatalf("old file did not load: %+v %v", cfg, err)
	}
	// A file with a null list and an automatic ceiling loads as well
	if err := os.WriteFile(path, []byte(`{"slotCeiling":0,"plannedGiB":null}`), 0o644); err != nil {
		// Stop with the error
		t.Fatal(err)
	}
	// Load it
	cfg, _, err = loadConfig(path)
	// Automatic ceiling and an empty list
	if err != nil || cfg.SlotCeiling != 0 || cfg.PlannedGiB == nil {
		// Report the problem
		t.Fatalf("null list did not load: %+v %v", cfg, err)
	}
	// An unknown name is still refused, so typing mistakes are caught
	if err := os.WriteFile(path, []byte(`{"slotCelling":3}`), 0o644); err != nil {
		// Stop with the error
		t.Fatal(err)
	}
	// Load it
	if _, _, err := loadConfig(path); err == nil {
		// Report the missing refusal
		t.Fatal("an unknown setting name must be refused")
	}
}

// TestPlannedGiBValidation checks the list of sizes
func TestPlannedGiBValidation(t *testing.T) {
	// Good sizes pass
	cfg := defaultConfig()
	// Three sizes
	cfg.PlannedGiB = []float64{27, 8, 3.5}
	// Valid
	if err := cfg.validate(); err != nil {
		// Report the problem
		t.Fatal(err)
	}
	// A negative size is refused
	cfg.PlannedGiB = []float64{27, -1}
	// Invalid
	if err := cfg.validate(); err == nil {
		// Report the missing refusal
		t.Fatal("a negative size must be refused")
	}
	// A negative ceiling is refused, zero is automatic
	cfg = defaultConfig()
	// Negative
	cfg.SlotCeiling = -1
	// Invalid
	if err := cfg.validate(); err == nil {
		// Report the missing refusal
		t.Fatal("a negative ceiling must be refused")
	}
}

// TestWarningWithPlannedSizes checks that the warning follows the biggest planned size
func TestWarningWithPlannedSizes(t *testing.T) {
	// A running workload of 34.2 GiB
	st := State{Pods: []GpuPod{{Namespace: "a", Name: "x", Phase: "Running", MemGiB: 34.2}}}
	// Sizes that are too small
	cfg := defaultConfig()
	// The biggest planned size is 30
	cfg.PlannedGiB = []float64{8, 30}
	// The warning names plannedGiB and the biggest size
	w := perPodGuessWarning(cfg, st)
	// Check the text
	if !strings.Contains(w, "plannedGiB") || !strings.Contains(w, "30 GiB") || !strings.Contains(w, "34.2 GiB") {
		// Report the wrong text
		t.Fatalf("unexpected warning: %q", w)
	}
	// A size that holds the workload: no warning
	cfg.PlannedGiB = []float64{8, 35}
	// No warning
	if w := perPodGuessWarning(cfg, st); w != "" {
		// Report the unwanted warning
		t.Fatalf("unexpected warning: %q", w)
	}
}

// TestRunningPodsList checks that only running workloads with measured memory enter the plan
func TestRunningPodsList(t *testing.T) {
	// Three pods: running with memory, running without, pending
	st := State{Pods: []GpuPod{{Namespace: "a", Name: "x", Phase: "Running", MemGiB: 10}, {Namespace: "a", Name: "y", Phase: "Running"}, {Namespace: "a", Name: "z", Phase: "Pending", MemGiB: 5}}}
	// The list
	got := runningPods(st)
	// Only the first one
	if len(got) != 1 || got[0].Name != "a/x" || got[0].GiB != 10 {
		// Report the wrong list
		t.Fatalf("unexpected list: %+v", got)
	}
}

// TestPlanEndpoint checks the read-only plan answer used by the helper in Settings
func TestPlanEndpoint(t *testing.T) {
	// A test server with a pretend cluster
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Ask for the plan of two typed sizes
	code, out := call(h, "GET", "/api/plan?sizes=5,3", "127.0.0.1:8762", "secret", "")
	// The answer must carry a budget with the plan and no error
	bu, _ := out["budget"].(map[string]any)
	// Check the answer
	if code != 200 || out["error"] != "" || bu == nil || bu["Plan"] == nil {
		// Report the wrong answer
		t.Fatalf("plan answer wrong: %d %v", code, out)
	}
	// The rows must carry the memory left after each row
	rows, _ := bu["Plan"].([]any)
	// At least the running pod and the two sizes
	if len(rows) < 3 {
		// Report the short plan
		t.Fatalf("plan too short: %v", rows)
	}
	// The first planned row after the running ones must show a left value
	for _, r := range rows {
		// Look at each row
		m, _ := r.(map[string]any)
		// A planned row that fits shows what is left after it
		if m["Kind"] == "planned" && m["Fits"] == true && m["LeftGiB"] == nil {
			// Report the missing field
			t.Fatalf("row without LeftGiB: %v", m)
		}
	}
	// Text instead of a number is answered with an error text, not a crash
	if _, bad := call(h, "GET", "/api/plan?sizes=5,x", "127.0.0.1:8762", "secret", ""); bad["error"] == "" {
		// Report the missing error
		t.Fatalf("bad size not refused: %v", bad)
	}
	// Zero is refused as well
	if _, bad := call(h, "GET", "/api/plan?sizes=0", "127.0.0.1:8762", "secret", ""); bad["error"] == "" {
		// Report the missing error
		t.Fatalf("zero not refused: %v", bad)
	}
	// An empty list is allowed: the default size applies
	if _, ok := call(h, "GET", "/api/plan?sizes=", "127.0.0.1:8762", "secret", ""); ok["error"] != "" {
		// Report the wrong refusal
		t.Fatalf("empty list refused: %v", ok)
	}
	// Other typed slot settings count: with a reserve as big as the pool no size fits
	_, full := call(h, "GET", "/api/plan?sizes=5&settings="+url.QueryEscape(`{"reserveGiB":120}`), "127.0.0.1:8762", "secret", "")
	// The budget of that answer
	fb, _ := full["budget"].(map[string]any)
	// No extra slot may fit
	if fb == nil || fb["ExtraPods"] != 0.0 {
		// Report the ignored value
		t.Fatalf("typed reserve was ignored: %v", full)
	}
	// Any other setting is refused
	if _, bad := call(h, "GET", "/api/plan?sizes=5&settings="+url.QueryEscape(`{"logFile":"x"}`), "127.0.0.1:8762", "secret", ""); bad["error"] == "" {
		// Report the accepted setting
		t.Fatal("a setting that has nothing to do with slots was accepted")
	}
	// The endpoint is read-only and local only: a foreign host is refused
	if code, _ := call(h, "GET", "/api/plan?sizes=5", "evil.example:8762", "", ""); code != 403 {
		// Report the open door
		t.Fatalf("foreign host got code %d", code)
	}
}

// TestPlanLeftGiB checks the memory left after each row (65.3 GiB free: 27+1 leaves 37.3, 8+1 leaves 28.3)
func TestPlanLeftGiB(t *testing.T) {
	// Two typed sizes
	in := planInput()
	// The sizes
	in.Planned = []float64{27, 8}
	// Run the calculation
	res, _ := ComputeBudget(in)
	// The two planned rows and the remainder (found by their position in the typed list, because the rows are shown in size order)
	if len(res.Plan) != 3 || !close2(rowByBox(res, 1).LeftGiB, 37.3) || !close2(rowByBox(res, 2).LeftGiB, 28.3) || rowByBox(res, 3).LeftGiB != 0 {
		// Report the wrong values
		t.Fatalf("unexpected left values: %+v", res.Plan)
	}
}

// TestMarginSetting checks that the margin is a setting: default half a GiB, used by the plan, refused when out of range
func TestMarginSetting(t *testing.T) {
	// The default settings carry half a GiB
	if d := defaultConfig(); d.MarginGiB != 0.5 || d.validate() != nil {
		// Report
		t.Fatalf("default margin %v, validate %v", d.MarginGiB, d.validate())
	}
	// A plan with a typed size: the need is the size plus the margin
	in := planInput()
	// One typed size
	in.Planned = []float64{20}
	// Margin 0.5
	in.MarginGiB = 0.5
	// Calculate
	res, err := ComputeBudget(in)
	// It must work
	if err != nil {
		// Stop
		t.Fatal(err)
	}
	// The first row needs 20.5
	if r := rowByBox(res, 1); !close2(r.NeedGiB, 20.5) || !close2(r.MarginGiB, 0.5) {
		// Report
		t.Fatalf("need %.2f margin %.2f, want 20.5 and 0.5", r.NeedGiB, r.MarginGiB)
	}
	// A bigger margin leaves less for the rest
	big := in
	// 2 GiB margin
	big.MarginGiB = 2
	// Calculate
	res2, _ := ComputeBudget(big)
	// The rest shrinks by the extra margin of both rows (1.5 each)
	if !close2(res.RemainderGiB-res2.RemainderGiB, 3) {
		// Report
		t.Fatalf("rest %.2f then %.2f", res.RemainderGiB, res2.RemainderGiB)
	}
	// Out of range is refused, in the calculation and in the settings
	for _, v := range []float64{-0.1, 4.1} {
		// Calculation
		bad := in
		// The value
		bad.MarginGiB = v
		// Refused
		if _, err := ComputeBudget(bad); err == nil {
			// Report
			t.Fatalf("margin %v accepted by the calculation", v)
		}
		// Settings
		c := defaultConfig()
		// The value
		c.MarginGiB = v
		// Refused
		if c.validate() == nil {
			// Report
			t.Fatalf("margin %v accepted by the settings", v)
		}
	}
	// Zero is allowed
	c := defaultConfig()
	// No margin
	c.MarginGiB = 0
	// Accepted
	if c.validate() != nil {
		// Report
		t.Fatal("margin 0 refused")
	}
}

// TestLayoutAgreesWithTheAdvice proves the what-if table and the advice count the same slots while a model sits in the rest, also when its setting asks for more memory than it holds
func TestLayoutAgreesWithTheAdvice(t *testing.T) {
	// A shared pool with a running model that holds 44.3 GiB, whose setting asks for 79 GiB, and two small typed sizes
	in := BudgetInput{PoolGiB: 121.7, Unified: true, AvailGiB: 29.3, ReserveGiB: 20, RunningGiB: 44.3, PerPodGiB: 32, GreenPercent: 80, RedPercent: 80, Running: []RunningPod{{Name: "a/m", GiB: 44.3, NeedGiB: 79}}, Planned: []float64{1, 1}, SlotsInUse: 1, CurrentReplicas: 2, HardMax: 3}
	// The advice
	advice, err := ComputeBudget(in)
	// It must work
	if err != nil {
		// Stop
		t.Fatal(err)
	}
	// The same input for the what-if table
	in.Layout = true
	// The table
	table, err := ComputeBudget(in)
	// It must work
	if err != nil {
		// Stop
		t.Fatal(err)
	}
	// Both must count the same slots
	if advice.FitTotal != 3 || table.FitTotal != advice.FitTotal {
		// Report
		t.Fatalf("advice %d slots, table %d slots", advice.FitTotal, table.FitTotal)
	}
	// Look at the rows of the table
	for _, r := range table.Plan {
		// No slot may be bigger than the whole room (free memory plus what the model holds)
		if r.PlannedGiB > table.FreeGiB+44.3+1e-9 {
			// Report
			t.Errorf("slot %d of %.1f GiB is bigger than the room of %.1f GiB", r.Slice, r.PlannedGiB, table.FreeGiB+44.3)
		}
	}
}
