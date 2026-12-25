# DlBits

A terminal file downloader written in Go. It wraps `aria2` and `yt-dlp` in a Bubble Tea interface, and includes an optional Flutter GUI that connects to the same `/api/v1` HTTP + SSE server.

## Contents

- [Features](#features)
- [Quick Install](#quick-install)
- [Prerequisites](#prerequisites)
- [Build & Install](#build--install)
- [CLI Flags](#cli-flags)
- [Keybindings](#keybindings)
- [HTTP + SSE API (`dlbits serve`)](#http--sse-api-dlbits-serve)
- [Configuration & Storage](#configuration--storage)
- [Flutter GUI (`app/`)](#flutter-gui-app)
- [Development & Verification](#development--verification)

## Features

**Downloads & Engines**
- HTTP, HTTPS, and FTP downloads with multi-connection splitting via `aria2c`.
- BitTorrent magnets, `.torrent` files, and Metalink files via `aria2c` (managed mode defaults to `--seed-time=0`, so downloads stop instead of seeding indefinitely).
- Media downloads via `yt-dlp`: single videos and playlists, quality presets (`Best`, `1080p`, `720p`, `Audio`), optional subtitles, cookies file support, and optional `aria2c` acceleration.
- Interactive `yt-dlp` Format Picker for single media URLs (`f` or `Ctrl+F` in the Add modal).
- Automatic filename suggestions from the URL and `yt-dlp` metadata, with an editable `File name` field for single media and aria2 HTTP downloads.
- Batch imports from `.txt` files or multi-line paste in the Add modal.

**Terminal UI**
- Frameless Bubble Tea layout with UTF-8 titles, Unicode glyphs, inline status tabs, an always-visible action row, and a bottom prompt.
- Startup welcome note with live checks for `aria2`, `yt-dlp`, and `ffmpeg`.
- Search filter (`/`), command palette (`m` or `:`), split-pane or stacked detail/log inspector, priority reordering, inline settings modal, live theme cycling, and a quit prompt when jobs are still running.
- Full mouse support: click, hover highlights, and scroll wheel.

**Architecture & API**
- Managed-first `aria2c` JSON-RPC daemon on loopback with a random per-session secret, or attach to an external `aria2c` RPC endpoint.
- XDG config, history, and session files written atomically, plus a safety guard that blocks deleting local files when connected to a non-loopback external daemon.
- `dlbits serve` / `dlb serve` exposes `/api/v1` (HTTP + SSE) over the same `app.Manager` the TUI uses, so both clients stay in sync.

## Quick Install

Install prebuilt `dlbits` and `dlb` binaries from GitHub Releases (no Go toolchain required):

**Linux / macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/Amarjyoti0Das/DlBits/main/scripts/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/Amarjyoti0Das/DlBits/main/scripts/install.ps1 | iex
```

Both installers verify SHA-256 checksums against `checksums.txt` and install to `~/.local/bin` by default.

| Environment Variable | Purpose |
| --- | --- |
| `DLBITS_INSTALL_DIR` | Override the destination directory (default `~/.local/bin`). |
| `DLBITS_VERSION` | Pin a specific release tag (for example `v0.1.0`). |

### Release Artifacts

Every `v*` tag publishes one GitHub Release with a single `checksums.txt` covering:

| Target | Artifacts |
| --- | --- |
| Go CLI | `dlbits_<version>_<os>_<arch>.tar.gz` or `.zip` |
| Linux GUI | `dlbits-gui_<version>_linux_{amd64,arm64}.AppImage` |
| Windows GUI | `dlbits-gui_<version>_windows_{amd64,arm64}-setup.exe` |
| Android GUI | `dlbits-gui_<version>_android.apk` |

Desktop GUI bundles already include `dlbits` and `dlb` under `bin/`, so you don't need to install the CLI separately. On Android, the APK can run the bundled daemon locally or connect to a remote `dlbits serve` URL (with an optional Bearer token).

## Prerequisites

- **Go 1.24+** (only when building from source; module targets Go `1.24.4`).
- **`aria2c`** (required for HTTP/FTP/BitTorrent/Metalink downloads and optional `yt-dlp` acceleration).
- **`yt-dlp`** (required for media URL downloads and format probing).
- **`ffmpeg`** (optional; recommended for stream merging and audio extraction).
- **`deno`** (optional; recommended JS runtime for YouTube extraction; `node`, `bun`, or `qjs` are also auto-detected).

A Go 1.24 devcontainer with `aria2`, `yt-dlp`, and `ffmpeg` preinstalled is available in `.devcontainer/`.

## Build & Install

Build `dlbits` and the `dlb` alias into `dist/tui/<GOOS>/<GOARCH>/`:

```bash
make
```

`make` runs the default `tui` target: `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=0.1.0"` into `dist/tui/<GOOS>/<GOARCH>/`. Use `make install` to install native `dlbits` and `dlb` into `$GOBIN` (or `$GOPATH/bin`).

- Override the version string with `make tui VERSION=0.1.0`.
- Override `GOOS` and `GOARCH` for cross-compilation (used by the release workflow).
- GUI apps are never built by `make`; see [Flutter GUI (`app/`)](#flutter-gui-app).

Run directly from source with optional URLs or files to enqueue on startup:

```bash
go run ./cmd/dlbits [URL_OR_FILE...]
go run ./cmd/dlb [URL_OR_FILE...]
```

## CLI Flags

CLI overrides apply in memory only and do not rewrite saved configuration files.

| Flag | Scope | Description |
| --- | --- | --- |
| `--dir <path>` | All | Override the download directory for the current session. |
| `--config <path>` | All | Override the `config.json` file path. |
| `--rpc-url <url>` | All | Connect to an external `aria2c` JSON-RPC endpoint instead of spawning a managed daemon. |
| `--rpc-secret <secret>` | All | RPC secret for the external `aria2c` daemon. |
| `--version` | All | Print `<program> <version>` (`dlbits` or `dlb`) and exit without creating config or data dirs. |
| `--help` | All | Print CLI usage and exit with status `0`. |
| `--host <host>` | `serve` | Bind host (default `127.0.0.1`). |
| `--port <port>` | `serve` | Bind port (default `7654`; `0` picks a free port and prints the bound URL). |
| `--token <token>` | `serve` | Bearer token required by `/api/v1` (mandatory for non-loopback `--host`). |

## Keybindings

### Navigation & Views

| Key | Action |
| --- | --- |
| `j` / `k` or `Up` / `Down` | Move selection |
| `g` / `G` or `Home` / `End` | Jump to top / bottom |
| `1` - `5` | Switch tab (`All Tasks`, `Running`, `Pending`, `Completed`, `Failed`; paused jobs stay in `Pending` with a `paused: N` hint) |
| `h` / `l` or `Left` / `Right` | Cycle tabs previous / next |
| `o` / `O` | Cycle sort column (`Added`, `Title`, `Progress`, `Speed`, `Size`) / reverse sort order |
| `Space` | Collapse or expand subfiles of the selected multi-file download |
| `i` or `Enter` | Toggle detail / log inspector (right sidebar on wide terminals, bottom pane on narrow ones) |
| `[` / `]` or `PgUp` / `PgDn` | Scroll inspector log tail (or page-scroll the table when the inspector is closed) |

### Adding & Searching

| Key | Action |
| --- | --- |
| `/` | Open search filter (`Enter` keeps filter, `Esc` clears) |
| `Esc` | Clear active search filter in normal mode |
| `u` | Focus bottom URL prompt (`Enter` adds raw input or opens Add modal for a single URL, `Ctrl+V` pastes, `Ctrl+U` clears, `Esc` unfocuses) |
| `v` or `Ctrl+V` | Focus URL prompt and paste URL or batch lines from clipboard |
| `a` | Open Add Download modal (`Tab`/`Shift+Tab` moves fields including `File name`, `Ctrl+V` pastes, `Left`/`Right`/`Space` cycles options, `f`/`Ctrl+F` fetches formats, `Enter`/`Ctrl+S` adds, `Ctrl+U` clears batch paste, `Esc` closes) |

### Download Actions

| Key | Action |
| --- | --- |
| `p` | Pause or resume selected download |
| `c` | Cancel selected download |
| `r` | Retry selected failed or canceled download |
| `R` | Retry all failed and canceled downloads |
| `x` | Open delete confirmation modal (`1` list only, `2` list and files when permitted, `Esc`/`n` cancel) |
| `X` | Open clear finished modal (`1` completed, `2` failed/canceled, `3` all finished, list only) |
| `K` / `J` | Move queued download priority up / down |

### Palette, Settings & App

| Key | Action |
| --- | --- |
| `m` or `:` | Open command palette (`Up`/`Down` moves, `Enter` runs, `Esc` closes; `Ctrl+P` also works inside URL prompt) |
| `s` | Open Settings modal (`General`, `yt-dlp`, `Advanced`; `Tab`/`Shift+Tab` or click moves fields, `PgUp`/`PgDn` pages, `g`/`G` jumps to ends, `Left`/`Right`/`Space` toggles, `Enter`/`Ctrl+S` saves, `Esc` cancels) |
| `t` | Cycle color theme (`auto`, `tokyo`, `catppuccin`, `nord`, `gruvbox`, `dracula`, `rosepine`, `kanagawa`, `everforest`, `solarized`, `mono`; persisted automatically) |
| `?` | Toggle help modal |
| `q` or `Ctrl+C` | Quit (prompts for confirmation when active jobs exist) |

### Mouse Support

Hover highlights are shown on all clickable controls:
- **Prompt & search:** Click the bottom URL prompt to enter a link, `+ Add` to enqueue it, or the search bar when open.
- **Tabs & actions:** Click `All Tasks`, `Running`, `Pending`, `Completed`, or `Failed` tabs; click `[R Retry Failed]` or `[X Clear]` when shown; click the action row below the tabs or inside the inspector (`[p Pause]`/`[p Resume]`, `[c Cancel]`, `[r Retry]`, `[x Delete]`).
- **Rows & settings:** Click a row to select it (click again to toggle the inspector), or click any field row in Settings to focus it.
- **Scrolling:** Use the scroll wheel in the download table, inspector log tail, Add modal, Settings modal, and Format Picker.

## HTTP + SSE API (`dlbits serve`)

Run the same download manager behind a versioned JSON and SSE API:

```bash
dlbits serve --port 7654
dlbits serve --host 0.0.0.0 --port 7654 --token your-secret-token
```

By default, `serve` binds to `127.0.0.1:7654` and prints the listening URL to stdout. Non-loopback hosts require `--token`; once set, every `/api/v1` request (including SSE) needs `Authorization: Bearer <token>`.

#### Server & Metadata

| Method & Path | Description |
| --- | --- |
| `GET /api/v1/health` | Status, program, version, API version, auth requirement, and bound address. |
| `POST /api/v1/health/refresh` | Re-probe engine availability and return an updated snapshot. |
| `GET /api/v1/themes` | Canonical theme ordering and light/dark palettes from `internal/core/themes.json`. |
| `POST /api/v1/classify` | Classify a single URL, magnet, file path, or batch lines (`{"input","engine"}`). |
| `GET /api/v1/snapshot` | Full state: downloads (`can_delete_files`, `is_merging`, `merge_progress`, `subfiles`), stats, engine health, and config. |
| `GET /api/v1/events` | SSE stream: `snapshot` events on state changes, `log` events for incremental log updates, and keepalive comments. |
| `GET /api/v1/config` | Current config as JSON (`external_rpc_secret` is masked). |
| `PUT /api/v1/config` | Validate, persist, and apply a full `core.Config` JSON object. |

#### Downloads & Probing

| Method & Path | Description |
| --- | --- |
| `POST /api/v1/downloads` | Add a URL, magnet, file path, or batch input (`{"input","dir","engine","media"}`); partial failures return `downloads` plus `error`. |
| `POST /api/v1/probe` | Probe media formats for a `yt-dlp` URL (`{"url"}`). |
| `POST /api/v1/probe-direct` | Probe filename and size for a direct HTTP/HTTPS URL, magnet, or local `.torrent` path (`{"url"}`). |
| `POST /api/v1/downloads/{id}/pause` | Pause a download. |
| `POST /api/v1/downloads/{id}/resume` | Resume a paused download. |
| `POST /api/v1/downloads/{id}/cancel` | Cancel a download. |
| `POST /api/v1/downloads/{id}/retry` | Retry a failed or canceled download. |
| `POST /api/v1/downloads/{id}/delete` | Remove a download, optionally deleting files (`{"delete_files":true}`). Returns `403` when the external RPC guard applies. |
| `POST /api/v1/downloads/{id}/priority` | Move queued priority (`{"delta":-1}` or `{"delta":1}`). |
| `POST /api/v1/clear` | Clear finished downloads (`{"scope":"completed"\|"failed"\|"all"}`). |
| `POST /api/v1/retry-all` | Retry all failed and canceled downloads. |

### Example Requests

```bash
curl -fsS http://127.0.0.1:7654/api/v1/health

curl -fsS -X POST http://127.0.0.1:7654/api/v1/downloads \
  -H 'Content-Type: application/json' \
  -d '{"input":"https://example.com/file.bin","engine":"auto"}'

curl -N -H 'Authorization: Bearer your-secret-token' http://0.0.0.0:7654/api/v1/events
```

### Error Responses

Errors return `{"error":"..."}`:

| Status | Meaning |
| --- | --- |
| `400` | Invalid input or action failure. |
| `401` | Missing or invalid Bearer token. |
| `403` | Forbidden host, cross-origin request, non-loopback local torrent/metalink path, or disallowed file deletion (external RPC guard). |
| `404` | Unknown path or download ID. |
| `405` | Unsupported HTTP method. |
| `413` | Request body exceeds the 1 MiB limit. |
| `415` | Missing or non-`application/json` `Content-Type` header on JSON request. |
| `500` | SSE streaming unsupported or initial snapshot encoding failed (once started, encoding/transport errors terminate the stream). |

## Configuration & Storage

**DlBits** follows XDG base directories:

| Item | Path |
| --- | --- |
| Config | `$XDG_CONFIG_HOME/dlbits/config.json` (fallback `~/.config/dlbits/config.json`) |
| History | `$XDG_DATA_HOME/dlbits/history.json` (fallback `~/.local/share/dlbits/history.json`) |
| Managed aria2 session | `$XDG_DATA_HOME/dlbits/aria2.session` (fallback `~/.local/share/dlbits/aria2.session`) |
| Default downloads | `~/Downloads` |

The `theme` field in `config.json` accepts `auto` (default, native terminal colors), `tokyo`, `catppuccin`, `nord`, `gruvbox`, `dracula`, `rosepine`, `kanagawa`, `everforest`, `solarized`, or `mono`. Press `t` to cycle and save live, or pick one in Settings (`s`).

### External `aria2c` RPC Behavior

When attached via `--rpc-url`:
- Global aria2 options are read-only in Settings, with the connected RPC endpoint shown in a session banner.
- Changing the external RPC URL or secret is rejected while attached to that daemon.
- Jobs discovered on the external daemon that were not submitted by this session are excluded from `history.json`.
- Deleting downloaded files from disk is disabled when the external RPC URL is non-loopback.

## Flutter GUI (`app/`)

The cross-platform Flutter GUI lives in `app/lib`, `app/test`, and `app/pubspec.yaml` with application ID `dev.amarjyoti.dlbits` (`--org=dev.amarjyoti --project-name=dlbits`). Native platform projects are generated by Flutter and are not checked in.

### How It Connects

All downloads, stats, engine health, settings, format probing, logs, and actions use the `/api/v1` HTTP + SSE server (`dlbits serve`) in `internal/server`:

- **Desktop (Linux, Windows):** Starts `dlbits serve --host 127.0.0.1 --port 0` automatically and connects to the printed loopback URL. Make sure `dlbits` (for example `~/.local/bin`) is on `PATH`.
- **Android:** Runs the bundled `libdlbits.so` daemon locally, or connects to a remote `dlbits serve` URL with an optional Bearer token (`--token`).
- **Remote desktop:** You can also point the desktop app at a remote server from the connection screen.

### Local Setup & Builds

On Linux x86_64, install GUI build dependencies on demand with `make setup` (`scripts/app_setup.sh`, default `PLATFORM=all`; accepts `android` or `linux`). It installs only missing packages using versions pinned in [`deps.json`](deps.json):
- Flutter (`toolchains.flutter` on `toolchains.flutter_channel`) in `/opt/flutter`
- Android command-line tools, accepted licenses, `platform-tools`, `toolchains.android_platform`, and `toolchains.android_build_tools` in `/opt/android-sdk` (for `android`/`all`)
- Linux desktop build libraries (for `linux`/`all`)
- `ANDROID_HOME` and `PATH` entries appended to `~/.bashrc`, followed by `flutter doctor`

Because `/opt/flutter` and `/opt/android-sdk` live outside the workspace, the devcontainer stays small; re-run `make setup` after rebuilding it.

Bootstrap missing native platform projects with `make bootstrap` (`scripts/app_bootstrap.sh`), which enables desktop feature flags for `flutter create`, generates native projects in a temp directory using `--org=dev.amarjyoti --project-name=dlbits`, and copies only missing platform directories into `app/` without touching checked-in Dart sources.

```bash
make setup PLATFORM=all
source ~/.bashrc
make bootstrap
make check
make gui PLATFORM=linux ARCH=amd64
```

`make check` runs `flutter pub get`, `flutter analyze`, and `flutter test`. `make gui` always requires both `PLATFORM` and `ARCH`, bootstraps missing native projects on demand, and builds a release app locally. Override `BUILD_NAME` (default from `deps.json`, currently `0.1.0`) and `BUILD_NUMBER` (default from `deps.json`, currently `1`) for Flutter version metadata.

| Platform | Allowed `ARCH` | Notes |
| --- | --- | --- |
| `linux`, `windows` | `amd64`, `arm64` | Must match host OS and architecture. |
| `android` | `arm64`, `amd64` | Works on Linux x86_64 with Android SDK. |

### Release Builds

GUI builds are never part of `make`, `make tui`, `make verify`, or `./scripts/verify.sh`. On `v*` tags, GitHub Actions runs `make check` and `make gui`, then packages and checksums:
- `dlbits-gui_<version>_linux_{amd64,arm64}.AppImage`
- `dlbits-gui_<version>_windows_{amd64,arm64}-setup.exe`
- `dlbits-gui_<version>_android.apk`

## Development & Verification

Run formatting, static analysis, hygiene checks, race-enabled tests, and builds:

```bash
gofmt -w . && ./scripts/verify.sh
```

`cmd/hygiene` checks Dart, Markdown, and other tracked text files under `app/` while skipping ignored tooling artifacts and generated platform projects listed in [.gitignore](.gitignore).

See [AGENTS.md](AGENTS.md) and [.agents/GUIDE.md](.agents/GUIDE.md) for engineering invariants, task routing, topic guides, and contributor skills.
