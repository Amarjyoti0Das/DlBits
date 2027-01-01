---
name: engine-contracts
description: Use when changing aria2c or yt-dlp flags, resolver contracts, or RPC behavior
---

# Engine Contracts

Read [`.agents/RUNTIME.md`](../../RUNTIME.md) before changing flags, resolution rules, or shutdown behavior.

## Checklist

1. Treat `aria2c` (`internal/engine/aria2`) as the one and only downloader in DlBits; keep it aligned with `internal/engine/driver.go` (`Driver` plus optional `SpeedLimiter`, `Prioritizer`, and `SessionPersister` interfaces).
2. Keep `internal/engine/aria2` bound to loopback with random secret and `--seed-time=0` in managed mode; keep external mode read-only for global options and guarded by `core.IsLoopbackURL` for file deletion.
3. Keep `internal/engine/ytdlp` strictly as a metadata prober, playlist enumerator, direct stream URL/header resolver (`Resolve`), and `ffmpeg` post-download merger (`MergeStreams`); never download media through `yt-dlp` or add alternative download engines.
4. Always pass `--` before user URLs in `yt-dlp` invocations and return an explicit error when only unsupported manifest protocols (HLS/DASH) are available.
5. Keep subprocesses (`probe`, `resolve`, `ffmpeg` merge) in isolated process groups (`internal/engine/procutil/procgroup_*.go`) with context-driven cancellation.
6. Cover stream resolution, header mapping, manifest rejection, and RPC/lifecycle edge cases in `internal/engine/...` tests.

## Sync & Verify

1. Update `.agents/RUNTIME.md` if flags, probes, resolution rules, or shutdown lifecycles changed.
2. Run `gofmt -w . && ./scripts/verify.sh`.
