// Step G-3.4: unit tests for the kslotfit report
// Simple description: proves with a sample state that the report shows the
// right proposal, refuses a wrong wanted value and warns about stopped models.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"bytes"   // bytes collects the printed report
	"strings" // strings searches the report text
	"testing" // testing is the Go unit test framework
)

// sampleState returns the DGX situation with one model running
func sampleState() State {
	// Build the state by hand
	st := State{
		Nodes:     []GpuNode{{Name: "spark-5f81", Allocatable: 2, ReplicasLabel: "2", GpuCount: "1"}}, // one GPU node
		Pods:      []GpuPod{{Namespace: "m", Name: "vllm", UID: "u1", Phase: "Running", Slots: 1}},    // one model pod
		Procs:     []GpuProc{{PID: 1, Name: "VLLM::EngineCore", MemGiB: 34.2, PodUID: "u1"}},          // its GPU process
		Replicas:  2,                                                                                  // ConfigMap value
		GpuName:   "NVIDIA GB10",                                                                      // GPU model
		MemSource: "unified",                                                                          // shared pool
		PoolGiB:   121.7,                                                                              // pool size
		AvailGiB:  65,                                                                                 // available now
	}
	// Fill the totals
	summarise(&st)
	// Return the finished state
	return st
}

// TestReportNoAction checks the report with a ceiling of 2 typed by the user: replicas 2, nothing to do
func TestReportNoAction(t *testing.T) {
	// Collect the report text here
	var buf bytes.Buffer
	// The default ceiling is automatic, so the user's own cap of 2 is typed here
	cfg := defaultConfig()
	// The cap
	cfg.SlotCeiling = 2
	// Print the report with these settings and no wanted value
	code := printReport(&buf, cfg, sampleState(), 0, false)
	// Take the text
	out := buf.String()
	// The report must end normally, say "no action", warn about held-back memory and change nothing
	if code != exitOK || !strings.Contains(out, "no action needed") || !strings.Contains(out, "heldBackGiB is 0") || !strings.Contains(out, "nothing was changed") {
		// Report the wrong text
		t.Fatalf("unexpected report (code %d):\n%s", code, out)
	}
}

// TestReportRefusesAboveCeiling checks that wanting 3 slots with ceiling 2 is refused
func TestReportRefusesAboveCeiling(t *testing.T) {
	// Collect the report text here
	var buf bytes.Buffer
	// The user's own cap of 2
	cfg := defaultConfig()
	// Set the cap
	cfg.SlotCeiling = 2
	// Print the report with a wanted value of 3
	code := printReport(&buf, cfg, sampleState(), 3, true)
	// The exit code must be the refusal code and the reason must name the ceiling
	if code != exitRefused || !strings.Contains(buf.String(), "ceiling is 2") {
		// Report the wrong text
		t.Fatalf("unexpected report (code %d):\n%s", code, buf.String())
	}
}

// TestReportAllowsWithinCeiling checks that 3 slots are allowed once the ceiling is 4
func TestReportAllowsWithinCeiling(t *testing.T) {
	// Start from the default settings
	cfg := defaultConfig()
	// Raise the ceiling to 4
	cfg.SlotCeiling = 4
	// Collect the report text here
	var buf bytes.Buffer
	// Print the report with a wanted value of 3
	code := printReport(&buf, cfg, sampleState(), 3, true)
	// The change must be allowed
	if code != exitOK || !strings.Contains(buf.String(), "replicas 2 -> 3 would be allowed") {
		// Report the wrong text
		t.Fatalf("unexpected report (code %d):\n%s", code, buf.String())
	}
}
