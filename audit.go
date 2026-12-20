// audit.go writes one line per important action of the window to the log file, so that every stop, load, close and settings change can be traced
package main

import (
	"encoding/json" // encoding/json turns settings into comparable maps
	"fmt"           // fmt builds the lines
	"os"            // os opens the log file and reads the user name
	"path/filepath" // path/filepath finds the log folder
	"reflect"       // reflect compares two setting values
	"sort"          // sort puts the changed settings in a fixed order
	"strings"       // strings joins the parts
	"syscall"       // syscall names the flag that refuses a symbolic link
	"time"          // time stamps every line
)

// auditUser names who runs the window: the person who started it with sudo, else the account itself
func auditUser() string {
	// sudo leaves the name of the person in SUDO_USER
	if u := os.Getenv("SUDO_USER"); u != "" {
		// That person
		return u
	}
	// Started as root without sudo, or as a normal user
	if isRoot() {
		// The administrator account
		return "root"
	}
	// A normal user
	return "user"
}

// auditf adds one time-stamped AUDIT line to the log file of the settings (the same file that Apply and Rollback write to)
func auditf(cfg Config, format string, args ...any) error {
	// Create the log folder when it is missing
	if err := os.MkdirAll(filepath.Dir(cfg.LogFile), 0o750); err != nil {
		// Report the problem
		return fmt.Errorf("cannot create log folder: %w", err)
	}
	// Open the log file for adding lines at the end
	f, err := os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0o640)
	// Without it nothing can be recorded
	if err != nil {
		// Report the problem
		return fmt.Errorf("cannot open log file: %w", err)
	}
	// Close it at the end
	defer f.Close()
	// Share the log with the log group (a failure only means the log stays root-only)
	shareLogWithGroup(cfg)
	// One line: time, the word AUDIT, who, and what
	_, err = fmt.Fprintf(f, "%s AUDIT user=%s %s\n", time.Now().Format("2006-01-02 15:04:05"), auditUser(), fmt.Sprintf(format, args...))
	// Report a failed write
	return err
}

// settingsDiff lists what differs between two settings as "name: old -> new", sorted by name (empty when nothing differs)
func settingsDiff(oldCfg, newCfg Config) string {
	// Both settings as plain maps (the names are the names of the settings file)
	a, b := map[string]any{}, map[string]any{}
	// Old
	if d, err := json.Marshal(oldCfg); err == nil {
		// Read it back as a map
		json.Unmarshal(d, &a)
	}
	// New
	if d, err := json.Marshal(newCfg); err == nil {
		// Read it back as a map
		json.Unmarshal(d, &b)
	}
	// The differences
	var parts []string
	// Look at every setting
	for k, v := range b {
		// Changed
		if !reflect.DeepEqual(a[k], v) {
			// Old and new value
			parts = append(parts, fmt.Sprintf("%s: %v -> %v", k, a[k], v))
		}
	}
	// A fixed order
	sort.Strings(parts)
	// One text
	return strings.Join(parts, "; ")
}
