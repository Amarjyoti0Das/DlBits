# DlBits Runtime Contracts

Runtime behavior for `aria2c`, `yt-dlp`, `/api/v1` HTTP + SSE, signals, and Android background lifecycle.

## `aria2c` Modes

| Mode | Lifecycle & Scope | Key Behavior |
| --- | --- | --- |
| **Managed** (default) | Starts on demand when ongoing `aria2` jobs exist and while the TUI is open. | Loopback ephemeral port with a random 32-byte hex secret, `--seed-time=0`, BitTorrent/DHT tuning, `--ca-certificate=<SSL_CERT_FILE>` when set, and session/DHT persistence. Magnet `followedBy` transitions hand off tracking to the payload GID. |
| **External** (`--rpc-url`) | Attaches without spawning or stopping the daemon. | Global options are read-only. Non-session jobs are marked `ExternalOnly` (excluded from `history.json`). Local file deletion is disabled for non-loopback endpoints (`core.IsLoopbackURL`). |

### Managed Shutdown Watcher
On exit with active, queued, or probing tasks, DlBits saves session state and spawns a detached `<prog> --internal-watch-aria2` process. It saves the session and calls `aria2.forceShutdown` once idle (3 consecutive poll failures exit with an error).

## `yt-dlp` Media Resolver & `ffmpeg` Merge

- **Stream resolution:** `yt-dlp` runs only for probing (`--dump-single-json --no-warnings --no-playlist --skip-download`), playlist enumeration (`--flat-playlist`), and resolving direct HTTP/HTTPS stream URLs (`internal/engine/ytdlp/resolve_media.go`). Preset format selection prefers direct HTTP/HTTPS (`[protocol^=http]`) before falling back to other protocols. Resolution applies the selected options to fresh cached probe info locally, avoiding a second source fetch after Add is clicked; it bypasses the cache (`ResolveOptions{BypassCache: true}`) during automatic stream retries. When a dual-stream format includes a manifest, resolution falls back to the best direct HTTP/HTTPS split pair first, then a muxed direct HTTP/HTTPS stream. When only non-DRM VOD HLS manifests are available, segments are downloaded exclusively through `aria2c` in bounded batches and concatenated with `ffmpeg` (`ConcatSegments`); DRM, live HLS, and DASH-only streams return explicit errors.
- **Stream handoff & retries:** `Aria2OptionsForStreamWithConfig` deduplicates sanitized headers, forwards `all-proxy` and `user-agent`, sets `continue=true`, and pins `auto-file-renaming=false` / `allow-overwrite=true` for temp `.fvideo`/`.faudio` merge parts and HLS segments. Retryable `aria2c` failures on `SourceMediaURL` jobs (403, 404, 410, 429, expired URLs, timeouts) trigger up to 3 bounded re-resolve retries with backoff (`2s`, `5s`, `10s`) bypassing the probe cache and updating dual-stream merge peer pointers.
- **Grouped downloads:** A yt-dlp playlist and each dual-stream video+audio download appear as one parent task with subtasks. Parent pause, resume, cancel, retry, delete, priority, and speed-limit actions apply to their child jobs. Multi-file torrents remain one native aria2 task with per-file subfile progress.
- **Post-download merge:** Dual-stream video+audio subtasks persist explicit merge metadata (`MergeRole`, `MergePeerID`, `MergeOutputExt`) in SQLite `metadata_json` (falling back to the legacy `" (audio)"` suffix heuristic on older records). They are handed to `aria2c` as separate `.fvideo`/`.faudio` files and merged on completion via `ytdlp.MergeStreams` into the selected `video_format` (`mp4`, `mkv`, or `webm`). It tries lossless `-c copy` first (with `-movflags +faststart` for `mp4`) and automatically falls back to container-compatible transcoding (`libx264`/`aac` for `mp4`, `libvpx-vp9`/`libopus` for `webm`) if remuxing fails. Source temp files are removed only after verifying the merged output exists and is non-empty.
- **Format probing:** Uses `--dump-single-json --no-warnings --no-playlist` with a 16 MiB stdout cap.

## Signals

- `SIGTERM`, `SIGHUP`, and `SIGINT` cancel the runtime context so `Manager.Shutdown(ctx)` pauses `yt-dlp` jobs, persists history, saves managed session state, and stops managed `aria2c`.
- In `serve` mode, signals gracefully shut down the HTTP server before calling `Manager.Shutdown`.

## HTTP + SSE API (`/api/v1`)

