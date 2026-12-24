// Step G-3.3 (updated in G-3.6): kslotfit command line entry point
// Simple description: reads the command the user typed and starts the matching part.
// Read-only commands: report, preflight, version, help. Window: gui.
// Changing commands: install, uninstall, apply, rollback.

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"flag" // flag reads options such as --config
	"fmt"  // fmt prints text
	"os"   // os gives the typed command and sets the exit code
)

// version is the kslotfit version shown by the version command
const version = "0.1.0-pre2"   // bug report case: the version a user quotes

// Exit codes agreed in the design
const (
	exitOK         = 0 // everything worked
	exitError      = 1 // a general error happened
	exitRefused    = 2 // preflight or budget refused
	exitRolledBack = 3 // a change failed and was rolled back
	exitRollbackKO = 4 // the rollback itself failed
)

// usage prints the short help text
func usage() {
	// Print the name and the available commands
	fmt.Println("KslotFit " + version + " - sets GPU time-slices from real memory capacity")
	// Print an empty line
	fmt.Println()
	// Print how to call the tool
	fmt.Println("Usage: kslotfit <command> [--config FILE]")
	// Print an empty line
	fmt.Println()
	// Describe the report command
	fmt.Println("  report      current state, budget, proposal, risks and commands (read-only, default)")
	// Describe the optional wanted value of the report
	fmt.Println("              add --replicas N to check a wanted number of slots")
	// Describe the preflight command
	fmt.Println("  preflight   checklist: can this machine use KslotFit safely (read-only)")
	// Describe the gui command
	fmt.Println("  gui         opens the KslotFit window in the browser (local only); sudo is needed to install or apply there")
	// Describe the option for work on the page
	fmt.Println("              --ui-dir FOLDER reads the page files from a folder you own, for work on the page (development)")
	// Describe the install command
	fmt.Println("  install     shows the prerequisites, asks you to type install or yes, then creates settings and folders (needs sudo)")
	// Describe the uninstall command
	fmt.Println("  uninstall   removes the settings file, the installed program and the icon files; keeps backups and logs (needs sudo and --confirm)")
	// Describe the apply command
	fmt.Println("  apply       CHANGES the cluster: backup, set replicas, restart plugin, verify, auto-rollback")
	// Describe the options of the apply command
	fmt.Println("              needs sudo and --confirm; --replicas N; --rehearse-rollback undoes a good change on purpose;\n              a real change is refused until one rehearsal has passed (setting requireRollbackProof)")
	fmt.Println("              refused while the GPU has load (running pods or compute); cut the load first or add --accept-load")
	// Describe the rollback command
	fmt.Println("  rollback    CHANGES the cluster: restores the newest backup; needs sudo and --confirm")
	// Describe the version command
	fmt.Println("  version     print the version")
	// Describe the help command
	fmt.Println("  help        print this help")
}

// main picks the command and returns its exit code to the system
func main() {
	// Run the tool and hand its exit code to the operating system
	os.Exit(realMain(os.Args[1:]))
}

