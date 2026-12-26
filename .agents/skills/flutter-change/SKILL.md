---
name: flutter-change
description: Use when changing Flutter Dart UI, Riverpod state, or generated API usage under app/lib/ and app/test/
---

# Flutter Change

1. Use generated `/api/v1` types and client from `app/lib/api/gen/{models,client}.dart` (edit `api/openapi.yaml` and run `go run ./cmd/genapi` instead of hand-editing).
2. Use Riverpod 3 `Notifier` / `NotifierProvider` in `app/lib/state/` (`ui_prefs_provider.dart`, `daemon_launcher_provider.dart`, `downloads_provider.dart`) with granular `.select(...)` subscriptions so progress ticks do not rebuild the full tree.
3. Keep `DashboardShell` (`app/lib/ui/dashboard_shell.dart`) as the single top-level adaptive shell preserving search, tab, sort, and selection state across breakpoints; drive tab badges from server-provided `stats.tabs`.
4. Use server-side `/api/v1/classify` instead of re-implementing classification in Dart; use `formatEta(seconds)` and ULID `shortId` from `app/lib/core/format.dart`.
5. Keep `app/pubspec.yaml` minimal and aligned with Flutter `3.50.4` / Dart `3.14.4` (no unrequested packages).
6. Add focused widget/state tests in `app/test/dlbits_test.dart` and run `cd app && flutter analyze --no-pub && flutter test --no-pub`.