- **Binding & auth:** Default bind `127.0.0.1:7654`; `--port 0` picks an ephemeral port and prints the URL. Non-loopback binds require `--token` (constant-time SHA-256 Bearer auth on every route). Managed local daemons (`dlbits serve --managed`) auto-generate a 32-byte hex Bearer token, write `<data_dir>/daemon.json` (`0600`), rotate structured JSON logs in `<data_dir>/daemon.log` (`0600`, 5 MiB max, 1 backup), enable `/api/v1/shutdown`, and default `--idle-timeout` to `60s` (auto-exiting when 0 SSE clients and 0 active/probing/merging/retrying jobs remain). `dlbits daemon` supports `ensure`, `status`, `stop` (with PID signal fallback on shutdown timeout), `restart`, and `logs`. Local daemon clients re-read `daemon.json` on disconnect or transient `GET` failures to follow daemon restarts across ephemeral ports. External aria2c RPC secrets can be supplied via `DLBITS_RPC_SECRET` instead of `--rpc-secret`.
- **Headers & limits:** Responses set `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, and a strict `Content-Security-Policy` header. The embedded Web UI stores the Bearer token in `sessionStorage`. JSON request bodies are capped at 1 MiB and decoded strictly.
- **Hooks & non-loopback confinement:** Shell command hooks are disabled by default and require `--allow-shell-hooks` on loopback only (rejected with `403` on non-loopback binds). Hook executions are bounded by a concurrency cap (8); webhooks require `http`/`https`, disable redirects, and block link-local/metadata/unspecified IPs (`169.254.0.0/16`, `fe80::/10`, `0.0.0.0`, `::`). On non-loopback binds, `dir` in `POST /api/v1/downloads` and `PUT /api/v1/rules` must resolve within `download_dir` (symlink-safe), `media.cookies_file` is rejected, and `download_dir`/`yt_dlp_cookies_file` cannot be changed via `PUT /api/v1/config`.
- **Secret masking:** `GET /api/v1/config` and `snapshot.config` mask `external_rpc_secret` and return `external_rpc_secret_set`. `PUT /api/v1/config` preserves the stored secret when omitted or empty unless `clear_external_rpc_secret: true` is sent.
- **SSE stream (`GET /api/v1/events`):** Supports `Last-Event-ID` replay from `Manager`'s bounded event ring buffer (`internal/app/event_ring.go`), attaches monotonic `id: <seq>` fields, sends an initial `snapshot` when absent or outside the ring window, flushes live and replayed domain events (`job.added`, `job.updated`, `job.removed`, `job.log`, `stats.updated`, `health.updated`, `config.updated`) directly without snapshot diffing, and sends periodic keepalive comments.
- **Notification summary stream (`GET /api/v1/notifications/stream`):** Lightweight SSE stream emitting pre-formatted `APINotificationSummary` payloads (`active_count`, `total_speed_text`, `summary_title`, `summary_body`, `progress_percent`).
- **Structured logging:** `dlbits serve` configures stdlib `log/slog` (JSON handler for `--managed`, text handler for interactive mode).
- **Error responses:** JSON `{"error":"..."}` with status `400`, `401`, `403`, `404`, `405`, `413`, `415`, or `500`.

### Route Summary

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/health` | Status, version, API version, auth requirement, bound address, `has_active_jobs`, optional `pid`, `managed`, `uptime_seconds`, `active_merges` |
| `POST` | `/api/v1/health/refresh` | Re-probe engine availability |
| `POST` | `/api/v1/ytdlp/update` | Update `yt-dlp` via `yt-dlp -U` and return status message |
| `POST` | `/api/v1/shutdown` | Gracefully stop a managed local daemon (`--managed` only, Bearer-authenticated) |
| `GET` | `/api/v1/themes` | Canonical theme ordering and light/dark palettes |
| `POST` | `/api/v1/classify` | Classify single or batch input |
| `GET` | `/api/v1/snapshot` | Full state snapshot |
| `GET` | `/api/v1/events` | SSE stream (`snapshot`, `log`, delta events, keepalive) |
| `GET` | `/api/v1/notifications/stream` | Lightweight SSE stream of pre-formatted notification summaries |
| `GET` / `PUT` | `/api/v1/config` | Read or replace `core.Config` |
| `POST` | `/api/v1/downloads` | Add URL, magnet, file path, or batch input |
| `POST` | `/api/v1/probe` | Probe `yt-dlp` formats |
| `POST` | `/api/v1/probe-direct` | Probe direct HTTP/HTTPS, magnet, or `.torrent` metadata |
| `POST` | `/api/v1/probe-playlist` | Enumerate flat playlist entries for selective picking |
| `GET` / `PUT` | `/api/v1/rules` | Read or replace auto-routing rules |
| `GET` / `PUT` | `/api/v1/schedules` | Read or replace bandwidth schedules |
| `GET` / `PUT` | `/api/v1/hooks` | Read or replace lifecycle hooks |
| `POST` | `/api/v1/retry-all` | Retry all failed and canceled downloads |
| `POST` | `/api/v1/clear` | Clear finished downloads (`scope`: `completed`, `failed`, or `all`) |
| `POST` | `/api/v1/downloads/{id}/{action}` | `pause`, `resume`, `cancel`, `retry`, `delete`, `priority`, or `speed-limit` |

## Android Background Lifecycle

- `scripts/bootstrap/android/DownloadService.kt` and `MainActivity.kt` share `DownloadService.resolveRuntimePayload`.
- `DownloadService` and `DownloadSsePoller` subscribe to `/api/v1/notifications/stream` with the Bearer token from `daemon.json` for lightweight foreground notification updates (falling back to snapshot polling if unavailable), and restart `libdlbits.so serve --managed --host 127.0.0.1 --port 0 --idle-timeout 0` on repeated failures while `.active_job_ids` is non-empty, resuming saved jobs.
