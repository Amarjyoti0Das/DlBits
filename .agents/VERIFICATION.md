# DlBits Verification, Build & Safety

Automated checks, build commands, and CI release pipeline. See [AGENTS.md](../AGENTS.md) for core invariants and [`deps.json`](../deps.json) for pinned versions.

## Verification Commands

| Gate | Command | What It Runs |
| --- | --- | --- |
| Fast loop | `go run ./entry/hygiene && go test ./<pkg>/...` | Invariant checks and targeted package tests. |
| Full Go gate | `gofmt -w . && ./scripts/verify.sh` | `gofmt -l .`, `bash -n scripts/*.sh scripts/bootstrap/*.sh`, `go vet ./...`, optional `golangci-lint run` (via `.golangci.yml`), `go run ./entry/apigen --check`, `go run ./entry/hygiene`, `go test -race ./...`, and temp-dir `go build ./...`. |
| Flutter GUI gate | `make check` | `flutter pub get`, `flutter analyze --no-pub`, and `flutter test --no-pub` (run when `flutter/` changes). |

## What `entry/hygiene` Checks

Scans tracked text files while skipping `.gitignore` directories:
- **Text hygiene:** ASCII-only text, valid UTF-8, LF line endings, no control chars (besides tab/LF), no em dashes, and no HTML entities across tracked text files (`.go`, `.dart`, `.ts`, `.tsx`, `.js`, `.css`, `.kt`, `.md`, `.json`, `.sh`, `.ps1`, `.txt`, `.html`, `.xml`, `.yml`, `.yaml`, `.iss`).
- **Forbidden syntax:** No code comments across Go (except `//go:` directives), Dart, TS/JS, CSS, Kotlin, shell (line-1 shebang allowed), PowerShell, or HTML, and no `init()` outside Go tests.
- **Deps & structure:** Approved `go.mod` direct deps (`go_direct_deps`), zero third-party `flutter/pubspec.yaml` runtime deps, approved `flutter/pubspec.yaml` dev deps (`flutter_dev_deps`), matching `go.mod` / `flutter/pubspec.yaml` / `entry/dlbits/main.go` / `scripts/bootstrap/windows/installer.iss` versions from `deps.json`, strict JSON, zero empty directories, and byte-identical theme palettes (`internal/core/themes.json` and `flutter/assets/themes.json`).
- **SSOT & boundaries:** Acyclic import boundaries per [ARCHITECTURE.md](ARCHITECTURE.md), format-resilient app-identity parity (`deps.json` <-> Go/Dart/scripts), bidirectional Go/Dart protocol and canonical label parity, raw `/api/v*` literal guards across Go/Dart/Kotlin, classifier set parity (`internal/core/classify.go` <-> `flutter/lib/core/source_classifier.dart`), cross-language parity (non-silent Go/Dart config limits & `YtDlpMaxAgeDays`, Go/Dart/Kotlin byte units `KiB`-`EiB`, `themes.json` preset keys in Dart), Dart token/radii/dropdown guards, TUI guards (no hardcoded `lipgloss.Color(`, drifted search hint, fetching formats string, or direct `render*Modal(` calls in `mouse.go`), valid relative Markdown links, and valid `.agents/skills/*/SKILL.md` frontmatter and routing links in [GUIDE.md](GUIDE.md).

## Build Targets (`Makefile`)

