// Step G-3.5: unit tests for kslotfit apply mode and rollback
// Simple description: a pretend cluster (no real kubectl) proves that apply
// changes only the replicas number, verifies, and rolls back when a check fails.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"bytes"         // bytes collects the printed log
	"encoding/json" // json reads the patch that apply sends
	"errors"        // errors builds the answer for unknown calls
	"fmt"           // fmt builds the pretend kubectl output
	"os"            // os reads the backup folder
	"path/filepath" // filepath builds test paths
	"strings"       // strings inspects the pretend command line
	"testing"       // testing is the Go unit test framework
	"time"          // time shortens the waits
)

// fakeCluster is a pretend cluster that answers like kubectl and nvidia-smi
type fakeCluster struct {
	text         string // time-slicing text in the pretend ConfigMap
	allocatable  int    // slots the pretend node offers
	restarts     int    // restart count of the pretend model pod
	ignoreChange bool   // true: the node never picks up a new value (forces a failed check)
	bumpRestarts bool   // true: the model pod restarts when the plugin restarts
	patches      int    // how many times the ConfigMap was patched
	pluginStarts int    // how many times the device plugin was restarted
	noPods       bool   // true: no GPU pod runs (an idle machine)
	gpuUtil      int    // GPU compute utilization the pretend nvidia-smi reports
	labelFixed   string // when set, the node label stays at this value (like a label that gpu-feature-discovery has not refreshed)
}

// run answers one pretend command
func (f *fakeCluster) run(_ int, program string, args ...string) ([]byte, error) {
	// Join the arguments for simple matching
	line := strings.Join(args, " ")
	// Pick the answer by what was asked
	switch {
	// GPU list: a unified-memory GPU without its own memory figure
	case strings.Contains(line, "--query-gpu"):
		// Answer like the DGX Spark
		return []byte(fmt.Sprintf("0, NVIDIA GB10, %d, [N/A]\n", f.gpuUtil)), nil
	// GPU process list: one model process of about 34 GiB
	case strings.Contains(line, "--query-compute-apps"):
		// Answer with one process
		return []byte("999999, VLLM::EngineCore, 35000\n"), nil
	// Node list: one GPU node with the current slots and label
	case strings.HasPrefix(line, "get nodes"):
		// Answer with the pretend node
		label := fmt.Sprint(f.allocatable)
		// A fixed label stays as it is, whatever the node offers
		if f.labelFixed != "" {
			// Use the fixed label
			label = f.labelFixed
		}
		// Answer with the pretend node
		return []byte(fmt.Sprintf(`{"items":[{"metadata":{"name":"n1","labels":{"nvidia.com/gpu.replicas":"%s","nvidia.com/gpu.count":"1"}},"status":{"allocatable":{"nvidia.com/gpu":"%d"}}}]}`, label, f.allocatable)), nil
	// Pod list: one running model pod with one slot
	case strings.HasPrefix(line, "get pods"):
		// An idle machine has no GPU pod
		if f.noPods {
			// Answer with an empty list
			return []byte(`{"items":[]}`), nil
		}
		// Answer with the pretend pod
		return []byte(fmt.Sprintf(`{"items":[{"metadata":{"namespace":"m","name":"vllm","uid":"u1"},"spec":{"containers":[{"resources":{"limits":{"nvidia.com/gpu":"1"}}}]},"status":{"phase":"Running","containerStatuses":[{"restartCount":%d}]}}]}`, f.restarts)), nil
	// ConfigMap read: the current text under the key "any"
	case strings.HasPrefix(line, "get configmap"):
		// Build the answer with proper JSON quoting
		data, _ := json.Marshal(map[string]map[string]string{"data": {"any": f.text}})
		// Answer with the pretend ConfigMap
		return data, nil
	// ConfigMap patch: store the new text
	case strings.HasPrefix(line, "patch configmap"):
		// Prepare to read the patch
		var p map[string]map[string]string
		// The patch is the last argument
		if err := json.Unmarshal([]byte(args[len(args)-1]), &p); err != nil {
			// A broken patch is an error
			return nil, err
		}
		// Store the new text and count the patch
		f.text, f.patches = p["data"]["any"], f.patches+1
		// Answer like kubectl
		return []byte("patched"), nil
	// Device plugin restart: the node picks up the value from the ConfigMap
	case strings.HasPrefix(line, "rollout restart"):
		// Count the restart
		f.pluginStarts++
		// Read the value that is in the ConfigMap now
		n, _ := parseReplicas(f.text)
		// A healthy node offers the new value after the restart
		if !f.ignoreChange {
			// Take over the value
			f.allocatable = n
		}
		// A fragile pod restarts together with the plugin
		if f.bumpRestarts {
			// Raise its restart count
			f.restarts++
		}
		// Answer like kubectl
		return []byte("restarted"), nil
	// DaemonSet lookup: the device plugin exists
	case strings.HasPrefix(line, "get daemonset"):
		// Answer like kubectl
		return []byte("daemonset.apps/nvidia-device-plugin-daemonset"), nil
	// Rollout wait: always finished at once
	case strings.HasPrefix(line, "rollout status"):
		// Answer like kubectl
		return []byte("rolled out"), nil
	}
	// Anything else was not expected
	return nil, errors.New("unexpected call: " + program + " " + line)
}

