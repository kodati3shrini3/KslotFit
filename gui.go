// Step G-3.6 (updated in G-3.10): kslotfit window (GUI)
// Simple description: a small web server inside the same program. It serves one
// page to the browser on this machine only and answers the page's questions.
// Reading is always allowed; changing needs root and a typed word.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"bytes"         // bytes collects the log of an apply for the page
	"crypto/rand"   // rand creates the secret page token
	"embed"         // embed puts the page and the logos inside the program
	"encoding/hex"  // hex turns the token into text
	"encoding/json" // json talks to the page
	"errors"        // errors recognises a missing settings file
	"fmt"           // fmt prints start messages
	"net"           // net opens the local port
	"net/http"      // http is the web server
	"os"            // os reads the log file
	"os/signal"     // signal catches Ctrl+C
	"path/filepath" // path/filepath builds and reads backup file names
	"sort"          // sort puts the backup names in time order
	"strconv"       // strconv reads the sizes typed in Settings
	"strings"       // strings handles the page text and host names
	"sync"          // sync lets only one change run at a time
	"syscall"       // syscall names the stop signal
	"time"          // time stamps jobs
)

// indexHTML is the one page of the window, stored inside the program
//
//go:embed index.html
var indexHTML string

// appJS, appCSS and themeJS are the code and the look of the page, kept in their own files so they can change without touching the rest
//
//go:embed ui/app.js
var appJS string

// appCSS is the style sheet of the page
//
//go:embed ui/app.css
var appCSS string

// themeJS sets the colour theme before the page is painted
//
//go:embed ui/theme.js
var themeJS string

// i18nJS is the language engine of the page (the switch, the saved choice, the text lookup); it holds no language text
//
//go:embed ui/i18n.js
var i18nJS string

// langFS holds the language files, one per language (ui/lang/xx.js); adding or removing a file never changes another one
//
//go:embed ui/lang
var langFS embed.FS

// helpHTML is the Help page (swimlane diagrams of every task), stored inside the program
//
//go:embed help.html
var helpHTML string

// assetFiles holds the pictures shown in the window (KslotFit, the termGate Consulting logo, the tab icon and the tombaCat picture)
//
//go:embed assets/kslotfit-logo.png assets/termgate-logo.png assets/favicon.png assets/kslotfit-icon.png assets/tombacat.jpg assets/tombacat-large.png
var assetFiles embed.FS

// applyWord and rollbackWord are the words the user must type in the window
const (
	applyWord    = "apply"    // typed before a change
	rollbackWord = "rollback" // typed before a restore
	loadWord     = "load"     // typed before a model is loaded
	unloadWord   = "unload"   // typed before a model is unloaded
	forceWord    = "force"    // typed before a model is loaded past the green limit
)

// server holds what the window needs while it runs
type server struct {
	mu         sync.Mutex // protects the settings for a moment (never held while a change runs)
	busy       sync.Mutex // held while a change runs, so only one change runs at a time
	cfg        Config     // current settings
	configPath string     // where the settings file is
	token      string     // launch key: proves a request comes from our own window (handed to the launcher in a private file, never put in the page)
	job        *Job       // the newest load or unload job (nil before the first); protected by mu
	jobSeq     int        // running number of the last job; protected by mu
	modelRun   sync.Mutex // held while a load or unload runs; Apply and Rollback wait for it, saving settings does not
	uiDir      string     // folder to read the page files from (UI work only; empty: the page of the program)
	quit       func()     // ends the window program (set when the window runs; nil in tests); used by Stop vLLM when the user asks to close the window afterwards
}

// apiVersion is the version of the contract between the page and the program (see api-contract.json); it changes only when the contract breaks
const apiVersion = 1

// Permissions tells the page what the person at this window may do; the page only draws its buttons from it (the program still checks every change itself)
type Permissions struct {
	Install      bool `json:"install"`      // may install KslotFit
	SaveSettings bool `json:"saveSettings"` // may save settings
	Apply        bool `json:"apply"`        // may apply and undo a slot change
	LoadModels   bool `json:"loadModels"`   // may load, unload, force-load and stop models
}

// permissionsFor gives the permissions of the person at this window; today only the administrator may change things
func permissionsFor(root bool) Permissions {
	// One rule in one place: when the rules change, only this function changes
	return Permissions{Install: root, SaveSettings: root, Apply: root, LoadModels: root}
}

// stateAnswer is what the page receives when it asks for the current picture
type stateAnswer struct {
	Version    string       `json:"version"`         // kslotfit version
	APIVersion int          `json:"apiVersion"`      // version of the contract between the page and the program
	Root       bool         `json:"root"`            // true when the window runs as administrator (shown as the role)
	Perms      Permissions  `json:"permissions"`     // what the person may do; the page draws its buttons from this
	Programs   int64        `json:"programsStarted"` // how many programs this window has started so far (shown to measure the load of the refresh)
	Installed  bool         `json:"installed"`       // true when the settings file exists
	ConfigPath string       `json:"configPath"`      // where the settings file is
	Config     Config       `json:"config"`          // current settings
	Error      string       `json:"error"`           // filled when the state could not be read
	State      State        `json:"state"`           // live state
	Budget     BudgetResult `json:"budget"`          // result of the budget
	Warnings   []string     `json:"warnings"`        // warnings from the live state
	Backup     string       `json:"backup"`          // file name of the newest ConfigMap backup, empty when there is none
	Load       Load         `json:"load"`            // what a change could interrupt right now
	BackupInfo BackupInfo   `json:"backupInfo"`      // where the backups are, how many, and whether the next one fits
	Proof      ProofInfo    `json:"proof"`           // whether rollback is proven on this machine
	Monitor    bool         `json:"monitor"`         // true when Kubernetes is not reachable and only the GPU side is shown
	Models     []Model      `json:"models"`          // installed vLLM models with state and memory need
	ModelsErr  string       `json:"modelsErr"`       // filled when the models could not be listed
	Job        *JobView     `json:"job"`             // the newest load or unload job, nil before the first
	Alarm      Alarm        `json:"alarm"`           // the memory alarm: active while a model loads or unloads and little memory is free
	Source     DataSource   `json:"source"`          // which login the cluster facts are read with (shown to every user as a banner)
}

// newToken creates a random secret for this run of the window
func newToken() (string, error) {
	// Reserve 16 random bytes
	b := make([]byte, 16)
	// Fill them from the system's secure random source
	if _, err := rand.Read(b); err != nil {
		// Without a secret the window must not start
		return "", err
	}
	// Return the bytes as text
	return hex.EncodeToString(b), nil
}

// localHost tells whether a request names this machine (blocks requests sent through foreign names)
func localHost(host string) bool {
	// Cut the port off
	name, _, err := net.SplitHostPort(host)
	// A host without a port is taken as it is
	if err != nil {
		// Use the whole text
		name = host
	}
	// Only the local names are accepted
	return name == "127.0.0.1" || name == "localhost" || name == "::1"
}

// writeJSON sends an answer to the page
func writeJSON(w http.ResponseWriter, status int, v any) {
	// Say that the answer is JSON
	w.Header().Set("Content-Type", "application/json")
	// Tell the browser never to keep a copy
	w.Header().Set("Cache-Control", "no-store")
	// Send the status code
	w.WriteHeader(status)
	// Send the answer itself
	json.NewEncoder(w).Encode(v)
}

