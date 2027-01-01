# DlBits Architecture

Module layout, enforced import boundaries, persistence paths, and build inputs. Versions and approved Go dependencies are centralized in [`deps.json`](../deps.json).

## Module & Binaries

- **Go module:** `github.com/Amarjyoti0Das/DlBits`
- **Binaries:** `dlbits` (`entry/dlbits`) with `dlb` symlink/shim alias
- **Version ldflag:** `-X main.version=<version>`

## Layer Overview

```text
entry/dlbits
  -> internal/cli
       -> internal/tui    -> internal/app
       -> internal/server -> internal/app
                               -> internal/engine/{aria2,ytdlp} -> internal/engine/procutil -> internal/core
                               -> internal/storage -> internal/core
                               -> internal/core
```

## Go Package Layout

| Layer | Path | Key Files & Responsibilities |
| --- | --- | --- |
| OpenAPI Spec | `openapi.json` | Canonical OpenAPI 3.1 contract for `/api/v1` routes, actions, clear scopes, SSE events, and `x-dlbits-gen` DTO schemas. |
| API Codegen | `entry/apigen` | Stdlib-only generator emitting `internal/core/protocol_gen.go` and `flutter/lib/core/protocol_gen.dart` (`make gen-api`; drift checked by `scripts/verify.sh`). |
| Pure Core | `internal/core` | Domain types (`types.go`), app/protocol constants (`constants.go`), download comparison/clone helpers (`download_ops.go`), yt-dlp version helpers (`ytdlp_version.go`), domain events (`events.go`), auto-routing rules (`rules.go`), bandwidth schedules (`schedule.go`), lifecycle hooks (`hooks.go`), config defaults/validation/field keys (`config.go`, `ConfigSchemaVersion = 1`), canonical UI labels (`labels.go`), `/api/v1` wire DTOs (`protocol_dto.go`, `protocol_gen.go`), Go HTTP/SSE transport headers (`http_headers.go`), probe ranking & resolution (`probe_rank.go`, `probe_resolve.go`), embedded themes (`themes.json`, `themes.go`), input classification (`classify.go`), aria2/yt-dlp/merge parsing (`parse*.go`), torrent metadata & bencode decoder (`torrent.go`, `bencode.go`), validation (`validate.go`), filenames & Content-Disposition (`filename.go`), formatting, `CalcETA`, `CapLogTail`, and `ShortID` (`format.go`). |
| File Helpers | `internal/fsutil` | Stdlib-only regular-file and bounded-read helpers (`files.go`) shared by `storage`, `engine`, and `app`. |
| Storage | `internal/storage` | XDG paths (`paths.go`), pure-Go SQLite WAL persistence (`sqlite.go`: schema v3 with `schema_migrations`, `app_config`, downloads, subfiles, ring-capped logs, and power tables; `sqlite_config.go`: config persistence with one-time `config.json` migration; `sqlite_downloads.go`: downloads, subfiles, ring-capped logs; `sqlite_power.go`: routing rules, bandwidth schedules, hooks with generic JSON-row loader), `store.go` facade, safe recursive job-file deletion (`delete.go`). |
| Engine Contract | `internal/engine` | Lean engine interfaces (`driver.go`: `Downloader` for `aria2c`, `MediaResolver` for `yt-dlp`, and `PostProcessor` for `ffmpeg`). |
| Engine (procutil) | `internal/engine/procutil` | Tail/limited output buffers (`buffers.go`), env/binary/cert helpers (`files.go`), executable lookup (`path.go`), platform process-group helpers (`procgroup*.go`). |
| Engine (aria2) | `internal/engine/aria2` | Sole download engine: managed `aria2c` daemon (`daemon.go`, `daemon_managed.go`), options (`options.go`), detached idle watcher (`watch.go`), RPC client (`helpers.go`, `rpc.go`), status mapping (`mapper.go`), driver adapter (`driver.go`). |
| Engine (yt-dlp) | `internal/engine/ytdlp` | Media resolver and post-processor: binary/version lookup (`resolve.go`), stream URL resolver (`resolve_media.go`, rejecting unsupported HLS/DASH manifests), format and flat playlist probing (`probe.go`, `probe_cache.go`), `ffmpeg` merge (`merge.go`, exporting `MergeStreams` and `MergedOutputPath`), shared process/line helpers (`proc.go`). |
| Application | `internal/app` | `Manager` facade (`manager*.go`), `aria2c`-only download orchestration with `yt-dlp` stream resolution (`add_ytdlp.go`) and dual-stream `ffmpeg` merge coordinator (`media_merge.go`), unified driver dispatch (`driver_dispatch.go`), `configState`, `powerState`, and `hookRunner` sub-coordinators, event broadcaster and `eventRing` replay buffer (`events.go`), history coordinator and debounce loop (`history.go`), aria2 adapter (`aria2_adapter.go`), direct/media probing (`probe.go`), proxied HTTP client (`http_client.go`), job registry (`registry.go`), add/torrent flows (`add.go`, `add_aria2.go`, `torrent.go`, `torrent_fetch.go`), job directory cleanup (`job_files.go`), actions (`actions*.go`), sync/reconciliation (`aria2_sync.go`, `aria2_merge.go`), speed smoothing (`speed.go`), config overrides (`config.go`). |
| HTTP + SSE API | `internal/server` | Stdlib `net/http` `/api/v1` API over `app.Service` and optional `app.PowerFeaturesService` (`server.go`, `http.go`, `handlers.go`, `handlers_power.go`, `events.go`, `notifications.go`, `webui.go` + `//go:embed webui/*`), Bearer auth, direct domain-event SSE stream (no snapshot diffing) plus `/api/v1/notifications/stream`, idle auto-shutdown, `/api/v1/shutdown`, themes, and input classification. |
| Shared Daemon | `internal/daemon` | Shared local daemon discovery (`state.go`), cross-platform detached spawning (`spawn*.go`), `EnsureLocal`/`StatusLocal`/`StopLocal` (`ensure.go`), and HTTP + SSE `app.Service` client (`client.go`, `client_actions.go`, `client_sse.go`). |
| Terminal UI | `internal/tui` | Bubble Tea model, views, modals, mouse hit-testing (`mouse.go`, `modal_bounds.go`), theme palette loader (`theme.go` backed by `core.ThemeFor`), and viewport/geometry helpers (`geometry.go`). |
| Shared CLI | `internal/cli` | Flag parsing, manager/daemon bootstrap (`bootstrap.go`, `daemon.go`), Native Messaging host (`native_host.go`), and runtime wiring (`flags.go`, `tui.go`, `serve.go`, `watch.go`). |
| Browser Extension | `browser` | Manifest V3 extension sending links to `dlbits native-host` over Native Messaging. |
| Entrypoint | `entry/dlbits` | Thin wrapper deriving program name from `os.Args[0]` and calling `internal/cli.Run`. |
| Hygiene Tool | `entry/hygiene` | Stdlib-only invariant checker (`main.go`, `layers.go`, `text.go`, `markdown.go`, `deps.go`, `skills.go`, `theme.go`, `labels.go`, `classify.go`, `ssot.go`). |

