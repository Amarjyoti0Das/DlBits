# DlBits

A daemon-first download manager written in Go with a Cobra CLI, Charm v2 terminal UI, and optional Flutter GUI. It unifies `aria2c`, a built-in segmented HTTP/HTTPS downloader, and native single-process `yt-dlp` behind one single-instance daemon speaking `/api/v1` HTTP/JSON + Delta SSE.

## Features

**Architecture & Runtime**
- Single-instance daemon (`dlbits daemon`) guarded by an OS advisory lock (`daemon.lock`), auto-spawned on demand by the CLI and TUI, with idle auto-exit.
- Equal clients speaking `/api/v1` + Delta SSE (`Last-Event-ID` replay) over Unix socket (`0600`), loopback TCP, or TLS with per-launch Bearer auth.
- Immutable ULID `JobID` per download, pure-Go SQLite WAL persistence (`dlbits.db`) with corrupt-DB quarantine backups, and atomic versioned `config.toml`.
- True global concurrency cap across all engines, `OwnsDir`-guarded file deletion, desktop notifications, and optional post-download hooks.
- Single `dlbits` binary (`dlb` symlink on Unix, copy on Windows, resolved via `os.Args[0]`).

**Download Engines**
- **`aria2`:** Managed loopback `aria2c` (lazy-started) or external `--rpc-url` over WebSocket JSON-RPC with HTTP fallback and active-only `system.multicall` polling. Supports HTTP/FTP, magnets, `.torrent`, and Metalink.
- **`builtin`:** First-class segmented parallel HTTP/HTTPS downloader with `.part` staging, persisted `ResumeMeta`, and a shared token-bucket rate limiter.
- **`ytdlp`:** Single-process native `yt-dlp` for single videos, playlists, audio extraction, subtitles, cookies, and format probing (delegating muxing/containers/metadata directly to `yt-dlp`).

**Clients**
- **CLI:** `add`, `ls`, `status`, `pause`, `resume`, `cancel`, `rm`, `logs`, `config`, `daemon`, and `tui` with `--json`, `--connect`, `--token`, and `--insecure`.
- **TUI:** Componentized Charm v2 interface (`HitMap` mouse hit-testing, memoized filtering/sorting, stacked modals, live Delta SSE updates, theme cycling).
- **Flutter GUI (`app/`):** Riverpod 3 state, unified adaptive `DashboardShell` across desktop/tablet/mobile, persisted UI prefs, native file/folder pickers, desktop context menus, and single-owner Android Kotlin runtime (`MediaStore.Downloads` export + API 35/36 FGS compliance).

## Quick Install (TUI)

**Linux / macOS:**

```sh
curl -fsSL https://raw.githubusercontent.com/Amarjyoti0Das/DlBits/main/scripts/install.sh | sh
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/Amarjyoti0Das/DlBits/main/scripts/install.ps1 | iex
```

| Environment Variable | Purpose |
| --- | --- |
| `DLBITS_INSTALL_DIR` | Override the destination directory (default `~/.local/bin`). |
| `DLBITS_VERSION` | Pin a specific release tag (for example `v1.0.0`). |

### Release Artifacts

Every `v*` tag publishes one GitHub Release with `checksums.txt` and SLSA build provenance attestations:

| Target | Artifacts |
| --- | --- |
| TUI | `dlbits-tui_<version>_linux_amd64.tar.gz`, `dlbits-tui_<version>_darwin_arm64.tar.gz`, `dlbits-tui_<version>_windows_amd64.zip` |
| Linux GUI | `dlbits-gui_<version>_linux_amd64.AppImage` |
| Windows GUI | `dlbits-gui_<version>_windows_amd64-setup.exe` |
| Android GUI | `dlbits-gui_<version>_android.apk` |

## Prerequisites

- **Go 1.26.0+** (for building from source).
- **`aria2c`**, **`yt-dlp`**, **`ffmpeg`** (optional; `builtin` HTTP works without external binaries).
- **Flutter 3.50.4 / Dart 3.14.4** (only for building/testing `app/`).

## Build & Install

```bash
make              # Build dlbits + dlb alias into dist/tui/<GOOS>/<GOARCH>/
make tui-all      # Cross-compile release TUI targets (linux/amd64, darwin/arm64, windows/amd64)
make install      # Install dlbits + dlb symlink into $GOPATH/bin
make gui PLATFORM=linux ARCH=amd64
```

## CLI Usage

