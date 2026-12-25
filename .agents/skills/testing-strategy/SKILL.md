---
name: testing-strategy
description: Use when writing, organizing, or hardening Go and Dart tests in DlBits
---

# Testing Strategy

1. Write tests for pure core logic, security/safety invariants, contract boundaries, and core end-to-end flows. Skip duplicate tests and brittle UI implementation checks.
2. Reuse shared test helpers (`internal/app/fakes_test.go`, `internal/tui/testutil_test.go`, `app/test/support/api_harness.dart`).
3. Use `t.TempDir()`, `httptest.NewServer`, and channel/condition synchronization over long fixed `time.Sleep` calls.
4. Keep Go test files free of comments; encode forbidden literals (e.g., comment markers, em dashes) with string concatenation or escapes when testing `cmd/hygiene`.
5. Prefer table-driven tests for multi-case pure functions.
