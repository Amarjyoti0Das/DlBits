---
name: add-api-endpoint
description: Use when adding or changing a versioned /api/v1 HTTP or SSE endpoint with full client parity
---

# Add or Change an `/api/v1` Endpoint

1. Add any shared request/response types or pure domain helpers to `internal/core/`.
2. Expose or update methods on `app.Service` and `app.Manager` in `internal/app/`.
3. Register the route in `internal/server/server.go` (`requireMethod`), implement the handler in `internal/server/handlers.go` (strict `decodeJSON`, `core.SanitizeText`, `requireJobID`), and update SSE diffing in `internal/server/events.go` if snapshot fields changed.
4. Keep Bearer auth active on all `/api/v1` routes; use `writeActionError` / `writeError`.
5. Mirror changes in `app/lib/api/client.dart`, `app/lib/api/models_config.dart` / `app/lib/api/models_download.dart`, and `app/lib/state/controller.dart`.
6. Add handler/auth/error tests in `internal/server/server_test.go` and client tests in `app/test/`.
7. Update `.agents/RUNTIME.md` and `README.md`.