// guard wraps every address of the window with the safety checks
func (s *server) guard(changing bool, h http.HandlerFunc) http.HandlerFunc {
	// Return the wrapped handler
	return func(w http.ResponseWriter, r *http.Request) {
		// Refuse requests that do not name this machine
		if !localHost(r.Host) {
			// Answer "forbidden"
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "local access only"})
			// Stop here
			return
		}
		// Every address of the interface (reads and changes) needs the launch key of this window
		if strings.HasPrefix(r.URL.Path, "/api/") && !tokenOK(r.Header.Get("X-KslotFit-Token"), s.token) {
			// Answer "forbidden"
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "request did not come from the KslotFit window"})
			// Stop here
			return
		}
		// Changing addresses also need the POST method
		if changing && r.Method != http.MethodPost {
			// Answer "forbidden"
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "request did not come from the KslotFit window"})
			// Stop here
			return
		}
		// Limit the size of what the page may send
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		// Run the real handler
		h(w, r)
	}
}

// assetNames are the only files the window serves besides the page (a fixed list, so no other path can be asked for)
var assetNames = map[string]bool{"kslotfit-logo.png": true, "termgate-logo.png": true, "favicon.png": true, "kslotfit-icon.png": true, "tombacat.jpg": true, "tombacat-large.png": true}

// handleAsset serves one of the picture files
func (s *server) handleAsset(w http.ResponseWriter, r *http.Request) {
	// The file name is what follows /assets/
	name := strings.TrimPrefix(r.URL.Path, "/assets/")
	// Only the listed names exist (this also refuses any path with a slash or dots)
	if !assetNames[name] {
		// Everything else does not exist
		http.NotFound(w, r)
		// Stop here
		return
	}
	// Read the file from inside the program
	data, err := assetFiles.ReadFile("assets/" + name)
	// A missing file cannot happen in a correct build; say so plainly if it does
	if err != nil {
		// Answer "not found"
		http.NotFound(w, r)
		// Stop here
		return
	}
	// Most pictures are PNG files
	kind := "image/png"
	// The tombaCat picture is a JPEG file
	if strings.HasSuffix(name, ".jpg") {
		// Name it as JPEG, because the browser is told not to guess
		kind = "image/jpeg"
	}
	// Say what kind of picture the answer is
	w.Header().Set("Content-Type", kind)
	// Let the browser keep the picture for a few minutes (the logos do not change while the window runs)
	w.Header().Set("Cache-Control", "max-age=300")
	// The browser must not guess another type
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Send the picture
	w.Write(data)
}

// uiFile is one static file of the page: its text and its content type
type uiFile struct {
	body string // the file text
	kind string // the content type
}

// uiFiles are the only files served under /ui/ (a fixed list, so no other path can be asked for)
func uiFiles() map[string]uiFile {
	// The files of the page
	return map[string]uiFile{
		"app.js":   {appJS, "text/javascript; charset=utf-8"},
		"app.css":  {appCSS, "text/css; charset=utf-8"},
		"theme.js": {themeJS, "text/javascript; charset=utf-8"},
		"i18n.js":  {i18nJS, "text/javascript; charset=utf-8"},
	}
}

// handleUI serves one static file of the page (code or style, never any secret)
func (s *server) handleUI(w http.ResponseWriter, r *http.Request) {
	// The file name is what follows /ui/
	name := strings.TrimPrefix(r.URL.Path, "/ui/")
	// The language files are the one place with a slash: /ui/lang/list.js and /ui/lang/xx.js
	if strings.HasPrefix(name, "lang/") {
		// Serve (or refuse) it
		s.handleLang(w, r, strings.TrimPrefix(name, "lang/"))
		// Stop here
		return
	}
	// Only the listed names exist (this also refuses any path with a slash or dots)
	f, ok := uiFiles()[name]
	// Everything else does not exist
	if !ok {
		// Answer "not found"
		http.NotFound(w, r)
		// Stop here
		return
	}
	// The text: from the program, or from the UI folder when the window was started with --ui-dir
	body, err := s.uiText(name, f.body)
	// A problem with the UI folder is said plainly
	if err != nil {
		// Answer "server error" with the reason
		http.Error(w, "UI folder problem: "+err.Error(), http.StatusInternalServerError)
		// Stop here
		return
	}
	// Send it with its type
	writeUIText(w, f.kind, body)
}

// writeUIText sends one page file with the headers every page file gets
func writeUIText(w http.ResponseWriter, kind, body string) {
	// Say what kind of file it is
	w.Header().Set("Content-Type", kind)
	// The browser must not guess another type
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Always ask again, so a changed file shows at once
	w.Header().Set("Cache-Control", "no-cache")
	// Send the file
	fmt.Fprint(w, body)
}

// pageCSP is the content policy of the window page: scripts only from this window itself (no inline script), nothing from other sites
const pageCSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// helpCSP is the policy of the Help page, which still has a script of its own inside it (it holds no key and changes nothing)
const helpCSP = "default-src 'self' 'unsafe-inline'"

// handleIndex serves the page shell: fixed text with no secret in it
func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Only the start address serves the page
	if r.URL.Path != "/" {
		// Everything else does not exist
		http.NotFound(w, r)
		// Stop here
		return
	}
	// Say that the answer is a web page
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Tell the browser never to keep a copy
	w.Header().Set("Cache-Control", "no-store")
	// Forbid other sites from showing this page inside a frame
	w.Header().Set("X-Frame-Options", "DENY")
	// Allow only scripts that come from this window itself
	w.Header().Set("Content-Security-Policy", pageCSP)
	// The browser must not guess another type
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// The page: from the program, or from the UI folder when the window was started with --ui-dir
	page, err := s.pageText()
	// A problem with the UI folder is said plainly
	if err != nil {
		// Answer "server error" with the reason
		http.Error(w, "UI folder problem: "+err.Error(), http.StatusInternalServerError)
		// Stop here
		return
	}
	// Send the page as it is
	fmt.Fprint(w, page)
}

// handleHelp serves the Help page: fixed text and diagrams, no secret, nothing that changes the cluster
func (s *server) handleHelp(w http.ResponseWriter, r *http.Request) {
	// Say that the answer is a web page
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Tell the browser never to keep a copy
	w.Header().Set("Cache-Control", "no-store")
	// Forbid other sites from showing this page inside a frame
	w.Header().Set("X-Frame-Options", "DENY")
	// Allow only content that comes from this page itself
	w.Header().Set("Content-Security-Policy", helpCSP)
	// The browser must not guess another type
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Send the page as it is
	fmt.Fprint(w, helpHTML)
}

// installed tells whether the settings file exists
func (s *server) installed() bool {
	// Ask the file system
	_, err := os.Stat(s.configPath)
	// The file exists when there is no error
	return err == nil
}

