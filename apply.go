// Step G-3.5 (updated in G-3.9): kslotfit apply mode, backup and automatic rollback
// Simple description: the only file that changes the cluster. It backs up the
// ConfigMap, changes only the replicas number, restarts the device plugin,
// checks the result and undoes everything by itself when a check fails.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"encoding/json" // json writes the backup file and builds the patch
	"errors"        // errors builds refusal messages
	"fmt"           // fmt builds messages
	"io"            // io writes log lines to the screen and the file together
	"os"            // os creates the backup folder, the log file and the lock file
	"path/filepath" // filepath builds file paths and finds backup files
	"sort"          // sort finds the newest backup file
	"strconv"       // strconv turns numbers into text
	"strings"       // strings cleans the process number read from the lock file
	"syscall"       // syscall asks whether the process named in a lock file still exists
	"time"          // time stamps log lines and waits between checks
)

// isRoot tells whether kslotfit runs as root; tests replace it
var isRoot = func() bool { return os.Geteuid() == 0 }

// pollInterval is the pause between two checks while waiting; tests shorten it
var pollInterval = 5 * time.Second

// settleUnit is the length of one settle second; tests shorten it
var settleUnit = time.Second

// Backup is the content of one backup file
type Backup struct {
	Time          string          `json:"time"`          // when the backup was taken
	Namespace     string          `json:"namespace"`     // namespace of the ConfigMap
	ConfigMapName string          `json:"configMapName"` // name of the ConfigMap
	Key           string          `json:"key"`           // data key that holds the time-slicing text
	Text          string          `json:"text"`          // the time-slicing text before the change
	Replicas      int             `json:"replicas"`      // the replicas value before the change
	Object        json.RawMessage `json:"object"`        // the whole ConfigMap as kubectl returned it
}

// Logger writes every line with a timestamp to the screen and to the log file
type Logger struct {
	out  io.Writer // screen and file together
	file *os.File  // the open log file
	lang string    // the language of the lines (chosen at install); English when empty
}

// newLogger opens the log file and returns a logger
func newLogger(cfg Config, screen io.Writer) (*Logger, error) {
	// Create the log folder when it is missing (owner and group may enter)
	if err := os.MkdirAll(filepath.Dir(cfg.LogFile), 0o750); err != nil {
		// Without a log folder apply mode must not run (requirement F8)
		return nil, fmt.Errorf("cannot create log folder: %w", err)
	}
	// Open the log file for adding lines at the end
	f, err := os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0o640)
	// Without a log file apply mode must not run (requirement F8)
	if err != nil {
		// Return the problem
		return nil, fmt.Errorf("cannot open log file: %w", err)
	}
	// Share the log with the log group (a failure only means the log stays root-only)
	shareLogWithGroup(cfg)
	// Return a logger that writes to the screen and the file
	return &Logger{out: io.MultiWriter(screen, f), file: f, lang: knownLang(cfg.Language)}, nil
}

// logf writes one line with a timestamp
func (l *Logger) logf(format string, args ...any) {
	// Print the time, then the message in the language of the log (the English text is the key; a text without translation stays English)
	fmt.Fprintf(l.out, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), trf(l.lang, format, args...))
}

// close closes the log file
func (l *Logger) close() {
	// Close the file and ignore a late error
	l.file.Close()
}

// setReplicas returns the time-slicing text with only the replicas number changed
func setReplicas(text string, target int) (string, error) {
	// Make sure there is exactly one replicas line before touching anything
	if _, err := parseReplicas(text); err != nil {
		// Refuse to guess
		return "", err
	}
	// Replace only the number and keep the text before and after it
	changed := replicasLine.ReplaceAllString(text, "${1}"+strconv.Itoa(target)+"${3}")
	// Read the new text back as a safety check
	got, err := parseReplicas(changed)
	// The new text must carry exactly the wanted value
	if err != nil || got != target {
		// Refuse a result that is not what was wanted
		return "", errors.New("could not set the replicas value safely")
	}
	// Return the changed text
	return changed, nil
}

