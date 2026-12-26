# AGENTS.md

Entrypoint for AI coding agents and contributors working in **DlBits**.

## Guidance & Routing

Read [`.agents/GUIDE.md`](.agents/GUIDE.md) before editing, then load only the domain guide(s) and skill(s) for your task.

## Engineering Invariants

Rules tagged `verify.sh enforces` are machine-checked; follow the rest by review without waiting for a failing check.

- **Separation of concerns:** Keep pure core (`internal/core`), storage (`internal/storage`), engines (`internal/engine/{aria2,builtin,ytdlp,procutil}`), orchestrator (`internal/app`), server (`internal/server`), daemon (`internal/daemon`), client (`internal/client`), CLI (`internal/cli`), TUI (`internal/tui`), and Flutter GUI (`app/`) strictly layered (`.golangci.yml` `depguard` and `verify.sh` enforce acyclic boundaries and zero OS/FS/network I/O in `internal/core`).
- **Daemon-first single instance:** `dlbits` CLI, Charm TUI, and Flutter GUI are equal clients speaking `/api/v1` + Delta SSE over Unix socket (`0600`), loopback TCP, or TLS with per-launch Bearer auth. `dlb` is a symlink/copy alias resolved via `os.Args[0]`.
- **Single source of truth for API & themes:** Edit `api/openapi.yaml` and `internal/core/themes.json`, then run `go run ./cmd/genapi` (`verify.sh` enforces drift checks across `internal/api/gen/types.go`, `app/lib/api/gen/{models,client}.dart`, and `app/assets/themes.json`).
- **Immutable JobID & safe file ownership:** Assign a permanent ULID `JobID` at creation and store mutable backend handles in `EngineRef`. Delete `job.Dir` only when `job.Spec.OwnsDir` is true.
- **Minimalism & hygiene:** Remove dead code, unused files, and empty directories (`golangci-lint` and `flutter analyze` enforce unused/static checks).
- **No unrequested dependencies:** Keep `go.mod` and `app/pubspec.yaml` minimal and pinned in `deps.json`; never add packages unless asked.
- **No em dashes in prose/docs:** Use `-`, `,`, `:`, `;`, or `()` instead.
- **Clear documentation comments:** Keep code self-explanatory; add concise GoDoc on exported APIs and brief comments only to explain non-obvious invariants.
- **Modern stable features:** Use stable Go (`1.26.0`), Flutter (`3.50.4`), Dart (`3.14.4`), and SQLite WAL features; no experimental flags.
- **Required tests only:** Test non-trivial pure logic, storage durability/safety, engine contracts, actor scheduling/concurrency, API/SSE auth & replay, TUI hit-testing/modals, and Flutter state/shell transitions; skip duplicates.
- **Synchronized docs:** Keep `AGENTS.md`, `.agents/`, `README.md`, and `api/openapi.yaml` aligned when architecture, commands, routes, config fields, or conventions change (see `.agents/ARCHITECTURE.md`).

## Verification & Delivery

- **Generate API bindings:** `go run ./cmd/genapi`
- **Fast loop:** `go test -race ./<pkg>/...` (or `cd app && flutter analyze --no-pub && flutter test --no-pub`)
- **Pre-finish gate:** `gofmt -w . && ./scripts/verify.sh` (runs `gofmt`, `genapi --check`, `golangci-lint`, `go test -race ./...`, temp-dir `go build ./...`, `flutter analyze`, and `flutter test` without mutating `$GOPATH/bin`)
- **Cross-compile release TUI targets:** `GOTOOLCHAIN=auto make tui-all`
- **Commit suggestion:** Include a concise commit message suggestion after modifying files.

## Safety

- Never run `git push`, release commands, or destructive git commands unless explicitly asked.
- Never commit `.env*`, keystores, tokens, or secrets.
- Never hand-edit generated files or build caches (`internal/api/gen/`, `app/lib/api/gen/`, `app/assets/themes.json`, `dist/`, `app/build/`, `app/.dart_tool/`, `app/android/.gradle/`, `app/android/local.properties`, `app/linux/flutter/ephemeral/`, `app/windows/flutter/ephemeral/`).
