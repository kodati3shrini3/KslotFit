// Step G-12: unit tests for "Load greyed when there is no room" and the "unloading" state
// Simple description: proves that one shared rule decides whether a model can be loaded now,
// that the reason is said in plain words, and that a model counts as unloading until its pod
// and its GPU memory are gone.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"strings" // strings looks into the reason texts
	"testing" // testing is the Go unit test framework
)

// bigRunning builds a state in which one big workload holds most of the memory pool
func bigRunning() State {
	// A pool of 120 GiB, 2 slots of which 1 is used by a big workload (70 GiB)
	return State{PoolGiB: 120, Replicas: 2, SlotsInUse: 1, Pods: []GpuPod{{Namespace: "big", Name: "big-vllm-abc-1", UID: "u1", Phase: "Running", Slots: 1, MemGiB: 70}}}
}

// TestCanLoadFollowsFreeMemory checks that a big running model greys the Load of another model, and that an unload frees it
func TestCanLoadFollowsFreeMemory(t *testing.T) {
	// Default settings
	cfg := defaultConfig()
	// A stopped model that needs 40 GiB
	ms := []Model{{Name: "other", State: "stopped", Setting: 0.33, NeedGiB: 40}}
	// The big workload leaves only 15 GiB free
	st, b := bigRunning(), BudgetResult{FreeGiB: 15, UsedGiB: 70, UsedPercent: 58}
	// Judge the models
	applyCanLoad(cfg, st, b, ms, "")
	// It must be refused, with the reason in plain words
	if ms[0].CanLoad || !strings.Contains(ms[0].WhyNot, "big holds 70 GiB") || !strings.Contains(ms[0].WhyNot, "15.0 GiB are free") || !strings.Contains(ms[0].WhyNot, "Unload a running model first") {
		// Report
		t.Fatalf("expected a refusal with a plain reason, got %v %q", ms[0].CanLoad, ms[0].WhyNot)
	}
	// After the unload the pool is free again: 100 GiB free, no slot in use
	st2, b2 := State{PoolGiB: 120, Replicas: 2}, BudgetResult{FreeGiB: 100}
	// Judge again
	applyCanLoad(cfg, st2, b2, ms, "")
	// Now it may load, and no reason is left
	if !ms[0].CanLoad || ms[0].WhyNot != "" {
		// Report
		t.Fatalf("expected it to load now, got %v %q", ms[0].CanLoad, ms[0].WhyNot)
	}
}

// TestCanLoadReasons checks the reason for each kind of failure
func TestCanLoadReasons(t *testing.T) {
	// Default settings
	cfg := defaultConfig()
	// A stopped model of 10 GiB, plenty of memory
	base := Model{Name: "x", State: "stopped", Setting: 0.1, NeedGiB: 10}
	// Plenty of room and a free slot
	st, b := State{PoolGiB: 100, Replicas: 3, SlotsInUse: 1}, BudgetResult{FreeGiB: 80, UsedGiB: 10, UsedPercent: 10}
	// The table: what changes, and the words that must be in the reason
	cases := []struct {
		name   string       // what is tested
		m      Model        // the model
		st     State        // the state
		b      BudgetResult // the budget
		holder string       // who holds the lock
		want   string       // text that must appear in the reason
	}{
		{"no free slot", base, State{PoolGiB: 100, Replicas: 2, SlotsInUse: 2}, b, "", "every slot is in use"},
		{"green zone left", base, st, BudgetResult{FreeGiB: 80, UsedGiB: 65, UsedPercent: 65}, "", "green memory zone"},
		{"another action runs", base, st, b, "stop (started 10:00:00)", "Wait until it finishes"},
		{"already unloading", Model{Name: "x", State: "stopping", NeedGiB: 10}, st, b, "", "still unloading"},
		{"loading now", Model{Name: "x", State: "starting", NeedGiB: 10}, st, b, "", "is loading"},
		{"running already", Model{Name: "x", State: "running", NeedGiB: 10}, st, b, "", "running already"},
	}
	// Run each case
	for _, c := range cases {
		// One model
		ms := []Model{c.m}
		// Judge it
		applyCanLoad(cfg, c.st, c.b, ms, c.holder)
		// It must be refused with the expected words
		if ms[0].CanLoad || !strings.Contains(ms[0].WhyNot, c.want) || !strings.HasPrefix(ms[0].WhyNot, "Not now: ") {
			// Report
			t.Errorf("%s: got %v %q, want words %q", c.name, ms[0].CanLoad, ms[0].WhyNot, c.want)
		}
	}
	// The plain case loads
	ms := []Model{base}
	// Judge it
	applyCanLoad(cfg, st, b, ms, "")
	// It must be allowed
	if !ms[0].CanLoad {
		// Report
		t.Errorf("plain case refused: %q", ms[0].WhyNot)
	}
}

