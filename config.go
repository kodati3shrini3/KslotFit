// Step G-3.3 (updated in G-3.6b): optiGPU settings
// Simple description: every value the tool uses is a setting with a safe default.
// Settings live in one JSON file; a missing file means "use the defaults".

// Package main holds the whole optiGPU tool in one package (KISS)
package main

// Import the standard library packages used in this file
import (
	"bytes"         // bytes wraps the file content for the JSON reader
	"encoding/json" // json reads the settings file
	"errors"        // errors recognises a missing file
	"fmt"           // fmt builds error messages
	"os"            // os reads the settings file
)

// Config holds all optiGPU settings
type Config struct {
	ReserveGiB            float64 `json:"reserveGiB"`            // memory kept free for the system and CPU-side services
	SlotCeiling           int     `json:"slotCeiling"`           // highest number of slots the user allows
	HardMaxSlots          int     `json:"hardMaxSlots"`          // upper limit for the suggested ceiling
	PerPodGiB             float64 `json:"perPodGiB"`             // planned memory for each new GPU pod
	HeldBackGiB           float64 `json:"heldBackGiB"`           // memory held back for stopped but expected models
	MinPoolGiB            float64 `json:"minPoolGiB"`            // smallest memory pool on which optiGPU may be used
	GreenPercent          float64 `json:"greenPercent"`          // a split may fill memory only up to this share of the pool
	RedPercent            float64 `json:"redPercent"`            // from this share of the pool on the machine is in the red zone
	SpareSlots            int     `json:"spareSlots"`            // slots always kept empty, with their memory
	VerifyLabel           bool    `json:"verifyLabel"`           // after a change note in the log when the node's replicas label lags (never fails the change)
	RequireRollbackProof  bool    `json:"requireRollbackProof"`  // a real change is refused until one rollback rehearsal has passed on this machine
	SettleSeconds         int     `json:"settleSeconds"`         // wait after the restart before the pods are checked
	IdleUtilPercent       float64 `json:"idleUtilPercent"`       // GPU compute below this percentage counts as idle
	LoadSampleSeconds     int     `json:"loadSampleSeconds"`     // how long the compute is sampled before a change (one sample per second)
	MinFreeDiskMiB        int     `json:"minFreeDiskMiB"`        // a change is refused when the backup folder has less free disk space (MiB)
	MemorySource          string  `json:"memorySource"`          // auto, unified (shared CPU and GPU pool) or gpu (GPU's own memory)
	Namespace             string  `json:"namespace"`             // namespace of the NVIDIA GPU Operator
	ConfigMapName         string  `json:"configMapName"`         // name of the time-slicing ConfigMap
	ConfigMapKey          string  `json:"configMapKey"`          // data key inside the ConfigMap
	DaemonSetName         string  `json:"daemonSetName"`         // name of the device plugin DaemonSet
	ResourceName          string  `json:"resourceName"`          // Kubernetes resource name of a GPU slot
	ListenAddress         string  `json:"listenAddress"`         // address and port of the GUI (local only)
	CommandTimeoutSeconds int     `json:"commandTimeoutSeconds"` // longest wait for one kubectl or nvidia-smi call
	RolloutTimeoutSeconds int     `json:"rolloutTimeoutSeconds"` // longest wait for the device plugin restart
	RefreshSeconds        int     `json:"refreshSeconds"`        // how often the GUI refreshes its numbers
	BackupDir             string  `json:"backupDir"`             // root-only folder for ConfigMap backups
	LogFile               string  `json:"logFile"`               // log file with timestamps
	KubectlPath           string  `json:"kubectlPath"`           // kubectl program to call
	NvidiaSmiPath         string  `json:"nvidiaSmiPath"`         // nvidia-smi program to call
}

// defaultConfigPath is where optiGPU looks for its settings file
const defaultConfigPath = "/etc/optiGPU/optiGPU.json"

// defaultConfig returns the safe defaults agreed in the design
func defaultConfig() Config {
	// Return one filled settings value
	return Config{
		ReserveGiB:            20,                               // agreed reserve
		SlotCeiling:           2,                                // agreed default ceiling
		HardMaxSlots:          6,                                // limit for the suggestion (decision 2026-11-15)
		PerPodGiB:             7,                                // placeholder until measured
		HeldBackGiB:           0,                                // nothing held back by default
		MinPoolGiB:            32,                               // agreed minimum pool
		GreenPercent:          70,                               // green zone ends at 70 percent (decision 2026-11-15)
		RedPercent:            80,                               // red zone starts at 80 percent (decision 2026-11-15)
		SpareSlots:            1,                                // one spare slot (decision 2026-11-15)
		VerifyLabel:           true,                             // requirement F5
		RequireRollbackProof:  true,                             // requirement F9
		SettleSeconds:         20,                               // give pods 20 seconds to show a restart
		IdleUtilPercent:       10,                               // below 10 percent compute counts as idle
		LoadSampleSeconds:     5,                                // sample the compute for 5 seconds before a change
		MinFreeDiskMiB:        100,                              // a backup is about 1 KiB; 100 MiB free keeps a wide safety margin
		MemorySource:          "auto",                           // detect unified or GPU memory
		Namespace:             "gpu-operator",                   // GPU Operator default namespace
		ConfigMapName:         "time-slicing-config",            // ConfigMap found on the DGX
		ConfigMapKey:          "any",                            // data key found on the DGX
		DaemonSetName:         "nvidia-device-plugin-daemonset", // device plugin DaemonSet
		ResourceName:          "nvidia.com/gpu",                 // GPU slot resource name
		ListenAddress:         "127.0.0.1:8762",                 // local GUI address on the agreed port
		CommandTimeoutSeconds: 30,                               // one call may take 30 seconds
		RolloutTimeoutSeconds: 300,                              // restart may take 5 minutes
		RefreshSeconds:        5,                                // GUI refresh every 5 seconds
		BackupDir:             "/var/backups/optiGPU",           // root-only backup folder
		LogFile:               "/var/log/optiGPU/optiGPU.log",   // log file location
		KubectlPath:           "kubectl",                        // kubectl from the PATH
		NvidiaSmiPath:         "nvidia-smi",                     // nvidia-smi from the PATH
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
	// Overwrite the defaults with the values from the file
	if err := dec.Decode(&cfg); err != nil {
		// Return the defaults with the error
		return defaultConfig(), false, fmt.Errorf("settings file %s is not valid: %w", path, err)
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
	// Slot values must be at least 1 and the spare must not be negative
	if c.SlotCeiling < 1 || c.HardMaxSlots < 1 || c.SpareSlots < 0 {
		// Report the problem
		return errors.New("slotCeiling and hardMaxSlots must be at least 1 and spareSlots must not be negative")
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
	// Names and paths must not be empty
	for _, v := range []string{c.Namespace, c.ConfigMapName, c.ConfigMapKey, c.DaemonSetName, c.ResourceName, c.ListenAddress, c.BackupDir, c.LogFile, c.KubectlPath, c.NvidiaSmiPath} {
		// Check one value
		if v == "" {
			// Report the problem
			return errors.New("names, paths and listenAddress must not be empty")
		}
	}
	// All settings are sensible
	return nil
}
