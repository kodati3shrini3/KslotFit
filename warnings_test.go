// Step G-7.2: unit test for the perPodGiB warning
// Simple description: proves that the warning appears only when a running workload
// uses more GPU memory than the perPodGiB guess, and that it shows the live numbers.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"strings" // strings checks the warning text
	"testing" // testing is the Go unit test framework
)

// TestPerPodGuessWarning checks the trigger, the numbers and the quiet cases
func TestPerPodGuessWarning(t *testing.T) {
	// Default settings: perPodGiB is 7
	cfg := defaultConfig()
	// Two big running workloads: the warning must appear with both numbers
	st := State{Pods: []GpuPod{{Namespace: "a", Name: "x", Phase: "Running", MemGiB: 34.2}, {Namespace: "b", Name: "y", Phase: "Running", MemGiB: 28.8}}}
	// Read the warning
	w := perPodGuessWarning(cfg, st)
	// It must name the guess, both numbers and the setting
	if !strings.Contains(w, "set to 7 GiB") || !strings.Contains(w, "34.2 and 28.8 GiB") || !strings.Contains(w, "perPodGiB") {
		// Report the wrong text
		t.Fatalf("unexpected warning: %q", w)
	}
	// The same warning must be part of the state warnings
	found := false
	// Look through the list
	for _, x := range stateWarnings(cfg, st, BudgetResult{Zone: "green"}) {
		// The perPodGiB warning
		if strings.Contains(x, "memory per workload is set to") {
			// Found
			found = true
		}
	}
	// It must be there
	if !found {
		// Report the problem
		t.Fatal("warning missing in stateWarnings")
	}
	// A single big workload reads without "and"
	one := State{Pods: []GpuPod{{Phase: "Running", MemGiB: 9.1}}}
	// Read the warning
	if w := perPodGuessWarning(cfg, one); !strings.Contains(w, "use 9.1 GiB.") {
		// Report the wrong text
		t.Fatalf("single workload: %q", w)
	}
	// Three workloads read as "a, b and c"
	three := State{Pods: []GpuPod{{Phase: "Running", MemGiB: 9.1}, {Phase: "Running", MemGiB: 1.8}, {Phase: "Running", MemGiB: 12}}}
	// Read the warning
	if w := perPodGuessWarning(cfg, three); !strings.Contains(w, "9.1, 1.8 and 12.0 GiB") {
		// Report the wrong text
		t.Fatalf("three workloads: %q", w)
	}
	// Workloads within the guess give no warning
	small := State{Pods: []GpuPod{{Phase: "Running", MemGiB: 6.9}, {Phase: "Running", MemGiB: 2}}}
	// No warning expected
	if w := perPodGuessWarning(cfg, small); w != "" {
		// Report the wrong text
		t.Fatalf("small workloads: %q", w)
	}
	// Nothing running gives no warning
	if w := perPodGuessWarning(cfg, State{}); w != "" {
		// Report the wrong text
		t.Fatalf("nothing running: %q", w)
	}
	// A big pod that is not running (pending) and one without measured memory give no warning
	idle := State{Pods: []GpuPod{{Phase: "Pending", MemGiB: 40}, {Phase: "Running", MemGiB: 0}}}
	// No warning expected
	if w := perPodGuessWarning(cfg, idle); w != "" {
		// Report the wrong text
		t.Fatalf("pending or unmeasured: %q", w)
	}
}
