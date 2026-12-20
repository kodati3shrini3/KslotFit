// Test of the program counter (branch F, part F4): every program the window really starts is counted
package main

import "testing" // testing is the Go unit test framework

// TestProgramCounterCountsStarts proves execRun counts each start, also when the program fails
func TestProgramCounterCountsStarts(t *testing.T) {
	// The count before the test
	before := programsStarted.Load()
	// Start a program that works
	if _, err := execRun(5, "true"); err != nil {
		// Stop the test: the system has no "true" program
		t.Skip("no true program on this machine")
	}
	// Start a program that fails
	execRun(5, "false")
	// Start a program that does not exist
	execRun(5, "/nonexistent/program-for-test")
	// Three starts were tried, so the count rose by three
	if got := programsStarted.Load() - before; got != 3 {
		// Report the difference
		t.Errorf("counted %d starts, want 3", got)
	}
}
