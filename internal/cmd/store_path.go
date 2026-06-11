// Package cmd implements the beacon CLI commands.
package cmd

import (
	"os"
	"path/filepath"

	"github.com/oguzhankalelioglu/beacon/internal/store"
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

// openStore opens (or creates) the SQLite store at the given path.
func openStore(path string) (*store.Store, error) {
	return store.Open(path)
}

// monitorFromDiscovery builds a TCP Monitor from a discovery result.
func monitorFromDiscovery(name, host string, port, intervalS int) store.Monitor {
	return store.Monitor{
		Name:      name,
		Target:    host + ":" + itoa(port),
		Type:      "tcp",
		IntervalS: intervalS,
		Enabled:   true,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	out := string(buf[i:])
	if neg {
		out = "-" + out
	}
	return out
}
