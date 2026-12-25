# DlBits Architecture

Module layout, enforced import boundaries, persistence paths, and build inputs. Versions and approved Go dependencies are centralized in [`deps.json`](../deps.json).

## Module & Binaries

- **Go module:** `github.com/Amarjyoti0Das/DlBits`
- **Binaries:** `dlbits` (`cmd/dlbits`) and alias `dlb` (`cmd/dlb`)
- **Version ldflag:** `-X main.version=<version>`

## Layer Overview

```text
cmd/dlbits, cmd/dlb
  -> internal/cli
       -> internal/tui    -> internal/app
       -> internal/server -> internal/app
                               -> internal/engine/{aria2,builtin,ytdlp} -> internal/engine/procutil -> internal/core
                               -> internal/storage -> internal/core
                               -> internal/core
```

## Go Package Layout

| Layer | Path | Key Files & Responsibilities |
| --- | --- | --- |
| Pure Core | `internal/core` | Domain types (`types.go`), config defaults/validation (`config.go`), embedded themes (`themes.json`, `themes.go`), input classification (`classify.go`), aria2/yt-dlp/merge parsing (`parse*.go`), torrent metadata (`torrent.go`), validation (`validate.go`), filenames (`filename.go`), formatting and `ShortID` (`format.go`). |
| Storage | `internal/storage` | XDG paths (`paths.go`), atomic JSON persistence (`store.go`), bounded file reads and safe deletion (`files.go`). |
| Engine (procutil) | `internal/engine/procutil` | Tail/limited output buffers (`buffers.go`), executable lookup (`path.go`), platform process-group helpers (`procgroup*.go`). |
| Engine (aria2) | `internal/engine/aria2` | Managed `aria2c` daemon (`daemon.go`), options (`options.go`), detached idle watcher (`watch.go`), RPC client (`netutil.go`, `rpc.go`), status mapping (`mapper.go`). |
| Engine (builtin) | `internal/engine/builtin` | Pure-Go HTTP/HTTPS fallback (`client.go`, `transfer.go`) with Range resume, unique filenames, dynamic User-Agent, and explicit `out` preservation. |
| Engine (yt-dlp) | `internal/engine/ytdlp` | Subprocess runner (`runner.go`), binary/version lookup (`resolve.go`), output scanner (`scan.go`), arg builder (`args.go`), format probing (`probe.go`), parallel dual-stream downloads (`parallel.go`), ffmpeg merge (`merge.go`), pause/cancel handle (`handle.go`). |
| Application | `internal/app` | `Manager` facade (`manager*.go`), aria2 adapter (`aria2_adapter.go`), direct metadata probe (`probe.go`), history loop (`history_loop.go`), job registry (`registry.go`), add/torrent flows (`add.go`, `torrent.go`), actions (`actions*.go`), sync/scheduling (`aria2_sync.go`, `ytdlp_*.go`), speed smoothing (`speed.go`), config overrides (`config.go`). |
| HTTP + SSE API | `internal/server` | Stdlib `net/http` `/api/v1` API over `app.Service` (`server.go`, `handlers.go`, `events.go`), Bearer auth, SSE snapshots and incremental logs, themes, and input classification. |
| Terminal UI | `internal/tui` | Bubble Tea model, views, modals, mouse hit-testing, theme palette loader (`theme.go` backed by `core.ThemeFor`), and viewport/geometry helpers (`geometry.go`). |
| Shared CLI | `internal/cli` | Flag parsing and runtime wiring (`flags.go`, `tui.go`, `serve.go`, `watch.go`). |
| Entrypoints | `cmd/dlbits`, `cmd/dlb` | Thin wrappers calling `internal/cli.Run`. |
| Hygiene Tool | `cmd/hygiene` | Stdlib-only invariant checker (`main.go`, `layers.go`, `text.go`, `deps.go`, `skills.go`, `theme.go`). |

## Enforced Import Matrix

`cmd/hygiene/layers.go` enforces acyclic imports:

