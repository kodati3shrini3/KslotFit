// Tests of the change lock (branch E): one holder at a time, release, a leftover file and a planted link
package main

import (
	"os"            // os makes the test files and links
	"path/filepath" // filepath builds the test paths
	"strconv"       // strconv turns the process number into text
	"strings"       // strings looks into the messages
	"sync"          // sync runs many takers together
	"sync/atomic"   // atomic counts the winners without a race
	"testing"       // testing is the Go unit test framework
)

// lockTestConfig gives a config whose backup folder is a private test folder
func lockTestConfig(t *testing.T) Config {
	// Start from an empty config
	var c Config
	// The backup folder
	c.BackupDir = t.TempDir()
	// Return it
	return c
}

// TestLockOneHolderAtATime checks that a second taker is refused with a message that names the holder, and that release frees the lock
func TestLockOneHolderAtATime(t *testing.T) {
	// The config
	cfg := lockTestConfig(t)
	// The first taker
	unlock, err := lock(cfg)
	// It must get the lock
	if err != nil {
		// Report
		t.Fatal(err)
	}
	// The second taker must be refused
	if u2, err2 := lock(cfg); err2 == nil {
		// Release it so the test ends clean
		u2()
		// Report
		t.Fatal("a second taker got the lock")
	} else if !strings.Contains(err2.Error(), "another KslotFit change is running") || !strings.Contains(err2.Error(), "process "+itoaPid()) {
		// The message must say what is going on and who holds it
		t.Fatalf("message: %v", err2)
	}
	// Release the first
	unlock()
	// Now a new taker must succeed
	u3, err3 := lock(cfg)
	// Check it
	if err3 != nil {
		// Report
		t.Fatalf("lock after release: %v", err3)
	}
	// Release again
	u3()
}

// itoaPid is this test program's process number as text
func itoaPid() string {
	// The same text the lock writes
	return pidText()
}

// pidText is the process number of this test program
func pidText() string {
	// Convert the number
	return strconv.Itoa(os.Getpid())
}

// TestLockLeftoverFileDoesNotBlock checks that a lock file left behind (even with a living process number) does not block, because nobody holds the kernel lock
func TestLockLeftoverFileDoesNotBlock(t *testing.T) {
	// The config
	cfg := lockTestConfig(t)
	// A leftover file that names this very process, as a recycled number would
	if err := os.WriteFile(filepath.Join(cfg.BackupDir, "kslotfit.lock"), []byte(pidText()+"\n"), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Taking the lock must work
	unlock, err := lock(cfg)
	// Check it
	if err != nil {
		// Report
		t.Fatalf("a leftover file blocked the lock: %v", err)
	}
	// Release
	unlock()
}

// TestLockManyTakersOneWinner checks that of many simultaneous takers exactly one wins
func TestLockManyTakersOneWinner(t *testing.T) {
	// The config
	cfg := lockTestConfig(t)
	// Count the winners
	var winners int32
	// Wait for all takers
	var wg sync.WaitGroup
	// Keep the winners' releases until the end
	var mu sync.Mutex
	// The release functions
	var releases []func()
	// Twenty takers at once
	for i := 0; i < 20; i++ {
		// One more taker
		wg.Add(1)
		// Start it
		go func() {
			// Done at the end
			defer wg.Done()
			// Try to take the lock
			if u, err := lock(cfg); err == nil {
				// Count the win
				atomic.AddInt32(&winners, 1)
				// Keep the release for later
				mu.Lock()
				// Store it
				releases = append(releases, u)
				// Unlock the list
				mu.Unlock()
			}
		}()
	}
	// Wait for all
	wg.Wait()
	// Exactly one winner
	if atomic.LoadInt32(&winners) != 1 {
		// Report
		t.Fatalf("winners: %d", winners)
	}
	// Release the winner
	for _, u := range releases {
		// Release
		u()
	}
}

// TestLockRefusesPlantedLink checks that a link at the lock file name is not followed
func TestLockRefusesPlantedLink(t *testing.T) {
	// The config
	cfg := lockTestConfig(t)
	// A target that must stay as it is
	target := filepath.Join(t.TempDir(), "target.txt")
	// It holds a known text
	if err := os.WriteFile(target, []byte("keep me\n"), 0o600); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Plant the link at the lock name
	if err := os.Symlink(target, filepath.Join(cfg.BackupDir, "kslotfit.lock")); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Taking the lock must fail
	if u, err := lock(cfg); err == nil {
		// Release it
		u()
		// Report
		t.Fatal("the lock followed a link")
	}
	// The target must be untouched
	safeFileUntouched(t, target)
}
