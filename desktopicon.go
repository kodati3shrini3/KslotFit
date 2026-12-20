// Step G-6.1: desktop icon, menu entry and launcher as part of the install
// Simple description: the install also places the KslotFit icon, its menu entry and
// a launcher, and puts the icon on the desktop of the user who started it with sudo.
// Uninstall removes them again. None of this touches the cluster.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"embed"         // embed keeps the icon files inside the program
	"errors"        // errors recognises a missing file
	"net"           // net splits the port from the listen address
	"os"            // os writes files
	"os/user"       // user finds the home folder of the person who used sudo
	"path/filepath" // filepath builds paths
	"strconv"       // strconv turns user ids into numbers
	"strings"       // strings fills in the placeholders
)

// desktopFiles holds the icon, the menu entry and the launcher, stored inside the program
//
//go:embed desktop/kslotfit.svg desktop/kslotfit.desktop desktop/kslotfit-launcher.sh
var desktopFiles embed.FS

// iconDir and menuDir are the system folders for icons and menu entries; tests replace them
var (
	iconDir = "/usr/share/icons/hicolor/scalable/apps" // where the icon goes
	menuDir = "/usr/share/applications"                // where the menu entry goes
)

// desktopUser is the person whose desktop gets the icon
type desktopUser struct {
	Name string // login name
	Home string // home folder
	UID  int    // user id
	GID  int    // group id
}

// lookupDesktopUser finds the person who started KslotFit with sudo; tests replace it
var lookupDesktopUser = realLookupDesktopUser

// trustDesktopIcon lets the desktop launch the icon without asking; tests replace it
var trustDesktopIcon = realTrustDesktopIcon

// refreshIconCaches asks the system to notice the new icon and menu entry; tests replace it
var refreshIconCaches = realRefreshIconCaches

// realLookupDesktopUser reads the name that sudo left in SUDO_USER and finds that user's home folder
func realLookupDesktopUser() (desktopUser, error) {
	// sudo names the person who started the program
	name := os.Getenv("SUDO_USER")
	// Without that name (a real root login) there is no desktop to put the icon on
	if name == "" || name == "root" {
		// Explain what to do
		return desktopUser{}, errors.New("started as plain root: log in as yourself and start with sudo to get the desktop icon")
	}
	// Look the person up
	u, err := user.Lookup(name)
	// A person that cannot be found gets no icon
	if err != nil {
		// Return the problem
		return desktopUser{}, err
	}
	// The ids come as text
	uid, err1 := strconv.Atoi(u.Uid)
	// The group id too
	gid, err2 := strconv.Atoi(u.Gid)
	// A broken id gets no icon
	if err1 != nil || err2 != nil {
		// Return the problem
		return desktopUser{}, errors.New("cannot read the user ids of " + name)
	}
	// Return the person
	return desktopUser{Name: name, Home: u.HomeDir, UID: uid, GID: gid}, nil
}

// realTrustDesktopIcon marks the icon as trusted, as that user, so that a double-click launches it
func realTrustDesktopIcon(u desktopUser, path string) error {
	// Run gio as the user, with the user's own session bus so that the desktop notices it
	_, err := execRun(10, "runuser", "-u", u.Name, "--", "env", "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/"+strconv.Itoa(u.UID)+"/bus", "gio", "set", path, "metadata::trusted", "true")
	// Return the result
	return err
}

// realRefreshIconCaches updates the icon cache and the menu database (a missing tool is fine)
func realRefreshIconCaches() {
	// The icon cache of the system theme
	execRun(20, "gtk-update-icon-cache", "-f", "-t", "/usr/share/icons/hicolor")
	// The menu database
	execRun(20, "update-desktop-database", menuDir)
}

// launcherPath is where the launcher goes: next to the installed program
func launcherPath() string {
	// Same folder as the program
	return filepath.Join(filepath.Dir(installBinPath), "kslotfit-launcher.sh")
}

// desktopIconPath is the place of the icon on the desktop of that user
func desktopIconPath(u desktopUser) string {
	// The Desktop folder in the home folder
	return filepath.Join(u.Home, "Desktop", "kslotfit.desktop")
}

