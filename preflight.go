// Step G-3.3 (updated in G-3.6b): kslotfit preflight
// Simple description: a checklist before takeoff. It answers one question:
// "can this machine use kslotfit safely?" It is read-only and changes nothing.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"fmt"          // fmt builds the detail texts
	"io"           // io is the place the checklist is printed to
	"net"          // net tests whether the GUI port is free
	"os/exec"      // exec looks for kubectl and nvidia-smi
	"runtime"      // runtime tells the operating system and CPU type
	"strconv"      // strconv turns port numbers into text and back
	"unicode/utf8" // utf8 counts characters for the name column
)

// Check is one line of the checklist
type Check struct {
	Name   string // what was checked
	OK     bool   // true when the check passed
	Info   bool   // true when the line is information only (never fails the preflight)
	Detail string // what was found
	Warn   bool   `json:"-"` // a failed line that is shown as a warning and does not stop an installation
}

// checksPass tells whether no check of a checklist failed
func checksPass(cs []Check) bool {
	// Look at every line
	for _, c := range cs {
		// A failed line that is not information fails the whole checklist
		if !c.OK && !c.Info {
			// Report the failure
			return false
		}
	}
	// Nothing failed
	return true
}

// installChecksPass is checksPass for installing: failed warning lines do not stop it
func installChecksPass(cs []Check) bool {
	// Look at every line
	for _, c := range cs {
		// Only a failed line that is neither information nor a warning stops the installation
		if !c.OK && !c.Info && !c.Warn {
			// Report the failure
			return false
		}
	}
	// Nothing blocks the installation
	return true
}

// lookPath finds a program on the machine; tests replace it
var lookPath = exec.LookPath

// Symbols shown in front of each checklist line
const (
	symbolPass = "✔" // check passed
	symbolFail = "✖" // check failed
	symbolInfo = "ℹ" // information only
	symbolWarn = "⚠" // warning
)

// runPreflight runs every check and returns the checklist
// (skipPort is true when the GUI itself already holds the port)
func runPreflight(cfg Config, skipPort bool) []Check { return runPreflightIn(cfg, skipPort, "en") }

// runPreflightIn runs the checks and writes the names and details in a language (the window asks for English and translates them itself)
func runPreflightIn(cfg Config, skipPort bool, lang string) []Check {
	// Prepare the checklist
	var cs []Check
	// add appends one pass or fail line
	add := func(name string, ok bool, detail string) {
		// Append the line to the checklist
		cs = append(cs, Check{Name: tr(lang, name), OK: ok, Detail: detail})
	}
	// info appends one information line
	info := func(name, detail string) {
		// Append the line to the checklist
		cs = append(cs, Check{Name: tr(lang, name), OK: true, Info: true, Detail: detail})
	}

	// Check 1: the operating system must be Linux
	add("Operating system", runtime.GOOS == "linux", runtime.GOOS+" "+runtime.GOARCH)

	// Check 2: kubectl must be installed
	kubectl, err := lookPath(cfg.KubectlPath)
	// Record where kubectl was found or that it is missing
	add("kubectl installed", err == nil, orError(kubectl, err))

	// Check 3: nvidia-smi must be installed
	smi, err := lookPath(cfg.NvidiaSmiPath)
	// Record where nvidia-smi was found or that it is missing
	add("nvidia-smi installed", err == nil, orError(smi, err))

	// Remember where the cluster checks start
	first := len(cs)

	// Check 4: the cluster must answer and offer GPU slots on at least one node
	nodes, err := readNodes(cfg)
	// Decide pass or fail and describe what was found
	switch {
	// The cluster did not answer
	case err != nil:
		// Record the failure
		add("Cluster reachable with GPU node", false, err.Error())
	// The cluster answered but no node offers GPU slots
	case len(nodes) == 0:
		// Record the failure
		add("Cluster reachable with GPU node", false, trf(lang, "no node offers %s", cfg.ResourceName))
	// At least one GPU node exists
	default:
		// Describe the first GPU node
		add("Cluster reachable with GPU node", true, trf(lang, "%d GPU node(s); %s offers %d slot(s), physical GPUs: %s", len(nodes), nodes[0].Name, nodes[0].Allocatable, orDash(nodes[0].GpuCount)))
	}

	// Check 5: the device plugin DaemonSet must exist
	_, err = run(cfg, cfg.KubectlPath, "get", "daemonset", cfg.DaemonSetName, "-n", cfg.Namespace, "-o", "name")
	// Record whether the DaemonSet was found
	add("Device plugin DaemonSet", err == nil, orError(cfg.Namespace+"/"+cfg.DaemonSetName, err))

	// Check 6: the time-slicing ConfigMap must exist and contain exactly one replicas line
	text, err := readConfigMapText(cfg)
	// Start with an unknown replicas value
	replicas := 0
	// Read the replicas value when the ConfigMap was found
	if err == nil {
		// Find the single replicas line
		replicas, err = parseReplicas(text)
	}
	// Record the replicas value or the problem
	add("Time-slicing ConfigMap", err == nil, orError(trf(lang, "%s/%s key %q, replicas = %d", cfg.Namespace, cfg.ConfigMapName, cfg.ConfigMapKey, replicas), err))

	// Cluster checks 4 to 6 only warn at install: the cluster may be stopped
	for i := first; i < len(cs); i++ {
		// Mark the line as a warning
		cs[i].Warn = true
	}

	// Check 7: the memory pool must be readable and large enough
	var st State
	// Read the memory pool
	err = readMemory(cfg, &st)
	// Decide pass or fail and describe what was found
	if err != nil {
		// Record the failure
		add("Memory pool", false, err.Error())
	} else {
		// Compare the pool with the configured minimum
		add("Memory pool", st.PoolGiB >= cfg.MinPoolGiB, trf(lang, "%.1f GiB (%s memory, GPU: %s), minimum is %.0f GiB", st.PoolGiB, st.MemSource, orDash(st.GpuName), cfg.MinPoolGiB))
	}

	// Check 8: GPU memory per process must be readable
	procs, err := readProcs(cfg)
	// Record how many GPU processes were seen
	add("GPU memory per process", err == nil, orError(trf(lang, "%d GPU process(es) visible", len(procs)), err))

	// Check 9: the GUI port must be free (not checked when the GUI itself is using it)
	if skipPort {
		// The running GUI holds the port, so there is nothing to check
		info("GUI port", trf(lang, "%s is in use by this KslotFit window", cfg.ListenAddress))
	} else if free, suggestion := portFree(cfg.ListenAddress); free {
		// The configured port can be used
		add("GUI port", true, trf(lang, "%s is free", cfg.ListenAddress))
	} else {
		// The configured port is taken, so suggest another one
		add("GUI port", false, trf(lang, "%s is in use; suggested free address: %s", cfg.ListenAddress, orDash(suggestion)))
	}

	// Information: apply mode needs root, the read-only commands do not
	if isRoot() {
		// Running as root
		info("Root (sudo)", tr(lang, "running as root; apply mode is possible"))
	} else {
		// Running as a normal user
		info("Root (sudo)", tr(lang, "not root; fine for preflight, report and GUI view. Apply mode needs sudo"))
	}
	// Return the finished checklist
	return cs
}

