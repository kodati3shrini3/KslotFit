// Step G-3.3 (updated in G-3.6b): kslotfit settings
// Simple description: every value the tool uses is a setting with a safe default.
// Settings live in one JSON file; a missing file means "use the defaults".

// Package main holds the whole kslotfit tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"bytes"         // bytes wraps the file content for the JSON reader
	"encoding/json" // json reads the settings file
	"errors"        // errors recognises a missing file
	"fmt"           // fmt builds error messages
	"io"            // io names the end-of-input errors
	"os"            // os reads the settings file
	"regexp"        // regexp checks the log group name
	"strings"       // strings checks the model selector
)

// Config holds all kslotfit settings
type Config struct {
	ReserveGiB            float64   `json:"reserveGiB"`            // memory kept free for the system and CPU-side services
	SlotCeiling           int       `json:"slotCeiling"`           // highest number of slots the user allows; 0 means automatic (calculated from the machine)
	HardMaxSlots          int       `json:"hardMaxSlots"`          // upper limit of the calculated ceiling
	MarginGiB             float64   `json:"marginGiB"`             // margin in GiB kept free around every planned workload (0 to 4)
	PerPodGiB             float64   `json:"perPodGiB"`             // default size of a planned workload when no sizes are typed
	PlannedGiB            []float64 `json:"plannedGiB"`            // sizes in GiB of the workloads you plan to run, in order (empty: perPodGiB for each)
	HeldBackGiB           float64   `json:"heldBackGiB"`           // memory held back for stopped but expected models
	MinPoolGiB            float64   `json:"minPoolGiB"`            // smallest memory pool on which kslotfit may be used
	GreenPercent          float64   `json:"greenPercent"`          // a split may fill memory only up to this share of the pool
	RedPercent            float64   `json:"redPercent"`            // from this share of the pool on the machine is in the red zone
	VerifyLabel           bool      `json:"verifyLabel"`           // after a change note in the log when the node's replicas label lags (never fails the change)
	RequireRollbackProof  bool      `json:"requireRollbackProof"`  // a real change is refused until one rollback rehearsal has passed on this machine
	SettleSeconds         int       `json:"settleSeconds"`         // wait after the restart before the pods are checked
	IdleUtilPercent       float64   `json:"idleUtilPercent"`       // GPU compute below this percentage counts as idle
	LoadSampleSeconds     int       `json:"loadSampleSeconds"`     // how long the compute is sampled before a change (one sample per second)
	MinFreeDiskMiB        int       `json:"minFreeDiskMiB"`        // a change is refused when the backup folder has less free disk space (MiB)
	MemorySource          string    `json:"memorySource"`          // auto, unified (shared CPU and GPU pool) or gpu (GPU's own memory)
	Namespace             string    `json:"namespace"`             // namespace of the NVIDIA GPU Operator
	ConfigMapName         string    `json:"configMapName"`         // name of the time-slicing ConfigMap
	ConfigMapKey          string    `json:"configMapKey"`          // data key inside the ConfigMap
	DaemonSetName         string    `json:"daemonSetName"`         // name of the device plugin DaemonSet
	ResourceName          string    `json:"resourceName"`          // Kubernetes resource name of a GPU slot
	ListenAddress         string    `json:"listenAddress"`         // address and port of the GUI (local only)
	CommandTimeoutSeconds int       `json:"commandTimeoutSeconds"` // longest wait for one kubectl or nvidia-smi call
	RolloutTimeoutSeconds int       `json:"rolloutTimeoutSeconds"` // longest wait for the device plugin restart
	RefreshSeconds        int       `json:"refreshSeconds"`        // how often the GUI refreshes its numbers
	BackupDir             string    `json:"backupDir"`             // root-only folder for ConfigMap backups
	LogFile               string    `json:"logFile"`               // log file with timestamps
	KubectlPath           string    `json:"kubectlPath"`           // kubectl program to call
	NvidiaSmiPath         string    `json:"nvidiaSmiPath"`         // nvidia-smi program to call
	VllmSelector          string    `json:"vllmSelector"`          // labels that mark a vLLM model server (same as the Start/Stop vLLM scripts)
	VllmLockFile          string    `json:"vllmLockFile"`          // lock file shared with the Start/Stop vLLM icons; empty = the folder of the user who ran sudo
	ModelStartSeconds     int       `json:"modelStartSeconds"`     // longest wait for a loaded model to become ready
	ModelStopSeconds      int       `json:"modelStopSeconds"`      // longest wait for an unloaded model to disappear
	Aliases               string    `json:"aliases"`               // own names for workloads: key=Name pairs separated by semicolons; the key is a namespace or namespace/workload (empty: automatic short names only)
	AllowForceLoad        bool      `json:"allowForceLoad"`        // true: the window may offer Force load for a model that only the green limit refuses (the red limit and the reserve still hold)
	ForceOverheadPercent  float64   `json:"forceOverheadPercent"`  // share of a model's need added when Force load checks the ceiling: a real load used about 5 to 7 percent more than its need (measured 2026-12-11)
	AlarmSound            bool      `json:"alarmSound"`            // true: the memory alarm also beeps (the red banner always shows)
	AlarmFloorGiB         float64   `json:"alarmFloorGiB"`         // the alarm sounds while a model loads or unloads and less than this much memory is free (0 switches the alarm off)
	ViewKubeconfig        string    `json:"viewKubeconfig"`        // kubeconfig file of the read-only account that a normal user reads the cluster with; "~" is the home folder of that user; empty: no read-only account
	Language              string    `json:"language"`              // language of the log file and of the install dialog in the terminal (two letters: en, de, fr); chosen when installing
	LogGroup              string    `json:"logGroup"`              // group that may read the log file (the log folder and file are given to it); empty: the log stays root-only
}

