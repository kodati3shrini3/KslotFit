// Step G-3.6: kslotfit install and uninstall
// Simple description: shows what you must know before installing, asks you to
// type install or yes, and only then creates the settings file and folders.
// It never touches the cluster.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"bufio"         // bufio reads the typed word from the terminal
	"encoding/json" // json writes the settings file
	"errors"        // errors builds refusal messages
	"fmt"           // fmt prints the dialog
	"io"            // io is where the dialog is read from and printed to
	"os"            // os creates folders and files
	"path/filepath" // filepath finds the folder of a file
	"regexp"        // regexp finds the language setting in the settings file
	"strings"       // strings trims the typed word
)

// installBinPath is where install places the kslotfit program; tests replace it
var installBinPath = "/usr/local/bin/kslotfit"

// installWord is the word the user must type to install
const installWord = "install"

// Notice is one line of the prerequisites dialog
type Notice struct {
	Level string `json:"level"` // "warning" (red warning symbol) or "info" (information symbol)
	Text  string `json:"text"`  // what the user must know
}

// installNotices returns the prerequisites shown before installing (English: the window translates them itself)
func installNotices(cfg Config) []Notice { return installNoticesIn(cfg, "en") }

// installNoticesIn returns the prerequisites in a language (the terminal uses the language chosen at install)
func installNoticesIn(cfg Config, lang string) []Notice {
	// Return the fixed list: warnings first, then information
	return []Notice{
		{"warning", tr(lang, "sudo (root) is required to install KslotFit and to apply a change")},                                                 // root prerequisite
		{"warning", tr(lang, "Applying a change restarts the NVIDIA device plugin; use a maintenance window")},                                     // official recommendation
		{"warning", tr(lang, "There is no memory or fault isolation between GPU slots; one pod can starve another")},                               // official limitation
		{"warning", tr(lang, "More slots do not give more compute")},                                                                               // official limitation
		{"warning", tr(lang, "GPU pods may restart during a change; KslotFit detects it and rolls back, but cannot undo a restart")},               // honest limit
		{"info", tr(lang, "Linux on arm64 or amd64")},                                                                                              // platform
		{"info", tr(lang, "Kubernetes with the NVIDIA GPU Operator and a time-slicing ConfigMap")},                                                 // cluster prerequisite
		{"info", tr(lang, "kubectl with cluster access, and nvidia-smi")},                                                                          // tools
		{"info", trf(lang, "At least 1 NVIDIA GPU and a memory pool of %.0f GiB or more", cfg.MinPoolGiB)},                                         // size prerequisite
		{"info", trf(lang, "A browser for the window; address %s (local only)", cfg.ListenAddress)},                                                // GUI prerequisite
		{"info", tr(lang, "KslotFit reads no Secrets. Installing does not touch the cluster")},                                                     // reassurance
		{"info", tr(lang, "Install also adds the KslotFit icon: in the application menu and on the desktop of the user who started it with sudo")}, // icon
		{"info", tr(lang, "Uninstall: 'kslotfit uninstall --confirm' (also removes the icon). The cluster keeps its last value")},                  // plug and play
	}
}

// doInstall creates the settings file and folders and copies the program (English steps; the window translates them itself and the language is not changed)
func doInstall(cfg Config, configPath string) ([]string, error) {
	// English texts, and the language setting stays as it is
	return doInstallIn(cfg, configPath, "en", false)
}

// langKeyRe finds the language setting inside a settings file
var langKeyRe = regexp.MustCompile(`"language"\s*:\s*"[^"]*"`)