// TestStoppingState checks when a model with 0 pods wanted still counts as unloading
func TestStoppingState(t *testing.T) {
	// A stopped model with its Deployment name
	mk := func() []Model { return []Model{{Name: "big", Deployment: "big-vllm", State: "stopped"}} }
	// A closing pod still has the phase Running
	ms := mk()
	// Apply the live state
	applyStopping(ms, bigRunning())
	// It is unloading
	if ms[0].State != "stopping" {
		// Report
		t.Fatalf("a model with a pod left must be stopping, got %s", ms[0].State)
	}
	// The pod is gone: it is stopped
	ms = mk()
	// Apply an empty state
	applyStopping(ms, State{PoolGiB: 120})
	// Stopped
	if ms[0].State != "stopped" {
		// Report
		t.Fatalf("no pod left must be stopped, got %s", ms[0].State)
	}
	// A pod of another Deployment in the same namespace does not count
	other := State{Pods: []GpuPod{{Namespace: "big", Name: "helper-xyz-1", Phase: "Running", MemGiB: 1}}}
	// Apply it
	ms = mk()
	applyStopping(ms, other)
	// Still stopped
	if ms[0].State != "stopped" {
		// Report
		t.Fatalf("a pod of another Deployment must not count, got %s", ms[0].State)
	}
	// A pod of another namespace does not count either
	ms = mk()
	// Apply it
	applyStopping(ms, State{Pods: []GpuPod{{Namespace: "elsewhere", Name: "big-vllm-abc-1", Phase: "Running"}}})
	// Still stopped
	if ms[0].State != "stopped" {
		// Report
		t.Fatalf("a pod of another namespace must not count, got %s", ms[0].State)
	}
	// A running model stays running
	ms = []Model{{Name: "big", Deployment: "big-vllm", State: "running"}}
	// Apply the state
	applyStopping(ms, bigRunning())
	// Unchanged
	if ms[0].State != "running" {
		// Report
		t.Fatalf("a running model must stay running, got %s", ms[0].State)
	}
	// The job holds the model after the pod is gone (memory not back yet)
	ms = mk()
	// The job marks it
	setUnloadHold("big", true)
	// Apply an empty state
	applyStopping(ms, State{})
	// It is still unloading
	if ms[0].State != "stopping" {
		// Report
		t.Fatalf("a held model must be stopping, got %s", ms[0].State)
	}
	// The job ends
	setUnloadHold("big", false)
	// Apply again
	ms = mk()
	applyStopping(ms, State{})
	// Now it is stopped
	if ms[0].State != "stopped" {
		// Report
		t.Fatalf("a released model must be stopped, got %s", ms[0].State)
	}
}

// TestUnloadingModelCannotLoadOrUnload checks that both dialogs refuse a model that is still unloading
func TestUnloadingModelCannotLoadOrUnload(t *testing.T) {
	// Default settings and a plain state
	cfg, st, b := defaultConfig(), State{PoolGiB: 100, Replicas: 3}, BudgetResult{FreeGiB: 80}
	// A model that is still unloading
	m := Model{Name: "x", State: "stopping", NeedGiB: 10, Setting: 0.1}
	// Load is refused
	if _, ok := checkLoad(cfg, st, b, m, ""); ok {
		// Report
		t.Fatal("load of an unloading model allowed")
	}
	// Unload is refused too
	if _, ok := checkUnload(cfg, st, nil, m, ""); ok {
		// Report
		t.Fatal("unload of an unloading model allowed")
	}
}

// TestGpuHeldBy checks that the memory test sees the processes of the old pods only
func TestGpuHeldBy(t *testing.T) {
	// One process of the old pod and one of another pod
	st := State{Procs: []GpuProc{{PID: 1, MemGiB: 30, PodUID: "old"}, {PID: 2, MemGiB: 5, PodUID: "other"}, {PID: 3, MemGiB: 1}}}
	// The old pod is still there
	held, alive := gpuHeldBy(st, map[string]bool{"old": true})
	// 30 GiB and alive
	if !alive || held != 30 {
		// Report
		t.Fatalf("expected 30 GiB alive, got %v %v", held, alive)
	}
	// After the process is gone
	st.Procs = st.Procs[1:]
	// The memory is free
	held, alive = gpuHeldBy(st, map[string]bool{"old": true})
	// Nothing left
	if alive || held != 0 {
		// Report
		t.Fatalf("expected nothing left, got %v %v", held, alive)
	}
}