// portFree tests whether the address can be opened and suggests the next free port if not
func portFree(addr string) (bool, string) {
	// Try to open the configured address
	ln, err := net.Listen("tcp", addr)
	// Opening worked, so the port is free
	if err == nil {
		// Close it again at once
		ln.Close()
		// Report that the port is free
		return true, ""
	}
	// Split the address into host and port
	host, portText, err := net.SplitHostPort(addr)
	// An unreadable address cannot be improved
	if err != nil {
		// Report no suggestion
		return false, ""
	}
	// Turn the port text into a number
	port, err := strconv.Atoi(portText)
	// An unreadable port cannot be improved
	if err != nil {
		// Report no suggestion
		return false, ""
	}
	// Try the next 20 ports one by one
	for p := port + 1; p <= port+20 && p <= 65535; p++ {
		// Build the candidate address
		cand := net.JoinHostPort(host, strconv.Itoa(p))
		// Try to open the candidate
		ln, err := net.Listen("tcp", cand)
		// Skip candidates that are taken
		if err != nil {
			// Go to the next port
			continue
		}
		// Close the candidate again at once
		ln.Close()
		// Suggest this free address
		return false, cand
	}
	// No free port was found nearby
	return false, ""
}

// orError returns the detail text, or the error text when there is an error
func orError(detail string, err error) string {
	// Prefer the error text
	if err != nil {
		// Return what went wrong
		return err.Error()
	}
	// Return the normal detail
	return detail
}

// orDash returns a dash for an empty text so the output stays readable
func orDash(s string) string {
	// Replace an empty text
	if s == "" {
		// Return a dash
		return "-"
	}
	// Return the text unchanged
	return s
}

// printChecks prints the checklist and returns true when no check failed
func printChecks(w io.Writer, cs []Check) bool { return printChecksIn(w, cs, "en") }

// printChecksIn prints the checklist; the names and details were already written in a language by runPreflightIn
func printChecksIn(w io.Writer, cs []Check, _ string) bool {
	// The name column is as wide as the longest name (at least 32 characters), so that a longer translated name does not push its line out of line
	width := 32
	// Look at every name
	for _, c := range cs {
		// Count characters, not bytes
		if n := utf8.RuneCountInString(c.Name); n > width {
			// Wider
			width = n
		}
	}
	// Assume success until a check fails
	allOK := true
	// Print every line
	for _, c := range cs {
		// Choose the symbol for this line
		sym := symbolPass
		// Information lines get the information symbol
		if c.Info {
			// Use the information symbol
			sym = symbolInfo
		} else if !c.OK && c.Warn {
			// A failed cluster line gets the warning symbol; the preflight command still reports it as not ready
			sym, allOK = symbolWarn, false
		} else if !c.OK {
			// Failed lines get the fail symbol and fail the whole preflight
			sym, allOK = symbolFail, false
		}
		// Print symbol, name and detail
		fmt.Fprintf(w, "%s %-*s %s\n", sym, width, c.Name, c.Detail)
	}
	// Return the overall answer
	return allOK
}
