// Tests of the safe file handling (branch C): no-follow opens, the log tail, a fresh file, the lock file and the desktop icon file
package main

import (
	"os"            // os makes the test files and links
	"path/filepath" // filepath builds the test paths
	"strconv"       // strconv builds long test lines
	"strings"       // strings looks into the texts
	"testing"       // testing is the Go unit test framework
)

// safeFileSetup makes a folder with a secret target file that no code may touch, and returns both
func safeFileSetup(t *testing.T) (dir, target string) {
	// A private folder for this test
	dir = t.TempDir()
	// A file that stands for a system file
	target = filepath.Join(dir, "target.txt")
	// It holds a known text
	if err := os.WriteFile(target, []byte("keep me\n"), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Return both
	return dir, target
}

// safeFileUntouched checks that the target file still holds its text and its rights
func safeFileUntouched(t *testing.T, target string) {
	// Read the target
	data, err := os.ReadFile(target)
	// It must still hold the first text
	if err != nil || string(data) != "keep me\n" {
		// Report the change
		t.Fatalf("the target changed: %q %v", data, err)
	}
	// Read its rights
	st, err := os.Stat(target)
	// They must be the first rights
	if err != nil || st.Mode().Perm() != 0o600 {
		// Report the change
		t.Fatalf("the target rights changed: %v %v", st.Mode().Perm(), err)
	}
}

// TestSafeOpenRefusesLink checks that a symbolic link is refused and a normal file opens
func TestSafeOpenRefusesLink(t *testing.T) {
	// The folder and the target
	dir, target := safeFileSetup(t)
	// A link that points to the target
	link := filepath.Join(dir, "link.log")
	// Make it
	if err := os.Symlink(target, link); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Opening the link must fail with the link error
	if f, err := openReadNoFollow(link); err == nil || !isLinkError(err) {
		// Close it if it opened
		if f != nil {
			f.Close()
		}
		// Report
		t.Fatalf("a link must be refused: %v", err)
	}
	// Opening the real file works
	f, err := openReadNoFollow(target)
	// It must open
	if err != nil {
		// Report
		t.Fatalf("a normal file must open: %v", err)
	}
	// Close it
	f.Close()
}

// TestSafeReadTail checks that a small file is read whole and a big file only from its end, starting at a whole line
func TestSafeReadTail(t *testing.T) {
	// A small file
	dir := t.TempDir()
	// Its path
	small := filepath.Join(dir, "small.log")
	// Three lines
	if err := os.WriteFile(small, []byte("a\nb\nc\n"), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Open it
	f, err := os.Open(small)
	// It must open
	if err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Read the whole file
	data, err := readTail(f, 1024)
	// Close it
	f.Close()
	// All three lines must come back
	if err != nil || string(data) != "a\nb\nc\n" {
		// Report
		t.Fatalf("small file: %q %v", data, err)
	}
	// A big file: 5000 numbered lines
	var sb strings.Builder
	// Build the lines
	for i := 0; i < 5000; i++ {
		// One line
		sb.WriteString("line " + strconv.Itoa(i) + "\n")
	}
	// Its path
	big := filepath.Join(dir, "big.log")
	// Write it
	if err := os.WriteFile(big, []byte(sb.String()), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Open it
	g, err := os.Open(big)
	// It must open
	if err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Read only the last 1000 bytes
	data, err = readTail(g, 1000)
	// Close it
	g.Close()
	// Something came back
	if err != nil || len(data) == 0 || len(data) > 1000+4096 {
		// Report
		t.Fatalf("big file: %d bytes, %v", len(data), err)
	}
	// It starts with a whole line (the cut first line is dropped) and ends with the last line
	if !strings.HasPrefix(string(data), "line ") || !strings.HasSuffix(string(data), "line 4999\n") {
		// Report
		t.Fatalf("big file start or end wrong: %q ... %q", string(data[:12]), string(data[len(data)-12:]))
	}
}

// TestSafeCreateFresh checks that a link planted at the name is removed and not written through
func TestSafeCreateFresh(t *testing.T) {
	// The folder and the target
	dir, target := safeFileSetup(t)
	// The name where a file will be created
	name := filepath.Join(dir, "new.file")
	// Plant a link to the target at that name
	if err := os.Symlink(target, name); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Create the fresh file
	f, err := createFresh(name, 0o644)
	// It must work
	if err != nil {
		// Report
		t.Fatal(err)
	}
	// Write into it
	f.WriteString("new text\n")
	// Close it
	f.Close()
	// The target must be untouched
	safeFileUntouched(t, target)
	// The name must now be a plain file with the new text
	st, err := os.Lstat(name)
	// A link would show here
	if err != nil || st.Mode()&os.ModeSymlink != 0 {
		// Report
		t.Fatalf("the name is still a link: %v %v", st, err)
	}
	// Its text
	data, _ := os.ReadFile(name)
	// It must be the new text
	if string(data) != "new text\n" {
		// Report
		t.Fatalf("new file text: %q", data)
	}
}

// TestSafeLockFileRefusesLink checks that the shared lock file is not opened through a link and the target keeps its rights
func TestSafeLockFileRefusesLink(t *testing.T) {
	// The folder and the target
	dir, target := safeFileSetup(t)
	// The lock file name, a link to the target
	lock := filepath.Join(dir, "vllm-action.lock")
	// Plant the link
	if err := os.Symlink(target, lock); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Taking the lock must fail with a plain message
	l, _, err := takeVllmLock(lock, "load")
	// A lock that was taken would be a failure
	if err == nil || l != nil || !strings.Contains(err.Error(), "symbolic link") {
		// Report
		t.Fatalf("the lock through a link must be refused: %v", err)
	}
	// The target must keep its text and its rights (the old code made it world-writable)
	safeFileUntouched(t, target)
}

// TestSafeDesktopFileIgnoresPlantedLink checks that the desktop icon file is not written through a link left at the temporary name
func TestSafeDesktopFileIgnoresPlantedLink(t *testing.T) {
	// The folder and the target
	dir, target := safeFileSetup(t)
	// Where the icon goes
	dest := filepath.Join(dir, "kslotfit.desktop")
	// Plant a link at the temporary name that the writer uses
	if err := os.Symlink(target, dest+".new"); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Write the icon
	if err := writeEmbedded("kslotfit.desktop", dest, 0o755, map[string]string{}); err != nil {
		// Report
		t.Fatalf("writing the icon: %v", err)
	}
	// The target must be untouched
	safeFileUntouched(t, target)
	// The icon must exist as a plain executable file
	st, err := os.Lstat(dest)
	// Check it
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0o755 {
		// Report
		t.Fatalf("the icon file is wrong: %v %v", st, err)
	}
}