// fileConfig is the settings as they may stand in a file: the current settings plus names of removed settings, which are read and ignored
type fileConfig struct {
	Config
	SpareSlots *int `json:"spareSlots"` // removed setting (2026-11-20): old files may still contain it
}

// defaultConfigPath is where kslotfit looks for its settings file
const defaultConfigPath = "/etc/kslotfit/kslotfit.json"

// groupNameOK matches a plain Linux group name (the log group setting)
var groupNameOK = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// k8sNameOK matches a Kubernetes object name: lower-case letters, digits, dash and dot, starting and ending with a letter or digit
var k8sNameOK = regexp.MustCompile(`^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$`)

// configKeyOK matches a ConfigMap data key: letters, digits, dash, underscore and dot, never starting with a dash
var configKeyOK = regexp.MustCompile(`^[A-Za-z0-9_.][-A-Za-z0-9_.]*$`)

// resourceNameOK matches a resource name such as vendor.com/gpu: letters, digits, dash, underscore, dot and slash, starting and ending with a letter or digit
var resourceNameOK = regexp.MustCompile(`^[A-Za-z0-9]([-A-Za-z0-9_./]*[A-Za-z0-9])?$`)

// selectorBad matches a label selector that kubectl could read as an option (leading dash) or that holds control characters
var selectorBad = regexp.MustCompile(`^\s*-|[\x00-\x1f\x7f]`)

