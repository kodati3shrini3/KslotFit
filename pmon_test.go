// Step G-4.2: unit tests for the per-workload compute share
// Simple description: proves with sample pmon text and a fake /proc that the
// share of GPU time is read per process and linked to the right pod.

// Package main is the same package as the code under test
package main

// Import the standard library packages used by the tests
import (
	"encoding/json"     // json reads the answer of the address
	"errors"            // errors makes a "file not found" for the fake /proc
	"net/http"          // http holds the status codes
	"net/http/httptest" // httptest calls the handler without a network
	"strings"           // strings builds the sample text
	"testing"           // testing is the Go unit test framework
	"time"              // time sets the age of the readings
)

// sampleCgroup builds the text of a /proc/<pid>/cgroup file for a pod id (underscores as Kubernetes writes them)
func sampleCgroup(uid string) string {
	// The path style used by K3s with systemd cgroups
	return "0::/kubepods.slice/kubepods-burstable.slice/kubepods-burstable-pod" + strings.ReplaceAll(uid, "-", "_") + ".slice/cri-containerd-abc.scope\n"
}

// TestParsePmonLine checks headers, numbers, dashes and garbage
func TestParsePmonLine(t *testing.T) {
	// A header line is skipped
	if _, _, ok := parsePmonLine("# gpu         pid   type     sm    mem"); ok {
		// Report the wrong result
		t.Fatal("header must be skipped")
	}
	// A compute row with a number is read
	pid, row, ok := parsePmonLine("    0     1743735     C     62      0      -      -      -      -    VLLM::EngineCor")
	// Check process id, type and share
	if !ok || pid != 1743735 || row.Type != "C" || row.Sm != 62 {
		// Report the wrong result
		t.Fatalf("unexpected: %d %+v %v", pid, row, ok)
	}
	// A dash means the process did not compute
	_, row, ok = parsePmonLine("    0     156664     C      -      -      -      -      -      -    VLLM::EngineCor")
	// The share is -1
	if !ok || row.Sm != -1 {
		// Report the wrong result
		t.Fatalf("dash must give -1: %+v %v", row, ok)
	}
	// A line without a process id is skipped
	if _, _, ok := parsePmonLine("garbage line with words here"); ok {
		// Report the wrong result
		t.Fatal("garbage must be skipped")
	}
	// An empty line is skipped
	if _, _, ok := parsePmonLine(""); ok {
		// Report the wrong result
		t.Fatal("empty line must be skipped")
	}
}

// TestSetBatchLastWins checks that the second sample of a process overrides the first and that ended processes vanish
func TestSetBatchLastWins(t *testing.T) {
	// A fresh sampler for this test
	p := &pmonSampler{rows: map[int]pmonRow{}}
	// An older batch with a process that will end
	p.setBatch("    0   999     C     10      0      -      -      -      -    old\n", time.Now())
	// A new batch with two samples of the same process: dash first, number second
	p.setBatch("    0   111     C      -      -      -      -      -      -    a\n    0   111     C     40      0      -      -      -      -    a\n", time.Now())
	// Read the result
	rows, ok := p.snapshot()
	// The second sample wins, the old process is gone
	if !ok || len(rows) != 1 || rows[111].Sm != 40 {
		// Report the wrong result
		t.Fatalf("unexpected: %+v %v", rows, ok)
	}
}

// TestSnapshotStale checks that an old reading is not trusted
func TestSnapshotStale(t *testing.T) {
	// A sampler whose newest reading is older than the limit
	p := &pmonSampler{rows: map[int]pmonRow{}}
	// Store a reading from a minute ago
	p.setBatch("    0   111     C     40      0      -      -      -      -    a\n", time.Now().Add(-time.Minute))
	// Ask for the readings
	if _, ok := p.snapshot(); ok {
		// Report the wrong result
		t.Fatal("a reading from a minute ago must not be fresh")
	}
	// A sampler that never read anything is not fresh either
	if _, ok := (&pmonSampler{rows: map[int]pmonRow{}}).snapshot(); ok {
		// Report the wrong result
		t.Fatal("an empty sampler must not be fresh")
	}
}

