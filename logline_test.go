// Tests of the model log line in the Progress log
// Simple description: colour codes and invisible characters of a model log never reach the window
package main

// Import the standard library packages used by the tests
import (
	"strings" // strings builds long lines and looks into texts
	"testing" // testing is the Go unit test framework
)

// TestCleanLogLine checks one line after another: what the model writes, and what the window shows
func TestCleanLogLine(t *testing.T) {
	// The cases: name, line from the model, expected line
	cases := []struct{ name, in, want string }{
		// A plain line stays as it is
		{"plain", "Loading weights\n", "Loading weights"},
		// The colours that vLLM puts around the name of its process
		{"colours", "\x1b[0;36m(APIServer pid=1)\x1b[0;0m INFO: started\n", "(APIServer pid=1) INFO: started"},
		// Square brackets that belong to the text stay
		{"brackets", "INFO [loader.py:12] step [1/3]", "INFO [loader.py:12] step [1/3]"},
		// Of a progress bar only the newest state is shown
		{"progress bar", "Loading: 10%\rLoading: 55%\r\n", "Loading: 55%"},
		// A cursor move and a window title
		{"cursor and title", "\x1b]0;title\x07\x1b[2K\x1b[1Aready", "ready"},
		// Invisible characters and broken bytes
		{"invisible", "a\x00b\x08c\xff\td\u202e", "abc d"},
		// Letters and signs of other languages stay
		{"letters", "Grösse \u2588\u2588 déjà", "Grösse \u2588\u2588 déjà"},
		// Nothing left
		{"only codes", "\x1b[0m\n", ""},
	}
	// Check each one
	for _, c := range cases {
		// Compare
		if got := cleanLogLine(c.in, 90); got != c.want {
			// Report
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	// The limit counts visible characters, not colour codes, and never cuts a letter in half
	if got := cleanLogLine("\x1b[31m"+strings.Repeat("\u00fc", 200), 90); got != strings.Repeat("\u00fc", 90) {
		// Report
		t.Errorf("limit: got %q", got)
	}
}

// colourCluster is the pretend model cluster whose pod writes a coloured log line
type colourCluster struct{ *modelCluster }

// run answers the log question itself and hands everything else on
func (c colourCluster) run(t int, program string, args ...string) ([]byte, error) {
	// The log of a pod
	if len(args) > 0 && args[0] == "logs" {
		// A coloured line
		return []byte("\x1b[0;36m(EngineCore pid=9)\x1b[0;0m Loading weights\n"), nil
	}
	// Everything else
	return c.modelCluster.run(t, program, args...)
}

// TestPodLineHasNoColourCodes checks the real status line of a loading model
func TestPodLineHasNoColourCodes(t *testing.T) {
	// The pretend cluster
	_, mc, cfg := modelSetup(t)
	// Its pod writes colours
	runCmd = colourCluster{mc}.run
	// The line that goes into the Progress log
	got := newestPodLine(cfg, Model{Name: "gemma", Instance: "gemma"})
	// The text is there and no code is left
	if got != "pod=0/1 ContainerCreating  (EngineCore pid=9) Loading weights" {
		// Report
		t.Errorf("got %q", got)
	}
}
