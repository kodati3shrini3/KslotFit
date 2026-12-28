// Tests of the question "would these typed values change the number of slots?"
package main

import (
	"net/url" // net/url packs the typed values into the address
	"os"      // os looks for a settings file that must not appear
	"reflect" // reflect compares the settings before and after
	"testing" // testing is the Go unit test framework
)

// TestAdviceEndpoint proves the answer for a harmless value, a value that changes the slots, and values that are refused; nothing is saved or changed
func TestAdviceEndpoint(t *testing.T) {
	// A pretend cluster
	f := &fakeCluster{text: sampleSlicing, allocatable: 2}
	// A test server on it
	s, h := newTestServer(t, f)
	// The settings before the questions
	old := s.cfg
	// A copy of the sizes, to notice a change inside the list
	old.PlannedGiB = append([]float64{}, s.cfg.PlannedGiB...)
	// Ask with typed values
	ask := func(values string) map[string]any {
		// Send the question
		code, out := call(h, "GET", "/api/advice?settings="+url.QueryEscape(values), "127.0.0.1:8762", "secret", "")
		// It must be answered
		if code != 200 {
			// Stop
			t.Fatalf("%s: code %d", values, code)
		}
		// Hand the answer back
		return out
	}
	// A slightly bigger margin does not change the advice
	if a := ask(`{"marginGiB":0.6}`); a["error"] != "" || a["before"] != a["after"] {
		// Report
		t.Errorf("margin: %v", a)
	}
	// A ceiling of 1 lowers the advice to 1
	if a := ask(`{"slotCeiling":1}`); a["error"] != "" || a["after"] != 1.0 || a["before"] == a["after"] {
		// Report
		t.Errorf("ceiling: %v", a)
	}
	// Both together: the ceiling changes the advice, the margin alone does not, and each has its own answer
	both := ask(`{"slotCeiling":1,"marginGiB":0.6}`)
	// The answers one by one
	each, _ := both["each"].(map[string]any)
	// Compare them
	if both["after"] != 1.0 || each["slotCeiling"] != 1.0 || each["marginGiB"] != both["before"] {
		// Report
		t.Errorf("both: %v", both)
	}
	// Refused: another setting, a value of the wrong kind, a value outside its limits, no JSON
	for _, bad := range []string{`{"kubectlPath":"/tmp/x"}`, `{"marginGiB":"x"}`, `{"marginGiB":9}`, `{"plannedGiB":[-1]}`, `x`, ``} {
		// An error text must come back
		if a := ask(bad); a["error"] == "" {
			// Report
			t.Errorf("%s was accepted: %v", bad, a)
		}
	}
	// The settings of the window are the same as before
	if !reflect.DeepEqual(old, s.cfg) {
		// Report
		t.Error("asking changed the settings")
	}
	// No settings file was written
	if _, err := os.Stat(s.configPath); err == nil {
		// Report
		t.Error("asking wrote a settings file")
	}
	// The cluster was not touched
	if f.patches != 0 || f.pluginStarts != 0 {
		// Report
		t.Error("asking changed the cluster")
	}
}