// writeBackup saves the current ConfigMap into a root-only file and returns its path
func writeBackup(cfg Config, text string, replicas int) (string, error) {
	// Create the backup folder so that only its owner (root) can enter it
	if err := os.MkdirAll(cfg.BackupDir, 0o700); err != nil {
		// Without a backup there is no change
		return "", fmt.Errorf("cannot create backup folder: %w", err)
	}
	// Read the whole ConfigMap for the record
	object, err := run(cfg, cfg.KubectlPath, "get", "configmap", cfg.ConfigMapName, "-n", cfg.Namespace, "-o", "json")
	// Without a backup there is no change
	if err != nil {
		// Return the problem
		return "", err
	}
	// Take the current time once
	now := time.Now()
	// Fill the backup record
	b := Backup{Time: now.Format(time.RFC3339), Namespace: cfg.Namespace, ConfigMapName: cfg.ConfigMapName, Key: cfg.ConfigMapKey, Text: text, Replicas: replicas, Object: object}
	// Turn the record into readable JSON
	data, err := json.MarshalIndent(b, "", "  ")
	// Without a backup there is no change
	if err != nil {
		// Return the problem
		return "", fmt.Errorf("cannot build backup: %w", err)
	}
	// Name the file after the ConfigMap and the time so that names sort by age
	path := filepath.Join(cfg.BackupDir, cfg.ConfigMapName+"-"+now.Format("20060102T150405.000")+".json")
	// Write the file so that only its owner (root) can read it
	if err := os.WriteFile(path, data, 0o600); err != nil {
		// Without a backup there is no change
		return "", fmt.Errorf("cannot write backup: %w", err)
	}
	// Return where the backup is
	return path, nil
}

// latestBackup reads the newest backup file of the configured ConfigMap
func latestBackup(cfg Config) (Backup, string, error) {
	// Prepare an empty record
	var b Backup
	// List the backup files of this ConfigMap
	files, err := filepath.Glob(filepath.Join(cfg.BackupDir, cfg.ConfigMapName+"-*.json"))
	// No file means nothing to restore
	if err != nil || len(files) == 0 {
		// Return a clear error
		return b, "", errors.New("no backup file found in " + cfg.BackupDir)
	}
	// Sort the names so that the newest is last
	sort.Strings(files)
	// Take the newest file
	path := files[len(files)-1]
	// Read it
	data, err := os.ReadFile(path)
	// A backup that cannot be read cannot be restored
	if err != nil {
		// Return the problem
		return b, path, fmt.Errorf("cannot read backup: %w", err)
	}
	// Turn the JSON back into a record
	if err := json.Unmarshal(data, &b); err != nil {
		// Return the problem
		return b, path, fmt.Errorf("backup %s is not valid: %w", path, err)
	}
	// A backup for another ConfigMap must not be restored here
	if b.Namespace != cfg.Namespace || b.ConfigMapName != cfg.ConfigMapName || b.Key != cfg.ConfigMapKey {
		// Return a clear error
		return b, path, errors.New("backup " + path + " belongs to a different ConfigMap or key")
	}
	// Return the record and its path
	return b, path, nil
}

// patchConfigMap writes a new time-slicing text into the one data key and touches nothing else
func patchConfigMap(cfg Config, text string) error {
	// Build a patch that names only the one data key
	patch, err := json.Marshal(map[string]map[string]string{"data": {cfg.ConfigMapKey: text}})
	// A patch that cannot be built is a programming error
	if err != nil {
		// Return the problem
		return err
	}
	// Ask kubectl to merge the patch into the ConfigMap
	_, err = run(cfg, cfg.KubectlPath, "patch", "configmap", cfg.ConfigMapName, "-n", cfg.Namespace, "--type", "merge", "-p", string(patch))
	// Return success or the problem
	return err
}

// restartPlugin restarts the device plugin DaemonSet and waits until it is ready again
func restartPlugin(cfg Config) error {
	// Name the DaemonSet the way kubectl expects it
	ds := "daemonset/" + cfg.DaemonSetName
	// Ask for the restart (the official way to load a changed ConfigMap)
	if _, err := run(cfg, cfg.KubectlPath, "rollout", "restart", ds, "-n", cfg.Namespace); err != nil {
		// Return the problem
		return err
	}
	// Wait for the restart to finish, with a little extra time for kubectl itself
	_, err := runCmd(cfg.RolloutTimeoutSeconds+15, cfg.KubectlPath, "rollout", "status", ds, "-n", cfg.Namespace, "--timeout="+strconv.Itoa(cfg.RolloutTimeoutSeconds)+"s")
	// Return success or the problem
	return err
}