// handleState answers with the current picture (read-only)
func (s *server) handleState(w http.ResponseWriter, r *http.Request) {
	// Take a copy of the settings
	s.mu.Lock()
	// Copy while holding the lock
	cfg := s.cfg
	// Release the lock at once so that reading never waits for a change
	s.mu.Unlock()
	// Fill the fixed part of the answer
	a := stateAnswer{Version: version, APIVersion: apiVersion, Root: isRoot(), Perms: permissionsFor(isRoot()), Programs: programsStarted.Load(), Installed: s.installed(), ConfigPath: s.configPath, Config: cfg, Warnings: []string{}, Source: describeSource(cfg)}
	// Find the newest backup (only root can list the root-only folder); its name tells the page that a rollback is possible
	if files, _ := filepath.Glob(filepath.Join(cfg.BackupDir, cfg.ConfigMapName+"-*.json")); len(files) > 0 {
		// Sort the names so that the newest is last
		sort.Strings(files)
		// Keep only the file name
		a.Backup = filepath.Base(files[len(files)-1])
	}
	// Describe the backups for the Undo section
	a.BackupInfo = describeBackups(cfg)
	a.Proof = describeProof(cfg)
	// Read the live state
	st, err := readState(cfg)
	// A state that cannot be read is shown as an error text
	if err != nil {
		// Store the error text
		a.Error = err.Error()
		// Without Kubernetes the GPU side can still be shown: monitor mode
		if errors.Is(err, errNoKubernetes) {
			// Read the GPUs, the memory pool and the GPU processes
			if mon, merr := readMonitor(cfg); merr == nil {
				// Show them and tell the page that this is monitor mode
				a.State, a.Monitor = mon, true
				// The memory gauge needs the used share and the zone (the slot figures stay unused)
				if res, berr := ComputeBudget(budgetInputFrom(cfg, mon)); berr == nil {
					// Keep the memory figures
					a.Budget = res
				}
			}
		}
		// Send what there is
		writeJSON(w, http.StatusOK, a)
		// Stop here
		return
	}
	// Store the state
	a.State = st
	// List the installed models (a failure only hides the model buttons)
	if ms, merr := listModelsNow(cfg, st); merr != nil {
		// Keep the reason
		a.ModelsErr = merr.Error()
	} else {
		// Keep the models
		a.Models = ms
	}
	// The newest job, if any
	s.mu.Lock()
	// Copy it for the page
	a.Job = s.job.view()
	// Release
	s.mu.Unlock()
	// Store the load picture (no waiting: the page refreshes every few seconds)
	a.Load = loadFrom(cfg, st, maxUtil(st.Gpus))
	// Combine settings and state
	in := budgetInputFrom(cfg, st)
	// A model keeps its box: the plan matches it by its own memory need
	applyModelNeeds(&in, st, a.Models)
	// Calculate the budget
	res, err := ComputeBudget(in)
	// A budget that cannot be calculated is shown as an error text
	if err != nil {
		// Store the error text
		a.Error = err.Error()
	} else {
		// Store budget and warnings
		a.Budget, a.Warnings = res, append(a.Warnings, stateWarnings(cfg, st, res)...)
		// Who holds the shared lock: only our own running job counts here (the lock file is not touched on every refresh)
		holder := ""
		// Is a job running
		if a.Job != nil && a.Job.State == "running" {
			// Say so
			holder = a.Job.Action + " of " + a.Job.Model + " (KslotFit)"
		}
		// Tell the window, per model, whether a load would pass the checks now and why not
		applyCanLoad(cfg, st, res, a.Models, holder)
		// The alarm sounds while a model loads or unloads (our own job, or a model that is starting)
		busy := holder != ""
		// A model that is starting outside this window counts too
		for _, m := range a.Models {
			// Starting
			if m.State == "starting" {
				// Busy
				busy = true
			}
		}
		// Decide
		a.Alarm = memoryAlarm(cfg, st, res, busy)
	}
	// Without a budget no load can be judged: the buttons stay grey and say why
	if err != nil {
		// Every model
		for i := range a.Models {
			// Not loadable
			a.Models[i].CanLoad, a.Models[i].WhyNot = false, "Not now: the memory figures are not available."
		}
	}
	// Send the answer
	writeJSON(w, http.StatusOK, a)
}

// handlePlan answers with the plan for sizes typed in the Settings form, before they are saved (read-only)
func (s *server) handlePlan(w http.ResponseWriter, r *http.Request) {
	// Take a copy of the settings
	s.mu.Lock()
	// Copy while holding the lock
	cfg := s.cfg
	// Release the lock at once
	s.mu.Unlock()
	// Read the typed sizes: comma separated numbers in the query
	sizes := []float64{}
	// Split the text and read each number
	for _, part := range strings.Split(r.URL.Query().Get("sizes"), ",") {
		// Skip blanks
		if strings.TrimSpace(part) == "" {
			// Next part
			continue
		}
		// Read one number
		v, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		// Refuse text, zero, negative and absurd sizes, and too many sizes
		if err != nil || v <= 0 || v > 100000 || len(sizes) >= 32 {
			// Tell the page what is wrong
			writeJSON(w, http.StatusOK, map[string]any{"error": "each size must be a number above 0 (at most 32 sizes)"})
			// Stop here
			return
		}
		// Keep the size
		sizes = append(sizes, v)
	}
	// Other slot settings that are being typed count too, so that the table and the answer beside Save settings use the same values
	if text := r.URL.Query().Get("settings"); text != "" {
		// Put them on top of the copy (only slot settings are accepted, with the same checks as before a save)
		typed, err := typedConfig(cfg, text)
		// A value that cannot be used is shown as text
		if err != nil {
			// Tell the page
			writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
			// Stop here
			return
		}
		// Calculate with them
		cfg = typed
	}
	// Use the typed sizes instead of the saved ones (this copy is never saved)
	cfg.PlannedGiB = sizes
	// Read the live state
	st, err := readState(cfg)
	// A state that cannot be read is shown as text
	if err != nil {
		// Tell the page
		writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
		// Stop here
		return
	}
	// The models decide the boxes of running workloads (a list that cannot be read only costs the matching)
	ms, _ := listModelsNow(cfg, st)
	// The input with the typed sizes
	in := budgetInputFrom(cfg, st)
	// Add the needs of the running models
	applyModelNeeds(&in, st, ms)
	// The layout view plans the whole room, so that sizes can be tuned while models run
	in.Layout = r.URL.Query().Get("layout") == "1"
	// Calculate the budget with the typed sizes
	res, err := ComputeBudget(in)
	// A budget that cannot be calculated is shown as text
	if err != nil {
		// Tell the page
		writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
		// Stop here
		return
	}
	// Send the plan
	writeJSON(w, http.StatusOK, map[string]any{"error": "", "budget": res})
}

// handleCompute answers with the share of GPU time of each pod (read-only, called every second by the page)
func (s *server) handleCompute(w http.ResponseWriter, r *http.Request) {
	// Take a copy of the settings
	s.mu.Lock()
	// Copy while holding the lock
	cfg := s.cfg
	// Release the lock at once
	s.mu.Unlock()
	// Tell the reader that the window is looking (starts it when needed)
	sampler.touch(cfg)
	// Read the shares per pod
	shares, ok := podShares()
	// Send them; ok=false makes the page show the whole-GPU figure instead
	writeJSON(w, http.StatusOK, map[string]any{"ok": ok, "shares": shares})
}

