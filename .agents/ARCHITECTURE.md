# DlBits Architecture

Module layout, enforced import boundaries, persistence paths, and build inputs. Versions and direct Go dependencies are recorded in [`deps.json`](../deps.json).

## Module & Binaries

- **Go module:** `github.com/Amarjyoti0Das/DlBits` (Go `1.26.0`)
- **Binary:** `dlbits` (`cmd/dlbits`), with `dlb` installed/packaged as a symlink (Unix) or copy (Windows) resolved via `os.Args[0]`
- **Version ldflag:** `-X main.version=<version>`

## Layer Overview

```text
cmd/dlbits
  -> internal/cli (Cobra)
       -> internal/daemon -> internal/client -> /api/v1 (Unix socket / TCP / TLS)
       -> internal/tui    -> internal/client
       -> internal/server -> internal/app
                               -> internal/engine/{aria2,builtin,ytdlp} -> internal/engine/procutil -> internal/core
                               -> internal/storage -> internal/core
                               -> internal/core
```

## Go Package Layout

| Layer | Path | Key Files & Responsibilities |
| --- | --- | --- |
| Pure Core | `internal/core` | Domain types (`types.go`: immutable ULID `JobID`, `EngineRef`, `JobSpec`, `JobProgress`, `TabCounts`), versioned TOML config (`config.go`), embedded themes (`themes.json`, `themes.go`), unified input classification (`classify.go`), yt-dlp parsing (`parse_ytdlp.go`), torrent metadata (`torrent.go`), validation (`validate.go`), filenames (`filename.go`), formatting (`format.go`). |
| Storage | `internal/storage` | XDG paths (`paths.go`), pure-Go SQLite WAL (`db.go`, `migrations.go` via `modernc.org/sqlite`), atomic `config.toml` (`store.go` via `go-toml/v2` with parent-dir fsync), OS advisory daemon lock (`lock_unix.go`, `lock_windows.go`), safe `OwnsDir`-guarded deletion (`store.go`), bounded reads (`files.go`). |
| Engine Contract | `internal/engine` | Unified push-based `Engine` interface, `Event` union, and non-double-charging token-bucket `BandwidthLimiter` (`engine.go`). |
| Engine (procutil) | `internal/engine/procutil` | Executable lookup (`path.go`), tail buffers (`buffers.go`), Unix process groups (`procgroup_unix.go`), Windows Job Objects + `CTRL_BREAK_EVENT` (`procgroup_windows.go`). |
| Engine (aria2) | `internal/engine/aria2` | Managed or external `aria2c` over WebSocket JSON-RPC (`rpc.go`, `engine.go`, `options.go`) with HTTP fallback and active-only `system.multicall`. |
| Engine (builtin) | `internal/engine/builtin` | First-class segmented HTTP/HTTPS engine (`engine.go`) with `.part` staging, persisted `ResumeMeta`, and shared `BandwidthLimiter`. |
| Engine (ytdlp) | `internal/engine/ytdlp` | Single-process native `yt-dlp` runner and format prober (`engine.go`) with structured `DLBITS|`, `DLBITS_FILE|`, and `DLBITS_PP|` parsing. |
| Orchestrator | `internal/app` | Single-owner `Actor` loop (`actor.go`), delta events & log ring (`events.go`), global scheduler (`scheduler.go`), desktop notifications (`notify.go`), post-download hooks (`hooks.go`). |
| API Codegen | `cmd/genapi` | Reads `api/openapi.yaml` and `internal/core/themes.json`; generates `internal/api/gen/types.go`, `app/lib/api/gen/{models,client}.dart`, and `app/assets/themes.json`. |
| HTTP + SSE API | `internal/server` | `/api/v1` server (`server.go`), O(1) broadcast hub with `Last-Event-ID` replay (`hub.go`), Bearer auth & optional self-signed TLS (`auth.go`), CORS middleware (`cors.go`). |
| Daemon | `internal/daemon` | `daemon.json` runtime descriptor, single-instance auto-spawn (`daemon.go`), detached startup (`detach_*.go`). |
| Client SDK | `internal/client` | Typed Go HTTP/JSON and Delta SSE client (`client.go`) over Unix socket, HTTP, or HTTPS+Bearer. |
| Terminal UI | `internal/tui` | Componentized Charm v2 (`bubbletea/v2`, `bubbles/v2`, `lipgloss/v2`) client: `layout/rects.go` (`HitMap`), `theme/theme.go`, `components/table.go` (memoized `JobCache`), `modals/modal.go` (typed stack), `app.go`. |
| CLI | `internal/cli` | Cobra commands (`root.go`): `tui`, `add`, `ls`, `status`, `pause`, `resume`, `cancel`, `rm`, `logs`, `config`, `daemon`. |
| Entrypoint | `cmd/dlbits` | Thin wrapper calling `internal/cli.Run(os.Args[0], ...)`. |

