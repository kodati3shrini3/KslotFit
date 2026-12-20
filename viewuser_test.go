// Tests for the normal-user view (item 31): which login a kubectl call uses, the data source, and the shared log
// Simple description: a normal user must read with the read-only account, the administrator must stay unchanged, and the log goes to the group

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the packages used by these tests
import (
	"os"            // os creates the files that the tests look at
	"os/user"       // user builds a fake group
	"path/filepath" // filepath joins paths inside the temporary folder
	"strconv"       // strconv writes numbers as text
	"strings"       // strings checks texts
	"testing"       // testing runs the tests
)

// viewTestSetup fakes the user, the home folder and the program runner and restores everything after the test
func viewTestSetup(t *testing.T, root bool) (home string, calls *[][]string) {
	// A temporary home folder that is removed after the test
	home = t.TempDir()
	// Remember the real functions
	oldRoot, oldHome, oldRun := isRoot, userHome, runCmd
	// Restore them at the end
	t.Cleanup(func() { isRoot, userHome, runCmd = oldRoot, oldHome, oldRun })
	// The fake user is root or not
	isRoot = func() bool { return root }
	// The fake home folder
	userHome = func() (string, error) { return home, nil }
	// A recorder for the arguments of every program call
	rec := [][]string{}
	// The fake runner records the call and returns nothing
	runCmd = func(timeout int, program string, args ...string) ([]byte, error) {
		// Keep the program name and its arguments
		rec = append(rec, append([]string{program}, args...))
		// Nothing printed, no error
		return []byte("{}"), nil
	}
	// Give back the folder and the recorder
	return home, &rec
}

// viewTestFile creates the read-only kubeconfig file in the fake home folder and returns its path
func viewTestFile(t *testing.T, home string) string {
	// The default place of the file
	path := filepath.Join(home, ".config", "kslotfit", "view.kubeconfig")
	// Create the folder
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Create the file (the content does not matter here)
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The path
	return path
}

// TestViewNormalUserCallsKubectlWithTheReadOnlyAccount checks that the flag is added for a normal user only
func TestViewNormalUserCallsKubectlWithTheReadOnlyAccount(t *testing.T) {
	// A normal user with the file in place
	home, calls := viewTestSetup(t, false)
	// The file
	kc := viewTestFile(t, home)
	// Default settings
	cfg := defaultConfig()
	// A cluster read
	if _, err := run(cfg, cfg.KubectlPath, "get", "nodes"); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The recorded call: program, flag, file, then the original arguments
	want := []string{cfg.KubectlPath, "--kubeconfig", kc, "get", "nodes"}
	// Compare
	if got := (*calls)[0]; strings.Join(got, "|") != strings.Join(want, "|") {
		// Report
		t.Fatalf("normal user call = %v, want %v", got, want)
	}
	// Another program (nvidia-smi) is never changed
	if _, err := run(cfg, cfg.NvidiaSmiPath, "-L"); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Compare
	if got := (*calls)[1]; strings.Join(got, "|") != cfg.NvidiaSmiPath+"|-L" {
		// Report
		t.Fatalf("nvidia-smi call changed: %v", got)
	}
}

// TestViewAdministratorCallsStayUnchanged checks that root keeps the normal kubectl login even when the file exists
func TestViewAdministratorCallsStayUnchanged(t *testing.T) {
	// Root with the file in place
	home, calls := viewTestSetup(t, true)
	// The file exists
	viewTestFile(t, home)
	// Default settings
	cfg := defaultConfig()
	// A cluster read
	if _, err := run(cfg, cfg.KubectlPath, "get", "nodes"); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The call is exactly as made
	if got := strings.Join((*calls)[0], "|"); got != cfg.KubectlPath+"|get|nodes" {
		// Report
		t.Fatalf("administrator call changed: %s", got)
	}
}