// handleInstallInfo answers with the prerequisites and the machine check (read-only)
func (s *server) handleInstallInfo(w http.ResponseWriter, r *http.Request) {
	// Take a copy of the settings
	s.mu.Lock()
	// Copy while holding the lock
	cfg := s.cfg
	// Release the lock
	s.mu.Unlock()
	// Run the machine check; the window itself holds the port, so that check is skipped
	checks := runPreflight(cfg, true)
	// Send prerequisites, checks and whether installing is possible
	writeJSON(w, http.StatusOK, map[string]any{"notices": installNotices(cfg), "checks": checks, "pass": checksPass(checks), "root": isRoot(), "word": installWord})
}

// handleInstall installs after the typed word (changing)
func (s *server) handleInstall(w http.ResponseWriter, r *http.Request) {
	// Read what the page sent
	var req struct {
		Word string `json:"word"` // the word the user typed
	}
	// A request that cannot be read or carries the wrong word is refused
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Word != installWord {
		// Answer "bad request"
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type the word " + installWord + " to install"})
		// Stop here
		return
	}
	// Only one change at a time; refused while another change runs
	if !s.busy.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another change is running; wait until it finishes"})
		// Stop here
		return
	}
	// Release the change lock at the end
	defer s.busy.Unlock()
	// Protect the settings while they are read and written
	s.mu.Lock()
	// Release at the end
	defer s.mu.Unlock()
	// A machine below the minimum requirements is not installed
	if !installChecksPass(runPreflight(s.cfg, true)) {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "this machine does not meet the minimum requirements; nothing was installed"})
		// Stop here
		return
	}
	// The language of the window (its flag) is kept in the settings file when it is a language that exists
	lang, saveLang := "", false
	// The window keeps its language in a cookie
	if c, cerr := r.Cookie("kslotfit_lang"); cerr == nil && langCodeRe.MatchString(c.Value) {
		// Only a language that exists
		lang = c.Value
		// English always exists, another language needs its table
		saveLang = knownLang(lang) == lang
	}
	// A language that does not exist is not saved
	if saveLang {
		// Keep it in the settings that are saved now
		s.cfg.Language = lang
	}
	// Do the installation (the steps are English: the window translates them itself)
	done, err := doInstallIn(s.cfg, s.configPath, "en", saveLang)
	// Report a problem together with the steps that were done
	if err != nil {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error(), "done": done})
		// Stop here
		return
	}
	// Send the steps that were done
	writeJSON(w, http.StatusOK, map[string]any{"done": done})
}

// handleSettings checks and saves new settings (changing)
func (s *server) handleSettings(w http.ResponseWriter, r *http.Request) {
	// Only one change at a time; refused while another change runs
	if !s.busy.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another change is running; wait until it finishes"})
		// Stop here
		return
	}
	// Release the change lock at the end
	defer s.busy.Unlock()
	// Protect the settings while they are read and written
	s.mu.Lock()
	// Release at the end
	defer s.mu.Unlock()
	// Start from the current settings so that missing values keep their old value
	cfg := s.cfg
	// The list of sizes is a slice, so the copy would share its memory with the running window: a refused request would overwrite the window's own sizes while being read. Take a private copy.
	cfg.PlannedGiB = append([]float64{}, s.cfg.PlannedGiB...)
	// Prepare the reader for what the page sent
	dec := json.NewDecoder(r.Body)
	// Refuse unknown setting names
	dec.DisallowUnknownFields()
	// An old page may still send the removed spareSlots setting, which is read and ignored
	fc := fileConfig{Config: cfg}
	// Read the new values over the current ones
	if err := dec.Decode(&fc); err != nil {
		// Answer "bad request"
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Not saved: " + friendlySettingsError(err)})
		// Stop here
		return
	}
	// Use the settings that were read
	cfg = fc.Config
	// The programs and places that root uses can only be changed in the settings file, never through the web page
	if err := checkWebSettings(s.cfg, cfg); err != nil {
		// Answer "bad request" and say what to do
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Not saved: " + err.Error()})
		// Stop here
		return
	}
	// A null list means no sizes typed
	if cfg.PlannedGiB == nil {
		// Keep the list empty, not null
		cfg.PlannedGiB = []float64{}
	}
	// The sizes are saved largest first, so that Slice 1 is the biggest and the numbers stay fixed from then on
	sort.Sort(sort.Reverse(sort.Float64Slice(cfg.PlannedGiB)))
	// Check and save the settings file
	if err := saveConfig(cfg, s.configPath); err != nil {
		// Explain the usual reason
		msg := "Not saved: " + err.Error()
		// Without root the system folder cannot be written
		if !isRoot() || errors.Is(err, os.ErrPermission) {
			// Add the hint
			msg += " (saving needs root: start the window with sudo)"
		}
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": msg})
		// Stop here
		return
	}
	// Record what changed (a save that changes nothing leaves no line)
	warning := ""
	// The differences
	if diff := settingsDiff(s.cfg, cfg); diff != "" {
		// The file is saved already, so a failed record is shown as a warning
		if aerr := auditf(cfg, "action=save-settings changed %s", diff); aerr != nil {
			// Tell the page
			warning = "saved, but the audit log could not be written: " + aerr.Error()
		}
	}
	// Use the new settings from now on
	s.cfg = cfg
	// Confirm
	writeJSON(w, http.StatusOK, map[string]string{"saved": s.configPath, "warning": warning})
}

// handleApply runs apply mode after the typed word (changing)
func (s *server) handleApply(w http.ResponseWriter, r *http.Request) {
	// Read what the page sent
	var req struct {
		Word       string `json:"word"`       // the word the user typed
		Replicas   int    `json:"replicas"`   // wanted number of slots
		Rehearse   bool   `json:"rehearse"`   // true for a rollback rehearsal
		AcceptLoad bool   `json:"acceptLoad"` // true when the user accepts that running work may be lost
	}
	// A request that cannot be read or carries the wrong word is refused
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Word != applyWord || req.Replicas < 1 {
		// Answer "bad request"
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type the word " + applyWord + " and give a number of slots"})
		// Stop here
		return
	}
	// Only one change at a time; a second request is refused at once instead of freezing the page
	if !s.busy.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another change is running; wait until it finishes"})
		// Stop here
		return
	}
	// Release the change lock at the end
	defer s.busy.Unlock()
	// A model that loads or unloads must finish first
	if !s.modelRun.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a model is loading or unloading; wait until it finishes"})
		// Stop here
		return
	}
	// Release at the end
	defer s.modelRun.Unlock()
	// Copy the settings for a moment only, so that the page keeps refreshing while the change runs
	s.mu.Lock()
	// Take the copy
	cfg := s.cfg
	// Release at once
	s.mu.Unlock()
	// Collect the log for the page
	var buf bytes.Buffer
	// Run the same apply mode as the command line
	code := applyChange(cfg, req.Replicas, true, req.Rehearse, req.AcceptLoad, &buf)
	// Send exit code and log
	writeJSON(w, http.StatusOK, map[string]any{"code": code, "log": buf.String()})
}

// modelAnswer is what the page receives before a load or an unload: the model and its checks
type modelAnswer struct {
	Error   string       `json:"error"`   // filled when the checks could not be made
	Model   Model        `json:"model"`   // the model
	Checks  []ModelCheck `json:"checks"`  // the checks
	Allowed bool         `json:"allowed"` // false when a check failed
}

