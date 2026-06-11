# 🔦 beacon

**Zero-config, self-hosted uptime monitor in a single Go binary.**

For IT professionals, DevOps, SREs, sysadmins who monitor their own infrastructure
but don't want a 200MB Docker stack with PostgreSQL.

```
$ ./beacon start
[INFO]  No config found, entering discovery mode
[SCAN]  Probing local ports...
[FOUND] http://localhost:3000 (Postiz backend)  → monitoring ✓
[FOUND] http://localhost:4200 (Postiz frontend) → monitoring ✓
[INFO]  Status page: http://localhost:7777
```

A status page your customers can actually see, automatically generated from
whatever's running on your machine.

---

## Why beacon?

| Tool | Setup | RAM | Config | Cost |
|------|-------|-----|--------|------|
| Uptime Kuma | Docker + Node + DB | 80-200MB | YAML/UI | Free (self-host) |
| Gatus | Docker + YAML | 50-100MB | YAML | Free |
| UptimeRobot | Cloud | — | UI | $7+/month |
| **beacon** | **Single binary, 30s** | **<10MB** | **Zero-config + discovery** | **Free** |

---

## Features

- ✅ HTTP/HTTPS endpoint monitoring (status code, response time, body keyword check)
- ✅ TCP port check
- ✅ ICMP ping (cross-platform)
- ✅ **Local network auto-discovery** — finds services on common ports automatically
- ✅ **Threshold-based alerting** — 3 consecutive failures = alert (not every spick)
- ✅ Telegram, Slack, Discord, generic webhook
- ✅ Built-in status page (vanilla HTML + Alpine.js, no framework)
- ✅ SQLite storage (max 5MB, embedded)
- ✅ Single binary, zero external dependencies
- ✅ Cross-platform (Linux, macOS, Windows, FreeBSD)
- ✅ MIT licensed

---

## Quick start

```bash
# Download (Linux x86_64)
curl -sL https://github.com/oguzhankalelioglu/beacon/releases/latest/download/beacon-linux-amd64.tar.gz | tar xz
./beacon-linux-amd64 start

# Or build from source
go install github.com/oguzhankalelioglu/beacon/cmd/beacon@latest
beacon start
```

The first run will:

1. Scan your local ports
2. Detect running services (Postiz, databases, web servers, etc.)
3. Start monitoring them every 30s
4. Serve a status page at `http://localhost:7777`
5. Save state to `~/.beacon/data.db`

---

## CLI

```
beacon start              # start monitoring daemon
beacon add <url>          # add a custom monitor
beacon remove <id>        # remove a monitor
beacon list               # show all monitors and their state
beacon status             # show current state of all monitors
beacon discover           # re-scan local ports and add new services
beacon version            # print version
```

---

## Configuration

Beacon works without config. Optional config file at `~/.beacon/config.json`:

```json
{
  "interval": "30s",
  "failure_threshold": 3,
  "webhook_url": "https://hooks.slack.com/services/...",
  "webhook_type": "slack",
  "admin_listen": ":7777",
  "monitors": [
    {
      "name": "Production API",
      "url": "https://api.example.com/health",
      "method": "GET",
      "expected_status": 200,
      "interval": "30s"
    }
  ]
}
```

---

## Status page

Beacon serves a clean, embeddable status page at `http://localhost:7777`:

```
● CodaDNS API                12ms   99.98% uptime   All systems operational
● Postiz Backend             18ms   99.92% uptime   All systems operational
● Postiz Frontend            89ms   99.88% uptime   All systems operational
● DNS Resolver                4ms   100.00% uptime  All systems operational
```

Each row shows:

- 90-day uptime percentage
- Response time (p50)
- Last 24h status timeline
- Recent incidents

---

## Architecture

```
beacon/
├── cmd/beacon/           # main entry + CLI
├── internal/
│   ├── monitor/          # HTTP, TCP, ICMP checkers
│   ├── discovery/        # local port scanner
│   ├── storage/          # SQLite layer
│   ├── alerter/          # webhook dispatchers
│   └── web/              # status page server
├── web/                  # embedded HTML/CSS/JS
├── docs/                 # additional documentation
└── install.sh            # curl-pipe-bash installer
```

---

## Roadmap

- **v0.1** — HTTP checker, SQLite, basic CLI
- **v0.2** — TCP + ICMP checkers
- **v0.3** — Auto-discovery (port scan)
- **v0.4** — Built-in status page
- **v0.5** — Webhook alerting (Telegram, Slack, Discord)
- **v1.0** — Polish, documentation, GitHub release

---

## License

MIT © [Oğuzhan Kalelioğlu](https://github.com/oguzhankalelioglu)
