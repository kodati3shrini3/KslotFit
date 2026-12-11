// Step G-13: unit tests for readable names (aliases)
// Simple description: proves that the random ending of a pod name is dropped, that an own name wins,
// that a broken alias text is refused in plain words, and that the real names are never changed.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"strings" // strings looks into the error texts
	"testing" // testing is the Go unit test framework
)

// TestShortPodName checks that the random endings are dropped and other names stay
func TestShortPodName(t *testing.T) {
	// The table: pod name and the expected short name
	cases := []struct{ in, want string }{
		{"demo-cache-64d8dbfc6c-qk2h2", "demo-cache"},                                 // a Deployment pod
		{"demo-api-7bf86f5b88-7jdqn", "demo-api"},                                     // another Deployment pod
		{"demo-db-0", "demo-db"},                                                      // a StatefulSet pod
		{"demo-model-deployment-vllm-7bf86f5b88-7jdqn", "demo-model-deployment-vllm"}, // a long name keeps its words
		{"plainname", "plainname"},                                                    // no random ending
	}
	// Run each case
	for _, c := range cases {
		// The short name
		if got := shortPodName(c.in); got != c.want {
			// Report
			t.Errorf("shortPodName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestParseAliases checks good and bad alias texts
func TestParseAliases(t *testing.T) {
	// A good text with two entries and a trailing semicolon
	al, err := parseAliases(" ns1/demo-cache = Demo cache ; ns2=Second (test); ")
	// It must be read
	if err != nil || al["ns1/demo-cache"] != "Demo cache" || al["ns2"] != "Second (test)" || len(al) != 2 {
		// Report
		t.Fatalf("good text not read: %v %v", al, err)
	}
	// An empty text means no aliases
	if al, err := parseAliases("   "); err != nil || len(al) != 0 {
		// Report
		t.Fatalf("empty text: %v %v", al, err)
	}
	// The bad texts and the words their error must contain
	bad := []struct{ text, want string }{
		{"no equals sign", "key=Name"},               // no equals sign
		{"=Name", "namespace"},                       // no key
		{"a/b/c=Name", "namespace/workload"},         // too many slashes
		{"ns=", "1 to 40"},                           // empty name
		{"ns=" + strings.Repeat("x", 41), "1 to 40"}, // name too long
		{"ns=<b>bold</b>", "letters, digits"},        // markup is refused
		{"ns=a;b", "key=Name"},                       // a piece without equals sign
		{"ns=rm -rf `x`", "letters, digits"},         // command signs are refused
	}
	// Run each case
	for _, c := range bad {
		// It must fail with a helpful sentence
		if _, err := parseAliases(c.text); err == nil || !strings.Contains(err.Error(), c.want) {
			// Report
			t.Errorf("text %q: error %v, want words %q", c.text, err, c.want)
		}
	}
}

// TestPodLabel checks the order: workload alias, namespace alias, short name
func TestPodLabel(t *testing.T) {
	// A pod with a random ending
	p := GpuPod{Namespace: "ns1", Name: "demo-cache-64d8dbfc6c-qk2h2"}
	// No alias: the automatic short name
	if got := podLabel(map[string]string{}, p); got != "ns1/demo-cache" {
		// Report
		t.Errorf("automatic label %q", got)
	}
	// A namespace alias
	if got := podLabel(map[string]string{"ns1": "Whole space"}, p); got != "Whole space" {
		// Report
		t.Errorf("namespace alias %q", got)
	}
	// A workload alias wins over the namespace alias
	if got := podLabel(map[string]string{"ns1": "Whole space", "ns1/demo-cache": "Cache"}, p); got != "Cache" {
		// Report
		t.Errorf("workload alias %q", got)
	}
}

// TestModelLabel checks that a model keeps its own name without an alias
func TestModelLabel(t *testing.T) {
	// A model
	m := Model{Name: "ns1", Deployment: "demo-model"}
	// No alias: the plain name
	if got := modelLabel(map[string]string{}, m); got != "ns1" {
		// Report
		t.Errorf("plain label %q", got)
	}
	// An alias for its Deployment
	if got := modelLabel(map[string]string{"ns1/demo-model": "Demo model"}, m); got != "Demo model" {
		// Report
		t.Errorf("deployment alias %q", got)
	}
	// nameOf shows the label, else the name
	if nameOf(Model{Name: "a", Label: "A label"}) != "A label" || nameOf(Model{Name: "a"}) != "a" {
		// Report
		t.Error("nameOf wrong")
	}
}

// TestAliasesNeverChangeRealNames checks that labels are added next to the real names, which stay as they are
func TestAliasesNeverChangeRealNames(t *testing.T) {
	// Settings with an alias for the namespace of the pod
	cfg := defaultConfig()
	// The alias text
	cfg.Aliases = "ns1=Demo space"
	// A state with one pod
	st := State{Pods: []GpuPod{{Namespace: "ns1", Name: "demo-cache-64d8dbfc6c-qk2h2"}}}
	// Label it
	labelPods(cfg, &st)
	// The label is the alias and the real names are untouched
	if st.Pods[0].Label != "Demo space" || st.Pods[0].Name != "demo-cache-64d8dbfc6c-qk2h2" || st.Pods[0].Namespace != "ns1" {
		// Report
		t.Fatalf("labels wrong: %+v", st.Pods[0])
	}
	// A broken alias text only means no aliases for the labels
	cfg.Aliases = "broken"
	// Label again
	labelPods(cfg, &st)
	// The automatic short name is used
	if st.Pods[0].Label != "ns1/demo-cache" {
		// Report
		t.Fatalf("fallback label wrong: %q", st.Pods[0].Label)
	}
}

// TestBrokenAliasesRefusedBySettingsCheck checks that the settings check names the problem
func TestBrokenAliasesRefusedBySettingsCheck(t *testing.T) {
	// Default settings are fine
	cfg := defaultConfig()
	// A good alias text passes
	cfg.Aliases = "ns1=Demo"
	// The check
	if err := cfg.validate(); err != nil {
		// Report
		t.Fatalf("good aliases refused: %v", err)
	}
	// A bad one is refused with the setting name in front
	cfg.Aliases = "ns1"
	// The check
	if err := cfg.validate(); err == nil || !strings.HasPrefix(err.Error(), "aliases: ") {
		// Report
		t.Fatalf("bad aliases not refused: %v", err)
	}
}