// findModel finds one model by name in a fresh list
func findModel(cfg Config, st State, name string) (Model, error) {
	// List the models
	ms, err := listModelsNow(cfg, st)
	// A failed list is an error
	if err != nil {
		// Report it
		return Model{}, err
	}
	// Look for the name
	for _, m := range ms {
		// Found
		if m.Name == name {
			// Hand it back
			return m, nil
		}
	}
	// Unknown model
	return Model{}, fmt.Errorf("no vLLM model named %q", name)
}

// handleModelCheck runs the checks for a load or an unload without changing anything (read only)
func (s *server) handleModelCheck(w http.ResponseWriter, r *http.Request) {
	// Copy the settings
	s.mu.Lock()
	// Take the copy
	cfg := s.cfg
	// Release
	s.mu.Unlock()
	// The wanted action and model
	action, name := r.URL.Query().Get("action"), r.URL.Query().Get("name")
	// Only three actions exist
	if action != "load" && action != "unload" && action != "force" {
		// Refuse
		writeJSON(w, http.StatusBadRequest, modelAnswer{Error: "action must be load, unload or force"})
		// Stop
		return
	}
	// Read the live state
	st, err := readState(cfg)
	// Without it nothing can be checked
	if err != nil {
		// Report
		writeJSON(w, http.StatusOK, modelAnswer{Error: err.Error()})
		// Stop
		return
	}
	// Find the model
	m, err := findModel(cfg, st, name)
	// Unknown model
	if err != nil {
		// Report
		writeJSON(w, http.StatusOK, modelAnswer{Error: err.Error()})
		// Stop
		return
	}
	// Who holds the shared lock now
	holder := lockHolder(vllmLockPath(cfg))
	// Our own running job also counts
	s.mu.Lock()
	// Is a job running
	if j := s.job.view(); j != nil && j.State == "running" {
		// Say so
		holder = j.Action + " of " + j.Model + " (KslotFit)"
	}
	// Release
	s.mu.Unlock()
	// The answer
	ans := modelAnswer{Model: m}
	// Unload checks
	if action == "unload" {
		// Run them
		// The plan tells which slice the model frees (without it the line says so)
		ub, _ := budgetWithModels(cfg, st)
		// Run them
		ans.Checks, ans.Allowed = checkUnload(cfg, st, ub.Plan, m, holder)
	} else {
		// The budget for the load checks
		b, berr := budgetWithModels(cfg, st)
		// A budget that cannot be made is an error
		if berr != nil {
			// Report
			writeJSON(w, http.StatusOK, modelAnswer{Error: berr.Error()})
			// Stop
			return
		}
		// Run the load checks
		ans.Checks, ans.Allowed = checkLoad(cfg, st, b, m, holder)
		// A forced load: the memory checks are overridden when the ceiling holds
		if action == "force" {
			// The normal answer first
			normal := ans.Allowed
			// May it be forced
			can, note := forceCheck(cfg, st, b, m, ans.Checks)
			// Without a refusal there is nothing to force
			if normal {
				// Say so
				ans.Checks = append(ans.Checks, ModelCheck{"Force load", "not needed: a normal Load passes every check", "fail"})
				// Not allowed
				ans.Allowed = false
			} else if can {
				// The memory failures are overridden: show them as warnings
				for i := range ans.Checks {
					// Only the two memory checks can have failed
					if ans.Checks[i].Status == "fail" {
						// Overridden
						ans.Checks[i].Status, ans.Checks[i].Detail = "warn", ans.Checks[i].Detail+" - overridden by Force load"
					}
				}
				// The ceiling check
				ans.Checks = append(ans.Checks, ModelCheck{"Ceiling for a forced load", note, "ok"})
				// The model carries the numbers too
				ans.Model.CanForce, ans.Model.ForceNote = true, note
				// Allowed
				ans.Allowed = true
			} else {
				// The reason it cannot be forced
				if note == "" {
					// Another check blocks (see the list)
					note = "another check fails, and Force load overrides only the green limit"
				}
				// The ceiling check
				ans.Checks = append(ans.Checks, ModelCheck{"Ceiling for a forced load", note, "fail"})
				// Not allowed
				ans.Allowed = false
			}
		}
	}
	// Send it
	writeJSON(w, http.StatusOK, ans)
}

