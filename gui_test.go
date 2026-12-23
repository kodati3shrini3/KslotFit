// Step G-3.6: unit tests for the kslotfit window and install
// Simple description: proves with a pretend cluster that the window answers,
// that changes need the page secret and the typed word, and that install
// creates the settings file and folders without touching the cluster.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"bytes"             // bytes collects terminal output
	"encoding/json"     // json reads the answers of the window
	"net/http"          // http builds requests
	"net/http/httptest" // httptest runs the window without a real port
	"os"                // os checks files
	"path/filepath"     // filepath builds test paths
	"reflect"           // reflect looks up the field names that the page reads
	"regexp"            // regexp finds the picture names in the page
	"strings"           // strings builds request bodies
	"testing"           // testing is the Go unit test framework
	"time"              // time gives the short waits of the close test
)

// newTestServer returns a window wired to a pretend cluster
func newTestServer(t *testing.T, f *fakeCluster) (*server, http.Handler) {
	// Wire the pretend cluster in and take test settings
	cfg := setup(t, f)
	// Remember the real install place
	oldBin := installBinPath
	// Put it back when the test ends
	t.Cleanup(func() { installBinPath = oldBin })
	// Install into the test folder instead of the system folder
	installBinPath = filepath.Join(t.TempDir(), "bin", "kslotfit")
	// Keep the icon files, the menu entry and the desktop icon inside test folders too
	fakeDesktop(t)
	// Create the folder for the pretend program
	os.MkdirAll(filepath.Dir(installBinPath), 0o755)
	// Build the window with a fixed secret
	s := &server{cfg: cfg, configPath: filepath.Join(t.TempDir(), "etc", "kslotfit.json"), token: "secret"}
	// Return the window and its address table
	return s, s.routes()
}

// call sends one request to the window and returns status code and answer
func call(h http.Handler, method, path, host, token, body string) (int, map[string]any) {
	// Build the request
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	// Set the host name the browser would send
	r.Host = host
	// Add the page secret when one is given
	if token != "" {
		// Set the secret header
		r.Header.Set("X-KslotFit-Token", token)
	}
	// Record the answer
	w := httptest.NewRecorder()
	// Let the window answer
	h.ServeHTTP(w, r)
	// Prepare to read the JSON answer
	var out map[string]any
	// Read it (the page itself is not JSON and stays empty)
	json.Unmarshal(w.Body.Bytes(), &out)
	// Return status code and answer
	return w.Code, out
}

// TestGuiState checks that the window shows the live picture and the budget
func TestGuiState(t *testing.T) {
	// Pretend cluster with 2 slots
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Ask for the picture
	code, out := call(h, "GET", "/api/state", "127.0.0.1:8762", "secret", "")
	// Take the state and the budget from the answer
	st, _ := out["state"].(map[string]any)
	// Take the budget from the answer
	bu, _ := out["budget"].(map[string]any)
	// The answer must carry replicas 2, a proposal and no error
	if code != 200 || out["error"] != "" || st["Replicas"] != float64(2) || bu["Proposed"] == nil {
		// Report the wrong answer
		t.Fatalf("code %d: %v", code, out)
	}
}

// TestGuiPageCarriesNoSecret checks that the page is served as fixed text: no secret and no placeholder in it
func TestGuiPageCarriesNoSecret(t *testing.T) {
	// Pretend cluster
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Ask for the page with the local host name
	w := get(h, "/", "localhost:8762")
	// The page must be served, without the key and without a placeholder
	if w.Code != 200 || strings.Contains(w.Body.String(), "secret") || strings.Contains(w.Body.String(), "{{TOKEN}}") {
		// Report the wrong page
		t.Fatalf("code %d", w.Code)
	}
}