// setup wires the pretend cluster in and returns test settings
func setup(t *testing.T, f *fakeCluster) Config {
	// No load pin from an earlier test
	resetSlotPins()
	// Remember the real functions
	oldRun, oldRead, oldRoot, oldPoll, oldSettle, oldLook, oldSample := runCmd, readFile, isRoot, pollInterval, settleUnit, lookPath, sampleUnit
	// Put the real functions back when the test ends
	t.Cleanup(func() {
		// Restore every replaced function
		runCmd, readFile, isRoot, pollInterval, settleUnit, lookPath, sampleUnit = oldRun, oldRead, oldRoot, oldPoll, oldSettle, oldLook, oldSample
	})
	// Pretend that kubectl and nvidia-smi are installed
	lookPath = func(name string) (string, error) { return "/usr/bin/" + name, nil }
	// Use the pretend cluster instead of kubectl and nvidia-smi
	runCmd = f.run
	// Pretend to be root
	isRoot = func() bool { return true }
	// Make all waits tiny
	pollInterval, settleUnit, sampleUnit = time.Millisecond, time.Millisecond, time.Millisecond
	// Pretend the machine has a 121.7 GiB pool with 65 GiB available
	readFile = func(name string) ([]byte, error) {
		// Answer the memory file
		if name == "/proc/meminfo" {
			// Return the pretend memory figures
			return []byte("MemTotal: 127611699 kB\nMemAvailable: 68157440 kB\n"), nil
		}
		// Every other file does not exist
		return nil, os.ErrNotExist
	}
	// Start from the defaults
	cfg := defaultConfig()
	// Allow up to 4 slots in the tests
	cfg.SlotCeiling = 4
	// Keep backups and the log inside the test folder
	cfg.BackupDir, cfg.LogFile = filepath.Join(t.TempDir(), "backup"), filepath.Join(t.TempDir(), "log", "kslotfit.log")
	// The older tests check other things, so the rollback proof is off here (proof_test.go switches it on)
	cfg.RequireRollbackProof = false
	// Give up quickly when a node check fails
	cfg.RolloutTimeoutSeconds, cfg.SettleSeconds = 1, 1
	// Return the test settings
	return cfg
}

// backups counts the backup files in the test folder
func backups(cfg Config) int {
	// List the backup files
	files, _ := filepath.Glob(filepath.Join(cfg.BackupDir, "*.json"))
	// Return how many there are
	return len(files)
}

