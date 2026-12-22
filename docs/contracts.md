# Starlink Bridge — Locked Contract v1

Deterministic contracts for polling, resolution, state, and dispatch. No LLM or runtime enum tables. All times in outbound JSON use RFC 3339 UTC unless noted.

**Version:** `bridge_contract_version: "1"`

---

## 1. Telemetry stream input schema

### 1.1 Endpoints and transport

| Role | Method | Path | Notes |
|------|--------|------|--------|
| Starlink production | `POST` | `https://starlink.com/api/public/v2/telemetry/stream` | Official stream URL ([Telemetry API](https://starlink.readme.io/docs/telemetry-api)). |
| Local mock (`cmd/mockstream`) | `POST` | `/api/public/v2/telemetry-stream` | Same JSON body and response envelope as production; path alias for local routing only. |

**Request headers (poller):**

- `Authorization: Bearer <access_token>`
- `Content-Type: application/json`
- `Accept: */*`

**Poll request body (JSON object):**

| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| `batchSize` | integer | no | Default `1000`; max `65000`. |
| `maxLingerMs` | integer | no | Default `15000`; max `65000`. |

Recommended v1 defaults: `batchSize=1000`, `maxLingerMs=15000` (15s batch cadence).

### 1.2 Poll response envelope

Top-level object:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `data` | object | yes | Compact telemetry rows and column map. |
| `metadata` | object | yes | Account/stream metadata; includes alert enums. |

**`data` object:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `columnNamesByDeviceType` | object | yes | Map **device-type key** (e.g. `"u"`, `"r"`) → array of column name strings. Parsed on **every** response; order may change. |
| `values` | array | yes | Each element is one **row**: array of values aligned to `columnNamesByDeviceType[row[0]]`. |

**Row layout (normative):**

- Index `0`: device-type key string (must exist in `columnNamesByDeviceType`).
- Remaining indices: values for that device type’s column list in order.

**`metadata` object (minimum for bridge v1):**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `enums` | object | yes | Enum dictionaries for this response. |
| `enums.AlertsByDeviceType` | object | yes | Per device-type key → map of alert code string → alert name string (see §2). |
| `enums.DeviceType` | object | no | Optional human labels; not used for resolution. |

### 1.3 Device row fields (poller extraction)

For each row, poller **must** resolve columns by name on the row’s device-type column list (not by fixed index).

| Logical field | Column name match (first hit wins) | Type in row | Notes |
|---------------|-------------------------------------|-------------|--------|
| Device type key | (row index `0`) | string | e.g. `"u"`. |
| Device ID | `DeviceId` | string | Stable terminal/router id. |
| Heartbeat / last seen | `UtcTimestampNs` | integer | Nanoseconds since Unix epoch; **lastSeen** for this observation. |
| Active alerts | `ActiveAlerts`, else `ActiveAlert` | array of numbers **or** JSON numbers in array | Empty array `[]` = no active alerts. Missing column → treat as `[]` and log at warn. |

Poller output per batch: `ParsedBatch` containing `fetched_at` (bridge clock, RFC 3339), `rows []ParsedRow`, and passthrough `metadata` (unchanged JSON subtree).

**`ParsedRow` (poller → resolver):**

```json
{
  "device_type_key": "u",
  "device_id": "ut12345678-a12b3456-123456c1",
  "utc_timestamp_ns": 1691192352000000000,
  "active_alert_codes": [82],
  "metadata": { "enums": { "AlertsByDeviceType": { } } }
}
```

`metadata` on each row is the **full** response `metadata` (shared across rows in the batch).

### 1.4 OAuth token (poller; not telemetry body)

| Item | Value |
|------|--------|
| URL | `POST https://starlink.com/api/auth/connect/token` (override: `STARLINK_TOKEN_URL`) |
| Body | `application/x-www-form-urlencoded`: `client_id`, `client_secret`, `grant_type=client_credentials` |
| Cache | Access token TTL ~15 minutes; refresh near expiry or on telemetry `401`. |

### 1.5 HTTP error shapes (poller)

**Success:** `200` with JSON envelope in §1.2.

**Auth / client errors (non-retryable by poller unless noted):**

| Status | Body | Poller action |
|--------|------|----------------|
| `401` | JSON or empty | Invalidate token cache; refresh token once; retry telemetry once. |
| `403` | optional `message` / Starlink error JSON | Surface error; do not clear terminal state as “all clear”. |
| `400`, `404`, `422` | optional error JSON | Surface error; no unbounded retry. |

**Rate limit / transient:**

| Status | Body | Poller action |
|--------|------|----------------|
| `429` | optional; may include `Retry-After` | Exponential backoff + jitter; respect `Retry-After` when present. |
| `408`, `5xx` | optional | Retry with backoff + jitter. |

**Normalized poller error object (logging/metrics):**

```json
{
  "error_class": "auth|client|rate_limit|transient|network",
  "http_status": 429,
  "retryable": true,
  "message": "human-readable, no secrets"
}
```

Account rate limit (bridge-enforced): max **250** telemetry `POST`s per rolling **60s** per account (token bucket in `internal/poller`, safety margin below Starlink cap).

---

## 2. `metadata.enums.AlertsByDeviceType` resolution

**Input:** `ParsedRow` + full `metadata.enums.AlertsByDeviceType`.

**Device-type keying:** Use `ParsedRow.device_type_key` (row index 0). Lookup table = `AlertsByDeviceType[device_type_key]`. If key missing → empty map; all codes on that row are **unknown** (§2.2).

**Code normalization:** Each active code is integer `n`. Lookup uses decimal string key `strconv.Itoa(n)` against the map (Starlink returns string keys in JSON, e.g. `"82"`).

**Output per code — `ResolvedAlert`:**

```json
{
  "device_type_key": "u",
  "device_id": "ut…",
  "alert_code": 82,
  "alert_name": "software_update_reboot_pending",
  "known": true
}
```

### 2.1 Known mapping

If `alert_name` exists for `alert_code` → `known: true`, set `alert_name`.

### 2.2 Unknown codes (verbatim preservation)

If no map entry for `alert_code`:

- `known: false`
- `alert_name` **must** be the sentinel string `unknown:<decimal_code>` (e.g. `unknown:999`)
- Never drop the code; never substitute a hardcoded enum table.

### 2.3 Mid-stream enum remap

Metadata is authoritative **per poll**. State tracks alerts by `(device_id, alert_code)` plus last resolved `alert_name`.

When the same `alert_code` maps to a **different** `alert_name` than the previous poll:

1. Emit **`alert.cleared`** for the old name (same `alert_code` in payload).
2. Emit **`alert.opened`** for the new name.

If code disappears and reappears with a new name, normal open/clear rules apply; remap rule applies only while the code stays continuously in `active_alert_codes`.

---

## 3. State transition events

All events share base fields:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `bridge_contract_version` | string | yes | `"1"` |
| `event_type` | string | yes | `alert.opened` \| `alert.cleared` \| `terminal.silent` |
| `event_id` | string | yes | UUID v4; unique per emitted event (see §4.3). |
| `occurred_at` | string | yes | RFC 3339 UTC; bridge emission time. |
| `device_id` | string | yes | Starlink `DeviceId`. |
| `device_type_key` | string | yes | e.g. `"u"`. |
| `account_poll_seq` | integer | yes | Monotonic per-bridge poll counter after successful parse. |

### 3.1 `alert.opened`

**Extra fields:**

| Field | Type | Required |
|-------|------|----------|
| `alert_code` | integer | yes |
| `alert_name` | string | yes |
| `known` | boolean | yes |
| `first_seen_at` | string | yes | RFC 3339 UTC (first sighting in debounce window). |
| `confirmed_at` | string | yes | RFC 3339 UTC (when open confirmed). |

**Trigger:** `alert_code` not in bridge **confirmed open set** for `device_id`, and present in current resolved active set.

**Flap suppression (open):** Require the same `(device_id, alert_code)` in **N** consecutive successful polls (`BRIDGE_FLAP_OPEN_POLLS`, default **2**). Emit **one** `alert.opened` on the Nth poll. Polls with missing device row do **not** increment the open streak (streak resets).

### 3.2 `alert.cleared`

**Extra fields:**

| Field | Type | Required |
|-------|------|----------|
| `alert_code` | integer | yes |
| `alert_name` | string | yes | Last confirmed name for this code. |
| `known` | boolean | yes |
| `cleared_at` | string | yes | RFC 3339 UTC. |
| `last_seen_at` | string | yes | RFC 3339 UTC of last poll where code was active. |

**Trigger:** Code was confirmed open and absent from resolved active set for **M** consecutive successful polls (`BRIDGE_FLAP_CLEAR_POLLS`, default **2**).

**Not a clear:** Missing device row / blackout → do **not** emit `alert.cleared` for that device (see §3.3).

### 3.3 `terminal.silent`

**Extra fields:**

| Field | Type | Required |
|-------|------|----------|
| `last_seen_at` | string | yes | Last `UtcTimestampNs` converted to RFC 3339, or last batch `fetched_at` if no row. |
| `silent_since` | string | yes | RFC 3339 UTC when silence threshold crossed. |
| `timeout_sec` | integer | yes | Configured `BRIDGE_SILENCE_TIMEOUT_SEC`. |
| `last_known_alert_codes` | array of integer | yes | Snapshot at silence (may be empty). |

**Trigger:** Device was **previously observed** at least once, and no row with that `device_id` appears in any successfully parsed batch for longer than `BRIDGE_SILENCE_TIMEOUT_SEC` (default **120**) based on bridge monotonic clock at poll completion.

**Never:** Treat silence as all-clear; do not emit `alert.cleared` for all codes solely due to silence.

**Recovery:** On next row for `device_id`, emit **no** automatic `alert.opened` until open debounce (§3.1) satisfied again.

### 3.4 Configuration (env)

| Variable | Default | Purpose |
|----------|---------|---------|
| `BRIDGE_FLAP_OPEN_POLLS` | `2` | Consecutive polls to confirm open. |
| `BRIDGE_FLAP_CLEAR_POLLS` | `2` | Consecutive polls to confirm clear. |
| `BRIDGE_SILENCE_TIMEOUT_SEC` | `120` | No-row silence threshold. |

---

## 4. Generic HMAC-signed webhook contract

Applies to **generic** destinations (`WEBHOOK_URL`). Discord uses §5 (no HMAC).

### 4.1 HTTP delivery

- Method: `POST`
- `Content-Type: application/json`
- Body: **exactly one** event object (§3 plus type-specific fields).

### 4.2 Canonical JSON body

- Serialize with Go `encoding/json.Marshal` on the event struct (stable field order from struct definition).
- No whitespace normalization beyond what `Marshal` produces.
- UTF-8; no BOM.

### 4.3 Headers and idempotency

| Header | Required | Format |
|--------|----------|--------|
| `X-Webhook-Timestamp` | yes | Unix time **seconds** as decimal string (e.g. `"1734883200"`). |
| `X-Event-ID` | yes | Same value as body `event_id` (UUID v4). |
| `X-Signature-SHA256` | yes | `sha256=` + lowercase hex HMAC-SHA256. |

**Signing input (bytes):**

```text
<X-Webhook-Timestamp> + "." + <raw JSON body bytes>
```

**Secret:** `WEBHOOK_HMAC_SECRET` (env). Receivers must reject if timestamp skew &gt; `WEBHOOK_MAX_SKEW_SEC` (default **300**); bridge documents default only.

**Idempotency:** Receivers should dedupe on `event_id`. Retries **must** reuse the same body and `event_id`; only redeliver.

### 4.4 Retry policy (dispatcher)

| Condition | Retry |
|-----------|--------|
| Network error, timeout | yes |
| `408`, `429`, `5xx` | yes |
| Other `4xx` | **no** (dead-letter after policy exhausted) |

Per-destination circuit breaker: open after **5** failures in last **10** attempts → queue only until half-open probe.

Backoff: exponential base 1s, full jitter, max delay **3600s**.

### 4.5 DLQ record shape

Append-only JSON lines (one record per line):

```json
{
  "dlq_id": "uuid-v4",
  "destination_id": "string",
  "enqueued_at": "RFC3339",
  "attempts": 12,
  "last_error": "string",
  "last_http_status": 503,
  "event": { }
}
```

`event` is the full unsigned event payload. Replay resends with original `event_id` and signature.

---

## 5. Discord webhook formatting (Phase 5.4)

### 5.1 Env and URL selection

| Variable | Purpose |
|----------|---------|
| `BRIDGE_DISCORD_WEBHOOK_URL` | Primary URL for E2E and non-prod (mockstream tests). |
| `BRIDGE_DISCORD_WEBHOOK_URL_PROD` | Production URL when `BRIDGE_ENV=production`. |
| `BRIDGE_ENV` | `production` \| otherwise non-prod. |

**Selection:** If `BRIDGE_ENV=production` and `BRIDGE_DISCORD_WEBHOOK_URL_PROD` is non-empty → use prod URL; else use `BRIDGE_DISCORD_WEBHOOK_URL`. Missing selected URL → destination disabled (log error).

**Transport:** `POST` to Discord Execute Webhook URL; **no** §4 HMAC headers.

### 5.2 Event → Discord payload

Single JSON body per event (Discord [Execute Webhook](https://discord.com/developers/docs/resources/webhook#execute-webhook)):

- `username`: `"Starlink Bridge"` (fixed v1).
- `allowed_mentions`: `{ "parse": [] }`.
- **One embed** (rich), no `content` unless embed title would exceed limits.

**Embed limits (v1):**

| Embed field | Max length |
|-------------|------------|
| `title` | 256 |
| `description` | 4096 |
| Field `name` | 256 |
| Field `value` | 1024 |
| Fields count | 25 |
| Total embed | Respect Discord 6000 char guideline |

**Mapping:**

| `event_type` | `embed.title` | `embed.color` (decimal) | Fields (name → value) |
|--------------|---------------|-------------------------|-------------------------|
| `alert.opened` | `Starlink alert opened` | `15158332` (red) | `Device` → device_id; `Type` → device_type_key; `Alert` → `alert_name` + ` (` + code + `)`; `Known` → known; `Event ID` → event_id |
| `alert.cleared` | `Starlink alert cleared` | `3066993` (green) | Same as opened |
| `terminal.silent` | `Starlink terminal silent` | `16776960` (yellow) | `Device`; `Silent since` → silent_since; `Last seen` → last_seen_at; `Last alerts` → comma-separated codes or `none` |

Truncate field values to max length with suffix `…`. JSON `POST`, `Content-Type: application/json`. Query `?wait=true` optional for tests.

### 5.3 E2E acceptance (5.4)

With `cmd/mockstream` scenario `normal` (and flap/blackout/enum_remap for regression), bridge pointed at mock + `BRIDGE_DISCORD_WEBHOOK_URL`, operator verifies Discord channel receives embeds matching §5.2 for each transition type.

---

## 6. Contract-to-package mapping

| Package | Owns | Must not |
|---------|------|----------|
| **`internal/poller`** | §1 request/response, `ParsedBatch`/`ParsedRow`, token cache, §1.5 errors, §1 account rate limit | Resolve alerts, transitions, webhooks |
| **`internal/resolver`** | §2 `ResolvedAlert` list per row; remap detection inputs | HTTP, state, dispatch |
| **`internal/state`** | §3 transitions, flap/silence config; inputs: resolved batches | HTTP, enums hardcoding, signing |
| **`internal/dispatcher`** | §4 generic HMAC POST; §5 Discord formatter; §4.4–4.5 retry/DLQ/circuit breaker | Telemetry parse, transition rules |
| **`cmd/mockstream`** | Serves §1.2 envelopes on 15s cadence; fixtures: `normal`, `flap`, `blackout`, `enum_remap` (flags/env) | Bridge business logic |
| **`cmd/bridge`** | Env wiring, poll loop orchestration, `/healthz`, `/metrics`, graceful shutdown; env keys in §3.4, §4, §5.1, `STARLINK_CLIENT_ID`, `STARLINK_CLIENT_SECRET`, `STARLINK_TELEMETRY_URL`, `WEBHOOK_URL`, `WEBHOOK_HMAC_SECRET` | Business logic beyond wiring |

**Data flow:** `poller` → `resolver` → `state` → `dispatcher` (destination profile: `generic` \| `discord` per env).

---

*End of contract v1.*