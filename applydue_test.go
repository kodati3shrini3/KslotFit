// Tests of the reminder that says whether Apply is needed after the settings were saved
package main

import (
	"encoding/json" // json lists the names of the real settings
	"os"            // os reads the language engine
	"regexp"        // regexp reads the list of slot settings in the page code
	"strings"       // strings looks into the page
	"testing"       // testing is the Go unit test framework
)

// TestApplyReminderIsInThePage proves the line, its button and the dot exist and start hidden
func TestApplyReminderIsInThePage(t *testing.T) {
	// The parts of the reminder and of the undo
	for _, id := range []string{"applydue", "applyduego", "applydot", "undoset", "undosetbox"} {
		// The tag of this part must carry the word hidden, so nothing shows before a save
		if !regexp.MustCompile(`<[^>]*id="` + id + `"[^>]*\shidden>`).MatchString(indexHTML) {
			// Report
			t.Errorf("%s is missing in the page or does not start hidden", id)
		}
	}
	// The reminder must be drawn at every refresh
	if !strings.Contains(appJS, "drawApplyDue(last);") {
		// Report
		t.Error("the refresh does not draw the reminder")
	}
}

// TestSettingListsAreRealAndSeparate proves every name in the lists of settings exists and stands in one list only, so the page never says two things about one setting
func TestSettingListsAreRealAndSeparate(t *testing.T) {
	// The real settings as the page gets them
	b, err := json.Marshal(defaultConfig())
	// It must work
	if err != nil {
		// Stop
		t.Fatal(err)
	}
	// The settings by name
	real := map[string]any{}
	// Read them back
	if err := json.Unmarshal(b, &real); err != nil {
		// Stop
		t.Fatal(err)
	}
	// In which list a name was seen
	seen := map[string]string{}
	// The two lists of the page: settings that can change the slots, and settings locked in the window
	for _, list := range []string{"SLOT_KEYS", "FILE_ONLY"} {
		// Find the list in the page code
		m := regexp.MustCompile(`const ` + list + ` = (\[[^\]]*\]);`).FindStringSubmatch(appJS)
		// It must be there
		if m == nil {
			// Stop
			t.Fatalf("%s not found in app.js", list)
		}
		// Read the names
		var keys []string
		// The list is written like JSON
		if err := json.Unmarshal([]byte(m[1]), &keys); err != nil {
			// Stop
			t.Fatal(err)
		}
		// Check every name
		for _, k := range keys {
			// It must be a setting
			if _, ok := real[k]; !ok {
				// Report
				t.Errorf("%s: %s is not a setting", list, k)
			}
			// It must not stand in another list
			if seen[k] != "" {
				// Report
				t.Errorf("%s stands in %s and in %s", k, seen[k], list)
			}
			// Remember it
			seen[k] = list
		}
	}
}

// TestLanguageChangeKeepsTheWatcher proves a change from one translated language to another connects the watcher again, so that refreshed texts stay translated
func TestLanguageChangeKeepsTheWatcher(t *testing.T) {
	// Read the language engine
	b, err := os.ReadFile("ui/i18n.js")
	// It must be readable
	if err != nil {
		// Stop
		t.Fatal(err)
	}
	// An existing watcher must be connected again, not only kept
	if !strings.Contains(string(b), "if (watcher) { attach(); return; }") {
		// Report
		t.Error("ui/i18n.js does not connect the watcher again after a language change")
	}
}
