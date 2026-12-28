// Answer to one question of the Settings page: would these typed values change the number of slots that KslotFit advises?
// Simple description: it calculates only. It saves nothing and changes nothing in the cluster.
package main

import (
	"encoding/json" // encoding/json reads the typed values
	"fmt"           // fmt names a value that is not allowed
	"net/http"      // net/http is the web server
	"sort"          // sort puts the sizes in the saved order
)

// adviceKeys are the settings that can change the advised number of slots; redPercent is only here because greenPercent is checked against it
var adviceKeys = map[string]bool{
	"slotCeiling": true, "plannedGiB": true, "marginGiB": true, "hardMaxSlots": true, "perPodGiB": true, // how many slots
	"reserveGiB": true, "heldBackGiB": true, "greenPercent": true, "memorySource": true, // memory and limits
	"redPercent": true, // the partner of greenPercent
}

// typedConfig puts typed values on top of the saved settings; the result is only used to calculate and is never saved
func typedConfig(cfg Config, text string) (Config, error) {
	// Read the names first, so that nothing but the slot settings is accepted
	var names map[string]json.RawMessage
	// The text must be a JSON object
	if err := json.Unmarshal([]byte(text), &names); err != nil {
		// Say so without repeating the text
		return cfg, fmt.Errorf("the typed values cannot be read")
	}
	// Check every name
	for k := range names {
		// Only the slot settings
		if !adviceKeys[k] {
			// Refuse any other setting
			return cfg, fmt.Errorf("the setting %q does not change the number of slots", k)
		}
	}
	// A list of its own, so that the saved sizes are never touched
	cfg.PlannedGiB = append([]float64{}, cfg.PlannedGiB...)
	// Put the typed values on top
	if err := json.Unmarshal([]byte(text), &cfg); err != nil {
		// A value of the wrong kind
		return cfg, fmt.Errorf("the typed values cannot be read")
	}
	// The same order as after a save: the biggest size first
	sort.Sort(sort.Reverse(sort.Float64Slice(cfg.PlannedGiB)))
	// The same checks as before a save
	return cfg, cfg.validate()
}

// liveFacts is what the calculation needs from the machine; it is read once and used for every calculation of one answer
type liveFacts struct {
	st State   // slots, memory and workloads of now
	ms []Model // the installed models, which decide the slots of running workloads
}

// readFacts reads the machine with these settings
func readFacts(cfg Config) (liveFacts, error) {
	// Read the live state
	st, err := readState(cfg)
	// A cluster that cannot be read gives no answer
	if err != nil {
		// Hand the reason back
		return liveFacts{}, err
	}
	// The models (a list that cannot be read only costs the matching)
	ms, _ := listModelsNow(cfg, st)
	// Hand both back
	return liveFacts{st: st, ms: ms}, nil
}

// adviceFrom works out the advised number of slots for these settings, the same way as for the page
func adviceFrom(cfg Config, f liveFacts) (int, error) {
	// Combine settings and state
	in := budgetInputFrom(cfg, f.st)
	// Add the needs of the running models
	applyModelNeeds(&in, f.st, f.ms)
	// Calculate
	res, err := ComputeBudget(in)
	// Hand back the advice
	return res.Proposed, err
}

// adviceAnswer is what the page gets
type adviceAnswer struct {
	Error  string         `json:"error"`  // why there is no answer, or empty
	Slots  int            `json:"slots"`  // slots in the cluster now
	Before int            `json:"before"` // advice with the saved settings
	After  int            `json:"after"`  // advice with all typed values together
	Each   map[string]int `json:"each"`   // advice when only this one value is saved, so that each setting gets its own label
}

// advise calculates the answer for the typed values; it only reads
func advise(cfg Config, text string) (out adviceAnswer, err error) {
	// Put the typed values on top of the saved ones
	typed, err := typedConfig(cfg, text)
	// Values that cannot be used give no answer
	if err != nil {
		// Hand the reason back
		return out, err
	}
	// Read the machine once
	facts, err := readFacts(cfg)
	// No facts, no answer
	if err != nil {
		// Hand the reason back
		return out, err
	}
	// The slots of now
	out.Slots, out.Each = facts.st.Replicas, map[string]int{}
	// The advice of now
	if out.Before, err = adviceFrom(cfg, facts); err != nil {
		// Hand the reason back
		return out, err
	}
	// Another memory source reads other figures, so the machine is read once more for it
	other := facts
	// Only when it was changed
	if typed.MemorySource != cfg.MemorySource {
		// Read with the typed source
		if other, err = readFacts(typed); err != nil {
			// Hand the reason back
			return out, err
		}
	}
	// The advice with all typed values
	if out.After, err = adviceFrom(typed, other); err != nil {
		// Hand the reason back
		return out, err
	}
	// The typed values one by one
	var values map[string]json.RawMessage
	// The text was read before, so this cannot fail
	_ = json.Unmarshal([]byte(text), &values)
	// Each value alone
	for k, v := range values {
		// The saved settings with only this value
		one, cerr := typedConfig(cfg, fmt.Sprintf("{%q:%s}", k, v))
		// A value that is only valid together with another one has no answer of its own
		if cerr != nil {
			// The answer of all values counts for it
			out.Each[k] = out.After
			// Next value
			continue
		}
		// The facts that fit this value
		f := facts
		// The typed memory source has its own facts
		if k == "memorySource" {
			// Use them
			f = other
		}
		// Calculate
		n, aerr := adviceFrom(one, f)
		// A calculation that fails alone uses the answer of all
		if aerr != nil {
			// The answer of all values
			n = out.After
		}
		// Keep it
		out.Each[k] = n
	}
	// Done
	return out, nil
}

// handleAdvice answers whether typed values would change the number of slots (read-only)
func (s *server) handleAdvice(w http.ResponseWriter, r *http.Request) {
	// Take a copy of the settings
	s.mu.Lock()
	// Copy while holding the lock
	cfg := s.cfg
	// Release the lock at once
	s.mu.Unlock()
	// Calculate
	out, err := advise(cfg, r.URL.Query().Get("settings"))
	// A problem is shown as text
	if err != nil {
		// Only the reason
		out = adviceAnswer{Error: err.Error()}
	}
	// Send the answer
	writeJSON(w, http.StatusOK, out)
}
