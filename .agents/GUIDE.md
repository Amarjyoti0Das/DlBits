# DlBits Agent Guide

Compact task router. Start from [AGENTS.md](../AGENTS.md); see [README.md](../README.md) for user setup and keybindings.

| Task | Guide | Skill |
| --- | --- | --- |
| Package layout, boundaries, config paths, versions | [ARCHITECTURE.md](ARCHITECTURE.md) | None |
| `aria2c`/`yt-dlp`, `/api/v1`, auth, SSE, signals | [RUNTIME.md](RUNTIME.md) | [engine-contracts](skills/engine-contracts/SKILL.md), [add-api-endpoint](skills/add-api-endpoint/SKILL.md) |
| Config field across core, TUI, API, GUI | [ARCHITECTURE.md](ARCHITECTURE.md) | [add-config-field](skills/add-config-field/SKILL.md) |
| TUI keybindings, views, modals, mouse | None | [tui-change](skills/tui-change/SKILL.md) |
| Go and Dart tests | [VERIFICATION.md](VERIFICATION.md) | [testing-strategy](skills/testing-strategy/SKILL.md) |
| Hygiene rules, builds, release CI | [VERIFICATION.md](VERIFICATION.md) | None |
| Flutter GUI under `app/` | [README.md](../README.md#flutter-gui-app) | [flutter-gui](skills/flutter-gui/SKILL.md) |

## Expanding Rules

Add a topic guide under `.agents/` only for a recurring domain. Add repeatable workflows as `.agents/skills/<name>/SKILL.md` with frontmatter `name` and `description: Use when ...`, kept procedural and linked above. Prefer enforcing recurring invariants in `cmd/hygiene` over repeating them in prose.
