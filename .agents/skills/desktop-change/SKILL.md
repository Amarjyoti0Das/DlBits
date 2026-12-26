---
name: desktop-change
description: Use when changing Linux/Windows native scaffolds, desktop daemon launching, or desktop packaging
---

# Desktop Change

1. Checked-in native scaffolds live under `app/linux/` and `app/windows/`; never commit `app/linux/flutter/ephemeral/`, `app/windows/flutter/ephemeral/`, or `app/build/`.
2. Keep desktop daemon auto-spawn in `app/lib/state/daemon_launcher_provider.dart` reading `daemon.json` with the per-launch Bearer token and draining child `stdout`/`stderr` so the daemon never blocks on a full pipe.
3. Keep Linux AppImage packaging in `scripts/package_linux_appimage.sh` and Windows Inno Setup packaging in `scripts/packaging/windows/installer.iss`.
4. Ensure desktop bundles include `dlbits` (and `dlb` symlink on Linux / copy on Windows) under `bin/`.
5. Match the release matrix in `.github/workflows/_build.yml` (`linux/amd64`, `windows/amd64` GUI; `linux/amd64`, `darwin/arm64`, `windows/amd64` TUI).
6. Run `cd app && flutter analyze --no-pub && flutter test --no-pub` after Dart changes and verify `scripts/verify.sh` passes.
