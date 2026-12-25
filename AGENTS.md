# AGENTS.md

Entrypoint for contributors and AI coding agents working in **DlBits**.

Read [`.agents/GUIDE.md`](.agents/GUIDE.md) first, then open only the guide or skill for your task. Keep docs synchronized with code.

## Core Invariants

Invariants tagged `[enforced]` are checked automatically by `cmd/hygiene` in `./scripts/verify.sh`.

- **Strict layer isolation `[enforced]`:** `internal/core` stays pure stdlib with zero external I/O and acyclic imports across all packages.
- **Zero comments & clean text `[enforced]`:** No Go comments (except `//go:embed` and `//go:build` directives), shell comments (line-1 shebang allowed), PowerShell comments, HTML comments, `init()` outside tests, em dashes, HTML entities, control chars, CRLF, or invalid UTF-8.
- **Minimal dependencies `[enforced]`:** Approved `go.mod` direct deps and pinned toolchain/app versions live in [`deps.json`](deps.json). Never add third-party dependencies unless asked.
- **Simplicity first & zero hardcoding:** Never hardcode colors, radii, labels, versions, or duplicated constants. Always reference single sources of truth (`internal/core/themes.json`, `deps.json`, `DlBitsRadii`, `DlBitsSemanticColors`, `DlBitsMotion`, `core.ClassifyInput`, `core.ShortID`, `core.IsLoopbackHost`) and shared widgets so changes propagate everywhere. Prefer flat packages and direct imports over thin wrappers or barrels.
- **No import-time side effects & explicit config:** Never mutate filesystem, env, network, processes, or checked-in config during import, build, or test.
- **Safe dynamic lookups:** Guard dynamic map lookups with comma-ok checks or safe primitives.
- **TUI is primary; keep cross-client parity:** Align TUI, API, desktop GUI, and Android GUI workflows, labels, search fields, and semantics in the same task.
- **High-signal tests only:** Cover non-trivial pure logic, safety invariants, and core end-to-end flows. Avoid duplicate tests and brittle UI implementation assertions.

## Verification & Safety

- **Fast loop:** `go run ./cmd/hygiene && go test ./<pkg>/...`
- **Pre-finish gate:** `gofmt -w . && ./scripts/verify.sh` (plus `make check` when `app/` changed)
- **Commit suggestion:** End with `<type>: <summary>`.
- Never run release/publish commands, `git push`, or destructive git commands unless asked. Never commit secrets/runtime state or hand-edit gitignored generated `app/<platform>` projects (edit `scripts/app_bootstrap.sh` and `scripts/bootstrap/` instead).