// startModelJob checks again, takes the locks and starts a load or unload in the background (changing)
func (s *server) startModelJob(w http.ResponseWriter, r *http.Request, action, word string, force bool) {
	// Read what the page sent
	var req struct {
		Word string `json:"word"` // the word the user typed
		Name string `json:"name"` // the model
	}
	// A request that cannot be read or carries the wrong word is refused
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Word != word || req.Name == "" {
		// Answer "bad request"
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type the word " + word + " and name a model"})
		// Stop
		return
	}
	// Only one change at a time (apply, rollback and model jobs share this lock)
	if !s.busy.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another change is running; wait until it finishes"})
		// Stop
		return
	}
	// Copy the settings
	s.mu.Lock()
	// Take the copy
	cfg := s.cfg
	// Release
	s.mu.Unlock()
	// Release the change lock at once when we stop before the job starts
	started := false
	// Check at the end
	defer func() {
		// The job goroutine owns the lock once it started
		if !started {
			// Give it back
			s.busy.Unlock()
		}
	}()
	// Read the live state again: the page may be old
	st, err := readState(cfg)
	// Without it no change is safe
	if err != nil {
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		// Stop
		return
	}
	// Find the model
	m, err := findModel(cfg, st, req.Name)
	// Unknown model
	if err != nil {
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		// Stop
		return
	}
	// Take the lock that the icons use
	lk, holder, err := takeVllmLock(vllmLockPath(cfg), action)
	// A lock file that cannot be opened
	if err != nil {
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot open the vLLM lock file: " + err.Error()})
		// Stop
		return
	}
	// Another vLLM action runs
	if lk == nil {
		// Refuse and say who
		writeJSON(w, http.StatusConflict, map[string]string{"error": holder + " holds the vLLM lock; wait until it finishes"})
		// Stop
		return
	}
	// The room for a load, fixed below when the job starts
	pinRoom, pinBox := 0.0, 0
	// A forced load: the numbers for the log and the job (zero when the load is normal)
	forced, usedAfter, ceiling := false, 0.0, 0.0
	// The checks are made again with the lock in our hand (so nobody changes things in between)
	var allowed bool
	// Unload
	if action == "unload" {
		// Our lock is ours, so the holder is empty
		_, allowed = checkUnload(cfg, st, nil, m, "")
	} else {
		// The budget
		b, berr := budgetWithModels(cfg, st)
		// A budget that cannot be made
		if berr != nil {
			// Let the lock go
			lk.release()
			// Refuse
			writeJSON(w, http.StatusConflict, map[string]string{"error": berr.Error()})
			// Stop
			return
		}
		// Check the load
		var cs []ModelCheck
		// The normal checks
		cs, allowed = checkLoad(cfg, st, b, m, "")
		// A forced load overrides only the green limit, and only under the ceiling
		if !allowed && force {
			// The same rule as the button and the dialog
			if can, _ := forceCheck(cfg, st, b, m, cs); can {
				// Allowed, and remembered as forced
				allowed, forced = true, true
				// The numbers for the log
				usedAfter, ceiling = forceAfterGiB(cfg, b, m), forceCeilingGiB(cfg, st.PoolGiB)
			}
		}
		// The slice the load will use: the smallest free one that holds the model
		if row, ok := bestSlice(b.Plan, m.NeedGiB); ok {
			// Its position
			pinBox = row.Box
		}
		// The room now: free memory plus what the running workloads hold
		pinRoom = b.FreeGiB
		// Add what they hold
		for _, p := range runningPods(st) {
			// One more share
			pinRoom += p.GiB
		}
	}
	// A failed check refuses the action (the page showed the reason before)
	if !allowed {
		// Let the lock go
		lk.release()
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": "the checks no longer allow this " + action + "; reopen the dialog to see why"})
		// Stop
		return
	}
	// A second job cannot start while one runs
	if !s.modelRun.TryLock() {
		// Let the vLLM lock go
		lk.release()
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a model is loading or unloading; wait until it finishes"})
		// Stop
		return
	}
	// The name of the action in the audit log: a forced load has its own name
	act := action + "-model"
	// A forced load says so, with its numbers
	extra := ""
	// Forced
	if forced {
		// Its own name and numbers
		act = "force-load-model"
		// The numbers
		extra = fmt.Sprintf(" used-after=%.1fGiB ceiling=%.1fGiB", usedAfter, ceiling)
	}
	// Record the action first: without a record nothing is changed
	if aerr := auditf(cfg, "action=%s model=%s%s result=started", act, m.Name, extra); aerr != nil {
		// Let the locks go
		lk.release()
		// The model lock too
		s.modelRun.Unlock()
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot write the audit log, so nothing was done: " + aerr.Error()})
		// Stop
		return
	}
	// A load keeps its slice while it loads and runs: remember the slice and the room as they are now
	if action == "load" {
		// Remember them
		pinSlot(m.Name, pinBox, pinRoom)
	}
	// Create the job
	s.mu.Lock()
	// Next number
	s.jobSeq++
	// The job
	j := &Job{ID: s.jobSeq, Action: action, Model: m.Name, State: "running", Started: time.Now(), Forced: forced}
	// Make it the newest
	s.job = j
	// Release
	s.mu.Unlock()
	// The job goroutine owns the model lock and the vLLM lock; the change lock is free again, so that settings can be saved while the model loads
	started = true
	// Give the change lock back now
	s.busy.Unlock()
	// A forced load says so at the top of its log
	if forced {
		// The first line
		j.logf("FORCED LOAD: the green limit is overridden by you. About %.1f GiB will be in use after loading; the ceiling is %.1f GiB (red limit, and the reserve stays free).", usedAfter, ceiling)
	}
	// Run in the background
	go func() {
		// Give the model lock back at the end
		defer s.modelRun.Unlock()
		// The vLLM lock too
		defer lk.release()
		// Run it
		if action == "unload" {
			// Stop the model
			runUnloadJob(cfg, m, lk, j)
		} else {
			// Start the model
			runLoadJob(cfg, m, lk, j)
		}
		// Record how it ended (best effort: the action itself is already done)
		auditf(cfg, "action=%s model=%s result=%s", act, m.Name, j.view().State)
	}()
	// Tell the page that the job runs
	writeJSON(w, http.StatusOK, map[string]any{"started": true, "job": j.view()})
}

// handleModelLoad starts a model after the typed word (changing)
func (s *server) handleModelLoad(w http.ResponseWriter, r *http.Request) {
	// Same steps for both actions
	s.startModelJob(w, r, "load", loadWord, false)
}

// handleModelForce loads a model past the green limit after the word force (changing); the ceiling and every other check still hold
func (s *server) handleModelForce(w http.ResponseWriter, r *http.Request) {
	// Same steps as a load, with the force rule
	s.startModelJob(w, r, "load", forceWord, true)
}

// handleModelUnload stops a model after the typed word (changing)
func (s *server) handleModelUnload(w http.ResponseWriter, r *http.Request) {
	// Same steps for both actions
	s.startModelJob(w, r, "unload", unloadWord, false)
}

// quitDelay is how long the window waits after answering "close", so that the page receives the answer (tests make it tiny)
var quitDelay = 500 * time.Millisecond

// handleQuit closes the window program when nothing is changing the cluster (the window only; no model or slot is touched)
func (s *server) handleQuit(w http.ResponseWriter, r *http.Request) {
	// A change must finish first: closing in the middle of it could leave it half done
	if !s.busy.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a change is running; wait until it finishes, then close"})
		// Stop
		return
	}
	// A model that loads or unloads must finish too
	if !s.modelRun.TryLock() {
		// Give the change lock back
		s.busy.Unlock()
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a model is loading or unloading; wait until it finishes, then close"})
		// Stop
		return
	}
	// Record the close (best effort: closing the window changes nothing in the cluster)
	s.mu.Lock()
	// The log path
	cfg := s.cfg
	// Release
	s.mu.Unlock()
	// The line
	auditf(cfg, "action=close-window models=left-running")
	// Tell the page first
	writeJSON(w, http.StatusOK, map[string]any{"closing": true})
	// Close a moment later, so that the answer arrives
	go func() {
		// A short pause
		time.Sleep(quitDelay)
		// The real window ends here (nil in tests: then the locks are given back)
		if s.quit != nil {
			// Say goodbye and end
			s.quit()
			// Done
			return
		}
		// Give the locks back
		s.modelRun.Unlock()
		// The change lock too
		s.busy.Unlock()
	}()
}

// closeDelay is how long the page has to read the final state before the window closes itself (tests make it tiny)
var closeDelay = 3 * time.Second

