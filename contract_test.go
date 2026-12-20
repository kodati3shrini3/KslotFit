// Tests of the contract between the page and the program (branch A, part A5): the server, the contract file and the page must say the same
package main

import (
	"encoding/json" // encoding/json reads the contract file
	"os"            // os reads the contract file
	"reflect"       // reflect lists the fields of the answer types
	"regexp"        // regexp finds the calls in the page code
	"sort"          // sort makes lists comparable
	"strings"       // strings handles the field tags
	"testing"       // testing is the Go unit test framework
)

// contractFile is the shape of api-contract.json
type contractFile struct {
	APIVersion  int      `json:"apiVersion"`  // the contract version
	Routes      []route  `json:"routes"`      // every address of the interface
	Permissions []string `json:"permissions"` // every permission the server sends
}

// route is one address in the contract
type route struct {
	Path    string   `json:"path"`    // the address
	Method  string   `json:"method"`  // GET or POST
	Changes bool     `json:"changes"` // true when it changes something
	Answer  []string `json:"answer"`  // the top-level fields of the answer, when the contract fixes them
}

// loadContract reads the contract file next to the code
func loadContract(t *testing.T) contractFile {
	// Read the file
	data, err := os.ReadFile("api-contract.json")
	// It must exist
	if err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Decode it
	var c contractFile
	// It must be valid JSON of the right shape
	if err := json.Unmarshal(data, &c); err != nil {
		// Stop the test
		t.Fatal(err)
	}
	// Hand it back
	return c
}

// jsonFields lists the JSON names of the fields of a struct type, sorted
func jsonFields(v any) []string {
	// The type
	typ := reflect.TypeOf(v)
	// The names
	var out []string
	// Every field
	for i := 0; i < typ.NumField(); i++ {
		// The tag name, before any comma
		name := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
		// A field without a name is not part of the answer
		if name != "" && name != "-" {
			// Keep it
			out = append(out, name)
		}
	}
	// Sorted, so that lists compare
	sort.Strings(out)
	// Hand it back
	return out
}

// sorted returns a sorted copy of a list
func sorted(in []string) []string {
	// Copy it
	out := append([]string(nil), in...)
	// Sort the copy
	sort.Strings(out)
	// Hand it back
	return out
}

// TestContractMatchesServerRoutes proves the server has exactly the addresses of the contract, with the same read or change kind
func TestContractMatchesServerRoutes(t *testing.T) {
	// The contract
	c := loadContract(t)
	// The contract version is the one in the program
	if c.APIVersion != apiVersion {
		// Report
		t.Errorf("contract version %d, program version %d", c.APIVersion, apiVersion)
	}
	// What the contract says, by address
	want := map[string]bool{}
	// Every contract route
	for _, r := range c.Routes {
		// A change is a POST, a read is a GET
		if r.Changes != (r.Method == "POST") || (r.Method != "GET" && r.Method != "POST") {
			// Report
			t.Errorf("%s: method %s and changes=%v do not fit", r.Path, r.Method, r.Changes)
		}
		// Remember it
		want[r.Path] = r.Changes
	}
	// What the server has
	got := map[string]bool{}
	// Every route of the server
	for _, r := range (&server{}).apiRoutes() {
		// Remember it
		got[r.path] = r.changing
	}
	// The same addresses with the same kind
	if !reflect.DeepEqual(want, got) {
		// Report both
		t.Errorf("contract and server differ:\ncontract %v\nserver   %v", want, got)
	}
}

// TestContractFixesTheStateAnswer proves the state answer has exactly the fields of the contract and the permissions are the listed ones
func TestContractFixesTheStateAnswer(t *testing.T) {
	// The contract
	c := loadContract(t)
	// Find the state route
	var answer []string
	// Look through the routes
	for _, r := range c.Routes {
		// The state address
		if r.Path == "/api/state" {
			// Its fields
			answer = r.Answer
		}
	}
	// The contract must fix the fields
	if len(answer) == 0 {
		// Report
		t.Fatal("the contract does not list the fields of /api/state")
	}
	// The answer type has exactly these fields
	if got := jsonFields(stateAnswer{}); !reflect.DeepEqual(got, sorted(answer)) {
		// Report both
		t.Errorf("state answer fields differ from the contract:\nprogram  %v\ncontract %v", got, sorted(answer))
	}
	// The permissions are exactly the listed ones
	if got := jsonFields(Permissions{}); !reflect.DeepEqual(got, sorted(c.Permissions)) {
		// Report both
		t.Errorf("permissions differ from the contract:\nprogram  %v\ncontract %v", got, sorted(c.Permissions))
	}
}

// TestPageCallsOnlyTheContract proves the page code calls only addresses of the contract, in the right way, and uses only listed permissions
func TestPageCallsOnlyTheContract(t *testing.T) {
	// The contract by address
	c := loadContract(t)
	// Changing or not, by address
	changes := map[string]bool{}
	// Fill it
	for _, r := range c.Routes {
		// Remember it
		changes[r.Path] = r.Changes
	}
	// Every address named in the page code (a name that ends with a dash is the start of a name built later)
	for _, m := range regexp.MustCompile(`"(/api/[a-z-]*)`).FindAllStringSubmatch(appJS, -1) {
		// The text
		p := m[1]
		// A start of a name: some contract address must begin with it
		if strings.HasSuffix(p, "-") {
			// Look for one
			found := false
			// Every contract address
			for known := range changes {
				// A match
				if strings.HasPrefix(known, p) {
					// Found
					found = true
				}
			}
			// None is a failure
			if !found {
				// Report
				t.Errorf("the page builds addresses from %s, but the contract has none that starts so", p)
			}
			// Next
			continue
		}
		// A whole name must be in the contract
		if _, ok := changes[p]; !ok {
			// Report
			t.Errorf("the page calls %s, which is not in the contract", p)
		}
	}
	// A call with a body is a change
	for _, m := range regexp.MustCompile(`api\("(/api/[a-z-]+)"\s*,`).FindAllStringSubmatch(appJS, -1) {
		// It must be a change in the contract
		if !changes[m[1]] {
			// Report
			t.Errorf("the page sends a change to %s, but the contract says it only reads", m[1])
		}
	}
	// A call without a body is a read
	for _, m := range regexp.MustCompile(`api\("(/api/[a-z-]+)(?:"\s*\)|\?)`).FindAllStringSubmatch(appJS, -1) {
		// It must be a read in the contract
		if changes[m[1]] {
			// Report
			t.Errorf("the page reads %s, but the contract says it changes something", m[1])
		}
	}
	// The permissions the page asks for must exist
	known := map[string]bool{}
	// The listed ones
	for _, p := range c.Permissions {
		// Remember it
		known[p] = true
	}
	// Every permission named in the page code
	for _, m := range regexp.MustCompile(`allowed\([a-z]+, "([A-Za-z]+)"\)`).FindAllStringSubmatch(appJS, -1) {
		// It must be listed
		if !known[m[1]] {
			// Report
			t.Errorf("the page asks for the permission %s, which the contract does not list", m[1])
		}
	}
}

// TestPermissionsFollowTheRole proves an administrator may do everything and a normal user nothing that changes
func TestPermissionsFollowTheRole(t *testing.T) {
	// The administrator
	if p := permissionsFor(true); !(p.Install && p.SaveSettings && p.Apply && p.LoadModels) {
		// Report
		t.Errorf("administrator: %+v", p)
	}
	// The normal user
	if p := permissionsFor(false); p.Install || p.SaveSettings || p.Apply || p.LoadModels {
		// Report
		t.Errorf("normal user: %+v", p)
	}
}
