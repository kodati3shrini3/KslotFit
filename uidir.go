// Step H-4 (hardening, branch A, part A6): the --ui-dir switch for working on the page without rebuilding
// Simple description: with --ui-dir FOLDER the window reads the page, its code and its style from a folder at every reload.
// The folder and its files must belong to the user running the window and be closed to others, and no link is followed,
// because the page code runs with the key of the window.
package main

import (
	"fmt"           // fmt builds the messages
	"io"            // io reads the files
	"os"            // os opens the files and reads their owner
	"path/filepath" // filepath builds the paths
	"syscall"       // syscall reads the owner and refuses links
)

// uiDiskFiles maps each served name to its place inside the folder (the same layout as the repository)
var uiDiskFiles = map[string]string{
	"index.html": "index.html",  // the page shell
	"app.js":     "ui/app.js",   // the page code
	"app.css":    "ui/app.css",  // the page style
	"theme.js":   "ui/theme.js", // the theme setter
	"i18n.js":    "ui/i18n.js",  // the language engine
}

// uiFileMaxBytes is the biggest page file that is read (a mistake, not a page, is bigger)
const uiFileMaxBytes = 4 << 20

// checkUIFolder checks one folder: a real folder (no link), owned by the user running the program, closed to group and others
func checkUIFolder(dir string) error {
	// Look at the folder itself, without following a link
	st, err := os.Lstat(dir)
	// Report a problem
	if err != nil {
		// Report it
		return err
	}
	// It must be a plain folder
	if !st.IsDir() {
		// A link or a file is refused
		return fmt.Errorf("%s is not a plain folder (a link or a file is not accepted)", dir)
	}
	// Read the owner
	sys, ok := st.Sys().(*syscall.Stat_t)
	// It must be owned by the user this program runs as (root for an administrator window)
	if !ok || int(sys.Uid) != os.Geteuid() {
		// Someone else's folder is refused
		return fmt.Errorf("%s is not owned by the user running KslotFit (an administrator window accepts only folders owned by root)", dir)
	}
	// Nobody else may write into it
	if st.Mode().Perm()&0o022 != 0 {
		// A folder others can write to is refused
		return fmt.Errorf("%s can be written by group or others", dir)
	}
	// All good
	return nil
}

// readUIFile reads one page file from the folder; the checks are made on the open file, so nothing can be swapped in between
func readUIFile(dir, name string) (string, error) {
	// Only the listed names exist
	rel, ok := uiDiskFiles[name]
	// Everything else is refused
	if !ok {
		// Say so
		return "", fmt.Errorf("%s is not a page file", name)
	}
	// Read it under the rules
	return readUIRel(dir, rel)
}

// readUIRel reads one file of the folder by its place inside it (a page file or a language file), under the same rules
func readUIRel(dir, rel string) (string, error) {
	// The folder that holds the file must be fine too (the ui folder is a second folder)
	if err := checkUIFolder(filepath.Dir(filepath.Join(dir, rel))); err != nil {
		// Report it
		return "", err
	}
	// Open without following a link
	f, err := os.OpenFile(filepath.Join(dir, rel), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	// Report a problem
	if err != nil {
		// A link gives a plain message
		if isLinkError(err) {
			// Say what to do
			return "", fmt.Errorf("%s is a symbolic link, which KslotFit does not follow", rel)
		}
		// Any other problem
		return "", err
	}
	// Close the file at the end
	defer f.Close()
	// Look at the open file
	st, err := f.Stat()
	// Report a problem
	if err != nil {
		// Report it
		return "", err
	}
	// It must be a plain file
	if !st.Mode().IsRegular() {
		// Refuse
		return "", fmt.Errorf("%s is not a plain file", rel)
	}
	// Read the owner
	sys, ok := st.Sys().(*syscall.Stat_t)
	// It must be owned by the user running the program
	if !ok || int(sys.Uid) != os.Geteuid() {
		// Refuse
		return "", fmt.Errorf("%s is not owned by the user running KslotFit", rel)
	}
	// Nobody else may write to it
	if st.Mode().Perm()&0o022 != 0 {
		// Refuse
		return "", fmt.Errorf("%s can be written by group or others", rel)
	}
	// Not absurdly big
	if st.Size() > uiFileMaxBytes {
		// Refuse
		return "", fmt.Errorf("%s is bigger than %d MiB", rel, uiFileMaxBytes>>20)
	}
	// Read it
	data, err := io.ReadAll(io.LimitReader(f, uiFileMaxBytes+1))
	// Report a problem
	if err != nil {
		// Report it
		return "", err
	}
	// Hand the text back
	return string(data), nil
}

// checkUIDir checks the whole folder at start: the folder, the ui folder, the page files and the language files must all be readable under the rules
func checkUIDir(dir string) error {
	// The folder itself
	if err := checkUIFolder(dir); err != nil {
		// Report it
		return err
	}
	// Every file (this also checks the ui folder)
	for name := range uiDiskFiles {
		// Read it once; the text is not kept
		if _, err := readUIFile(dir, name); err != nil {
			// Report it
			return err
		}
	}
	// The language files that exist must follow the same rules
	codes, err := diskLangCodes(dir)
	// Report a problem
	if err != nil {
		// Report it
		return err
	}
	// Read each one once; the text is not kept
	for _, c := range codes {
		// Check it
		if _, err := readUIRel(dir, "ui/lang/"+c+".js"); err != nil {
			// Report it
			return err
		}
	}
	// All good
	return nil
}

// pageText is the page shell: from the program, or from the folder in UI work
func (s *server) pageText() (string, error) {
	// Without --ui-dir the page of the program is served
	if s.uiDir == "" {
		// The stored page
		return indexHTML, nil
	}
	// Read it from the folder at every request, so that a reload shows a change
	return readUIFile(s.uiDir, "index.html")
}

// uiText is one page file (code, style or theme): from the program, or from the folder in UI work
func (s *server) uiText(name string, stored string) (string, error) {
	// Without --ui-dir the file of the program is served
	if s.uiDir == "" {
		// The stored file
		return stored, nil
	}
	// Read it from the folder at every request
	return readUIFile(s.uiDir, name)
}