// defaultConfig returns the safe defaults agreed in the design
func defaultConfig() Config {
	// Return one filled settings value
	return Config{
		ReserveGiB:            20,                                                                                // agreed reserve
		SlotCeiling:           0,                                                                                 // automatic: the ceiling is calculated from the machine (decision 2026-11-20)
		HardMaxSlots:          6,                                                                                 // limit for the suggestion (decision 2026-11-15)
		MarginGiB:             0.5,                                                                               // half a GiB of safety space per workload
		PerPodGiB:             7,                                                                                 // placeholder until measured
		PlannedGiB:            []float64{},                                                                       // no sizes typed: perPodGiB is used for each planned workload
		HeldBackGiB:           0,                                                                                 // nothing held back by default
		MinPoolGiB:            32,                                                                                // agreed minimum pool
		GreenPercent:          70,                                                                                // green zone ends at 70 percent (decision 2026-11-15)
		RedPercent:            80,                                                                                // red zone starts at 80 percent (decision 2026-11-15)
		VerifyLabel:           true,                                                                              // requirement F5
		RequireRollbackProof:  true,                                                                              // requirement F9
		SettleSeconds:         20,                                                                                // give pods 20 seconds to show a restart
		IdleUtilPercent:       10,                                                                                // below 10 percent compute counts as idle
		LoadSampleSeconds:     5,                                                                                 // sample the compute for 5 seconds before a change
		MinFreeDiskMiB:        100,                                                                               // a backup is about 1 KiB; 100 MiB free keeps a wide safety margin
		MemorySource:          "auto",                                                                            // detect unified or GPU memory
		Namespace:             "gpu-operator",                                                                    // GPU Operator default namespace
		ConfigMapName:         "time-slicing-config",                                                             // ConfigMap found on the DGX
		ConfigMapKey:          "any",                                                                             // data key found on the DGX
		DaemonSetName:         "nvidia-device-plugin-daemonset",                                                  // device plugin DaemonSet
		ResourceName:          "nvidia.com/gpu",                                                                  // GPU slot resource name
		ListenAddress:         "127.0.0.1:8762",                                                                  // local GUI address on the agreed port
		CommandTimeoutSeconds: 30,                                                                                // one call may take 30 seconds
		RolloutTimeoutSeconds: 300,                                                                               // restart may take 5 minutes
		RefreshSeconds:        5,                                                                                 // GUI refresh every 5 seconds
		BackupDir:             "/var/backups/kslotfit",                                                           // root-only backup folder
		LogFile:               "/var/log/kslotfit/kslotfit.log",                                                  // log file location
		KubectlPath:           "kubectl",                                                                         // kubectl from the PATH
		NvidiaSmiPath:         "nvidia-smi",                                                                      // nvidia-smi from the PATH
		VllmSelector:          "app.kubernetes.io/part-of=vllm-stack,app.kubernetes.io/component=serving-engine", // labels the Helm chart puts on each model
		VllmLockFile:          "",                                                                                // empty: find the lock file of the Start/Stop vLLM icons
		ModelStartSeconds:     900,                                                                               // a model may take 15 minutes to load
		ModelStopSeconds:      180,                                                                               // a model may take 3 minutes to stop
		Aliases:               "",                                                                                // no own names: the window shows automatic short names
		AllowForceLoad:        true,                                                                              // Force load may be offered (decision 2026-12-11); the user can switch it off
		ForceOverheadPercent:  7,                                                                                 // measured: a 27B model used about 2 GiB (5 to 7 percent) more than its setting says
		AlarmSound:            true,                                                                              // the alarm beeps (decision 2026-12-11)
		AlarmFloorGiB:         15,                                                                                // alarm below 15 GiB free: memory jumped 7 GiB in 4 seconds while a model loaded (measured 2026-12-11)
		ViewKubeconfig:        "~/.config/kslotfit/view.kubeconfig",                                              // each normal user keeps the read-only kubeconfig in their own home folder
		Language:              "en",                                                                              // English until the user picks another language while installing
		LogGroup:              "kslotfit",                                                                        // the dedicated group that may read the log (it must exist; install notes it when it does not)
	}
}

// loadConfig reads the settings file on top of the defaults
func loadConfig(path string) (Config, bool, error) {
	// Start from the safe defaults
	cfg := defaultConfig()
	// Read the whole settings file
	data, err := os.ReadFile(path)
	// A missing file is normal before installation
	if errors.Is(err, os.ErrNotExist) {
		// Return the defaults and say that no file was found
		return cfg, false, nil
	}
	// Any other read problem is a real error
	if err != nil {
		// Return the defaults with the error
		return cfg, false, fmt.Errorf("cannot read settings file %s: %w", path, err)
	}
	// Prepare a JSON reader over the file content
	dec := json.NewDecoder(bytes.NewReader(data))
	// Reject unknown setting names so typing mistakes are caught
	dec.DisallowUnknownFields()
	// The file may still hold the removed spareSlots setting, so it is read into a wrapper
	fc := fileConfig{Config: cfg}
	// Overwrite the defaults with the values from the file
	if err := dec.Decode(&fc); err != nil {
		// Return the defaults with the error
		return defaultConfig(), false, fmt.Errorf("settings file %s is not valid: %w", path, err)
	}
	// Use the settings that were read
	cfg = fc.Config
	// A null list in the file means no sizes typed
	if cfg.PlannedGiB == nil {
		// Use an empty list so that the page always gets a list
		cfg.PlannedGiB = []float64{}
	}
	// Check the values for sense
	if err := cfg.validate(); err != nil {
		// Return the defaults with the error
		return defaultConfig(), false, fmt.Errorf("settings file %s: %w", path, err)
	}
	// Return the merged settings and say that the file was used
	return cfg, true, nil
}

