# pmm-mcp

A **read-only [MCP](https://modelcontextprotocol.io) server** for
[Percona Monitoring and Management (PMM)](https://www.percona.com/software/database-tools/percona-monitoring-and-management),
written in Go.

It lets an AI assistant (Claude Desktop, Cursor, VS Code, custom agents…) inspect
your PMM instance in natural language — find slow queries, triage failing health
checks, audit backups, map your inventory — by exposing **49 read-only tools** over
the PMM REST API. **No write or mutating operations are available**, by design.

> Built on the official [`github.com/modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk).
> A static binary in a distroless image is **~11 MB**.

---

## Contents

- [How it works](#how-it-works)
- [Quick start — Claude Desktop (stdio)](#quick-start--claude-desktop-stdio)
- [Quick start — streaming clients (HTTP)](#quick-start--streaming-clients-http)
- [Configuration](#configuration)
- [Tool reference](#tool-reference)
- [Example prompts](#example-prompts)
- [Local development](#local-development)
- [Security model](#security-model)
- [Troubleshooting](#troubleshooting)

---

## How it works

The server talks to PMM's REST API using a bearer token, and exposes that data to
MCP clients over one of two transports:

```
                       ┌──────────────────────────────┐
  MCP client(s) ──────►│        pmm-mcp            │──────► PMM REST API
  (Claude, Cursor,     │  stdio  OR  Streamable HTTP  │        (/v1/...)
   VS Code, agents)    │  49 read-only tools          │   Authorization: Bearer glsa_…
                       └──────────────────────────────┘
```

- **stdio** — the client spawns the server as a subprocess (one per client). Ideal
  for local desktop use; no network port, no auth needed (the process boundary is
  the trust boundary). This is how Claude Desktop runs it by default.
- **http** — a long-running server exposes a Streamable HTTP endpoint at `/mcp` that
  many clients connect to. Gated by a static bearer token. Ideal for shared/team
  deployments behind TLS.

---

## Quick start — Claude Desktop (stdio)

### 1. Create a read-only PMM token

In PMM → **Settings → Users → Service Accounts**, create a service account with the
**Viewer** role and generate a token (it looks like `glsa_…`).

### 2. Build the image

```bash
git clone git@github.com:percona/pmm-mcp.git
cd pmm-mcp
podman build -t pmm-mcp:latest .     # or: docker build -t pmm-mcp:latest .
```

### 3. Add it to Claude Desktop

Edit `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "pmm": {
      "command": "/opt/podman/bin/podman",
      "args": [
        "run", "--rm", "-i",
        "-e", "PMM_URL=https://your-pmm.internal",
        "-e", "PMM_API_TOKEN=glsa_xxxxxxxxxxxxxxxxxxxx",
        "localhost/pmm-mcp:latest"
      ]
    }
  }
}
```

> Use `docker` instead of `/opt/podman/bin/podman` if you run Docker. The `-i` flag
> is required — it keeps stdin open for the stdio transport.

### 4. Restart Claude Desktop

Fully quit (**Cmd+Q**) and reopen. The `pmm` tools appear under the tools (hammer)
icon. Claude spawns the container on demand and removes it (`--rm`) when the session
ends — so it only appears in `podman ps` while a client is connected.

---

## Quick start — streaming clients (HTTP)

Run one long-running server that any HTTP-capable MCP client can connect to:

```bash
cp .env.example .env          # fill in PMM_URL, PMM_API_TOKEN, PMM_MCP_AUTH_TOKEN
podman run --rm -d -p 9000:9000 \
  -e PMM_TRANSPORT=http \
  --env-file .env \
  localhost/pmm-mcp:latest
```

Or with compose:

```bash
docker compose up -d           # uses docker-compose.yml + .env
```

Clients connect to **`http://your-host:9000/mcp`** and must send the header
`Authorization: Bearer <PMM_MCP_AUTH_TOKEN>`. Missing/invalid tokens get `401`.

Verify it's up:

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:9000/mcp            # 401 (no token)
curl -s -X POST http://localhost:9000/mcp \
  -H "Authorization: Bearer <your-secret>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"t","version":"0.1"}}}'
```

> For production, terminate TLS and/or handle auth with a reverse proxy
> (Caddy / nginx / Traefik) in front of the server.

---

## Configuration

All configuration is via environment variables (prefix `PMM_`):

| Variable | Required | Default | Description |
|---|---|---|---|
| `PMM_URL` | **yes** | — | Base URL of your PMM server, e.g. `https://pmm.internal` |
| `PMM_API_TOKEN` | **yes** | — | Service-account token (`glsa_…`), Viewer role |
| `PMM_VERIFY_TLS` | no | `true` | Set `false` to allow self-signed PMM certs |
| `PMM_TIMEOUT_SECONDS` | no | `30` | Per-request timeout to the PMM API |
| `PMM_RETRIES` | no | `2` | Retries on transient failures (5xx / transport). Set `0` to disable. |
| `PMM_DEFAULT_TIME_RANGE` | no | `1h` | Default QAN lookback when none given: `1h`,`3h`,`6h`,`12h`,`24h` |
| `PMM_TRANSPORT` | no | `stdio` | `stdio` or `http` |
| `PMM_HOST` | no | `0.0.0.0` | HTTP bind host (http transport) |
| `PMM_PORT` | no | `9000` | HTTP bind port (http transport) |
| `PMM_MCP_AUTH_TOKEN` | http only | — | Bearer token clients must present (http transport) |

---

## Tool reference

All 31 tools are **read-only**.

### Inventory
| Tool | Description |
|---|---|
| `list_services` | List monitored services (filter by type / node / external group) |
| `get_service` | Details of one service by ID |
| `list_active_service_types` | Distinct service types currently active |
| `list_nodes` | List nodes (filter by node type) |
| `get_node` | Details of one node by ID |
| `list_agents` | List monitoring agents (filter by service / node / type) |
| `get_agent` | Details of one agent by ID |
| `get_agent_logs` | Recent log lines from an agent (diagnostics) |
| `list_agent_versions` | Installed pmm-agent versions and update severity |

### Query Analytics (QAN)
| Tool | Description |
|---|---|
| `get_query_report` | Ranked report of queries by load/latency — **the main tool for finding slow queries** |
| `get_query_metrics` | Detailed metrics (p99, avg, rate, sparkline) for a query or service |
| `get_query_example` | Real example query texts (with actual parameter values) for a fingerprint |
| `get_qan_labels` | All QAN dimension labels + values (discover services/clusters with data) |
| `get_query_plan` | Stored execution plan for a query fingerprint |
| `get_query_schema` | Table / schema definitions referenced by a query |
| `get_explain_fingerprint` | Placeholder-safe EXPLAIN form of a query |
| `get_query_histogram` | Query-time histogram (latency distribution) |
| `list_qan_metric_names` | All QAN metric column names available |
| `get_qan_filters` | Filterable dimensions ranked by a main metric |
| `check_query_exists` | Confirm QAN has ingested a query for a service |

### Advisors / Health
| Tool | Description |
|---|---|
| `list_advisors` | Available Percona advisors (Security, Performance, Configuration…) |
| `list_advisor_checks` | Individual checks with names, summaries, enabled status |
| `list_failed_services` | Services with failing health checks (overview, by severity) |
| `get_failed_checks` | Failing checks for a service — name, severity, description, remediation URL |

### Backups
| Tool | Description |
|---|---|
| `list_backup_artifacts` | Completed backup artifacts (filter by service) |
| `list_scheduled_backups` | Scheduled backup jobs (frequency, retention, status) |
| `list_restore_history` | Restore operations history |
| `list_pitr_timeranges` | Point-in-Time Recovery ranges for an artifact |
| `list_backup_locations` | Configured storage locations (S3, filesystem…) |
| `list_artifact_compatible_services` | Services compatible for restore from an artifact |
| `get_backup_logs` | Raw tool logs from a backup artifact (diagnose failures) |
| `get_restore_logs` | Raw tool logs from a restore operation |

### Server / Platform
| Tool | Description |
|---|---|
| `get_server_version` | PMM version, distribution, timestamp |
| `check_for_updates` | Whether a PMM update is available |
| `get_update_status` | Progress / init status of a running server update |
| `get_server_settings` | Server config: retention, telemetry, STT… |
| `get_readonly_settings` | Non-sensitive subset of settings (works with Viewer tokens) |
| `get_server_readiness` | Readiness/liveness probe |
| `get_ha_status` | High-Availability status (leader, members) |
| `list_ha_nodes` | All HA cluster members |
| `check_leadership` | Whether this node is the HA leader |
| `list_changelogs` | Changelogs / release notes on this instance |
| `list_alert_templates` | Alerting rule templates (expressions, severity, labels) |
| `list_users` | PMM user accounts |
| `get_current_user` | The currently authenticated user |

### Real-Time Analytics
| Tool | Description |
|---|---|
| `list_running_queries` | Snapshot of queries currently executing on RTA-enabled services |
| `list_rta_services` | Services compatible with RTA |
| `list_rta_sessions` | Active RTA capture sessions |

### Actions
| Tool | Description |
|---|---|
| `get_action` | Read the result of a previously started PMM action (e.g. PT summary). Cannot start or cancel actions. |

---

## Example prompts

Once connected, try asking your assistant:

- *"What are the top 10 slowest queries on my databases in the last hour?"*
- *"Show me a real example and the detailed metrics for the heaviest query right now."*
- *"Which services have failing health checks? Group them by severity."*
- *"When was the last backup for each service? Any gaps?"*
- *"List all my MySQL services and which agents are monitoring them."*
- *"Is PMM healthy, up to date, and is HA enabled?"*
- *"What alert templates are defined — which ones are critical severity?"*

---

## Local development

Requires **Go 1.25+**.

```bash
go build -o pmm-mcp .
PMM_URL=https://pmm.internal PMM_API_TOKEN=glsa_xxx ./pmm-mcp      # stdio
go vet ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the read-only contract, code style,
and the checklist before opening a PR.

Project layout:

```
.
├── main.go                    # entrypoint, transport selection, bearer middleware
├── Dockerfile                 # multi-stage: golang:1.25 → distroless static
├── docker-compose.yml         # http/streaming deployment
└── internal/
    ├── config/                # env-var loading + validation
    ├── pmm/                   # PMM REST client (retries, structured errors, User-Agent)
    └── tools/                 # the 49 tools (inventory, qan, advisors, backups, server, rta, actions)
```

---

## Security model

- **Read-only by construction.** Only `GET` and read-style `POST` endpoints are
  called; no PMM endpoint that creates, changes, or deletes anything is wired up.
- **Least privilege.** Use a PMM service account with the **Viewer** role. Even if
  the token leaked, it cannot write — PMM enforces it server-side too.
- **stdio:** no port, no inbound surface. The container talks only to PMM.
- **http:** static bearer token required on every request; put TLS + a reverse
  proxy in front for anything beyond localhost.
- **Secrets:** never commit `.env` (it is gitignored). Pass tokens via environment
  or your secrets manager.
- **Error messages:** the client redacts the bearer token from all errors and
  truncates the PMM response body to 4 KiB (`internal/pmm/client.go`), so
  logging a tool error to a chat surface is safe.

---

## Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `401 Unauthorized` from PMM | Token wrong/expired, or lacks permission for that endpoint. Regenerate a Viewer token. |
| Some tools return `401` but QAN works | The token's role doesn't grant inventory/advisors/backups. Use a full **Viewer** account. |
| Container shows `Up … (starting)` forever | Cosmetic — the image has no healthcheck, so Podman never flips the label. The server is working. |
| Two containers appear | Normal for stdio: one per connected client surface. They exit when the client quits. |
| TLS errors against self-signed PMM | Set `PMM_VERIFY_TLS=false`. |
| Tools don't appear in Claude Desktop | Fully quit (Cmd+Q) and reopen — the config is read only at startup. |
