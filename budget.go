// Step G-3.2 (rewritten in G-3.6b, G-10.1): kslotfit budget calculation
// Simple description: works out how many GPU time-slices (slots) fit in memory
// while the machine stays in the green zone. Every workload has its own size:
// running ones as measured, planned ones as typed, and the last slot is what is left.
// This file only does arithmetic. It reads nothing and changes nothing.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"errors" // errors builds the refusal messages
	"fmt"    // fmt formats numbers into the refusal messages
	"math"   // math rounds down and picks the smaller of two numbers
	"sort"   // sort puts the running workloads in order of size
)

// maxMarginGiB is the largest margin a user may set (a bigger one can only be a typing mistake)
const maxMarginGiB = 4.0

// minRemainderGiB is the smallest size the leftover memory must have, after its margin, to count as a slot
const minRemainderGiB = 1.0

// maxPlanRows limits how many default rows the plan table shows when no sizes are typed
const maxPlanRows = 12

// RunningPod is one running workload with its measured GPU memory
type RunningPod struct {
	Name    string  // namespace/name of the pod
	GiB     float64 // GPU memory measured for it now
	NeedGiB float64 // memory its model asks for by its own setting (0 when unknown); it decides the box, so a model never hops to another box
	Loading bool    // true while its model is still starting: it may still grow up to its need
	PinBox  int     // the slice (typed sizes in order, the rest last) that its model was given when the load was started; 0 when none. A pinned workload keeps that slice, so the layout does not change while memory moves
}

// PlanRow is one line of the plan: a running workload, a planned workload or the remainder
type PlanRow struct {
	Kind        string  // running, planned or remainder
	Name        string  // pod name (running rows only)
	PlannedGiB  float64 // size in the plan; for a running row the planned size it was matched to (0 when none)
	MeasuredGiB float64 // measured memory (running rows only)
	MarginGiB   float64 // margin added to this row
	NeedGiB     float64 // memory this row asks from the free memory now
	Fits        bool    // true when the free memory covers it
	Note        string  // short remark for the page
	LeftGiB     float64 // free memory left after this row (what the helper in Settings shows while typing)
	Box         int     // position of the size in plannedGiB (the rest has the next position; 0 for a running workload that no box holds); used inside the program and by the settings boxes
	Slice       int     // the number shown to the user: the typed splits in order, the rest last (0 for a running workload that no slice holds)
	Rest        bool    // true for a running workload that sits in the rest slice (the last split)
}

// BudgetInput holds every number the budget needs; all come from settings or live readings
type BudgetInput struct {
	PoolGiB         float64      // total memory pool of the machine in GiB (shared pool or GPU memory)
	Unified         bool         // true: CPU and GPU share one pool (for example DGX Spark)
	AvailGiB        float64      // memory the system reports as available (shared pool only)
	ReserveGiB      float64      // memory that must always stay free
	RunningGiB      float64      // GPU memory used right now by GPU processes (from nvidia-smi)
	HeldBackGiB     float64      // memory held back for models that are stopped but expected to start
	MarginGiB       float64      // margin added to every workload in the plan, so that memory is not pushed to its limit (setting marginGiB)
	PerPodGiB       float64      // default size of a planned workload when no sizes are typed
	GreenPercent    float64      // a split may fill memory only up to this share of the pool
	RedPercent      float64      // from this share of the pool on the machine is in the red zone
	Running         []RunningPod // running workloads with their measured GPU memory
	Planned         []float64    // sizes in GiB of the workloads that are planned (typed by the user); empty means PerPodGiB for each
	SlotsInUse      int          // number of GPU slots that pods are using right now
	CurrentReplicas int          // number of slots configured right now in the ConfigMap
	Ceiling         int          // highest number of slots the user allows; 0 means automatic (the system decides)
	HardMax         int          // upper limit of the calculated ceiling (setting)
	RoomGiB         float64      // the whole room (free memory plus what the running workloads hold) fixed when a model load was started; 0 means use the live figures. While a model loads, free memory drops by more than the model's measured memory, so the live figure would shrink the rest and make the model hop to another slice
	Layout          bool         // true: plan the whole layout (running boxes count with their full size) instead of what is free right now; used by the helper in Settings
}

