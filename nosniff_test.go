// Test of the nosniff header on the page, the help page and the pictures (hardening)
// Simple description: the browser must never guess another type for these answers
package main

import (
	"net/http" // net/http gives the status codes
	"testing"  // testing is the Go unit test framework
)

// TestPagesAndAssetsSendNosniff proves every page and picture tells the browser not to guess its type
func TestPagesAndAssetsSendNosniff(t *testing.T) {
	// A window on a pretend cluster
	_, h := newTestServer(t, &fakeCluster{})
	// The main page, the help page and the five pictures
	for _, p := range []string{"/", "/help", "/assets/kslotfit-logo.png", "/assets/termgate-logo.png", "/assets/favicon.png", "/assets/kslotfit-icon.png", "/assets/tombacat.jpg"} {
		// Ask for it as the local window would
		w := get(h, p, "127.0.0.1:8762")
		// It must be served, and it must carry the header
		if w.Code != http.StatusOK || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: code %d, nosniff header %q", p, w.Code, w.Header().Get("X-Content-Type-Options"))
		}
	}
}