// TestApplySuccess checks the happy path: 2 -> 3 with backup and only the number changed
func TestApplySuccess(t *testing.T) {
	// Pretend cluster with the DGX text and 2 slots
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// Apply 3 slots
	code := applyChange(cfg, 3, true, false, true, &buf)
	// The text must differ from the original only in the replicas number
	want := strings.Replace(sampleSlicing, "replicas: 2", "replicas: 3", 1)
	// Check exit code, text, node, one backup, one patch and one restart
	if code != exitOK || f.text != want || f.allocatable != 3 || backups(cfg) != 1 || f.patches != 1 || f.pluginStarts != 1 {
		// Report the wrong outcome
		t.Fatalf("code %d, fake %+v\n%s", code, f, buf.String())
	}
	// The lock must be free again (the lock file itself stays, only the kernel lock is released)
	release, lerr := lock(cfg)
	// A lock that is still held would be a failure
	if lerr != nil {
		// Report the held lock
		t.Fatalf("the lock was not released after the change: %v", lerr)
	}
	// Release it again
	release()
}

// TestApplyRollsBackWhenNodeIgnoresChange checks automatic rollback after a failed node check
func TestApplyRollsBackWhenNodeIgnoresChange(t *testing.T) {
	// Pretend cluster whose node never offers the new value
	f := &fakeCluster{text: sampleSlicing, allocatable: 2, ignoreChange: true}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// Apply 3 slots
	code := applyChange(cfg, 3, true, false, true, &buf)
	// The text must be the original again and the exit code must say "rolled back"
	if code != exitRolledBack || f.text != sampleSlicing || f.patches != 2 || f.pluginStarts != 2 {
		// Report the wrong outcome
		t.Fatalf("code %d, fake %+v\n%s", code, f, buf.String())
	}
}

// TestApplyRollsBackWhenPodRestarts checks automatic rollback when a model pod restarts
func TestApplyRollsBackWhenPodRestarts(t *testing.T) {
	// Pretend cluster whose model pod restarts with the plugin
	f := &fakeCluster{text: sampleSlicing, allocatable: 2, bumpRestarts: true}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// Apply 3 slots
	code := applyChange(cfg, 3, true, false, true, &buf)
	// The text and the node must be back at 2 and the exit code must say "rolled back"
	if code != exitRolledBack || f.text != sampleSlicing || f.allocatable != 2 || !strings.Contains(buf.String(), "restarted (0 -> 1)") {
		// Report the wrong outcome
		t.Fatalf("code %d, fake %+v\n%s", code, f, buf.String())
	}
}

// TestRehearsal checks that a rehearsal applies, verifies and then undoes the change
func TestRehearsal(t *testing.T) {
	// Pretend healthy cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// Apply 3 slots as a rehearsal
	code := applyChange(cfg, 3, true, true, true, &buf)
	// The cluster must be back at 2 after two patches and two restarts, with exit code OK
	if code != exitOK || f.text != sampleSlicing || f.allocatable != 2 || f.patches != 2 || f.pluginStarts != 2 || !strings.Contains(buf.String(), "rehearsal passed") {
		// Report the wrong outcome
		t.Fatalf("code %d, fake %+v\n%s", code, f, buf.String())
	}
}

// TestApplyNoActionAndRefusals checks that nothing is touched when nothing may change
func TestApplyNoActionAndRefusals(t *testing.T) {
	// Pretend healthy cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// Same value: no action and exit code OK
	if code := applyChange(cfg, 2, true, false, true, &buf); code != exitOK {
		// Report the wrong exit code
		t.Fatalf("same value: code %d", code)
	}
	// Above the ceiling of 4: refused
	if code := applyChange(cfg, 5, true, false, true, &buf); code != exitRefused {
		// Report the wrong exit code
		t.Fatalf("above ceiling: code %d", code)
	}
	// Not root: refused
	isRoot = func() bool { return false }
	// Try to apply 3 slots without root
	if code := applyChange(cfg, 3, true, false, true, &buf); code != exitRefused {
		// Report the wrong exit code
		t.Fatalf("not root: code %d", code)
	}
	// In all three cases no patch, no restart and no backup may have happened
	if f.patches != 0 || f.pluginStarts != 0 || backups(cfg) != 0 {
		// Report the unwanted change
		t.Fatalf("cluster was touched: %+v", f)
	}
}