// TestGuiRefusesForeignAndUnsigned checks the three safety gates of the window
func TestGuiRefusesForeignAndUnsigned(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Build the window
	_, h := newTestServer(t, f)
	// A request through a foreign host name is refused
	if code, _ := call(h, "GET", "/api/state", "evil.example:8762", "", ""); code != 403 {
		// Report the missing refusal
		t.Fatalf("foreign host: code %d", code)
	}
	// A change without the page secret is refused
	if code, _ := call(h, "POST", "/api/apply", "127.0.0.1:8762", "", `{"word":"apply","replicas":3}`); code != 403 {
		// Report the missing refusal
		t.Fatalf("no token: code %d", code)
	}
	// A change with the secret but without the typed word is refused
	if code, _ := call(h, "POST", "/api/apply", "127.0.0.1:8762", "secret", `{"word":"yes","replicas":3}`); code != 400 {
		// Report the missing refusal
		t.Fatalf("wrong word: code %d", code)
	}
	// A change sent with GET is refused
	if code, _ := call(h, "GET", "/api/apply", "127.0.0.1:8762", "secret", ""); code != 403 {
		// Report the missing refusal
		t.Fatalf("GET change: code %d", code)
	}
	// None of the refused requests may have touched the cluster
	if f.patches != 0 || f.pluginStarts != 0 {
		// Report the unwanted change
		t.Fatalf("cluster was touched: %+v", f)
	}
}

// TestGuiApply checks that apply through the window makes the same change as the command line
func TestGuiApply(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Build the window
	_, h := newTestServer(t, f)
	// Apply 3 slots with secret and typed word
	code, out := call(h, "POST", "/api/apply", "127.0.0.1:8762", "secret", `{"word":"apply","replicas":3,"acceptLoad":true}`)
	// The answer must carry exit code 0 and the node must offer 3 slots
	if code != 200 || out["code"] != float64(exitOK) || f.allocatable != 3 {
		// Report the wrong outcome
		t.Fatalf("code %d: %v", code, out)
	}
}

// TestGuiInstallAndSettings checks install, then saving a setting, without touching the cluster
func TestGuiInstallAndSettings(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Build the window
	s, h := newTestServer(t, f)
	// The prerequisites must list warnings and the machine check must pass
	code, info := call(h, "GET", "/api/install-info", "127.0.0.1:8762", "secret", "")
	// Check the answer
	if code != 200 || info["pass"] != true || len(info["notices"].([]any)) < 5 {
		// Report the wrong answer
		t.Fatalf("install-info: code %d: %v", code, info)
	}
	// Installing with the wrong word is refused
	if code, _ := call(h, "POST", "/api/install", "127.0.0.1:8762", "secret", `{"word":"ok"}`); code != 400 {
		// Report the missing refusal
		t.Fatalf("wrong word: code %d", code)
	}
	// Installing with the right word works
	if code, out := call(h, "POST", "/api/install", "127.0.0.1:8762", "secret", `{"word":"install"}`); code != 200 {
		// Report the failed install
		t.Fatalf("install: code %d: %v", code, out)
	}
	// The settings file, the program and the backup folder must exist
	for _, p := range []string{s.configPath, installBinPath, s.cfg.BackupDir} {
		// Check one path
		if _, err := os.Stat(p); err != nil {
			// Report the missing path
			t.Fatalf("missing after install: %s", p)
		}
	}
	// Save a new ceiling through the window
	if code, out := call(h, "POST", "/api/settings", "127.0.0.1:8762", "secret", `{"slotCeiling":3}`); code != 200 {
		// Report the failed save
		t.Fatalf("settings: code %d: %v", code, out)
	}
	// Read the settings file back
	cfg, fromFile, err := loadConfig(s.configPath)
	// The file must carry the new ceiling and keep the other values
	if err != nil || !fromFile || cfg.SlotCeiling != 3 || cfg.ReserveGiB != 20 {
		// Report the wrong file
		t.Fatalf("saved settings wrong: %+v %v", cfg, err)
	}
	// A senseless value is refused and not saved
	if code, _ := call(h, "POST", "/api/settings", "127.0.0.1:8762", "secret", `{"perPodGiB":0}`); code != 409 {
		// Report the missing refusal
		t.Fatalf("bad setting: code %d", code)
	}
	// A program path cannot be changed through the window (only the settings file may): refused, and the file keeps the old value
	if code, out := call(h, "POST", "/api/settings", "127.0.0.1:8762", "secret", `{"kubectlPath":"/tmp/not-kubectl"}`); code != 400 {
		// Report the missing refusal
		t.Fatalf("file-only setting: code %d: %v", code, out)
	}
	// The same value as before is accepted (the form sends every value back)
	if code, out := call(h, "POST", "/api/settings", "127.0.0.1:8762", "secret", `{"kubectlPath":"`+s.cfg.KubectlPath+`"}`); code != 200 {
		// Report the wrong refusal
		t.Fatalf("same file-only value: code %d: %v", code, out)
	}
	// Install and settings must never touch the cluster
	if f.patches != 0 || f.pluginStarts != 0 {
		// Report the unwanted change
		t.Fatalf("cluster was touched: %+v", f)
	}
}

