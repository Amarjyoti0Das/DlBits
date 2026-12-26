---
name: engine-change
description: Use when changing aria2c, builtin HTTP, yt-dlp, or subprocess lifecycle behavior
---

# Engine Change

1. Review `.agents/RUNTIME.md` and the unified contract in `internal/engine/engine.go` (`Engine` interface, `Event` union, and `BandwidthLimiter`).
2. Keep `internal/engine/aria2` using WebSocket JSON-RPC (`rpc.go`) with HTTP fallback, active-only `system.multicall` polling (zero idle polling), loopback secret in managed mode, and read-only global options + non-loopback delete guard in external mode.
3. Keep `internal/engine/builtin` as a first-class `core.EngineBuiltin` with `.part` staging, persisted `ResumeMeta`, and single-reservation `BandwidthLimiter.Wait` (avoid double-charging on dynamic limit changes).
4. Keep `internal/engine/ytdlp` single-process (delegate muxing, subtitles, and metadata to `yt-dlp`), always pass `--` before user URLs, and preserve `DLBITS|`, `DLBITS_FILE|`, and `DLBITS_PP|` templates.
5. Keep subprocesses isolated via `internal/engine/procutil` (Unix `Setpgid`, Windows Job Object + `CTRL_BREAK_EVENT` pause).
6. Never mutate `job.ID`; emit `EventRefChanged` when backend handles change (e.g. magnet `followedBy`).
7. Cover changes with unit tests in `internal/engine/...` and run `go test -race ./internal/engine/...`.
