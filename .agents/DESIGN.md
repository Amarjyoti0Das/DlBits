# DlBits Design System & UI Invariants

Cross-client visual tokens, themes, canonical labels, layout stability, and UI constraints across TUI, Flutter desktop/Android GUI, and embedded Web UI.

## Single Sources of Truth

| Concern | Canonical Source | Consumers / Parity |
| :--- | :--- | :--- |
| Theme palettes | `internal/core/themes.json` | Byte-identical copy at `flutter/assets/themes.json` (`entry/hygiene` enforces); Go loader `core.ThemeFor`; HTTP endpoint `GET /api/v1/themes` |
| UI labels | `internal/core/labels.go` | Bidirectional parity with `flutter/lib/core/labels.dart` (`entry/hygiene` enforces) |
| Input classification | `core.ClassifyInput` | `flutter/lib/core/source_classifier.dart` (`entry/hygiene` enforces set parity) and `POST /api/v1/classify` |
| IDs & formatting | `core.ShortID`, `internal/core/format.go` | `flutter/lib/core/format.dart`; byte units (`KiB`-`EiB`) matched across Go, Dart, and Kotlin (`entry/hygiene` enforces) |
| API protocol | `openapi.json` | Generated via `make gen-api` (`entry/apigen`) into `internal/core/protocol_gen.go` and `flutter/lib/core/protocol_gen.dart` |

- **Cross-client parity:** Keep user-facing actions, status tabs (`Running`, `Pending`, `Completed`, `Failed`), search fields, and theme presets aligned across TUI, Flutter GUI, and embedded Web UI.

## Flutter Design Tokens (`flutter/`)

- **Tokens:** Always use `DlBitsRadii`, `DlBitsSpacing`, `DlBitsIconSizes`, `DlBitsBreakpoints`, `DlBitsSemanticColors`, `DlBitsMotion`, and `Theme.of(context).colorScheme` / `textTheme` instead of raw values (`entry/hygiene` guards radii/token/dropdown usage).
- **Shared widgets:** Reuse shared components across desktop, Android, and dialogs so updates propagate everywhere.
- **Zero layout shifts:** Reserve fixed slots or min-widths for action buttons, percentage labels, speed pills, count badges, and stat tiles so task state transitions and live metric updates never jitter layout.
- **Tabular numerals:** Use `FontFeature.tabularFigures()` for live numeric readouts (speeds, sizes, percentages, ETAs, counts).

## Terminal UI (`internal/tui`)

- **Themes:** Load palettes through `internal/tui/theme.go` backed by `core.ThemeFor`. Never hardcode `lipgloss.Color(` (`entry/hygiene` enforces).
- **Layout & hit-testing:** Keep views (`view*.go`), `dashboard_layout.go`, `geometry.go`, `modal_bounds.go`, and `mouse.go` hit-testing strictly aligned; do not call `render*Modal(` directly in `mouse.go` (`entry/hygiene` enforces).
- **Canonical strings:** Reuse `core.ShortID` and canonical tab/status labels (`Running`, `Pending`, `Completed`, `Failed`, `Clear`); avoid drifted search hints or fetching-formats strings (`entry/hygiene` enforces).

## Embedded Web UI (`internal/server/webui/`)

- **Embedding:** `internal/server/webui/` (`index.html`, `app.js`, `state.js`, `helpers.js`, `render.js`, `inspector.js`, `modals.js`, `api.js`, `protocol_gen.js`, and modular `*.css` files) is embedded directly via `//go:embed webui/*` in `internal/server/webui.go` with no build step.
- **Auth storage:** Store the Bearer token in `sessionStorage` only (never `localStorage` or cookies).
- **CSP compliance:** Keep `internal/server/webui/index.html`, `app.js`, and `styles.css` compatible with the strict `Content-Security-Policy` header set by `internal/server`.
- **Protocol alignment:** Keep `internal/server/webui/app.js` aligned with `/api/v1` routes defined in `openapi.json`.

## Verification

- Go & hygiene gate: `gofmt -w . && ./scripts/verify.sh`
- Flutter gate: `make check` (required whenever `flutter/` changes)
