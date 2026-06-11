// Package cmd implements the beacon CLI commands.
package cmd

import (
	"os"
	"path/filepath"
)

// defaultStorePath returns ~/.beacon/beacon.db, creating the directory
// if it does not exist.
func defaultStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".beacon")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "beacon.db"), nil
}