## Enforced Import Matrix

`.golangci.yml` (`depguard`) enforces acyclic boundaries:
- `internal/core`: Pure stdlib only (no `os`, `io/fs`, `syscall`, `plugin`, `unsafe`, `net/http`; no internal layers).
- `internal/storage`: Cannot import `engine`, `app`, `server`, `tui`, or `cli`.
- `internal/engine/...`: Cannot import `storage`, `app`, `server`, `tui`, or `cli`.
- `internal/app`: Cannot import `server`, `tui`, `cli`, `daemon`, or `client`.
- `internal/server`: Cannot import `tui`, `cli`, `engine`, or `storage`.
- `internal/tui`: Talks to daemon via `internal/client`; cannot import `app`, `server`, `engine`, or `storage`.

## Flutter GUI & Native Scaffolds

- **Dependencies (`app/pubspec.yaml`):** `flutter_riverpod 3.5.0`, `file_picker 13.6.3`, `path_provider 2.1.7`, `url_launcher 6.3.3`, `http 1.7.0`.
- **Generated API:** `app/lib/api/gen/{models,client}.dart` (from `cmd/genapi`).
- **State (`app/lib/state/`):** `ui_prefs_provider.dart` (persisted JSON prefs), `daemon_launcher_provider.dart` (desktop auto-spawn + Android MethodChannel), `downloads_provider.dart` (Delta SSE + optimistic pending state + granular selectors).
- **UI (`app/lib/ui/`):** Unified `dashboard_shell.dart` preserving search, tab, sort, and selection state across desktop/tablet/mobile breakpoints.
- **Native scaffolds (checked in):** `app/android/`, `app/linux/`, `app/windows/` (caches/ephemerals gitignored).
- **Android Kotlin (`app/android/app/src/main/kotlin/dev/amarjyoti/dlbits/`):** `ToolInstaller.kt` (singleton init), `StorageExporter.kt` (`MediaStore.Downloads` export), `DownloadService.kt` (single-owner SSE monitor, API 35/36 FGS active only while jobs run), `MainActivity.kt` (`CompletableFuture` MethodChannel bridge).

## XDG Paths & Persistence

| Item | Path |
| --- | --- |
| Config | `$XDG_CONFIG_HOME/dlbits/config.toml` (fallback `~/.config/dlbits/config.toml`) or `--config` |
| Database | `$XDG_DATA_HOME/dlbits/dlbits.db` (pure-Go SQLite WAL; corrupt DBs quarantined to `.corrupt.<ts>`) |
| Managed aria2 session | `$XDG_DATA_HOME/dlbits/aria2.session` |
| Daemon lock | `$XDG_RUNTIME_DIR/dlbits/daemon.lock` (fallback `$XDG_DATA_HOME/dlbits/run/daemon.lock`) |
| Daemon socket | `$XDG_RUNTIME_DIR/dlbits/daemon.sock` (`0600`) |
| Daemon descriptor | `$XDG_RUNTIME_DIR/dlbits/daemon.json` (`0600`) |
| Default download dir | `~/Downloads` |
