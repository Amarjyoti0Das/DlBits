# DlBits Architecture

Module layout, enforced import boundaries, persistence paths, and build inputs. Versions and approved Go deps are centralized in [`deps.json`](../deps.json).

## Module & Binaries

- Go module: `github.com/Amarjyoti0Dev/DlBits`
- Binaries: `dlbits` (`cmd/dlbits`) and alias `dlb` (`cmd/dlb`)
- Version ldflag: `-X main.version=<version>`

## Go Package Layout

| Layer | Path | Responsibility |
| --- | --- | --- |
| Pure Core | `internal/core` | Domain types (`types.go`), config defaults/validation (`config.go`), embedded theme palettes (`themes.json`, `themes.go`), classification (`classify.go`), aria2/yt-dlp/merge parsing (`parse.go`, `parse_aria2.go`, `parse_ytdlp.go`), torrent metadata (`torrent.go`), validation (`validate.go`), filenames (`filename.go`), formatting and `ShortID` (`format.go`) |
| Storage | `internal/storage` | XDG paths (`paths.go`), atomic JSON persistence (`store.go`), bounded file reads and safe deletion (`files.go`) |
| Engine (procutil) | `internal/engine/procutil` | Tail/limited output buffers (`buffers.go`), executable lookup (`path.go`), process-group helpers (`procgroup.go`, `procgroup_unix.go`, `procgroup_windows.go`) |
| Engine (aria2) | `internal/engine/aria2` | Managed `aria2c` daemon (`daemon.go`), options (`options.go`), detached idle watcher (`watch.go`), RPC helpers (`netutil.go`, `rpc.go`), status mapping (`mapper.go`) |
| Engine (builtin) | `internal/engine/builtin` | Pure-Go HTTP/HTTPS fallback client (`client.go`, `transfer.go`) with Range resume, unique filenames, dynamic User-Agent, and explicit `out` preservation |
| Engine (yt-dlp) | `internal/engine/ytdlp` | Subprocess runner (`runner.go`), binary/version resolution (`resolve.go`), output scanner (`scan.go`), safe arg builder (`args.go`), format probing (`probe.go`), parallel dual-stream downloads (`parallel.go`), ffmpeg merge (`merge.go`), pause/cancel handle (`handle.go`) |
| Application | `internal/app` | `Manager` facade (`manager.go`, `manager_lifecycle.go`, `manager_aria2.go`), flattened aria2 adapter (`aria2_adapter.go`), direct metadata probe (`probe.go`), history flush loop (`history_loop.go`), job registry (`registry.go`), yt-dlp scheduling state (`ytdlp_state.go`), add/torrent flows (`add.go`, `torrent.go`), actions (`actions.go`, `actions_jobs.go`), sync/scheduling (`aria2_sync.go`, `ytdlp_queue.go`, `ytdlp_callbacks.go`), speed smoothing (`speed.go`), config overrides (`config.go`) |
| HTTP + SSE API | `internal/server` | Stdlib `net/http` `/api/v1` API over `app.Service` (`server.go`, `handlers.go`, `events.go`), Bearer auth, SSE snapshots + incremental logs, themes and input classification |
| Terminal UI | `internal/tui` | Bubble Tea model, views, modals, mouse hit-testing, flattened theme (`theme.go` reading `core.ThemeFor`), and merged viewport/geometry helpers (`geometry.go`) |
| Shared CLI | `internal/cli` | Flag parsing and wiring (`flags.go`, `tui.go`, `serve.go`, `watch.go`) |
| Entrypoints | `cmd/dlbits`, `cmd/dlb` | Thin wrappers calling `internal/cli.Run` |
| Hygiene Tool | `cmd/hygiene` | Stdlib-only invariant checker (`main.go`, `layers.go`, `text.go`, `deps.go`, `skills.go`, `theme.go`) |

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

- Flutter GUI sources live under `app/lib` and `app/test` (`app/pubspec.yaml` has zero third-party runtime dependencies).
- Direct model imports (`app/lib/api/models_config.dart`, `app/lib/api/models_download.dart`); no barrel file.
- State splits UI preferences (`app/lib/state/ui_preferences.dart`) from connection/SSE/job orchestration (`app/lib/state/controller.dart`, `app/lib/state/controller_sse.dart`).
- Nested folder layout under `app/lib/` (`api/`, `core/`, `state/`, `theme/`, `ui/dialogs/{add_download,common}/`, `ui/screens/{connect,dashboard,settings}/`, `ui/widgets/{common,downloads,status}/`) mirrored under `app/test/` (`api/`, `core/`, `state/`, `support/`, `ui/`).
- Remote parity hydrates theme palettes from bundled `app/assets/themes.json` (verified byte-identical to `internal/core/themes.json` by `cmd/hygiene`) and `GET /api/v1/themes` (`app/lib/theme/theme_presets.dart`), and uses debounced `POST /api/v1/classify` (`app/lib/core/source_classifier.dart`) with lightweight offline/startup fallbacks.
- Add Download dialog lives under `app/lib/ui/dialogs/add_download/`; Settings lives under `app/lib/ui/screens/settings/`.
- Generated native directories (`app/android/`, `app/linux/`, `app/windows/`) are gitignored.
- Tracked Android Kotlin sources live under `scripts/bootstrap/android/` (`DownloadService.kt`, `MainActivity.kt`) and are copied by `scripts/app_bootstrap.sh` via `make bootstrap`.
- `scripts/build_android_daemon.sh` cross-compiles `libdlbits.so` using the NDK version pinned in `deps.json` (with latest installed fallback).

## XDG Paths & Persistence

- Config: `$XDG_CONFIG_HOME/dlbits/config.json` (fallback `~/.config/dlbits/config.json`) or `--config`
- Data dir: `$XDG_DATA_HOME/dlbits` (fallback `~/.local/share/dlbits`)
- History: `<data_dir>/history.json` (excludes `ExternalOnly` jobs)
- Managed aria2 session: `<data_dir>/aria2.session`
- Default download dir: `~/Downloads`
- Writes use atomic temp-file write (`0600`), fsync, and rename. CLI overrides apply in memory only.
