# Fix broken `DEFAULT_PACK` (`ROOT / "~..."` and archived `lt15` path) in `long-term-memory-and-state` probe scripts

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should `card_probe.py`, `memory_test.py`, and `card_changes.py` expand `~` via `Path.home()` and point at the archived `lt15` trial pack path?

## Context

Source: `/retro` 2026-12-16 of the `character-and-persona-editor` batch (`91d5ab8e`, subagents `f47cfb37` steps 20–30, 127 and `210fa674` steps 22, 272, 274).

- **Known:** `work/_closed/long-term-memory-and-state/assets/{card_probe.py:61,memory_test.py:61,card_changes.py:50}` all set `DEFAULT_PACK = ROOT / "~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1"`.
- **Known:** Two defects break `card_probe.py show` and offline audits: `ROOT / "~..."` joins a literal `~` folder under the repo root instead of expanding home, and `lt15` packs now live under `~/.local/share/chronicler-evidence/weekly-retro-2026-11-04/tmp-evidence/lt15/new/trial-1`. `card_probe.py:31` also still cites the pre-close `work/wayfinder-maps/long-term-memory-and-state/assets/card_probe.py` path.

## Done when

1. `DEFAULT_PACK` in `card_probe.py`, `memory_test.py`, and `card_changes.py` uses `Path.home() / ".local/share/chronicler-evidence/weekly-retro-2026-11-04/tmp-evidence/lt15/new/trial-1"`.
2. `card_probe.py:31` cites `work/_closed/long-term-memory-and-state/assets/card_probe.py`, and `python3 work/_closed/long-term-memory-and-state/assets/card_probe.py show I1 irony` succeeds without `--pack`.
