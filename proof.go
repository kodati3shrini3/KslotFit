// Step G-3.14: mandatory rollback. Verify every backup and keep a proof that rollback works on this machine.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Proof is the record that one rollback rehearsal passed on this machine
type Proof struct {
	Time          string `json:"time"`          // when the rehearsal passed
	Namespace     string `json:"namespace"`     // namespace of the ConfigMap the proof belongs to
	ConfigMapName string `json:"configMapName"` // name of the ConfigMap the proof belongs to
	Key           string `json:"key"`           // data key the proof belongs to
	From          int    `json:"from"`          // replicas before the rehearsal (and after the restore)
	To            int    `json:"to"`            // replicas the rehearsal changed to
	Result        string `json:"result"`        // "passed" for a good rehearsal
}

// ProofInfo is what the page shows about the proof
type ProofInfo struct {
	Required bool   `json:"required"` // true when the setting requireRollbackProof is on
	Readable bool   `json:"readable"` // true when the root-only folder could be read
	Proven   bool   `json:"proven"`   // true when a valid proof exists for this ConfigMap
	Time     string `json:"time"`     // when it was proven
	From     int    `json:"from"`     // replicas before the rehearsal
	To       int    `json:"to"`       // replicas the rehearsal changed to
}

// proofPath is the place of the proof file (next to the backups, root only)
func proofPath(cfg Config) string {
	// One small file per machine
	return filepath.Join(cfg.BackupDir, "rollbackProof.json")
}

// readProof returns the proof when it exists, passed and belongs to the configured ConfigMap and key
func readProof(cfg Config) (Proof, bool) {
	// Prepare an empty record
	var p Proof
	// Read the file
	data, err := os.ReadFile(proofPath(cfg))
	// No file means no proof
	if err != nil {
		// Report no proof
		return p, false
	}
	// A file that is not valid JSON is no proof
	if json.Unmarshal(data, &p) != nil {
		// Report no proof
		return Proof{}, false
	}
	// The proof must belong to this ConfigMap and key, and must have passed
	ok := p.Result == "passed" && p.Namespace == cfg.Namespace && p.ConfigMapName == cfg.ConfigMapName && p.Key == cfg.ConfigMapKey
	// Return the record and the verdict
	return p, ok
}

// writeProof saves the proof after a passed rehearsal (root-only file)
func writeProof(cfg Config, from, to int) error {
	// The folder exists already (the backup is written first), but make sure
	if err := os.MkdirAll(cfg.BackupDir, 0o700); err != nil {
		// Return the problem
		return err
	}
	// Fill the record
	p := Proof{Time: time.Now().Format(time.RFC3339), Namespace: cfg.Namespace, ConfigMapName: cfg.ConfigMapName, Key: cfg.ConfigMapKey, From: from, To: to, Result: "passed"}
	// Turn it into readable JSON
	data, err := json.MarshalIndent(p, "", "  ")
	// A record that cannot be built is a programming error
	if err != nil {
		// Return the problem
		return err
	}
	// Write the file so that only its owner (root) can read it
	return os.WriteFile(proofPath(cfg), data, 0o600)
}

// describeProof reads the proof for the page (empty details when the folder cannot be read)
func describeProof(cfg Config) ProofInfo {
	// Start with the setting
	pi := ProofInfo{Required: cfg.RequireRollbackProof}
	// Only root can read the root-only folder
	if !isRoot() {
		// Return what is known without reading
		return pi
	}
	// The folder could be read
	pi.Readable = true
	// Look for a valid proof
	if p, ok := readProof(cfg); ok {
		// Copy the details
		pi.Proven, pi.Time, pi.From, pi.To = true, p.Time, p.From, p.To
	}
	// Return the picture
	return pi
}

// checkBackupFile reads one backup file and checks that it could be restored
func checkBackupFile(cfg Config, path string) (Backup, error) {
	// Prepare an empty record
	var b Backup
	// Read the file
	data, err := os.ReadFile(path)
	// An unreadable file cannot be restored
	if err != nil {
		// Return the problem
		return b, fmt.Errorf("cannot read the backup: %w", err)
	}
	// The file must be valid JSON
	if err := json.Unmarshal(data, &b); err != nil {
		// Return the problem
		return b, fmt.Errorf("the backup is not valid JSON: %w", err)
	}
	// It must belong to this ConfigMap and key
	if b.Namespace != cfg.Namespace || b.ConfigMapName != cfg.ConfigMapName || b.Key != cfg.ConfigMapKey {
		// Return the problem
		return b, errors.New("the backup belongs to a different ConfigMap or key")
	}
	// The saved text must carry exactly the saved replicas value
	if got, err := parseReplicas(b.Text); err != nil || got != b.Replicas {
		// Return the problem
		return b, errors.New("the saved text does not carry the saved replicas value")
	}
	// The whole ConfigMap record must be valid JSON too
	if !json.Valid(b.Object) {
		// Return the problem
		return b, errors.New("the saved ConfigMap record is not valid")
	}
	// The backup could be restored
	return b, nil
}

// verifyBackup checks a fresh backup against what was read from the cluster just before it
func verifyBackup(cfg Config, path, wantText string, wantReplicas int) error {
	// The file must be restorable at all
	b, err := checkBackupFile(cfg, path)
	// Return the first problem
	if err != nil {
		// Pass it on
		return err
	}
	// It must hold exactly the text and the number that are about to be replaced
	if b.Text != wantText || b.Replicas != wantReplicas {
		// Return the problem
		return errors.New("the backup does not match the live ConfigMap")
	}
	// All good
	return nil
}