// BudgetResult holds the answers of the budget calculation
type BudgetResult struct {
	UsedGiB        float64   // memory in use right now
	UsedPercent    float64   // memory in use right now as a share of the pool
	Zone           string    // green, amber or red for the memory in use right now
	RoomReserveGiB float64   // room left when the reserve and held-back memory stay free
	RoomGreenGiB   float64   // room left before memory leaves the green zone
	FreeGiB        float64   // memory for new pods: the smaller of the two rooms
	ExtraPods      int       // number of extra slots that fit into the free memory (planned workloads that fit, plus the remainder slot)
	FitTotal       int       // slots in use plus the extra pods that fit (memory limit)
	Proposed       int       // FitTotal capped at the user's ceiling, or at HardMax when the ceiling is automatic (what kslotfit proposes)
	Suggested      int       // FitTotal capped at HardMax: the calculated ceiling
	Auto           bool      // true when the ceiling is automatic (no number typed by the user)
	RemainderGiB   float64   // size of the last slot: what is left after the plan, margin taken off (0 when too small)
	Plan           []PlanRow // the plan: running workloads, planned workloads and the remainder
	OverCommitted  bool      // true when there is no room at all before adding anything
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
	// Refuse a margin below zero or above the maximum
	if in.MarginGiB < 0 || in.MarginGiB > maxMarginGiB {
		// Return an empty result and a clear error
		return BudgetResult{}, errors.New("margin must be between 0 and 4 GiB")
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
	if in.SlotsInUse < 0 || in.Ceiling < 0 || in.HardMax < 0 {
		// Return an empty result and a clear error
		return BudgetResult{}, errors.New("slot values must not be negative")
	}
	// Refuse planned sizes of zero or less, because a workload needs memory
	for _, p := range in.Planned {
		// One bad size is enough
		if p <= 0 {
			// Return an empty result and a clear error
			return BudgetResult{}, errors.New("every planned size must be greater than 0 GiB")
		}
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
	}
	// Build the plan and count the extra slots that fit
	added := planSlots(in, &out)
	// Extra slots = planned workloads that fit, plus the remainder slot
	out.ExtraPods = added
	// Total that fits = slots already in use plus the extra slots (the user's budget rule)
	out.FitTotal = in.SlotsInUse + added
	// The ceiling in use: the user's number, or the hard maximum when it is automatic
	limit := in.Ceiling
	// Zero means automatic
	if limit == 0 {
		// The system decides, within the hard maximum
		limit, out.Auto = in.HardMax, true
	}
	// Proposed value = the total that fits, capped at the ceiling in use
	out.Proposed = minInt(out.FitTotal, limit)
	// The proposal must never drop below the slots in use (requirement F7)
	out.Proposed = maxInt(out.Proposed, in.SlotsInUse)
	// Suggested ceiling = the total that fits, capped at the hard maximum
	out.Suggested = minInt(out.FitTotal, in.HardMax)
	// The suggestion must also never drop below the slots in use
	out.Suggested = maxInt(out.Suggested, in.SlotsInUse)
	// Return the filled result without an error
	return out, nil
}

// planSlots fills the plan of the result and returns how many extra slots fit
func planSlots(in BudgetInput, out *BudgetResult) int {
	// The free memory that is left while the plan is built (negative when over-committed)
	rem := out.FreeGiB
	// The layout view starts from the whole room: what is free plus what the running workloads hold
	if in.Layout {
		// Add the measured memory of every running workload
		for _, r := range in.Running {
			// One more share of the room
			rem += r.GiB
		}
	}
	// The memory that decides the box of a running workload: its model's own need when known, else what is measured
	key := func(r RunningPod) float64 { return math.Max(r.GiB, r.NeedGiB) }
	// The memory that decides which slice a workload fits: its model's own need when known (measured memory can pass the setting by a little overhead while a model loads, which must never move it to another slice), else what is measured
	fit := func(r RunningPod) float64 {
		// The model's own need
		if r.NeedGiB > 0 {
			// Use it
			return r.NeedGiB
		}
		// Else what is measured
		return r.GiB
	}
	// The room at the start, for the cumulative figures in the end
	start := rem
	// Running workloads in order of size, biggest first, so that each takes the smallest planned size that holds it
	running := append([]RunningPod(nil), in.Running...)
	// Sort them
	sort.SliceStable(running, func(i, j int) bool { return key(running[i]) > key(running[j]) })
	// The sizes a running workload may take: the typed sizes, and the rest (the last split) as one more size, so that a model can sit in the rest like in any other slice
	cand := append([]float64(nil), in.Planned...)
	// The position of the rest among the sizes (-1 when there is none)
	restIdx := -1
	// The rest exists only when sizes are typed
	if len(in.Planned) > 0 {
		// The whole room: what is free plus what the running workloads hold (a workload holds at least what its model asks for: the figure of the card can be lower, because model weights also sit in cached memory that stays used)
		room := out.FreeGiB
		// Add what they hold
		for _, r := range in.Running {
			// Only workloads that show memory
			if r.GiB > 0 {
				// The larger of the measured and the asked memory
				room += key(r)
			}
		}
		// A load in progress keeps the room it started with, so that the slices do not change while it loads
		if in.RoomGiB > 0 {
			// Use the fixed room
			room = in.RoomGiB
		}
		// Take every typed size with its margin, and the margin of the rest itself
		for _, p := range in.Planned {
			// One typed size
			room -= p + in.MarginGiB
		}
		// The size of the rest slice
		room -= in.MarginGiB
		// What a workload pinned to the rest asks for: the rest stays, however small the leftover has become
		pinned := 0.0
		// Look at the running workloads
		for _, r := range running {
			// Pinned to the position after the typed sizes
			if r.PinBox == len(in.Planned)+1 {
				// Keep the biggest
				pinned = math.Max(pinned, key(r))
			}
		}
		// The rest counts when it is big enough to be useful, or when a workload sits in it
		if room >= minRemainderGiB || pinned > 0 {
			// One more size at the end
			cand, restIdx = append(cand, math.Max(room, pinned)), len(in.Planned)
		}
	}
	// Which sizes are taken by a running workload
	taken := make([]bool, len(cand))
	// The size each running workload gets (-1 when none)
	slot := make([]int, len(running))
	// Start with none
	for i := range slot {
		// Not matched yet
		slot[i] = -1
	}
	// Step 1: a workload keeps the slice it was given when its load was started
	for i, r := range running {
		// The pinned position as an index
		idx := r.PinBox - 1
		// A pin that is not valid any more (sizes were changed, or the slice is taken) is ignored
		if len(in.Planned) == 0 || idx < 0 || idx >= len(cand) || taken[idx] {
			// Next workload
			continue
		}
		// A typed slice must still be big enough (the rest is elastic)
		if idx != restIdx && cand[idx] < fit(r)-1e-9 {
			// Next workload
			continue
		}
		// Keep the slice
		slot[i], taken[idx] = idx, true
	}
	// Step 2: the others take the smallest free size that holds them (biggest workload first)
	for i, r := range running {
		// Already placed
		if slot[i] >= 0 {
			// Next workload
			continue
		}
		// Find the smallest free size that is at least as big as the workload
		best := -1
		// Look at every size
		for k, p := range cand {
			// Skip sizes already taken and sizes that are too small
			if taken[k] || p < fit(r)-1e-9 {
				// Next size
				continue
			}
			// Keep the smallest one that holds the workload (the first of equal sizes)
			if best < 0 || p < cand[best] {
				// A better match
				best = k
			}
		}
		// Keep the match
		if best >= 0 {
			// Take it
			slot[i], taken[best] = best, true
		}
	}
	// One row per running workload
	for i, r := range running {
		// The size it got
		best := slot[i]
		// The row of this running workload
		row := PlanRow{Kind: "running", Name: r.Name, MeasuredGiB: r.GiB, MarginGiB: in.MarginGiB, Fits: true}
		// A matched size: the room it may still grow into, plus the margin, stays free
		if best >= 0 {
			// Remember it for the page
			row.PlannedGiB, row.Box, row.Rest = cand[best], best+1, best == restIdx
			// Headroom = planned size minus measured memory, plus the margin; the layout view counts the full box
			row.NeedGiB = cand[best] - r.GiB + in.MarginGiB
			// The rest is the leftover memory itself, so a model in it holds back no more than the margin, plus what it still has to grow while it loads
			if best == restIdx {
				// What a loading model still grows (nothing once it is ready)
				grow := 0.0
				// Only while loading
				if r.Loading {
					// Up to its own need
					grow = math.Max(0, key(r)-r.GiB)
				}
				// Growth and margin
				row.NeedGiB = grow + in.MarginGiB
			}
			// The layout view
			if in.Layout {
				// The whole box and its margin
				row.NeedGiB = cand[best] + in.MarginGiB
				// The rest is no fixed box: it is what the typed sizes leave over, so a model in it takes only what it really holds
				if best == restIdx {
					// What it holds and the margin
					row.NeedGiB = r.GiB + in.MarginGiB
					// The size shown: the real room without the typed sizes and their margins, never less than what the model holds
					row.PlannedGiB = math.Max(r.GiB, start-in.MarginGiB-sumWithMargin(in.Planned, in.MarginGiB))
				}
			}
		} else {
			// No planned size holds it: only the margin stays free
			row.NeedGiB = in.MarginGiB
			// The layout view counts what it holds
			if in.Layout {
				// Measured memory and margin
				row.NeedGiB = r.GiB + in.MarginGiB
			}
			// Say so when sizes were typed
			if len(in.Planned) > 0 {
				// The plan is too small for this workload
				row.Note = "no slot is big enough: runs as Extra"
			}
		}
		// The headroom comes out of the free memory
		rem -= row.NeedGiB
		// Remember what is left after this row
		row.LeftGiB = rem
		// Keep the row
		out.Plan = append(out.Plan, row)
	}
	// Extra slots that fit
	added := 0
	// No sizes typed: every planned workload has the default size
	if len(in.Planned) == 0 {
		// How many default workloads fit (each needs its size plus the margin)
		need := in.PerPodGiB + in.MarginGiB
		// Count only when there is room
		if rem > 0 {
			// Whole workloads only
			added = int(math.Floor(rem / need))
		}
		// Show the first rows of the default plan
		for k := 0; k < added && k < maxPlanRows; k++ {
			// One default row
			out.Plan = append(out.Plan, PlanRow{Kind: "planned", PlannedGiB: in.PerPodGiB, MarginGiB: in.MarginGiB, NeedGiB: need, Fits: true, Note: "default size (perPodGiB)", LeftGiB: rem - float64(k+1)*need, Box: k + 1, Slice: k + 1})
		}
		// Nothing more to do without typed sizes: there is no remainder slot
		return added
	}
	// Typed sizes: try the ones that no running workload has taken, in the order typed
	for i, p := range in.Planned {
		// A size taken by a running workload is already in the plan
		if taken[i] {
			// Next size
			continue
		}
		// Memory this workload asks for: its size plus the margin
		need := p + in.MarginGiB
		// The row of this planned workload
		row := PlanRow{Kind: "planned", PlannedGiB: p, MarginGiB: in.MarginGiB, NeedGiB: need, Box: i + 1}
		// It fits when the memory left covers it
		if need <= rem+1e-9 {
			// Take its memory
			rem -= need
			// It fits
			row.Fits = true
			// One more slot
			added++
		} else {
			// Say why it is not counted
			row.Note = "does not fit now"
		}
		// Remember what is left after this row
		row.LeftGiB = rem
		// Keep the row
		out.Plan = append(out.Plan, row)
	}
	// A running workload sits in the rest slice: the rest is in use, so there is no free remainder to show
	if restIdx >= 0 && taken[restIdx] {
		// Keep the order and the numbers, and hand back the count
		return finishPlan(in, out, start, added)
	}
	// The last slot is what is left, with its margin taken off
	size := rem - in.MarginGiB
	// The row of the remainder
	row := PlanRow{Kind: "remainder", MarginGiB: in.MarginGiB, NeedGiB: math.Max(rem, 0), LeftGiB: math.Max(rem, 0), Box: len(in.Planned) + 1}
	// It counts as a slot when it is big enough to be useful
	if size >= minRemainderGiB {
		// Show its size
		row.PlannedGiB, row.Fits, row.LeftGiB = size, true, 0
		// Remember the size for the page
		out.RemainderGiB = size
		// One more slot
		added++
	} else {
		// Too small to use
		row.Note = "too small to use"
	}
	// Keep the row
	out.Plan = append(out.Plan, row)
	// Order, number and cumulative figures
	return finishPlan(in, out, start, added)
}

// sumWithMargin adds up sizes, each with its margin
func sumWithMargin(sizes []float64, margin float64) float64 {
	// The total
	total := 0.0
	// Every size
	for _, p := range sizes {
		// One size and its margin
		total += p + margin
	}
	// Hand it back
	return total
}

// finishPlan puts the rows in slice order, numbers them and works out the memory left after each row
func finishPlan(in BudgetInput, out *BudgetResult, start float64, added int) int {
	// Show the rows in slice order: the typed splits in their order, and the rest always last (it is the last split, never an extra one)
	group := func(r PlanRow) int {
		// A running workload that no slice holds has no number: it comes first when no sizes were typed, else last
		if r.Kind == "running" && r.Box == 0 {
			// Unnumbered
			if len(in.Planned) == 0 {
				// First
				return 0
			}
			// Last
			return 2
		}
		// Every other row holds a slice
		return 1
	}
	// Sort (stable, so equal rows keep their order)
	sort.SliceStable(out.Plan, func(i, j int) bool {
		// The two rows
		x, y := out.Plan[i], out.Plan[j]
		// Different groups: by group
		if group(x) != group(y) {
			// Lower group first
			return group(x) < group(y)
		}
		// Unnumbered rows keep their order
		if group(x) != 1 {
			// Equal
			return false
		}
		// The position decides: typed splits first, the rest after them
		return x.Box < y.Box
	})
	// Number the slices in the order shown
	number := 0
	// Walk the rows
	for i := range out.Plan {
		// Only rows that hold a slice get a number
		if group(out.Plan[i]) == 1 {
			// Next number
			number++
			// Remember it
			out.Plan[i].Slice = number
		}
	}
	// The memory left after each row, in the order shown (the end value is the same as before)
	left := start
	// Walk the rows
	for i := range out.Plan {
		// Running rows and planned rows that fit take their memory
		if out.Plan[i].Kind == "running" || (out.Plan[i].Kind == "planned" && out.Plan[i].Fits) {
			// Take it
			left -= out.Plan[i].NeedGiB
			// Show what is left
			out.Plan[i].LeftGiB = left
		} else if out.Plan[i].Kind == "planned" {
			// A box that does not fit leaves the memory as it is
			out.Plan[i].LeftGiB = left
		}
	}
	// A box that did not fit is not lost: its memory is in the remainder slot, so say so
	if out.RemainderGiB > 0 {
		// Look at every row
		for i := range out.Plan {
			// Only planned rows that were skipped
			if out.Plan[i].Kind == "planned" && !out.Plan[i].Fits {
				// Point to the remainder slot
				out.Plan[i].Note = "does not fit now; the last slot takes what is left"
			}
		}
	}
	// Hand back the number of extra slots
	return added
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
	// The ceiling in use: the user's number, or the hard maximum when it is automatic
	limit := in.Ceiling
	// Zero means automatic
	if limit == 0 {
		// The hard maximum is the upper limit then
		limit = in.HardMax
	}
	// Refuse to go above the ceiling
	if target > limit {
		// Name the kind of ceiling in the reason
		if in.Ceiling == 0 {
			// The automatic ceiling stops at the hard maximum
			return fmt.Errorf("refused: the maximum is %d slots (hardMaxSlots), cannot set replicas to %d", limit, target)
		}
		// Return the reason with both numbers
		return fmt.Errorf("refused: ceiling is %d, cannot set replicas to %d", limit, target)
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
