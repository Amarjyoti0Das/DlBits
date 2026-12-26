# DlBits Agent Guide

Compact task router. Start from [AGENTS.md](../AGENTS.md); see [README.md](../README.md) for user setup and keybindings.

| Task | Guide | Skill |
| --- | --- | --- |
| Package layout, boundaries, config paths, versions | [ARCHITECTURE.md](ARCHITECTURE.md) | None |
| `/api/v1` HTTP or Delta SSE endpoints | [RUNTIME.md](RUNTIME.md) | [api-change](skills/api-change/SKILL.md) |
| Config fields (`config.toml`, `ConfigPatch`, bounds) | [ARCHITECTURE.md](ARCHITECTURE.md) | [config-change](skills/config-change/SKILL.md) |
| `aria2c`, `builtin` HTTP, `yt-dlp`, process groups | [RUNTIME.md](RUNTIME.md) | [engine-change](skills/engine-change/SKILL.md) |
| Charm v2 TUI components, modals, `HitMap`, keys | None | [tui-change](skills/tui-change/SKILL.md) |
| Flutter Dart UI, Riverpod state, generated API | [ARCHITECTURE.md](ARCHITECTURE.md) | [flutter-change](skills/flutter-change/SKILL.md) |
| Android Kotlin runtime, Gradle, FGS, MediaStore | [RUNTIME.md](RUNTIME.md) | [android-change](skills/android-change/SKILL.md) |
| Linux/Windows scaffolds, daemon launch, packaging | [VERIFICATION.md](VERIFICATION.md) | [desktop-change](skills/desktop-change/SKILL.md) |
| Verification, testing, builds, release CI | [VERIFICATION.md](VERIFICATION.md) | None |

## Expanding Rules

Add a topic guide under `.agents/` only for a recurring domain. Add repeatable workflows as `.agents/skills/<name>/SKILL.md` with frontmatter `name` and `description: Use when ...`, kept procedural and linked above. Prefer enforcing recurring invariants in `.golangci.yml` or `cmd/genapi --check` over repeating them in prose.
