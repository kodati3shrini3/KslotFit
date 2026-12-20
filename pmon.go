// Step G-4.1: share of GPU time per workload
// Simple description: while the window is open, nvidia-smi pmon is read in the
// background. Each GPU process gets a percentage (its share of the GPU time in
// the last second). The process id is linked to its pod through its cgroup, so
// the window can show which workload is using the GPU right now.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"context" // context stops a pmon call that hangs
	"fmt"     // fmt builds the /proc path of a process
	"os/exec" // exec calls nvidia-smi
	"strconv" // strconv turns text into numbers
	"strings" // strings splits the pmon lines
	"sync"    // sync protects the readings
	"time"    // time measures how old a reading is
)

// pmonRow is one reading of one GPU process
type pmonRow struct {
	Type string // C (compute), G (graphics) or M (both)
	Sm   int    // share of GPU time in percent; -1 when the process did not compute in that second
}

// pmonSampler keeps the newest pmon reading of every GPU process
type pmonSampler struct {
	mu      sync.Mutex      // protects everything below
	rows    map[int]pmonRow // newest reading per process id
	at      time.Time       // when the newest complete reading arrived
	asked   time.Time       // when the window asked last
	running bool            // true while the background reader runs
}

// sampler is the one reader of this program
var sampler = &pmonSampler{rows: map[int]pmonRow{}}

// pmonFresh is how old a reading may be and still count
const pmonFresh = 8 * time.Second

// pmonIdleStop is how long the reader keeps going after the window stopped asking
const pmonIdleStop = 10 * time.Second

// startPmon starts the background reader; tests replace it so that no program is called
var startPmon = func(cfg Config) {
	// Run the reader beside the web server
	go sampler.loop(cfg)
}

// parsePmonLine reads one line of "nvidia-smi pmon -s u" output
func parsePmonLine(line string) (pid int, row pmonRow, ok bool) {
	// Split the line into its columns
	f := strings.Fields(line)
	// Header lines start with # and short lines are not readings
	if len(f) < 4 || strings.HasPrefix(f[0], "#") {
		// Nothing to read here
		return 0, pmonRow{}, false
	}
	// Column 2 is the process id
	pid, err := strconv.Atoi(f[1])
	// A line without a process id is not a reading
	if err != nil {
		// Nothing to read here
		return 0, pmonRow{}, false
	}
	// Column 3 is the type and column 4 is the share of GPU time ("-" means it did not compute)
	row = pmonRow{Type: f[2], Sm: -1}
	// Turn a number into the share
	if n, err := strconv.Atoi(f[3]); err == nil {
		// Keep the share
		row.Sm = n
	}
	// Return the reading
	return pid, row, true
}

// setBatch stores one complete pmon output; later lines of the same process win
func (p *pmonSampler) setBatch(text string, now time.Time) {
	// Collect the readings of this batch
	rows := map[int]pmonRow{}
	// Read every line in order (the second sample comes last and overrides the first)
	for _, line := range strings.Split(text, "\n") {
		// Read one line
		if pid, row, ok := parsePmonLine(line); ok {
			// Keep the newest reading of the process
			rows[pid] = row
		}
	}
	// Replace the old readings in one step
	p.mu.Lock()
	// Processes that ended are gone with the old map
	p.rows, p.at = rows, now
	// Release the lock
	p.mu.Unlock()
}

// snapshot returns the newest readings and whether they are fresh enough to trust
func (p *pmonSampler) snapshot() (map[int]pmonRow, bool) {
	// Protect the readings while copying
	p.mu.Lock()
	// Release the lock at the end
	defer p.mu.Unlock()
	// Copy the readings so that the caller can use them freely
	out := make(map[int]pmonRow, len(p.rows))
	// Copy each reading
	for k, v := range p.rows {
		// Store the copy
		out[k] = v
	}
	// Fresh means a complete reading arrived a moment ago
	return out, !p.at.IsZero() && time.Since(p.at) < pmonFresh
}

// touch tells the reader that the window is still looking, and starts the reader when needed
func (p *pmonSampler) touch(cfg Config) {
	// Protect the flags
	p.mu.Lock()
	// Remember the moment of this request
	p.asked = time.Now()
	// Start the reader only once
	start := !p.running
	// Mark it as running
	p.running = true
	// Release the lock
	p.mu.Unlock()
	// Start outside the lock
	if start {
		// Start the background reader
		startPmon(cfg)
	}
}

// loop calls nvidia-smi pmon again and again until the window stops asking
func (p *pmonSampler) loop(cfg Config) {
	// A context that ends the reader when nobody asks any more
	ctx, cancel := context.WithCancel(context.Background())
	// Release it when the reader ends
	defer cancel()
	// Watch the requests of the window in the background
	go func() {
		// Check every two seconds
		for {
			// Wait for the end or for the next check
			select {
			// The reader ended
			case <-ctx.Done():
				// Stop watching
				return
			// Time for a check
			case <-time.After(2 * time.Second):
				// Read the moment of the last request
				p.mu.Lock()
				// Nobody asked for a while
				idle := time.Since(p.asked) > pmonIdleStop
				// Release the lock
				p.mu.Unlock()
				// Stop the reader
				if idle {
					// End the context
					cancel()
					// Stop watching
					return
				}
			}
		}
	}()
	// Read until the context ends
	for ctx.Err() == nil {
		// Give each call at most 10 seconds
		cctx, ccancel := context.WithTimeout(ctx, 10*time.Second)
		// Two samples one second apart: the first sample has no share yet, the second does
		programsStarted.Add(1) // this program start counts too
		out, err := exec.CommandContext(cctx, cfg.NvidiaSmiPath, "pmon", "-c", "2", "-d", "1", "-s", "u").Output()
		// Release the call timer
		ccancel()
		// A good call updates the readings
		if err == nil {
			// Store the readings
			p.setBatch(string(out), time.Now())
		} else {
			// A failed call (no nvidia-smi, no GPU) waits before the next try
			select {
			// The reader ended
			case <-ctx.Done():
			// Try again later
			case <-time.After(3 * time.Second):
			}
		}
	}
	// Mark the reader as stopped so that the next request starts it again
	p.mu.Lock()
	// The flag
	p.running = false
	// Release the lock
	p.mu.Unlock()
}

// podShares turns the readings into the share of GPU time per pod (key: pod id); false when no fresh reading exists
func podShares() (map[string]int, bool) {
	// Take the newest readings
	rows, ok := sampler.snapshot()
	// The shares to return
	shares := map[string]int{}
	// Without fresh readings the page falls back to the whole-GPU figure
	if !ok {
		// Nothing trustworthy
		return shares, false
	}
	// Look at every GPU process
	for pid, r := range rows {
		// Graphics-only processes (Xorg, gnome-shell) do not belong to a workload
		if r.Type == "G" {
			// Go to the next process
			continue
		}
		// Read the cgroup of the process; it names the pod
		cg, err := readFile(fmt.Sprintf("/proc/%d/cgroup", pid))
		// A process that ended meanwhile is skipped
		if err != nil {
			// Go to the next process
			continue
		}
		// Find the pod id
		uid := podUIDFromCgroup(string(cg))
		// A process outside Kubernetes is skipped
		if uid == "" {
			// Go to the next process
			continue
		}
		// A process that did not compute counts as 0
		v := r.Sm
		// Keep the value at 0 or more
		if v < 0 {
			// Idle
			v = 0
		}
		// Add the share to its pod (one pod may have several processes)
		shares[uid] += v
	}
	// Return the shares
	return shares, true
}
