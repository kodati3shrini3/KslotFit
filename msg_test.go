// Step L4 tests: the program messages (log file and install dialog) in German and French
package main

import (
	"bytes"             // bytes collects the printed dialog
	"net/http"          // net/http gives the cookie
	"net/http/httptest" // httptest records the answer
	"os"                // os reads and writes files in the tests
	"path/filepath"     // filepath builds paths
	"regexp"            // regexp finds the texts in the source
	"sort"              // sort orders the keys for a clear report
	"strings"           // strings checks the text
	"testing"           // testing is the test framework
)

// verbsOf lists the placeholders of a text in order, so that two texts can be compared
func verbsOf(t string) string {
	// Find every placeholder such as %s, %d or %.1f
	return strings.Join(regexp.MustCompile(`%[-+# 0]*[0-9.]*[a-zA-Z]`).FindAllString(t, -1), " ")
}

// sourceKeys collects every English text that the program passes to tr, trf or a log line
func sourceKeys(t *testing.T) []string {
	// The Go files of the program (not the tests)
	files, _ := filepath.Glob("*.go")
	// The ways a text is marked for translation
	re := regexp.MustCompile(`\btrf?\(lang, ("(?:[^"\\]|\\.)*")|log\.logf\(("(?:[^"\\]|\\.)*")`)
	// The names of the machine checks are written as add("name", ...) and info("name", ...) in preflight.go only
	reCheck := regexp.MustCompile(`\b(?:add|info)\(("(?:[^"\\]|\\.)*")`)
	// The set of texts
	set := map[string]bool{}
	// Read each file
	for _, f := range files {
		// Tests and generated tables are not sources of keys
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "msg_") {
			// Skip
			continue
		}
		// Read it
		b, err := os.ReadFile(f)
		// A read problem fails the test
		if err != nil {
			// Report
			t.Fatal(err)
		}
		// The patterns for this file
		res := []*regexp.Regexp{re}
		// The machine check names
		if f == "preflight.go" {
			// Add the second pattern
			res = append(res, reCheck)
		}
		// The steps of the icon files are written as {"file", place, "text: %s", mode} in desktopicon.go
		if f == "desktopicon.go" {
			// Add the pattern
			res = append(res, regexp.MustCompile(`\{"kslotfit[^"]*", [^,]*, ("[^"]+"), 0o`))
		}
		// Every match of every pattern
		for _, m := range allMatches(res, string(b)) {
			// The first group that matched
			for _, g := range m[1:] {
				// One text in Go quotes
				if g != "" && regexp.MustCompile(`[A-Za-z]{3}`).MatchString(strings.NewReplacer("%s", "", "%v", "", "%d", "").Replace(g)) {
					// Unquote it with the simple rules that these texts use
					set[strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(g[1:len(g)-1])] = true
				}
			}
		}
	}
	// A sorted list
	var keys []string
	// Collect
	for k := range set {
		// One key
		keys = append(keys, k)
	}
	// Order
	sort.Strings(keys)
	// Hand back
	return keys
}

// allMatches collects the matches of several patterns
func allMatches(res []*regexp.Regexp, text string) [][]string {
	// The result
	var out [][]string
	// Each pattern
	for _, r := range res {
		// Its matches
		out = append(out, r.FindAllStringSubmatch(text, -1)...)
	}
	// Hand back
	return out
}

