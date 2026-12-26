# DlBits Verification, Build & Safety

Automated checks, build commands, and CI release pipeline. See [AGENTS.md](../AGENTS.md) for invariants and [`deps.json`](../deps.json) for pinned versions.

## Verification Commands

| Gate | Command | What It Runs |
| --- | --- | --- |
| Generate bindings | `go run ./cmd/genapi` | Generates `internal/api/gen/types.go`, `app/lib/api/gen/{models,client}.dart`, and `app/assets/themes.json` from `api/openapi.yaml` and `internal/core/themes.json`. |
| Fast loop | `go test -race ./<pkg>/...` | Targeted Go package tests with race detector. |
| Full gate | `gofmt -w . && ./scripts/verify.sh` | `gofmt -l .`, `go run ./cmd/genapi --check`, `golangci-lint run ./...`, `go test -race ./...`, temp-dir `go build ./...`, and `flutter analyze --no-pub && flutter test --no-pub`. Never mutates `$GOPATH/bin`. |
| Flutter only | `make check` | `flutter pub get`, `flutter analyze --no-pub`, `flutter test --no-pub`. |

## Testing Principles

- Test pure core logic, storage durability/safety (`OwnsDir`, quarantine backups, locks), engine contracts, actor scheduling/concurrency, API/SSE auth & replay, TUI `HitMap`/modals/cache, and Flutter state/shell transitions; skip duplicates.
- Use `t.TempDir()`, `httptest.NewServer`, and channel/event synchronization over long fixed sleeps.
- Protect shared fake state with mutexes so `-race` stays clean.
- Prefer table-driven tests for multi-case pure functions.

## Build Targets (`Makefile`)

| Target | Purpose |
| --- | --- |
| `make` / `make tui` | Builds `dlbits` (`CGO_ENABLED=0`, stripped) and `dlb` symlink (Unix) / copy (Windows) into `dist/tui/<GOOS>/<GOARCH>/`. |
| `make tui-all` | Cross-compiles release TUI targets (`linux/amd64`, `darwin/arm64`, `windows/amd64`). |
| `make install` | Installs `dlbits` into `$GOPATH/bin` and creates `dlb` symlink. |
| `make gen` | Runs `go run ./cmd/genapi`. |
| `make lint` | Runs `golangci-lint run ./...`. |
| `make verify` | Runs `gofmt -w . && ./scripts/verify.sh`. |
| `make clean` | Removes `dist/`. |

## CI, Promotion & Release Pipeline

All workflow jobs run on `ubuntu-latest` (or `windows-2022`/`windows-latest` for Windows jobs) with `timeout-minutes: 30`.

```text
dev (pipeline.yml)
  -> push-test.yml (manual) -> test (test-build.yml)
                                 -> promote-main.yml (manual) -> main / v* tag (release.yml)

Both test-build.yml and release.yml call _build.yml (reusable).
```

| Workflow | Trigger | Summary |
| --- | --- | --- |
| [`pipeline.yml`](../.github/workflows/pipeline.yml) | `push` / `pull_request` to `dev`, `workflow_dispatch` | Sets up Go `1.26.0`, `golangci-lint` (`latest`), Flutter, and runs `./scripts/verify.sh`. |
| [`push-test.yml`](../.github/workflows/push-test.yml) | Manual `workflow_dispatch` on `dev` | Force-pushes `dev` to `origin/test` and dispatches `test-build.yml`. |
| [`_build.yml`](../.github/workflows/_build.yml) | Reusable `workflow_call` | Builds TUI (`linux/amd64`, `darwin/arm64`, `windows/amd64` -> `dlbits-tui_*`) and GUI (`linux/amd64` AppImage, `android/arm64` APK, `windows/amd64` Inno Setup `.exe` -> `dlbits-gui_*`). |
| [`test-build.yml`](../.github/workflows/test-build.yml) | `push` to `test`, `workflow_dispatch` | Runs `verify-go`, `test-go-platforms` (`windows-latest`), and calls `_build.yml` with `artifact_prefix: test-` (7-day retention). |
| [`promote-main.yml`](../.github/workflows/promote-main.yml) | Manual `workflow_dispatch` on `test` | Verifies passing `test-build.yml`, fast-forwards `origin/main` to `test`, and dispatches `release.yml`. |
| [`release.yml`](../.github/workflows/release.yml) | `push` to `main`, `v*` tags, `workflow_dispatch` | Generates deterministic `checksums.txt`, SLSA build provenance attestations (`actions/attest-build-provenance@v2`), compact OS-grouped Markdown download tables, Quick Install & Verify instructions, auto-detected `--prerelease`, and categorized changelog via [`.github/release.yml`](../.github/release.yml). |
