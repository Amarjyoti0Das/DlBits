---
name: flutter-gui
description: Use when changing Flutter GUI screens, dialogs, widgets, state, or API client code under app/
---

# Flutter GUI Changes

1. Keep `app/pubspec.yaml` free of unrequested third-party runtime dependencies.
2. Update API calls in `app/lib/api/client.dart`, models in `app/lib/api/models_config.dart` / `app/lib/api/models_download.dart`, and state in `app/lib/state/controller.dart` / `controller_sse.dart`.
3. Reuse server-side contracts (`GET /api/v1/themes`, `POST /api/v1/classify`, structured `is_merging` / `merge_progress`) and mirror `core.ShortID` and TUI labels (`Running`, `Pending`, `Completed`, `Failed`, `Clear`).
4. Always use centralized theme and layout tokens (`DlBitsRadii`, `DlBitsSemanticColors`, `DlBitsMotion`, `Theme.of(context).colorScheme` / `textTheme`) and shared widgets across desktop, mobile/Android, and dialogs so updates in one place propagate everywhere.
5. Never allow layout shifts during task state transitions or live metric updates: reserve fixed slots/min-widths for action buttons, percentage labels, speed pills, count badges, and stat tiles, and use `FontFeature.tabularFigures()` for live numbers.
6. Never hand-edit gitignored `app/<platform>` native directories; edit `scripts/app_bootstrap.sh` and `scripts/bootstrap/android/*.kt` instead.
7. Update focused tests under `app/test/` covering behavior rather than internal layout widgets.
8. Run `make check` after editing anything under `app/`.
