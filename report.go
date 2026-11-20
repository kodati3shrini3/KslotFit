// Step G-3.4 (updated in G-3.6b): optiGPU report mode (dry-run)
// Simple description: prints the current GPU situation, the proposed number of
// slots, the reasoning, the risks and the exact commands. It changes nothing.

// Package main holds the whole optiGPU tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"errors"  // errors recognises the no-action marker
	"fmt"     // fmt prints the report lines
	"io"      // io is the place the report is printed to
	"strconv" // strconv writes the numbers
	"strings" // strings joins the numbers
)

// budgetInputFrom combines the settings and the live state into the budget input
func budgetInputFrom(cfg Config, st State) BudgetInput {
	// Return one filled budget input
	return BudgetInput{
		PoolGiB:         st.PoolGiB,                // live memory pool
		Unified:         st.MemSource == "unified", // shared pool or GPU's own memory
		AvailGiB:        st.AvailGiB,               // what the system reports as available
		ReserveGiB:      cfg.ReserveGiB,            // reserve from the settings
		RunningGiB:      st.RunningGiB,             // live GPU memory of running pods
		HeldBackGiB:     cfg.HeldBackGiB,           // held-back memory from the settings
		PerPodGiB:       cfg.PerPodGiB,             // per-pod memory from the settings
		GreenPercent:    cfg.GreenPercent,          // green zone limit from the settings
		RedPercent:      cfg.RedPercent,            // red zone limit from the settings
		SpareSlots:      cfg.SpareSlots,            // spare slots from the settings
		SlotsInUse:      st.SlotsInUse,             // live slots in use
		CurrentReplicas: st.Replicas,               // live replicas value of the ConfigMap
		Ceiling:         cfg.SlotCeiling,           // ceiling from the settings
		HardMax:         cfg.HardMaxSlots,          // suggestion limit from the settings
	}
}

// perPodGuessWarning returns a warning when a running workload uses more GPU memory than the perPodGiB setting, else an empty text
func perPodGuessWarning(cfg Config, st State) string {
	// The measured memory of every running workload that already shows memory
	var used []string
	// Whether one of them is above the guess
	above := false
	// Look at every GPU pod
	for _, p := range st.Pods {
		// Only running workloads with a measured memory count
		if p.Phase != "Running" || p.MemGiB <= 0 {
			// Go to the next pod
			continue
		}
		// Remember the measured value with one decimal
		used = append(used, strconv.FormatFloat(p.MemGiB, 'f', 1, 64))
		// Compare with the guess
		if p.MemGiB > cfg.PerPodGiB {
			// At least one workload is bigger than the guess
			above = true
		}
	}
	// Nothing is running, or all are within the guess: nothing to warn about
	if !above {
		// No warning
		return ""
	}
	// Write the numbers as "a", "a and b" or "a, b and c"
	list := used[0]
	// Two or more workloads
	if len(used) > 1 {
		// Join with commas and a final "and"
		list = strings.Join(used[:len(used)-1], ", ") + " and " + used[len(used)-1]
	}
	// Build the warning with the live numbers
	return "memory per workload is set to " + strconv.FormatFloat(cfg.PerPodGiB, 'f', -1, 64) + " GiB (perPodGiB), but your running workloads use " + list + " GiB. The \"more workloads that fit\" figure is too high. Check perPodGiB in Settings."
}