// realMain does the work and returns the exit code (kept separate so it can be tested)
func realMain(args []string) int {
	// Without a command run the report, because report mode is the safe default
	if len(args) == 0 {
		// Use the report command
		args = []string{"report"}
	}
	// Prepare the option reader for the options after the command
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	// Define the --config option with the default settings path
	configPath := fs.String("config", defaultConfigPath, "path of the KslotFit settings file")
	// Define the --replicas option for a wanted number of slots (0 means "use the proposal")
	wanted := fs.Int("replicas", 0, "wanted number of slots to check")
	// Define the --confirm option; without it apply and rollback change nothing
	confirm := fs.Bool("confirm", false, "really change the cluster (apply and rollback)")
	// Define the --rehearse-rollback option for the rollback rehearsal
	rehearse := fs.Bool("rehearse-rollback", false, "apply, verify, then undo on purpose to prove rollback works")
	// Define the --accept-load option: the user accepts that running work may be lost
	acceptLoad := fs.Bool("accept-load", false, "accept that running GPU work may be interrupted (otherwise cut the load first)")
	// Define the --ui-dir option: read the page files from a folder (for work on the page; the folder must belong to the user running the window)
	uiDir := fs.String("ui-dir", "", "gui only: read the page files from this folder (for work on the page)")
	// Read the options
	if err := fs.Parse(args[1:]); err != nil {
		// A wrong option is a general error
		return exitError
	}
	// Pick the command
	switch args[0] {
	// Print the version
	case "version":
		// Show the version text
		fmt.Println("KslotFit " + version)
		// Nothing went wrong
		return exitOK
	// Print the help
	case "help", "-h", "--help":
		// Show the help text
		usage()
		// Nothing went wrong
		return exitOK
	// Print the report
	case "report":
		// Load the settings (defaults when the file is missing)
		cfg, _, err := loadConfig(*configPath)
		// Broken settings are a general error
		if err != nil {
			// Show the problem
			fmt.Fprintln(os.Stderr, symbolFail+" "+err.Error())
			// Report the error
			return exitError
		}
		// Print the title
		fmt.Println("KslotFit report (dry-run, changes nothing)")
		// Read the live state
		st, err := readState(cfg)
		// A state that cannot be read is a general error
		if err != nil {
			// Show the problem
			fmt.Fprintln(os.Stderr, symbolFail+" "+err.Error())
			// Report the error
			return exitError
		}
		// Print the report and return its exit code
		return printReport(os.Stdout, cfg, st, *wanted, *wanted != 0)
	// Open the window, install or uninstall
	case "gui", "install", "uninstall":
		// Load the settings (defaults when the file is missing)
		cfg, _, err := loadConfig(*configPath)
		// Broken settings are a general error
		if err != nil {
			// Show the problem
			fmt.Fprintln(os.Stderr, symbolFail+" "+err.Error())
			// Report the error
			return exitError
		}
		// Pick the part to start
		switch args[0] {
		// The window in the browser
		case "gui":
			// Start the local web server and stay until it is stopped
			return runGUI(cfg, *configPath, *uiDir)
		// The installation in the terminal
		case "install":
			// Show the prerequisites and ask for the typed word
			return installTerminal(cfg, *configPath, os.Stdin, os.Stdout)
		}
		// Uninstall changes the machine, so it needs --confirm
		if !*confirm {
			// Explain how to really run it
			fmt.Println(symbolInfo + " uninstall removes the settings file, the installed program and the icon files. Nothing was removed. Add --confirm.")
			// Report the refusal
			return exitRefused
		}
		// Remove settings and program
		return uninstall(*configPath, os.Stdout)
	// Change the cluster
	case "apply", "rollback":
		// Load the settings (defaults when the file is missing)
		cfg, _, err := loadConfig(*configPath)
		// Broken settings are a general error
		if err != nil {
			// Show the problem
			fmt.Fprintln(os.Stderr, symbolFail+" "+err.Error())
			// Report the error
			return exitError
		}
		// Without --confirm nothing is changed
		if !*confirm {
			// Explain how to really run it
			fmt.Println(symbolInfo + " " + args[0] + " changes the cluster. Nothing was changed. Run 'kslotfit report' first, then add --confirm.")
			// Report the refusal
			return exitRefused
		}
		// The rollback command restores the newest backup
		if args[0] == "rollback" {
			// Run the restore and return its exit code
			return rollbackLatest(cfg, *acceptLoad, os.Stdout)
		}
		// The apply command makes the change with backup and automatic rollback
		return applyChange(cfg, *wanted, *wanted != 0, *rehearse, *acceptLoad, os.Stdout)
	// Run the checklist
	case "preflight":
		// Load the settings (defaults when the file is missing)
		cfg, fromFile, err := loadConfig(*configPath)
		// Broken settings are a general error
		if err != nil {
			// Show the problem
			fmt.Fprintln(os.Stderr, symbolFail+" "+err.Error())
			// Report the error
			return exitError
		}
		// Print the title
		fmt.Println("KslotFit preflight (read-only, changes nothing)")
		// Say which settings are used
		if fromFile {
			// Settings came from the file
			fmt.Println(symbolInfo + " settings: " + *configPath)
		} else {
			// No file yet, so the defaults are used
			fmt.Println(symbolInfo + " settings: built-in defaults (no file at " + *configPath + ")")
		}
		// Run the checks and print them
		ok := printChecks(os.Stdout, runPreflight(cfg, false))
		// Print the overall answer
		if !ok {
			// At least one check failed
			fmt.Println("RESULT: FAIL - this machine does not meet the minimum requirements yet")
			// Report the refusal
			return exitRefused
		}
		// All checks passed
		fmt.Println("RESULT: PASS - this machine meets the minimum requirements")
		// Nothing went wrong
		return exitOK
	// Anything else is unknown
	default:
		// Name the unknown command
		fmt.Fprintln(os.Stderr, "unknown command: "+args[0])
		// Show the help
		usage()
		// Report the error
		return exitError
	}
}
