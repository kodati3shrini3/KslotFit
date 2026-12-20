// Step H-3 (hardening, branch A, parts A2 to A4): the launch key
// Simple description: the window makes a random key at start and hands it to the launcher through a private file. The launcher puts it
// after the # sign of the address, so it never travels to the server; the page keeps it for its own tab and sends it with every call.
package main

import (
	"errors"        // errors builds the refusals
	"fmt"           // fmt builds messages
	"os"            // os works with files and the process owner
	"path/filepath" // filepath builds the key file path
	"regexp"        // regexp checks the shape of a key
	"strconv"       // strconv reads the numbers of the person who started sudo
	"syscall"       // syscall reads the owner of a folder
)

// launchKeyRootDir is where a window that runs as administrator leaves its key (a folder that only root owns)
var launchKeyRootDir = "/run/kslotfit"

// launchKeyName is the file name of the key
const launchKeyName = "window.key"

// launchKeyShape is what a key looks like: lowercase hexadecimal text of 16 to 128 characters
var launchKeyShape = regexp.MustCompile(`^[0-9a-f]{16,128}$`)

// launchKeyPath is the key file of this run (empty when none was written); the window removes it when it ends
var launchKeyPath string

// validKey tells whether a text has the shape of a key
func validKey(k string) bool {
	// Only the shape is checked here; the server compares the value itself in constant time
	return launchKeyShape.MatchString(k)
}

// launchKeyDir picks the folder for the key file: the root-only folder for an administrator window, the user's runtime folder otherwise
func launchKeyDir(root bool) (string, error) {
	// An administrator window uses the folder that only root owns
	if root {
		// That folder
		return launchKeyRootDir, nil
	}
	// A normal window uses the runtime folder of the user (a private folder in memory, emptied at logout)
	if base := os.Getenv("XDG_RUNTIME_DIR"); base != "" {
		// A folder of our own inside it
		return filepath.Join(base, "kslotfit"), nil
	}
	// Otherwise the cache folder of the user
	base, err := os.UserCacheDir()
	// Without any folder there is nowhere to leave the key
	if err != nil {
		// Report it
		return "", err
	}
	// A folder of our own inside it
	return filepath.Join(base, "kslotfit"), nil
}

// checkKeyDir makes sure the folder is a real folder (not a link), owned by this process and closed to everybody else
func checkKeyDir(dir string) error {
	// Look at the folder itself, without following a link
	st, err := os.Lstat(dir)
	// Report a problem
	if err != nil {
		// Report it
		return err
	}
	// It must be a plain folder
	if !st.IsDir() {
		// A link or a file is refused
		return fmt.Errorf("%s is not a plain folder", dir)
	}
	// Read the owner
	sys, ok := st.Sys().(*syscall.Stat_t)
	// It must be owned by the user this program runs as
	if !ok || int(sys.Uid) != os.Geteuid() {
		// Someone else's folder is refused
		return fmt.Errorf("%s is not owned by the user running KslotFit", dir)
	}
	// Nobody else may write into it
	if st.Mode().Perm()&0o022 != 0 {
		// A folder others can write to is refused
		return fmt.Errorf("%s can be written by others", dir)
	}
	// All good
	return nil
}

// writeLaunchKey leaves the key for the launcher in a private file and returns its path
func writeLaunchKey(key string, root bool) (string, error) {
	// A key of the wrong shape is a program error
	if !validKey(key) {
		// Refuse it
		return "", errors.New("the launch key has the wrong shape")
	}
	// The folder
	dir, err := launchKeyDir(root)
	// Report a problem
	if err != nil {
		// Report it
		return "", err
	}
	// The administrator folder is made 0755 and owned by root; a user's folder is private (0700)
	mode := os.FileMode(0o700)
	// The folder of an administrator window is open for reading, so that the person who started sudo can pass through it
	if root {
		// World can enter and look, only root writes
		mode = 0o755
	}
	// Create the folder when it is missing (an existing one is checked below)
	if err := os.MkdirAll(dir, mode); err != nil {
		// Report it
		return "", err
	}
	// Only a plain folder of this owner, closed to others, is used
	if err := checkKeyDir(dir); err != nil {
		// Report it
		return "", err
	}
	// The file
	path := filepath.Join(dir, launchKeyName)
	// A new file with a private mode; an old file or a link at that name is removed, never written through
	f, err := createFresh(path, 0o600)
	// Report a problem
	if err != nil {
		// Report it
		return "", err
	}
	// Write the key
	if _, err := f.WriteString(key + "\n"); err != nil {
		// Close and report
		f.Close()
		// Report it
		return "", err
	}
	// An administrator window hands the file to the person who started it with sudo, so only that person can read it
	if root {
		// The number that sudo leaves behind
		if uid, err := strconv.Atoi(os.Getenv("SUDO_UID")); err == nil && uid > 0 {
			// Change the owner of the open file (the group stays as it is)
			if err := f.Chown(uid, -1); err != nil {
				// Without it the launcher could not read the key: say so
				f.Close()
				// Report it
				return "", err
			}
		}
	}
	// Close the file
	if err := f.Close(); err != nil {
		// Report it
		return "", err
	}
	// Return the place
	return path, nil
}

// removeLaunchKey removes the key file of this run (best effort)
func removeLaunchKey(path string) {
	// Nothing to remove
	if path == "" {
		// Done
		return
	}
	// Remove the file itself
	_ = os.Remove(path)
}

// exitWindow removes the key file and ends the program (every way out of the window goes through here)
func exitWindow(code int) {
	// The key is of no use once the window is gone
	removeLaunchKey(launchKeyPath)
	// End the program
	os.Exit(code)
}

// stdoutIsTerminal tells whether the output goes to a terminal window (a person reads it) and not to a file
func stdoutIsTerminal() bool {
	// Look at the output
	fi, err := os.Stdout.Stat()
	// A terminal is a character device
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