// setLanguageInFile changes only the language setting of an existing settings file and keeps every other byte (order, other values)
func setLanguageInFile(path, lang string) error {
	// Read the file
	data, err := os.ReadFile(path)
	// Report a read problem
	if err != nil {
		// Return it
		return err
	}
	// The new text
	var out string
	// The file already has the setting: replace its value
	if langKeyRe.Match(data) {
		// Replace only the value
		out = langKeyRe.ReplaceAllLiteralString(string(data), `"language": "`+lang+`"`)
	} else {
		// Add the setting before the closing brace
		t := strings.TrimRight(string(data), " \t\r\n")
		// A settings file is one JSON object
		if !strings.HasSuffix(t, "}") {
			// Not a settings file: refuse to touch it
			return errors.New("the settings file does not end with a closing brace")
		}
		// The text before the closing brace
		body := strings.TrimRight(strings.TrimSuffix(t, "}"), " \t\r\n")
		// An empty object needs no comma
		sep := ",\n  "
		// Check for an empty object
		if strings.HasSuffix(body, "{") {
			// First setting
			sep = "\n  "
		}
		// Put it together
		out = body + sep + `"language": "` + lang + `"` + "\n}\n"
	}
	// The result must still be valid JSON, or the file stays as it was
	if !json.Valid([]byte(out)) {
		// Refuse
		return errors.New("the settings file would not be valid JSON")
	}
	// Write to a temporary file first so that a half-written file is never used
	tmp := path + ".new"
	// The settings hold no secrets, so everyone may read them
	if err := os.WriteFile(tmp, []byte(out), 0o644); err != nil {
		// Return the problem
		return err
	}
	// Move the finished file into place in one step
	return os.Rename(tmp, path)
}

// doInstallIn is doInstall with the steps written in a language; saveLang says that cfg.Language was chosen now and must be kept in the settings file
func doInstallIn(cfg Config, configPath, lang string, saveLang bool) ([]string, error) {
	// Installing needs root because it writes to system folders
	if !isRoot() {
		// Refuse with the reason
		return nil, errors.New(tr(lang, "install needs root: start KslotFit with sudo"))
	}
	// Collect what was done for the user
	var done []string
	// Create the folder of the settings file
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		// Return the problem
		return done, fmt.Errorf("%s: %w", tr(lang, "cannot create settings folder"), err)
	}
	// Write the settings file only when none exists, so existing settings are never lost
	if _, err := os.Stat(configPath); errors.Is(err, os.ErrNotExist) {
		// Save the current (default) settings
		if err := saveConfig(cfg, configPath); err != nil {
			// Return the problem
			return done, err
		}
		// Remember the step
		done = append(done, trf(lang, "settings file created: %s", configPath))
	} else {
		// Remember that the file was kept
		done = append(done, trf(lang, "settings file kept as it is: %s", configPath))
		// A language chosen now is the only change to an existing file
		if saveLang {
			// Change just that value
			if err := setLanguageInFile(configPath, cfg.Language); err != nil {
				// Return the problem
				return done, fmt.Errorf("%s: %w", tr(lang, "cannot save the language in the settings file"), err)
			}
			// Remember the step
			done = append(done, trf(lang, "language saved in the settings file: %s", cfg.Language))
		}
	}
	// Create the backup folder so that only root can enter it
	if err := os.MkdirAll(cfg.BackupDir, 0o700); err != nil {
		// Return the problem
		return done, fmt.Errorf("%s: %w", tr(lang, "cannot create backup folder"), err)
	}
	// Remember the step
	done = append(done, trf(lang, "backup folder ready (root-only): %s", cfg.BackupDir))
	// Create the log folder
	if err := os.MkdirAll(filepath.Dir(cfg.LogFile), 0o750); err != nil {
		// Return the problem
		return done, fmt.Errorf("%s: %w", tr(lang, "cannot create log folder"), err)
	}
	// Remember the step
	done = append(done, trf(lang, "log folder ready: %s", filepath.Dir(cfg.LogFile)))
	// Give the log to the log group so that normal users in that group can read it
	if cfg.LogGroup != "" {
		// Try it and report the result in plain words
		if note := shareLogWithGroupIn(cfg, lang); note != "" {
			// Not shared: the installation goes on, the note says what to do
			done = append(done, trf(lang, "log not shared: %s", note))
		} else {
			// Shared
			done = append(done, trf(lang, "log shared with the group %s (read only)", cfg.LogGroup))
		}
	}
	// Find the program that is running right now
	self, err := os.Executable()
	// Without its path the program cannot be copied
	if err != nil {
		// Return the problem
		return done, fmt.Errorf("%s: %w", tr(lang, "cannot find the running program"), err)
	}
	// Copy only when the program does not already run from the install place
	if self != installBinPath {
		// Read the running program
		data, err := os.ReadFile(self)
		// Return a read problem
		if err != nil {
			// Return the problem
			return done, fmt.Errorf("%s: %w", tr(lang, "cannot read the running program"), err)
		}
		// Write the copy next to the target first so that a half-written file is never used
		tmp := installBinPath + ".new"
		// Write the copy as a program everyone may run
		if err := os.WriteFile(tmp, data, 0o755); err != nil {
			// Return the problem
			return done, fmt.Errorf("%s: %w", tr(lang, "cannot write the program"), err)
		}
		// Move the finished copy into place in one step
		if err := os.Rename(tmp, installBinPath); err != nil {
			// Return the problem
			return done, fmt.Errorf("%s: %w", tr(lang, "cannot place the program"), err)
		}
	}
	// Remember the step
	done = append(done, trf(lang, "program ready: %s", installBinPath))
	// Add the launcher, the icon, the menu entry and the desktop icon (a problem there is only a warning)
	done = append(done, installDesktopIn(cfg, lang)...)
	// Everything is installed
	return done, nil
}

