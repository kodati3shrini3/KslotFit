// Step G-3.2 (rewritten in G-3.6b): unit tests for the optiGPU budget calculation
// Simple description: proves the arithmetic with sample numbers before any live use.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"errors"  // errors compares the no-action marker
	"math"    // math compares decimal numbers with a small tolerance
	"testing" // testing is the Go unit test framework
)

// close2 tells whether two decimal numbers are practically equal
func close2(a, b float64) bool {
	// Allow a tiny rounding difference
	return math.Abs(a-b) < 0.05
}

// sample returns the DGX Spark numbers of 2026-11-15 with only one model running
func sample() BudgetInput {
	// Return one filled input that each test then adjusts
	return BudgetInput{
		PoolGiB:         121.7, // DGX Spark shared memory pool
		Unified:         true,  // CPU and GPU share the pool
		AvailGiB:        64.3,  // what the system reported as available
		ReserveGiB:      20,    // reserve chosen by the user
		RunningGiB:      34.4,  // one model running
		HeldBackGiB:     0,     // nothing held back in this sample
		PerPodGiB:       7,     // placeholder for the embedding model
		GreenPercent:    70,    // green zone limit chosen by the user
		RedPercent:      80,    // red zone limit chosen by the user
		SpareSlots:      1,     // one spare slot chosen by the user
		SlotsInUse:      1,     // one model pod holds a slot
		CurrentReplicas: 2,     // ConfigMap value today
		Ceiling:         4,     // ceiling raised to 4 for the tests
		HardMax:         6,     // suggestion limit chosen by the user
	}
}

// TestFitsGreenZone checks the normal case: 47% used, 27.8 GiB green room, 3 extra pods
func TestFitsGreenZone(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Run the calculation
	res, err := ComputeBudget(in)
	// The calculation itself must not fail
	if err != nil {
		// Stop the test with the error
		t.Fatal(err)
	}
	// Used 57.4 GiB (47.2%, green); rooms 44.3 and 27.8 GiB; the green room is the limit
	if !close2(res.UsedGiB, 57.4) || res.Zone != "green" || !close2(res.RoomReserveGiB, 44.3) || !close2(res.RoomGreenGiB, 27.8) || !close2(res.FreeGiB, 27.8) {
		// Report the wrong values
		t.Fatalf("unexpected memory result: %+v", res)
	}
	// 3 extra pods fit; total 4; suggestion 4 = 3 usable + 1 spare; proposal 4 (ceiling 4)
	if res.ExtraPods != 3 || res.FitTotal != 4 || res.Suggested != 4 || res.Spare != 1 || res.Usable != 3 || res.Proposed != 4 {
		// Report the wrong values
		t.Fatalf("unexpected slot result: %+v", res)
	}
	// Setting 3 slots must be allowed
	if err := CheckTarget(in, res, 3); err != nil {
		// Report the unexpected refusal
		t.Fatalf("3 slots should fit: %v", err)
	}
}

