# DlBits Runtime Contracts

Runtime behavior for the daemon, `aria2c`, `builtin`, `yt-dlp`, `/api/v1` HTTP + Delta SSE, signals, and Android background lifecycle.

## Daemon Lifecycle

- **Single instance:** Guarded by OS advisory lock (`daemon.lock` via `syscall.Flock` / `LockFileEx`).
- **Discovery & auto-spawn:** CLI and TUI check `daemon.json` + `GET /api/v1/health`; if absent, spawn `dlbits daemon run` detached and wait for readiness.
- **Idle auto-exit:** Shuts down cleanly after `general.idle_exit_seconds` with zero active/queued/probing jobs and zero SSE clients (`0` disables).

## Download Engines

| Engine | Lifecycle & Scope | Key Behavior |
| --- | --- | --- |
| **`aria2`** | Managed (lazy-started on first submit) or external (`--rpc-url` / `aria2.external_rpc_url`). | WebSocket JSON-RPC (`coder/websocket`) with HTTP fallback, active-only `system.multicall` polling (zero idle polling), graceful 2s shutdown. External jobs skip local file deletion for non-loopback endpoints. |
| **`builtin`** | First-class in-process `core.EngineBuiltin` engine. | Segmented parallel HTTP byte ranges (`Accept-Ranges: bytes`), atomic `.part` staging, persisted `ResumeMeta` in SQLite, shared non-double-charging `BandwidthLimiter`. |
| **`ytdlp`** | Native single-process subprocess execution. | `--newline`, `--no-colors`, `--no-quiet`, `--progress`, `--continue`, `--concurrent-fragments 4`, structured `DLBITS|`, `DLBITS_FILE|`, and `DLBITS_PP|` templates. Delegates muxing, containers, subtitles, and metadata to `yt-dlp`. |

### Process Groups & Signals
- Subprocesses run in isolated process groups (Unix `Setpgid: true`; Windows Job Object + `CREATE_NEW_PROCESS_GROUP`).
- Pause sends `SIGINT` (Unix) / `CTRL_BREAK_EVENT` (Windows). Cancel sends `SIGTERM` / `taskkill /T /F`.
- Daemon handles `SIGTERM`, `SIGHUP`, and `SIGINT` by gracefully shutting down HTTP listeners, flushing dirty jobs to SQLite, and stopping managed engines.

## HTTP + Delta SSE API (`/api/v1`)

- **Transport & auth:** Listens on Unix domain socket (`0600`, trusted by filesystem permissions) and/or TCP with a per-launch random 32-byte hex Bearer token (constant-time SHA-256 check). Optional TLS via `--tls-cert`/`--tls-key` or `--tls-self-signed`.
- **Headers & limits:** `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, 1 MiB JSON request cap, forward-compatible JSON decoding, configurable CORS (`server.cors_origins`), and per-IP rate limiting on `/probe/*` and auth failures.
- **Per-peer loopback check:** Local batch/torrent/metalink paths are checked against peer remote IP (`net.SplitHostPort(r.RemoteAddr)`).
- **Delta SSE (`GET /api/v1/events`):** Single O(1) broadcast hub marshals each `DeltaEvent` once, buffers recent events for `Last-Event-ID` replay, falls back to a full `snapshot` if the replay gap is exceeded, and sends periodic keepalive comments.

### Route Summary

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/health` | Status, program, version, API version, auth requirement, bound addr |
| `POST` | `/api/v1/health/refresh` | Re-probe `yt-dlp` and `ffmpeg` availability |
| `GET` | `/api/v1/themes` | Canonical theme ordering and light/dark palettes |
| `POST` | `/api/v1/classify` | Unified classification for URL, magnet, torrent, metalink, or `.txt` batch |
| `GET` / `PATCH` | `/api/v1/config` | Read masked config or apply partial `ConfigPatch` |
| `GET` / `POST` | `/api/v1/jobs` | List snapshot or enqueue downloads (`201` / `207` on partial failure) |
| `GET` / `DELETE` | `/api/v1/jobs/{id}` | Fetch job or delete (`?delete_files=true\|false`) |
| `POST` | `/api/v1/jobs/{id}/{action}` | `pause`, `resume`, `cancel`, `retry`, or `priority` |
| `GET` | `/api/v1/jobs/{id}/logs` | Fetch buffered `LogEntry` items (`?since_seq=N`) |
| `POST` | `/api/v1/jobs/retry-all` | Retry all failed and canceled jobs |
| `POST` | `/api/v1/jobs/clear` | Clear finished jobs (`completed`, `failed`, or `all`) |
| `POST` | `/api/v1/probe/media` | Probe `yt-dlp` formats |
| `POST` | `/api/v1/probe/direct` | Probe direct HTTP/magnet/torrent metadata |
| `POST` | `/api/v1/capture` | Browser-extension / bookmarklet enqueue endpoint |
| `GET` | `/api/v1/events` | Delta SSE stream with `Last-Event-ID` replay |
| `POST` | `/api/v1/daemon/shutdown` | Gracefully shut down daemon |

## Android Background Lifecycle

- `DownloadService.kt` is the single owner of `libdlbits.so`, tool initialization (`ToolInstaller.kt`), per-launch Bearer token, SSE monitoring, and `MediaStore.Downloads` export (`StorageExporter.kt`).
- Uses bound service mode while idle and promotes to `FOREGROUND_SERVICE_TYPE_DATA_SYNC` only while active/queued jobs > 0, demoting on idle to respect Android 15+/16's 6h/24h quota.
