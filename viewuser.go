// Normal-user view (item 31): a normal user reads the cluster with a read-only account, never with the administrator login
// Simple description: this file decides which login a kubectl call uses, tells the window where its facts come from, and gives the log to a group

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"os"            // os checks files and changes the group of the log
	"os/user"       // user looks up the log group
	"path/filepath" // filepath names the log folder
	"strconv"       // strconv turns the group number from text into a number
	"strings"       // strings shortens paths and error texts
	"time"          // time stamps the moment the facts were read
)

// DataSource tells the window where the facts on the screen come from, so a normal user can always see how they were obtained
type DataSource struct {
	Kind       string `json:"kind"`       // admin (administrator login), viewer (read-only account) or none (no cluster login for this user)
	Kubeconfig string `json:"kubeconfig"` // the kubeconfig file of the read-only account (viewer), or the file that was looked for (none)
	ReadAt     string `json:"readAt"`     // clock time at which the facts were read (HH:MM:SS)
}

// lookupGroup finds a group by name; tests replace it
var lookupGroup = user.LookupGroup

// chownPath changes the group of a file or folder; tests replace it
var chownPath = os.Chown

// userHome finds the home folder of the user who runs the window; tests replace it
var userHome = os.UserHomeDir

// expandHome turns a leading "~/" into the home folder of the user who runs the window
func expandHome(path string) string {
	// Only a path that starts with ~/ is expanded
	if !strings.HasPrefix(path, "~/") {
		// Everything else stays as typed
		return path
	}
	// Find the home folder
	home, err := userHome()
	// Without a home folder the path cannot be made, so there is no read-only account file
	if err != nil || home == "" {
		// Say that nothing was found
		return ""
	}
	// Put the home folder in front of the rest
	return filepath.Join(home, path[2:])
}

// viewKubeconfigPath returns the kubeconfig file of the read-only account for this user, or "" when the setting is empty or the file is missing
func viewKubeconfigPath(cfg Config) string {
	// An empty setting means that no read-only account is wanted
	if strings.TrimSpace(cfg.ViewKubeconfig) == "" {
		// No file
		return ""
	}
	// Expand the home folder
	path := expandHome(strings.TrimSpace(cfg.ViewKubeconfig))
	// A path that cannot be made has no file
	if path == "" {
		// No file
		return ""
	}
	// The file must exist and be a normal file
	if fi, err := os.Stat(path); err != nil || !fi.Mode().IsRegular() {
		// No usable file
		return ""
	}
	// The file is there
	return path
}

// withViewKubeconfig puts the read-only kubeconfig in front of the arguments of a kubectl call made by a normal user
func withViewKubeconfig(cfg Config, program string, args []string) []string {
	// The administrator keeps the normal kubectl login, and only kubectl calls are changed
	if isRoot() || program != cfg.KubectlPath {
		// Nothing changes
		return args
	}
	// Look for the read-only account file of this user
	kc := viewKubeconfigPath(cfg)
	// Without the file the call stays as it is and fails in the normal way (the window explains it)
	if kc == "" {
		// Nothing changes
		return args
	}
	// Build the new argument list: the flag first, then the original arguments
	out := make([]string, 0, len(args)+2)
	// The flag and the file
	out = append(out, "--kubeconfig", kc)
	// The original arguments
	return append(out, args...)
}

// describeSource says which login the cluster facts are read with right now
func describeSource(cfg Config) DataSource {
	// The moment of reading
	ds := DataSource{ReadAt: time.Now().Format("15:04:05")}
	// The administrator
	if isRoot() {
		// Administrator login
		ds.Kind = "admin"
		// Done
		return ds
	}
	// A normal user with a read-only account file
	if kc := viewKubeconfigPath(cfg); kc != "" {
		// Read-only account
		ds.Kind, ds.Kubeconfig = "viewer", kc
		// Done
		return ds
	}
	// A normal user without a file: name the file that was looked for
	ds.Kind, ds.Kubeconfig = "none", expandHome(strings.TrimSpace(cfg.ViewKubeconfig))
	// Show the setting itself when the path could not be made
	if ds.Kubeconfig == "" {
		// The setting as typed
		ds.Kubeconfig = strings.TrimSpace(cfg.ViewKubeconfig)
	}
	// Done
	return ds
}

// shareLogWithGroup gives the log folder and the log file to the log group and returns a plain sentence when that was not possible ("" when it worked or is not wanted)
func shareLogWithGroup(cfg Config) string { return shareLogWithGroupIn(cfg, "en") }

// shareLogWithGroupIn is shareLogWithGroup with the sentence written in a language
func shareLogWithGroupIn(cfg Config, lang string) string {
	// No group wanted: the log stays root-only
	if cfg.LogGroup == "" {
		// Nothing to do
		return ""
	}
	// Only the administrator may hand files to a group
	if !isRoot() {
		// Nothing to do, and nothing to say
		return ""
	}
	// Look the group up
	g, err := lookupGroup(cfg.LogGroup)
	// A missing group is explained, never an error
	if err != nil {
		// Say what happened and what to do
		return trf(lang, "the group %s does not exist, so the log stays readable by root only. To share it: create the group, add the users who may read the log, then run the installation again", cfg.LogGroup)
	}
	// The group number
	gid, err := strconv.Atoi(g.Gid)
	// A number that is not a number cannot be used
	if err != nil {
		// Say so
		return trf(lang, "the group %s has no usable number, so the log stays readable by root only", cfg.LogGroup)
	}
	// The folder: owner root and the group may enter, nobody else
	dir := filepath.Dir(cfg.LogFile)
	// Give the folder to the group and set the rights
	if err := chownPath(dir, -1, gid); err != nil {
		// Say so
		return trf(lang, "the log folder could not be given to the group %s: %s", cfg.LogGroup, err.Error())
	}
	// Rights of the folder: read and enter for the group
	if err := os.Chmod(dir, 0o750); err != nil {
		// Say so
		return trf(lang, "the log folder rights could not be set: %s", err.Error())
	}
	// The file may not exist yet; then it is handled when it is created
	if _, err := os.Stat(cfg.LogFile); err != nil {
		// Nothing more to do now
		return ""
	}
	// Give the file to the group
	if err := chownPath(cfg.LogFile, -1, gid); err != nil {
		// Say so
		return trf(lang, "the log file could not be given to the group %s: %s", cfg.LogGroup, err.Error())
	}
	// Rights of the file: the group may read, nobody else
	if err := os.Chmod(cfg.LogFile, 0o640); err != nil {
		// Say so
		return trf(lang, "the log file rights could not be set: %s", err.Error())
	}
	// Everything worked
	return ""
}

// logUnreadableText says why this user cannot read the log and what to do (the principle: first the issue, then the step)
func logUnreadableText(cfg Config, path string) string {
	// Without a log group only root can read the log
	if cfg.LogGroup == "" {
		// Say so
		return "The log cannot be read by this user: " + path + " is readable by root only. To read it, ask the administrator to share the log with a group (setting logGroup) and add your user to it."
	}
	// With a log group the user must be a member of it
	return "The log cannot be read by this user: " + path + " is shared with the group " + cfg.LogGroup + ". To read it, ask the administrator to add your user to that group, then sign in again and open KslotFit again."
}
