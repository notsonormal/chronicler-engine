# `rg` (`ripgrep`) is missing on `wsl`, breaking subagent searches and `/vision`

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`rg` (`ripgrep`) is not installed on `wsl`, so agents that run `rg` fail with exit code 127 (`rg: command not found`) and `.agents/skills/vision/SKILL.md:55` names a command that cannot run there. Should `wsl` install `ripgrep` (and `README.md` Prerequisites list it), or should repo skills and agent guidance avoid requiring `rg` and stick to POSIX `grep`?

## Context

Source: `/retro` 2026-12-15 of the `wsl-build-slots` build (coordinator `5e62d898` and subagents `ef426f7a`, `d283f5a5`, `43c7d87d`, `637a63d6`, `2a5557d6`).

- **known** Five of the six subagents in that build ran `rg` and failed with `bash: line 1: rg: command not found` (`exit_code: 127`), each spending an extra turn falling back to `grep -rn`:
  - `SlotProfileImpl` (`ef426f7a`, step 6)
  - `DocReviewer` (`d283f5a5`, step 14)
  - `StandardsReviewer` (`43c7d87d`, step 18)
  - `SpecReviewer` (`637a63d6`, step 12)
  - `DialogRaceFixer` (`2a5557d6`, step 2)
- **known** `which rg` on `wsl` fails (not installed); `grep` is at `/usr/bin/grep`.
- **known** `.agents/skills/vision/SKILL.md:55` explicitly directs agents to run `rg -n "\(owner" work/`.
- **known** `README.md:5-10` Prerequisites lists Rust 1.88.0, Python 3.12, and an LLM provider, with no mention of `ripgrep`.

## Options to decide

- **A.** Install `ripgrep` on `wsl`, and add `ripgrep` (`rg`) to `README.md` Prerequisites (or `ENVIRONMENT.md`).
- **B.** Do not require `rg`: change `.agents/skills/vision/SKILL.md:55` to `grep -rn` and note in `ENVIRONMENT.md` (or `AGENTS.md`) that `wsl` lacks `rg` if models keep trying it.
- **C.** Both: install `ripgrep` on `wsl` and keep repo skills portable (`grep -rn` in `vision/SKILL.md:55`).