```bash
dlbits                                   # Auto-spawn/attach daemon and open TUI
dlbits add <url|magnet|file>...          # Enqueue downloads (--dir, --engine, --preset, --json)
dlbits ls [--status ...] [--json]        # List downloads
dlbits status <id> [--json]              # Inspect a job
dlbits pause|resume|cancel|retry <id>    # Control a job
dlbits rm <id> [--delete-files]          # Remove a job
dlbits logs <id>                         # Print buffered log lines
dlbits config path|get                   # Inspect config paths or active settings
dlbits daemon start|run|stop|status|serve
```

Global flags: `--config <path>`, `--connect <url>`, `--token <token>`, `--insecure`, `--json`.

For remote API serving:

```bash
dlbits daemon serve --host 0.0.0.0 --port 7654 --token your-secret-token --tls-self-signed
```

## Keybindings (TUI)

| Key | Action |
| --- | --- |
| `j` / `k` or `Up` / `Down` | Move selection |
| `1` - `5` | Switch tab (`All`, `Running`, `Pending`, `Completed`, `Failed`) |
| `o` / `O` | Cycle sort column / reverse sort direction |
| `a` | Open Add Download modal |
| `p` | Pause or resume selected download |
| `c` | Cancel selected download |
| `r` | Retry selected failed/canceled download |
| `x` | Remove selected download (list only) |
| `i` / `Enter` | Toggle inspector and log tail |
| `t` | Cycle color theme (persisted live) |
| `?` | Toggle help modal |
| `q` | Quit TUI (active jobs keep running in background daemon) |

## HTTP + Delta SSE API (`/api/v1`)

Defined in [api/openapi.yaml](api/openapi.yaml) and generated via `go run ./cmd/genapi`:

| Method & Path | Description |
| --- | --- |
| `GET /api/v1/health` | Status, version, API version, auth requirement, bound address |
| `POST /api/v1/health/refresh` | Re-probe `yt-dlp` and `ffmpeg` availability |
| `GET /api/v1/themes` | Canonical theme ordering and light/dark palettes |
| `POST /api/v1/classify` | Classify single URL, magnet, torrent, metalink, or `.txt` batch |
| `GET` / `PATCH /api/v1/config` | Read masked config or apply partial `ConfigPatch` |
| `GET` / `POST /api/v1/jobs` | List snapshot or enqueue downloads |
| `GET` / `DELETE /api/v1/jobs/{id}` | Fetch or delete job (`?delete_files=true\|false`) |
| `POST /api/v1/jobs/{id}/{action}` | `pause`, `resume`, `cancel`, `retry`, or `priority` |
| `GET /api/v1/jobs/{id}/logs` | Fetch buffered logs (`?since_seq=N`) |
| `POST /api/v1/jobs/retry-all` | Retry all failed and canceled jobs |
| `POST /api/v1/jobs/clear` | Clear finished jobs (`completed`, `failed`, or `all`) |
| `POST /api/v1/probe/media` | Probe `yt-dlp` formats |
| `POST /api/v1/probe/direct` | Probe HTTP, magnet, or `.torrent` metadata |
| `POST /api/v1/capture` | Browser-extension / bookmarklet enqueue endpoint |
| `GET /api/v1/events` | Delta SSE stream with `Last-Event-ID` replay |
| `POST /api/v1/daemon/shutdown` | Gracefully shut down the daemon |

## Configuration & Storage

| Item | Path |
| --- | --- |
| Config | `$XDG_CONFIG_HOME/dlbits/config.toml` (fallback `~/.config/dlbits/config.toml`) |
| Database | `$XDG_DATA_HOME/dlbits/dlbits.db` (pure-Go SQLite WAL) |
| Managed aria2 session | `$XDG_DATA_HOME/dlbits/aria2.session` |
| Daemon runtime files | `$XDG_RUNTIME_DIR/dlbits/daemon.{lock,sock,json}` |
| Default downloads | `~/Downloads` |

## Development & Verification

```bash
go run ./cmd/genapi         # Regenerate Go/Dart API bindings and theme asset
gofmt -w . && ./scripts/verify.sh
```

`./scripts/verify.sh` checks `gofmt`, `genapi --check`, `golangci-lint`, `go test -race ./...`, temp-dir `go build ./...`, `flutter analyze`, and `flutter test` without mutating `$GOPATH/bin`.

See [AGENTS.md](AGENTS.md) and [.agents/GUIDE.md](.agents/GUIDE.md) for architecture invariants, routing guides, and skills.