// writeEmbedded writes one embedded file with the placeholders filled in, in one step
func writeEmbedded(name, dest string, mode os.FileMode, repl map[string]string) error {
	// Read the stored file
	data, err := desktopFiles.ReadFile("desktop/" + name)
	// Return a read problem
	if err != nil {
		// Return the problem
		return err
	}
	// Fill in every placeholder
	text := string(data)
	// One by one
	for k, v := range repl {
		// Replace all occurrences
		text = strings.ReplaceAll(text, k, v)
	}
	// Make sure the folder exists
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		// Return the problem
		return err
	}
	// Write next to the target first so that a half-written file is never used
	tmp := dest + ".new"
	// Create it fresh: a file or link that someone left at that name is removed, never written through
	f, err := createFresh(tmp, mode)
	// Return a create problem
	if err != nil {
		// Return the problem
		return err
	}
	// Write the text
	if _, err := f.WriteString(text); err != nil {
		// Close and return the problem
		f.Close()
		// Return it
		return err
	}
	// Set the permissions again on the open file, because a umask may have removed some
	if err := f.Chmod(mode); err != nil {
		// Close and return the problem
		f.Close()
		// Return it
		return err
	}
	// Close the file
	if err := f.Close(); err != nil {
		// Return the problem
		return err
	}
	// Move the finished file into place in one step
	return os.Rename(tmp, dest)
}

// installDesktop places launcher, icon, menu entry and the desktop icon; a problem is a warning and never stops the install
func installDesktop(cfg Config) []string { return installDesktopIn(cfg, "en") }

// installDesktopIn is installDesktop with the steps written in a language
func installDesktopIn(cfg Config, lang string) []string {
	// What was done, for the user
	var done []string
	// The port in the listen address (the launcher looks for it)
	_, port, err := net.SplitHostPort(cfg.ListenAddress)
	// A strange address falls back to the default port
	if err != nil {
		// The default port
		port = "8762"
	}
	// The words that the stored files contain
	repl := map[string]string{"{{BIN}}": installBinPath, "{{LAUNCHER}}": launcherPath(), "{{URL}}": "http://" + cfg.ListenAddress, "{{PORT}}": port}
	// The system files: name in the program, place on disk, permissions, description
	for _, f := range []struct {
		name, dest, what string
		mode             os.FileMode
	}{
		{"kslotfit-launcher.sh", launcherPath(), "launcher ready: %s", 0o755},                           // the script that starts the window
		{"kslotfit.svg", filepath.Join(iconDir, "kslotfit.svg"), "icon ready: %s", 0o644},               // the icon
		{"kslotfit.desktop", filepath.Join(menuDir, "kslotfit.desktop"), "menu entry ready: %s", 0o644}, // the application menu entry
	} {
		// Write it
		if err := writeEmbedded(f.name, f.dest, f.mode, repl); err != nil {
			// A problem is only a warning
			done = append(done, warnPrefix(lang)+trf(lang, "cannot write %s: %s", f.dest, err.Error()))
		} else {
			// Remember the step
			done = append(done, trf(lang, f.what, f.dest))
		}
	}
	// Tell the system about the new icon and entry
	refreshIconCaches()
	// The desktop icon belongs to the person who used sudo
	u, err := lookupDesktopUser()
	// Without that person there is no desktop icon
	if err != nil {
		// Explain
		return append(done, warnPrefix(lang)+trf(lang, "no desktop icon: %s (the application menu entry works)", err.Error()))
	}
	// Only put the icon on a desktop that exists
	if st, err := os.Stat(filepath.Join(u.Home, "Desktop")); err != nil || !st.IsDir() {
		// Explain
		return append(done, warnPrefix(lang)+trf(lang, "no Desktop folder in %s, so no desktop icon (the application menu entry works)", u.Home))
	}
	// Write the desktop icon
	dest := desktopIconPath(u)
	// The icon is an executable text file
	if err := writeEmbedded("kslotfit.desktop", dest, 0o755, repl); err != nil {
		// A problem is only a warning
		return append(done, warnPrefix(lang)+trf(lang, "cannot write the desktop icon %s: %s", dest, err.Error()))
	}
	// The file must belong to the user, not to root
	if err := os.Lchown(dest, u.UID, u.GID); err != nil {
		// A problem is only a warning
		done = append(done, warnPrefix(lang)+trf(lang, "cannot give the desktop icon to %s: %s", u.Name, err.Error()))
	}
	// Remember the step
	done = append(done, trf(lang, "desktop icon ready for %s: %s", u.Name, dest))
	// Allow the desktop to launch it
	if err := trustDesktopIcon(u, dest); err != nil {
		// Explain the one manual step
		done = append(done, warnPrefix(lang)+trf(lang, "right-click the desktop icon and choose Allow Launching (%s)", firstLine(err.Error())))
	}
	// Return what was done
	return done
}

// desktopFilesToRemove lists what installDesktop placed, for uninstall
func desktopFilesToRemove() []string {
	// The system files
	list := []string{launcherPath(), filepath.Join(iconDir, "kslotfit.svg"), filepath.Join(menuDir, "kslotfit.desktop")}
	// The desktop icon of the person who used sudo, when there is one
	if u, err := lookupDesktopUser(); err == nil {
		// Add it
		list = append(list, desktopIconPath(u))
	}
	// Return the list
	return list
}
