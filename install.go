// Step G-3.6: kslotfit install and uninstall
// Simple description: shows what you must know before installing, asks you to
// type the word install, and only then creates the settings file and folders.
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

// installNotices returns the prerequisites shown before installing
func installNotices(cfg Config) []Notice {
	// Return the fixed list: warnings first, then information
	return []Notice{
		{"warning", "sudo (root) is required to install KslotFit and to apply a change"},                                                 // root prerequisite
		{"warning", "Applying a change restarts the NVIDIA device plugin; use a maintenance window"},                                     // official recommendation
		{"warning", "There is no memory or fault isolation between GPU slots; one pod can starve another"},                               // official limitation
		{"warning", "More slots do not give more compute"},                                                                               // official limitation
		{"warning", "GPU pods may restart during a change; KslotFit detects it and rolls back, but cannot undo a restart"},               // honest limit
		{"info", "Linux on arm64 or amd64"},                                                                                              // platform
		{"info", "Kubernetes with the NVIDIA GPU Operator and a time-slicing ConfigMap"},                                                 // cluster prerequisite
		{"info", "kubectl with cluster access, and nvidia-smi"},                                                                          // tools
		{"info", fmt.Sprintf("At least 1 NVIDIA GPU and a memory pool of %.0f GiB or more", cfg.MinPoolGiB)},                             // size prerequisite
		{"info", "A browser for the window; address " + cfg.ListenAddress + " (local only)"},                                             // GUI prerequisite
		{"info", "KslotFit reads no Secrets. Installing does not touch the cluster"},                                                     // reassurance
		{"info", "Install also adds the KslotFit icon: in the application menu and on the desktop of the user who started it with sudo"}, // icon
		{"info", "Uninstall: 'kslotfit uninstall --confirm' (also removes the icon). The cluster keeps its last value"},                  // plug and play
	}
}

// doInstall creates the settings file and folders and copies the program
func doInstall(cfg Config, configPath string) ([]string, error) {
	// Installing needs root because it writes to system folders
	if !isRoot() {
		// Refuse with the reason
		return nil, errors.New("install needs root: start KslotFit with sudo")
	}
	// Collect what was done for the user
	var done []string
	// Create the folder of the settings file
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		// Return the problem
		return done, fmt.Errorf("cannot create settings folder: %w", err)
	}
	// Write the settings file only when none exists, so existing settings are never lost
	if _, err := os.Stat(configPath); errors.Is(err, os.ErrNotExist) {
		// Save the current (default) settings
		if err := saveConfig(cfg, configPath); err != nil {
			// Return the problem
			return done, err
		}
		// Remember the step
		done = append(done, "settings file created: "+configPath)
	} else {
		// Remember that the file was kept
		done = append(done, "settings file kept as it is: "+configPath)
	}
	// Create the backup folder so that only root can enter it
	if err := os.MkdirAll(cfg.BackupDir, 0o700); err != nil {
		// Return the problem
		return done, fmt.Errorf("cannot create backup folder: %w", err)
	}
	// Remember the step
	done = append(done, "backup folder ready (root-only): "+cfg.BackupDir)
	// Create the log folder
	if err := os.MkdirAll(filepath.Dir(cfg.LogFile), 0o750); err != nil {
		// Return the problem
		return done, fmt.Errorf("cannot create log folder: %w", err)
	}
	// Remember the step
	done = append(done, "log folder ready: "+filepath.Dir(cfg.LogFile))
	// Give the log to the log group so that normal users in that group can read it
	if cfg.LogGroup != "" {
		// Try it and report the result in plain words
		if note := shareLogWithGroup(cfg); note != "" {
			// Not shared: the installation goes on, the note says what to do
			done = append(done, "log not shared: "+note)
		} else {
			// Shared
			done = append(done, "log shared with the group "+cfg.LogGroup+" (read only)")
		}
	}
	// Find the program that is running right now
	self, err := os.Executable()
	// Without its path the program cannot be copied
	if err != nil {
		// Return the problem
		return done, fmt.Errorf("cannot find the running program: %w", err)
	}
	// Copy only when the program does not already run from the install place
	if self != installBinPath {
		// Read the running program
		data, err := os.ReadFile(self)
		// Return a read problem
		if err != nil {
			// Return the problem
			return done, fmt.Errorf("cannot read the running program: %w", err)
		}
		// Write the copy next to the target first so that a half-written file is never used
		tmp := installBinPath + ".new"
		// Write the copy as a program everyone may run
		if err := os.WriteFile(tmp, data, 0o755); err != nil {
			// Return the problem
			return done, fmt.Errorf("cannot write the program: %w", err)
		}
		// Move the finished copy into place in one step
		if err := os.Rename(tmp, installBinPath); err != nil {
			// Return the problem
			return done, fmt.Errorf("cannot place the program: %w", err)
		}
	}
	// Remember the step
	done = append(done, "program ready: "+installBinPath)
	// Add the launcher, the icon, the menu entry and the desktop icon (a problem there is only a warning)
	done = append(done, installDesktop(cfg)...)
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

// installTerminal is the install dialog for the terminal
func installTerminal(cfg Config, configPath string, in io.Reader, out io.Writer) int {
	// Print the title
	fmt.Fprintln(out, "KslotFit install - please read everything before you continue")
	// Print every prerequisite with its symbol
	for _, n := range installNotices(cfg) {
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
	fmt.Fprintln(out, "Machine check:")
	// Run the checklist and remember whether it passed
	ok := printChecks(out, runPreflight(cfg, false))
	// A machine below the minimum requirements is not installed
	if !ok {
		// Explain and stop
		fmt.Fprintln(out, symbolFail+" this machine does not meet the minimum requirements. Nothing was installed.")
		// Report the refusal
		return exitRefused
	}
	// Installing needs root
	if !isRoot() {
		// Explain and stop
		fmt.Fprintln(out, symbolFail+" install needs root: start it with sudo. Nothing was installed.")
		// Report the refusal
		return exitRefused
	}
	// Ask for the typed word
	fmt.Fprint(out, "Type "+installWord+" and press Enter to install (anything else cancels): ")
	// Read one line from the terminal
	line, _ := bufio.NewReader(in).ReadString('\n')
	// Anything but the exact word cancels
	if strings.TrimSpace(line) != installWord {
		// Explain and stop
		fmt.Fprintln(out, symbolInfo+" cancelled. Nothing was installed.")
		// Report the refusal
		return exitRefused
	}
	// Do the installation
	done, err := doInstall(cfg, configPath)
	// Print what was done
	for _, d := range done {
		// A warning line gets the warning symbol, every other step the pass symbol
		if strings.HasPrefix(d, "warning: ") {
			// Show it as a warning
			fmt.Fprintln(out, symbolWarn+" "+strings.TrimPrefix(d, "warning: "))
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
	fmt.Fprintln(out, symbolPass+" KslotFit is installed. The cluster was not touched.")
	// Nothing went wrong
	return exitOK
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