// handleModelStop stops the chosen models one after the other after the typed word, and closes the window afterwards when asked (changing)
func (s *server) handleModelStop(w http.ResponseWriter, r *http.Request) {
	// Read what the page sent
	var req struct {
		Word  string   `json:"word"`  // the word the user typed
		Names []string `json:"names"` // the models to stop
		Close bool     `json:"close"` // true: close the window when every model is stopped
	}
	// A request that cannot be read, carries the wrong word or names no model is refused
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Word != unloadWord || len(req.Names) == 0 || len(req.Names) > 32 {
		// Answer "bad request"
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type the word " + unloadWord + " and choose at least one model"})
		// Stop
		return
	}
	// Only one change at a time
	if !s.busy.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another change is running; wait until it finishes"})
		// Stop
		return
	}
	// Copy the settings
	s.mu.Lock()
	// Take the copy
	cfg := s.cfg
	// Release
	s.mu.Unlock()
	// Release the change lock at once when we stop before the job starts
	started := false
	// Check at the end
	defer func() {
		// The job goroutine owns the lock once it started
		if !started {
			// Give it back
			s.busy.Unlock()
		}
	}()
	// Read the live state again: the page may be old
	st, err := readState(cfg)
	// Without it no change is safe
	if err != nil {
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		// Stop
		return
	}
	// The models now
	all, err := listModelsNow(cfg, st)
	// A failed list is an error
	if err != nil {
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		// Stop
		return
	}
	// The chosen models, each once, each known and each still on
	var chosen []Model
	// Names already taken
	seen := map[string]bool{}
	// Look at every name
	for _, name := range req.Names {
		// A name twice counts once
		if seen[name] {
			// Next
			continue
		}
		// Remember it
		seen[name] = true
		// Find it
		var found *Model
		// Search the list
		for i := range all {
			// Same name
			if all[i].Name == name {
				// Found
				found = &all[i]
			}
		}
		// Unknown model
		if found == nil {
			// Refuse
			writeJSON(w, http.StatusConflict, map[string]string{"error": fmt.Sprintf("no vLLM model named %q", name)})
			// Stop
			return
		}
		// A stopped model has nothing to stop
		if found.State == "stopped" {
			// Refuse
			writeJSON(w, http.StatusConflict, map[string]string{"error": found.Name + " is stopped already; reopen the dialog"})
			// Stop
			return
		}
		// Keep it
		chosen = append(chosen, *found)
	}
	// Take the lock that the icons use
	lk, holder, err := takeVllmLock(vllmLockPath(cfg), "unload")
	// A lock file that cannot be opened
	if err != nil {
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot open the vLLM lock file: " + err.Error()})
		// Stop
		return
	}
	// Another vLLM action runs
	if lk == nil {
		// Refuse and say who
		writeJSON(w, http.StatusConflict, map[string]string{"error": holder + " holds the vLLM lock; wait until it finishes"})
		// Stop
		return
	}
	// The unload checks again with the lock in our hand
	for _, m := range chosen {
		// Our lock is ours, so the holder is empty
		if _, ok := checkUnload(cfg, st, nil, m, ""); !ok {
			// Let the lock go
			lk.release()
			// Refuse
			writeJSON(w, http.StatusConflict, map[string]string{"error": "the checks no longer allow stopping " + m.Name + "; reopen the dialog to see why"})
			// Stop
			return
		}
	}
	// A second job cannot start while one runs
	if !s.modelRun.TryLock() {
		// Let the vLLM lock go
		lk.release()
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a model is loading or unloading; wait until it finishes"})
		// Stop
		return
	}
	// The names for the job
	names := make([]string, len(chosen))
	// Fill them
	for i, m := range chosen {
		// One name
		names[i] = m.Name
	}
	// Record the action first: without a record nothing is changed
	if aerr := auditf(cfg, "action=stop-vllm models=%s close=%t result=started", strings.Join(names, ","), req.Close); aerr != nil {
		// Let the locks go
		lk.release()
		// The model lock too
		s.modelRun.Unlock()
		// Refuse
		writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot write the audit log, so nothing was done: " + aerr.Error()})
		// Stop
		return
	}
	// Create the job
	s.mu.Lock()
	// Next number
	s.jobSeq++
	// The job: it starts with the first model
	j := &Job{ID: s.jobSeq, Action: "unload", Model: names[0], Models: names, Closing: req.Close, State: "running", Started: time.Now()}
	// Make it the newest
	s.job = j
	// Release
	s.mu.Unlock()
	// The job goroutine owns the model lock and the vLLM lock
	started = true
	// Give the change lock back now
	s.busy.Unlock()
	// Run in the background
	go func() {
		// Stop the models one after the other
		runStopJob(cfg, chosen, lk, j)
		// Record how it ended (best effort: the models are already stopped or not)
		auditf(cfg, "action=stop-vllm models=%s close=%t result=%s", strings.Join(names, ","), req.Close, j.view().State)
		// Give the locks back before anything closes
		lk.release()
		// The model lock too
		s.modelRun.Unlock()
		// Nothing more to do unless the window must close
		if !req.Close {
			// Done
			return
		}
		// Only when every model stopped: otherwise the window stays so that the user can see what happened
		if v := j.view(); v.State != "done" {
			// The window stays open
			j.mu.Lock()
			// Tell the page
			j.Closing = false
			// Release
			j.mu.Unlock()
			// Done
			return
		}
		// Record the close
		auditf(cfg, "action=close-window after=stop-vllm")
		// Give the page time to show the final state
		time.Sleep(closeDelay)
		// Close the window program (nil in tests)
		if s.quit != nil {
			// Say goodbye and end
			s.quit()
		}
	}()
	// Tell the page that the job runs
	writeJSON(w, http.StatusOK, map[string]any{"started": true, "job": j.view()})
}

// handleRollback restores the newest backup after the typed word (changing)
func (s *server) handleRollback(w http.ResponseWriter, r *http.Request) {
	// Read what the page sent
	var req struct {
		Word       string `json:"word"`       // the word the user typed
		AcceptLoad bool   `json:"acceptLoad"` // true when the user accepts that running work may be lost
	}
	// A request that cannot be read or carries the wrong word is refused
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Word != rollbackWord {
		// Answer "bad request"
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type the word " + rollbackWord + " to restore"})
		// Stop here
		return
	}
	// Only one change at a time; a second request is refused at once instead of freezing the page
	if !s.busy.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another change is running; wait until it finishes"})
		// Stop here
		return
	}
	// Release the change lock at the end
	defer s.busy.Unlock()
	// A model that loads or unloads must finish first
	if !s.modelRun.TryLock() {
		// Answer "conflict"
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a model is loading or unloading; wait until it finishes"})
		// Stop here
		return
	}
	// Release at the end
	defer s.modelRun.Unlock()
	// Copy the settings for a moment only, so that the page keeps refreshing while the change runs
	s.mu.Lock()
	// Take the copy
	cfg := s.cfg
	// Release at once
	s.mu.Unlock()
	// Collect the log for the page
	var buf bytes.Buffer
	// Run the same rollback as the command line
	code := rollbackLatest(cfg, req.AcceptLoad, &buf)
	// Send exit code and log
	writeJSON(w, http.StatusOK, map[string]any{"code": code, "log": buf.String()})
}

// handleLog answers with the last lines of the log file (read-only)
func (s *server) handleLog(w http.ResponseWriter, r *http.Request) {
	// Take the log path
	s.mu.Lock()
	// Copy the settings while holding the lock
	cfg := s.cfg
	// The log path
	path := cfg.LogFile
	// Release the lock
	s.mu.Unlock()
	// Open the log file without following a symbolic link
	f, err := openReadNoFollow(path)
	// Read only the end of it (a big log is never read whole)
	var data []byte
	// Only when it opened
	if err == nil {
		// Read the end
		data, err = readTail(f, logTailBytes)
		// Close it
		f.Close()
	}
	// Explain a log that cannot be read
	if err != nil {
		// A link in place of the log file is refused, and the text says so
		if isLinkError(err) {
			// Say what happened
			writeJSON(w, http.StatusOK, map[string]string{"log": "The log path is a symbolic link, which KslotFit does not follow: " + path})
			// Stop here
			return
		}
		// A missing file means no change was made yet
		if errors.Is(err, os.ErrNotExist) {
			// Say so
			writeJSON(w, http.StatusOK, map[string]string{"log": "no changes logged yet"})
			// Stop here
			return
		}
		// Any other problem is usually missing permission: say what happened and what to do
		writeJSON(w, http.StatusOK, map[string]string{"log": logUnreadableText(cfg, path)})
		// Stop here
		return
	}
	// Split the log into lines
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	// Keep only the last 200 lines
	if len(lines) > 200 {
		// Cut the older lines off
		lines = lines[len(lines)-200:]
	}
	// Send the lines
	writeJSON(w, http.StatusOK, map[string]string{"log": strings.Join(lines, "\n")})
}

