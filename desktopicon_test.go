// Step G-6.2: unit tests for the desktop icon part of the install
// Simple description: proves with fake folders that install places launcher, icon,
// menu entry and desktop icon, fills in the placeholders, never fails because of
// the icon, and that uninstall removes everything again.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"bytes"         // bytes collects the terminal output
	"errors"        // errors makes a failing trust step
	"os"            // os checks files
	"path/filepath" // filepath builds test paths
	"strings"       // strings checks the file content
	"testing"       // testing is the Go unit test framework
)

// desktopFake holds what the fake desktop recorded
type desktopFake struct {
	home    string   // the fake home folder of the fake user
	trusted []string // the icon paths that were marked as trusted
	refresh int      // how many times the caches were refreshed
	noUser  bool     // true: nobody used sudo
}

// fakeDesktop replaces icon folder, menu folder, user lookup, trust and cache refresh for one test
func fakeDesktop(t *testing.T) *desktopFake {
	// Remember the real functions and folders
	oldIcon, oldMenu, oldLook, oldTrust, oldRefresh := iconDir, menuDir, lookupDesktopUser, trustDesktopIcon, refreshIconCaches
	// Put them back when the test ends
	t.Cleanup(func() {
		iconDir, menuDir, lookupDesktopUser, trustDesktopIcon, refreshIconCaches = oldIcon, oldMenu, oldLook, oldTrust, oldRefresh
	})
	// A fake home with a Desktop folder
	f := &desktopFake{home: t.TempDir()}
	// Create the Desktop folder
	os.MkdirAll(filepath.Join(f.home, "Desktop"), 0o755)
	// Use test folders for the system places
	iconDir, menuDir = filepath.Join(t.TempDir(), "icons"), filepath.Join(t.TempDir(), "apps")
	// The fake user is the current user, so that chown works without root
	lookupDesktopUser = func() (desktopUser, error) {
		// Nobody used sudo
		if f.noUser {
			// Report it
			return desktopUser{}, errors.New("started as plain root")
		}
		// The fake person
		return desktopUser{Name: "tester", Home: f.home, UID: os.Getuid(), GID: os.Getgid()}, nil
	}
	// Record the trust step
	trustDesktopIcon = func(u desktopUser, path string) error { f.trusted = append(f.trusted, path); return nil }
	// Count the cache refreshes
	refreshIconCaches = func() { f.refresh++ }
	// Return the recorder
	return f
}

// TestInstallPlacesDesktopFiles checks all four files, the placeholders and the trust step
func TestInstallPlacesDesktopFiles(t *testing.T) {
	// A window with a pretend cluster and fake desktop
	s, _ := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// A fresh fake that replaces the one of the test server and records what happens
	f := fakeDesktop(t)
	// Install
	done, err := doInstall(s.cfg, s.configPath)
	// The install must succeed
	if err != nil {
		// Report the problem
		t.Fatalf("install failed: %v %v", err, done)
	}
	// The files that must exist: launcher (executable), icon, menu entry, desktop icon (executable)
	launcher := launcherPath()
	// The four places
	for path, mode := range map[string]os.FileMode{launcher: 0o755, filepath.Join(iconDir, "kslotfit.svg"): 0o644, filepath.Join(menuDir, "kslotfit.desktop"): 0o644, filepath.Join(f.home, "Desktop", "kslotfit.desktop"): 0o755} {
		// Read the file
		st, err := os.Stat(path)
		// It must exist with the right permissions
		if err != nil || st.Mode().Perm() != mode {
			// Report the problem
			t.Fatalf("%s: %v %v (want %v)", path, err, st, mode)
		}
		// Read the content
		data, _ := os.ReadFile(path)
		// No placeholder may be left over
		if strings.Contains(string(data), "{{") {
			// Report the problem
			t.Fatalf("%s still has a placeholder", path)
		}
	}
	// The desktop icon starts the launcher that was installed
	if data, _ := os.ReadFile(filepath.Join(f.home, "Desktop", "kslotfit.desktop")); !strings.Contains(string(data), "Exec="+launcher+"\n") || !strings.Contains(string(data), "Terminal=false") {
		// Report the problem
		t.Fatalf("desktop icon does not start the launcher:\n%s", data)
	}
	// The launcher knows the installed program, the address and the port, and offers the choice between administrator and normal user
	if data, _ := os.ReadFile(launcher); !strings.Contains(string(data), `BIN="`+installBinPath+`"`) || !strings.Contains(string(data), `URL="http://127.0.0.1:8762"`) || !strings.Contains(string(data), ":8762 ") || !strings.Contains(string(data), "Administrator (sudo)") || !strings.Contains(string(data), "Normal user") || !strings.Contains(string(data), "zenity --password") || !strings.Contains(string(data), "sudo -S") || !strings.Contains(string(data), "Stop KslotFit") {
		// Report the problem
		t.Fatalf("launcher is wrong:\n%s", data)
	}
	// The desktop icon was marked as trusted exactly once and the caches were refreshed
	if len(f.trusted) != 1 || f.refresh != 1 {
		// Report the problem
		t.Fatalf("trusted %v refresh %d", f.trusted, f.refresh)
	}
	// No warning when everything worked
	for _, d := range done {
		// A warning is wrong here
		if strings.HasPrefix(d, "warning: ") {
			// Report the problem
			t.Fatalf("unexpected warning: %s", d)
		}
	}
}

