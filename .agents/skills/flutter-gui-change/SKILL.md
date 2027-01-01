---
name: flutter-gui-change
description: Use when changing Flutter GUI screens, dialogs, widgets, state, or API client code under flutter/
---

# Flutter GUI Changes

Read [`.agents/DESIGN.md`](../../DESIGN.md) for theme tokens, canonical labels, and layout stability rules.

## Checklist

1. Keep `flutter/pubspec.yaml` free of unrequested third-party runtime dependencies.
2. Update API calls in `flutter/lib/api/client.dart`, models in `flutter/lib/api/models_config.dart` / `flutter/lib/api/models_download.dart`, and state in `flutter/lib/state/controller.dart` / `controller_sse.dart`.
3. Reuse server-side contracts (`GET /api/v1/themes`, `POST /api/v1/classify`, structured `is_merging` / `merge_progress`) and mirror `core.ShortID` and TUI labels (`Running`, `Pending`, `Completed`, `Failed`, `Clear`).
4. Use the centralized Flutter design tokens and shared widgets documented in [`.agents/DESIGN.md`](../../DESIGN.md) across desktop, Android, and dialogs so updates propagate everywhere.
5. Follow the zero-layout-shift and tabular-numerals rules in [`.agents/DESIGN.md`](../../DESIGN.md) for task state transitions and live numeric readouts.
6. Never hand-edit gitignored `flutter/<platform>` native directories; edit `scripts/app_bootstrap.sh` and `scripts/bootstrap/android/*.kt` instead.
7. Update focused tests under `flutter/test/` covering behavior rather than internal layout widgets.

## Sync & Verify

1. Run `make check` after editing anything under `flutter/` (and `gofmt -w . && ./scripts/verify.sh` if Go or shared files changed).
