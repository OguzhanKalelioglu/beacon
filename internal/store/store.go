// Package store provides SQLite-backed persistence for monitors and
// status history. It uses modernc.org/sqlite (pure Go, no CGo) so
// beacon stays a single static binary.
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps an *sql.DB and provides high-level methods for the CLI.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at the given path.
// A parent directory is created if needed.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &Store{db: db}, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS monitors (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT    NOT NULL,
    target      TEXT    NOT NULL,
    type        TEXT    NOT NULL DEFAULT 'http',
    interval_s  INTEGER NOT NULL DEFAULT 60,
    enabled     INTEGER NOT NULL DEFAULT 1,
    created_at  TEXT    NOT NULL,
    UNIQUE(name)
);

CREATE TABLE IF NOT EXISTS checks (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    monitor_id  INTEGER NOT NULL,
    status      TEXT    NOT NULL,
    code        INTEGER,
    response_ms INTEGER,
    error       TEXT,
    checked_at  TEXT    NOT NULL,
    FOREIGN KEY(monitor_id) REFERENCES monitors(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_checks_monitor_time
    ON checks(monitor_id, checked_at DESC);
`

// Monitor is a row in the monitors table.
type Monitor struct {
	ID         int64
	Name       string
	Target     string
	Type       string
	IntervalS  int
	Enabled    bool
	CreatedAt  time.Time
}

// AddMonitor inserts a new monitor and returns the assigned ID.
func (s *Store) AddMonitor(m Monitor) (int64, error) {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	res, err := s.db.Exec(
		`INSERT INTO monitors(name, target, type, interval_s, enabled, created_at)
		 VALUES(?, ?, ?, ?, ?, ?)`,
		m.Name, m.Target, m.Type, m.IntervalS, boolToInt(m.Enabled),
		m.CreatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListMonitors returns all monitors ordered by name.
func (s *Store) ListMonitors() ([]Monitor, error) {
	rows, err := s.db.Query(
		`SELECT id, name, target, type, interval_s, enabled, created_at
		 FROM monitors ORDER BY name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Monitor
	for rows.Next() {
		var m Monitor
		var enabled int
		var created string
		if err := rows.Scan(&m.ID, &m.Name, &m.Target, &m.Type,
			&m.IntervalS, &enabled, &created); err != nil {
			return nil, err
		}
		m.Enabled = enabled != 0
		m.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, m)
	}
	return out, rows.Err()
}

// DeleteMonitor removes a monitor (and its checks via FK cascade).
func (s *Store) DeleteMonitor(id int64) error {
	_, err := s.db.Exec(`DELETE FROM monitors WHERE id = ?`, id)
	return err
}

// GetMonitor fetches a single monitor by ID.
func (s *Store) GetMonitor(id int64) (Monitor, error) {
	var m Monitor
	var enabled int
	var created string
	err := s.db.QueryRow(
		`SELECT id, name, target, type, interval_s, enabled, created_at
		 FROM monitors WHERE id = ?`, id,
	).Scan(&m.ID, &m.Name, &m.Target, &m.Type, &m.IntervalS, &enabled, &created)
	if err != nil {
		return m, err
	}
	m.Enabled = enabled != 0
	m.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return m, nil
}

// RecordCheck appends a check result to history.
func (s *Store) RecordCheck(monitorID int64, status string, code int,
	responseMs int64, errMsg string) error {
	_, err := s.db.Exec(
		`INSERT INTO checks(monitor_id, status, code, response_ms, error, checked_at)
		 VALUES(?, ?, ?, ?, ?, ?)`,
		monitorID, status, code, responseMs, errMsg,
		time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

// LatestCheck returns the most recent check for a monitor, or zero
// value with sql.ErrNoRows if there is none.
func (s *Store) LatestCheck(monitorID int64) (status string, responseMs int64, errMsg string, checkedAt time.Time, err error) {
	err = s.db.QueryRow(
		`SELECT status, COALESCE(response_ms, 0), COALESCE(error, ''), checked_at
		 FROM checks WHERE monitor_id = ?
		 ORDER BY checked_at DESC LIMIT 1`, monitorID,
	).Scan(&status, &responseMs, &errMsg, &checkedAt)
	if err == sql.ErrNoRows {
		return "", 0, "", time.Time{}, nil
	}
	return
}

// SparkPoint is a single point in a sparkline.
type SparkPoint struct {
	CheckedAt  time.Time
	ResponseMs int64
	Status     string
}

// LatestChecks returns the most recent n checks for a monitor,
// oldest first (so they read left-to-right on a sparkline).
func (s *Store) LatestChecks(monitorID int64, n int) ([]SparkPoint, error) {
	if n <= 0 {
		n = 30
	}
	rows, err := s.db.Query(
		`SELECT status, COALESCE(response_ms, 0), checked_at
		 FROM checks WHERE monitor_id = ?
		 ORDER BY checked_at DESC LIMIT ?`, monitorID, n,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SparkPoint
	for rows.Next() {
		var p SparkPoint
		var ts string
		if err := rows.Scan(&p.Status, &p.ResponseMs, &ts); err != nil {
			return nil, err
		}
		p.CheckedAt, _ = time.Parse(time.RFC3339, ts)
		out = append(out, p)
	}
	// reverse to oldest-first
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, rows.Err()
}

// UptimePct returns the percentage (0..100) of "up" checks in the
// last n checks for a monitor. Returns -1 if there are no checks.
func (s *Store) UptimePct(monitorID int64, n int) float64 {
	if n <= 0 {
		n = 100
	}
	var total, up int
	err := s.db.QueryRow(
		`SELECT COUNT(*), COALESCE(SUM(CASE WHEN status = 'up' THEN 1 ELSE 0 END), 0)
		 FROM (SELECT status FROM checks WHERE monitor_id = ? ORDER BY checked_at DESC LIMIT ?)`,
		monitorID, n,
	).Scan(&total, &up)
	if err != nil || total == 0 {
		return -1
	}
	return float64(up) * 100 / float64(total)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
