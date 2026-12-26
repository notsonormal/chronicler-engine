# Fix stale `sanitize_for_prompt` function name in `docs/diataxis/explanation/prompt_system_design.md:62`

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `docs/diataxis/explanation/prompt_system_design.md:62` replace the stale symbol name `sanitize_for_prompt` with `sanitize_prompt`?

## Context

Source: `/retro` 2026-12-16 of the `prompt-evals-2` tickets 05–06 session (`5a1fdb8a`, `/document-review` `e441047c`).

- **Known:** `docs/diataxis/explanation/prompt_system_design.md:62` writes `"and sanitize_for_prompt does not filter it."`, whereas the function in `src/application/prompting/sanitize.rs:12` is `sanitize_prompt`.

## Done when

1. `docs/diataxis/explanation/prompt_system_design.md:62` names `sanitize_prompt`.
2. `python scripts/validate_docs.py` and `python scripts/vale_lint.py` pass.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The premise is wrong: that function exists, and it is the one the doc means. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