// Every text of the program has a translation in every language, with the same placeholders (a missing text would silently stay English)
func TestEveryMessageIsTranslatedInEveryLanguage(t *testing.T) {
	// The texts of the program
	keys := sourceKeys(t)
	// A sanity check that the scan found the texts
	if len(keys) < 90 {
		// Report
		t.Fatalf("only %d texts found in the source", len(keys))
	}
	// At least German and French exist
	if len(msgTables) < 2 {
		// Report
		t.Fatalf("languages: %d", len(msgTables))
	}
	// Every language on its own
	for code, tab := range msgTables {
		// Every text
		for _, k := range keys {
			// The translation
			v, ok := tab.Texts[k]
			// A text without translation
			if !ok || v == "" {
				// Names that are the same in every language are allowed to stay
				if k == "Root (sudo)" {
					// Fine
					continue
				}
				// Report
				t.Errorf("%s: no translation for %q", code, k)
				// Next
				continue
			}
			// The placeholders must be the same
			if verbsOf(k) != verbsOf(v) {
				// Report
				t.Errorf("%s: placeholders differ: %q -> %q", code, k, v)
			}
		}
		// The typed word must never be translated into the text of a table (it stays a placeholder)
		if v := tab.Texts["Type %s and press Enter to install (anything else cancels):"]; !strings.Contains(v, "%s") {
			// Report
			t.Errorf("%s: the typed word placeholder is missing", code)
		}
	}
}

// German texts use Swiss spelling: no sharp s
func TestGermanMessagesHaveNoSharpS(t *testing.T) {
	// Every German text
	for k, v := range msgTables["de"].Texts {
		// The sharp s is not used in Switzerland
		if strings.Contains(v, "ß") {
			// Report
			t.Errorf("sharp s in %q", k)
		}
	}
}

// A text without translation, an unknown language and English all give the English text
func TestMessageFallbackIsEnglish(t *testing.T) {
	// English
	if got := tr("en", "More slots do not give more compute"); got != "More slots do not give more compute" {
		// Report
		t.Errorf("en: %q", got)
	}
	// An unknown language
	if got := tr("xx", "More slots do not give more compute"); got != "More slots do not give more compute" {
		// Report
		t.Errorf("xx: %q", got)
	}
	// A text that no table has
	if got := tr("de", "a text nobody translated"); got != "a text nobody translated" {
		// Report
		t.Errorf("unknown text: %q", got)
	}
	// German is translated and the placeholders are filled
	if got := trf("de", "backup written: %s", "/x"); got != "Backup geschrieben: /x" {
		// Report
		t.Errorf("de: %q", got)
	}
	// knownLang falls back to English
	if knownLang("zz") != "en" || knownLang("de") != "de" || knownLang("en") != "en" {
		// Report
		t.Error("knownLang")
	}
}

// The answer to the language question: Enter, number, code and name work; nonsense does not
func TestPickLanguage(t *testing.T) {
	// Table of answers
	for _, c := range []struct {
		in, def, want string
		ok            bool
	}{
		{"", "en", "en", true}, {"\n", "de", "de", true}, {"1", "de", "en", true}, {"2", "en", "de", true}, {"3", "en", "fr", true},
		{"de", "en", "de", true}, {"  Français ", "en", "fr", true}, {"Deutsch", "en", "de", true}, {"9", "en", "", false}, {"install", "en", "", false},
	} {
		// Ask
		got, ok := pickLanguage(c.in, c.def)
		// Compare
		if got != c.want || ok != c.ok {
			// Report
			t.Errorf("pickLanguage(%q,%q) = %q,%v; want %q,%v", c.in, c.def, got, ok, c.want, c.ok)
		}
	}
}