// stateWarnings lists everything in the live state that the user should know before a change
func stateWarnings(cfg Config, st State, res BudgetResult) []string {
	// Prepare the list of warnings
	var ws []string
	// Look at every GPU node
	for _, n := range st.Nodes {
		// The node must offer exactly the configured number of slots
		if n.Allocatable != st.Replicas {
			// Warn about a ConfigMap that was changed without a device plugin restart
			ws = append(ws, fmt.Sprintf("node %s offers %d slot(s) but the ConfigMap says %d (device plugin not restarted after a change?)", n.Name, n.Allocatable, st.Replicas))
		}
	}
	// More than one GPU node is outside what this version handles
	if len(st.Nodes) > 1 {
		// Warn that the same replicas value applies to every node
		ws = append(ws, fmt.Sprintf("%d GPU nodes found; this version applies one replicas value to all of them", len(st.Nodes)))
	}
	// A machine outside the green zone is the most important warning
	if res.Zone != "green" {
		// Warn with the share and the zone
		ws = append(ws, fmt.Sprintf("memory use is %.0f%% of the pool: %s zone (green ends at %.0f%%, red starts at %.0f%%)", res.UsedPercent, res.Zone, cfg.GreenPercent, cfg.RedPercent))
	}
	// No room at all means nothing more may be added
	if res.OverCommitted {
		// Warn about the shortage
		ws = append(ws, fmt.Sprintf("no room for another workload: %.1f GiB short of the green zone and reserve rules", -res.FreeGiB))
	}
	// A missing spare slot is worth knowing
	if res.Spare < cfg.SpareSlots {
		// Warn that the spare could not be kept
		ws = append(ws, fmt.Sprintf("the green zone has no room for %d spare slot(s)", cfg.SpareSlots))
	}
	// Slots configured beyond what the green zone fits are a risk when they get used
	if st.Replicas > res.FitTotal {
		// Warn about the empty slots that should not be filled
		ws = append(ws, fmt.Sprintf("%d slot(s) are configured but the green zone fits only %d: do not fill the empty slot(s)", st.Replicas, res.FitTotal))
	}
	// Look at every GPU process
	for _, p := range st.Procs {
		// A process without a pod uses GPU memory outside Kubernetes
		if p.PodUID == "" {
			// Warn about memory that Kubernetes does not know
			ws = append(ws, fmt.Sprintf("GPU process %d (%s, %.1f GiB) belongs to no pod; it is counted as running memory", p.PID, p.Name, p.MemGiB))
		}
	}
	// Look at every GPU pod
	for _, p := range st.Pods {
		// A running pod without measured memory may still be loading its model
		if p.Phase == "Running" && p.MemGiB == 0 {
			// Warn that its memory is not in the budget yet
			ws = append(ws, fmt.Sprintf("workload %s/%s holds a slot but shows no GPU memory yet; its memory is not in the budget", p.Namespace, p.Name))
		}
	}
	// The memory guess per workload (perPodGiB) is too small when a running workload already uses more than that
	if msg := perPodGuessWarning(cfg, st); msg != "" {
		// Warn that the "more workloads that fit" figure is too high
		ws = append(ws, msg)
	}
	// Held-back memory of zero is only right when every expected model is running
	if cfg.HeldBackGiB == 0 {
		// Remind the user of stopped models
		ws = append(ws, "heldBackGiB is 0: if a model is stopped now but will start later, set heldBackGiB to its memory")
	}
	// Return the warnings
	return ws
}

