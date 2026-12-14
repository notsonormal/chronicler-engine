# The `grep * . *` denial costs a turn because its reason starts with the problem

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Agents in a subfolder run `grep -r … .`, the permission policy denies it, and the agent needs one more turn. Must the reason text start with the command to use?

## Context

Source: `/retro` 2026-11-08, the coordinator session of statechart-models tickets 08, 10, 11, 12, 13 and 16 (`01a1bd22`), and its subagent sessions (t13, t16, the t13 plan review, the statechart docs review and the Standards review).

- **known** Five denials, each from a subfolder, for example `cd .agents/skills/statechart/scripts; grep -n "written" -r .`. Each agent used `rg` in the next call.
- **known** The reason in `.pi/extensions/pi-permission-system/config.json` starts with "Repo-root grep walks target/ (~10 GB) and hangs."
- **known** `AGENTS.md`, Permissions System: the agent may recommend a permission change, but only the owner applies it.
- **known** Again on 2026-11-09: two more denials in the ticket-14 sessions. One in the coordinator (`grep -n verify_coverage … ` from the repo root) and one in the comment fixer (`grep * . *`). Each agent used `rg` in the next call.

## Options to decide

- **A.** The owner changes the reason to start with "Use `rg` for a recursive search (it skips target/)." The rule stays.
- **B.** Nothing: one turn per denial is a small cost.

## Recurrence (2026-11-13, document reviews `df29da40` and `c027c6d4`)

- **known** Each lost one turn to the repo-root `grep` denial before it switched to `rg`.

## Recurrence (2026-11-29, unclebob ticket 19 sessions `6e338ec5`, `252edd1a`, `c99652b1`)

- **known** Three more `grep * . *` denials, one in each of three sessions, each followed by `rg` on the next call.
- **known** Two rules with the same shape cost one turn each in the spec review `c99652b1`: `find / *` and `timeout *` (the bash tool's `timeout` parameter was the fix). The `find /` reason says "find a subdirectory such as src/ or tests/", but the file it looked for was in `~/.cargo/registry/src`, outside the repo. So a reason that names the fix must fit a search outside the repo too.

## More evidence (2026-11-30, unclebob ticket 22 sessions `7634d3a3` and `ce01d7f6`)

- **known** Two more `grep -rn … .` denials, each followed by `rg`. The reason text of this run already ends with "Use rg …", so the reason cannot stop the first try.
- **inferred** A new option: one line in the `AGENTS.md` rules that says `rg` is the search command, so the first try is `rg`.

## More evidence (2026-12-14, `test-suite-lean` coordinator session `01a27189` and its sub-agents)

- The shell `timeout` utility was denied four times (`timeout 300 $BIN …`, `timeout 120 python scripts/vale_lint.py`, `timeout 1200 python build.py clippy`, `timeout 300 python scripts/healthcheck.py`), each `Denied by policy: 'bash' (rule 'timeout *')`. The denial reason could name the fix first: use the bash tool's `timeout` parameter.
