# DlBits

DlBits is a download manager written in Go that lives in your terminal and stays out of your way. It uses `aria2c` as its download engine, with `yt-dlp` handling media format probing and stream URL resolution (plus `ffmpeg` for merging dual video+audio streams), wrapped inside a clean Bubble Tea interface. Behind the scenes, everything runs through one shared local daemon over `/api/v1`, so the terminal UI, embedded Web UI, Flutter desktop/Android app, and browser extension all see the same downloads in real time.

## Contents

- [Features](#features)
- [Quick Install](#quick-install)
- [Prerequisites](#prerequisites)
- [Build & Install](#build--install)
- [CLI Flags](#cli-flags)
- [Keybindings](#keybindings)
- [HTTP + SSE API (`dlbits serve`)](#http--sse-api-dlbits-serve)
- [Configuration & Storage](#configuration--storage)
- [Flutter GUI (`flutter/`)](#flutter-gui-flutter)
- [Browser Extension (`browser/`)](#browser-extension-browser)
- [Development & Verification](#development--verification)
- [License](#license)

## Features

**Downloads & Engines**
- Multi-connection HTTP, HTTPS, and FTP downloads powered by `aria2c`.
- BitTorrent magnets, `.torrent` files, and Metalinks via `aria2c`. In managed mode, `--seed-time=0` is enabled by default so finished torrents stop right away instead of seeding forever.
- Video and audio downloads resolved via `yt-dlp` (direct HTTP/HTTPS stream URLs, headers, and metadata) and downloaded through `aria2c`, with quality presets (`Best`, `1080p`, `720p`, `Audio`), optional subtitles, cookie files, and `ffmpeg` merging for dual video+audio streams. Manifest-only protocols (HLS/DASH) return an explicit error when no direct HTTP/HTTPS stream is available.
- yt-dlp playlists and split video+audio downloads appear as one task with subtasks. Parent actions apply to every child job; multi-file torrents remain one aria2 task with per-file progress.
- Interactive format picker (`f` or `Ctrl+F` in the Add modal) so you can inspect and choose exact `yt-dlp` streams before downloading.
- Smart filename suggestions pulled from URLs and `yt-dlp` metadata, plus an editable `File name` field for single media and aria2 HTTP jobs.
- Batch imports from `.txt` files or multi-line clipboard pastes.

**Terminal UI**
- Clean, frameless Bubble Tea layout with status tabs, a visible action bar, and a bottom URL prompt.
- Quick startup checks letting you know whether `aria2c`, `yt-dlp`, and `ffmpeg` are ready. On first launch, `yt-dlp` updates automatically in the background (when self-updatable); later launches check for newer releases and offer an unobtrusive, dismissible update prompt across the TUI, Web UI, and desktop/Android apps.
- Search filtering (`/` / `Ctrl+F`), command palette (`Ctrl+K`), split or stacked detail/log inspector, queue priority controls, inline settings (`,` / `Ctrl+,`), live theme switching (`t`), and a quit confirmation if downloads are still active.
- Full mouse support with hover highlights, row clicks, button clicks, and scroll wheel navigation.

**One Shared Daemon**
- Managed-first `aria2c` JSON-RPC on loopback with a fresh random secret each session, or connect to your own external `aria2c` instance with `--rpc-url`.
- Local config, SQLite history (`dlbits.db`), and session files saved atomically in XDG directories.
- Built-in safety check that disables local file deletion when attached to a remote `aria2c` daemon.
- Run `dlbits daemon <ensure|status|stop>` directly, let `dlbits serve --managed` coordinate the TUI, embedded Web UI (at `/`), desktop app, Android app, and browser extension, or point the TUI at a remote server with `--server` and `--token`.

## Quick Install

Grab the prebuilt `dlbits` binary (along with the `dlb` shorthand alias) from GitHub Releases without needing Go installed:

**Linux / macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/Amarjyoti0Das/DlBits/main/scripts/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/Amarjyoti0Das/DlBits/main/scripts/install.ps1 | iex
```

Both scripts verify the download against `checksums.txt` using SHA-256 and place the binaries in `~/.local/bin` by default.

| Environment Variable | Purpose |
| --- | --- |
| `DLBITS_INSTALL_DIR` | Choose a different install directory (default `~/.local/bin`). |
| `DLBITS_VERSION` | Pin a specific release tag, like `v0.1.0`. |

### Release Artifacts

Each `v*` tag ships a single GitHub Release with one `checksums.txt` covering:

| Target | Artifacts |
| --- | --- |
| Go TUI | `dlbits-tui_<version>_<os>_<arch>.tar.gz` or `.zip` |
| Linux GUI | `dlbits-gui_<version>_linux_amd64.AppImage` |
| Windows GUI | `dlbits-gui_<version>_windows_amd64-setup.exe` |
| Android GUI | `dlbits-gui_<version>_android.apk` |

Desktop GUI packages already bundle `dlbits` and `dlb` under `bin/`, so you do not have to install the CLI separately. On Android, the app can run its bundled daemon right on the device or connect to a remote `dlbits serve` URL with an optional Bearer token.

## Prerequisites

- **Go 1.26+** if you are building from source (`go.mod` targets `1.26.0`).
- **`aria2c`** for multi-connection HTTP/FTP, BitTorrent, Metalink, and optional `yt-dlp` acceleration.
- **`yt-dlp`** for media URLs and format probing.
- **`ffmpeg`** (optional, recommended for merging audio/video streams and extracting audio).
- **`quickjs`** (optional, recommended JS runtime for YouTube extraction; `node`, `bun`, and `deno` are auto-detected too).

If you use the included `.devcontainer/`, it runs `./scripts/app_setup.sh base` to set up Go and the core runtime tools (`make`, `gcc`, `jq`, `aria2`, `yt-dlp`, `ffmpeg`, `quickjs`), wiring paths through `/etc/profile.d/dlbits-dev.sh` and `/usr/local/bin`. Debian's packaged `yt-dlp` often falls behind site changes, so for reliable media downloads you will usually want a newer standalone `yt-dlp` earlier on `PATH` alongside a JS runtime like `quickjs`.

## Build & Install

To compile `dlbits` and the `dlb` alias into `bin/tui/<GOOS>/<GOARCH>/`:

```bash
make
```

By default, `make` runs the `tui` target with `CGO_ENABLED=0` and stripped symbols (`-s -w`). Run `make install` to drop both binaries into `$INSTALL_DIR`, `$GOBIN`, or `~/.local/bin` (`$GOPATH/bin` on Windows), and `make uninstall` to remove them. `make help` lists everything else.

- Pass `VERSION=0.1.0` to override the embedded version string.
- Set `GOOS` and `GOARCH` to cross-compile for another platform.
- Plain `make` only builds the CLI/TUI; see [Flutter GUI (`flutter/`)](#flutter-gui-flutter) for desktop and Android builds.

If you just want to run from source (optionally queuing URLs or files right away):

```bash
go run ./entry/dlbits [URL_OR_FILE...]
```

## CLI Flags

Flags only override settings for the current run and never rewrite your saved `config.json`.

| Flag | Scope | Description |
| --- | --- | --- |
| `--dir <path>` | All | Use a different download directory for this session. |
| `--config <path>` | All | Load a custom `config.json` path. |
| `--rpc-url <url>` | All | Attach to an existing external `aria2c` JSON-RPC endpoint instead of starting a managed one. |
| `--rpc-secret <secret>` | All | Secret for that external `aria2c` daemon (you can also set `DLBITS_RPC_SECRET`). |
| `--version` | All | Print `<program> <version>` and exit without touching config or data directories. |
| `--help` | All | Show usage information and exit. |
| `--host <host>` | `serve` | Host address to bind (default `127.0.0.1`). |
| `--port <port>` | `serve` | Port to bind (default `7654`; `0` picks a free port and prints the URL). |
| `--token <token>` | `serve`, TUI | Bearer token for `/api/v1` (required when binding to a non-loopback host or attaching to a protected `--server`). |
| `--server <url>` | TUI | Connect the TUI to an already running `dlbits serve` instance. |
| `--managed` | `serve` | Run as the shared local daemon (auto-generates a Bearer token, writes `daemon.json`, enables `/api/v1/shutdown`, and defaults `--idle-timeout` to `60s`). |
| `--idle-timeout <dur>` | `serve` | Exit automatically when no SSE clients and no active/queued jobs remain (`0` disables). |
| `--allow-shell-hooks` | `serve` | Allow lifecycle hooks to run shell commands (loopback only; off by default). |

### Headless CLI Subcommands

For scripting and non-TTY usage against the shared daemon (or a remote server with `--server` and `--token`), every subcommand supports `--json`:

```sh
dlbits add [--dir <path>] [--engine auto|aria2|ytdlp] [--json] <url-or-file...>
dlbits list [--status <status>] [--q <query>] [--json]
dlbits pause <id> [--json]
dlbits resume <id> [--json]
dlbits cancel <id> [--json]
dlbits retry <id> [--json]
dlbits remove <id> [--delete-files] [--json]
```

`ls` is an alias for `list`, and `rm` is an alias for `remove`.

## Keybindings

All three interactive clients (TUI, Flutter desktop, and embedded Web UI) share the same modern hybrid keymap: vim-lite navigation paired with universal `Ctrl` / `Cmd` chords.

### Navigation & Views

| Key | Action |
| --- | --- |
| `j` / `k` or `Up` / `Down` | Move through the list |
| `g` / `G` or `Home` / `End` | Jump to the first or last row |
| `1` - `5` | Switch tabs (`All Tasks`, `Running`, `Pending`, `Completed`, `Failed`; paused jobs stay in `Pending`) |
| `h` / `l` or `Left` / `Right` | Previous or next tab |
| `o` / `O` | Cycle sort column (`Added`, `Title`, `Progress`, `Speed`, `Size`) or flip sort order |
| `f` | Cycle engine filter (`All`, `aria2c`, `yt-dlp`) |
| `Space` / `Ctrl+A` | Toggle multi-select on the current row / select all visible rows (TUI & desktop) |
| `Esc` | Clear selection, clear an active search filter, or close a dialog |
| `i` or `Enter` | Toggle the detail and log inspector (`Ctrl+I` / `Cmd+I` on desktop) |
| `[` | Focus the navigation rail / queue pane (`Ctrl+B` / `Cmd+B` toggles the rail on desktop) |
| `V` (`Shift+V`) | Toggle Dense (1-line) / Pro (2-line) rows (TUI & desktop) |
| `Tab` / `Shift+Tab` | Cycle inspector tabs (`Overview`, `Files`, `Activity`) in the TUI |
| `PgUp` / `PgDn` | Scroll logs when the inspector is open, or page through the task list when closed |

### Adding & Searching

| Key | Action |
| --- | --- |
| `/` or `Ctrl+F` | Focus search / Omnibox (`Enter` keeps the filter, `Esc` clears it) |
| `Ctrl+L` | Jump to the bottom URL prompt in the TUI (`Enter` adds or opens the Add modal, `Ctrl+V` pastes, `Ctrl+U` clears, `Esc` leaves) |
| `Ctrl+V` | Paste a URL or batch list from the clipboard |
| `n` or `Ctrl+N` | Open the Add Download modal (`Tab`/`Shift+Tab` moves between fields, `Ctrl+V` pastes, `Left`/`Right`/`Space` cycles options, `f`/`Ctrl+F` fetches formats, `Enter`/`Ctrl+S` submits, `Ctrl+U` clears batch input, `Esc` closes) |

### Download Actions

| Key | Action |
| --- | --- |
| `p` | Pause or resume (single job or multi-selected batch) |
| `c` | Cancel the selected job |
| `r` | Retry a failed or canceled job |
| `R` (`Shift+R`) | Retry all failed and canceled jobs (`Ctrl+Shift+R` / `Cmd+Shift+R` on desktop) |
| `d` or `Del` | Delete confirmation (`d` removes from list, `D` also deletes files when allowed, `Esc`/`n` cancels) or remove multi-selected batch |
| `D` (`Shift+D`) | Clear finished tasks (`1` completed, `2` failed/canceled, `3` all finished, list only; `Ctrl+Shift+D` on desktop) |
| `K` / `J` (`Shift+K` / `Shift+J`) | Bump queued priority up or down (TUI & desktop) |

### Palette, Settings & App

| Key | Action |
| --- | --- |
| `Ctrl+K` | Toggle the command palette from anywhere (`Up`/`Down` or `Tab`/`Shift+Tab` selects, `Enter` runs, `Esc`/`Ctrl+K` closes) |
| `,` or `Ctrl+,` | Open Settings (`General`, `yt-dlp`, `Advanced`; `Tab`/`Shift+Tab` or click switches fields, `PgUp`/`PgDn` pages, `g`/`G` jumps to ends, `Left`/`Right`/`Space` toggles, `Enter`/`Ctrl+S` saves, `Esc` cancels) |
| `t` | Cycle themes (`auto`, `tokyo`, `catppuccin`, `nord`, `gruvbox`, `dracula`, `rosepine`, `kanagawa`, `everforest`, `solarized`, `onedark`, `mono`) and save automatically |
| `Ctrl+R` | Reconnect / refresh on desktop |
| `?` | Toggle the shortcuts overlay |
| `q` or `Ctrl+C` | Quit the TUI (asks first if downloads are still running) |

### Mouse Support

Everything clickable lights up on hover:
- **Prompt & search:** Click the URL bar to type, `+ Add` to submit, or the search box when it is open.
- **Tabs & actions:** Click status tabs, `[R Retry Failed]`, `[D Clear]`, or the action buttons below the tabs and inside the inspector (`Pause`/`Resume`, `Cancel`, `Retry`, `Delete`).
- **Rows & settings:** Click a download row to select it (click again to toggle the inspector), or click any field inside Settings.
- **Scrolling:** Use your scroll wheel in the table, inspector log tail, Add modal, Settings modal, and Format Picker.

## HTTP + SSE API (`dlbits serve`)

You can run the download manager headless behind a versioned HTTP and SSE API:

```bash
dlbits serve --port 7654
dlbits serve --host 0.0.0.0 --port 7654 --token your-secret-token
```

By default, `serve` listens on `127.0.0.1:7654` and prints the URL to stdout. As soon as you bind to a non-loopback host, `--token` becomes mandatory and every `/api/v1` request (including SSE) must send `Authorization: Bearer <token>`. Remote binds also turn off shell command hooks, confine `dir` overrides and routing rules inside `download_dir`, block `media.cookies_file`, and prevent changing `download_dir` or `yt_dlp_cookies_file` over `PUT /api/v1/config`. The embedded Web UI keeps the token strictly in `sessionStorage` and serves under a strict `Content-Security-Policy`.

#### Server & Metadata

| Method & Path | Description |
| --- | --- |
| `GET /api/v1/health` | Service status, version, API version, auth state, and bound address. |
| `POST /api/v1/health/refresh` | Re-check engine availability and return a fresh snapshot. |
| `GET /api/v1/themes` | Available themes and palettes from `internal/core/themes.json`. |
| `POST /api/v1/classify` | Classify a URL, magnet, file path, or batch text (`{"input","engine"}`). |
| `GET /api/v1/snapshot` | Full state including downloads, stats, engine health, and config. |
| `GET /api/v1/events` | SSE stream sending `snapshot`, `log`, and delta events (supports `Last-Event-ID`). |
| `GET /api/v1/notifications/stream` | Lightweight SSE stream of pre-formatted notification summaries. |
| `GET /api/v1/config` | Read the current config (`external_rpc_secret` is masked). |
| `PUT /api/v1/config` | Validate, save, and apply a `core.Config` payload. |
| `POST /api/v1/shutdown` | Gracefully stop a `--managed` daemon. |

#### Downloads & Probing

| Method & Path | Description |
| --- | --- |
| `GET /api/v1/downloads` | List downloads with optional `status`, `q`, `limit`, and `offset` query filters. |
| `GET /api/v1/downloads/{id}` | Fetch a single download view. |
| `POST /api/v1/downloads` | Add a URL, magnet, file path, or batch (`{"input","dir","engine","media"}`). |
| `POST /api/v1/probe` | List available `yt-dlp` formats for a URL (`{"url"}`). |
| `POST /api/v1/ytdlp/update` | Update `yt-dlp` via `yt-dlp -U` and return a status message. |
| `POST /api/v1/probe-direct` | Check filename and size for a direct URL, magnet, or `.torrent` file (`{"url"}`). |
| `POST /api/v1/probe-playlist` | Fetch flat playlist entries so you can pick specific items. |
| `GET / PUT /api/v1/rules` | Read or replace auto-routing rules. |
| `GET / PUT /api/v1/schedules` | Read or replace bandwidth schedules. |
| `GET / PUT /api/v1/hooks` | Read or replace lifecycle hooks. |
| `POST /api/v1/downloads/{id}/pause` | Pause a download. |
| `POST /api/v1/downloads/{id}/resume` | Resume a paused download. |
| `POST /api/v1/downloads/{id}/cancel` | Cancel a download. |
| `POST /api/v1/downloads/{id}/retry` | Retry a failed or canceled download. |
| `POST /api/v1/downloads/{id}/delete` | Remove a download, optionally deleting files (`{"delete_files":true}`). |
| `POST /api/v1/downloads/{id}/priority` | Shift queued priority (`{"delta":-1}` or `{"delta":1}`). |
| `POST /api/v1/downloads/{id}/speed-limit` | Set or clear a per-job speed limit. |
| `POST /api/v1/clear` | Clear finished tasks (`{"scope":"completed"\|"failed"\|"all"}`). |
| `POST /api/v1/retry-all` | Retry every failed and canceled task. |

### Example Requests

```bash
curl -fsS http://127.0.0.1:7654/api/v1/health

curl -fsS -X POST http://127.0.0.1:7654/api/v1/downloads \
  -H 'Content-Type: application/json' \
  -d '{"input":"https://example.com/file.bin","engine":"auto"}'

curl -N -H 'Authorization: Bearer your-secret-token' http://127.0.0.1:7654/api/v1/events
```

### Error Responses

All errors come back as `{"error":"..."}`:

| Status | Meaning |
| --- | --- |
| `400` | Bad input or failed action. |
| `401` | Missing or invalid Bearer token. |
| `403` | Blocked host, cross-origin call, disallowed remote path/hook, or external RPC delete guard. |
| `404` | Unknown route or download ID. |
| `405` | HTTP method not supported for that route. |
| `413` | Request body is over the 1 MiB limit. |
| `415` | Missing or non-`application/json` `Content-Type` header. |
| `500` | Streaming unsupported or initial snapshot encoding failed. |

## Configuration & Storage

DlBits follows standard XDG directories:

| Item | Path |
| --- | --- |
| History, config & state DB | `$XDG_DATA_HOME/dlbits/dlbits.db` (SQLite WAL schema v2 with `app_config`, downloads, and power tables) |
| Legacy config import | `$XDG_CONFIG_HOME/dlbits/config.json` (fallback `~/.config/dlbits/config.json`, migrated once into `dlbits.db` on startup) |
| Managed aria2 session | `$XDG_DATA_HOME/dlbits/aria2.session` (fallback `~/.local/share/dlbits/aria2.session`) |
| Default downloads | `~/Downloads` |

The `theme` setting accepts `auto` (default, follows your terminal colors), `tokyo`, `catppuccin`, `nord`, `gruvbox`, `dracula`, `rosepine`, `kanagawa`, `everforest`, `solarized`, `onedark`, or `mono`. Press `t` in the TUI to cycle through them live, or pick one in Settings (`,`).

### External `aria2c` RPC Behavior

When you pass `--rpc-url`:
- Global `aria2c` options stay read-only in Settings, and a banner shows which endpoint you are connected to.
- You cannot swap the external RPC URL or secret while attached.
- Jobs already running on that external daemon that you did not add in this session stay out of local history.
- Deleting files from disk is blocked whenever the external RPC endpoint is not loopback.

## Flutter GUI (`flutter/`)

The desktop and Android app lives under `flutter/lib`, `flutter/test`, and `flutter/pubspec.yaml` using the ID `dev.amarjyoti.dlbits`. Generated native platform directories are gitignored so the repo stays lean.

### How It Connects

The GUI talks to the exact same `/api/v1` HTTP + SSE server in `internal/server`:

- **Desktop (Linux, Windows, macOS):** Calls `dlbits daemon ensure` to attach to (or launch) the shared local daemon. Closing the window leaves active downloads running, and the daemon exits automatically after 60s of inactivity. Make sure `dlbits` is on your `PATH`.
- **Android:** Runs the bundled `libdlbits.so serve --managed --host 127.0.0.1 --port 0 --idle-timeout 0` using the token in `daemon.json`, or connects to a remote `dlbits serve` URL with an optional Bearer token.
- **Remote desktop:** You can also point the desktop app at a remote server right from the connection screen.

### Local Setup & Builds

On Linux, `make setup` (`scripts/app_setup.sh`, default `PLATFORM=all`; accepts `base`, `android`, or `linux`) installs only the pieces you are missing using versions pinned in [`deps.json`](deps.json):
- Go (`toolchains.go`) under `/usr/local/go` and base tools (`curl`, `git`, `unzip`, `make`, `gcc`, `jq`, `aria2`, `yt-dlp`, `ffmpeg`, `quickjs`)
- Flutter (`toolchains.flutter` on `toolchains.flutter_channel`) under `/opt/flutter`
- Android SDK command-line tools (SHA-256 checked), licenses, `platform-tools`, build tools, NDK under `/opt/android-sdk`, and `cmake` (for `android`/`all` on `x86_64`)
- Linux desktop build libraries (for `linux`/`all`)
- Environment setup in `/etc/profile.d/dlbits-dev.sh`, `/usr/local/bin` symlinks, and `~/.bashrc`

Run `make doctor` anytime to compare your local toolchains against `deps.json`. Because `/opt/flutter` and `/opt/android-sdk` live outside the repo, re-run `make setup` if you rebuild the devcontainer.

To generate missing native platform projects (`--org=dev.amarjyoti --project-name=dlbits`) without touching your Dart files, run `make bootstrap` (optionally with `PLATFORM=<android|linux|windows|all>`):

```bash
make setup PLATFORM=all
make doctor
make bootstrap
make check
make gui PLATFORM=linux ARCH=amd64
```

`make check` runs `flutter pub get`, `flutter analyze`, and `flutter test`, while `make check-all` runs both the Go and Flutter checks. `make gui` wraps `scripts/build_gui.sh`, auto-detects your host platform and default arch (`amd64` on desktop, `arm64` on Android), bootstraps missing native dirs on demand, and builds a release artifact. Shortcuts are available as `make gui-linux`, `make gui-windows`, `make gui-android`, `make gui-android-arm64`, and `make gui-android-amd64`. You can override `BUILD_NAME` and `BUILD_NUMBER` (both default to `deps.json`).

| Platform | Allowed `ARCH` | Notes |
| --- | --- | --- |
| `linux`, `windows` | `amd64` | Must match the host OS and arch. |
| `android` | `arm64`, `amd64` | Built on Linux `x86_64` with the Android SDK. |

### Release Builds

Plain `make`, `make tui`, `make verify`, and `./scripts/verify.sh` never build the GUI. On `v*` tags, GitHub Actions runs `make check` and `make gui`, then uploads:
- `dlbits-gui_<version>_linux_amd64.AppImage`
- `dlbits-gui_<version>_windows_amd64-setup.exe`
- `dlbits-gui_<version>_android.apk`

## Browser Extension (`browser/`)

A small Manifest V3 extension forwards right-clicked links and media URLs straight to your local DlBits daemon over Native Messaging (`dlbits native-host`).

### Native Messaging Host Manifest

Save a manifest named `dev.amarjyoti.dlbits.json` pointing `path` at your `dlbits` binary (or a small wrapper running `dlbits native-host`):

```json
{
  "name": "dev.amarjyoti.dlbits",
  "description": "DlBits Native Messaging Host",
  "path": "/path/to/dlbits-native-host-wrapper",
  "type": "stdio",
  "allowed_origins": ["chrome-extension://YOUR_EXTENSION_ID/"]
}
```

## Development & Verification

Before wrapping up changes, run formatting, `go vet`, OpenAPI codegen drift checks, `entry/hygiene`, race-enabled tests, and builds:

```bash
gofmt -w . && ./scripts/verify.sh
```

`entry/hygiene` scans tracked files under Go, Flutter, and docs while skipping ignored artifacts listed in [.gitignore](.gitignore). If you touch anything under `flutter/`, run `make check` as well.

See [AGENTS.md](AGENTS.md) and [.agents/GUIDE.md](.agents/GUIDE.md) for engineering invariants, task routing, domain guides, and contributor skills.

## License

Licensed under the **GNU General Public License v3.0 or later** (`GPL-3.0-or-later`). See [LICENSE](LICENSE) for full terms.
