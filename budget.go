// Step G-3.2 (rewritten in G-3.6b): optiGPU budget calculation
// Simple description: works out how many GPU time-slices (slots) fit in memory
// while the machine stays in the green zone and one slot stays spare.
// This file only does arithmetic. It reads nothing and changes nothing.

// Package main holds the whole optiGPU tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"errors" // errors builds the refusal messages
	"fmt"    // fmt formats numbers into the refusal messages
	"math"   // math rounds down and picks the smaller of two numbers
)

// BudgetInput holds every number the budget needs; all come from settings or live readings
type BudgetInput struct {
	PoolGiB         float64 // total memory pool of the machine in GiB (shared pool or GPU memory)
	Unified         bool    // true: CPU and GPU share one pool (for example DGX Spark)
	AvailGiB        float64 // memory the system reports as available (shared pool only)
	ReserveGiB      float64 // memory that must always stay free
	RunningGiB      float64 // GPU memory used right now by GPU processes (from nvidia-smi)
	HeldBackGiB     float64 // memory held back for models that are stopped but expected to start
	PerPodGiB       float64 // planned memory for each new GPU pod
	GreenPercent    float64 // a split may fill memory only up to this share of the pool
	RedPercent      float64 // from this share of the pool on the machine is in the red zone
	SpareSlots      int     // slots that are always kept empty, with their memory
	SlotsInUse      int     // number of GPU slots that pods are using right now
	CurrentReplicas int     // number of slots configured right now in the ConfigMap
	Ceiling         int     // highest number of slots the user allows (setting, default 2)
	HardMax         int     // upper limit for the suggestion only (setting)
}

// BudgetResult holds the answers of the budget calculation
type BudgetResult struct {
	UsedGiB        float64 // memory in use right now
	UsedPercent    float64 // memory in use right now as a share of the pool
	Zone           string  // green, amber or red for the memory in use right now
	RoomReserveGiB float64 // room left when the reserve and held-back memory stay free
	RoomGreenGiB   float64 // room left before memory leaves the green zone
	FreeGiB        float64 // memory for new pods: the smaller of the two rooms
	ExtraPods      int     // number of new pods that fit into the free memory
	FitTotal       int     // slots in use plus the extra pods that fit (memory limit)
	Proposed       int     // FitTotal capped at the user's ceiling (what optiGPU proposes)
	Suggested      int     // FitTotal capped at HardMax (a hint for the ceiling), spare included
	Spare          int     // how many of the suggested slots should stay empty
	Usable         int     // suggested slots minus the spare ones
	OverCommitted  bool    // true when there is no room at all before adding anything
}

// ErrNoAction says the wanted value equals the current value, so nothing is to be done
var ErrNoAction = errors.New("no action: replicas already have this value")

// zoneOf names the zone of a memory share
func zoneOf(percent, green, red float64) string {
	// Pick the zone by the two limits
	switch {
	// At or above the red limit
	case percent >= red:
		// The machine is in the red zone
		return "red"
	// Above the green limit
	case percent > green:
		// The machine is in the amber zone
		return "amber"
	}
	// Everything else is green
	return "green"
}

