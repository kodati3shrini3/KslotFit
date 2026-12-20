// Tests of the UI folder switch at the window level (branch A, part A6): served from the folder, from the program otherwise, a clear error for a bad folder
package main

import (
	"net/http"      // net/http gives the status codes
	"os"            // os edits the test files
	"path/filepath" // filepath builds the test paths
	"strings"       // strings looks into the texts
	"testing"       // testing is the Go unit test framework
)

// TestWindowServesFromTheUIFolder proves --ui-dir serves the page and its files from the folder, every request again, and that the key rules still apply
func TestWindowServesFromTheUIFolder(t *testing.T) {
	// A window on a pretend cluster, and a correct UI folder
	s, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// The folder
	dir := makeUIDir(t)
	// Use it
	s.uiDir = dir
	// The page and the files come from the folder
	for name, path := range map[string]string{"index.html": "/", "app.js": "/ui/app.js", "app.css": "/ui/app.css", "theme.js": "/ui/theme.js"} {
		// Ask for it
		w := get(h, path, "127.0.0.1:8762")
		// It must be the text of the folder
		if w.Code != http.StatusOK || w.Body.String() != "text of "+name {
			t.Errorf("%s: code %d, body %q", path, w.Code, w.Body.String())
		}
	}
	// An edit shows at the next request
	if err := os.WriteFile(filepath.Join(dir, "ui", "app.js"), []byte("edited"), 0o644); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Ask again
	if w := get(h, "/ui/app.js", "127.0.0.1:8762"); w.Body.String() != "edited" {
		// Report
		t.Errorf("edit not shown: %q", w.Body.String())
	}
	// The interface still needs the key, whatever the page comes from
	if c := keyCall(h, "GET", "/api/state", ""); c != http.StatusForbidden {
		// Report
		t.Errorf("state without key: %d", c)
	}
	// A folder that breaks the rules gives a clear error and not a page
	os.Chmod(filepath.Join(dir, "ui", "app.js"), 0o666)
	// Ask
	w := get(h, "/ui/app.js", "127.0.0.1:8762")
	// It must be a server error with the reason
	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "UI folder problem") {
		// Report
		t.Errorf("bad folder: code %d, body %q", w.Code, w.Body.String())
	}
	// Without the folder the page of the program is served again
	s.uiDir = ""
	// Ask
	if w := get(h, "/ui/app.js", "127.0.0.1:8762"); w.Code != http.StatusOK || w.Body.String() != appJS {
		// Report
		t.Errorf("program page: code %d", w.Code)
	}
}
