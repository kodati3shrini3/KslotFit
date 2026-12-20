// Tests of the UI folder switch (branch A, part A6): the folder rules, reading at every request, and refusal of links and open rights
package main

import (
	"os"            // os makes the test folders and files
	"path/filepath" // filepath builds the test paths
	"strings"       // strings looks into the messages
	"testing"       // testing is the Go unit test framework
)

// makeUIDir makes a correct UI folder (same layout as the repository) and returns it
func makeUIDir(t *testing.T) string {
	// A private folder for this test
	dir := t.TempDir()
	// The folder itself: closed to group and others
	if err := os.Chmod(dir, 0o755); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The ui folder
	if err := os.Mkdir(filepath.Join(dir, "ui"), 0o755); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Every page file with a known text
	for name, rel := range uiDiskFiles {
		// Write it
		if err := os.WriteFile(filepath.Join(dir, rel), []byte("text of "+name), 0o644); err != nil {
			// Stop the test
			t.Fatal(err)
		}
		// The umask may have changed the rights: set them on purpose
		if err := os.Chmod(filepath.Join(dir, rel), 0o644); err != nil {
			// Stop the test
			t.Fatal(err)
		}
	}
	// Hand it back
	return dir
}

// TestUIDirAcceptsACorrectFolder proves a folder of the right owner and rights is accepted and its files are read
func TestUIDirAcceptsACorrectFolder(t *testing.T) {
	// A correct folder
	dir := makeUIDir(t)
	// It must pass
	if err := checkUIDir(dir); err != nil {
		// Report
		t.Fatal(err)
	}
	// Every file is read as written
	for name := range uiDiskFiles {
		// Read it
		got, err := readUIFile(dir, name)
		// Check it
		if err != nil || got != "text of "+name {
			// Report
			t.Errorf("%s: %q %v", name, got, err)
		}
	}
}

// TestUIDirReadsAtEveryRequest proves an edit shows at the next read (no copy is kept)
func TestUIDirReadsAtEveryRequest(t *testing.T) {
	// A correct folder
	dir := makeUIDir(t)
	// The first read
	if got, _ := readUIFile(dir, "app.js"); got != "text of app.js" {
		// Report
		t.Fatalf("first read: %q", got)
	}
	// Edit the file
	if err := os.WriteFile(filepath.Join(dir, "ui", "app.js"), []byte("edited"), 0o644); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The next read shows the edit
	if got, _ := readUIFile(dir, "app.js"); got != "edited" {
		// Report
		t.Fatalf("second read: %q", got)
	}
}

// TestUIDirRefusals proves the folder rules: open rights, links, missing files, a wrong name, a file that is too big
func TestUIDirRefusals(t *testing.T) {
	// Group or others may write into the folder
	dir := makeUIDir(t)
	// Open the rights
	os.Chmod(dir, 0o777)
	// It must be refused
	if err := checkUIDir(dir); err == nil || !strings.Contains(err.Error(), "written by group or others") {
		// Report
		t.Errorf("open folder: %v", err)
	}
	// Group or others may write to a file
	dir = makeUIDir(t)
	// Open the rights of one file
	os.Chmod(filepath.Join(dir, "ui", "app.js"), 0o666)
	// It must be refused
	if err := checkUIDir(dir); err == nil || !strings.Contains(err.Error(), "written by group or others") {
		// Report
		t.Errorf("open file: %v", err)
	}
	// A file that is a link
	dir = makeUIDir(t)
	// A target outside the folder
	target := filepath.Join(t.TempDir(), "other.js")
	// It exists
	os.WriteFile(target, []byte("other"), 0o644)
	// Replace the file by a link
	os.Remove(filepath.Join(dir, "ui", "app.js"))
	// Make the link
	if err := os.Symlink(target, filepath.Join(dir, "ui", "app.js")); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// It must be refused
	if err := checkUIDir(dir); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		// Report
		t.Errorf("link file: %v", err)
	}
	// The ui folder is a link
	dir = makeUIDir(t)
	// A real folder with the files, elsewhere
	other := makeUIDir(t)
	// Remove the ui folder of the first
	os.RemoveAll(filepath.Join(dir, "ui"))
	// Link to the other ui folder
	if err := os.Symlink(filepath.Join(other, "ui"), filepath.Join(dir, "ui")); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// It must be refused
	if err := checkUIDir(dir); err == nil {
		// Report
		t.Error("a ui folder that is a link was accepted")
	}
	// A missing file
	dir = makeUIDir(t)
	// Remove it
	os.Remove(filepath.Join(dir, "ui", "app.css"))
	// It must be refused
	if err := checkUIDir(dir); err == nil {
		// Report
		t.Error("a missing file was accepted")
	}
	// A name that is not a page file
	if _, err := readUIFile(makeUIDir(t), "../secret"); err == nil {
		// Report
		t.Error("a name outside the list was read")
	}
	// A file that is too big
	dir = makeUIDir(t)
	// Make it one byte over the limit
	os.WriteFile(filepath.Join(dir, "ui", "app.js"), make([]byte, uiFileMaxBytes+1), 0o644)
	// The rights again
	os.Chmod(filepath.Join(dir, "ui", "app.js"), 0o644)
	// It must be refused
	if _, err := readUIFile(dir, "app.js"); err == nil || !strings.Contains(err.Error(), "bigger") {
		// Report
		t.Errorf("big file: %v", err)
	}
	// The folder itself is a file
	file := filepath.Join(t.TempDir(), "afile")
	// Make it
	os.WriteFile(file, nil, 0o644)
	// It must be refused
	if err := checkUIDir(file); err == nil {
		// Report
		t.Error("a file was accepted as folder")
	}
}