// TestInstallTerminalCancel checks that anything but the word install cancels
func TestInstallTerminalCancel(t *testing.T) {
	// Pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// Build the window only to get test settings and paths
	s, _ := newTestServer(t, f)
	// Use a port that is surely free for the machine check
	s.cfg.ListenAddress = "127.0.0.1:0"
	// Collect the terminal output
	var out bytes.Buffer
	// Type "no" instead of "install"
	code := installTerminal(s.cfg, s.configPath, strings.NewReader("1\nno\n"), &out)
	// The install must be cancelled and no settings file may exist
	if _, err := os.Stat(s.configPath); code != exitRefused || err == nil || !strings.Contains(out.String(), "cancelled") {
		// Report the wrong outcome
		t.Fatalf("code %d\n%s", code, out.String())
	}
	// Type "install"
	code = installTerminal(s.cfg, s.configPath, strings.NewReader("1\ninstall\n"), &out)
	// The install must succeed and the settings file must exist
	if _, err := os.Stat(s.configPath); code != exitOK || err != nil {
		// Report the wrong outcome
		t.Fatalf("code %d\n%s", code, out.String())
	}
}

// TestWindowAnswersWhileAChangeRuns proves that the page keeps getting answers during a change and that a second change is refused (found on the DGX: the page went blank)
func TestWindowAnswersWhileAChangeRuns(t *testing.T) {
	// Window with a pretend cluster
	s, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Pretend that a change is running
	s.busy.Lock()
	// Release it when the test ends
	defer s.busy.Unlock()
	// The state must still be answered at once
	code, out := call(h, http.MethodGet, "/api/state", "127.0.0.1:8762", "secret", "")
	// Check the answer
	if code != http.StatusOK || out["version"] == nil {
		t.Fatalf("state was not answered during a change: %d %v", code, out)
	}
	// A second change must be refused, not queued
	code, out = call(h, http.MethodPost, "/api/apply", "127.0.0.1:8762", "secret", `{"word":"apply","replicas":3,"acceptLoad":true}`)
	// Check the refusal
	if code != http.StatusConflict || !strings.Contains(out["error"].(string), "another change is running") {
		t.Fatalf("second change was not refused: %d %v", code, out)
	}
}

// TestRefusedSettingsLeaveWindowUntouched checks that a refused settings request changes nothing in the running window
// (found by regress_safety.sh on the DGX: a refused list of sizes was written into the window's own list)
func TestRefusedSettingsLeaveWindowUntouched(t *testing.T) {
	// A window with two saved sizes
	s, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 4})
	// The saved sizes
	s.cfg.PlannedGiB = []float64{39, 21}
	// Requests that are refused after the list was read
	for _, body := range []string{`{"plannedGiB":[0]}`, `{"plannedGiB":[5,0]}`, `{"plannedGiB":[7,9],"reserveGiB":-1}`, `{"plannedGiB":[3,4],"marginGiB":9}`} {
		// Send it with the page secret
		code, _ := call(h, "POST", "/api/settings", "127.0.0.1:8762", "secret", body)
		// It must be refused
		if code != 409 {
			// Report
			t.Fatalf("%s: HTTP %d, want 409", body, code)
		}
		// The window keeps its sizes
		if got := s.cfg.PlannedGiB; len(got) != 2 || got[0] != 39 || got[1] != 21 {
			// Report
			t.Fatalf("after %s the window holds %v, want [39 21]", body, got)
		}
	}
}

