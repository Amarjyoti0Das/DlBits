---
name: charm-tui-change
description: Use when changing Bubble Tea keybindings, views, modals, layout, or mouse hit-testing
---

# TUI Changes

Read [`.agents/DESIGN.md`](../../DESIGN.md) for theme, canonical label, and layout rules.

## Checklist

1. Keep `internal/tui` flat (theme palettes in `theme.go` backed by `core.ThemeFor`, no hardcoded `lipgloss.Color(`, viewport helpers in `geometry.go`).
2. Update state/dispatch across `model.go`, `types.go`, `update.go`, `update_actions.go`, `update_inputs.go`, `update_messages.go`, and `commands.go`.
3. Keep views (`view.go`, `view_chrome.go`, `view_actions.go`, `view_table.go`, `view_table_row.go`, `view_inspector.go`, `styles.go`, `widgets.go`, `text.go`) aligned with `dashboard_layout.go`, `geometry.go`, `modal_bounds.go`, and `mouse.go` hit-testing (no direct `render*Modal(` calls in `mouse.go`).
4. Update modals in `modal_add*.go`, `modal_settings*.go`, `modal_dialogs.go`, `modal_formats.go`, and `modal_palette.go`.
5. Reuse `core.ShortID` and canonical tab/status labels; mirror user-facing changes in the Flutter GUI and `README.md`.
6. Cover behavior in `internal/tui/*_test.go`.

## Sync & Verify

1. Run `gofmt -w . && ./scripts/verify.sh`.