// waitNodes waits until every GPU node offers the wanted number of slots (and shows the label)
func waitNodes(cfg Config, want int) error {
	// Work out when to give up
	deadline := time.Now().Add(time.Duration(cfg.RolloutTimeoutSeconds) * time.Second)
	// Remember the last thing that was seen for the error message
	last := "no GPU node seen"
	// Check again and again until the deadline
	for {
		// Read the GPU nodes
		nodes, err := readNodes(cfg)
		// Assume success for this round when nodes were read
		ok := err == nil && len(nodes) > 0
		// Remember a read problem
		if err != nil {
			// Keep the error text
			last = err.Error()
		}
		// Look at every GPU node
		for _, n := range nodes {
			// The node must offer exactly the wanted slots
			if n.Allocatable != want {
				// Remember what was wrong and fail this round
				ok, last = false, fmt.Sprintf("node %s offers %d slot(s), wanted %d", n.Name, n.Allocatable, want)
			}
			// The node label is NOT checked here: the label is refreshed later by gpu-feature-discovery, not by the device plugin
		}
		// Everything matches
		if ok {
			// Report success
			return nil
		}
		// Give up at the deadline
		if time.Now().After(deadline) {
			// Report what was last seen
			return errors.New("node check failed: " + last)
		}
		// Wait a moment before the next round
		time.Sleep(pollInterval)
	}
}

// checkPods compares the GPU pods with how they were before the change
func checkPods(cfg Config, before []GpuPod) error {
	// Read the GPU pods as they are now
	now, err := readPods(cfg)
	// A pod list that cannot be read counts as a failed check
	if err != nil {
		// Return the problem
		return err
	}
	// Index the current pods by their id
	byUID := map[string]GpuPod{}
	// Fill the index
	for _, p := range now {
		// Store the pod under its id
		byUID[p.UID] = p
	}
	// Look at every pod that was running before the change
	for _, b := range before {
		// Pods that were not running before are not judged
		if b.Phase != "Running" {
			// Go to the next pod
			continue
		}
		// Find the same pod now
		cur, found := byUID[b.UID]
		// A missing pod was deleted or replaced
		if !found {
			// Report the pod
			return fmt.Errorf("pod %s/%s is gone (deleted or replaced)", b.Namespace, b.Name)
		}
		// The pod must still be running
		if cur.Phase != "Running" {
			// Report the pod
			return fmt.Errorf("pod %s/%s is %s, not Running", b.Namespace, b.Name, cur.Phase)
		}
		// The restart count must not have risen
		if cur.Restarts > b.Restarts {
			// Report the pod
			return fmt.Errorf("pod %s/%s restarted (%d -> %d)", b.Namespace, b.Name, b.Restarts, cur.Restarts)
		}
	}
	// All pods survived
	return nil
}

// changeAndVerify writes the text, restarts the plugin and checks nodes and pods
func changeAndVerify(cfg Config, text string, want int, before []GpuPod, log *Logger) error {
	// Write the new text into the ConfigMap
	log.logf("patching ConfigMap %s/%s key %q to replicas = %d", cfg.Namespace, cfg.ConfigMapName, cfg.ConfigMapKey, want)
	// Stop at a failed patch
	if err := patchConfigMap(cfg, text); err != nil {
		// Return the problem
		return err
	}
	// Restart the device plugin so that it loads the new value
	log.logf("restarting daemonset %s/%s and waiting for the rollout", cfg.Namespace, cfg.DaemonSetName)
	// Stop at a failed restart
	if err := restartPlugin(cfg); err != nil {
		// Return the problem
		return err
	}
	// Wait until the node offers the wanted slots
	log.logf("checking that every GPU node offers %d slot(s)", want)
	// Stop at a failed node check
	if err := waitNodes(cfg, want); err != nil {
		// Return the problem
		return err
	}
	// A lagging node label is only a note: gpu-feature-discovery refreshes it later, the device plugin does not
	if cfg.VerifyLabel {
		// Read the nodes once more
		if nodes, err := readNodes(cfg); err == nil {
			// Look at every GPU node
			for _, n := range nodes {
				// Say so when the label still shows another number
				if n.ReplicasLabel != strconv.Itoa(want) {
					// Write the note (not an error)
					log.logf("note: node %s label replicas is %q, not %d; gpu-feature-discovery refreshes it later (not an error)", n.Name, n.ReplicasLabel, want)
				}
			}
		}
	}
	// Without a "before" list there are no pods to compare (used by rollback)
	if before == nil {
		// The change is verified
		return nil
	}
	// Give the pods a moment so that a late restart becomes visible
	log.logf("waiting %d second(s), then checking the GPU pods", cfg.SettleSeconds)
	// Wait the configured settle time
	time.Sleep(time.Duration(cfg.SettleSeconds) * settleUnit)
	// Compare the pods with how they were before
	return checkPods(cfg, before)
}

