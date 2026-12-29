# Starlink Telemetry Alert & Webhook Bridge

**v0.1 Beta** — built against the public Starlink Enterprise V2 Telemetry API specification; tested locally against `cmd/mockstream`.

Deterministic Go service that polls Starlink’s telemetry stream API (or a local mock), resolves `ActiveAlert` codes from each response’s `metadata.enums.AlertsByDeviceType`, computes edge transitions (`alert.opened`, `alert.cleared`, `terminal.silent`), and dispatches webhooks (HMAC generic and/or Discord).

Module: `starlink-bridge` · Remote: [github.com/rdongoodman/starlink-bridge](https://github.com/rdongoodman/starlink-bridge)

## Quick setup (v0.1 Beta)

**Downloaded the release zip?** Open **`START-HERE.txt`**, then **`GETTING-STARTED.txt`**. On Windows, use **`run-bridge.ps1`** after editing `.env`.

1. **Get the binary** — Download `bridge` for your OS/arch from [GitHub Releases](https://github.com/rdongoodman/starlink-bridge/releases), or build/run with Docker: `docker build -t starlink-bridge:local .` (see [docs/build.md](docs/build.md)).
2. **Configure** — Copy [`.env.example`](.env.example) to `.env` and set your Starlink **Client ID** (`STARLINK_CLIENT_ID`), **Client Secret** (`STARLINK_CLIENT_SECRET`), and a **webhook** (`WEBHOOK_URL` + `WEBHOOK_HMAC_SECRET`) and/or **Discord URL** (`BRIDGE_DISCORD_WEBHOOK_URL`).
3. **Run** — Load env vars and start the bridge (`bridge` / `bridge.exe`, or `docker run` with `-e` flags). Open `http://127.0.0.1:9090/status` (if using the default ops address) for the local status board.

## Community & feedback

- **Live API feedback** — Please use [GitHub Issues](https://github.com/rdongoodman/starlink-bridge/issues) for bugs, contract mismatches, and production telemetry quirks.
- **Support development** — GitHub Sponsors: *link coming soon.*

## Architecture

```text
cmd/bridge
  └─ poller → resolver → state → dispatcher
       │          │         │          ├─ generic (HMAC, WEBHOOK_URL)
       │          │         │          └─ discord (BRIDGE_DISCORD_*)
       └─ OAuth token cache + telemetry POST (rate-limited)

cmd/mockstream — local POST /api/public/v2/telemetry-stream (+ optional OAuth stub)
```

| Package | Role |
|---------|------|
| `internal/poller` | Bearer token cache, telemetry stream POST, parse batches, account rate limit |
| `internal/resolver` | Dynamic enum lookup; unknown codes as `unknown:<code>`; remap detection |
| `internal/state` | Flap debounce, `terminal.silent`, transition events only |
| `internal/dispatcher` | HMAC signing, retries, circuit breaker, DLQ, Discord embed formatter |
| `cmd/bridge` | Wiring, `log/slog`, `/healthz`, `/metrics`, graceful shutdown |

Contracts and behavior are locked in **`docs/contracts.md`**.

## CLI

**Production bridge** (requires env below):

```powershell
go run ./cmd/bridge
```

**Local mock telemetry** (separate terminal):

```powershell
go run ./cmd/mockstream
```

**Build static binary** (see `docs/build.md`):

```powershell
.\scripts\build.ps1
# dist\bridge.exe
```

**Loopback Discord E2E** (`mockstream` → `bridge` → `webhooksink`):

```powershell
.\scripts\e2e-discord-local.ps1
```

**Docker:**

```bash
docker build -t starlink-bridge:local .
```

## Environment variables

### Required (`cmd/bridge`)

| Variable | Description |
|----------|-------------|
| `STARLINK_CLIENT_ID` | Starlink API OAuth client ID (**Device telemetry, View**) |
| `STARLINK_CLIENT_SECRET` | Starlink API OAuth client secret |

### Starlink API (optional overrides)

| Variable | Default when unset |
|----------|-------------------|
| `STARLINK_TOKEN_URL` | `https://starlink.com/api/auth/connect/token` |
| `STARLINK_TELEMETRY_URL` | `https://starlink.com/api/public/v2/telemetry/stream` |

For **live** Starlink, leave token/telemetry URLs unset. For **local mock**, point both at `cmd/mockstream` (see `docs/e2e-discord.md`).

### Outbound webhooks (optional; at least one for dispatch)

| Variable | Description |
|----------|-------------|
| `WEBHOOK_URL` | Generic HMAC webhook destination |
| `WEBHOOK_HMAC_SECRET` | HMAC secret for `X-Signature-SHA256` |
| `BRIDGE_DISCORD_WEBHOOK_URL` | Discord webhook (non-prod / default) |
| `BRIDGE_DISCORD_WEBHOOK_URL_PROD` | Discord webhook when `BRIDGE_ENV=production` |
| `BRIDGE_ENV` | Set to `production` to prefer prod Discord URL |

### Bridge tuning & ops

| Variable | Default | Description |
|----------|---------|-------------|
| `BRIDGE_OPS_LISTEN_ADDR` | `127.0.0.1:9090` | `/healthz`, `/metrics`, `/status` |
| `BRIDGE_DLQ_PATH` | (none) | Append-only DLQ JSONL file |
| `BRIDGE_POLL_BATCH_SIZE` | `1000` | Telemetry request `batchSize` |
| `BRIDGE_POLL_MAX_LINGER_MS` | `15000` | Telemetry request `maxLingerMs` |
| `BRIDGE_FLAP_OPEN_POLLS` | `2` | Polls to confirm `alert.opened` |
| `BRIDGE_FLAP_CLEAR_POLLS` | `2` | Polls to confirm `alert.cleared` |
| `BRIDGE_SILENCE_TIMEOUT_SEC` | `120` | No-row timeout for `terminal.silent` |

### `cmd/mockstream`

| Variable | Default | Description |
|----------|---------|-------------|
| `MOCKSTREAM_LISTEN_ADDR` | `127.0.0.1:8080` | HTTP listen address |
| `MOCKSTREAM_SCENARIO` | `normal` | `normal`, `flap`, `blackout`, `enum_remap` |
| `MOCKSTREAM_REQUIRE_BEARER` | `false` | Require `Authorization: Bearer …` |

Never commit secrets. Use a gitignored `.env` locally if needed.

## Operations

While `cmd/bridge` is running:

- **`GET /healthz`** — `200 ok` after at least one successful poll; `503` otherwise
- **`GET /metrics`** — `bridge_poll_latency_ms`, `bridge_active_alerts`, `bridge_dlq_depth`, `bridge_last_poll_ok`

## Docs

| Document | Purpose |
|----------|---------|
| [docs/MASTER_BLUEPRINT.md](docs/MASTER_BLUEPRINT.md) | Execution roadmap and checklist |
| [docs/contracts.md](docs/contracts.md) | Locked v1 JSON/event contracts |
| [docs/build.md](docs/build.md) | Static binary and Docker |
| [docs/e2e-discord.md](docs/e2e-discord.md) | Discord / loopback E2E |

## Verify

```powershell
go version
go test ./...
go build -o dist\bridge.exe .\cmd\bridge
```