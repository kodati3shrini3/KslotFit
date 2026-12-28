// Tests of the key gate of the window (branch A, parts A2 to A4): the page holds no secret, every /api address needs the key, the page policy forbids inline script
package main

import (
	"net/http" // net/http gives the status codes
	"strings"  // strings looks into the texts
	"testing"  // testing is the Go unit test framework
)

// keyCall sends one request with a key header (or none) and returns the status code
func keyCall(h http.Handler, method, path, key string) int {
	// The helper call() already sets the header when a key is given
	code, _ := call(h, method, path, "127.0.0.1:8762", key, "")
	// Only the code matters here
	return code
}

// TestKeyGateOnEveryAPIAddress proves reads and changes are refused without the right key and answered with it
func TestKeyGateOnEveryAPIAddress(t *testing.T) {
	// A window on a pretend cluster; its key is "secret"
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// Every read address of the interface
	for _, p := range []string{"/api/state", "/api/log", "/api/compute", "/api/install-info", "/api/plan", "/api/advice", "/api/model-check?action=load&name=x"} {
		// No key: refused
		if c := keyCall(h, "GET", p, ""); c != http.StatusForbidden {
			t.Errorf("%s without key: code %d, want 403", p, c)
		}
		// A wrong key: refused
		if c := keyCall(h, "GET", p, "wrong"); c != http.StatusForbidden {
			t.Errorf("%s with a wrong key: code %d, want 403", p, c)
		}
		// The right key: answered (any code but the refusal; some addresses ask for more input)
		if c := keyCall(h, "GET", p, "secret"); c == http.StatusForbidden {
			t.Errorf("%s with the right key was refused", p)
		}
	}
	// A change still needs POST as well as the key
	if c := keyCall(h, "GET", "/api/apply", "secret"); c != http.StatusForbidden {
		t.Errorf("a change by GET: code %d, want 403", c)
	}
}

// TestKeyGateLeavesPagesOpen proves the page, its files, the logos and the Help page need no key (they hold no secret)
func TestKeyGateLeavesPagesOpen(t *testing.T) {
	// A window on a pretend cluster
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// The static addresses
	for _, p := range []string{"/", "/ui/app.js", "/ui/app.css", "/ui/theme.js", "/assets/favicon.png", "/help"} {
		// Each must answer without a key
		if w := get(h, p, "127.0.0.1:8762"); w.Code != http.StatusOK {
			t.Errorf("%s: code %d, want 200", p, w.Code)
		}
	}
}

// TestPageHoldsNoSecret proves the served page and its files contain neither the key nor a placeholder for it
func TestPageHoldsNoSecret(t *testing.T) {
	// A window on a pretend cluster; its key is "secret"
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// The page and its three files
	for _, p := range []string{"/", "/ui/app.js", "/ui/app.css", "/ui/theme.js"} {
		// Read the text
		body := get(h, p, "127.0.0.1:8762").Body.String()
		// No placeholder and no key value
		if strings.Contains(body, "{{TOKEN}}") || strings.Contains(body, `"secret"`) || strings.Contains(body, "const TOKEN") {
			t.Errorf("%s carries a secret or a placeholder", p)
		}
	}
}

// TestPagePolicyForbidsInlineScript proves the page policy allows scripts only from the window itself
func TestPagePolicyForbidsInlineScript(t *testing.T) {
	// A window on a pretend cluster
	_, h := newTestServer(t, &fakeCluster{text: sampleSlicing, allocatable: 2})
	// The policy of the page
	csp := get(h, "/", "127.0.0.1:8762").Header().Get("Content-Security-Policy")
	// Scripts only from the window itself, and no other site, frame or form target
	for _, want := range []string{"script-src 'self'", "connect-src 'self'", "frame-ancestors 'none'", "base-uri 'none'", "form-action 'none'"} {
		// Each part must be there
		if !strings.Contains(csp, want) {
			t.Errorf("the policy lacks %s: %s", want, csp)
		}
	}
	// The script part must not allow inline script
	for _, part := range strings.Split(csp, ";") {
		// Find the script rule
		if strings.HasPrefix(strings.TrimSpace(part), "script-src") && strings.Contains(part, "unsafe-inline") {
			t.Errorf("the script rule allows inline script: %s", part)
		}
	}
}