// lock makes sure only one kslotfit changes the cluster at a time (the window and the command line share it)
func lock(cfg Config) (func(), error) {
	// Create the backup folder first because the lock file lives there
	if err := os.MkdirAll(cfg.BackupDir, 0o700); err != nil {
		// Return the problem
		return nil, fmt.Errorf("cannot create backup folder: %w", err)
	}
	// Name the lock file
	path := filepath.Join(cfg.BackupDir, "kslotfit.lock")
	// Open (or create) the file without following a symbolic link; the file itself stays, only the kernel lock on it changes hands
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	// A file that cannot be opened is an error
	if err != nil {
		// Return the problem
		return nil, fmt.Errorf("cannot open the lock file %s: %w", path, err)
	}
	// Ask the kernel for the lock without waiting: it is freed when this program ends, however it ends, so nothing can be stale
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		// Who holds it (the number written by the holder)
		holder := changeLockHolder(f)
		// Close our handle
		f.Close()
		// Explain what is going on
		return nil, fmt.Errorf("another KslotFit change is running%s (lock file %s)", holder, path)
	}
	// Replace the old content with the number of this program, so that others can name the holder
	_ = f.Truncate(0)
	// Write the process number at the start of the file
	_, _ = f.WriteAt([]byte(strconv.Itoa(os.Getpid())+"\n"), 0)
	// Return the function that releases the lock again
	return func() {
		// Release the kernel lock
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		// Close the file
		f.Close()
	}, nil
}

// changeLockHolder reads the process number of the lock holder for the message (empty when unknown)
func changeLockHolder(f *os.File) string {
	// Read a few bytes from the start
	buf := make([]byte, 32)
	// Read at the start of the file
	n, _ := f.ReadAt(buf, 0)
	// The text holds the process number
	pid, err := strconv.Atoi(strings.TrimSpace(string(buf[:n])))
	// No usable number
	if err != nil || pid <= 0 {
		// Say nothing about the holder
		return ""
	}
	// Name the holder
	return " (process " + strconv.Itoa(pid) + ")"
}

// diskFree returns the free bytes on the disk that holds dir (or its nearest existing parent); -1 when unknown
func diskFree(dir string) int64 {
	// Walk up until a folder exists
	for p := dir; ; p = filepath.Dir(p) {
		// Ask the file system
		var s syscall.Statfs_t
		// A folder that exists answers
		if syscall.Statfs(p, &s) == nil {
			// Free blocks for normal users times the block size
			return int64(s.Bavail) * int64(s.Bsize)
		}
		// The top folder was reached without an answer
		if p == filepath.Dir(p) {
			// Say that the figure is unknown
			return -1
		}
	}
}

// BackupInfo tells the page where the backups are and whether the next one fits
type BackupInfo struct {
	Dir            string `json:"dir"`            // the backup folder
	Readable       bool   `json:"readable"`       // true when the folder could be read (root only)
	Count          int    `json:"count"`          // number of backup files of this ConfigMap
	Newest         string `json:"newest"`         // file name of the newest backup
	NewestReplicas int    `json:"newestReplicas"` // replicas value stored in the newest backup (what Undo would set)
	NewestTime     string `json:"newestTime"`     // when the newest backup was taken
	NewestBytes    int64  `json:"newestBytes"`    // size of the newest backup file
	FreeBytes      int64  `json:"freeBytes"`      // free disk space where the backups are (-1 when unknown)
	MinFreeBytes   int64  `json:"minFreeBytes"`   // limit below which a change is refused
	NewestOK       bool   `json:"newestOk"`       // true when the newest backup passed the restore check
	NewestProblem  string `json:"newestProblem"`  // why the newest backup failed the check (empty when it passed)
}