// TestPodShares checks the link from process to pod, the sum per pod, idle pods and skipped processes
func TestPodShares(t *testing.T) {
	// Two pod ids
	uidA, uidB := "47bfccfd-75f9-422a-95ed-301b82719d56", "8e0d8288-1aa7-4d1b-bcc6-75a2a821ebde"
	// Fake /proc: process 1 and 2 belong to pod A (two processes), 3 to pod B, 4 is outside Kubernetes, 5 is gone
	oldRead := readFile
	// Restore the real reader at the end
	defer func() { readFile = oldRead }()
	// The fake reader
	readFile = func(name string) ([]byte, error) {
		// Answer by process id
		switch name {
		case "/proc/1/cgroup", "/proc/2/cgroup":
			// Pod A
			return []byte(sampleCgroup(uidA)), nil
		case "/proc/3/cgroup":
			// Pod B
			return []byte(sampleCgroup(uidB)), nil
		case "/proc/4/cgroup":
			// A process outside Kubernetes
			return []byte("0::/user.slice/user-1000.slice/session-3.scope\n"), nil
		}
		// Process 5 ended meanwhile
		return nil, errors.New("no such process")
	}
	// Readings: A computes (30 and 20), B is idle (dash), 4 is graphics, 5 is gone, 6 is graphics of a pod
	sampler.setBatch(strings.Join([]string{
		"    0   1     C     30      0      -      -      -      -    a",
		"    0   2     C     20      0      -      -      -      -    a",
		"    0   3     C      -      -      -      -      -      -    b",
		"    0   4     C     55      0      -      -      -      -    x",
		"    0   5     C     11      0      -      -      -      -    gone",
		"    0   6     G     90      0      -      -      -      -    Xorg",
	}, "\n"), time.Now())
	// Read the shares
	shares, ok := podShares()
	// Pod A is the sum 50, pod B is 0, nothing else appears
	if !ok || len(shares) != 2 || shares[uidA] != 50 || shares[uidB] != 0 {
		// Report the wrong result
		t.Fatalf("unexpected: %+v %v", shares, ok)
	}
}

// TestHandleCompute checks the address: shares with ok=true when fresh, ok=false when not
func TestHandleCompute(t *testing.T) {
	// Do not start a real reader
	oldStart := startPmon
	// Restore at the end
	defer func() { startPmon = oldStart }()
	// A start that only counts
	started := 0
	// The fake start
	startPmon = func(cfg Config) { started++ }
	// A fresh sampler for the whole program during this test
	oldSampler := sampler
	// Restore at the end
	defer func() { sampler = oldSampler }()
	// The test sampler
	sampler = &pmonSampler{rows: map[int]pmonRow{}}
	// A fake /proc with one pod process
	oldRead := readFile
	// Restore at the end
	defer func() { readFile = oldRead }()
	// The fake reader
	readFile = func(name string) ([]byte, error) {
		return []byte(sampleCgroup("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")), nil
	}
	// A server with default settings
	s := &server{cfg: defaultConfig(), token: "t"}
	// Ask once without any reading: not ok, reader started
	rec := httptest.NewRecorder()
	// Build the request for the local host
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8762/api/compute", nil)
	// The test window's key goes with every request
	req.Header.Set("X-KslotFit-Token", "t")
	// Call the handler through the guard
	s.guard(false, s.handleCompute)(rec, req)
	// Read the answer
	var a struct {
		Ok     bool           `json:"ok"`     // true when fresh readings exist
		Shares map[string]int `json:"shares"` // share per pod
	}
	// Decode it
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || a.Ok || started != 1 {
		// Report the wrong result
		t.Fatalf("first answer: %s started=%d err=%v", rec.Body.String(), started, err)
	}
	// Store a fresh reading and ask again
	sampler.setBatch("    0   7     C     73      0      -      -      -      -    v\n", time.Now())
	// New recorder
	rec = httptest.NewRecorder()
	// Call again; the reader must not be started a second time
	s.guard(false, s.handleCompute)(rec, req)
	// Decode it
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || !a.Ok || a.Shares["aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"] != 73 || started != 1 {
		// Report the wrong result
		t.Fatalf("second answer: %s started=%d err=%v", rec.Body.String(), started, err)
	}
}
