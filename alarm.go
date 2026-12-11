package main

// alarm.go: the memory alarm. While a model loads or unloads, the window warns loudly when little memory is free,
// and lists the biggest other programs so that the user can close what is not needed. The alarm only tells; it never stops anything.

import (
	"fmt"           // fmt builds the plain sentence
	"os"            // os reads the process files
	"path/filepath" // filepath finds the process folders
	"sort"          // sort orders the programs by memory
	"strconv"       // strconv reads the numbers of the process files
	"strings"       // strings cuts the lines of the process files
)

// procRoot is the folder with the process files (tests point it at a fake folder)
var procRoot = "/proc"

// maxPrograms is how many programs the alarm lists
const maxPrograms = 8

// minProgramGiB is the smallest program worth listing (smaller ones do not help)
const minProgramGiB = 0.1

// Program is one program that holds memory, for the alarm list (shown on screen only, never written to a log)
type Program struct {
	Name string  `json:"name"` // the program's short name as the system knows it
	GiB  float64 `json:"gib"`  // memory held by all its processes together
}

// Alarm is what the window needs to show the memory alarm
type Alarm struct {
	Active   bool      `json:"active"`   // true while the alarm sounds
	FreeGiB  float64   `json:"freeGiB"`  // memory free now
	FloorGiB float64   `json:"floorGiB"` // the floor from the settings
	Sound    bool      `json:"sound"`    // true when the settings allow the beep
	Why      string    `json:"why"`      // the headline in plain words
	Programs []Program `json:"programs"` // the biggest other programs (only while the alarm is active)
}

// memoryAlarm decides whether the alarm sounds: a model is loading or unloading, and little memory is free or the red limit is reached
func memoryAlarm(cfg Config, st State, b BudgetResult, busy bool) Alarm {
	// The base of the answer
	a := Alarm{FloorGiB: cfg.AlarmFloorGiB, Sound: cfg.AlarmSound}
	// Memory that is really free now (the pool minus what is in use)
	a.FreeGiB = st.PoolGiB - b.UsedGiB
	// A floor of 0 switches the alarm off, and nothing loads or unloads: no alarm
	if cfg.AlarmFloorGiB <= 0 || !busy {
		// Quiet
		return a
	}
	// Less memory free than the floor
	low := a.FreeGiB < cfg.AlarmFloorGiB
	// Or the red limit is reached
	red := b.Zone == "red"
	// Neither: quiet
	if !low && !red {
		// Quiet
		return a
	}
	// The alarm sounds
	a.Active = true
	// The headline: the issue first
	a.Why = fmt.Sprintf("Memory is low: %.1f GiB free (floor %.1f GiB).", a.FreeGiB, cfg.AlarmFloorGiB)
	// The red limit says more
	if red && !low {
		// Name the zone
		a.Why = fmt.Sprintf("Memory is in the red zone: %.0f%% in use, %.1f GiB free (floor %.1f GiB).", b.UsedPercent, a.FreeGiB, cfg.AlarmFloorGiB)
	}
	// The programs that could be closed
	a.Programs = topPrograms(maxPrograms)
	// Done
	return a
}

// topPrograms lists the biggest programs outside Kubernetes by memory, biggest first (a best effort: an unreadable process is skipped)
func topPrograms(limit int) []Program {
	// Every process folder
	dirs, _ := filepath.Glob(filepath.Join(procRoot, "[0-9]*"))
	// Memory per program name
	sum := map[string]float64{}
	// Look at each process
	for _, d := range dirs {
		// Processes of pods are not "other programs": they belong to the models, so they are skipped
		if cg, err := os.ReadFile(filepath.Join(d, "cgroup")); err == nil && strings.Contains(string(cg), "kubepods") {
			// Next process
			continue
		}
		// Its name and memory
		raw, err := os.ReadFile(filepath.Join(d, "status"))
		// An unreadable process is skipped
		if err != nil {
			// Next process
			continue
		}
		// The two values
		name, kib := "", 0.0
		// Read the lines
		for _, line := range strings.Split(string(raw), "\n") {
			// The name line
			if strings.HasPrefix(line, "Name:") {
				// Keep the name
				name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
			}
			// The resident memory line (in KiB)
			if strings.HasPrefix(line, "VmRSS:") {
				// The first word after the label is the number
				if f := strings.Fields(strings.TrimPrefix(line, "VmRSS:")); len(f) > 0 {
					// Read it
					if v, perr := strconv.ParseFloat(f[0], 64); perr == nil {
						// Keep it
						kib = v
					}
				}
			}
		}
		// Kernel threads have no memory of their own, and a process without a name cannot be shown
		if name == "" || kib <= 0 {
			// Next process
			continue
		}
		// Add to its program
		sum[name] += kib / 1024 / 1024
	}
	// Turn the map into a list
	out := []Program{}
	// Only programs that matter
	for n, g := range sum {
		// Too small to help
		if g < minProgramGiB {
			// Next
			continue
		}
		// Keep it
		out = append(out, Program{Name: n, GiB: g})
	}
	// Biggest first, equal sizes by name so that the list does not jump
	sort.Slice(out, func(i, j int) bool {
		// Equal memory: by name
		if out[i].GiB == out[j].GiB {
			// Alphabetical
			return out[i].Name < out[j].Name
		}
		// Bigger first
		return out[i].GiB > out[j].GiB
	})
	// Cut the list
	if len(out) > limit {
		// Keep the biggest
		out = out[:limit]
	}
	// The list
	return out
}
