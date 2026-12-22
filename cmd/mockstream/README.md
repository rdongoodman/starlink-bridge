# mockstream

Local Starlink telemetry stream mock (`docs/contracts.md` §1.1).

## Run

```bash
go run ./cmd/mockstream
```

## Environment

| Variable | Default | Description |
|----------|---------|-------------|
| `MOCKSTREAM_LISTEN_ADDR` | `127.0.0.1:8080` | HTTP listen address |
| `MOCKSTREAM_SCENARIO` | `normal` | `normal`, `flap`, `blackout`, `enum_remap`, or `fleet` (840 dishes) |
| `MOCKSTREAM_REQUIRE_BEARER` | `false` | If `true`, require `Authorization: Bearer <token>` (any non-empty token) |

## Endpoint

`POST /api/public/v2/telemetry-stream` — JSON body `batchSize` / `maxLingerMs` (Starlink defaults honored). Blocks up to `maxLingerMs` before returning the next batch (15s cadence when clients use default linger).

Bearer is **optional** unless `MOCKSTREAM_REQUIRE_BEARER=true`.

## Fleet extras

- Flag `-disrupt-interval=15s` (fleet only): cycles `ut-fleet-0001`–`0004` through healthy → silent → alert → resolved on each tick.
- `POST /chaos` (fleet only): JSON `{"action":"alert"|"silence"|"recovery"|"random","device_id":"optional"}` to force a dish state on the next poll batch.