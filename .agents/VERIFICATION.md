# DlBits Verification, Build & Safety

Automated checks, build commands, and CI release pipeline. See [AGENTS.md](../AGENTS.md) for core invariants and [`deps.json`](../deps.json) for pinned versions.

## Verification Commands

| Gate | Command | What It Runs |
| --- | --- | --- |
| Fast loop | `go run ./cmd/hygiene && go test ./<pkg>/...` | Invariant checks and targeted package tests. |
| Full Go gate | `gofmt -w . && ./scripts/verify.sh` | `gofmt -l .`, `go vet ./...`, `go run ./cmd/hygiene`, `go test -race ./...`, temp-dir `go build ./...`, and `go install ./cmd/dlbits ./cmd/dlb`. |
| Flutter GUI gate | `make check` | `flutter pub get`, `flutter analyze --no-pub`, and `flutter test --no-pub` (run when `app/` changes). |

## What `cmd/hygiene` Checks

Scans tracked text files while skipping `.gitignore` directories:
- **Text hygiene:** Valid UTF-8, LF line endings, no control chars (besides tab/LF), no em dashes, no HTML entities.
- **Forbidden syntax:** No Go comments (except `//go:embed` / `//go:build` directives), shell comments (line-1 shebang allowed), PowerShell comments, HTML comments, or `init()` outside tests.
- **Deps & structure:** Approved `go.mod` direct deps, matching `go.mod` / `app/pubspec.yaml` versions from `deps.json`, strict JSON, zero empty directories, and byte-identical theme palettes (`internal/core/themes.json` and `app/assets/themes.json`).
- **Boundaries & docs:** Acyclic import boundaries per [ARCHITECTURE.md](ARCHITECTURE.md), valid relative Markdown links, and valid `.agents/skills/*/SKILL.md` frontmatter and routing links in [GUIDE.md](GUIDE.md).

## Build Targets (`Makefile`)

| Target | Purpose |
| --- | --- |
| `make` / `make tui` | Builds `dlbits` and `dlb` (`CGO_ENABLED=0`, stripped) into `dist/tui/<GOOS>/<GOARCH>/`. |
| `make tui-all` | Builds all 6 TUI targets (`linux`, `darwin`, `windows` x `amd64`, `arm64`) into `dist/tui/<os>/<arch>/`. |
| `make install` | Installs native `dlbits` and `dlb` into `$GOPATH/bin`. |
| `make setup PLATFORM=<android\|linux\|all>` | Installs missing GUI dependencies on Linux x86_64 using `deps.json`. |
| `make bootstrap` | Creates missing `app/<platform>` native projects and copies tracked Kotlin templates from `scripts/bootstrap/android/`. |
| `make gui PLATFORM=<linux\|windows\|android> ARCH=<amd64\|arm64>` | Builds a release GUI artifact locally into `dist/gui/<platform>/<arch>/` (Linux outputs an `.AppImage`). |
| `make check` / `make verify` | Flutter and Go verification gates. |
| `make clean` | Removes `dist/` (override output root with `OUT_DIR`). |

## CI, Promotion & Release Pipeline

```text
dev (pipeline.yml)
  -> push-test.yml (manual) -> test (test-build.yml)
                                 -> promote-main.yml (manual) -> main / v* tag (release.yml)

Both test-build.yml and release.yml call _build.yml (reusable).
```

| Workflow | Trigger | Summary |
| --- | --- | --- |
| [`pipeline.yml`](../.github/workflows/pipeline.yml) | `push` / `pull_request` to `dev`, `workflow_dispatch` | Runs `verify-go` (`gofmt -l .`, `./scripts/verify.sh`) and `verify-gui` (`make SHELL=bash check` on `ubuntu-24.04`). |
| [`push-test.yml`](../.github/workflows/push-test.yml) | Manual `workflow_dispatch` on `dev` | Force-pushes the current `dev` commit to `origin/test` and dispatches `test-build.yml` (since `GITHUB_TOKEN` pushes do not trigger `on: push`). |
| [`_build.yml`](../.github/workflows/_build.yml) | Reusable `workflow_call` | Shared CLI (`linux`/`darwin`/`windows` x `amd64`/`arm64`) and GUI (Linux AppImage, Android `arm64` APK, Windows Inno Setup `.exe`) build workflow. |
| [`test-build.yml`](../.github/workflows/test-build.yml) | `push` to `test`, `workflow_dispatch` | Read-only (`contents: read`): runs `verify-go`, `test-go-platforms` (`macos-15-intel`, `macos-latest`, `windows-latest`), and calls `_build.yml` with `artifact_prefix: test-` (7-day retention). |
| [`promote-main.yml`](../.github/workflows/promote-main.yml) | Manual `workflow_dispatch` on `test` | Verifies a passing `test-build.yml` run for the `test` commit, fast-forwards `origin/main` to `test`, and dispatches `release.yml` with `commit_sha` and `test_run_id`. |
| [`release.yml`](../.github/workflows/release.yml) | `push` to `main`, `v*` tags, `workflow_dispatch` | Resolves `tag`/`version` (from tag or `deps.json`), skips `verify` when `commit_sha` is verified, skips `build` when `test_run_id` is supplied, updates the `v<version>` tag on `main`, generates `checksums.txt`, and publishes the GitHub Release (`--clobber`). |

[`.github/dependabot.yml`](../.github/dependabot.yml) targets `dev` for weekly grouped `gomod`, `pub`, and `github-actions` updates.