| Target | Purpose |
| --- | --- |
| `make help` | Prints available `Makefile` targets and defaults. |
| `make` / `make tui` | Builds `dlbits` (`CGO_ENABLED=0`, stripped) and creates the `dlb` symlink/shim alias in `bin/tui/<GOOS>/<GOARCH>/`. |
| `make tui-all` | Builds all 3 TUI targets (`linux/amd64`, `darwin/arm64`, `windows/amd64`) into `bin/tui/<os>/<arch>/`. |
| `make run` | Runs `dlbits` directly from source (`go run ./entry/dlbits`). |
| `make test` | Runs `go test -race ./...`. |
| `make install` | Builds and installs native `dlbits` and creates the `dlb` symlink/shim alias in `$INSTALL_DIR`, `$GOBIN`, or `~/.local/bin` (`$GOPATH/bin` on Windows), warning if the directory is not in `PATH`. |
| `make uninstall` | Removes `dlbits` and `dlb` from the resolved install directory. |
| `make setup PLATFORM=<base\|android\|linux\|all>` | Installs missing Go, runtime, and GUI dependencies on Linux using `deps.json` (`scripts/app_setup.sh`), exposing toolchains via `/etc/profile.d/dlbits-dev.sh`, `/usr/local/bin` symlinks, and `~/.bashrc`. |
| `make bootstrap [PLATFORM=<android\|linux\|windows\|all>]` | Creates missing `flutter/<platform>` native projects and copies tracked Kotlin/icon templates from `scripts/bootstrap/`. |
| `make doctor` | Runs `scripts/doctor.sh` to check installed toolchains and versions against `deps.json`. |
| `make gen-api` | Regenerates Go and Dart protocol files from `openapi.json` via `entry/apigen`. |
| `make gui [PLATFORM=<linux\|windows\|android>] [ARCH=<amd64\|arm64>]` | Builds a release GUI artifact locally under `flutter/build/` via `scripts/build_gui.sh` (auto-detects host `PLATFORM` and default `ARCH`; Linux outputs an `.AppImage`). Shorthands: `make gui-linux`, `make gui-windows`, `make gui-android`, `make gui-android-arm64`, `make gui-android-amd64`. |
| `make check` / `make verify` / `make check-all` | Flutter gate, Go gate, or both sequentially. |
| `make clean` | Removes `bin/` (override output root with `OUT_DIR`). |
| `make clean-flutter` | Removes generated/gitignored Flutter files under `flutter/`. |
| `make clean-all` | Runs `clean` and `clean-flutter`. |

Shared shell helpers (`deps.json` lookups, TLS 1.2+ `curl`, and Android NDK discovery) live in `scripts/lib.sh`.

## CI, Promotion & Release Pipeline

```text
dev (pipeline.yml)
  -> push-test.yml (manual) -> test (test-build.yml)
                                 -> promote-main.yml (manual) -> main / v* tag (release.yml)

Both test-build.yml and release.yml call _build.yml (reusable).
Go, Flutter, Java, and Gradle cache setup is shared via .github/actions/setup-toolchains/action.yml.
```

| Workflow | Trigger | Summary |
| --- | --- | --- |
| [`pipeline.yml`](../.github/workflows/pipeline.yml) | `push` / `pull_request` to `dev`, `workflow_dispatch` | Runs `verify-tui` (`./scripts/verify.sh`) and `verify-gui` (`make SHELL=bash check` on `ubuntu-26.04`). |
| [`push-test.yml`](../.github/workflows/push-test.yml) | Manual `workflow_dispatch` on `dev` | Force-pushes the current `dev` commit to `origin/test` and dispatches `test-build.yml` (since `GITHUB_TOKEN` pushes do not trigger `on: push`). |
| [`_build.yml`](../.github/workflows/_build.yml) | Reusable `workflow_call` | Shared `verify-tui` (`ubuntu-26.04` `./scripts/verify.sh`) -> TUI (`linux`/`windows` `amd64`, `darwin` `arm64`), and `verify-gui` (`ubuntu-26.04` `make SHELL=bash check`) -> GUI (Linux `amd64` AppImage, Android `arm64` APK, Windows `amd64` Inno Setup `.exe`) build workflow. |
| [`test-build.yml`](../.github/workflows/test-build.yml) | `push` to `test`, `workflow_dispatch` | Read-only (`contents: read`): resolves version/SHA in `prepare` and calls `_build.yml` (`artifact_prefix: test-`, 7-day retention). |
| [`promote-main.yml`](../.github/workflows/promote-main.yml) | Manual `workflow_dispatch` on `test` | Verifies a passing `test-build.yml` run for the `test` commit, fast-forwards `origin/main` to `test`, and dispatches `release.yml` with `commit_sha` and `test_run_id`. |
| [`release.yml`](../.github/workflows/release.yml) | `push` to `main`, `v*` tags, `workflow_dispatch` | Resolves `tag`/`version` and validates `test_run_id` in `prepare`, runs `_build.yml` when not promoting verified artifacts, generates `checksums.txt`, updates the `v<version>` tag on `main` only after artifacts succeed, and publishes the GitHub Release (`--clobber`). |

[`.github/dependabot.yml`](../.github/dependabot.yml) targets `dev` for weekly grouped `gomod`, `pub`, and `github-actions` updates.