// TestRollbackCommand checks that the rollback command restores the newest backup
func TestRollbackCommand(t *testing.T) {
	// Pretend healthy cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// First make a real change to 3 so that a backup exists
	if code := applyChange(cfg, 3, true, false, true, &buf); code != exitOK {
		// Report the failed preparation
		t.Fatalf("apply: code %d\n%s", code, buf.String())
	}
	// Then restore the newest backup
	code := rollbackLatest(cfg, true, &buf)
	// The cluster must be back at the original text and 2 slots
	if code != exitOK || f.text != sampleSlicing || f.allocatable != 2 {
		// Report the wrong outcome
		t.Fatalf("code %d, fake %+v\n%s", code, f, buf.String())
	}
}

// TestSetReplicasKeepsEverythingElse checks that only the number changes
func TestSetReplicasKeepsEverythingElse(t *testing.T) {
	// Change the DGX text to 4 slots
	got, err := setReplicas(sampleSlicing, 4)
	// Only the number may differ
	if err != nil || got != strings.Replace(sampleSlicing, "replicas: 2", "replicas: 4", 1) {
		// Report the wrong text
		t.Fatalf("unexpected: %q %v", got, err)
	}
}

// TestLabelLagIsNotAFailure proves that a node label that still shows the old number does not fail or roll back the change (found on the DGX)
func TestLabelLagIsNotAFailure(t *testing.T) {
	// The node offers the new slots but its label stays at 2, as gpu-feature-discovery has not refreshed it
	f := &fakeCluster{text: sampleSlicing, allocatable: 2, labelFixed: "2"}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// Apply 3 slots
	code := applyChange(cfg, 3, true, false, true, &buf)
	// The change must succeed, keep 3 slots and mention the label only as a note
	if code != exitOK || f.allocatable != 3 || f.patches != 1 || !strings.Contains(buf.String(), "note: node n1 label replicas is \"2\"") {
		// Report the wrong outcome
		t.Fatalf("code %d, fake %+v\n%s", code, f, buf.String())
	}
}