// TestQuitClosesOnlyWhenIdle checks that the page can close the window program, but not in the middle of a change, and that it needs the page secret
func TestQuitClosesOnlyWhenIdle(t *testing.T) {
	// A short wait before the close
	old := quitDelay
	// Put it back
	t.Cleanup(func() { quitDelay = old })
	// Tiny
	quitDelay = time.Millisecond
	// The window
	s, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 4})
	// A channel tells that the close happened
	closed := make(chan bool, 1)
	// The stand-in for the real close
	s.quit = func() { closed <- true }
	// No secret, wrong method: refused, and nothing closes
	if code, _ := call(h, "POST", "/api/quit", "127.0.0.1:8762", "", `{}`); code != 403 {
		// Report
		t.Fatalf("no secret: %d", code)
	}
	// GET
	if code, _ := call(h, "GET", "/api/quit", "127.0.0.1:8762", "secret", ""); code != 403 {
		// Report
		t.Fatalf("GET: %d", code)
	}
	// A change is running: refused, the window stays
	s.busy.Lock()
	// Ask
	if code, _ := call(h, "POST", "/api/quit", "127.0.0.1:8762", "secret", `{}`); code != 409 {
		// Report
		t.Fatalf("during a change: %d", code)
	}
	// Give the change lock back
	s.busy.Unlock()
	// A model job is running: refused too
	s.modelRun.Lock()
	// Ask
	if code, _ := call(h, "POST", "/api/quit", "127.0.0.1:8762", "secret", `{}`); code != 409 {
		// Report
		t.Fatalf("during a model job: %d", code)
	}
	// Give the model lock back
	s.modelRun.Unlock()
	// Nothing closed so far
	select {
	case <-closed:
		// Report
		t.Fatal("the window closed although it was refused")
	case <-time.After(30 * time.Millisecond):
		// Fine
	}
	// Idle: it closes
	if code, out := call(h, "POST", "/api/quit", "127.0.0.1:8762", "secret", `{}`); code != 200 || out["closing"] != true {
		// Report
		t.Fatalf("idle close: %d %v", code, out)
	}
	// The close happens
	select {
	case <-closed:
		// As wanted
	case <-time.After(2 * time.Second):
		// Report
		t.Fatal("the window did not close")
	}
}

// get sends one GET request and returns the whole recorded answer (call() only keeps JSON)
func get(h http.Handler, path, host string) *httptest.ResponseRecorder {
	// Build the request with the host name the browser would send
	r := httptest.NewRequest(http.MethodGet, path, nil)
	// Set the host
	r.Host = host
	// Record the answer
	w := httptest.NewRecorder()
	// Let the window answer
	h.ServeHTTP(w, r)
	// Hand the answer back
	return w
}

// TestWindowServesItsLogos proves the logo, icon and tombaCat files are served with the right picture type, and that nothing else can be asked for under /assets/
func TestWindowServesItsLogos(t *testing.T) {
	// A window on a pretend cluster
	_, h := newTestServer(t, &fakeCluster{})
	// The three listed files
	for _, name := range []string{"kslotfit-logo.png", "termgate-logo.png", "favicon.png", "kslotfit-icon.png"} {
		// Ask for the file
		w := get(h, "/assets/"+name, "127.0.0.1:8762")
		// It must be there, as a PNG picture
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" || !bytes.HasPrefix(w.Body.Bytes(), []byte("\x89PNG")) {
			t.Errorf("%s: code %d, type %q, %d bytes", name, w.Code, w.Header().Get("Content-Type"), w.Body.Len())
		}
	}
	// Names that are not on the list must not be served (an unknown file, a source file, a folder walk)
	for _, bad := range []string{"/assets/other.png", "/assets/", "/assets/../gui.go", "/assets/%2e%2e/gui.go", "/assets/kslotfit-logo.png/x"} {
		// Ask for it
		if w := get(h, bad, "127.0.0.1:8762"); w.Code == http.StatusOK {
			t.Errorf("%s was served", bad)
		}
	}
	// The tombaCat picture must be there, named as JPEG, and be a JPEG file
	if w := get(h, "/assets/tombacat.jpg", "127.0.0.1:8762"); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/jpeg" || !bytes.HasPrefix(w.Body.Bytes(), []byte("\xff\xd8\xff")) {
		// Say what came back
		t.Errorf("tombacat.jpg: code %d, type %q, %d bytes", w.Code, w.Header().Get("Content-Type"), w.Body.Len())
	}
	// A request that does not name this machine is refused, like every other address
	if w := get(h, "/assets/favicon.png", "evil.example.com"); w.Code != http.StatusForbidden {
		t.Errorf("foreign host got code %d, want 403", w.Code)
	}
}