## Enforced Import Matrix

`entry/hygiene/layers.go` enforces acyclic imports:

| Package | Allowed Imports |
| --- | --- |
| `internal/core` | Pure stdlib (no `os`, `io/fs`, `syscall`, `plugin`, `log`, `database/sql`; `net` restricted to `net/url`, `net/netip`) |
| `internal/fsutil` | Stdlib only |
| `internal/storage` | Stdlib, `internal/core`, `internal/fsutil`, approved deps (`modernc.org/sqlite`) |
| `internal/engine/procutil` | Stdlib, `internal/core`, `internal/fsutil` |
| `internal/engine/...` | Stdlib, `internal/core`, `internal/fsutil`, `internal/engine`, `internal/engine/procutil` |
| `internal/app` | Stdlib, `internal/core`, `internal/fsutil`, `internal/engine/...`, `internal/storage` |
| `internal/server` | Stdlib, `internal/core`, `internal/app` |
| `internal/daemon` | Stdlib, `internal/core`, `internal/fsutil`, `internal/app`, `internal/storage` |
| `internal/tui` | Stdlib, `internal/core`, `internal/app`, approved deps |
| `internal/cli` | Stdlib, `internal/{core,app,engine,storage,server,daemon,tui}`, approved deps |
| `entry/dlbits` | Stdlib, `internal/cli` |
| `entry/hygiene` | Stdlib only |

## Flutter GUI & Android Bootstrap

