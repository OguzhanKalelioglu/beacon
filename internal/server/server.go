// Package server exposes a small HTTP API and status page used by
// `beacon serve`. It runs the monitoring loop in the background and
// renders the live status of every configured monitor.
package server

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"sync"
	"time"

	"github.com/oguzhankalelioglu/beacon/internal/checker"
	"github.com/oguzhankalelioglu/beacon/internal/store"
)

// Server wraps the HTTP server, store and the live snapshot of
// monitor states that the page reads.
type Server struct {
	store    *store.Store
	addr     string
	interval time.Duration
	alerter  Alerter

	mu     sync.RWMutex
	status map[int64]liveStatus // keyed by monitor id
}

// Alerter is implemented by anything that wants to observe
// monitoring results (e.g. the webhook alerter).
type Alerter interface {
	Observe(ctx context.Context, id int64, name, target, status, errMsg string)
}

type liveStatus struct {
	Status     string
	Code       int
	ResponseMs int64
	Error      string
	CheckedAt  time.Time
	Target     string
	Name       string
	Type       string
}

// New returns a Server that reads from db and runs checks every
// interval. interval == 0 means 30 seconds.
func New(db *store.Store, addr string, interval time.Duration) *Server {
	if interval == 0 {
		interval = 30 * time.Second
	}
	return &Server{
		store:    db,
		addr:     addr,
		interval: interval,
		status:   make(map[int64]liveStatus),
	}
}

// SetAlerter wires an Alerter that will be invoked on every check.
func (s *Server) SetAlerter(a Alerter) { s.alerter = a }

// Start runs the monitoring loop in a goroutine and returns
// immediately. Cancel ctx to stop.
func (s *Server) Start(ctx context.Context) {
	go s.loop(ctx)
}

func (s *Server) loop(ctx context.Context) {
	// Run once at startup, then on every tick.
	s.runAll(ctx)
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.runAll(ctx)
		}
	}
}

func (s *Server) runAll(ctx context.Context) {
	monitors, err := s.store.ListMonitors()
	if err != nil {
		return
	}
	for _, m := range monitors {
		if !m.Enabled {
			continue
		}
		res := s.runOne(ctx, m)
		s.mu.Lock()
		s.status[m.ID] = liveStatus{
			Status:     string(res.Status),
			Code:       res.Code,
			ResponseMs: res.ResponseMs,
			Error:      res.Error,
			CheckedAt:  res.CheckedAt,
			Target:     m.Target,
			Name:       m.Name,
			Type:       m.Type,
		}
		s.mu.Unlock()
		_ = s.store.RecordCheck(m.ID, string(res.Status), res.Code, res.ResponseMs, res.Error)
		if s.alerter != nil {
			s.alerter.Observe(ctx, m.ID, m.Name, m.Target, string(res.Status), res.Error)
		}
	}
}

func (s *Server) runOne(ctx context.Context, m store.Monitor) checker.Result {
	timeout := 10 * time.Second
	switch m.Type {
	case "tcp":
		c := checker.NewTCPChecker()
		c.Timeout = timeout
		return c.Check(ctx, m.Target)
	case "icmp":
		c := checker.NewICMPChecker()
		c.Timeout = timeout
		return c.Check(ctx, m.Target)
	default: // http
		c := checker.NewHTTPChecker()
		c.Timeout = timeout
		c.Client.Timeout = timeout
		return c.Check(ctx, m.Target)
	}
}

