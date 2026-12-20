// Tests of the language files (branch L1): every language is one file of its own, served on its own, and adding or removing one never changes another
package main

import (
	"net/http"      // net/http gives the status codes
	"os"            // os makes and removes the test files
	"path/filepath" // filepath builds the test paths
	"regexp"        // regexp reads the code out of a language file
	"strings"       // strings looks into the texts
	"testing"       // testing is the Go unit test framework
)

// TestLangFilesAreServed proves the list and each language file are served with the right type, and that nothing else can be asked for
func TestLangFilesAreServed(t *testing.T) {
	// A window on a pretend cluster
	_, h := newTestServer(t, &fakeCluster{})
	// The list names every embedded language file and nothing else
	w := get(h, "/ui/lang/list.js", "127.0.0.1:8762")
	// It must be there, with its type
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		// Report
		t.Fatalf("list: code %d, type %q", w.Code, w.Header().Get("Content-Type"))
	}
	// The expected list text is built from the embedded codes
	want := "KslotI18n.expect(["
	// Quote each code
	for i, c := range embeddedLangCodes() {
		// Separate the codes
		if i > 0 {
			// A comma between two codes
			want += ","
		}
		// A quoted code
		want += `"` + c + `"`
	}
	// Close the list
	want += "], \"en\");\n"
	// Compare
	if w.Body.String() != want {
		// Report
		t.Errorf("list %q, want %q", w.Body.String(), want)
	}
	// Every listed language file is served as stored
	for _, c := range embeddedLangCodes() {
		// Ask for it
		f := get(h, "/ui/lang/"+c+".js", "127.0.0.1:8762")
		// It must be there and not empty
		if f.Code != http.StatusOK || !strings.HasPrefix(f.Header().Get("Content-Type"), "text/javascript") || f.Body.Len() == 0 {
			// Report
			t.Errorf("%s: code %d", c, f.Code)
		}
	}
	// Names that are not language files must not be served (the note, a wrong ending, a code with no file, a folder walk, a long code)
	for _, bad := range []string{"/ui/lang/README.txt", "/ui/lang/de.txt", "/ui/lang/zz.js", "/ui/lang/", "/ui/lang/../app.js", "/ui/lang/%2e%2e/app.js", "/ui/lang/de.js/x", "/ui/lang/deu.js", "/ui/lang/DE.js"} {
		// Ask for it
		if x := get(h, bad, "127.0.0.1:8762"); x.Code == http.StatusOK {
			// Report
			t.Errorf("%s was served", bad)
		}
	}
	// A request that does not name this machine is refused, like every other address
	if x := get(h, "/ui/lang/list.js", "evil.example.com"); x.Code != http.StatusForbidden {
		// Report
		t.Errorf("foreign host got code %d, want 403", x.Code)
	}
}

// TestEnglishHasNoFile proves English is the base text of the page and never a language file
func TestEnglishHasNoFile(t *testing.T) {
	// Look at every embedded language
	for _, c := range embeddedLangCodes() {
		// English must not be among them
		if c == "en" {
			// Report
			t.Error("en.js exists, but English is the base text of the page")
		}
	}
}

// codeRe reads the code a language file declares for itself
var codeRe = regexp.MustCompile(`(?m)^\s*code:\s*"([a-z]{2})"`)

// TestEachLanguageFileStandsAlone proves each language file is checked on its own: its code is its file name, it registers once, and it names no other language
func TestEachLanguageFileStandsAlone(t *testing.T) {
	// The codes that exist
	codes := embeddedLangCodes()
	// There must be at least one language file in this program
	if len(codes) == 0 {
		// Report
		t.Fatal("no language file is embedded")
	}
	// One test of its own per language, so that one failing language never hides another
	for _, c := range codes {
		// Capture the loop value
		c := c
		// The sub-test of this language
		t.Run(c, func(t *testing.T) {
			// Read the file
			b, err := langFS.ReadFile("ui/lang/" + c + ".js")
			// It must be readable
			if err != nil {
				// Stop this language
				t.Fatal(err)
			}
			// The text of the file
			text := string(b)
			// It declares the code of its own file name
			m := codeRe.FindStringSubmatch(text)
			// It must name a code, and the same as the file
			if m == nil || m[1] != c {
				// Report
				t.Errorf("%s.js declares code %v", c, m)
			}
			// It registers itself exactly once
			if n := strings.Count(text, "KslotI18n.add("); n != 1 {
				// Report
				t.Errorf("%s.js calls add %d times, want 1", c, n)
			}
			// Its label is its code in capitals, so a label never points at another language
			if !strings.Contains(text, `label: "`+strings.ToUpper(c)+`"`) {
				// Report
				t.Errorf("%s.js has no label %q", c, strings.ToUpper(c))
			}
			// It must have all the parts the engine needs
			for _, part := range []string{"name:", "htmlLang:", "flag:", "texts:"} {
				// Look for it
				if !strings.Contains(text, part) {
					// Report
					t.Errorf("%s.js lacks %s", c, part)
				}
			}
			// It must not mention any other language file
			for _, other := range codes {
				// Another language
				if other != c && strings.Contains(text, "lang/"+other+".js") {
					// Report
					t.Errorf("%s.js mentions the file of %s", c, other)
				}
			}
		})
	}
}

