// Tests of the language texts (branch L2): each language is read and checked on its own against the English texts of the page,
// so one incomplete or faulty language never fails or hides another
package main

import (
	"html"    // html reads the English texts written in the page
	"regexp"  // regexp finds the texts in the sources
	"sort"    // sort puts the codes in order
	"strconv" // strconv reads quoted texts
	"strings" // strings looks into the texts
	"testing" // testing is the Go unit test framework
)

// i18nAttrRe finds an English text marked in the page for translation (text, tooltip or screen-reader label)
var i18nAttrRe = regexp.MustCompile(`data-i18n(?:-title|-aria)?="([^"]*)"`)

// i18nCallRe finds an English text asked for in the page code: KslotI18n.t("English text")
var i18nCallRe = regexp.MustCompile(`KslotI18n\.t\(\s*("(?:[^"\\]|\\.)*")`)

// textLineRe is the one shape of a text line in a language file: "English": "Translation", // where it is used
var textLineRe = regexp.MustCompile(`^\s*("(?:[^"\\]|\\.)*"):\s*("(?:[^"\\]|\\.)*"),?\s*//\s*(\S.*)$`)

// placeRe finds the places that a program fills in, like {pct}
var placeRe = regexp.MustCompile(`\{(\w+)\}`)

// englishKeys collects every English text that the page can ask for: the marked texts of the page and the KslotI18n.t calls of the code
func englishKeys(t *testing.T) map[string]bool {
	// The result
	keys := map[string]bool{}
	// The marked texts of the page
	for _, m := range i18nAttrRe.FindAllStringSubmatch(indexHTML, -1) {
		// The page writes them as HTML text
		keys[html.UnescapeString(m[1])] = true
	}
	// The texts asked for in the page code
	for _, m := range i18nCallRe.FindAllStringSubmatch(appJS, -1) {
		// Read the quoted text
		s, err := strconv.Unquote(m[1])
		// A text that cannot be read is a mistake in the code
		if err != nil {
			// Report
			t.Fatalf("app.js: cannot read %s: %v", m[1], err)
		}
		// Keep it
		keys[s] = true
	}
	// Hand them back
	return keys
}

// places lists the {names} in a text, in order, as one comparable string
func places(s string) string {
	// Find them
	var out []string
	// Every match
	for _, m := range placeRe.FindAllStringSubmatch(s, -1) {
		// Keep the name
		out = append(out, m[1])
	}
	// Order does not matter between languages, so sort them
	sort.Strings(out)
	// One string
	return strings.Join(out, ",")
}

// TestPageEnglishMatchesItsKeys proves the English written in the page is exactly the key: the text, the tooltip and the label of every marked element
func TestPageEnglishMatchesItsKeys(t *testing.T) {
	// Every element with a marked text: the text inside must be the key
	for _, m := range regexp.MustCompile(`<(\w+)[^>]*\sdata-i18n="([^"]*)"[^>]*>([^<]*)</`).FindAllStringSubmatch(indexHTML, -1) {
		// The key and the written text
		key, written := html.UnescapeString(m[2]), html.UnescapeString(m[3])
		// They must be the same
		if key != written {
			// Report
			t.Errorf("data-i18n %q but the page says %q", key, written)
		}
	}
	// Every tag with a marked tooltip or label: the plain attribute must be the key
	for _, c := range []struct{ marker, attr string }{{"data-i18n-title", "title"}, {"data-i18n-aria", "aria-label"}} {
		// Find the tags
		for _, tag := range regexp.MustCompile(`<[^>]*\s`+c.marker+`="[^"]*"[^>]*>`).FindAllString(indexHTML, -1) {
			// The key of this tag
			key := regexp.MustCompile(c.marker + `="([^"]*)"`).FindStringSubmatch(tag)[1]
			// The plain attribute must say the same
			if !strings.Contains(tag, " "+c.attr+`="`+key+`"`) {
				// Report
				t.Errorf("%s %q has no matching %s in %s", c.marker, key, c.attr, tag)
			}
		}
	}
	// The page must have marked texts at all
	if len(englishKeys(t)) == 0 {
		// Report
		t.Error("the page has no marked texts")
	}
}