// describeBackups reads the backup folder for the page (empty details when it cannot be read)
func describeBackups(cfg Config) BackupInfo {
	// Fill the fixed part
	bi := BackupInfo{Dir: cfg.BackupDir, FreeBytes: diskFree(cfg.BackupDir), MinFreeBytes: int64(cfg.MinFreeDiskMiB) * 1024 * 1024}
	// Only root can read the root-only folder
	if !isRoot() {
		// Return what is known without reading
		return bi
	}
	// List the backup files of this ConfigMap
	files, _ := filepath.Glob(filepath.Join(cfg.BackupDir, cfg.ConfigMapName+"-*.json"))
	// The folder could be read
	bi.Readable, bi.Count = true, len(files)
	// Nothing more to say without a file
	if len(files) == 0 {
		// Return the empty picture
		return bi
	}
	// Read the newest backup
	b, path, err := latestBackup(cfg)
	// Keep the file name even when the content cannot be read
	bi.Newest = filepath.Base(path)
	// Check that the newest backup could really be restored
	if _, cerr := checkBackupFile(cfg, path); cerr == nil {
		// It passed
		bi.NewestOK = true
	} else {
		// Say why it failed
		bi.NewestProblem = cerr.Error()
	}
	// Add the content details when they could be read
	if err == nil {
		// What Undo would set and when the backup was taken
		bi.NewestReplicas, bi.NewestTime = b.Replicas, b.Time
	}
	// Add the file size
	if info, serr := os.Stat(path); serr == nil {
		// Store the size
		bi.NewestBytes = info.Size()
	}
	// Return the picture
	return bi
}

// loadGate checks the load before a change: refuse while there is load, unless the user accepted the loss
func loadGate(cfg Config, acceptLoad bool, log *Logger) bool {
	// Look at the pods and sample the GPU compute
	load, err := measureLoad(cfg)
	// Without a load picture nothing is changed
	if err != nil {
		// Write the problem
		log.logf("%s cannot check the load, so nothing was changed: %v", symbolFail, err)
		// Refuse
		return false
	}
	// No load: the change may go on
	if !load.Busy {
		// Write the good news
		log.logf("%s load check: the GPU is idle and no GPU pod is running", symbolPass)
		// Go on
		return true
	}
	// Write every reason
	for _, r := range load.Reasons {
		// One line per reason
		log.logf("%s load check: %s", symbolInfo, r)
	}
	// The user accepted the loss on purpose: write that into the log and go on
	if acceptLoad {
		// Keep the decision in the log
		log.logf("%s load ACCEPTED by the user: the work above may be interrupted", symbolInfo)
		// Go on
		return true
	}
	// Explain what to do
	log.logf("%s refused: the GPU has load. Cut the load first (stop the models that use the GPU) and run again, or accept the loss on purpose (--accept-load, or the checkbox in the window)", symbolFail)
	// Refuse
	return false
}