// ComputeBudget calculates how many slots fit in memory inside the green zone
func ComputeBudget(in BudgetInput) (BudgetResult, error) {
	// Refuse a per-pod memory of zero or less, because dividing by it is meaningless
	if in.PerPodGiB <= 0 {
		// Return an empty result and a clear error
		return BudgetResult{}, errors.New("per-pod memory must be greater than 0 GiB")
	}
	// Refuse a pool of zero or less, because shares of it are meaningless
	if in.PoolGiB <= 0 {
		// Return an empty result and a clear error
		return BudgetResult{}, errors.New("memory pool must be greater than 0 GiB")
	}
	// Refuse negative memory values, because they can only be typing mistakes
	if in.ReserveGiB < 0 || in.RunningGiB < 0 || in.HeldBackGiB < 0 || in.AvailGiB < 0 {
		// Return an empty result and a clear error
		return BudgetResult{}, errors.New("memory values must not be negative")
	}
	// Refuse zone limits that make no sense
	if in.GreenPercent <= 0 || in.GreenPercent > in.RedPercent || in.RedPercent > 100 {
		// Return an empty result and a clear error
		return BudgetResult{}, errors.New("zone limits must satisfy 0 < green <= red <= 100")
	}
	// Refuse negative slot counts for the same reason
	if in.SlotsInUse < 0 || in.Ceiling < 0 || in.HardMax < 0 || in.SpareSlots < 0 {
		// Return an empty result and a clear error
		return BudgetResult{}, errors.New("slot values must not be negative")
	}
	// Prepare an empty result to fill in
	var out BudgetResult
	// Work out the memory in use and the room next to the reserve
	if in.Unified {
		// Shared pool: everything the system does not report as available is in use
		out.UsedGiB = in.PoolGiB - in.AvailGiB
		// Decision B: available memory minus the reserve minus held-back memory
		out.RoomReserveGiB = in.AvailGiB - in.ReserveGiB - in.HeldBackGiB
	} else {
		// GPU with its own memory: only GPU processes use it
		out.UsedGiB = in.RunningGiB
		// Pool minus reserve minus running models minus held-back memory
		out.RoomReserveGiB = in.PoolGiB - in.ReserveGiB - in.RunningGiB - in.HeldBackGiB
	}
	// Express the memory in use as a share of the pool
	out.UsedPercent = 100 * out.UsedGiB / in.PoolGiB
	// Name the zone the machine is in right now
	out.Zone = zoneOf(out.UsedPercent, in.GreenPercent, in.RedPercent)
	// Room before memory leaves the green zone (held-back memory counts as used)
	out.RoomGreenGiB = in.GreenPercent/100*in.PoolGiB - out.UsedGiB - in.HeldBackGiB
	// The stricter of the two rooms is what new pods may use
	out.FreeGiB = math.Min(out.RoomReserveGiB, out.RoomGreenGiB)
	// Check whether there is no room at all before any new pod is added
	if out.FreeGiB < 0 {
		// Remember the shortage so the report can warn about it
		out.OverCommitted = true
	} else {
		// Extra pods = free memory divided by per-pod memory, rounded down
		out.ExtraPods = int(math.Floor(out.FreeGiB / in.PerPodGiB))
	}
	// Total that fits = slots already in use plus the extra pods (the user's budget rule)
	out.FitTotal = in.SlotsInUse + out.ExtraPods
	// Proposed value = the total that fits, capped at the user's ceiling
	out.Proposed = minInt(out.FitTotal, in.Ceiling)
	// The proposal must never drop below the slots in use (requirement F7)
	out.Proposed = maxInt(out.Proposed, in.SlotsInUse)
	// Suggested ceiling = the total that fits, capped at the hard maximum
	out.Suggested = minInt(out.FitTotal, in.HardMax)
	// The suggestion must also never drop below the slots in use
	out.Suggested = maxInt(out.Suggested, in.SlotsInUse)
	// The spare comes out of the empty slots of the suggestion, never out of slots in use
	out.Spare = minInt(in.SpareSlots, out.Suggested-in.SlotsInUse)
	// The usable slots are the suggested ones without the spare
	out.Usable = out.Suggested - out.Spare
	// Return the filled result without an error
	return out, nil
}

// CheckTarget decides whether a wanted number of slots may be applied
func CheckTarget(in BudgetInput, res BudgetResult, target int) error {
	// Refuse fewer than one slot, because the GPU would become unusable
	if target < 1 {
		// Return the reason for the refusal
		return errors.New("refused: replicas must be at least 1")
	}
	// Same value as now means no action (idempotent, requirement F7)
	if target == in.CurrentReplicas {
		// Return the special no-action marker
		return ErrNoAction
	}
	// Refuse to go below the slots that pods are using right now (requirement F7)
	if target < in.SlotsInUse {
		// Return the reason with both numbers
		return fmt.Errorf("refused: %d slots are in use, cannot set replicas to %d", in.SlotsInUse, target)
	}
	// Going down to a value that still covers the slots in use is always safe for memory
	if target < in.CurrentReplicas {
		// Allow the reduction
		return nil
	}
	// Refuse to go above the user's ceiling
	if target > in.Ceiling {
		// Return the reason with both numbers
		return fmt.Errorf("refused: ceiling is %d, cannot set replicas to %d", in.Ceiling, target)
	}
	// Refuse when the green zone does not fit that many slots (requirement F4)
	if target > res.FitTotal {
		// Return the reason with both numbers
		return fmt.Errorf("refused: the green zone fits %d slots, cannot set replicas to %d", res.FitTotal, target)
	}
	// All checks passed, so the change is allowed
	return nil
}

// minInt returns the smaller of two whole numbers
func minInt(a, b int) int {
	// Compare the two numbers
	if a < b {
		// The first one is smaller
		return a
	}
	// The second one is smaller or equal
	return b
}

// maxInt returns the larger of two whole numbers
func maxInt(a, b int) int {
	// Compare the two numbers
	if a > b {
		// The first one is larger
		return a
	}
	// The second one is larger or equal
	return b
}
