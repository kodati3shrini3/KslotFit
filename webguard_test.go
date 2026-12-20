// Tests of the hardening checks (branch D and B): the secret compare, the file-only settings and the log group rule
package main

import (
	"os/user" // user gives the group record that the pretend lookup returns
	"strings" // strings looks for words in the refusal texts
	"testing" // testing is the Go unit test framework
)

// TestHardTokenOK checks the secret compare: equal passes; different, empty or a window without a secret never passes
func TestHardTokenOK(t *testing.T) {
	// The same secret passes
	if !tokenOK("abc123", "abc123") {
		t.Fatal("the same secret must pass")
	}
	// A different secret of the same length is refused
	if tokenOK("abc124", "abc123") {
		t.Fatal("a different secret must be refused")
	}
	// A shorter secret is refused
	if tokenOK("abc", "abc123") {
		t.Fatal("a shorter secret must be refused")
	}
	// No secret is refused
	if tokenOK("", "abc123") {
		t.Fatal("an empty secret must be refused")
	}
	// A window without any secret refuses everything, even an empty one
	if tokenOK("", "") || tokenOK("x", "") {
		t.Fatal("a window without a secret must refuse every request")
	}
}

// TestHardFileOnlySettings checks that each file-only setting is refused when it differs and accepted when it is the same
func TestHardFileOnlySettings(t *testing.T) {
	// The current settings
	old := defaultConfig()
	// The same values (the form sends every value back) must pass
	if err := checkWebSettings(old, old); err != nil {
		t.Fatalf("unchanged settings refused: %v", err)
	}
	// Each file-only setting, changed on its own, must be refused with its own name in the text
	changers := map[string]func(c *Config){
		"listenAddress": func(c *Config) { c.ListenAddress = "0.0.0.0:1" },
		"backupDir":     func(c *Config) { c.BackupDir = "/tmp/x" },
		"logFile":       func(c *Config) { c.LogFile = "/etc/passwd" },
		"kubectlPath":   func(c *Config) { c.KubectlPath = "/tmp/evil" },
		"nvidiaSmiPath": func(c *Config) { c.NvidiaSmiPath = "/tmp/evil" },
		"vllmLockFile":  func(c *Config) { c.VllmLockFile = "/etc/shadow" },
	}
	// Try each one
	for name, change := range changers {
		// Start from the current settings
		next := old
		// Change one value
		change(&next)
		// It must be refused and name the setting
		if err := checkWebSettings(old, next); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("%s: change was not refused as expected: %v", name, err)
		}
	}
	// An ordinary setting may change
	next := old
	// Change the slot ceiling
	next.SlotCeiling = 3
	// It must pass
	if err := checkWebSettings(old, next); err != nil {
		t.Fatalf("an ordinary setting was refused: %v", err)
	}
	// The list of file-only settings must match what the page locks (seven names)
	if len(fileOnlySettings) != 7 {
		t.Fatalf("file-only settings: %d, want 7", len(fileOnlySettings))
	}
}

// TestHardLogGroup checks that a system group is refused for the log and an ordinary group is accepted
func TestHardLogGroup(t *testing.T) {
	// Put the real lookup back when the test ends
	old := lookupGroup
	t.Cleanup(func() { lookupGroup = old })
	// A pretend lookup with a system group, an ordinary group and a missing group
	lookupGroup = func(name string) (*user.Group, error) {
		// Choose the answer by name
		switch name {
		case "adm": // a system group
			return &user.Group{Gid: "4", Name: name}, nil
		case "teamlogs": // an ordinary group
			return &user.Group{Gid: "1003", Name: name}, nil
		}
		// Any other name does not exist
		return nil, user.UnknownGroupError(name)
	}
	// The current settings
	cur := defaultConfig()
	// A system group is refused
	next := cur
	// Pick it
	next.LogGroup = "adm"
	// Check
	if err := checkWebSettings(cur, next); err == nil || !strings.Contains(err.Error(), "system group") {
		t.Fatalf("a system group must be refused: %v", err)
	}
	// An ordinary group is accepted
	next.LogGroup = "teamlogs"
	// Check
	if err := checkWebSettings(cur, next); err != nil {
		t.Fatalf("an ordinary group must pass: %v", err)
	}
	// A group that does not exist yet is accepted (it may be created later) and so is an empty name
	next.LogGroup = "later"
	// Check
	if err := checkWebSettings(cur, next); err != nil {
		t.Fatalf("a group that does not exist yet must pass: %v", err)
	}
	// Empty means: do not share the log
	next.LogGroup = ""
	// Check
	if err := checkWebSettings(cur, next); err != nil {
		t.Fatalf("an empty group must pass: %v", err)
	}
}
