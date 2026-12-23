// Tests for the install rule: a stopped cluster warns, and the language must be typed
package main

// The standard library packages used in these tests
import (
	"bufio"   // bufio feeds typed answers to the question
	"io"      // io throws the printed question away
	"strings" // strings makes the typed answers
	"testing" // testing runs the tests
)

// A stopped cluster must not stop an installation, but other failures must
func TestInstallRuleClusterStoppedAndRunning(t *testing.T) {
	// Cluster stopped: the failed line is a warning
	stopped := []Check{{Name: "cluster", OK: false, Warn: true}}
	// Installing goes on, the preflight still reports it
	if !installChecksPass(stopped) || checksPass(stopped) {
		t.Fatal("a stopped cluster must warn at install and still fail the preflight")
	}
	// Cluster running: everything passes
	if !installChecksPass([]Check{{Name: "cluster", OK: true, Warn: true}}) {
		t.Fatal("a running cluster must pass")
	}
	// A missing tool still stops the installation
	if installChecksPass([]Check{{Name: "tool", OK: false}}) {
		t.Fatal("a required check must stop the installation")
	}
}

// Enter alone must ask again, and the typed number decides
func TestInstallLanguageMustBeTyped(t *testing.T) {
	// The languages that exist
	langs := msgLanguages()
	// An empty line first, then the number two
	got := askLanguage(Config{}, bufio.NewReader(strings.NewReader("\n2\n")), io.Discard)
	// The second language must be chosen
	if got != langs[1].Code {
		t.Fatalf("got %q, want %q", got, langs[1].Code)
	}
}
