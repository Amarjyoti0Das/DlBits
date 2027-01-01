---
name: add-api-endpoint
description: Use when adding or changing a versioned /api/v1 HTTP or SSE endpoint with full client parity
---

# Add or Change an `/api/v1` Endpoint

Read [`.agents/RUNTIME.md`](../../RUNTIME.md) and [`.agents/ARCHITECTURE.md`](../../ARCHITECTURE.md) before changing routes, auth, or SSE schemas.

## Checklist

1. Update `openapi.json` with the new or modified route, payload, action, or SSE schema, then run `make gen-api` to regenerate `internal/core/protocol_gen.go` and `flutter/lib/core/protocol_gen.dart` (`./scripts/verify.sh` checks drift with `go run ./entry/apigen --check`).
2. Add any shared request/response types or pure domain helpers to `internal/core/`.
3. Expose or update methods on `app.Service` (or `app.PowerFeaturesService`) and `app.Manager` in `internal/app/`.
4. Register the route in `internal/server/server.go` (`requireMethod`), implement the handler in `internal/server/handlers.go` or `internal/server/handlers_power.go` (strict `decodeJSON`, `core.SanitizeText`, `requireJobID`), and update SSE diffing in `internal/server/events.go` and `internal/server/events_diff.go` if snapshot or event fields changed.
5. Keep Bearer auth active on all `/api/v1` routes; use `writeActionError` / `writeError` and enforce non-loopback confinement where applicable.
6. Mirror changes in `internal/daemon/client*.go`, `flutter/lib/api/client.dart`, `flutter/lib/api/models_config.dart` / `flutter/lib/api/models_download.dart`, `flutter/lib/state/controller.dart`, and `internal/server/webui/` if user-facing.
7. Add handler/auth/error tests in `internal/server/server_test.go` (and `handlers_test.go`, `events_test.go`, `security_test.go` as relevant) plus client tests in `flutter/test/`.

## Sync & Verify

1. Update `.agents/RUNTIME.md` and `README.md`.
2. Run `gofmt -w . && ./scripts/verify.sh` and `make check` (when `flutter/` changed).