// TestViewNormalUserWithoutTheFileOrSetting checks that a missing file or an empty setting leaves the call alone
func TestViewNormalUserWithoutTheFileOrSetting(t *testing.T) {
	// A normal user without the file
	_, calls := viewTestSetup(t, false)
	// Default settings
	cfg := defaultConfig()
	// A cluster read
	run(cfg, cfg.KubectlPath, "get", "nodes")
	// No flag
	if got := strings.Join((*calls)[0], "|"); got != cfg.KubectlPath+"|get|nodes" {
		// Report
		t.Fatalf("call without file changed: %s", got)
	}
	// An empty setting
	cfg.ViewKubeconfig = ""
	// A cluster read
	run(cfg, cfg.KubectlPath, "get", "nodes")
	// No flag
	if got := strings.Join((*calls)[1], "|"); got != cfg.KubectlPath+"|get|nodes" {
		// Report
		t.Fatalf("call with empty setting changed: %s", got)
	}
}

// TestViewSettingWithAbsolutePath checks that a full path works without the home folder
func TestViewSettingWithAbsolutePath(t *testing.T) {
	// A normal user
	home, calls := viewTestSetup(t, false)
	// A file in an unusual place
	path := filepath.Join(home, "other.kubeconfig")
	// Create it
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Settings with the full path
	cfg := defaultConfig()
	// Use it
	cfg.ViewKubeconfig = path
	// A cluster read
	run(cfg, cfg.KubectlPath, "get", "pods", "-A")
	// The file is used
	if got := (*calls)[0]; got[2] != path {
		// Report
		t.Fatalf("absolute path not used: %v", got)
	}
}

// TestViewDescribeSource checks the three kinds of data source
func TestViewDescribeSource(t *testing.T) {
	// The administrator
	home, _ := viewTestSetup(t, true)
	// Default settings
	cfg := defaultConfig()
	// Kind admin
	if ds := describeSource(cfg); ds.Kind != "admin" || ds.ReadAt == "" {
		// Report
		t.Fatalf("administrator source = %+v", ds)
	}
	// A normal user without the file
	isRoot = func() bool { return false }
	// Kind none, and the file that was looked for is named
	ds := describeSource(cfg)
	// Check
	if ds.Kind != "none" || ds.Kubeconfig != filepath.Join(home, ".config", "kslotfit", "view.kubeconfig") {
		// Report
		t.Fatalf("source without file = %+v", ds)
	}
	// Now the file exists
	kc := viewTestFile(t, home)
	// Kind viewer, and the file is named
	if ds := describeSource(cfg); ds.Kind != "viewer" || ds.Kubeconfig != kc {
		// Report
		t.Fatalf("viewer source = %+v", ds)
	}
}

// TestViewLogIsGivenToTheGroup checks folder and file rights and the group change
func TestViewLogIsGivenToTheGroup(t *testing.T) {
	// Root with a fake group
	viewTestSetup(t, true)
	// Remember the real functions
	oldLook, oldChown := lookupGroup, chownPath
	// Restore them at the end
	t.Cleanup(func() { lookupGroup, chownPath = oldLook, oldChown })
	// The fake group has number 4242
	lookupGroup = func(name string) (*user.Group, error) { return &user.Group{Gid: "4242", Name: name}, nil }
	// A recorder for the group changes
	var changed []string
	// The fake change only records
	chownPath = func(path string, uid, gid int) error {
		// Keep path and numbers
		changed = append(changed, path+":"+strconv.Itoa(uid)+","+strconv.Itoa(gid))
		// No error
		return nil
	}
	// A log in a temporary folder with loose rights
	dir := filepath.Join(t.TempDir(), "log")
	// Create the folder wide open
	if err := os.MkdirAll(dir, 0o777); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The log file
	file := filepath.Join(dir, "kslotfit.log")
	// Create it wide open
	if err := os.WriteFile(file, []byte("x\n"), 0o666); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Settings with this log
	cfg := defaultConfig()
	// The path
	cfg.LogFile = file
	// Share it
	if note := shareLogWithGroup(cfg); note != "" {
		// Report
		t.Fatalf("unexpected note: %s", note)
	}
	// Both were handed to the group and the owner was left alone
	if len(changed) != 2 || changed[0] != dir+":-1,4242" || changed[1] != file+":-1,4242" {
		// Report
		t.Fatalf("group changes = %v", changed)
	}
	// The folder is 0750
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o750 {
		// Report
		t.Fatalf("folder rights = %v", fi.Mode().Perm())
	}
	// The file is 0640
	if fi, _ := os.Stat(file); fi.Mode().Perm() != 0o640 {
		// Report
		t.Fatalf("file rights = %v", fi.Mode().Perm())
	}
}

