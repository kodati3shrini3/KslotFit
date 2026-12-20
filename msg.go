// Step L4 (language support): the program messages that are written in the language chosen at install
// Simple description: the log file and the install dialog in the terminal are written by the program, not by the browser, so the
// program needs its own texts. Every language is one Go file of its own (msg_xx.go) that adds its table in init(); a text
// without a translation stays English. Adding or removing a file never changes another language, and English needs no file.
package main

import (
	"fmt"     // fmt fills the placeholders of a text
	"regexp"  // regexp checks language codes
	"sort"    // sort puts the codes in order
	"strings" // strings reads the answer of the user
)

// langCodeRe is the shape of a language code: two lower-case letters
var langCodeRe = regexp.MustCompile(`^[a-z]{2}$`)

// msgTable is one language: its name as its speakers write it, and its texts (English text -> translated text)
type msgTable struct {
	Name  string            // the language name in its own language, for example Deutsch
	Texts map[string]string // the translated texts; the key is the English text exactly as written in the program
}

// msgTables holds every language that was added by a msg_xx.go file
var msgTables = map[string]msgTable{}

// addMessages is called by the init() of a msg_xx.go file
func addMessages(code, name string, texts map[string]string) {
	// A broken file must never stop the program: a bad code is ignored
	if !langCodeRe.MatchString(code) || code == "en" {
		// Ignore it
		return
	}
	// Keep the table
	msgTables[code] = msgTable{Name: name, Texts: texts}
}

// msgLanguage is one choice in the install question
type msgLanguage struct {
	Code string // two letters
	Name string // the name in its own language
}

// msgLanguages lists English first, then every other language in the order of its code
func msgLanguages() []msgLanguage {
	// English is always there
	out := []msgLanguage{{"en", "English"}}
	// The other codes in order
	codes := make([]string, 0, len(msgTables))
	// Collect
	for c := range msgTables {
		// One code
		codes = append(codes, c)
	}
	// Sort
	sort.Strings(codes)
	// Add each
	for _, c := range codes {
		// One language
		out = append(out, msgLanguage{c, msgTables[c].Name})
	}
	// Hand back
	return out
}

// knownLang returns the code when its language exists, and en otherwise
func knownLang(code string) string {
	// English needs no table
	if code == "en" {
		// English
		return "en"
	}
	// Another language needs its table
	if _, ok := msgTables[code]; ok {
		// Known
		return code
	}
	// Unknown (for example a removed language file): English
	return "en"
}

// tr returns the text in the language (the English text itself when there is no translation)
func tr(lang, text string) string {
	// English and unknown languages keep the text
	if t, ok := msgTables[lang].Texts[text]; ok && t != "" {
		// The translation
		return t
	}
	// The English text
	return text
}

// trf translates the format text first and then fills the placeholders
func trf(lang, format string, args ...any) string {
	// Translate, then fill
	return fmt.Sprintf(tr(lang, format), args...)
}

// pickLanguage turns the answer of the user into a language code: Enter gives the default, a number or a code or a name picks that language, anything else gives ok=false
func pickLanguage(answer, def string) (string, bool) {
	// Clean the answer
	a := strings.ToLower(strings.TrimSpace(answer))
	// Enter keeps the default
	if a == "" {
		// The default
		return knownLang(def), true
	}
	// Look at every choice
	for i, l := range msgLanguages() {
		// The number (from 1), the code or the name
		if a == fmt.Sprint(i+1) || a == l.Code || a == strings.ToLower(l.Name) {
			// Found
			return l.Code, true
		}
	}
	// Not understood
	return "", false
}
