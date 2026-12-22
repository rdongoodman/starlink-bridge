# Discord webhook E2E (`mockstream` → `bridge` → Discord)

Per `docs/contracts.md` §5. URL selection:

| Variable | Use |
|----------|-----|
| `BRIDGE_DISCORD_WEBHOOK_URL` | Default / non-prod (local tests, mockstream E2E). |
| `BRIDGE_DISCORD_WEBHOOK_URL_PROD` | Used when `BRIDGE_ENV=production` and this URL is set. |

## Live Discord post

Set in your shell (never commit the URL):

```powershell
$env:BRIDGE_DISCORD_WEBHOOK_URL = "<Discord channel webhook URL>"
$env:STARLINK_CLIENT_ID = "local-dev"
$env:STARLINK_CLIENT_SECRET = "local-dev"
$env:STARLINK_TOKEN_URL = "http://127.0.0.1:8080/api/auth/connect/token"
$env:STARLINK_TELEMETRY_URL = "http://127.0.0.1:8080/api/public/v2/telemetry-stream"
$env:MOCKSTREAM_SCENARIO = "normal"
$env:BRIDGE_FLAP_OPEN_POLLS = "1"
$env:BRIDGE_POLL_MAX_LINGER_MS = "0"
```

Terminal 1: `go run ./cmd/mockstream`  
Terminal 2: `go run ./cmd/bridge`  

Expect embeds titled **Starlink alert opened** (and later **cleared** / **silent** for other scenarios) in the Discord channel.

## Local loopback (no Discord secret)

```powershell
.\scripts\e2e-discord-local.ps1
```

Uses `cmd/webhooksink` as `BRIDGE_DISCORD_WEBHOOK_URL` target and asserts at least one Discord-formatted POST.