// printReport prints the whole report and returns the exit code
func printReport(w io.Writer, cfg Config, st State, target int, targetGiven bool) int {
	// Combine settings and state
	in := budgetInputFrom(cfg, st)
	// Calculate the budget
	res, err := ComputeBudget(in)
	// A budget that cannot be calculated is a general error
	if err != nil {
		// Show the problem
		fmt.Fprintln(w, symbolFail+" "+err.Error())
		// Report the error
		return exitError
	}
	// Without a wanted value the proposal is checked
	if !targetGiven {
		// Use the proposed value as the target
		target = res.Proposed
	}

	// Section 1: what is there now
	fmt.Fprintln(w, "== 1. Current state ==")
	// Print the GPU and the memory source
	fmt.Fprintf(w, "GPU: %s, memory source: %s\n", orDash(st.GpuName), st.MemSource)
	// Print every GPU node
	for _, n := range st.Nodes {
		// One line per node
		fmt.Fprintf(w, "Node %s: %d slot(s) offered, replicas label %s, physical GPUs %s\n", n.Name, n.Allocatable, orDash(n.ReplicasLabel), orDash(n.GpuCount))
	}
	// Print the configured replicas
	fmt.Fprintf(w, "ConfigMap %s/%s key %q: replicas = %d\n", cfg.Namespace, cfg.ConfigMapName, cfg.ConfigMapKey, st.Replicas)
	// Print the slots in use
	fmt.Fprintf(w, "Slots in use: %d of %d\n", st.SlotsInUse, st.Replicas)
	// Print every GPU pod
	for _, p := range st.Pods {
		// One line per pod with slots, restarts and measured memory
		fmt.Fprintf(w, "  pod %s/%s: %s, %d slot(s), %d restart(s), %.1f GiB GPU memory\n", p.Namespace, p.Name, p.Phase, p.Slots, p.Restarts, p.MemGiB)
	}
	// Say so when no pod uses the GPU
	if len(st.Pods) == 0 {
		// One line instead of the pod list
		fmt.Fprintln(w, "  no pod asks for a GPU slot")
	}

	// Section 2: the arithmetic
	fmt.Fprintln(w, "== 2. Memory budget ==")
	// Print the pool
	fmt.Fprintf(w, "Pool total                     %7.1f GiB\n", in.PoolGiB)
	// Print the memory in use with its share and zone
	fmt.Fprintf(w, "In use now                     %7.1f GiB = %.0f%% (%s zone)\n", res.UsedGiB, res.UsedPercent, res.Zone)
	// Print the GPU part of it
	fmt.Fprintf(w, "  of which GPU pods            %7.1f GiB\n", in.RunningGiB)
	// Print the held-back memory
	fmt.Fprintf(w, "Held back for stopped models   %7.1f GiB\n", in.HeldBackGiB)
	// Print the room next to the reserve
	fmt.Fprintf(w, "Room A: keep %4.0f GiB reserve   %7.1f GiB\n", in.ReserveGiB, res.RoomReserveGiB)
	// Print the room inside the green zone
	fmt.Fprintf(w, "Room B: stay below %3.0f%% green  %7.1f GiB\n", in.GreenPercent, res.RoomGreenGiB)
	// Print the free memory the budget uses
	fmt.Fprintf(w, "= free for new pods (smaller)  %7.1f GiB\n", res.FreeGiB)
	// Print how many extra pods fit
	fmt.Fprintf(w, "Extra pods at %.1f GiB each: %d\n", in.PerPodGiB, res.ExtraPods)
	// Print the total that fits
	fmt.Fprintf(w, "Slots that fit in the green zone: %d in use + %d extra = %d\n", in.SlotsInUse, res.ExtraPods, res.FitTotal)

	// Section 3: the proposal
	fmt.Fprintln(w, "== 3. Proposal ==")
	// Print the ceiling and the proposal
	fmt.Fprintf(w, "Ceiling (setting): %d   Proposed replicas: %d\n", in.Ceiling, res.Proposed)
	// Print the suggestion split into usable and spare slots
	fmt.Fprintf(w, "Suggested ceiling from capacity: %d = %d usable + %d spare (maximum %d)\n", res.Suggested, res.Usable, res.Spare, in.HardMax)
	// Check whether the target may be applied
	checkErr := CheckTarget(in, res, target)
	// Start with the normal exit code
	code := exitOK
	// Print the answer for the target
	switch {
	// Same value means nothing to do
	case errors.Is(checkErr, ErrNoAction):
		// Say that no change is needed
		fmt.Fprintf(w, "%s replicas = %d is already set: no action needed\n", symbolInfo, target)
	// A refusal is shown with its reason
	case checkErr != nil:
		// Print the refusal
		fmt.Fprintf(w, "%s %v\n", symbolFail, checkErr)
		// A refused wanted value gives the refusal exit code
		code = exitRefused
	// The change would be allowed
	default:
		// Say that apply mode would make this change
		fmt.Fprintf(w, "%s replicas %d -> %d would be allowed\n", symbolPass, st.Replicas, target)
	}
	// Point to the ceiling when memory would allow more
	if res.Suggested > in.Ceiling {
		// Explain how to use the suggestion
		fmt.Fprintf(w, "%s the green zone fits more than the ceiling; raise slotCeiling in the settings to allow up to %d\n", symbolInfo, res.Suggested)
	}

	// Section 4: warnings and risks
	fmt.Fprintln(w, "== 4. Warnings and risks ==")
	// Print the warnings from the live state
	for _, s := range stateWarnings(cfg, st, res) {
		// One line per warning
		fmt.Fprintln(w, symbolWarn+" "+s)
	}
	// Print the standing risks from the NVIDIA documentation
	for _, s := range []string{
		"a change restarts the device plugin; use a maintenance window", // official recommendation
		"no memory or fault isolation between slices",                   // official limitation
		"more slices do not give more compute",                          // official limitation
	} {
		// One line per risk
		fmt.Fprintln(w, symbolWarn+" "+s)
	}

	// Section 5: who would be affected by a change
	fmt.Fprintln(w, "== 5. Pods affected by a change ==")
	// Print every GPU pod again as the impact list
	for _, p := range st.Pods {
		// One line per pod
		fmt.Fprintf(w, "  %s/%s (%s)\n", p.Namespace, p.Name, p.Phase)
	}
	// Say so when no pod would be affected
	if len(st.Pods) == 0 {
		// One line instead of the list
		fmt.Fprintln(w, "  none")
	}

	// Section 6: the commands apply mode would run
	fmt.Fprintln(w, "== 6. Commands apply mode would run (shown only, NOT run) ==")
	// Print the backup command
	fmt.Fprintf(w, "  kubectl get configmap %s -n %s -o json   (saved to %s, root-only)\n", cfg.ConfigMapName, cfg.Namespace, cfg.BackupDir)
	// Print the change command
	fmt.Fprintf(w, "  kubectl patch configmap %s -n %s   (only replicas inside key %q: %d -> %d)\n", cfg.ConfigMapName, cfg.Namespace, cfg.ConfigMapKey, st.Replicas, target)
	// Print the restart command
	fmt.Fprintf(w, "  kubectl rollout restart daemonset/%s -n %s\n", cfg.DaemonSetName, cfg.Namespace)
	// Print the wait command
	fmt.Fprintf(w, "  kubectl rollout status daemonset/%s -n %s --timeout=%ds\n", cfg.DaemonSetName, cfg.Namespace, cfg.RolloutTimeoutSeconds)
	// Print the final line
	fmt.Fprintln(w, "REPORT ONLY - nothing was changed")
	// Return the exit code
	return code
}