// validate checks that the settings make sense
func (c Config) validate() error {
	// Memory values must not be negative and per-pod memory must be positive
	if c.ReserveGiB < 0 || c.HeldBackGiB < 0 || c.MinPoolGiB < 0 || c.PerPodGiB <= 0 {
		// Report the problem
		return errors.New("memory settings must not be negative and perPodGiB must be greater than 0")
	}
	// The margin is a small, non-negative size
	if c.MarginGiB < 0 || c.MarginGiB > maxMarginGiB {
		// Report the problem
		return errors.New("marginGiB must be between 0 and 4")
	}
	// The ceiling may be 0 (automatic) or a number; the hard maximum must be at least 1
	if c.SlotCeiling < 0 || c.HardMaxSlots < 1 {
		// Report the problem
		return errors.New("slotCeiling must be 0 (automatic) or more, and hardMaxSlots must be at least 1")
	}
	// Every planned size must be a real memory size, and the list must stay short
	if len(c.PlannedGiB) > 32 {
		// Report the problem
		return errors.New("plannedGiB may hold at most 32 sizes")
	}
	// Check each size
	for _, p := range c.PlannedGiB {
		// A size must be greater than 0 and not absurd
		if p <= 0 || p > 100000 {
			// Report the problem
			return errors.New("every size in plannedGiB must be greater than 0 GiB")
		}
	}
	// The zone limits must be in order and at most 100 percent
	if c.GreenPercent <= 0 || c.GreenPercent > c.RedPercent || c.RedPercent > 100 {
		// Report the problem
		return errors.New("zone limits must satisfy 0 < greenPercent <= redPercent <= 100")
	}
	// The memory source must be one of the three known words
	if c.MemorySource != "auto" && c.MemorySource != "unified" && c.MemorySource != "gpu" {
		// Report the problem
		return errors.New("memorySource must be auto, unified or gpu")
	}
	// Timeouts must be positive
	if c.CommandTimeoutSeconds < 1 || c.RolloutTimeoutSeconds < 1 || c.RefreshSeconds < 1 || c.SettleSeconds < 0 {
		// Report the problem
		return errors.New("timeouts and refreshSeconds must be at least 1")
	}
	// The idle limit is a percentage and at least one sample is needed
	if c.IdleUtilPercent < 0 || c.IdleUtilPercent > 100 || c.LoadSampleSeconds < 1 || c.LoadSampleSeconds > 60 {
		// Report the problem
		return errors.New("idleUtilPercent must be 0 to 100 and loadSampleSeconds 1 to 60")
	}
	// The free disk limit must not be negative
	if c.MinFreeDiskMiB < 0 {
		// Report the problem
		return errors.New("minFreeDiskMiB must not be negative")
	}
	// The model waits must be positive and the selector must not be empty
	if c.ModelStartSeconds < 1 || c.ModelStopSeconds < 1 || strings.TrimSpace(c.VllmSelector) == "" {
		// Report the problem
		return errors.New("modelStartSeconds and modelStopSeconds must be at least 1 and vllmSelector must not be empty")
	}
	// Names and paths must not be empty
	for _, v := range []string{c.Namespace, c.ConfigMapName, c.ConfigMapKey, c.DaemonSetName, c.ResourceName, c.ListenAddress, c.BackupDir, c.LogFile, c.KubectlPath, c.NvidiaSmiPath} {
		// Check one value
		if v == "" {
			// Report the problem
			return errors.New("names, paths and listenAddress must not be empty")
		}
	}
	// A name that reaches kubectl as an argument must be a plain Kubernetes name, so that a value such as --kubeconfig=FILE can never be read as an option
	for _, n := range []struct{ name, value string }{{"namespace", c.Namespace}, {"configMapName", c.ConfigMapName}, {"daemonSetName", c.DaemonSetName}} {
		// A name is at most 253 characters and must match the name pattern
		if len(n.value) > 253 || !k8sNameOK.MatchString(n.value) {
			// Report the problem with the name of the setting
			return errors.New(n.name + " must be a Kubernetes name: lower-case letters, digits, dash and dot, starting and ending with a letter or digit")
		}
	}
	// The data key may hold letters, digits, dash, underscore and dot, but must not start with a dash
	if len(c.ConfigMapKey) > 253 || !configKeyOK.MatchString(c.ConfigMapKey) {
		// Report the problem
		return errors.New("configMapKey may hold letters, digits, dash, underscore and dot, and must not start with a dash")
	}
	// The resource name is a plain name with an optional prefix such as vendor.com/gpu
	if len(c.ResourceName) > 253 || !resourceNameOK.MatchString(c.ResourceName) {
		// Report the problem
		return errors.New("resourceName must look like vendor.com/gpu: letters, digits, dash, underscore, dot and slash, starting and ending with a letter or digit")
	}
	// The selector must not start with a dash and must not hold control characters
	if selectorBad.MatchString(c.VllmSelector) {
		// Report the problem
		return errors.New("vllmSelector must not start with a dash or hold control characters")
	}
	// The overhead is a share between 0 and 50 percent
	if c.ForceOverheadPercent < 0 || c.ForceOverheadPercent > 50 {
		// Report the problem
		return errors.New("forceOverheadPercent must be between 0 and 50")
	}
	// The alarm floor must be a sensible number of GiB
	if c.AlarmFloorGiB < 0 || c.AlarmFloorGiB > 1000 {
		// Report the problem
		return errors.New("alarmFloorGiB must be between 0 and 1000")
	}
	// The log group is a plain group name or empty; it is never passed to a shell, but odd characters are refused anyway
	if c.LogGroup != "" && !groupNameOK.MatchString(c.LogGroup) {
		// Report the problem
		return errors.New("logGroup must be empty or a group name of lower-case letters, digits, dash and underscore")
	}
	// The kubeconfig path must be one plain line (empty means: no read-only account)
	if strings.ContainsAny(c.ViewKubeconfig, "\r\n\x00") {
		// Report the problem
		return errors.New("viewKubeconfig must be a file path on one line, or empty")
	}
	// The language is two lower-case letters (an unknown one is shown as English, so a removed language file never breaks the settings)
	if !langCodeRe.MatchString(c.Language) {
		// Report the problem
		return errors.New("language must be two lower-case letters, for example en, de or fr")
	}
	// The aliases must be readable
	if _, err := parseAliases(c.Aliases); err != nil {
		// Report the problem
		return errors.New("aliases: " + err.Error())
	}
	// All settings are sensible
	return nil
}

// friendlySettingsError turns the technical message of the JSON reader into a sentence that names the setting and says what is wrong
func friendlySettingsError(err error) string {
	// The reader found a setting name that does not exist
	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		// Cut the name out of the message
		name := strings.TrimPrefix(err.Error(), "json: unknown field ")
		// Explain it
		return "unknown setting " + name + ": the window sent a name that KslotFit does not have. This is a fault of the window, not of your values"
	}
	// The reader found a value of the wrong kind
	var te *json.UnmarshalTypeError
	// Say which setting and what kind it wants
	if errors.As(err, &te) {
		// The kind that the setting wants, in plain words
		want := map[string]string{"float64": "a number", "int": "a whole number", "string": "text", "bool": "true or false", "[]float64": "a list of numbers"}[te.Type.String()]
		// An unknown kind is named as the reader sees it
		if want == "" {
			// Use the technical name
			want = te.Type.String()
		}
		// The sentence
		return "setting " + te.Field + " needs " + want + " but got " + te.Value
	}
	// The text is broken or empty
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		// Say so
		return "the window sent no settings or cut them off"
	}
	// Anything else keeps its own words
	return err.Error()
}
