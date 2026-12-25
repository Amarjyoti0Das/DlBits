---
name: engine-contracts
description: Use when changing aria2c or yt-dlp flags, subprocess lifecycles, or RPC behavior
---

# Engine Contracts

1. Check `.agents/RUNTIME.md` before changing flags, progress templates, or shutdown behavior.
2. Keep `internal/engine/aria2` bound to loopback with random secret and `--seed-time=0` in managed mode; keep external mode read-only for global options and guarded by `core.IsLoopbackURL` for file deletion.
3. Keep `internal/engine/builtin` implementing `app.Aria2Client` (`internal/app/aria2_adapter.go`) with Range resume, explicit `out` preservation, and dynamic `User-Agent`.
4. Always pass `--` before user URLs in `yt-dlp` invocations, preserve `DLBITS|` / `DLBITS_FILE|` templates, and update structured merge parsing in `internal/core/parse_ytdlp.go`.
5. Keep subprocesses in isolated process groups (`internal/engine/procutil/procgroup_*.go`) with escalating pause/cancel signals.
6. Cover flag building, parsing, and lifecycle edge cases in `internal/engine/...` tests.
