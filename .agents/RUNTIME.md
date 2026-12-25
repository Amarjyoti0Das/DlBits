# DlBits Runtime Contracts

Runtime behavior for `aria2c`, `yt-dlp`, `/api/v1` HTTP + SSE, signals, and Android background lifecycle.

## `aria2c` Modes

- **Managed (default):** Runs on demand when ongoing `aria2` downloads exist and while the TUI is open. On exit with active/queued/probing tasks, saves session state and spawns detached `<prog> --internal-watch-aria2` which saves session and calls `aria2.forceShutdown` once idle (3 consecutive poll failures exit with error). Bound to loopback on an ephemeral port with a random 32-byte hex secret, `--seed-time=0`, BitTorrent/DHT tuning, `--ca-certificate=<SSL_CERT_FILE>` when set, and session/DHT persistence. Magnet `followedBy` transitions hand off tracking to the payload GID.
- **External (`--rpc-url`):** Attaches without spawning/stopping the daemon. Global options are read-only; non-session jobs are `ExternalOnly` (excluded from history); deleting local files is disabled for non-loopback endpoints (`core.IsLoopbackURL`).
- **Built-in fallback (`internal/engine/builtin`):** Pure-Go HTTP/HTTPS fallback when managed `aria2c` is unavailable. Supports Range resume (verifies `HTTP 416` `Content-Range`), auto-renaming collisions, preserving explicit `out` filenames, dynamic `User-Agent` updates, and deterministic `(order, id)` queue ordering.

## `yt-dlp` Subprocess

- Every download passes `--newline`, `--no-colors`, `--no-quiet`, `--progress`, `--continue`, custom `DLBITS|...` progress template, `after_move:DLBITS_FILE|...` print template, and `--` before the URL.
- Android passes `DLBITS_YTDLP_SCRIPT` and `DLBITS_YTDLP_ERROR` via environment variables.
- Structured merge state (`is_merging`, `merge_progress`) is parsed in `internal/core/parse_ytdlp.go` (`ParseYtDlpMergeStatus`) and stored directly on `core.Download`.
- Format probing uses `--dump-single-json --no-warnings --no-playlist` with a 16 MiB stdout cap.
- Subprocesses run in isolated process groups (`Setpgid: true`); pause escalates `SIGINT -> SIGTERM -> SIGKILL`, cancel escalates `SIGTERM -> SIGKILL`.

## Signals

- `SIGTERM`, `SIGHUP`, and `SIGINT` cancel the runtime context so `Manager.Shutdown(ctx)` pauses `yt-dlp` jobs, persists history, saves managed session state, and stops managed `aria2c`.
- In `serve` mode, signals gracefully shut down the HTTP server before calling `Manager.Shutdown`.

## HTTP + SSE API (`/api/v1`)

- Default bind `127.0.0.1:7654`; `--port 0` picks an ephemeral port and prints the URL. Non-loopback binds require `--token` (constant-time SHA-256 Bearer auth on every route).
- Responses set `Cache-Control: no-store` and `X-Content-Type-Options: nosniff`; JSON bodies are capped at 1 MiB and decoded strictly.
- Routes: `GET health`, `POST health/refresh`, `GET themes`, `POST classify`, `GET snapshot`, `GET events` (SSE), `GET/PUT config`, `POST downloads`, `POST probe`, `POST probe-direct`, `POST retry-all`, `POST clear` (`scope`: `completed` | `failed` | `all`), `POST downloads/{id}/pause|resume|cancel|retry|delete|priority`.
- `GET /api/v1/config` and `snapshot.config` mask `external_rpc_secret` and return `external_rpc_secret_set`; `PUT /api/v1/config` preserves the stored secret when omitted/empty unless `clear_external_rpc_secret: true` is sent.
- SSE `events` sends an initial `snapshot`, `snapshot` on state changes (including `is_merging`/`merge_progress`), incremental `log` events when only `log_tail` changed (ignoring `UpdatedAt` churn), and periodic keepalive comments.
- Errors return `{"error":"..."}` with status `400`, `401`, `403`, `404`, `405`, or `500`.

## Android Background Lifecycle

- `scripts/bootstrap/android/DownloadService.kt` and `MainActivity.kt` share `DownloadService.resolveRuntimePayload`.
- `DownloadService` polls the local loopback server for foreground notification progress and restarts `libdlbits.so serve --host 127.0.0.1 --port 0` on repeated failures while `.active_job_ids` is non-empty, resuming saved jobs.