// TestBothModelsLeaveNoGreenRoom checks the DGX with both models: amber, nothing more fits
func TestBothModelsLeaveNoGreenRoom(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Both models run: about 92 GiB used, so about 29.7 GiB available, and 2 slots in use
	in.AvailGiB, in.RunningGiB, in.SlotsInUse = 29.7, 65.6, 2
	// Run the calculation
	res, _ := ComputeBudget(in)
	// 75.6% is amber; no extra pod fits; the suggestion stays at 2 without a spare
	if res.Zone != "amber" || res.ExtraPods != 0 || res.Suggested != 2 || res.Spare != 0 || !res.OverCommitted {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
	// A third slot must be refused
	if err := CheckTarget(in, res, 3); err == nil {
		// Report the missing refusal
		t.Fatal("3 slots should be refused outside the green zone")
	}
}

// TestReserveCanBeTheLimit checks that the reserve room wins when it is the smaller one
func TestReserveCanBeTheLimit(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// A large reserve of 50 GiB leaves 14.3 GiB, less than the green room of 27.8 GiB
	in.ReserveGiB = 50
	// Run the calculation
	res, _ := ComputeBudget(in)
	// Free memory must be 14.3 GiB, so 2 extra pods fit
	if !close2(res.FreeGiB, 14.3) || res.ExtraPods != 2 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
}

// TestHeldBack checks that memory for a stopped model shrinks both rooms
func TestHeldBack(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Hold back 14 GiB for a stopped model
	in.HeldBackGiB = 14
	// Run the calculation
	res, _ := ComputeBudget(in)
	// The green room drops from 27.8 to 13.8 GiB, so only 1 extra pod fits
	if !close2(res.FreeGiB, 13.8) || res.ExtraPods != 1 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
}

// TestHardMaxAndSpare checks the cap of 6 and that the spare never eats a slot in use
func TestHardMaxAndSpare(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Tiny pods so that many would fit
	in.PerPodGiB = 1
	// Run the calculation
	res, _ := ComputeBudget(in)
	// 27 extra pods fit, but the suggestion is capped at 6 = 5 usable + 1 spare
	if res.FitTotal != 28 || res.Suggested != 6 || res.Spare != 1 || res.Usable != 5 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
}

// TestOwnGpuMemory checks a GPU with its own memory (not a shared pool)
func TestOwnGpuMemory(t *testing.T) {
	// A 48 GiB GPU with one 20 GiB model, 4 GiB reserve and 7 GiB pods
	in := BudgetInput{PoolGiB: 48, RunningGiB: 20, ReserveGiB: 4, PerPodGiB: 7, GreenPercent: 70, RedPercent: 80, SpareSlots: 1, SlotsInUse: 1, CurrentReplicas: 1, Ceiling: 4, HardMax: 6}
	// Run the calculation
	res, _ := ComputeBudget(in)
	// Reserve room 24 GiB, green room 13.6 GiB, so 1 extra pod fits: suggestion 2 = 1 usable + 1 spare
	if !close2(res.RoomReserveGiB, 24) || !close2(res.RoomGreenGiB, 13.6) || res.ExtraPods != 1 || res.Suggested != 2 || res.Usable != 1 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
}

// TestBelowUsedSlots checks that going below the slots in use is refused
func TestBelowUsedSlots(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Two pods hold slots
	in.SlotsInUse = 2
	// Run the calculation
	res, _ := ComputeBudget(in)
	// Setting 1 slot while 2 are in use must be refused
	if err := CheckTarget(in, res, 1); err == nil {
		// Report the missing refusal
		t.Fatal("1 slot should be refused while 2 are in use")
	}
}

// TestReduceIsAllowed checks that going down to the slots in use is allowed even without memory room
func TestReduceIsAllowed(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Four slots are configured, one is in use, and memory is nearly full
	in.CurrentReplicas, in.AvailGiB = 4, 5
	// Run the calculation
	res, _ := ComputeBudget(in)
	// Going down from 4 to 2 must be allowed
	if err := CheckTarget(in, res, 2); err != nil {
		// Report the unexpected refusal
		t.Fatalf("reducing should be allowed: %v", err)
	}
}

// TestCeilingCap checks that the default ceiling of 2 blocks a third slot
func TestCeilingCap(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Use the default ceiling of 2
	in.Ceiling = 2
	// Run the calculation
	res, _ := ComputeBudget(in)
	// The proposal stays at 2 but the suggestion shows that 4 would fit
	if res.Proposed != 2 || res.Suggested != 4 {
		// Report the wrong values
		t.Fatalf("unexpected result: %+v", res)
	}
	// Setting 3 slots must be refused because of the ceiling
	if err := CheckTarget(in, res, 3); err == nil {
		// Report the missing refusal
		t.Fatal("3 slots should be refused by ceiling 2")
	}
}

// TestSameValue checks that the current value means no action
func TestSameValue(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Run the calculation
	res, _ := ComputeBudget(in)
	// Setting 2 slots when 2 are configured must give the no-action marker
	if err := CheckTarget(in, res, 2); !errors.Is(err, ErrNoAction) {
		// Report the wrong answer
		t.Fatalf("expected no action, got: %v", err)
	}
}

// TestZones checks the three zone names at their limits
func TestZones(t *testing.T) {
	// 70% is still green, 70.1% is amber, 80% is red
	if zoneOf(70, 70, 80) != "green" || zoneOf(70.1, 70, 80) != "amber" || zoneOf(80, 70, 80) != "red" {
		// Report the wrong zone
		t.Fatal("zone limits are wrong")
	}
}

// TestBadInput checks that senseless input is rejected
func TestBadInput(t *testing.T) {
	// Take the sample numbers
	in := sample()
	// Set an impossible per-pod memory
	in.PerPodGiB = 0
	// The calculation must return an error
	if _, err := ComputeBudget(in); err == nil {
		// Report the missing error
		t.Fatal("zero per-pod memory should be rejected")
	}
	// Take the sample numbers again
	in = sample()
	// Set a green limit above the red limit
	in.GreenPercent = 90
	// The calculation must return an error
	if _, err := ComputeBudget(in); err == nil {
		// Report the missing error
		t.Fatal("green above red should be rejected")
	}
}
