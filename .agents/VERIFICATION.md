# DlBits Verification, Build & Safety

Automated checks, build commands, and CI release pipeline. See [AGENTS.md](../AGENTS.md) for core invariants and [`deps.json`](../deps.json) for pinned versions.

## Verification Commands

- Fast loop: `go run ./cmd/hygiene && go test ./<pkg>/...`
- Full Go gate: `gofmt -w . && ./scripts/verify.sh`
  - Runs `gofmt -l .`, `go vet ./...`, `go run ./cmd/hygiene`, `go test -race ./...`, temp-dir `go build ./...`, and `go install ./cmd/dlbits ./cmd/dlb`.
- Flutter GUI gate (when `app/` changes): `make check` (`flutter pub get`, `flutter analyze --no-pub`, `flutter test --no-pub`).

## What `cmd/hygiene` Checks

Scans tracked text files while skipping `.gitignore` directories:
- Valid UTF-8, LF line endings, no control chars (besides tab/LF), no em dashes, no HTML entities.
- No Go comments (except `//go:embed` / `//go:build` directives), shell comments (line-1 shebang allowed), PowerShell comments, HTML comments, or `init()` outside tests.
- Approved `go.mod` direct deps and matching `go.mod` / `app/pubspec.yaml` versions from `deps.json`, strict JSON, zero empty directories.
- Acyclic import boundaries per [ARCHITECTURE.md](ARCHITECTURE.md).
- Valid relative Markdown links and valid `.agents/skills/*/SKILL.md` frontmatter + routing links in [GUIDE.md](GUIDE.md).

## Build Targets (`Makefile`)

- `make` / `make tui`: builds `dlbits` and `dlb` (`CGO_ENABLED=0`, stripped) into `dist/tui/<GOOS>/<GOARCH>/`.
- `make tui-all`: builds all 6 TUI targets (`linux`, `darwin`, `windows` x `amd64`, `arm64`) into `dist/tui/<os>/<arch>/`.
- `make install`: installs native `dlbits` and `dlb` into `$GOPATH/bin`.
- `make setup PLATFORM=<android|linux|all>`: installs missing GUI dependencies on Linux x86_64 using `deps.json`.
- `make bootstrap`: creates missing `app/<platform>` native projects and copies tracked Kotlin templates from `scripts/bootstrap/android/`.
- `make gui PLATFORM=<linux|windows|android> ARCH=<amd64|arm64>`: builds a release GUI artifact locally into `dist/gui/<platform>/<arch>/` (Linux outputs an `.AppImage`).
- `make check` / `make verify`: Flutter and Go verification gates.
- `make clean`: removes `dist/` (override output root with `OUT_DIR`).

## CI, Promotion & Release Pipeline (`dev` -> `test` -> `main`)

- [`.github/workflows/pipeline.yml`](../.github/workflows/pipeline.yml) runs on `push` / `pull_request` to `dev` (and `workflow_dispatch`):
  - `verify-go`: `gofmt -l .` and `./scripts/verify.sh`.
  - `verify-gui`: `make SHELL=bash check` on `ubuntu-24.04`.
- [`.github/workflows/push-test.yml`](../.github/workflows/push-test.yml) is a manual `workflow_dispatch` button run from `dev`:
  - Force-pushes the current `dev` commit to `origin/test` and dispatches `test-build.yml` on `test` (since `GITHUB_TOKEN` pushes do not fire `on: push`).
- [`.github/workflows/_build.yml`](../.github/workflows/_build.yml) is the shared reusable (`workflow_call`) build workflow used by both `test-build.yml` and `release.yml`:
  - `cli`: cross-compiles Linux, macOS, and Windows (`amd64`/`arm64`) archives from `dist/tui/<os>/<arch>/`.
  - `gui`: builds Linux (`amd64`/`arm64` AppImage), Android (`arm64` APK), and Windows (`amd64`/`arm64` Inno Setup installer `.exe`) from `dist/gui/<platform>/<arch>/`.
- [`.github/workflows/test-build.yml`](../.github/workflows/test-build.yml) runs on `push` to `test` (and `workflow_dispatch`):
  - Runs `verify-go` (Linux), `test-go-platforms` (`go test -race ./...` on `macos-15-intel` and `macos-latest`, `go test ./...` on `windows-latest`), and calls `_build.yml` with `artifact_prefix: test-` and 7-day retention.
  - Read-only (`contents: read`): uploads downloadable artifacts (`test-cli-dist`, `test-gui-*`) without touching `main`, tags, or GitHub Releases.
- [`.github/workflows/promote-main.yml`](../.github/workflows/promote-main.yml) is a manual `workflow_dispatch` button run from `test`:
  - Verifies a successful `test-build.yml` run exists for the `test` commit, fast-forwards `origin/main` to `test`, and dispatches `release.yml` on `main` with `commit_sha` and `test_run_id`.
- [`.github/workflows/release.yml`](../.github/workflows/release.yml) runs on `push` to `main`, `v*` tags, and `workflow_dispatch` (with optional `commit_sha` and `test_run_id`):
  - `prepare`: verifies `origin/main` matches `commit_sha` when dispatched, and resolves `tag` / `version` (from the tag on `v*` pushes, or `v<deps.json .app.version>` on `main` promotions).
  - `verify`: `gofmt -l .` and `./scripts/verify.sh` (skipped when dispatched with a verified `commit_sha`).
  - `build`: calls `_build.yml` with 90-day artifact retention (skipped when `test_run_id` is provided).
  - `release`: updates the `v<version>` tag on `main` (when not triggered by a tag push), downloads artifacts (either from this run or directly from `test_run_id`), generates `checksums.txt`, and publishes or updates the GitHub Release (`--clobber`).
- [`.github/dependabot.yml`](../.github/dependabot.yml) targets `dev` for weekly grouped `gomod`, `pub`, and `github-actions` updates.