### Structure
- Sources live under `flutter/lib` and `flutter/test` (`flutter/pubspec.yaml` has zero third-party runtime dependencies).
- Models are imported directly (`flutter/lib/api/models_config.dart`, `flutter/lib/api/models_download.dart`); no barrel files.
- State splits UI preferences (`flutter/lib/state/ui_preferences.dart`), pure list filtering/sorting (`flutter/lib/state/download_list_filter.dart`), and local desktop theme loading (`flutter/lib/state/theme_persistence.dart`) from connection, SSE, theme appearance sync, Android sync, and job orchestration (`flutter/lib/state/controller.dart`, `controller_actions.dart`, `controller_android.dart`, `controller_connection.dart`, `controller_sse.dart`, `controller_theme.dart`), and splits Android runtime state from platform channel wrappers (`android_runtime.dart`, `android_platform_channel.dart`).
- Shared brand colors, radii, and semantic colors live in `flutter/lib/theme/theme_tokens.dart` (re-exported by `flutter/lib/theme/theme.dart`), text styles and typography builders live in `flutter/lib/theme/text_styles.dart`, and navigation, input/dialog, and control sub-themes live in `flutter/lib/theme/component_themes.dart`.
- Status/progress/badge widgets split into `flutter/lib/ui/widgets/status/{badges,progress_widgets,status_widgets}.dart`; download inspector sections split into `inspector_files_section.dart`, `inspector_subfiles_section.dart`, `inspector_log_tail_section.dart`, and `inspector_metadata_section.dart` alongside `inspector_sections.dart` and `inspector_pane.dart`; shared dashboard search and list widgets live in `flutter/lib/ui/screens/dashboard/dashboard_shared.dart`, desktop chrome splits across `desktop_view.dart`, `desktop_app_bar.dart`, `desktop_downloads_pane.dart`, `desktop_ytdlp_banner.dart`, `desktop_rail.dart`, and `desktop_inspector_layout.dart`, and mobile filter/speed/update banners live in `mobile_banners.dart`.
- Folders under `flutter/lib/` (`api/`, `core/`, `state/`, `theme/`, `ui/dialogs/{add_download,common}/`, `ui/screens/{connect,dashboard,settings}/`, `ui/widgets/{common,downloads,status}/`) are mirrored under `flutter/test/` (`api/`, `core/`, `state/`, `support/`, `ui/`).
- Add Download dialog lives under `flutter/lib/ui/dialogs/add_download/` (with `add_download_probe.dart`, `add_download_format_rank.dart`, and `metadata_card.dart` parts); confirmation dialogs live in `flutter/lib/ui/dialogs/common/delete_download_dialog.dart` and `clear_downloads_dialog.dart`; Command Palette splits action building (`command_palette_actions.dart`) from dialog UI (`command_palette_dialog.dart`); Settings lives under `flutter/lib/ui/screens/settings/` (backed by `settings_form_controller.dart`, `settings_section_meta.dart`, and standalone widgets in `settings_about_card.dart`, `settings_actions.dart`, `settings_general_sections.dart`, `settings_network_sections.dart`, `settings_hub.dart`, and `settings_server_section.dart`).

### Runtime Parity
- Theme palettes load from bundled `flutter/assets/themes.json` (verified byte-identical to `internal/core/themes.json` by `entry/hygiene`) and hydrate from `GET /api/v1/themes` (`flutter/lib/theme/theme_presets.dart`).
- Input classification calls debounced `POST /api/v1/classify` (`flutter/lib/core/source_classifier.dart`) with lightweight offline/startup fallbacks.

### Native Bootstrap
- Generated native directories (`flutter/android/`, `flutter/linux/`, `flutter/windows/`) are gitignored.
- Tracked Android Kotlin sources live under `scripts/bootstrap/android/` (`AndroidToolInit.kt`, `DownloadActionDispatcher.kt`, `DownloadConstants.kt`, `DownloadService.kt`, `DownloadDaemonManager.kt`, `DownloadNotificationBuilder.kt`, `DownloadRestartAlarm.kt`, `DownloadServerSupport.kt`, `DownloadServicePrefs.kt`, `DownloadSnapshotMapper.kt`, `DownloadSsePoller.kt`, `DownloadWakeLocks.kt`, `DownloadFormatters.kt`, `DownloadRuntimePayload.kt`, `MainActivity.kt`, `PlatformChannelHandler.kt`, `ThemePrefs.kt`, `YtDlpUpdater.kt`), static Android config templates live under `scripts/bootstrap/android/templates/`, Windows icon/installer assets live under `scripts/bootstrap/windows/` (`app_icon.ico`, `installer.iss`), and Android theme-synced monochrome launcher icons are generated from `flutter/lib/theme/theme_tokens.dart` by `scripts/bootstrap/android_config.sh` via `make bootstrap`.
- `scripts/build_android_daemon.sh` cross-compiles `libdlbits.so` using the NDK version pinned in `deps.json` (with latest installed fallback).
- `scripts/build_android_qjs.sh` cross-compiles `libqjs.so` from the pinned `quickjs-ng` release in `deps.json` into `jniLibs/<abi>/`.

## XDG Paths & Persistence

| Item | Path |
| --- | --- |
| Config | `$XDG_CONFIG_HOME/dlbits/config.json` (fallback `~/.config/dlbits/config.json`) or `--config` |
| Data dir | `$XDG_DATA_HOME/dlbits` (fallback `~/.local/share/dlbits`) |
| Database | `<data_dir>/dlbits.db` (SQLite WAL; excludes `ExternalOnly` jobs) |
| Managed aria2 session | `<data_dir>/aria2.session` |
| Shared daemon state | `<data_dir>/daemon.json` (`0600`: `url`, `token`, `pid`, `version`, `config_path`, `rpc_url`) |
| Default download dir | `~/Downloads` |

Writes use atomic temp-file write (`0600`), fsync, and rename. CLI overrides apply in memory only.