// TestEachLanguageTextsOnItsOwn reads each language file by itself and checks it against the English texts of the page
func TestEachLanguageTextsOnItsOwn(t *testing.T) {
	// The English texts of the page
	keys := englishKeys(t)
	// One test of its own per language
	for _, c := range embeddedLangCodes() {
		// Capture the loop value
		c := c
		// The sub-test of this language
		t.Run(c, func(t *testing.T) {
			// Read the file
			b, err := langFS.ReadFile("ui/lang/" + c + ".js")
			// It must be readable
			if err != nil {
				// Stop this language
				t.Fatal(err)
			}
			// The part after "texts: {" up to the closing line
			text := string(b)
			// Where the texts start
			i := strings.Index(text, "texts: {")
			// They must be there
			if i < 0 {
				// Stop this language
				t.Fatal("no texts block")
			}
			// The lines of the block
			rest := text[i+len("texts: {"):]
			// The block ends at the first line that holds only a closing brace
			end := strings.Index(rest, "\n  }")
			// It must end
			if end < 0 {
				// Stop this language
				t.Fatal("texts block is not closed with a line holding only }")
			}
			// What was read: the translations by English text
			seen := map[string]string{}
			// Check every line of the block
			for n, line := range strings.Split(rest[:end], "\n") {
				// Empty lines and lines that are only a comment are allowed
				if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "//") {
					// Skip it
					continue
				}
				// A text line must have the one shape, with a comment saying where the text is used
				m := textLineRe.FindStringSubmatch(line)
				// A line that does not fit is a mistake
				if m == nil {
					// Report
					t.Errorf("block line %d is not in the shape \"English\": \"Translation\", // use: %s", n, line)
					// Next line
					continue
				}
				// Read both texts
				en, err1 := strconv.Unquote(m[1])
				// The translation
				tr, err2 := strconv.Unquote(m[2])
				// Both must be readable
				if err1 != nil || err2 != nil {
					// Report
					t.Errorf("block line %d: cannot read the texts: %s", n, line)
					// Next line
					continue
				}
				// No English text twice
				if _, dup := seen[en]; dup {
					// Report
					t.Errorf("%q is translated twice", en)
				}
				// Keep it
				seen[en] = tr
			}
			// Check every translation
			for en, tr := range seen {
				// The key is an English text of the page, a text with numbers turned into {1}, {2} ... or a text with named {places}: it must hold letters
				if !regexp.MustCompile(`[A-Za-z]{2}`).MatchString(en) {
					// Report
					t.Errorf("%q is not an English text", en)
				}
				// A translation must not be empty
				if strings.TrimSpace(tr) == "" {
					// Report
					t.Errorf("%q has an empty translation", en)
				}
				// The same {places} must be in both
				if places(en) != places(tr) {
					// Report
					t.Errorf("%q: places %q in English, %q in translation", en, places(en), places(tr))
				}
			}
			// The Swiss German rule: no eszett (ss is written instead)
			if c == "de" && strings.Contains(text, "ß") {
				// Report
				t.Error("de.js uses an eszett; Swiss spelling writes ss")
			}
			// A language that is not complete yet is reported, never failed
			var missing []string
			// Every English text of the page
			for k := range keys {
				// Not translated here
				if _, ok := seen[k]; !ok {
					// Keep the name
					missing = append(missing, k)
				}
			}
			// Every marked text of the page (header, tooltips, labels) must be translated: they are fixed and few
			for _, k := range missing {
				// Report
				t.Errorf("the marked page text %q has no translation", k)
			}
			// The Help page and the dialogs are translated too: a few texts from each stand for the whole
			for _, k := range []string{"Install KslotFit (first time only)", "Save settings", "Cancel", "Step {1} of {2} · Choose the change"} {
				// Not translated here
				if _, ok := seen[k]; !ok {
					// Report
					t.Errorf("the text %q has no translation", k)
				}
			}
			// Say how far this language is
			t.Logf("%s: %d texts in the file, %d marked page texts", c, len(seen), len(keys))
		})
	}
}

// TestHelpPageFollowsTheLanguage proves the Help page loads the language engine and the list of languages, so that it shows the language chosen in the window
func TestHelpPageFollowsTheLanguage(t *testing.T) {
	// The two scripts must be in the page, the engine first
	i := strings.Index(helpHTML, `<script src="/ui/i18n.js"></script>`)
	// The list of languages comes after the engine
	j := strings.Index(helpHTML, `<script src="/ui/lang/list.js"></script>`)
	// Both must be there, in that order
	if i < 0 || j < 0 || j < i {
		// Report
		t.Errorf("help.html must load /ui/i18n.js and then /ui/lang/list.js (positions %d and %d)", i, j)
	}
}
