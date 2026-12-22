# Starlink Telemetry Alert & Webhook Bridge — Master Blueprint

## Goal
Build a deterministic, zero-LLM Go service that polls Starlink's stateless Telemetry Stream API (or a local mock server), dynamically resolves `ActiveAlert` enums from `metadata.enums.AlertsByDeviceType`, tracks state transitions (`alert.opened`, `alert.cleared`, `terminal.silent`), and dispatches HMAC-signed webhooks.

## Architecture (4-Stage Pipeline)
- `cmd/mockstream` — Local mock server replaying 15s batches, flapping alerts, blackouts, and mid-stream enum remaps.
- `internal/poller` — Polls telemetry endpoint, caches 15m bearer tokens, enforces 250 req/min token-bucket limit.
- `internal/resolver` — Resolves numeric `ActiveAlert` codes dynamically per response; preserves unknown codes.
- `internal/state` — Tracks dish state, suppresses brief flaps, triggers `terminal.silent` on missed heartbeats.
- `internal/dispatcher` — Sends HMAC-signed webhooks (`X-Signature-SHA256`, timestamp, `event_id`), retries transient errors with full-jitter backoff, circuit breaker per destination, replayable DLQ.
- `cmd/bridge` — Wires the 4 stages, env-only config, `/healthz`, `/metrics`, graceful shutdown.

## Execution Roadmap
(Mozart: Check off `[x]` only after `go build ./...` and `go test ./...` pass for that step.)

### Phase 1: Foundation & Contracts
- [x] 1.1 Verify local environment (`go version`, `git --version`).
- [x] 1.2 Initialize Go module and create empty directory skeleton (`cmd/bridge`, `cmd/mockstream`, `internal/poller`, `internal/resolver`, `internal/state`, `internal/dispatcher`).
- [x] 1.3 Write `docs/contracts.md` locking JSON schemas for telemetry input and webhook outputs (`alert.opened`, `alert.cleared`, `terminal.silent`).

### Phase 2: Local Mock Stream Server (`cmd/mockstream`)
- [x] 2.1 Implement local HTTP server mimicking `POST /api/public/v2/telemetry-stream` on 15s intervals.
- [x] 2.2 Add 4 replay scenarios: `normal`, `flap`, `blackout`, and `enum_remap`.
- [ ] 2.3 Verify mock responses locally via curl.

### Phase 3: Core Pipeline (`poller` -> `resolver` -> `state`)
- [x] 3.1 Build `internal/poller` with bearer token cache, telemetry POST, §1.5 errors, and token-bucket rate limiter.
- [x] 3.2 Build `internal/resolver` with dynamic `metadata.enums.AlertsByDeviceType` lookup + table-driven tests.
- [x] 3.3 Build `internal/state` with transition logic, flap debounce, and `terminal.silent` timeout + table-driven tests covering all 4 mock scenarios.

### Phase 4: Webhook Dispatcher & Resilience (`internal/dispatcher`)
- [x] 4.1 Implement HMAC-SHA256 signing, timestamp, and unique `event_id` headers.
- [x] 4.2 Add full-jitter exponential backoff, strict `4xx` vs `5xx` retry rules, and per-destination circuit breaker.
- [x] 4.3 Add replayable dead-letter queue (DLQ) + table-driven tests.

### Phase 5: Wiring, Observability & Packaging (`cmd/bridge`)
- [x] 5.1 Wire all 4 stages in `cmd/bridge` with env-only config and graceful `SIGINT`/`SIGTERM` shutdown.
- [x] 5.2 Add `/healthz` and `/metrics` endpoints (poll latency, active alerts, DLQ depth).
- [x] 5.3 Package as single static binary / minimal Dockerfile and run end-to-end test against `cmd/mockstream`. *(Loopback E2E: `scripts/e2e-discord-local.ps1`; build: `docs/build.md`, `Dockerfile`.)*
- [ ] 5.4 Discord webhook end-to-end test target (live Discord channel confirmation; loopback done in 5.3 script).
- [ ] 5.5 Optional embedded local read-only status page (off by default; keep the core bridge headless).

### Phase 6: Real-World Validation (Post-Build)
- [ ] 6.1 Test against one live US Starlink Business/Enterprise account (**Device telemetry, View**).
- [ ] 6.2 Tune debounce windows and silence timeouts from live data.
- [ ] 6.3 Finalize hosted relay pricing tiers and deployment docs.

## Working Protocol
- Always obey `.cursor/rules/starlink-bridge.mdc`.
- Work one single step at a time. Stop and report exact test/build output before moving to the next step.