// applyChange is apply mode: backup, change, verify and automatic rollback
func applyChange(cfg Config, target int, targetGiven, rehearse, acceptLoad bool, screen io.Writer) int {
	// Apply mode needs root for the root-only backup
	if !isRoot() {
		// Explain and refuse
		fmt.Fprintln(screen, symbolFail+" apply mode needs root: start it with sudo")
		// Report the refusal
		return exitRefused
	}
	// Open the log file
	log, err := newLogger(cfg, screen)
	// Without a log there is no change
	if err != nil {
		// Show the problem
		fmt.Fprintln(screen, symbolFail+" "+err.Error())
		// Report the error
		return exitError
	}
	// Close the log file at the end
	defer log.close()
	// Take the lock so that two changes never run together
	unlock, err := lock(cfg)
	// Refuse when the lock is taken
	if err != nil {
		// Write the reason
		log.logf("%s %v", symbolFail, err)
		// Report the refusal
		return exitRefused
	}
	// Release the lock at the end
	defer unlock()

	// Read the live state
	st, err := readState(cfg)
	// Without a state there is no change
	if err != nil {
		// Write the problem
		log.logf("%s cannot read the state: %v", symbolFail, err)
		// Report the error
		return exitError
	}
	// Refuse machines below the minimum pool
	if st.PoolGiB < cfg.MinPoolGiB {
		// Write the reason
		log.logf("%s refused: memory pool %.1f GiB is below the minimum of %.0f GiB", symbolFail, st.PoolGiB, cfg.MinPoolGiB)
		// Report the refusal
		return exitRefused
	}
	// Combine settings and state
	in := budgetInputFrom(cfg, st)
	// Calculate the budget
	res, err := ComputeBudget(in)
	// Without a budget there is no change
	if err != nil {
		// Write the problem
		log.logf("%s %v", symbolFail, err)
		// Report the error
		return exitError
	}
	// Without a wanted value use the proposal
	if !targetGiven {
		// Take the proposed value
		target = res.Proposed
	}
	// Impact check: may this value be applied?
	if err := CheckTarget(in, res, target); err != nil {
		// Same value means nothing to do (idempotent)
		if errors.Is(err, ErrNoAction) {
			// Write that nothing was changed
			log.logf("%s replicas = %d is already set: nothing changed", symbolInfo, target)
			// Nothing went wrong
			return exitOK
		}
		// Write the refusal
		log.logf("%s %v", symbolFail, err)
		// Report the refusal
		return exitRefused
	}
	// Rollback gate: a real change needs a rollback that was proven once on this machine
	if cfg.RequireRollbackProof && !rehearse {
		// Look for the proof of a passed rehearsal
		if _, ok := readProof(cfg); !ok {
			// Write the reason and the way out
			log.logf("%s refused: rollback is not proven on this machine yet. The first change must be a rollback rehearsal (--rehearse-rollback, or the checkbox in the window): it changes, checks, restores and checks again", symbolFail)
			// Nothing was changed
			return exitRefused
		}
	}
	// Disk check: a change needs room for its backup
	if free := diskFree(cfg.BackupDir); free >= 0 && free < int64(cfg.MinFreeDiskMiB)*1024*1024 {
		// Write the reason
		log.logf("%s refused: only %d MiB free where the backups are (%s); minFreeDiskMiB is %d", symbolFail, free/1024/1024, cfg.BackupDir, cfg.MinFreeDiskMiB)
		// Nothing was changed
		return exitRefused
	}
	// Load check: cut the load first, or accept the loss on purpose
	if !loadGate(cfg, acceptLoad, log) {
		// Nothing was changed
		return exitRefused
	}
	// List the pods that the change can affect
	for _, p := range st.Pods {
		// One log line per pod
		log.logf("affected pod %s/%s: %s, %d restart(s)", p.Namespace, p.Name, p.Phase, p.Restarts)
	}
	// Read the current time-slicing text
	oldText, err := readConfigMapText(cfg)
	// Without the text there is no change
	if err != nil {
		// Write the problem
		log.logf("%s %v", symbolFail, err)
		// Report the error
		return exitError
	}
	// Build the new text with only the replicas number changed
	newText, err := setReplicas(oldText, target)
	// Without a safe new text there is no change
	if err != nil {
		// Write the problem
		log.logf("%s %v", symbolFail, err)
		// Report the error
		return exitError
	}
	// Save the backup before anything is changed
	backupPath, err := writeBackup(cfg, oldText, st.Replicas)
	// Without a backup there is no change
	if err != nil {
		// Write the problem
		log.logf("%s no backup, so nothing was changed: %v", symbolFail, err)
		// Report the error
		return exitError
	}
	// Write where the backup is
	log.logf("backup written: %s", backupPath)
	// Read the backup back: a backup that cannot be restored is no backup
	if err := verifyBackup(cfg, backupPath, oldText, st.Replicas); err != nil {
		// Write the reason
		log.logf("%s refused: the backup cannot be restored (%v), so nothing was changed", symbolFail, err)
		// Nothing was changed
		return exitRefused
	}
	// Write that the backup is good
	log.logf("backup verified: it holds replicas = %d and the whole ConfigMap", st.Replicas)

	// Make the change and check it
	log.logf("applying replicas %d -> %d", st.Replicas, target)
	// Run patch, restart and checks
	failure := changeAndVerify(cfg, newText, target, st.Pods, log)
	// A rehearsal undoes a good change on purpose to prove that rollback works
	if failure == nil && rehearse {
		// Write what happens next
		log.logf("%s change verified; rollback rehearsal requested, so the change is now undone on purpose", symbolInfo)
	}
	// A verified change without rehearsal is the normal happy end
	if failure == nil && !rehearse {
		// Write the success
		log.logf("%s done: replicas = %d, node and pods verified", symbolPass, target)
		// Nothing went wrong
		return exitOK
	}
	// Write why the rollback starts
	if failure != nil {
		// Name the failed check
		log.logf("%s check failed: %v", symbolFail, failure)
	}
	// Automatic rollback: put the old text back, restart and check the node again
	log.logf("rolling back to replicas = %d from %s", st.Replicas, backupPath)
	// Run patch, restart and node check with the old text
	if err := changeAndVerify(cfg, oldText, st.Replicas, nil, log); err != nil {
		// The rollback itself failed: the most serious outcome
		log.logf("%s ROLLBACK FAILED: %v. Restore by hand from %s", symbolFail, err, backupPath)
		// Report the failed rollback
		return exitRollbackKO
	}
	// Show how the pods are after the rollback
	if err := checkPods(cfg, st.Pods); err != nil {
		// Write the pod finding (information; the ConfigMap is restored either way)
		log.logf("%s after rollback: %v", symbolWarn, err)
	}
	// A rehearsal that rolled back cleanly is a success
	if failure == nil {
		// Write the rehearsal result
		log.logf("%s rollback rehearsal passed: replicas is back at %d", symbolPass, st.Replicas)
		// Keep the proof so that real changes are allowed from now on
		if err := writeProof(cfg, st.Replicas, target); err != nil {
			// The rehearsal passed, but the proof could not be saved
			log.logf("%s the proof could not be saved: %v", symbolWarn, err)
		} else {
			// Say that rollback is proven on this machine
			log.logf("%s rollback proven on this machine (%d -> %d -> %d)", symbolPass, st.Replicas, target, st.Replicas)
		}
		// Nothing went wrong
		return exitOK
	}
	// A real failure that rolled back cleanly
	log.logf("%s rolled back: replicas is back at %d", symbolWarn, st.Replicas)
	// Report the rollback
	return exitRolledBack
}

