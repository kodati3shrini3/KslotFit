// Step G-8.2: unit tests for monitor mode
// Simple description: proves that the window shows the GPU side when Kubernetes is not
// reachable, that it does not do so when Kubernetes works, and that it needs the GPU.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"errors"  // errors makes the failing calls
	"strings" // strings recognises the program names
	"testing" // testing is the Go unit test framework
)

// breakCommands makes every call whose program name contains one of the words fail
func breakCommands(t *testing.T, f *fakeCluster, words ...string) {
	// Remember the current runner
	old := runCmd
	// Put it back when the test ends
	t.Cleanup(func() { runCmd = old })
	// The new runner answers like the fake cluster, except for the broken programs
	runCmd = func(timeout int, program string, args ...string) ([]byte, error) {
		// A broken program fails like a missing or unreachable tool
		for _, w := range words {
			// Compare the program name
			if strings.Contains(program, w) {
				// Fail
				return nil, errors.New(program + " failed: exit status 1: The connection to the server was refused")
			}
		}
		// Everything else is answered by the fake cluster
		return f.run(timeout, program, args...)
	}
}

// TestMonitorModeWithoutKubernetes checks that the GPU side is still delivered
func TestMonitorModeWithoutKubernetes(t *testing.T) {
	// A window with a pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2, gpuUtil: 37}
	// Build the window
	_, h := newTestServer(t, f)
	// Kubernetes cannot be reached
	breakCommands(t, f, "kubectl")
	// Ask for the state
	code, out := call(h, "GET", "/api/state", "127.0.0.1:8762", "secret", "")
	// The answer must say monitor mode and carry the reason
	if code != 200 || out["monitor"] != true || !strings.Contains(out["error"].(string), "Kubernetes is not reachable") {
		// Report the wrong answer
		t.Fatalf("code %d: monitor=%v error=%v", code, out["monitor"], out["error"])
	}
	// The GPU side must be filled: pool, GPU with its compute, and the process
	st := out["state"].(map[string]any)
	// The pool of the pretend machine is about 121.7 GiB
	if st["PoolGiB"].(float64) < 100 {
		// Report the wrong pool
		t.Fatalf("pool: %v", st["PoolGiB"])
	}
	// One GPU with the compute of the pretend nvidia-smi
	gpus := st["Gpus"].([]any)
	// Check the GPU
	if len(gpus) != 1 || gpus[0].(map[string]any)["UtilPercent"].(float64) != 37 {
		// Report the wrong GPU list
		t.Fatalf("gpus: %v", gpus)
	}
	// The pretend process of about 34 GiB is listed
	if procs, _ := st["Procs"].([]any); len(procs) != 1 {
		// Report the wrong list
		t.Fatalf("procs: %v", st["Procs"])
	}
	// The memory gauge has its used share
	if out["budget"].(map[string]any)["UsedPercent"].(float64) <= 0 {
		// Report the missing figure
		t.Fatalf("budget: %v", out["budget"])
	}
}

// TestNoMonitorModeWhenKubernetesWorks checks the normal view stays normal
func TestNoMonitorModeWhenKubernetesWorks(t *testing.T) {
	// A window with a pretend cluster that works
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Ask for the state
	_, out := call(h, "GET", "/api/state", "127.0.0.1:8762", "secret", "")
	// No monitor mode and no error
	if out["monitor"] != false || out["error"] != "" {
		// Report the wrong answer
		t.Fatalf("monitor=%v error=%v", out["monitor"], out["error"])
	}
}

// TestMonitorNeedsTheGpu checks that without Kubernetes and without nvidia-smi only the error is shown
func TestMonitorNeedsTheGpu(t *testing.T) {
	// A window with a pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Build the window
	_, h := newTestServer(t, f)
	// Both tools fail
	breakCommands(t, f, "kubectl", "nvidia-smi")
	// Ask for the state
	_, out := call(h, "GET", "/api/state", "127.0.0.1:8762", "secret", "")
	// No monitor mode, but the error is there
	if out["monitor"] != false || !strings.Contains(out["error"].(string), "Kubernetes is not reachable") {
		// Report the wrong answer
		t.Fatalf("monitor=%v error=%v", out["monitor"], out["error"])
	}
}

// TestKubernetesErrorOtherThanUnreachableIsNotMonitor checks that a broken ConfigMap stays a plain error
func TestKubernetesErrorOtherThanUnreachableIsNotMonitor(t *testing.T) {
	// A pretend cluster whose ConfigMap has no replicas value
	f := &fakeCluster{text: "version: v1\n", allocatable: 2}
	// Build the window
	_, h := newTestServer(t, f)
	// Ask for the state
	_, out := call(h, "GET", "/api/state", "127.0.0.1:8762", "secret", "")
	// An error, but not monitor mode: Kubernetes answered
	if out["monitor"] != false || out["error"] == "" {
		// Report the wrong answer
		t.Fatalf("monitor=%v error=%v", out["monitor"], out["error"])
	}
}