// TestStateCarriesCanLoad checks that the window's state answer has the two new fields for every model
func TestStateCarriesCanLoad(t *testing.T) {
	// The window with the model cluster
	s, _, _ := modelSetup(t)
	// Its handler
	h := s.routes()
	// Ask for the state
	_, st := call(h, "GET", "/api/state", defaultConfig().ListenAddress, "secret", "")
	// The models
	ms, _ := st["models"].([]any)
	// Two models are expected
	if len(ms) != 2 {
		// Report
		t.Fatalf("models missing: %v", st["models"])
	}
	// Every model has both fields
	for _, x := range ms {
		// One model as a map
		m, _ := x.(map[string]any)
		// The fields must exist
		if _, ok := m["canLoad"]; !ok {
			// Report
			t.Fatalf("canLoad missing: %v", m)
		}
		// The reason must exist too
		if _, ok := m["whyNot"]; !ok {
			// Report
			t.Fatalf("whyNot missing: %v", m)
		}
	}
}

// TestReasonWhenUnloadingCannotHelp checks that the reason names the limit, not a tiny workload, when no unload could make room
func TestReasonWhenUnloadingCannotHelp(t *testing.T) {
	// Default settings (green 70 percent, reserve 20 GiB, margin 0.5 GiB)
	cfg := defaultConfig()
	// Only a small workload runs (0.2 GiB); the green zone leaves 64.2 GiB
	st := State{PoolGiB: 121.7, Replicas: 2, SlotsInUse: 1, Pods: []GpuPod{{Namespace: "app", Name: "small-abc", Phase: "Running", MemGiB: 0.2}}}
	// The green room is the smaller one
	b := BudgetResult{FreeGiB: 64.2, RoomGreenGiB: 64.2, RoomReserveGiB: 80}
	// A model of 73 GiB cannot fit under the green limit even when everything is unloaded
	ms := []Model{{Name: "huge", State: "stopped", Setting: 0.6, NeedGiB: 73}}
	// Judge it
	applyCanLoad(cfg, st, b, ms, "")
	// The reason names the limit and says that unloading will not help, and does not blame the small workload
	w := ms[0].WhyNot
	// Check the words
	if ms[0].CanLoad || !strings.Contains(w, "green zone limit") || !strings.Contains(w, "will not help") || strings.Contains(w, "holds") || strings.Contains(w, "Unload a running model first") {
		// Report
		t.Fatalf("wrong reason: %v %q", ms[0].CanLoad, w)
	}
	// When the reserve is the smaller room, the reserve is named
	b2 := BudgetResult{FreeGiB: 40, RoomGreenGiB: 70, RoomReserveGiB: 40}
	// Judge again
	applyCanLoad(cfg, st, b2, ms, "")
	// The reserve is named
	if !strings.Contains(ms[0].WhyNot, "memory reserve") {
		// Report
		t.Fatalf("reserve not named: %q", ms[0].WhyNot)
	}
}

// TestUnloadJobShowsStages checks that an unload tells its stages and its seconds for the window
func TestUnloadJobShowsStages(t *testing.T) {
	// The pretend cluster: pods gone at the second check
	_, mc, cfg := modelSetup(t)
	// Set the wait
	mc.podsGone = 2
	// The model
	m := Model{Name: "m", Deployment: "vllm", Instance: "m"}
	// The lock
	lk, _, _ := takeVllmLock(cfg.VllmLockFile, "unload")
	// Release at the end
	defer lk.release()
	// A job that already shows a stage of an earlier model (it must be forgotten)
	j := &Job{State: "running", Trail: []string{"old stage"}}
	// Run it
	runUnloadJob(cfg, m, lk, j)
	// The view
	v := j.view()
	// It must be done, with the stages in order, no old stage and no running stage left
	if v.State != "done" || !strings.Contains(v.Steps, "asked for 0 pods") || !strings.Contains(v.Steps, "pod gone after") || strings.Contains(v.Steps, "old stage") || v.Seconds < 0 {
		// Report
		t.Fatalf("stages wrong: %+v", v)
	}
	// The stages come in the right order
	if strings.Index(v.Steps, "asked for 0 pods") > strings.Index(v.Steps, "pod gone after") {
		// Report
		t.Fatalf("stages out of order: %q", v.Steps)
	}
}
