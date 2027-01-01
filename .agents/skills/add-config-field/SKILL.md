---
name: add-config-field
description: Use when adding or changing a user configuration field across core, TUI, API, GUI, and docs
---

# Add or Change a Config Field

Read [`.agents/ARCHITECTURE.md`](../../ARCHITECTURE.md) and [`.agents/RUNTIME.md`](../../RUNTIME.md) for config layering and non-loopback security rules.

## Checklist

1. Add the field, JSON tag, default, and validation rule in `internal/core/config.go` (and constants in `internal/core/types.go`). Reject control chars and validate ranges/URLs. If the OpenAPI config schema changes, update `openapi.json` and run `make gen-api`.
2. If the field is a filesystem path, secret, or privileged option, enforce masking or non-loopback confinement in `internal/server/handlers.go` (see `.agents/RUNTIME.md`).
3. Wire session overrides or runtime application in `internal/app/config.go`, `internal/app/manager.go`, and the relevant engine (`internal/engine/aria2/options.go`, `internal/engine/builtin/`, or `internal/engine/ytdlp/args.go`).
4. Add or update the field in the TUI settings modal (`internal/tui/modal_settings.go`, `modal_settings_submit.go`, `modal_settings_view.go`).
5. Mirror the field and any config limits in `flutter/lib/api/models_config.dart` (`entry/hygiene` enforces Go/Dart config-limit parity) and update the settings UI (`flutter/lib/ui/screens/settings/`).
6. Update `internal/core/core_test.go`, `internal/app/config_test.go`, `internal/tui/modal_settings_test.go`, and `flutter/test/api/models_test.dart`.

## Sync & Verify

1. Document the field in `README.md` (and `.agents/RUNTIME.md` if security or runtime behavior changed).
2. Run `gofmt -w . && ./scripts/verify.sh` and `make check`.
