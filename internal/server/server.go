// Package server exposes a small HTTP API and a polished status
// page used by `beacon serve`. It runs the monitoring loop in the
// background and renders the live status of every configured monitor
// with uptime percentages, sparkline response-time graphs, and an
// auto-refreshing live indicator.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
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
	default:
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

// ---------- template data ----------

type viewRow struct {
	Name       string
	Target     string
	Type       string
	IntervalS  int
	Status     string
	Emoji      string
	ResponseMs int64
	Error      string
	CheckedAgo string
	Uptime24h  string
	Uptime7d   string
	SparkSVG   template.HTML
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
			CheckedAgo: ago(st.CheckedAt),
			Uptime24h:  pct(s.store.UptimePct(m.ID, 1440/(m.IntervalS*4+1) /* ~4h */)),
			Uptime7d:   pct(s.store.UptimePct(m.ID, 10080/(m.IntervalS*4+1) /* ~1d */)),
			SparkSVG:   sparkline(s.store, m.ID, 30),
		})
	}
	return templateData{
		GeneratedAt: time.Now().Format(time.RFC3339),
		Up:          up,
		Down:        down,
		Never:       never,
		Total:       len(monitors),
		Rows:        rows,
		Overall:     overallLabel(up, down, never),
	}
}

// overallLabel returns a short human summary of the cluster health.
func overallLabel(up, down, never int) string {
	switch {
	case down == 0 && never == 0:
		return "All systems operational"
	case down == 1:
		return "Partial outage · 1 monitor down"
	case down > 1:
		return fmt.Sprintf("Major outage · %d monitors down", down)
	default:
		return "Bootstrapping · checks in progress"
	}
}