// rollbackLatest restores the newest backup by hand (the rollback command)
func rollbackLatest(cfg Config, acceptLoad bool, screen io.Writer) int {
	// The rollback command needs root to read the root-only backup
	if !isRoot() {
		// Explain and refuse
		fmt.Fprintln(screen, symbolFail+" rollback needs root: start it with sudo")
		// Report the refusal
		return exitRefused
	}
	// Open the log file
	log, err := newLogger(cfg, screen)
	// Without a log there is no change
	if err != nil {
		// Show the problem
		fmt.Fprintln(screen, symbolFail+" "+err.Error())
		// Report the error
		return exitError
	}
	// Close the log file at the end
	defer log.close()
	// Take the lock so that two changes never run together
	unlock, err := lock(cfg)
	// Refuse when the lock is taken
	if err != nil {
		// Write the reason
		log.logf("%s %v", symbolFail, err)
		// Report the refusal
		return exitRefused
	}
	// Release the lock at the end
	defer unlock()
	// Load check: the restore restarts the device plugin too
	if !loadGate(cfg, acceptLoad, log) {
		// Nothing was changed
		return exitRefused
	}
	// Read the newest backup
	b, path, err := latestBackup(cfg)
	// Without a backup there is nothing to restore
	if err != nil {
		// Write the problem
		log.logf("%s %v", symbolFail, err)
		// Report the error
		return exitError
	}
	// Write what is restored
	log.logf("restoring replicas = %d from %s", b.Replicas, path)
	// Put the old text back, restart and check the node
	if err := changeAndVerify(cfg, b.Text, b.Replicas, nil, log); err != nil {
		// Write the failure
		log.logf("%s ROLLBACK FAILED: %v", symbolFail, err)
		// Report the failed rollback
		return exitRollbackKO
	}
	// Write the success
	log.logf("%s restored: replicas = %d", symbolPass, b.Replicas)
	// Nothing went wrong
	return exitOK
}