// saveConfig writes the settings as readable JSON
func saveConfig(cfg Config, path string) error {
	// Check the values first so that a broken file is never written
	if err := cfg.validate(); err != nil {
		// Return the problem
		return err
	}
	// Turn the settings into readable JSON
	data, err := json.MarshalIndent(cfg, "", "  ")
	// Return a build problem
	if err != nil {
		// Return the problem
		return err
	}
	// Write to a temporary file first so that a half-written file is never used
	tmp := path + ".new"
	// The settings hold no secrets, so everyone may read them
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		// Return the problem
		return fmt.Errorf("cannot write settings: %w", err)
	}
	// Move the finished file into place in one step
	if err := os.Rename(tmp, path); err != nil {
		// Return the problem
		return fmt.Errorf("cannot place settings: %w", err)
	}
	// The settings are saved
	return nil
}

// installTerminal is the install dialog for the terminal: first the language, then everything in that language
func installTerminal(cfg Config, configPath string, in io.Reader, out io.Writer) int {
	// One reader for every answer (a second reader would lose input that the first one already read)
	rd := bufio.NewReader(in)
	// Ask for the language first, so that everything after it is written in that language
	lang := askLanguage(cfg, rd, out)
	// The chosen language is kept in the settings (the log file follows it)
	cfg.Language = lang
	// Print the title
	fmt.Fprintln(out, tr(lang, "KslotFit install - please read everything before you continue"))
	// Print every prerequisite with its symbol
	for _, n := range installNoticesIn(cfg, lang) {
		// Warnings get a red warning symbol
		if n.Level == "warning" {
			// Print the red symbol and the text
			fmt.Fprintf(out, "\033[31m%s\033[0m %s\n", symbolWarn, n.Text)
		} else {
			// Information gets the information symbol
			fmt.Fprintf(out, "%s %s\n", symbolInfo, n.Text)
		}
	}
	// Print the machine checklist
	fmt.Fprintln(out, tr(lang, "Machine check:"))
	// Run the checklist and remember whether it passed
	checks := runPreflightIn(cfg, false, lang)
	// Print every line of the checklist
	printChecksIn(out, checks, lang)
	// Cluster warnings do not stop the installation
	ok := installChecksPass(checks)
	// A machine below the minimum requirements is not installed
	if !ok {
		// Explain and stop
		fmt.Fprintln(out, symbolFail+" "+tr(lang, "this machine does not meet the minimum requirements. Nothing was installed."))
		// Report the refusal
		return exitRefused
	}
	// Something failed that is only a warning: say what to do
	if !checksPass(checks) {
		// One plain sentence
		fmt.Fprintln(out, symbolWarn+" "+tr(lang, "cluster checks are warnings only: start the cluster before you change slots"))
	}
	// Installing needs root
	if !isRoot() {
		// Explain and stop
		fmt.Fprintln(out, symbolFail+" "+tr(lang, "install needs root: start it with sudo. Nothing was installed."))
		// Report the refusal
		return exitRefused
	}
	// Ask for the typed word (the word itself stays English in every language, because the program compares it exactly)
	// Show both accepted answers in the three languages
	fmt.Fprintln(out, symbolInfo+" Accepted / Zulässig / Accepté: install, yes")
	fmt.Fprint(out, trf(lang, "Type %s and press Enter to install (anything else cancels):", installWord)+" ")
	// Read one line from the terminal
	line, _ := rd.ReadString('\n')
	// Anything but install or yes cancels
	if answer := strings.TrimSpace(line); answer != installWord && answer != "yes" {
		// Explain and stop
		fmt.Fprintln(out, symbolInfo+" "+tr(lang, "cancelled. Nothing was installed."))
		// Report the refusal
		return exitRefused
	}
	// Do the installation (the chosen language is saved in the settings file)
	done, err := doInstallIn(cfg, configPath, lang, true)
	// Print what was done
	for _, d := range done {
		// A warning line gets the warning symbol, every other step the pass symbol
		if strings.HasPrefix(d, warnPrefix(lang)) {
			// Show it as a warning
			fmt.Fprintln(out, symbolWarn+" "+strings.TrimPrefix(d, warnPrefix(lang)))
		} else {
			// One line per step
			fmt.Fprintln(out, symbolPass+" "+d)
		}
	}
	// Report a problem
	if err != nil {
		// Show it
		fmt.Fprintln(out, symbolFail+" "+err.Error())
		// Report the error
		return exitError
	}
	// Print the happy end
	fmt.Fprintln(out, symbolPass+" "+tr(lang, "KslotFit is installed. The cluster was not touched."))
	// Nothing went wrong
	return exitOK
}

