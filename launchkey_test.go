// Tests of the launch key file (branch A, parts A2 to A4): shape, private mode, no links, folder checks and removal
package main

import (
	"os"            // os makes the test folders and links
	"path/filepath" // filepath builds the test paths
	"strings"       // strings looks into the messages
	"testing"       // testing is the Go unit test framework
)

// keyTestDirs points the key folders at private test folders and puts everything back afterwards
func keyTestDirs(t *testing.T) (rootDir, runtimeDir string) {
	// A private root-style folder name (not created yet)
	rootDir = filepath.Join(t.TempDir(), "kslotfit")
	// The runtime folder of the pretend user (it exists, as the system makes it)
	runtimeDir = t.TempDir()
	// Remember the real place
	old := launchKeyRootDir
	// Use the test place
	launchKeyRootDir = rootDir
	// Put it back when the test ends
	t.Cleanup(func() { launchKeyRootDir = old })
	// The user's runtime folder for this test
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
	// No sudo person in the environment unless a test sets one
	t.Setenv("SUDO_UID", "")
	// Return both
	return rootDir, runtimeDir
}

// TestKeyShape checks what counts as a key
func TestKeyShape(t *testing.T) {
	// Good keys: the real length (32 hexadecimal characters) and the limits
	for _, k := range []string{strings.Repeat("a", 32), strings.Repeat("0", 16), strings.Repeat("f", 128)} {
		// Each must be accepted
		if !validKey(k) {
			// Report
			t.Errorf("key %q refused", k)
		}
	}
	// Bad keys: too short, too long, capitals, other characters, empty, a line break
	for _, k := range []string{"", "abc", strings.Repeat("a", 129), strings.Repeat("A", 32), strings.Repeat("g", 32), strings.Repeat("a", 31) + "\n", "../" + strings.Repeat("a", 32)} {
		// Each must be refused
		if validKey(k) {
			// Report
			t.Errorf("key %q accepted", k)
		}
	}
	// The key the program makes has the right shape
	tok, err := newToken()
	// Check it
	if err != nil || !validKey(tok) {
		// Report
		t.Fatalf("newToken: %q %v", tok, err)
	}
}

// TestKeyFileForNormalUser checks the file of a normal window: private folder, private file, the key inside, removal
func TestKeyFileForNormalUser(t *testing.T) {
	// The test folders
	_, runtimeDir := keyTestDirs(t)
	// A key
	key := strings.Repeat("ab", 16)
	// Write it
	path, err := writeLaunchKey(key, false)
	// It must work
	if err != nil {
		// Report
		t.Fatal(err)
	}
	// The place is inside the runtime folder
	if path != filepath.Join(runtimeDir, "kslotfit", "window.key") {
		// Report
		t.Fatalf("path %s", path)
	}
	// The file holds the key and is private
	data, _ := os.ReadFile(path)
	// Check the text
	if strings.TrimSpace(string(data)) != key {
		// Report
		t.Fatalf("content %q", data)
	}
	// Read the rights of the file
	st, err := os.Stat(path)
	// Only the owner may read and write
	if err != nil || st.Mode().Perm() != 0o600 {
		// Report
		t.Fatalf("file rights %v %v", st.Mode().Perm(), err)
	}
	// Read the rights of the folder
	ds, err := os.Stat(filepath.Dir(path))
	// Only the owner may enter
	if err != nil || ds.Mode().Perm() != 0o700 {
		// Report
		t.Fatalf("folder rights %v %v", ds.Mode().Perm(), err)
	}
	// Remove it again
	removeLaunchKey(path)
	// It must be gone
	if _, err := os.Stat(path); err == nil {
		// Report
		t.Fatal("the key file was not removed")
	}
	// Removing nothing is fine
	removeLaunchKey("")
}

// TestKeyFileForAdministrator checks the root-style folder: readable to pass through, closed to writing
func TestKeyFileForAdministrator(t *testing.T) {
	// The test folders
	rootDir, _ := keyTestDirs(t)
	// Write a key as the administrator window does (the test user stands in for root)
	path, err := writeLaunchKey(strings.Repeat("cd", 16), true)
	// It must work
	if err != nil {
		// Report
		t.Fatal(err)
	}
	// The place is the root folder
	if path != filepath.Join(rootDir, "window.key") {
		// Report
		t.Fatalf("path %s", path)
	}
	// The folder is 0755 (others may pass through but not write)
	if ds, err := os.Stat(rootDir); err != nil || ds.Mode().Perm() != 0o755 {
		// Report
		t.Fatalf("folder rights %v %v", ds.Mode().Perm(), err)
	}
	// The file is private
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0o600 {
		// Report
		t.Fatalf("file rights %v %v", st.Mode().Perm(), err)
	}
}

// TestKeyFileIgnoresPlantedLink checks that a link left at the file name is replaced and not written through
func TestKeyFileIgnoresPlantedLink(t *testing.T) {
	// The test folders
	_, runtimeDir := keyTestDirs(t)
	// The folder of the key and a target that must stay as it is
	dir := filepath.Join(runtimeDir, "kslotfit")
	// Make the folder
	if err := os.MkdirAll(dir, 0o700); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The target
	target := filepath.Join(t.TempDir(), "target.txt")
	// It holds a known text
	if err := os.WriteFile(target, []byte("keep me\n"), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Plant the link at the key file name
	if err := os.Symlink(target, filepath.Join(dir, "window.key")); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Write the key
	if _, err := writeLaunchKey(strings.Repeat("ef", 16), false); err != nil {
		// Report
		t.Fatal(err)
	}
	// The target must be untouched
	safeFileUntouched(t, target)
}

// TestKeyFolderChecks checks that a folder that is a link, or that others can write to, is refused
func TestKeyFolderChecks(t *testing.T) {
	// The test folders
	_, runtimeDir := keyTestDirs(t)
	// A real folder somewhere else
	other := t.TempDir()
	// A link in the place of the key folder
	if err := os.Symlink(other, filepath.Join(runtimeDir, "kslotfit")); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// A key must not be written through the link
	if _, err := writeLaunchKey(strings.Repeat("ab", 16), false); err == nil {
		// Report
		t.Fatal("a folder that is a link was used")
	}
	// A folder that others can write to: replace the link by one
	os.Remove(filepath.Join(runtimeDir, "kslotfit"))
	// Make it
	if err := os.Mkdir(filepath.Join(runtimeDir, "kslotfit"), 0o777); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The umask may have removed bits: set them on purpose
	if err := os.Chmod(filepath.Join(runtimeDir, "kslotfit"), 0o777); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// It must be refused
	if _, err := writeLaunchKey(strings.Repeat("ab", 16), false); err == nil || !strings.Contains(err.Error(), "written by others") {
		// Report
		t.Fatalf("a folder others can write to was used: %v", err)
	}
	// A key of the wrong shape is refused before anything is written
	if _, err := writeLaunchKey("not a key", false); err == nil {
		// Report
		t.Fatal("a key of the wrong shape was written")
	}
}
