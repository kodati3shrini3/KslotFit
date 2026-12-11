// Step G-13: readable names for workloads (aliases)
// Simple description: a pod name such as "name-64d8dbfc6c-qk2h2" is long and cryptic and changes at every restart.
// This file makes a short name by dropping the random ending, and lets the user give a name of their own in the settings.
// It only changes what the window shows; every command still uses the real names.

// Package main is the same package as the rest of kslotfit
package main

// Import the standard library packages used in this file
import (
	"fmt"     // fmt builds the error texts
	"regexp"  // regexp finds the random endings of pod names
	"strings" // strings splits and trims the alias text
	"unicode" // unicode checks the characters of an alias
)

// deployPodRe finds the name of a Deployment pod: the Deployment name, a ReplicaSet hash (6 to 10 characters) and a random ending of 5 characters
var deployPodRe = regexp.MustCompile(`^(.+)-[a-z0-9]{6,10}-[a-z0-9]{5}$`)

// setPodRe finds the name of a StatefulSet pod: the set name and a running number
var setPodRe = regexp.MustCompile(`^(.+)-[0-9]+$`)

// maxAliases is the most aliases the settings may hold (a guard against a runaway text)
const maxAliases = 64

// maxAliasLen is the longest alias in characters
const maxAliasLen = 40

// parseAliases reads the aliases setting: entries "key=Name" separated by semicolons; the key is a namespace or "namespace/workload"
func parseAliases(text string) (map[string]string, error) {
	// The result
	out := map[string]string{}
	// Nothing typed means no aliases
	if strings.TrimSpace(text) == "" {
		// An empty set
		return out, nil
	}
	// One entry per piece
	for _, part := range strings.Split(text, ";") {
		// Skip blank pieces (a trailing semicolon is fine)
		if strings.TrimSpace(part) == "" {
			// Next piece
			continue
		}
		// Split at the first equals sign
		kv := strings.SplitN(part, "=", 2)
		// An entry needs both sides
		if len(kv) != 2 {
			// Say which entry is wrong
			return nil, fmt.Errorf("alias entry %q needs the form key=Name", strings.TrimSpace(part))
		}
		// Clean both sides
		key, name := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
		// The key must be a namespace or namespace/workload
		if key == "" || strings.Count(key, "/") > 1 || strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/") {
			// Say which entry is wrong
			return nil, fmt.Errorf("alias key %q must be a namespace or namespace/workload", key)
		}
		// The name must be short and plain
		if name == "" || len([]rune(name)) > maxAliasLen {
			// Say which entry is wrong
			return nil, fmt.Errorf("the alias for %q must have 1 to %d characters", key, maxAliasLen)
		}
		// Only letters, digits, spaces and a few signs: nothing that could be mistaken for markup or a command
		for _, r := range name {
			// Allowed characters
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' || r == '.' || r == '(' || r == ')') {
				// Say which entry is wrong
				return nil, fmt.Errorf("the alias for %q may only hold letters, digits, spaces and - _ . ( )", key)
			}
		}
		// Keep it (a later entry for the same key wins)
		out[key] = name
	}
	// Not too many
	if len(out) > maxAliases {
		// Say so
		return nil, fmt.Errorf("at most %d aliases are allowed", maxAliases)
	}
	// The aliases
	return out, nil
}

// shortPodName drops the random ending of a pod name: "name-64d8dbfc6c-qk2h2" becomes "name"
func shortPodName(pod string) string {
	// A Deployment pod
	if m := deployPodRe.FindStringSubmatch(pod); m != nil {
		// The Deployment name
		return m[1]
	}
	// A StatefulSet pod
	if m := setPodRe.FindStringSubmatch(pod); m != nil {
		// The set name
		return m[1]
	}
	// Anything else stays as it is
	return pod
}

// podLabel is the name the window shows for a pod: an alias of the workload, else of the namespace, else "namespace/short name"
func podLabel(al map[string]string, p GpuPod) string {
	// The workload name without the random ending
	base := shortPodName(p.Name)
	// An alias for this workload wins
	if v, ok := al[p.Namespace+"/"+base]; ok {
		// Use it
		return v
	}
	// An alias for the whole namespace comes next
	if v, ok := al[p.Namespace]; ok {
		// Use it
		return v
	}
	// The automatic short name
	return p.Namespace + "/" + base
}

// modelLabel is the name the window shows for a vLLM model: an alias of its Deployment, else of its namespace, else its name (the namespace)
func modelLabel(al map[string]string, m Model) string {
	// An alias for the Deployment wins
	if v, ok := al[m.Name+"/"+m.Deployment]; ok {
		// Use it
		return v
	}
	// An alias for the namespace comes next
	if v, ok := al[m.Name]; ok {
		// Use it
		return v
	}
	// The model keeps its own name
	return m.Name
}

// labelPods fills the Label of every pod of the state from the aliases setting (a broken setting only means no aliases)
func labelPods(cfg Config, st *State) {
	// Read the aliases; the settings check reports a broken text, so it is ignored here
	al, _ := parseAliases(cfg.Aliases)
	// Every pod
	for i := range st.Pods {
		// Its label
		st.Pods[i].Label = podLabel(al, st.Pods[i])
	}
}

// labelModels fills the Label of every model from the aliases setting
func labelModels(cfg Config, ms []Model) {
	// Read the aliases
	al, _ := parseAliases(cfg.Aliases)
	// Every model
	for i := range ms {
		// Its label
		ms[i].Label = modelLabel(al, ms[i])
	}
}

// nameOf is the name to show for a model: its label, else its name
func nameOf(m Model) string {
	// A label wins
	if m.Label != "" {
		// Use it
		return m.Label
	}
	// The plain name
	return m.Name
}