// The install dialog asks for the language first, writes everything in it, keeps the typed word English and saves the language
func TestInstallDialogInGerman(t *testing.T) {
	// A pretend machine as in the other install tests
	s := newTestServerForInstall(t)
	// The dialog
	var out bytes.Buffer
	// Answer 2 (German), then the typed word
	code := installTerminal(s.cfg, s.configPath, strings.NewReader("2\ninstall\n"), &out)
	// The text
	got := out.String()
	// It must have worked
	if code != exitOK {
		// Report
		t.Fatalf("code %d\n%s", code, got)
	}
	// The question, the German title, a German step and the German end
	for _, want := range []string{"Language / Sprache / Langue:", "KslotFit-Installation", "Prüfung des Rechners:", "Einstellungsdatei erstellt:", "KslotFit ist installiert."} {
		// Check
		if !strings.Contains(got, want) {
			// Report
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	// The typed word stays English
	if !strings.Contains(got, "Geben Sie install ein") {
		// Report
		t.Error("the typed word must stay English")
	}
	// The language is in the settings file
	cfg, found, err := loadConfig(s.configPath)
	// It must be German
	if err != nil || !found || cfg.Language != "de" {
		// Report
		t.Fatalf("settings: %+v found=%v err=%v", cfg.Language, found, err)
	}
}

// Installing again with another language changes only that value of the settings file
func TestInstallAgainChangesOnlyTheLanguage(t *testing.T) {
	// A pretend machine
	s := newTestServerForInstall(t)
	// A settings file that already exists, with an own value and an own order
	original := "{\n  \"refreshSeconds\": 9,\n  \"language\": \"en\"\n}\n"
	// The folder of the file
	os.MkdirAll(filepath.Dir(s.configPath), 0o755)
	// Write it
	if err := os.WriteFile(s.configPath, []byte(original), 0o644); err != nil {
		// Report
		t.Fatal(err)
	}
	// Install again and choose French
	var out bytes.Buffer
	// The dialog
	if code := installTerminal(s.cfg, s.configPath, strings.NewReader("3\ninstall\n"), &out); code != exitOK {
		// Report
		t.Fatalf("code %d\n%s", code, out.String())
	}
	// Read the file back
	b, _ := os.ReadFile(s.configPath)
	// Only the language changed
	if string(b) != "{\n  \"refreshSeconds\": 9,\n  \"language\": \"fr\"\n}\n" {
		// Report
		t.Errorf("file: %q", b)
	}
}

// The language is added to a file that has none, also to an empty object, and a broken file is left alone
func TestSetLanguageInFile(t *testing.T) {
	// A folder for the files
	dir := t.TempDir()
	// Each case
	for _, c := range []struct{ in, want string }{
		{"{}\n", "{\n  \"language\": \"de\"\n}\n"},
		{"{\n  \"refreshSeconds\": 9\n}\n", "{\n  \"refreshSeconds\": 9,\n  \"language\": \"de\"\n}\n"},
		{"{\n  \"language\": \"fr\", \"refreshSeconds\": 9\n}\n", "{\n  \"language\": \"de\", \"refreshSeconds\": 9\n}\n"},
	} {
		// The file
		p := filepath.Join(dir, "s.json")
		// Write it
		os.WriteFile(p, []byte(c.in), 0o644)
		// Change it
		if err := setLanguageInFile(p, "de"); err != nil {
			// Report
			t.Fatal(err)
		}
		// Read it back
		b, _ := os.ReadFile(p)
		// Compare
		if string(b) != c.want {
			// Report
			t.Errorf("%q -> %q, want %q", c.in, b, c.want)
		}
	}
	// A file that is not an object is refused and stays as it was
	p := filepath.Join(dir, "bad.json")
	// Write it
	os.WriteFile(p, []byte("not json"), 0o644)
	// Refused
	if err := setLanguageInFile(p, "de"); err == nil {
		// Report
		t.Error("a broken file must be refused")
	}
	// Unchanged
	if b, _ := os.ReadFile(p); string(b) != "not json" {
		// Report
		t.Errorf("changed: %q", b)
	}
}

// The log file lines follow the language of the settings; the same line in English stays English
func TestLogLinesFollowTheLanguage(t *testing.T) {
	// A log folder
	dir := t.TempDir()
	// German settings
	cfg := defaultConfig()
	// The log file and the language
	cfg.LogFile, cfg.Language = filepath.Join(dir, "k.log"), "de"
	// The logger
	var screen bytes.Buffer
	// Open it
	l, err := newLogger(cfg, &screen)
	// It must open
	if err != nil {
		// Report
		t.Fatal(err)
	}
	// Write one line
	l.logf("backup written: %s", "/b")
	// Close it
	l.close()
	// Read the file
	b, _ := os.ReadFile(cfg.LogFile)
	// German in the file and on the screen
	if !strings.Contains(string(b), "Backup geschrieben: /b") || !strings.Contains(screen.String(), "Backup geschrieben: /b") {
		// Report
		t.Errorf("file %q screen %q", b, screen.String())
	}
	// English settings
	cfg.LogFile, cfg.Language = filepath.Join(dir, "e.log"), "en"
	// Open
	l, _ = newLogger(cfg, &screen)
	// Write
	l.logf("backup written: %s", "/b")
	// Close
	l.close()
	// Read
	b, _ = os.ReadFile(cfg.LogFile)
	// English
	if !strings.Contains(string(b), "backup written: /b") {
		// Report
		t.Errorf("english file %q", b)
	}
}

// newTestServerForInstall builds a window with a pretend cluster, a pretend desktop and root rights, for the install dialog tests
func newTestServerForInstall(t *testing.T) *server {
	// A window with a pretend cluster
	s, _ := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// A pretend desktop
	fakeDesktop(t)
	// A port that is surely free for the machine check
	s.cfg.ListenAddress = "127.0.0.1:0"
	// The install needs root: pretend it, and put the real check back at the end
	old := isRoot
	// Pretend
	isRoot = func() bool { return true }
	// Restore
	t.Cleanup(func() { isRoot = old })
	// Hand back
	return s
}

// The window install keeps the language of the flag (sent as a cookie) in the settings file, and the list of languages starts with the install language
func TestWindowInstallKeepsTheFlagLanguage(t *testing.T) {
	// A window with a pretend cluster
	s, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// The install needs root
	old := isRoot
	// Pretend
	isRoot = func() bool { return true }
	// Restore
	t.Cleanup(func() { isRoot = old })
	// A pretend desktop
	fakeDesktop(t)
	// The install request with the cookie of the German flag
	r := httptest.NewRequest("POST", "/api/install", strings.NewReader(`{"word":"install"}`))
	// The window's host name and secret
	r.Host = "127.0.0.1:8762"
	// The secret
	r.Header.Set("X-KslotFit-Token", "secret")
	// The cookie that the language engine sets
	r.AddCookie(&http.Cookie{Name: "kslotfit_lang", Value: "de"})
	// Record the answer
	w := httptest.NewRecorder()
	// Install
	h.ServeHTTP(w, r)
	// It must work
	if w.Code != 200 {
		// Report
		t.Fatalf("install: %d %s", w.Code, w.Body.String())
	}
	// The settings file holds the language
	cfg, found, err := loadConfig(s.configPath)
	// German
	if err != nil || !found || cfg.Language != "de" {
		// Report
		t.Fatalf("language %q found=%v err=%v", cfg.Language, found, err)
	}
	// The steps in the answer are English (the window translates them itself)
	if !strings.Contains(w.Body.String(), "settings file created") {
		// Report
		t.Errorf("steps: %s", w.Body.String())
	}
	// The list of page languages now starts with German
	if got := get(h, "/ui/lang/list.js", "127.0.0.1:8762").Body.String(); !strings.HasSuffix(got, "\"de\");\n") {
		// Report
		t.Errorf("list: %q", got)
	}
}

// A cookie with a language that does not exist is not saved
func TestWindowInstallIgnoresAnUnknownLanguage(t *testing.T) {
	// A window with a pretend cluster
	s, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Root
	old := isRoot
	// Pretend
	isRoot = func() bool { return true }
	// Restore
	t.Cleanup(func() { isRoot = old })
	// Desktop
	fakeDesktop(t)
	// The request
	r := httptest.NewRequest("POST", "/api/install", strings.NewReader(`{"word":"install"}`))
	// Host
	r.Host = "127.0.0.1:8762"
	// Secret
	r.Header.Set("X-KslotFit-Token", "secret")
	// A language without a table
	r.AddCookie(&http.Cookie{Name: "kslotfit_lang", Value: "zz"})
	// Record
	w := httptest.NewRecorder()
	// Install
	h.ServeHTTP(w, r)
	// Read the settings
	cfg, _, _ := loadConfig(s.configPath)
	// Still English
	if w.Code != 200 || cfg.Language != "en" {
		// Report
		t.Fatalf("code %d language %q", w.Code, cfg.Language)
	}
}
