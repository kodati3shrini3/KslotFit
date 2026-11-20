// Step G-3.14 tests: mandatory rollback (backup check and rollback proof)
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRefusedWithoutProof: with the rule on, a real change is refused before anything happens
func TestRefusedWithoutProof(t *testing.T) {
	// Pretend cluster with 2 slots
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in and switch the rule on
	cfg := setup(t, f)
	cfg.RequireRollbackProof = true
	// Collect the log here
	var buf bytes.Buffer
	// Try a real change without proof
	code := applyChange(cfg, 3, true, false, true, &buf)
	// It must be refused
	if code != exitRefused {
		// Show what happened
		t.Fatalf("code %d, want refused: %s", code, buf.String())
	}
	// The log must say why
	if !strings.Contains(buf.String(), "rollback is not proven") {
		// Show the log
		t.Fatalf("reason missing: %s", buf.String())
	}
	// The cluster must be untouched and no backup written
	if f.patches != 0 || f.pluginStarts != 0 || backups(cfg) != 0 {
		// Show the counters
		t.Fatalf("something changed: patches=%d starts=%d backups=%d", f.patches, f.pluginStarts, backups(cfg))
	}
}

// TestRehearsalWritesProof: a passed rehearsal saves the proof, then a real change is allowed
func TestRehearsalWritesProof(t *testing.T) {
	// Pretend cluster with 2 slots
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in and switch the rule on
	cfg := setup(t, f)
	cfg.RequireRollbackProof = true
	// Collect the log here
	var buf bytes.Buffer
	// Run the rehearsal 2 -> 3 -> 2
	if code := applyChange(cfg, 3, true, true, true, &buf); code != exitOK {
		// Show what happened
		t.Fatalf("rehearsal code %d: %s", code, buf.String())
	}
	// The proof must exist and say 2 -> 3
	p, ok := readProof(cfg)
	// Check the record
	if !ok || p.From != 2 || p.To != 3 {
		// Show the record
		t.Fatalf("proof missing or wrong: %+v ok=%v", p, ok)
	}
	// The proof file must be root only
	if info, err := os.Stat(proofPath(cfg)); err != nil || info.Mode().Perm() != 0o600 {
		// Show the problem
		t.Fatalf("proof file mode: %v %v", info, err)
	}
	// The log must say that rollback is proven
	if !strings.Contains(buf.String(), "rollback proven on this machine") {
		// Show the log
		t.Fatalf("log: %s", buf.String())
	}
	// Now a real change is allowed
	buf.Reset()
	// Apply 3 for real
	if code := applyChange(cfg, 3, true, false, true, &buf); code != exitOK {
		// Show what happened
		t.Fatalf("real change code %d: %s", code, buf.String())
	}
	// The cluster must hold 3 now
	if n, _ := parseReplicas(f.text); n != 3 {
		// Show the value
		t.Fatalf("replicas %d, want 3", n)
	}
}

// TestFailedRehearsalGivesNoProof: a rehearsal whose change fails proves nothing
func TestFailedRehearsalGivesNoProof(t *testing.T) {
	// The node never offers the new slots, so the change fails and rolls back
	f := &fakeCluster{text: sampleSlicing, allocatable: 2, ignoreChange: true}
	// Wire it in and switch the rule on
	cfg := setup(t, f)
	cfg.RequireRollbackProof = true
	// Collect the log here
	var buf bytes.Buffer
	// Run the rehearsal
	code := applyChange(cfg, 3, true, true, true, &buf)
	// It must end rolled back, not OK
	if code == exitOK {
		// Show what happened
		t.Fatalf("code %d, want a failure: %s", code, buf.String())
	}
	// No proof may exist
	if _, ok := readProof(cfg); ok {
		// Report the problem
		t.Fatal("a failed rehearsal must not give a proof")
	}
}

// TestProofIsTiedToTheConfigMap: a proof for one ConfigMap does not count for another
func TestProofIsTiedToTheConfigMap(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Save a proof for the configured ConfigMap
	if err := writeProof(cfg, 2, 3); err != nil {
		// Show the problem
		t.Fatal(err)
	}
	// It counts here
	if _, ok := readProof(cfg); !ok {
		// Report the problem
		t.Fatal("proof should count")
	}
	// Another ConfigMap name
	other := cfg
	other.ConfigMapName = "another-config"
	// It must not count there
	if _, ok := readProof(other); ok {
		// Report the problem
		t.Fatal("proof must not count for another ConfigMap")
	}
	// Another key
	otherKey := cfg
	otherKey.ConfigMapKey = "other"
	// It must not count there either
	if _, ok := readProof(otherKey); ok {
		// Report the problem
		t.Fatal("proof must not count for another key")
	}
	// A damaged proof file counts for nothing
	if err := os.WriteFile(proofPath(cfg), []byte("{not json"), 0o600); err != nil {
		// Show the problem
		t.Fatal(err)
	}
	// Check it
	if _, ok := readProof(cfg); ok {
		// Report the problem
		t.Fatal("a damaged proof must not count")
	}
}

// TestVerifyBackup: a good backup passes; broken ones are found
func TestVerifyBackup(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Write a real backup of the live text
	path, err := writeBackup(cfg, f.text, 2)
	// Writing must work
	if err != nil {
		// Show the problem
		t.Fatal(err)
	}
	// A good backup passes
	if err := verifyBackup(cfg, path, f.text, 2); err != nil {
		// Show the problem
		t.Fatalf("good backup rejected: %v", err)
	}
	// A backup that does not match the live text is rejected
	if err := verifyBackup(cfg, path, f.text+"\n# changed", 2); err == nil {
		// Report the problem
		t.Fatal("a mismatching text must be rejected")
	}
	// A backup with another replicas value is rejected
	if err := verifyBackup(cfg, path, f.text, 5); err == nil {
		// Report the problem
		t.Fatal("a mismatching number must be rejected")
	}
	// A backup for another ConfigMap is rejected
	other := cfg
	other.ConfigMapName = "another-config"
	// Check it
	if err := verifyBackup(other, path, f.text, 2); err == nil {
		// Report the problem
		t.Fatal("another ConfigMap must be rejected")
	}
	// A damaged file is rejected
	bad := filepath.Join(filepath.Dir(path), "damaged.json")
	// Write it
	if err := os.WriteFile(bad, []byte("{broken"), 0o600); err != nil {
		// Show the problem
		t.Fatal(err)
	}
	// Check it
	if _, err := checkBackupFile(cfg, bad); err == nil {
		// Report the problem
		t.Fatal("damaged JSON must be rejected")
	}
	// A missing file is rejected
	if _, err := checkBackupFile(cfg, filepath.Join(filepath.Dir(path), "nothing.json")); err == nil {
		// Report the problem
		t.Fatal("a missing file must be rejected")
	}
}

// TestDescribeProof: the page sees the proof only as root
func TestDescribeProof(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Wire it in
	cfg := setup(t, f)
	// Before any proof
	if pi := describeProof(cfg); !pi.Readable || pi.Proven {
		// Show the picture
		t.Fatalf("before: %+v", pi)
	}
	// Save a proof
	if err := writeProof(cfg, 2, 3); err != nil {
		// Show the problem
		t.Fatal(err)
	}
	// After the proof
	if pi := describeProof(cfg); !pi.Proven || pi.From != 2 || pi.To != 3 {
		// Show the picture
		t.Fatalf("after: %+v", pi)
	}
	// Without root nothing can be read
	isRoot = func() bool { return false }
	// Check it
	if pi := describeProof(cfg); pi.Readable || pi.Proven {
		// Show the picture
		t.Fatalf("not root: %+v", pi)
	}
}
