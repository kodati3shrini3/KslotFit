// Step L1 (language support): the language files of the window
// Simple description: every language is one file of its own (ui/lang/xx.js, two lowercase letters). The program lists the files that exist
// and serves each one on its own. Adding or removing a file never changes another language, and English needs no file.
package main

import (
	"fmt"           // fmt builds the generated list
	"net/http"      // net/http gives the status codes
	"os"            // os lists the UI folder in UI work
	"path"          // path joins the names inside the embedded files
	"path/filepath" // path/filepath builds the paths inside the UI folder
	"regexp"        // regexp checks the file names
	"sort"          // sort puts the codes in order
	"strings"       // strings builds the list text
)

// langFileRe is the only shape of a language file name: two lowercase letters and .js
var langFileRe = regexp.MustCompile(`^[a-z]{2}\.js$`)

// langKind is the content type of every language file
const langKind = "text/javascript; charset=utf-8"

// embeddedLangCodes lists the language codes stored inside the program, in order
func embeddedLangCodes() []string {
	// Read the stored folder
	entries, err := langFS.ReadDir("ui/lang")
	// A problem here means no language
	if err != nil {
		// English only
		return nil
	}
	// Collect the valid names
	var codes []string
	// Look at every entry
	for _, e := range entries {
		// Only plain files with a valid name (this note and anything else is ignored)
		if !e.IsDir() && langFileRe.MatchString(e.Name()) {
			// The code is the name without .js
			codes = append(codes, strings.TrimSuffix(e.Name(), ".js"))
		}
	}
	// Keep a fixed order
	sort.Strings(codes)
	// Hand the codes back
	return codes
}

// diskLangCodes lists the language codes in the UI folder of UI work (no folder means no language)
func diskLangCodes(dir string) ([]string, error) {
	// The language folder inside the UI folder
	langDir := filepath.Join(dir, "ui", "lang")
	// Is there one? (no link is followed)
	if _, err := os.Lstat(langDir); err != nil {
		// No folder: English only
		if os.IsNotExist(err) {
			// Nothing to list
			return nil, nil
		}
		// Any other problem is said
		return nil, err
	}
	// The folder must follow the same rules as the other UI folders
	if err := checkUIFolder(langDir); err != nil {
		// Report it
		return nil, err
	}
	// Read the folder
	entries, err := os.ReadDir(langDir)
	// Report a problem
	if err != nil {
		// Report it
		return nil, err
	}
	// Collect the valid names (a link with a valid name is listed too, and reading it gives a plain message)
	var codes []string
	// Look at every entry
	for _, e := range entries {
		// Only valid names
		if langFileRe.MatchString(e.Name()) {
			// The code is the name without .js
			codes = append(codes, strings.TrimSuffix(e.Name(), ".js"))
		}
	}
	// Keep a fixed order
	sort.Strings(codes)
	// Hand the codes back
	return codes, nil
}

// langCodes lists the languages that exist: from the program, or from the UI folder in UI work
func (s *server) langCodes() ([]string, error) {
	// Without --ui-dir the stored files are listed
	if s.uiDir == "" {
		// The stored codes
		return embeddedLangCodes(), nil
	}
	// Read the folder at every request, so that a new file shows at the next reload
	return diskLangCodes(s.uiDir)
}

// langText is the text of one language file: from the program, or from the UI folder in UI work
func (s *server) langText(code string) (string, error) {
	// Without --ui-dir the stored file is used
	if s.uiDir == "" {
		// Read it from the stored files
		b, err := langFS.ReadFile(path.Join("ui/lang", code+".js"))
		// Report a problem
		if err != nil {
			// Report it
			return "", err
		}
		// Hand the text back
		return string(b), nil
	}
	// Read it from the folder at every request
	return readUIRel(s.uiDir, "ui/lang/"+code+".js")
}

// handleLang serves /ui/lang/list.js (made on the spot from the files that exist) and /ui/lang/xx.js (one language file)
func (s *server) handleLang(w http.ResponseWriter, r *http.Request, file string) {
	// The languages that exist
	codes, err := s.langCodes()
	// A problem with the UI folder is said plainly
	if err != nil {
		// Answer "server error" with the reason
		http.Error(w, "UI folder problem: "+err.Error(), http.StatusInternalServerError)
		// Stop here
		return
	}
	// The list of the files that exist
	if file == "list.js" {
		// The codes are two lowercase letters, so they are safe to write into the list
		var quoted []string
		// Quote each one
		for _, c := range codes {
			// A plain quoted text
			quoted = append(quoted, fmt.Sprintf("%q", c))
		}
		// The list calls the engine, which then loads each file
		// The language chosen at install is the first one shown (only when its page file exists; the setting is checked to be two letters)
		s.mu.Lock()
		def := s.cfg.Language
		s.mu.Unlock()
		// A language without a page file is not offered
		if !containsString(codes, def) {
			// English
			def = "en"
		}
		writeUIText(w, langKind, "KslotI18n.expect(["+strings.Join(quoted, ",")+"], "+fmt.Sprintf("%q", def)+");\n")
		// Stop here
		return
	}
	// Only names like xx.js exist (this also refuses slashes and dots)
	if !langFileRe.MatchString(file) {
		// Answer "not found"
		http.NotFound(w, r)
		// Stop here
		return
	}
	// The code of the file
	code := strings.TrimSuffix(file, ".js")
	// It must be one of the files that exist
	found := false
	// Look through the list
	for _, c := range codes {
		// A match
		if c == code {
			// Found
			found = true
		}
	}
	// A language without a file does not exist
	if !found {
		// Answer "not found"
		http.NotFound(w, r)
		// Stop here
		return
	}
	// Read the file
	body, err := s.langText(code)
	// A problem with the UI folder is said plainly
	if err != nil {
		// Answer "server error" with the reason
		http.Error(w, "UI folder problem: "+err.Error(), http.StatusInternalServerError)
		// Stop here
		return
	}
	// Send it with its type
	writeUIText(w, langKind, body)
}

// containsString says whether the list holds the text
func containsString(list []string, v string) bool {
	// Look at every entry
	for _, x := range list {
		// Found
		if x == v {
			// Yes
			return true
		}
	}
	// No
	return false
}
