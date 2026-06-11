// Package checker provides monitor checkers for HTTP, TCP and ICMP targets.
package checker

import "time"

// Status represents the result of a single check.
type Status string

const (
	// StatusUp means the target is reachable and healthy.
	StatusUp Status = "up"
	// StatusDown means the target is unreachable or unhealthy.
	StatusDown Status = "down"
)

// Result is the outcome of a single check run.
type Result struct {
	Target      string        `json:"target"`
	Status      Status        `json:"status"`
	Code        int           `json:"code,omitempty"`        // HTTP status code (HTTP only)
	ResponseMs  int64         `json:"response_ms,omitempty"` // total response time in ms
	Error       string        `json:"error,omitempty"`
	CheckedAt   time.Time     `json:"checked_at"`
	Duration    time.Duration `json:"-"`
}