// TestInstallWithoutSudoUserStillWorks checks that a missing desktop user is only a warning
func TestInstallWithoutSudoUserStillWorks(t *testing.T) {
	// A window with a pretend cluster
	s, _ := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// A fresh fake where nobody used sudo
	f := fakeDesktop(t)
	// Nobody used sudo
	f.noUser = true
	// Install
	done, err := doInstall(s.cfg, s.configPath)
	// The install itself must succeed
	if err != nil {
		// Report the problem
		t.Fatalf("install failed: %v", err)
	}
	// The menu entry exists, the desktop icon does not
	if _, err := os.Stat(filepath.Join(menuDir, "kslotfit.desktop")); err != nil {
		// Report the problem
		t.Fatalf("menu entry missing: %v", err)
	}
	// No desktop icon
	if _, err := os.Stat(filepath.Join(f.home, "Desktop", "kslotfit.desktop")); err == nil {
		// Report the problem
		t.Fatal("desktop icon must not exist without a sudo user")
	}
	// One warning says why
	if w := strings.Join(done, "\n"); !strings.Contains(w, "warning: no desktop icon") {
		// Report the problem
		t.Fatalf("missing warning:\n%s", w)
	}
}

// TestInstallWithoutDesktopFolder checks that a user without a Desktop folder only gets the menu entry
func TestInstallWithoutDesktopFolder(t *testing.T) {
	// A window with a pretend cluster
	s, _ := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// A fresh fake
	f := fakeDesktop(t)
	// Remove its Desktop folder
	os.RemoveAll(filepath.Join(f.home, "Desktop"))
	// Install
	done, err := doInstall(s.cfg, s.configPath)
	// The install must succeed and say why there is no desktop icon
	if err != nil || !strings.Contains(strings.Join(done, "\n"), "warning: no Desktop folder") {
		// Report the problem
		t.Fatalf("%v\n%s", err, strings.Join(done, "\n"))
	}
}

// TestInstallTrustFailureIsAWarning checks the one manual step is explained
func TestInstallTrustFailureIsAWarning(t *testing.T) {
	// A window with a pretend cluster
	s, _ := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// A fresh fake
	fakeDesktop(t)
	// Let the trust step fail
	trustDesktopIcon = func(u desktopUser, path string) error { return errors.New("no session bus") }
	// Install
	done, err := doInstall(s.cfg, s.configPath)
	// The install must succeed and explain Allow Launching
	if err != nil || !strings.Contains(strings.Join(done, "\n"), "Allow Launching") {
		// Report the problem
		t.Fatalf("%v\n%s", err, strings.Join(done, "\n"))
	}
}

// TestUninstallRemovesDesktopFiles checks that uninstall takes everything away again
func TestUninstallRemovesDesktopFiles(t *testing.T) {
	// A window with a pretend cluster
	s, _ := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// A fresh fake
	f := fakeDesktop(t)
	// Install first
	if _, err := doInstall(s.cfg, s.configPath); err != nil {
		// Report the problem
		t.Fatalf("install failed: %v", err)
	}
	// Uninstall
	var out bytes.Buffer
	// Run it
	if code := uninstall(s.configPath, &out); code != exitOK {
		// Report the problem
		t.Fatalf("uninstall code %d\n%s", code, out.String())
	}
	// Nothing may be left
	for _, p := range []string{launcherPath(), filepath.Join(iconDir, "kslotfit.svg"), filepath.Join(menuDir, "kslotfit.desktop"), filepath.Join(f.home, "Desktop", "kslotfit.desktop"), installBinPath, s.configPath} {
		// A leftover is wrong
		if _, err := os.Stat(p); err == nil {
			// Report the problem
			t.Fatalf("left over after uninstall: %s", p)
		}
	}
}

// TestInstallTerminalShowsWarningSymbol checks that a warning line is not shown as a success
func TestInstallTerminalShowsWarningSymbol(t *testing.T) {
	// A window with a pretend cluster
	s, _ := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// A fresh fake where nobody used sudo
	f := fakeDesktop(t)
	// Nobody used sudo
	f.noUser = true
	// Use a port that is surely free for the machine check
	s.cfg.ListenAddress = "127.0.0.1:0"
	// Collect the terminal output
	var out bytes.Buffer
	// Install through the terminal dialog
	code := installTerminal(s.cfg, s.configPath, strings.NewReader("1\ninstall\n"), &out)
	// The install must succeed and show the warning with the warning symbol, without the word "warning:"
	if code != exitOK || !strings.Contains(out.String(), symbolWarn+" no desktop icon") || strings.Contains(out.String(), "warning: ") {
		// Report the problem
		t.Fatalf("code %d\n%s", code, out.String())
	}
}
