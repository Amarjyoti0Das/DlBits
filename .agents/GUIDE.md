# GUIDE.md

Guidance hub for **DlBits**. Load only the guide(s) and skill(s) relevant to your task; see [`README.md`](../README.md) for user setup and keybindings.

## Task Routing

| Task Scope | Domain Guide | Progressive Skill |
| :--- | :--- | :--- |
| Package layout, boundaries, config paths, versions | [`ARCHITECTURE.md`](ARCHITECTURE.md) | None |
| `aria2c` downloader, `yt-dlp` resolver, signals | [`RUNTIME.md`](RUNTIME.md) | [`engine-contracts`](skills/engine-contracts/SKILL.md) |
| `/api/v1` HTTP + SSE, auth, OpenAPI codegen | [`RUNTIME.md`](RUNTIME.md) | [`add-api-endpoint`](skills/add-api-endpoint/SKILL.md) |
| Config field across core, TUI, API, GUI | [`ARCHITECTURE.md`](ARCHITECTURE.md) | [`add-config-field`](skills/add-config-field/SKILL.md) |
| Themes, labels, design tokens, embedded Web UI | [`DESIGN.md`](DESIGN.md) | None |
| TUI keybindings, views, modals, mouse | [`DESIGN.md`](DESIGN.md) | [`charm-tui-change`](skills/charm-tui-change/SKILL.md) |
| Flutter GUI under `flutter/` | [`DESIGN.md`](DESIGN.md) | [`flutter-gui-change`](skills/flutter-gui-change/SKILL.md) |
| Go and Dart tests | [`VERIFICATION.md`](VERIFICATION.md) | [`testing-strategy`](skills/testing-strategy/SKILL.md) |
| Hygiene rules, builds, release CI | [`VERIFICATION.md`](VERIFICATION.md) | None |

## Stack Summary

- **Core, TUI & Daemon:** Go module `github.com/Amarjyoti0Das/DlBits` (`dlbits` binary + `dlb` alias), Bubble Tea/Lip Gloss TUI, stdlib `net/http` `/api/v1` + SSE server, pure-Go SQLite WAL storage (`modernc.org/sqlite`), managed `aria2c` (sole downloader), and `yt-dlp` stream resolver with `ffmpeg` post-download merge.
- **API & Codegen:** Canonical OpenAPI 3.1 spec at `openapi.json` with stdlib generator `entry/apigen` emitting Go and Dart protocol code and `x-dlbits-gen` DTOs.
- **Flutter GUI & Bootstrap:** Zero-third-party-runtime-dep Flutter desktop/Android GUI under `flutter/` with generated native dirs bootstrapped from `scripts/bootstrap/`.
- **Browser Extension & Hygiene:** Manifest V3 extension under `browser/` using Native Messaging; stdlib invariant checker at `entry/hygiene`.
- **CI & Releases:** GitHub Actions workflows under `.github/workflows/` (`pipeline.yml`, `push-test.yml`, `test-build.yml`, `_build.yml`, `promote-main.yml`, `release.yml`) with shared toolchain setup in `.github/actions/setup-toolchains/`.

## Commands

| Command | Purpose |
| :--- | :--- |
| `go run ./entry/hygiene && go test ./<pkg>/...` | Fast loop: invariant checks and targeted Go package tests |
| `gofmt -w . && ./scripts/verify.sh` | Full Go gate: formatting, shell syntax, `go vet`, `apigen --check`, hygiene, `go test -race ./...`, and `go build ./...` |
| `make gen-api` | Regenerate Go and Dart protocol files from `openapi.json` via `entry/apigen` |
| `make check` | Flutter GUI gate: `flutter pub get`, `flutter analyze --no-pub`, and `flutter test --no-pub` |
| `make check-all` | Run both Go and Flutter verification gates sequentially |
| `make` / `make tui` | Build native `dlbits` and `dlb` alias under `bin/tui/<GOOS>/<GOARCH>/` |
| `make install` / `make uninstall` | Install or remove native `dlbits` and `dlb` |
| `make doctor` | Check installed toolchains and versions against `deps.json` |
| `make bootstrap` | Generate missing `flutter/<platform>` projects and copy `scripts/bootstrap/` templates |
| `make gui` | Build release GUI artifact under `flutter/build/` (`gui-linux`, `gui-windows`, `gui-android`) |
