// Step H-2 (hardening, branch C): safe file handling for files that root opens in places a normal user may change
// Simple description: helpers that never follow a symbolic link at the last part of a path, read only the end of a big log,
// and create a fresh file without writing through a link that someone put there.
package main

import (
	"bytes"   // bytes finds line breaks in the log text
	"errors"  // errors recognises the "this is a link" error
	"io"      // io reads the end of a file
	"os"      // os opens files
	"syscall" // syscall names the no-follow flag and the link error
)

// logTailBytes is how much of the end of the log the window reads (a big log is never read whole)
const logTailBytes = 256 * 1024

// isLinkError tells whether an open failed because the last part of the path is a symbolic link
func isLinkError(err error) bool {
	// With the no-follow flag Linux answers "too many levels of symbolic links"
	return errors.Is(err, syscall.ELOOP)
}

// openReadNoFollow opens a file for reading and refuses a symbolic link at the last part of the path
func openReadNoFollow(path string) (*os.File, error) {
	// The no-follow flag makes the open fail on a link instead of reading what it points to
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
}

// readTail returns at most max bytes from the end of an open file, starting at a whole line
func readTail(f *os.File, max int64) ([]byte, error) {
	// The size tells where to start
	st, err := f.Stat()
	// A file that cannot be measured cannot be read
	if err != nil {
		// Report it
		return nil, err
	}
	// Start at the beginning unless the file is bigger than the limit
	start := int64(0)
	// A big file: start so that only the last max bytes are read
	if st.Size() > max {
		// Skip the older part
		start = st.Size() - max
	}
	// Go to the start
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		// Report it
		return nil, err
	}
	// Read to the end (at most max bytes, plus whatever was added meanwhile, which io.LimitReader cuts off)
	data, err := io.ReadAll(io.LimitReader(f, max+4096))
	// Report a read problem
	if err != nil {
		// Report it
		return nil, err
	}
	// When the start was in the middle of the file the first line is probably cut: drop it
	if start > 0 {
		// Find the first line break
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			// Keep what follows it
			data = data[i+1:]
		}
	}
	// Return the end of the file
	return data, nil
}

// createFresh creates a new file for writing; whatever stood at that path (a file or a symbolic link) is removed first and never written through
func createFresh(path string, mode os.FileMode) (*os.File, error) {
	// Remove the old thing itself (a link is removed, not followed); a missing file is fine
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Report it
		return nil, err
	}
	// The exclusive flag fails if something appeared again in the meantime, so a link planted now is refused
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, mode)
}
