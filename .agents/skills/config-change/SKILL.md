---
name: config-change
description: Use when adding or changing a user configuration field in config.toml, ConfigPatch, API, or clients
---

# Config Field Change

1. Add the field (`json` and `toml` tags), default in `DefaultConfig`, normalization in `NormalizeConfig`, validation in `ValidateConfig` (reject control characters; check bounds/URLs), and pointer field in `ConfigPatch` / `ApplyConfigPatch` inside `internal/core/config.go`.
2. If the field bounds or defaults are shared with clients, update `components.bounds` in `api/openapi.yaml` and run `go run ./cmd/genapi`.
3. Apply runtime updates live inside `Actor.UpdateConfig` (`internal/app/actor.go`) and forward to engines (`internal/engine/aria2/options.go`, `internal/engine/builtin/engine.go`, `internal/engine/ytdlp/engine.go`).
4. Mask any secret field in `Config.MaskSecrets` and support explicit clearing via `ConfigPatch`.
5. Expose the field in CLI (`internal/cli/root.go`), TUI (`internal/tui/`), and/or Flutter GUI (`app/lib/ui/dashboard_shell.dart`, `app/lib/state/ui_prefs_provider.dart` for client-only preferences).
6. Update `internal/core/core_test.go`, `internal/storage/store_test.go`, and `internal/server/server_test.go`.
7. Run `./scripts/verify.sh`.
