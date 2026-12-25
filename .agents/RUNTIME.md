# DlBits Runtime Contracts

Runtime behavior for `aria2c`, `yt-dlp`, `/api/v1` HTTP + SSE, signals, and Android background lifecycle.

## `aria2c` Modes

| Mode | Lifecycle & Scope | Key Behavior |
| --- | --- | --- |
| **Managed** (default) | Starts on demand when ongoing `aria2` jobs exist and while the TUI is open. | Loopback ephemeral port with a random 32-byte hex secret, `--seed-time=0`, BitTorrent/DHT tuning, `--ca-certificate=<SSL_CERT_FILE>` when set, and session/DHT persistence. Magnet `followedBy` transitions hand off tracking to the payload GID. |
| **External** (`--rpc-url`) | Attaches without spawning or stopping the daemon. | Global options are read-only. Non-session jobs are marked `ExternalOnly` (excluded from `history.json`). Local file deletion is disabled for non-loopback endpoints (`core.IsLoopbackURL`). |
| **Built-in fallback** (`internal/engine/builtin`) | Pure-Go HTTP/HTTPS fallback when managed `aria2c` is unavailable. | Supports Range resume (verifies `HTTP 416` `Content-Range`), collision auto-renaming, explicit `out` preservation, dynamic `User-Agent` updates, and deterministic `(order, id)` queue ordering. |

### Managed Shutdown Watcher
On exit with active, queued, or probing tasks, DlBits saves session state and spawns a detached `<prog> --internal-watch-aria2` process. It saves the session and calls `aria2.forceShutdown` once idle (3 consecutive poll failures exit with an error).

## `yt-dlp` Subprocess

- **Flags:** Every download passes `--newline`, `--no-colors`, `--no-quiet`, `--progress`, `--continue`, custom `DLBITS|...` progress template, `after_move:DLBITS_FILE|...` print template, and `--` before the URL.
- **Android env:** Passes `DLBITS_YTDLP_SCRIPT` and `DLBITS_YTDLP_ERROR` via environment variables.
- **Merge state:** Structured `is_merging` and `merge_progress` are parsed in `internal/core/parse_ytdlp.go` (`ParseYtDlpMergeStatus`) and stored directly on `core.Download`.
- **Format probing:** Uses `--dump-single-json --no-warnings --no-playlist` with a 16 MiB stdout cap.
- **Process groups & signals:** Subprocesses run in isolated process groups (`Setpgid: true`).
  - Pause escalates: `SIGINT -> SIGTERM -> SIGKILL`.
  - Cancel escalates: `SIGTERM -> SIGKILL`.

## Signals

- `SIGTERM`, `SIGHUP`, and `SIGINT` cancel the runtime context so `Manager.Shutdown(ctx)` pauses `yt-dlp` jobs, persists history, saves managed session state, and stops managed `aria2c`.
- In `serve` mode, signals gracefully shut down the HTTP server before calling `Manager.Shutdown`.

## HTTP + SSE API (`/api/v1`)

- **Binding & auth:** Default bind `127.0.0.1:7654`; `--port 0` picks an ephemeral port and prints the URL. Non-loopback binds require `--token` (constant-time SHA-256 Bearer auth on every route).
- **Headers & limits:** Responses set `Cache-Control: no-store` and `X-Content-Type-Options: nosniff`. JSON request bodies are capped at 1 MiB and decoded strictly.
- **Secret masking:** `GET /api/v1/config` and `snapshot.config` mask `external_rpc_secret` and return `external_rpc_secret_set`. `PUT /api/v1/config` preserves the stored secret when omitted or empty unless `clear_external_rpc_secret: true` is sent.
- **SSE stream (`GET /api/v1/events`):** Sends an initial `snapshot`, a `snapshot` on state changes (including `is_merging`/`merge_progress`), incremental `log` events when only `log_tail` changed (ignoring `UpdatedAt` churn), and periodic keepalive comments.
- **Error responses:** JSON `{"error":"..."}` with status `400`, `401`, `403`, `404`, `405`, `413`, `415`, or `500`.

### Route Summary

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/health` | Status, version, API version, auth requirement, bound address |
| `POST` | `/api/v1/health/refresh` | Re-probe engine availability |
| `GET` | `/api/v1/themes` | Canonical theme ordering and light/dark palettes |
| `POST` | `/api/v1/classify` | Classify single or batch input |
| `GET` | `/api/v1/snapshot` | Full state snapshot |
| `GET` | `/api/v1/events` | SSE stream (`snapshot`, `log`, keepalive) |
| `GET` / `PUT` | `/api/v1/config` | Read or replace `core.Config` |
| `POST` | `/api/v1/downloads` | Add URL, magnet, file path, or batch input |
| `POST` | `/api/v1/probe` | Probe `yt-dlp` formats |
| `POST` | `/api/v1/probe-direct` | Probe direct HTTP/HTTPS, magnet, or `.torrent` metadata |
| `POST` | `/api/v1/retry-all` | Retry all failed and canceled downloads |
| `POST` | `/api/v1/clear` | Clear finished downloads (`scope`: `completed`, `failed`, or `all`) |
| `POST` | `/api/v1/downloads/{id}/{action}` | `pause`, `resume`, `cancel`, `retry`, `delete`, or `priority` |

## Android Background Lifecycle

- `scripts/bootstrap/android/DownloadService.kt` and `MainActivity.kt` share `DownloadService.resolveRuntimePayload`.
- `DownloadService` polls the local loopback server for foreground notification progress and restarts `libdlbits.so serve --host 127.0.0.1 --port 0` on repeated failures while `.active_job_ids` is non-empty, resuming saved jobs.