// warnPrefix is how a warning step starts in a language (the step list marks warnings with this word and a colon)
func warnPrefix(lang string) string {
	// The translated word followed by a colon and a space
	return tr(lang, "warning") + ": "
}

// askLanguage asks which language to use and returns its code; the answer must be typed, Enter alone asks again
func askLanguage(cfg Config, rd *bufio.Reader, out io.Writer) string {
	// The choices
	langs := msgLanguages()
	// Only English exists: nothing to ask
	if len(langs) == 1 {
		// English
		return "en"
	}
	// Used only when the input ends: the default is the language that is set now
	def := knownLang(cfg.Language)
	// Ask until there is an answer
	for {
		// The question in the languages themselves, with the number of each
		fmt.Fprintln(out, "Language / Sprache / Langue:")
		// One line per language
		for i, l := range langs {
			// Print the choice
			fmt.Fprintf(out, "  %d  %s\n", i+1, l.Name)
		}
		// Ask
		// The instruction in the three languages
		fmt.Fprintln(out, "Type the number, then press Enter / Zahl eingeben, dann Enter / Tapez le numéro, puis Entrée")
		// The answer mark
		fmt.Fprint(out, "> ")
		// Read the answer
		line, err := rd.ReadString('\n')
		// Understand it
		if code, ok := pickLanguage(line, def); ok && strings.TrimSpace(line) != "" {
			// Chosen
			return code
		}
		// No more input: the default
		if err != nil {
			// The default
			return def
		}
	}
}

// uninstall removes the settings file, the installed program and the icon files, and keeps backups and logs
func uninstall(configPath string, out io.Writer) int {
	// Uninstalling needs root because it removes system files
	if !isRoot() {
		// Explain and stop
		fmt.Fprintln(out, symbolFail+" uninstall needs root: start it with sudo. Nothing was removed.")
		// Report the refusal
		return exitRefused
	}
	// Remove the files one by one: settings, program, launcher, icon, menu entry and desktop icon
	for _, p := range append([]string{configPath, installBinPath}, desktopFilesToRemove()...) {
		// Remove the file; a file that is already gone is fine
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			// Show a real problem
			fmt.Fprintln(out, symbolFail+" cannot remove "+p+": "+err.Error())
			// Report the error
			return exitError
		}
		// Say that the file is gone
		fmt.Fprintln(out, symbolPass+" removed: "+p)
	}
	// Remind the user what stays
	fmt.Fprintln(out, symbolInfo+" backups and logs were kept. The cluster keeps its last replicas value.")
	// Nothing went wrong
	return exitOK
}