// TestAddingAndRemovingALanguageChangesNoOther proves the hard rule in UI work: a new file shows up in the list, a removed file leaves it, and no other language file changes
func TestAddingAndRemovingALanguageChangesNoOther(t *testing.T) {
	// A window on a pretend cluster, and a correct UI folder with two languages
	s, h := newTestServer(t, &fakeCluster{})
	// The folder
	dir := makeUIDir(t)
	// The language folder
	langDir := filepath.Join(dir, "ui", "lang")
	// Make it with the same rights as the others
	if err := os.Mkdir(langDir, 0o755); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Two languages, each with its own text
	for _, c := range []string{"de", "fr"} {
		// Write it
		if err := os.WriteFile(filepath.Join(langDir, c+".js"), []byte("text of "+c), 0o644); err != nil {
			// Stop the test
			t.Fatal(err)
		}
	}
	// Use it
	s.uiDir = dir
	// What the window serves for the two languages now
	before := map[string]string{}
	// Ask for each
	for _, c := range []string{"de", "fr"} {
		// Keep the answer
		before[c] = get(h, "/ui/lang/"+c+".js", "127.0.0.1:8762").Body.String()
	}
	// The list holds the two
	if got := get(h, "/ui/lang/list.js", "127.0.0.1:8762").Body.String(); got != "KslotI18n.expect([\"de\",\"fr\"], \"en\");\n" {
		// Report
		t.Fatalf("list before: %q", got)
	}
	// Add a third language: one new file
	if err := os.WriteFile(filepath.Join(langDir, "it.js"), []byte("text of it"), 0o644); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The list now holds three, and the two old files are served exactly as before
	if got := get(h, "/ui/lang/list.js", "127.0.0.1:8762").Body.String(); got != "KslotI18n.expect([\"de\",\"fr\",\"it\"], \"en\");\n" {
		// Report
		t.Errorf("list after add: %q", got)
	}
	// The new file is served
	if got := get(h, "/ui/lang/it.js", "127.0.0.1:8762").Body.String(); got != "text of it" {
		// Report
		t.Errorf("it.js: %q", got)
	}
	// Remove the first language: delete its file
	if err := os.Remove(filepath.Join(langDir, "de.js")); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// The list lost only that language
	if got := get(h, "/ui/lang/list.js", "127.0.0.1:8762").Body.String(); got != "KslotI18n.expect([\"fr\",\"it\"], \"en\");\n" {
		// Report
		t.Errorf("list after remove: %q", got)
	}
	// The removed language is gone
	if x := get(h, "/ui/lang/de.js", "127.0.0.1:8762"); x.Code == http.StatusOK {
		// Report
		t.Error("de.js still served")
	}
	// The other languages are byte for byte as before
	if got := get(h, "/ui/lang/fr.js", "127.0.0.1:8762").Body.String(); got != before["fr"] {
		// Report
		t.Errorf("fr.js changed: %q", got)
	}
	// English (the page files) is untouched
	if got := get(h, "/ui/app.js", "127.0.0.1:8762").Body.String(); got != "text of app.js" {
		// Report
		t.Errorf("app.js changed: %q", got)
	}
}

// TestUIDirWithoutLanguageFolderIsEnglishOnly proves a UI folder with no language folder works and lists no language
func TestUIDirWithoutLanguageFolderIsEnglishOnly(t *testing.T) {
	// A window on a pretend cluster, and a correct UI folder with no language folder
	s, h := newTestServer(t, &fakeCluster{})
	// Use it
	s.uiDir = makeUIDir(t)
	// The list is empty and the window still works
	w := get(h, "/ui/lang/list.js", "127.0.0.1:8762")
	// Check it
	if w.Code != http.StatusOK || w.Body.String() != "KslotI18n.expect([], \"en\");\n" {
		// Report
		t.Errorf("list: code %d, %q", w.Code, w.Body.String())
	}
}
