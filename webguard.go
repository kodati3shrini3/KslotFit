// Step H-1 (hardening, branch D and B): checks that a settings save from the web page may not make
// Simple description: three small safety checks for the local window: a constant-time compare of the page secret, a list of
// settings that the web page may no longer change (programs and paths that the root window uses), and a rule for the log group.
package main

import (
	"crypto/subtle" // subtle compares two secrets in the same time whatever they hold
	"errors"        // errors builds the plain refusal texts
	"strconv"       // strconv reads the group number
)

// tokenOK tells whether the secret that came with a request is the secret of this window
func tokenOK(got, want string) bool {
	// An empty secret on the window side never matches (a window must always have one)
	if want == "" {
		// Refuse
		return false
	}
	// Compare in constant time so that the time taken tells nothing about the secret
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// fileOnlySetting is one setting that only the settings file may change, not the web page
type fileOnlySetting struct {
	name string                // the setting name as shown to the user
	get  func(c Config) string // reads the value from a settings record
}

// fileOnlySettings are the programs and places that the window uses as root: a value sent through the web page could
// make root run a program of someone's choice or write into a system file, so only the settings file (root only) may change them
var fileOnlySettings = []fileOnlySetting{
	{"listenAddress", func(c Config) string { return c.ListenAddress }}, // the address the window listens on
	{"backupDir", func(c Config) string { return c.BackupDir }},         // the folder for ConfigMap backups
	{"logFile", func(c Config) string { return c.LogFile }},             // the log file that root reads and appends to
	{"kubectlPath", func(c Config) string { return c.KubectlPath }},     // the kubectl program that root runs
	{"nvidiaSmiPath", func(c Config) string { return c.NvidiaSmiPath }}, // the nvidia-smi program that root runs
	{"language", func(c Config) string { return c.Language }},           // the language of the log file (chosen at install)
	{"vllmLockFile", func(c Config) string { return c.VllmLockFile }},   // the lock file that root opens, makes world-writable and gives to a user
}

// checkWebSettings refuses a save from the web page that changes a file-only setting or picks a system group for the log
func checkWebSettings(old, next Config) error {
	// Look at every file-only setting
	for _, s := range fileOnlySettings {
		// The same value is fine (the form sends every value back); a different value is refused
		if s.get(old) != s.get(next) {
			// Say what to do instead
			return errors.New(s.name + " cannot be changed from the window. Change it in the settings file as administrator, then start KslotFit again")
		}
	}
	// A changed log group must not be a system group (its members would get to read the log by accident)
	if next.LogGroup != "" && next.LogGroup != old.LogGroup {
		// Look the group up
		if g, err := lookupGroup(next.LogGroup); err == nil {
			// Read its number
			if id, e := strconv.Atoi(g.Gid); e != nil || id < 1000 {
				// Refuse
				return errors.New("logGroup must be an ordinary group (number 1000 or higher), not a system group")
			}
		}
	}
	// Everything the web page may change passed
	return nil
}
