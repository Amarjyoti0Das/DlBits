# AGENTS.md

Entrypoint for AI coding agents and contributors working in **DlBits**.

## Guidance & Routing

Read [`.agents/GUIDE.md`](.agents/GUIDE.md) before editing, then load only the domain guide(s) and skill(s) for your task.

## Engineering Invariants

Rules tagged `entry/hygiene enforces` are machine-checked; follow the rest by review without waiting for a failing check.

- **Single download engine (`aria2c` only):** `aria2c` is the one and only downloader in DlBits. Tools like `yt-dlp` must only probe metadata and resolve direct stream URLs/headers to hand over to `aria2c` (with `ffmpeg` for post-download merging). Never add alternative download engines or subprocess downloaders.
- **Separation of concerns:** Keep pure logic/constants (`internal/core`), file helpers (`internal/fsutil`), persistence (`internal/storage`), engines (`internal/engine/`), application orchestration (`internal/app`), HTTP + SSE API (`internal/server`), daemon lifecycle (`internal/daemon`), TUI (`internal/tui`), CLI (`internal/cli`), and entrypoints (`entry/`) strictly layered (`entry/hygiene` enforces acyclic boundaries and pure stdlib in `internal/core`). Keep each file, package, and widget focused on a single cohesive responsibility.
- **Minimalism & hygiene:** Remove dead code, unused files, and empty directories (`entry/hygiene` enforces empty dirs).
- **No unrequested dependencies:** Keep `go.mod`, `flutter/pubspec.yaml`, and [`deps.json`](deps.json) minimal; never add third-party dependencies unless asked (`entry/hygiene` enforces approved `go.mod` direct deps, zero third-party Flutter runtime deps, approved `flutter_dev_deps`, and version pins).
- **No code comments:** Never add inline, block, HTML, shell, PowerShell, or doc comments in source, scripts, styles, or tests; only `//go:` directives and line-1 shell shebangs are allowed (`entry/hygiene` enforces).
- **No em dashes:** Never use em dashes in code, prose, or docs; use `-`, `,`, `:`, `;`, or `()` (`entry/hygiene` enforces).
- **ASCII only:** Use ASCII text in all tracked text files, using `\uXXXX` escapes in code string/rune literals when Unicode UI glyphs are needed; avoid HTML entities, control chars, CRLF, and invalid UTF-8 (`entry/hygiene` enforces).
- **Simplicity first & zero hardcoding:** Reference single sources of truth (`openapi.json` via `make gen-api` / `entry/apigen`, `internal/core/themes.json`, `internal/core/labels.go`, `internal/core/protocol.go`, `flutter/lib/core/labels.dart`, `flutter/lib/core/protocol.dart`, `deps.json`, `core.ClassifyInput`, `core.ShortID`, `core.IsLoopbackHost`), Flutter design tokens (see [`.agents/DESIGN.md`](.agents/DESIGN.md)), and shared widgets so changes propagate everywhere. Prefer flat packages and direct imports over thin wrappers or barrels.
- **No import-time side effects & explicit config:** Never mutate filesystem, env, network, processes, or checked-in config during import, build, or test; no `init()` outside tests (`entry/hygiene` enforces).
- **Modern stable features:** Use stable Go, Dart/Flutter, and toolchain features; no experimental flags.
- **Safe dynamic lookups:** Guard dynamic map lookups with comma-ok checks or safe primitives.
- **TUI is primary & cross-client parity:** Align TUI, API, Web UI, desktop GUI, and Android GUI workflows, labels, search fields, and semantics in the same task.
- **Required tests only:** Cover non-trivial pure logic, safety invariants, and core end-to-end flows. Avoid duplicate tests and brittle UI implementation assertions.
- **Synchronized docs:** Keep `AGENTS.md`, `.agents/`, and `README.md` aligned when architecture, commands, endpoints, config, tokens, or conventions change; always write `README.md` in a natural, humanized tone.

## Verification & Delivery

- **Pre-finish gate:** Run `gofmt -w . && ./scripts/verify.sh` (plus `make check` when `flutter/` changed); use `go run ./entry/hygiene && go test ./<pkg>/...` for the fast loop.
- **Commit suggestion:** Include a concise `<type>: <summary>` commit message suggestion after modifying files.

## Safety

- Never run release/publish commands, `git push`, or destructive git commands unless explicitly asked.
- Never commit secrets or runtime state, and never hand-edit gitignored generated `flutter/<platform>` projects (edit `scripts/app_bootstrap.sh` and `scripts/bootstrap/` instead).