// ago returns a human-friendly "x seconds/minutes/hours ago" string.
func ago(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// pct formats a percentage; -1 becomes "—".
func pct(v float64) string {
	if v < 0 {
		return "—"
	}
	return fmt.Sprintf("%.2f%%", v)
}

// sparkline returns an inline SVG sparkline for the last n checks.
func sparkline(db *store.Store, monitorID int64, n int) template.HTML {
	pts, err := db.LatestChecks(monitorID, n)
	if err != nil || len(pts) == 0 {
		return template.HTML(`<span class="spark-empty">—</span>`)
	}
	w, h := 120.0, 32.0
	var maxMs float64 = 1
	for _, p := range pts {
		if float64(p.ResponseMs) > maxMs {
			maxMs = float64(p.ResponseMs)
		}
	}
	if maxMs < 50 {
		maxMs = 50
	}
	step := w / float64(len(pts)-1)
	var bars strings.Builder
	for i, p := range pts {
		x := float64(i) * step
		var barH, y float64
		var fill string
		if p.Status == "down" {
			barH = h
			y = 0
			fill = "var(--down)"
		} else {
			barH = (float64(p.ResponseMs) / maxMs) * h
			if barH < 2 {
				barH = 2
			}
			y = h - barH
			fill = "var(--up)"
		}
		fmt.Fprintf(&bars,
			`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" rx="1"/>`,
			x-0.8, y, 1.6, barH, fill)
	}
	return template.HTML(fmt.Sprintf(
		`<svg viewBox="0 0 %.0f %.0f" class="spark" preserveAspectRatio="none">%s</svg>`,
		w, h, bars.String()))
}

type templateData struct {
	GeneratedAt string
	Up, Down, Never, Total int
	Overall     string
	Rows        []viewRow
}

var statusTpl = template.Must(template.New("status").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>beacon · status</title>
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Ctext y='.9em' font-size='90'%3E%F0%9F%9A%A6%3C/text%3E%3C/svg%3E">
<style>
  :root {
    --bg: #f7f8fa;
    --surface: #ffffff;
    --surface-2: #f1f3f5;
    --border: #e6e8eb;
    --text: #1a1d20;
    --text-2: #6b7280;
    --text-3: #9ca3af;
    --up: #10b981;
    --up-soft: #d1fae5;
    --down: #ef4444;
    --down-soft: #fee2e2;
    --never: #9ca3af;
    --accent: #6366f1;
    --accent-soft: #e0e7ff;
    --shadow: 0 1px 3px rgba(0,0,0,.05), 0 1px 2px rgba(0,0,0,.04);
    --radius: 12px;
    --mono: ui-monospace, "SF Mono", "JetBrains Mono", "Fira Code", Menlo, monospace;
  }
  [data-theme="dark"] {
    --bg: #0a0c0f;
    --surface: #14171b;
    --surface-2: #1c2026;
    --border: #262b32;
    --text: #e6e8eb;
    --text-2: #9ca3af;
    --text-3: #6b7280;
    --up-soft: #064e3b;
    --down-soft: #7f1d1d;
    --accent-soft: #312e81;
    --shadow: 0 1px 3px rgba(0,0,0,.4), 0 1px 2px rgba(0,0,0,.3);
  }
  * { box-sizing: border-box; }
  html, body { margin: 0; padding: 0; }
  body {
    font: 15px/1.55 -apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", Roboto, sans-serif;
    background: var(--bg);
    color: var(--text);
    -webkit-font-smoothing: antialiased;
    min-height: 100vh;
  }
  .container { max-width: 1100px; margin: 0 auto; padding: 2rem 1.25rem 4rem; }
  header {
    display: flex; align-items: center; justify-content: space-between;
    margin-bottom: 1.75rem;
  }
  .brand { display: flex; align-items: center; gap: .65rem; }
  .brand-mark {
    width: 36px; height: 36px;
    background: linear-gradient(135deg, var(--accent), #8b5cf6);
    border-radius: 10px;
    display: grid; place-items: center;
    color: white; font-size: 1.25rem;
    box-shadow: var(--shadow);
  }
  .brand h1 {
    font-size: 1.35rem; font-weight: 700; margin: 0; letter-spacing: -.02em;
  }
  .brand .tag {
    display: inline-block; margin-left: .35rem;
    padding: .1rem .4rem;
    background: var(--surface-2);
    color: var(--text-2);
    border-radius: 6px; font-size: .7rem; font-family: var(--mono);
  }
  .header-actions { display: flex; align-items: center; gap: .5rem; }
  .icon-btn {
    width: 36px; height: 36px;
    display: grid; place-items: center;
    background: var(--surface); color: var(--text-2);
    border: 1px solid var(--border);
    border-radius: 10px;
    cursor: pointer;
    transition: all .15s;
  }
  .icon-btn:hover { color: var(--text); border-color: var(--text-3); }
  .icon-btn svg { width: 18px; height: 18px; }

  .live {
    display: inline-flex; align-items: center; gap: .4rem;
    padding: .25rem .6rem;
    background: var(--surface); border: 1px solid var(--border);
    border-radius: 999px; font-size: .75rem; color: var(--text-2);
  }
  .live-dot {
    width: 8px; height: 8px; border-radius: 50%;
    background: var(--up);
    box-shadow: 0 0 0 0 var(--up);
    animation: pulse 2s infinite;
  }
  @keyframes pulse {
    0%   { box-shadow: 0 0 0 0 rgba(16,185,129,.5); }
    70%  { box-shadow: 0 0 0 8px rgba(16,185,129,0); }
    100% { box-shadow: 0 0 0 0 rgba(16,185,129,0); }
  }

  .hero {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 1.25rem 1.5rem;
    margin-bottom: 1.5rem;
    box-shadow: var(--shadow);
  }
  .hero-row { display: flex; align-items: center; gap: 1rem; flex-wrap: wrap; }
  .hero-emoji { font-size: 1.75rem; }
  .hero-text { flex: 1; min-width: 200px; }
  .hero-title { font-size: 1.1rem; font-weight: 600; margin: 0 0 .15rem 0; }
  .hero-sub { color: var(--text-2); font-size: .85rem; }

  .stats {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 1rem; margin-bottom: 1.5rem;
  }
  .stat {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 1rem 1.25rem;
    box-shadow: var(--shadow);
    display: flex; align-items: center; gap: .85rem;
  }
  .stat-icon {
    width: 40px; height: 40px;
    border-radius: 10px;
    display: grid; place-items: center;
    font-size: 1.1rem; flex-shrink: 0;
  }
  .stat-icon.up    { background: var(--up-soft);   color: var(--up); }
  .stat-icon.down  { background: var(--down-soft); color: var(--down); }
  .stat-icon.never { background: var(--surface-2); color: var(--never); }
  .stat-icon.total { background: var(--accent-soft); color: var(--accent); }
  .stat-value { font-size: 1.5rem; font-weight: 700; line-height: 1.1; }
  .stat-label { font-size: .8rem; color: var(--text-2); margin-top: .15rem; }

  .list {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
    box-shadow: var(--shadow);
  }
  .row {
    display: grid;
    grid-template-columns: 1.4fr .7fr .9fr 1.4fr .8fr;
    gap: 1rem;
    align-items: center;
    padding: .9rem 1.25rem;
    border-bottom: 1px solid var(--border);
    transition: background .15s;
  }
  .row:last-child { border-bottom: none; }
  .row:hover { background: var(--surface-2); }
  .row.header {
    background: var(--surface-2);
    font-size: .72rem; text-transform: uppercase;
    letter-spacing: .04em; color: var(--text-2); font-weight: 600;
    padding: .65rem 1.25rem;
  }
  .name { display: flex; align-items: center; gap: .65rem; min-width: 0; }
  .dot {
    width: 10px; height: 10px; border-radius: 50%;
    flex-shrink: 0;
    box-shadow: 0 0 0 3px currentColor;
    filter: blur(.5px);
  }
  .dot.up    { background: var(--up);   color: var(--up-soft); }
  .dot.down  { background: var(--down); color: var(--down-soft); }
  .dot.never { background: var(--never);color: var(--surface-2); }
  .name-text { font-weight: 600; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .name-target { display: block; font-family: var(--mono); font-size: .75rem; color: var(--text-2); margin-top: .1rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 100%; }
  .badge {
    display: inline-block; padding: .15rem .5rem;
    background: var(--surface-2); color: var(--text-2);
    border-radius: 6px; font-size: .7rem; font-family: var(--mono);
    text-transform: lowercase;
  }
  .response { font-family: var(--mono); font-size: .85rem; color: var(--text-2); }
  .uptime { display: flex; flex-direction: column; gap: .1rem; font-family: var(--mono); font-size: .8rem; }
  .uptime-row { color: var(--text); }
  .uptime-row .label { color: var(--text-3); margin-right: .25rem; }
  .uptime-row .pct   { font-weight: 600; }
  .pct.high { color: var(--up); }
  .pct.mid  { color: #f59e0b; }
  .pct.low  { color: var(--down); }
  .spark { width: 100%; height: 32px; display: block; }
  .spark-empty { color: var(--text-3); font-family: var(--mono); font-size: .85rem; }
  .ago { font-family: var(--mono); font-size: .8rem; color: var(--text-2); }
  .err {
    grid-column: 1 / -1;
    margin-top: .5rem;
    padding: .5rem .75rem;
    background: var(--down-soft);
    color: var(--down);
    border-radius: 8px;
    font-family: var(--mono);
    font-size: .75rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  footer {
    margin-top: 2rem;
    text-align: center;
    color: var(--text-3);
    font-size: .8rem;
  }
  footer a { color: var(--text-2); text-decoration: none; }
  footer a:hover { color: var(--text); }

  @media (max-width: 760px) {
    .row { grid-template-columns: 1fr; gap: .5rem; padding: 1rem 1.25rem; }
    .row.header { display: none; }
    .name-target { font-size: .7rem; }
  }
</style>
</head>
<body>
<div class="container">
  <header>
    <div class="brand">
      <div class="brand-mark">🚦</div>
      <h1>beacon<span class="tag">v1.0.0</span></h1>
    </div>
    <div class="header-actions">
      <span class="live" title="Auto-refreshes every 15 seconds">
        <span class="live-dot"></span> live
      </span>
      <button class="icon-btn" id="theme-toggle" aria-label="Toggle theme">
        <svg id="theme-icon-light" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32l1.41-1.41"/></svg>
        <svg id="theme-icon-dark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="display:none"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>
      </button>
    </div>
  </header>

  <section class="hero">
    <div class="hero-row">
      <span class="hero-emoji">{{if eq .Down 0}}✅{{else}}⚠️{{end}}</span>
      <div class="hero-text">
        <h2 class="hero-title">{{.Overall}}</h2>
        <div class="hero-sub">Last updated {{.GeneratedAt}}</div>
      </div>
    </div>
  </section>

  <section class="stats">
    <div class="stat">
      <div class="stat-icon up">🟢</div>
      <div>
        <div class="stat-value">{{.Up}}</div>
        <div class="stat-label">operational</div>
      </div>
    </div>
    <div class="stat">
      <div class="stat-icon down">🔴</div>
      <div>
        <div class="stat-value">{{.Down}}</div>
        <div class="stat-label">down</div>
      </div>
    </div>
    <div class="stat">
      <div class="stat-icon never">⚪</div>
      <div>
        <div class="stat-value">{{.Never}}</div>
        <div class="stat-label">no data yet</div>
      </div>
    </div>
    <div class="stat">
      <div class="stat-icon total">📊</div>
      <div>
        <div class="stat-value">{{.Total}}</div>
        <div class="stat-label">monitors</div>
      </div>
    </div>
  </section>

  <section class="list">
    <div class="row header">
      <div>Monitor</div>
      <div>Type</div>
      <div>Response</div>
      <div>Uptime (24h / 7d)</div>
      <div>History</div>
    </div>
    {{range .Rows}}
    <div class="row">
      <div class="name">
        <span class="dot {{.Status}}"></span>
        <div style="min-width:0">
          <span class="name-text">{{.Name}}</span>
          <span class="name-target" title="{{.Target}}">{{.Target}}</span>
        </div>
      </div>
      <div><span class="badge">{{.Type}}</span></div>
      <div>
        <div class="response">{{if eq .Status "down"}}timeout{{else if eq .Status "never"}}—{{else}}{{.ResponseMs}} ms{{end}}</div>
        <div class="ago">{{.CheckedAgo}}</div>
      </div>
      <div class="uptime">
        <div class="uptime-row"><span class="label">24h</span><span class="pct {{if eq .Uptime24h "—"}}never{{else if le (len .Uptime24h) 0}}never{{end}}">{{.Uptime24h}}</span></div>
        <div class="uptime-row"><span class="label">7d </span><span class="pct">{{.Uptime7d}}</span></div>
      </div>
      <div>{{.SparkSVG}}</div>
      {{if .Error}}
      <div class="err">{{.Error}}</div>
      {{end}}
    </div>
    {{end}}
  </section>

  <footer>
    beacon v1.0.0 · <a href="/api/monitors">JSON API</a> · <a href="https://github.com/OguzhanKalelioglu/beacon" target="_blank" rel="noopener">GitHub</a>
  </footer>
</div>

<script>
  // Theme persistence
  (function() {
    var saved = localStorage.getItem('beacon-theme');
    if (saved) document.documentElement.setAttribute('data-theme', saved);
    updateIcons();
    document.getElementById('theme-toggle').addEventListener('click', function() {
      var cur = document.documentElement.getAttribute('data-theme');
      var next = cur === 'dark' ? 'light' : 'dark';
      document.documentElement.setAttribute('data-theme', next);
      localStorage.setItem('beacon-theme', next);
      updateIcons();
    });
    function updateIcons() {
      var dark = document.documentElement.getAttribute('data-theme') === 'dark';
      document.getElementById('theme-icon-light').style.display = dark ? 'none' : 'block';
      document.getElementById('theme-icon-dark').style.display  = dark ? 'block' : 'none';
    }
  })();
</script>
</body>
</html>
`))
