---
name: api-change
description: Use when adding or changing a /api/v1 HTTP or Delta SSE endpoint across OpenAPI, Go, and Dart
---

# API or SSE Endpoint Change

1. Update `api/openapi.yaml` and run `go run ./cmd/genapi` so `internal/api/gen/types.go`, `app/lib/api/gen/{models,client}.dart`, and `app/assets/themes.json` stay in sync (never hand-edit generated files).
2. Add pure domain types or validation helpers in `internal/core/`.
3. Expose operations on `app.Service` and implement them in the single-owner actor (`internal/app/actor.go`, emitting `DeltaEvent` with monotonic `Seq` when state changes).
4. Wire routes and handlers in `internal/server/server.go` (using Go method-prefixed patterns, Bearer auth, CORS via `cors.go`, and per-peer loopback checks for local file paths). Update `internal/server/hub.go` if replay/event framing changes.
5. Update Go client methods in `internal/client/client.go` and Flutter state handling in `app/lib/state/downloads_provider.dart` (no redundant post-mutation full reloads when SSE emits the delta).
6. Add focused tests in `internal/server/server_test.go` and `app/test/dlbits_test.dart`.
7. Sync `.agents/RUNTIME.md` and run `./scripts/verify.sh`.
