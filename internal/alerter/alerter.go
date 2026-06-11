// Package alerter implements a simple webhook notifier. It tracks the
// last status of each monitor and fires a webhook on the up→down and
// down→up transitions (or, with --every-fail, on every failing check).
package alerter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/oguzhankalelioglu/beacon/internal/store"
)

// Alerter debounces monitor state transitions and posts to a webhook.
type Alerter struct {
	store   *store.Store
	webhook string
	client  *http.Client

	mu        sync.Mutex
	lastState map[int64]string
}

// New returns an Alerter that POSTs to webhook.
func New(db *store.Store, webhook string) *Alerter {
	return &Alerter{
		store:     db,
		webhook:   webhook,
		client:    &http.Client{Timeout: 5 * time.Second},
		lastState: make(map[int64]string),
	}
}

// Observe records the latest state for monitor id and, if it
// transitioned, fires a webhook. It is safe to call from multiple
// goroutines.
func (a *Alerter) Observe(ctx context.Context, id int64, name, target, status, errMsg string) {
	a.mu.Lock()
	prev, seen := a.lastState[id]
	a.lastState[id] = status
	a.mu.Unlock()

	if !seen {
		// First observation: do not alert, just learn the baseline.
		return
	}
	if prev == status {
		return
	}
	if a.webhook == "" {
		return
	}

	payload := map[string]string{
		"monitor":  name,
		"target":   target,
		"from":     prev,
		"to":       status,
		"error":    errMsg,
		"event":    "transition",
		"observed": time.Now().UTC().Format(time.RFC3339),
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.webhook, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("user-agent", "beacon/0.7")

	resp, err := a.client.Do(req)
	if err != nil {
		fmt.Printf("  ⚠️  alerter: webhook failed: %v\n", err)
		return
	}
	_ = resp.Body.Close()
	fmt.Printf("  📣 alerter: %s %s → %s (HTTP %d)\n", name, prev, status, resp.StatusCode)
}