// TestPageNamesKslotFitAndUsesSlots proves the page shows the product logo, the About box with the maker's logo, every picture it asks for exists, and the old words are gone
func TestPageNamesKslotFitAndUsesSlots(t *testing.T) {
	// The page is made of four parts (page, code, style, theme); the words must be found in the whole
	wholePage := indexHTML + appJS + appCSS + themeJS
	// The title and the logos the page must carry
	for _, want := range []string{"<title>KslotFit: GPU slots and monitor for LLMs</title>", `src="/assets/kslotfit-logo.png"`, `src="/assets/kslotfit-icon.png"`, `src="/assets/tombacat.jpg"`, `id="aboutdlg"`, `src="/assets/termgate-logo.png"`, `href="/assets/favicon.png"`, "#aboutbtn", "#c91525", "#f4b400", "#142c55"} {
		// Look for it in the page
		if !strings.Contains(wholePage, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// Every /assets/ picture that the page names must be on the served list
	for _, m := range regexp.MustCompile(`/assets/([A-Za-z0-9._-]+)`).FindAllStringSubmatch(wholePage, -1) {
		// Check the name
		if !assetNames[m[1]] {
			t.Errorf("the page asks for /assets/%s, which is not served", m[1])
		}
	}
	// The page reads the slot number from the data field Slice of the plan rows (the field keeps its name; only the words the user reads say Slot)
	if _, ok := reflect.TypeOf(PlanRow{}).FieldByName("Slice"); !ok {
		t.Fatal("PlanRow has no field Slice any more: the page reads it as r.Slice")
	}
	// A page that reads r.Slot instead finds nothing and shows every slot as "Extra"
	if regexp.MustCompile(`\.Slot\b`).MatchString(wholePage) {
		t.Error("the page reads a field .Slot: the plan rows carry .Slice, so every slot would show as Extra")
	}
	// ... and it must really read the number
	if !strings.Contains(wholePage, "r.Slice") {
		t.Error("the page never reads r.Slice")
	}
	// The old product name and the old word for a planned size must not be shown any more (the old name is written in two parts so that a search for it finds nothing); the data field .Slice is allowed
	shown := strings.ReplaceAll(wholePage, ".Slice", "")
	for _, old := range []string{"opti" + "-GPU", "Slice", "slices ", "slice "} {
		// Look for it in the page text
		if strings.Contains(shown, old) {
			t.Errorf("the page still contains %q", old)
		}
	}
}

// TestHelpPageIsServed proves the Help page is served to this machine only, carries no page secret, holds all thirteen topics, and is linked from the window
func TestHelpPageIsServed(t *testing.T) {
	// A window on a pretend cluster
	_, h := newTestServer(t, &fakeCluster{})
	// Ask for the Help page
	w := get(h, "/help", "127.0.0.1:8762")
	// It must be a web page that is never kept by the browser
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("code %d, type %q", w.Code, w.Header().Get("Content-Type"))
	}
	// It must hold the thirteen numbered topics and no secret
	body := w.Body.String()
	if n := len(regexp.MustCompile(`title: "\d+\. `).FindAllString(body, -1)); n != 13 {
		t.Errorf("topics: %d, want 13", n)
	}
	// The page secret and its placeholder never belong on the Help page (the words token and secret may appear: topic 13 explains the cluster account)
	if strings.Contains(body, "const TOKEN") || strings.Contains(body, "{{TOKEN}}") || strings.Contains(body, "page secret") {
		t.Error("the Help page must not carry the page secret")
	}
	// A request that does not name this machine is refused, like every other address
	if w := get(h, "/help", "evil.example.com"); w.Code != http.StatusForbidden {
		t.Errorf("foreign host got code %d, want 403", w.Code)
	}
	// The window page links to it with a Help button (the button is in the page, the link in the page code)
	if i := get(h, "/", "127.0.0.1:8762").Body.String() + appJS; !strings.Contains(i, `id="helpbtn"`) || !strings.Contains(i, `"/help"`) {
		t.Error("the window has no Help button")
	}
}