| Package | Allowed Imports |
| --- | --- |
| `internal/core` | Pure stdlib (no `os`, `io/fs`, `syscall`, `plugin`; `net` restricted to `net/url`, `net/netip`) |
| `internal/storage` | Stdlib, `internal/core` |
| `internal/engine/procutil` | Stdlib, `internal/core` |
| `internal/engine/...` | Stdlib, `internal/core`, `internal/engine/procutil` |
| `internal/app` | Stdlib, `internal/core`, `internal/engine/...`, `internal/storage` |
| `internal/server` | Stdlib, `internal/core`, `internal/app` |
| `internal/tui` | Stdlib, `internal/core`, `internal/app`, approved deps |
| `internal/cli` | Stdlib, `internal/{core,app,engine,storage,server,tui}`, approved deps |
| `cmd/dlbits`, `cmd/dlb` | Stdlib, `internal/cli` |
| `cmd/hygiene` | Stdlib only |

## Flutter GUI & Android Bootstrap

### Structure
- Sources live under `app/lib` and `app/test` (`app/pubspec.yaml` has zero third-party runtime dependencies).
- Models are imported directly (`app/lib/api/models_config.dart`, `app/lib/api/models_download.dart`); no barrel files.
- State splits UI preferences (`app/lib/state/ui_preferences.dart`) from connection, SSE, Android sync, and job orchestration (`app/lib/state/controller.dart`, `controller_actions.dart`, `controller_android.dart`, `controller_connection.dart`, `controller_sse.dart`), and splits Android runtime state from platform channel wrappers (`android_runtime.dart`, `android_platform_channel.dart`).
- Shared brand colors live in `DlBitsBrandColors` (`app/lib/theme/theme.dart`).
- Status/progress/badge widgets split into `app/lib/ui/widgets/status/{badges,progress_widgets,status_widgets}.dart`; shared dashboard search and list widgets live in `app/lib/ui/screens/dashboard/dashboard_shared.dart`.
- Folders under `app/lib/` (`api/`, `core/`, `state/`, `theme/`, `ui/dialogs/{add_download,common}/`, `ui/screens/{connect,dashboard,settings}/`, `ui/widgets/{common,downloads,status}/`) are mirrored under `app/test/` (`api/`, `core/`, `state/`, `support/`, `ui/`).
- Add Download dialog lives under `app/lib/ui/dialogs/add_download/` (with `add_download_probe.dart` and `metadata_card.dart` parts); Settings lives under `app/lib/ui/screens/settings/` (with `settings_general_sections.dart`, `settings_network_sections.dart`, `settings_hub.dart`, and `settings_server_section.dart` parts).

### Runtime Parity
- Theme palettes load from bundled `app/assets/themes.json` (verified byte-identical to `internal/core/themes.json` by `cmd/hygiene`) and hydrate from `GET /api/v1/themes` (`app/lib/theme/theme_presets.dart`).
- Input classification calls debounced `POST /api/v1/classify` (`app/lib/core/source_classifier.dart`) with lightweight offline/startup fallbacks.

### Native Bootstrap
- Generated native directories (`app/android/`, `app/linux/`, `app/windows/`) are gitignored.
- Tracked Android Kotlin sources live under `scripts/bootstrap/android/` (`DownloadService.kt`, `MainActivity.kt`) and are copied by `scripts/app_bootstrap.sh` via `make bootstrap`.
- `scripts/build_android_daemon.sh` cross-compiles `libdlbits.so` using the NDK version pinned in `deps.json` (with latest installed fallback).

## XDG Paths & Persistence

| Item | Path |
| --- | --- |
| Config | `$XDG_CONFIG_HOME/dlbits/config.json` (fallback `~/.config/dlbits/config.json`) or `--config` |
| Data dir | `$XDG_DATA_HOME/dlbits` (fallback `~/.local/share/dlbits`) |
| History | `<data_dir>/history.json` (excludes `ExternalOnly` jobs) |
| Managed aria2 session | `<data_dir>/aria2.session` |
| Default download dir | `~/Downloads` |

Writes use atomic temp-file write (`0600`), fsync, and rename. CLI overrides apply in memory only.
