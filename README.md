# beacon 🚦

A zero-config, single-binary, self-hosted uptime monitor written in Go.

beacon watches your HTTP endpoints, TCP ports and ICMP targets,
records every result in SQLite, and exposes a clean HTML status page
plus a JSON API. State transitions can be forwarded to a webhook
(Telegram, Slack, Discord, or anything that accepts POST JSON).

```
$ beacon add api https://api.example.com/health
✅ added monitor #1  api → https://api.example.com/health (http, every 60s)

$ beacon add db db.internal:5432 --type tcp --interval 30
✅ added monitor #2  db → db.internal:5432 (tcp, every 30s)

$ beacon serve --addr :8080
🚦 beacon serving on http://:8080/status  (interval 30s)
🟢 12:04:00 api  (http)  49ms code=200
🟢 12:04:00 db   (tcp)   12ms
```

## Features

- **Single static binary**, no CGo, no runtime dependencies. ~17 MB.
- **Three check types**: HTTP/HTTPS, TCP dial, ICMP ping (`exec: ping`).
- **SQLite store** (modernc.org/sqlite) for monitors and history.
- **Built-in status page** at `/status` with up/down/never/total
  summary pills and per-monitor rows.
- **JSON API** at `/api/monitors` and `/api/health`.
- **Webhook alerter** fires on every up→down and down→up transition.
- **Auto-discovery**: parallel TCP port scanner with banner grab.
- **Graceful shutdown** on SIGINT/SIGTERM.
- **Works as a systemd service** (or just `nohup beacon serve`).

## Install

```bash
# from source (Go 1.22+)
go install github.com/oguzhankalelioglu/beacon/cmd/beacon@latest

# or grab a release binary
curl -L https://github.com/oguzhankalelioglu/beacon/releases/latest/download/beacon-linux-amd64 \
  -o /usr/local/bin/beacon && chmod +x /usr/local/bin/beacon
```

## Quick start

```bash
# 1. add some monitors
beacon add api    https://api.example.com/health
beacon add web    https://example.com
beacon add db     db.internal:5432 --type tcp
beacon add dns    1.1.1.1 --type icmp

# 2. one-shot check
beacon check https://example.com

# 3. list and inspect
beacon list
beacon status

# 4. start the daemon + status page
beacon serve --addr :8080 --interval 30
# open http://localhost:8080/status
```

## Subcommands

| command   | what it does                                            |
| --------- | ------------------------------------------------------- |
| `add`     | register a new monitor (name, target, --type, --interval) |
| `remove`  | delete a monitor by id or name                          |
| `list`    | show all monitors with their last check                 |
| `status`  | show up/down/never/total summary                        |
| `check`   | one-shot check (http, tcp or icmp)                      |
| `discover`| parallel TCP port scan, optional --add to register      |
| `start`   | run the monitoring loop (no HTTP)                       |
| `serve`   | run the monitoring loop + HTTP status page              |

## Configuration

beacon reads everything from a single SQLite file at
`~/.beacon/beacon.db`. There is no config file. Override the path
with `$BEACON_DB` if you ever need to.

## Webhook alerter

```bash
beacon serve --webhook https://your-webhook.example.com/beacon
```

The webhook receives POST JSON like:

```json
{
  "monitor":  "api",
  "target":   "https://api.example.com/health",
  "from":     "up",
  "to":       "down",
  "error":    "dial tcp: i/o timeout",
  "event":    "transition",
  "observed": "2026-06-11T09:04:00Z"
}
```

The first observation for a monitor is always treated as the
baseline — it does not trigger a webhook. Only true state
transitions fire.

## Auto-discovery

```bash
beacon discover 192.168.1.1 --ports 22,80,443,5432,6379
beacon discover 10.0.0.5 --add --interval 30
```

Parallel connect scan (100 workers by default), IPv4-first with
dual-stack fallback, best-effort banner grab on every open port.
With `--add` it registers every open port as a TCP monitor.

## Running as a systemd service

```ini
# /etc/systemd/system/beacon.service
[Unit]
Description=beacon uptime monitor
After=network-online.target

[Service]
Type=simple
User=beacon
ExecStart=/usr/local/bin/beacon serve --addr :8080 --interval 30
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo useradd -r -s /usr/sbin/nologin beacon
sudo systemctl daemon-reload
sudo systemctl enable --now beacon
```

## HTTP API

| endpoint            | method | response                          |
| ------------------- | ------ | --------------------------------- |
| `/`                 | GET    | 302 → `/status`                   |
| `/status`           | GET    | HTML status page (15 s auto-refresh) |
| `/api/monitors`     | GET    | JSON list with live state         |
| `/api/health`       | GET    | `{"status":"ok"}` liveness probe  |

## License

MIT
