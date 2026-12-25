---
name: add-config-field
description: Use when adding or changing a user configuration field across core, TUI, API, GUI, and docs
---

# Add or Change a Config Field

1. Add the field, JSON tag, default, and validation rule in `internal/core/config.go` (and constants in `internal/core/types.go`). Reject control chars and validate ranges/URLs.
2. Wire session overrides or runtime application in `internal/app/config.go`, `internal/app/manager.go`, and the relevant engine (`internal/engine/aria2/options.go`, `internal/engine/builtin/`, or `internal/engine/ytdlp/args.go`).
3. Add or update the field in the TUI settings modal (`internal/tui/modal_settings.go`, `modal_settings_submit.go`, `modal_settings_view.go`).
4. Mirror the field in `app/lib/api/models_config.dart` and the settings UI (`app/lib/ui/screens/settings/`).
5. Update `internal/core/core_test.go`, `internal/app/config_test.go`, `internal/tui/tui_modal_settings_test.go`, and `app/test/api/models_test.dart`.
6. Document the field in `README.md`.