// apiRoute is one address of the interface between the page and the program
type apiRoute struct {
	path     string           // the address
	changing bool             // true when it changes something (POST and the launch key); false when it only reads (GET and the launch key)
	handler  http.HandlerFunc // what answers it
}

// apiRoutes is the one list of interface addresses; the contract file api-contract.json must say the same (a test compares them)
func (s *server) apiRoutes() []apiRoute {
	// Reads first, then changes
	return []apiRoute{
		{"/api/state", false, s.handleState},              // current picture
		{"/api/compute", false, s.handleCompute},          // share of GPU time per workload
		{"/api/plan", false, s.handlePlan},                // the plan for typed sizes
		{"/api/advice", false, s.handleAdvice},            // would typed values change the number of slots
		{"/api/install-info", false, s.handleInstallInfo}, // prerequisites and machine check
		{"/api/log", false, s.handleLog},                  // change history
		{"/api/model-check", false, s.handleModelCheck},   // checks before a load or unload
		{"/api/install", true, s.handleInstall},           // install
		{"/api/settings", true, s.handleSettings},         // save settings
		{"/api/apply", true, s.handleApply},               // apply
		{"/api/rollback", true, s.handleRollback},         // rollback
		{"/api/model-load", true, s.handleModelLoad},      // load a model
		{"/api/model-unload", true, s.handleModelUnload},  // unload a model
		{"/api/model-force", true, s.handleModelForce},    // force load: the same rights as a load
		{"/api/model-stop", true, s.handleModelStop},      // stop models
		{"/api/quit", true, s.handleQuit},                 // close the window
	}
}

// routes connects every address of the window with its handler
func (s *server) routes() http.Handler {
	// Create the address table
	mux := http.NewServeMux()
	// The page itself
	mux.HandleFunc("/", s.guard(false, s.handleIndex))
	// The logos (fixed list of names)
	mux.HandleFunc("/assets/", s.guard(false, s.handleAsset))
	// The code and style of the page (fixed list of names)
	mux.HandleFunc("/ui/", s.guard(false, s.handleUI))
	// The Help page (read-only, same host check as every other address)
	mux.HandleFunc("/help", s.guard(false, s.handleHelp))
	// Every address of the interface, from the one list
	for _, r := range s.apiRoutes() {
		// Reads and changes get the same gate: host check, launch key and, for changes, POST
		mux.HandleFunc(r.path, s.guard(r.changing, r.handler))
	}
	// Return the table
	return mux
}

// runGUI starts the window and stays until the program is stopped with Ctrl+C
func runGUI(cfg Config, configPath, uiDir string) int {
	// UI work: check the folder first and say clearly that the window is in development mode
	if uiDir != "" {
		// A relative folder becomes a full path
		abs, err := filepath.Abs(uiDir)
		// A folder that cannot be resolved is refused
		if err == nil {
			// Use the full path
			uiDir = abs
		}
		// The folder and its files must pass the checks
		if err := checkUIDir(uiDir); err != nil {
			// Say why and stop; nothing is started
			fmt.Println(symbolFail + " --ui-dir refused: " + err.Error())
			// Report the refusal
			return exitRefused
		}
		// Warn: the page comes from this folder, not from the program
		fmt.Println(symbolWarn + " UI folder in use: " + uiDir + " (development mode; the page is read from this folder at every reload)")
	}
	// Check first that the port is free and suggest another one if not
	if free, suggestion := portFree(cfg.ListenAddress); !free {
		// Explain and stop without taking any port silently
		fmt.Println(symbolFail + " " + cfg.ListenAddress + " is in use. Suggested free address: " + orDash(suggestion) + " (set listenAddress in the settings)")
		// Report the refusal
		return exitRefused
	}
	// Create the secret for this run
	token, err := newToken()
	// Without a secret the window must not start
	if err != nil {
		// Show the problem
		fmt.Println(symbolFail + " cannot create the page secret: " + err.Error())
		// Report the error
		return exitError
	}
	// Leave the key for the launcher in a private file; this happens before the port opens, so the launcher finds it as soon as the window listens
	keyPath, keyErr := writeLaunchKey(token, isRoot())
	// Remember the file so that every way out removes it
	launchKeyPath = keyPath
	// Prepare the server data
	s := &server{cfg: cfg, configPath: configPath, token: token, uiDir: uiDir, quit: func() { fmt.Println("KslotFit window closed from the page"); exitWindow(exitOK) }}
	// Open the local port
	ln, err := net.Listen("tcp", cfg.ListenAddress)
	// A port that cannot be opened stops the window
	if err != nil {
		// Show the problem
		fmt.Println(symbolFail + " cannot open " + cfg.ListenAddress + ": " + err.Error())
		// Report the error
		return exitError
	}
	// Tell the user where to look; the key is shown only in a terminal window (a person reads it), never in a log file
	if stdoutIsTerminal() {
		// The address with the key after the # sign: the browser keeps that part to itself
		fmt.Println("KslotFit window: http://" + cfg.ListenAddress + "/#k=" + token + "  (this machine only; stop with Ctrl+C)")
	} else {
		// Without a terminal the launcher opens the window with the key
		fmt.Println("KslotFit window: http://" + cfg.ListenAddress + "  (this machine only; open it from the KslotFit icon)")
	}
	// A key file that could not be written only matters when no terminal shows the key
	if keyErr != nil {
		// Say what happened
		fmt.Println(symbolWarn + " the launch key could not be left for the launcher (" + keyErr.Error() + "); start from a terminal to see it")
	}
	// Say whether changes are possible in this run
	if isRoot() {
		// Started with sudo
		fmt.Println(symbolInfo + " running as root: install, settings and apply are possible in the window")
	} else {
		// Started as a normal user
		fmt.Println(symbolInfo + " not root: the window is read-only. Start with sudo to install, save settings or apply")
	}
	// Ctrl+C must not cut a running change in half: the first press waits, a second press forces
	stop := make(chan os.Signal, 2)
	// Listen for Ctrl+C and for a stop request from the system
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	// Watch the signals in the background
	go func() {
		// Remember whether the user was already warned
		warned := false
		// Handle every signal
		for range stop {
			// No change running: stop at once
			if s.busy.TryLock() {
				// Say goodbye and end the program
				fmt.Println("KslotFit window stopped")
				// End with success
				exitWindow(exitOK)
			}
			// A change is running and the user pressed twice: stop anyway and say what that means
			if warned {
				// Warn about the possible half-done change
				fmt.Println(symbolFail + " stopped during a change; check the state with: kslotfit report (newest backup is in " + cfg.BackupDir + ")")
				// End with an error
				exitWindow(exitError)
			}
			// First press during a change: explain and keep working
			warned = true
			// Tell the user what to do
			fmt.Println(symbolInfo + " a change is running. Stopping now could leave it half done. Wait for it to finish; press Ctrl+C again only to force.")
		}
	}()
	// Serve the page until the program is stopped
	// The server refuses slow or stuck connections: a header must arrive in 10 seconds and an idle connection ends after 2 minutes (no write limit, because an apply can take minutes)
	srv := &http.Server{Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	// Serve until the program is stopped
	if err := srv.Serve(ln); err != nil {
		// Show why the server ended
		fmt.Println(symbolFail + " window stopped: " + err.Error())
		// Report the error
		return exitError
	}
	// The server ended normally
	return exitOK
}