// TestStaleLock proves that a lock file left behind never blocks, and that a real holder is respected
func TestStaleLock(t *testing.T) {
	// Test settings with their own backup folder
	cfg := setup(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Create the folder and name the lock file
	os.MkdirAll(cfg.BackupDir, 0o700)
	path := filepath.Join(cfg.BackupDir, "kslotfit.lock")
	// A lock of a process that does not exist is stale
	os.WriteFile(path, []byte("999999\n"), 0o600)
	// Taking the lock must work and replace the file
	release, err := lock(cfg)
	// Report a refusal
	if err != nil {
		t.Fatalf("stale lock with a dead process was not taken over: %v", err)
	}
	// Release it again
	release()
	// A leftover file naming a live process (a recycled number) does not block, because nobody holds the kernel lock
	os.WriteFile(path, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0o600)
	// Taking the lock must work
	held, herr := lock(cfg)
	// Report a refusal
	if herr != nil {
		t.Fatalf("a leftover file blocked the lock: %v", herr)
	}
	// While it is held, a second taker must be refused
	if again, err := lock(cfg); err == nil {
		// Release the unexpected lock
		again()
		// Report the failure
		t.Fatal("a held lock was taken over")
	}
	// Release the holder
	held()
	// An empty lock file of an older kslotfit, older than a minute, is stale
	os.WriteFile(path, nil, 0o600)
	// Make the file two minutes old
	old := time.Now().Add(-2 * time.Minute)
	os.Chtimes(path, old, old)
	// Taking the lock must work
	if release, err := lock(cfg); err != nil {
		t.Fatalf("old empty lock file was not taken over: %v", err)
	} else {
		// Release it again
		release()
	}
}

// TestLoadGate proves that a change is refused while the GPU has load, and allowed when idle or when the loss is accepted
func TestLoadGate(t *testing.T) {
	// Busy machine: one running pod, so the change must be refused and nothing may be touched
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Collect the log here
	var buf bytes.Buffer
	// Apply without accepting the load
	code := applyChange(cfg, 3, true, false, false, &buf)
	// Refused, no backup, no patch, no restart
	if code != exitRefused || f.patches != 0 || f.pluginStarts != 0 || backups(cfg) != 0 || !strings.Contains(buf.String(), "refused: the GPU has load") {
		// Report the wrong outcome
		t.Fatalf("busy machine was not refused: code %d, fake %+v\n%s", code, f, buf.String())
	}
	// Accepting the loss on purpose lets the change go on and writes the decision into the log
	buf.Reset()
	// Apply with the load accepted
	code = applyChange(cfg, 3, true, false, true, &buf)
	// The change worked and the log says that the load was accepted
	if code != exitOK || f.patches != 1 || !strings.Contains(buf.String(), "load ACCEPTED by the user") {
		// Report the wrong outcome
		t.Fatalf("accepted load did not go on: code %d, fake %+v\n%s", code, f, buf.String())
	}
	// Idle machine: no pods and no compute, so no acceptance is needed
	idle := &fakeCluster{text: sampleSlicing, allocatable: 2, noPods: true}
	// Wire it in
	cfg2 := setup(t, idle)
	// Apply without accepting anything
	buf.Reset()
	// Run the change
	code = applyChange(cfg2, 3, true, false, false, &buf)
	// It must go through
	if code != exitOK || idle.patches != 1 || !strings.Contains(buf.String(), "load check: the GPU is idle") {
		// Report the wrong outcome
		t.Fatalf("idle machine was refused: code %d, fake %+v\n%s", code, idle, buf.String())
	}
	// Busy compute alone (no pods) is load too
	hot := &fakeCluster{text: sampleSlicing, allocatable: 2, noPods: true, gpuUtil: 55}
	// Wire it in
	cfg3 := setup(t, hot)
	// Try to apply
	buf.Reset()
	// Run the change
	code = applyChange(cfg3, 3, true, false, false, &buf)
	// It must be refused because of the compute
	if code != exitRefused || hot.patches != 0 || !strings.Contains(buf.String(), "GPU compute is at 55%") {
		// Report the wrong outcome
		t.Fatalf("busy compute was not refused: code %d, fake %+v\n%s", code, hot, buf.String())
	}
}

// TestRefusedWhenDiskTooFull proves that a change is refused, untouched, when the backup folder has too little free space
func TestRefusedWhenDiskTooFull(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2, noPods: true}
	// Wire it in
	cfg := setup(t, f)
	// Ask for far more free space than any disk has
	cfg.MinFreeDiskMiB = 1 << 40
	// Collect the log here
	var buf bytes.Buffer
	// Apply 3 slots
	code := applyChange(cfg, 3, true, false, false, &buf)
	// Refused with nothing touched
	if code != exitRefused || f.patches != 0 || f.pluginStarts != 0 || !strings.Contains(buf.String(), "free where the backups are") {
		// Report the wrong outcome
		t.Fatalf("full disk was not refused: code %d, fake %+v\n%s", code, f, buf.String())
	}
}

// TestDescribeBackups proves that the page can tell where the backups are and what Undo would set
func TestDescribeBackups(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2, noPods: true}
	// Wire it in
	cfg := setup(t, f)
	// Before the first change there is nothing
	if bi := describeBackups(cfg); !bi.Readable || bi.Count != 0 || bi.FreeBytes <= 0 {
		// Report the wrong picture
		t.Fatalf("empty picture wrong: %+v", bi)
	}
	// One change creates one backup
	var buf bytes.Buffer
	// Apply 3 slots
	if code := applyChange(cfg, 3, true, false, false, &buf); code != exitOK {
		// Report the failed change
		t.Fatalf("change failed: %d\n%s", code, buf.String())
	}
	// The backup holds the number before the change
	if bi := describeBackups(cfg); bi.Count != 1 || bi.NewestReplicas != 2 || bi.NewestBytes <= 0 || !strings.HasPrefix(bi.Newest, cfg.ConfigMapName) {
		// Report the wrong picture
		t.Fatalf("picture after the change wrong: %+v", bi)
	}
}