// Handler returns the http.Handler that serves the API and status page.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/status", s.handleStatus)
	mux.HandleFunc("/api/monitors", s.handleMonitors)
	mux.HandleFunc("/api/health", s.handleHealth)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleMonitors(w http.ResponseWriter, r *http.Request) {
	monitors, err := s.store.ListMonitors()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	type row struct {
		store.Monitor
		Status     string `json:"status"`
		Code       int    `json:"code,omitempty"`
		ResponseMs int64  `json:"response_ms,omitempty"`
		Error      string `json:"error,omitempty"`
		CheckedAt  string `json:"checked_at,omitempty"`
	}
	out := make([]row, 0, len(monitors))
	for _, m := range monitors {
		st, ok := s.status[m.ID]
		r := row{Monitor: m}
		if ok {
			r.Status = st.Status
			r.Code = st.Code
			r.ResponseMs = st.ResponseMs
			r.Error = st.Error
			if !st.CheckedAt.IsZero() {
				r.CheckedAt = st.CheckedAt.Format(time.RFC3339)
			}
		}
		out = append(out, r)
	}
	w.Header().Set("content-type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "text/html; charset=utf-8")
	_ = statusTpl.Execute(w, s.snapshot())
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/status", 302)
}

type viewRow struct {
	Name       string
	Target     string
	Type       string
	IntervalS  int
	Status     string
	Emoji      string
	ResponseMs int64
	Error      string
	CheckedAt  string
}

func (s *Server) snapshot() templateData {
	monitors, _ := s.store.ListMonitors()
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := make([]viewRow, 0, len(monitors))
	up, down, never := 0, 0, 0
	for _, m := range monitors {
		st := s.status[m.ID]
		emoji := "⚪"
		stStr := "never"
		switch st.Status {
		case "up":
			emoji = "🟢"
			stStr = "up"
			up++
		case "down":
			emoji = "🔴"
			stStr = "down"
			down++
		default:
			if !st.CheckedAt.IsZero() {
				emoji = "⚪"
				stStr = "unknown"
			}
			never++
		}
		rows = append(rows, viewRow{
			Name:       m.Name,
			Target:     m.Target,
			Type:       m.Type,
			IntervalS:  m.IntervalS,
			Status:     stStr,
			Emoji:      emoji,
			ResponseMs: st.ResponseMs,
			Error:      st.Error,
			CheckedAt:  fmtTime(st.CheckedAt),
		})
	}
	return templateData{
		GeneratedAt: time.Now().Format(time.RFC3339),
		Up:          up,
		Down:        down,
		Never:       never,
		Total:       len(monitors),
		Rows:        rows,
	}
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02 15:04:05")
}

type templateData struct {
	GeneratedAt string
	Up, Down, Never, Total int
	Rows                  []viewRow
}

var statusTpl = template.Must(template.New("status").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>beacon · status</title>
<meta http-equiv="refresh" content="15">
<style>
  :root { color-scheme: light dark; }
  * { box-sizing: border-box; }
  body {
    font: 14px/1.5 -apple-system, system-ui, "Segoe UI", Roboto, sans-serif;
    margin: 0; padding: 2rem 1rem;
    background: #0b0d10; color: #e6e6e6;
  }
  h1 { margin: 0 0 0.25rem 0; font-size: 1.6rem; }
  .sub { opacity: 0.6; font-size: 0.85rem; margin-bottom: 1.5rem; }
  .summary { display: flex; gap: 1.5rem; margin-bottom: 1.5rem; flex-wrap: wrap; }
  .pill { padding: 0.4rem 0.9rem; border-radius: 999px; font-weight: 600; }
  .pill.up    { background: #0d3b1f; color: #58e08a; }
  .pill.down  { background: #4a0d0d; color: #ff7676; }
  .pill.never { background: #2a2a2a; color: #c2c2c2; }
  .pill.total { background: #15233d; color: #79b8ff; }
  table { width: 100%; border-collapse: collapse; }
  th, td { text-align: left; padding: 0.6rem 0.5rem; border-bottom: 1px solid #1c2127; }
  th { font-size: 0.75rem; text-transform: uppercase; opacity: 0.6; }
  td.mono { font-family: ui-monospace, "SF Mono", Menlo, monospace; font-size: 0.85rem; }
  td.err { color: #ff8a8a; }
  .footer { opacity: 0.4; font-size: 0.75rem; margin-top: 2rem; }
  a { color: #79b8ff; text-decoration: none; }
</style>
</head>
<body>
<h1>🚦 beacon</h1>
<div class="sub">generated {{.GeneratedAt}} · auto-refresh every 15s</div>
<div class="summary">
  <span class="pill up">🟢 up {{.Up}}</span>
  <span class="pill down">🔴 down {{.Down}}</span>
  <span class="pill never">⚪ never {{.Never}}</span>
  <span class="pill total">📊 total {{.Total}}</span>
</div>
<table>
<thead><tr>
  <th>name</th><th>type</th><th>target</th><th>interval</th>
  <th>status</th><th>ms</th><th>last check</th><th>error</th>
</tr></thead>
<tbody>
{{range .Rows}}
  <tr>
    <td><strong>{{.Name}}</strong></td>
    <td class="mono">{{.Type}}</td>
    <td class="mono">{{.Target}}</td>
    <td class="mono">{{.IntervalS}}s</td>
    <td>{{.Emoji}} {{.Status}}</td>
    <td class="mono">{{.ResponseMs}}</td>
    <td class="mono">{{.CheckedAt}}</td>
    <td class="err">{{.Error}}</td>
  </tr>
{{end}}
</tbody>
</table>
<div class="footer">beacon v0.6 · <a href="/api/monitors">api</a></div>
</body>
</html>
`))
