---
name: tui-change
description: Use when changing Charm v2 TUI components, modals, layout hit-testing, or keybindings
---

# TUI Change

1. Keep `internal/tui` strictly a client of `internal/client` over Delta SSE (never import `internal/app`, `internal/server`, `internal/engine`, or `internal/storage`; `.golangci.yml` enforces this).
2. Register interactive mouse targets inside `View()` using `layout.HitMap` (`internal/tui/layout/rects.go`) instead of duplicating coordinate math.
3. Reuse `components.JobCache` (`internal/tui/components/table.go`) for memoized filtering/sorting and drive tab badges from server-provided `core.TabCounts`.
4. Implement overlays via the `modals.Modal` interface on `modals.Stack` (`internal/tui/modals/modal.go`).
5. Derive styles from `theme.For` (`internal/tui/theme/theme.go`) backed by `core.ThemeFor`.
6. Use `tea.View` properties (`AltScreen`, `MouseMode`, `WindowTitle`) and handle async work via `tea.Cmd` (never block inside `Update()`).
7. Add focused tests in `internal/tui/tui_test.go` and run `go test -race ./internal/tui/...`.
