// Step G-3.10: kslotfit load check
// Simple description: before any change kslotfit looks at what the GPU is doing.
// A change restarts the device plugin, so running work could be lost. The user
// must first cut the load, or accept the loss on purpose.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"fmt"     // fmt builds the reasons
	"math"    // math rounds the compute percentage
	"strings" // strings joins pod names
	"time"    // time spaces the compute samples
)

// sampleUnit is the length of one sample second; tests shorten it
var sampleUnit = time.Second

// Load describes what a change could interrupt
type Load struct {
	Busy    bool     `json:"busy"`    // true when there is load that a change could interrupt
	MaxUtil int      `json:"maxUtil"` // highest GPU compute percentage seen (-1 when not reported)
	Pods    []string `json:"pods"`    // GPU pods that hold or wait for a slot (namespace/name)
	Reasons []string `json:"reasons"` // the reasons in plain words
}

// maxUtil returns the highest compute percentage of all GPUs (-1 when none is reported)
func maxUtil(gpus []GpuInfo) float64 {
	// Start below any real value
	best := -1.0
	// Look at every GPU
	for _, g := range gpus {
		// Keep the highest value
		if g.UtilPercent > best {
			// Store it
			best = g.UtilPercent
		}
	}
	// Return the highest value
	return best
}

// loadFrom builds the load picture from a state and the highest compute value seen
func loadFrom(cfg Config, st State, util float64) Load {
	// Start with an empty picture; the lists are never nil so that JSON shows []
	l := Load{MaxUtil: int(math.Round(util)), Pods: []string{}, Reasons: []string{}}
	// Every running or pending GPU pod is work that a restart could interrupt
	for _, p := range st.Pods {
		// Other phases (finished, failed) hold no slot
		if p.Phase == "Running" || p.Phase == "Pending" {
			// Remember the pod
			l.Pods = append(l.Pods, p.Namespace+"/"+p.Name)
		}
	}
	// Pods are load
	if len(l.Pods) > 0 {
		// Say which pods
		l.Reasons = append(l.Reasons, fmt.Sprintf("%d GPU workload(s) are running or waiting: %s", len(l.Pods), strings.Join(l.Pods, ", ")))
	}
	// Compute activity at or above the idle limit is load too
	if util >= cfg.IdleUtilPercent && util >= 0 {
		// Say how busy the GPU is
		l.Reasons = append(l.Reasons, fmt.Sprintf("GPU compute is at %d%% (idle means below %.0f%%)", l.MaxUtil, cfg.IdleUtilPercent))
	}
	// Any reason means load
	l.Busy = len(l.Reasons) > 0
	// Return the picture
	return l
}

// readGpuUtil reads only the GPU list with compute utilization (one quick nvidia-smi call)
func readGpuUtil(cfg Config) ([]GpuInfo, error) {
	// Ask nvidia-smi for the same columns as the state does
	out, err := run(cfg, cfg.NvidiaSmiPath, "--query-gpu=index,name,utilization.gpu,memory.total", "--format=csv,noheader,nounits")
	// Pass a failed call on
	if err != nil {
		// Return the error
		return nil, err
	}
	// Read the GPUs
	gpus, _, _ := parseGpus(string(out))
	// Return them
	return gpus, nil
}

// measureLoad reads the state and samples the GPU compute once per second for loadSampleSeconds
func measureLoad(cfg Config) (Load, error) {
	// Read the full state first
	st, err := readState(cfg)
	// Without a state there is no load picture
	if err != nil {
		// Return the error
		return Load{}, err
	}
	// Start with the compute value of the state
	best := maxUtil(st.Gpus)
	// Take the remaining samples, one per second
	for i := 1; i < cfg.LoadSampleSeconds; i++ {
		// Wait one sample second
		time.Sleep(sampleUnit)
		// Read the GPUs again
		gpus, err := readGpuUtil(cfg)
		// A failed sample is ignored; the other samples still count
		if err != nil {
			// Try the next sample
			continue
		}
		// Keep the highest value of all samples
		if v := maxUtil(gpus); v > best {
			// Store it
			best = v
		}
	}
	// Build the picture from the state and the highest compute value
	return loadFrom(cfg, st, best), nil
}
