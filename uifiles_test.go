// Tests of the page files (branch A, part A1): the page, its code, style and theme are separate files and are served from a fixed list
package main

import (
	"net/http" // net/http gives the status codes
	"regexp"   // regexp finds the script tags
	"strings"  // strings looks into the texts
	"testing"  // testing is the Go unit test framework
)

// TestWindowServesPageFiles proves the three page files are served with the right type and nothing else can be asked for under /ui/
func TestWindowServesPageFiles(t *testing.T) {
	// A window on a pretend cluster
	_, h := newTestServer(t, &fakeCluster{})
	// The listed files and their types
	for name, kind := range map[string]string{"app.js": "text/javascript", "app.css": "text/css", "theme.js": "text/javascript"} {
		// Ask for the file
		w := get(h, "/ui/"+name, "127.0.0.1:8762")
		// It must be there, with its type, and not be guessed as another type
		if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), kind) || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Body.Len() == 0 {
			t.Errorf("%s: code %d, type %q, %d bytes", name, w.Code, w.Header().Get("Content-Type"), w.Body.Len())
		}
	}
	// Names that are not on the list must not be served (an unknown file, a source file, a folder walk)
	for _, bad := range []string{"/ui/other.js", "/ui/", "/ui/../gui.go", "/ui/%2e%2e/gui.go", "/ui/app.js/x"} {
		// Ask for it
		if w := get(h, bad, "127.0.0.1:8762"); w.Code == http.StatusOK {
			t.Errorf("%s was served", bad)
		}
	}
	// A request that does not name this machine is refused, like every other address
	if w := get(h, "/ui/app.js", "evil.example.com"); w.Code != http.StatusForbidden {
		t.Errorf("foreign host got code %d, want 403", w.Code)
	}
}

// TestPageUsesItsFiles proves the page asks for its three files and keeps no code or style of its own inside
func TestPageUsesItsFiles(t *testing.T) {
	// The page must name all three files
	for _, want := range []string{`src="/ui/theme.js"`, `href="/ui/app.css"`, `src="/ui/app.js"`} {
		// Look for it in the page
		if !strings.Contains(indexHTML, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// No style block belongs in the page any more
	if strings.Contains(indexHTML, "<style") {
		t.Error("the page still has a style block")
	}
	// Find every inline script (a script tag without a source)
	inline := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindAllStringSubmatch(indexHTML, -1)
	// At most one inline script is allowed, and it only holds the secret
	if len(inline) > 1 || (len(inline) == 1 && strings.Contains(strings.ReplaceAll(inline[0][1], "const TOKEN", ""), "function")) {
		t.Errorf("the page keeps code of its own: %d inline script(s)", len(inline))
	}
}