// TestViewLogGroupMissingOrNotRoot checks the plain notes and that nothing changes without root
func TestViewLogGroupMissingOrNotRoot(t *testing.T) {
	// Root first
	viewTestSetup(t, true)
	// Remember the real functions
	oldLook, oldChown := lookupGroup, chownPath
	// Restore them at the end
	t.Cleanup(func() { lookupGroup, chownPath = oldLook, oldChown })
	// The group does not exist
	lookupGroup = func(name string) (*user.Group, error) { return nil, user.UnknownGroupError(name) }
	// Any change would be a fault
	chownPath = func(string, int, int) error { t.Fatal("must not change anything"); return nil }
	// Settings with a log in a temporary folder
	cfg := defaultConfig()
	// The path
	cfg.LogFile = filepath.Join(t.TempDir(), "kslotfit.log")
	// The note says what to do
	if note := shareLogWithGroup(cfg); !strings.Contains(note, "does not exist") || !strings.Contains(note, "create the group") {
		// Report
		t.Fatalf("note = %q", note)
	}
	// No group wanted: nothing to say
	cfg.LogGroup = ""
	// Silent
	if note := shareLogWithGroup(cfg); note != "" {
		// Report
		t.Fatalf("note for empty group = %q", note)
	}
	// A normal user never changes groups
	isRoot = func() bool { return false }
	// Group wanted again
	cfg.LogGroup = "kslotfit"
	// Silent
	if note := shareLogWithGroup(cfg); note != "" {
		// Report
		t.Fatalf("note for normal user = %q", note)
	}
}

// TestViewSettingsDefaultsAndChecks checks the defaults, an old settings file and the refused values
func TestViewSettingsDefaultsAndChecks(t *testing.T) {
	// The defaults
	cfg := defaultConfig()
	// The agreed values
	if cfg.ViewKubeconfig != "~/.config/kslotfit/view.kubeconfig" || cfg.LogGroup != "kslotfit" {
		// Report
		t.Fatalf("defaults = %q, %q", cfg.ViewKubeconfig, cfg.LogGroup)
	}
	// Defaults are valid
	if err := cfg.validate(); err != nil {
		// Report
		t.Fatal(err)
	}
	// An empty path and an empty group are allowed
	cfg.ViewKubeconfig, cfg.LogGroup = "", ""
	// Valid
	if err := cfg.validate(); err != nil {
		// Report
		t.Fatal(err)
	}
	// Odd group names are refused
	for _, bad := range []string{"Bad Group", "a;b", "../x", "UPPER"} {
		// Try one
		c := defaultConfig()
		// Set it
		c.LogGroup = bad
		// Refused
		if c.validate() == nil {
			// Report
			t.Fatalf("group %q was accepted", bad)
		}
	}
	// A path with a line break is refused
	c := defaultConfig()
	// Set it
	c.ViewKubeconfig = "/a\nb"
	// Refused
	if c.validate() == nil {
		// Report
		t.Fatal("path with line break was accepted")
	}
	// An old settings file without the new names keeps the defaults
	path := filepath.Join(t.TempDir(), "kslotfit.json")
	// Write a small old file
	if err := os.WriteFile(path, []byte(`{"reserveGiB": 20}`), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Read it
	got, found, err := loadConfig(path)
	// Check
	if err != nil || !found || got.LogGroup != "kslotfit" || got.ViewKubeconfig == "" {
		// Report
		t.Fatalf("old file: %+v %v %v", got, found, err)
	}
}

// TestViewUnreadableLogTextSaysWhatToDo checks that the message names the group and the next step
func TestViewUnreadableLogTextSaysWhatToDo(t *testing.T) {
	// Settings with the default group
	cfg := defaultConfig()
	// The text
	txt := logUnreadableText(cfg, cfg.LogFile)
	// It names the group and the step
	if !strings.Contains(txt, "kslotfit") || !strings.Contains(txt, "ask the administrator") || strings.Contains(txt, "without root") {
		// Report
		t.Fatalf("text = %q", txt)
	}
	// Without a group the text says how to get one
	cfg.LogGroup = ""
	// The text
	if txt := logUnreadableText(cfg, cfg.LogFile); !strings.Contains(txt, "logGroup") {
		// Report
		t.Fatalf("text without group = %q", txt)
	}
}
