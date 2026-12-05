# `mutants start` is refused while another run is live, and nothing starts the effort's run later

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Step 5 of `/simple-after-plan` starts one mutation run for the effort. When another session's run is live, `mutants start` refuses and records nothing. The skill has no branch for that case, so the effort can end with no mutation run. Must the start wait in a queue, or must the skill say what to do?

## Context

Source: `/retro` 2026-12-05 of invariant-audit ticket 05, coordinator session `01a24807`.

- **known** 22:08: `python build.py mutants start` printed "A mutation run is live; `python build.py mutants status` shows it. Not started." The live run was another session's whole-code run, at 78 of 222 mutants (started 21:09).
- **known** `scripts/mutation.py:346` refuses; the module docstring says "one run at a time: `start` refuses while one is live".
- **known** `.agents/skills/simple-after-plan/SKILL.md:13` (step 5) says "start one mutation run now" and has no branch for a refusal. Step 8 assumes a run exists.
- **known** The coordinator wrote "I'll … start our mutation run when the slot is free", then went to the full gate and the retro. Nothing records the pending run.
- **inferred** The same whole-code run also held the build slot during the implementer's builds ("Held by 'mutants 20261205-210944-all'"). That cost is ticket 129.

## Options to decide

- **A.** `mutants start` queues the request: it writes the snapshot commit and the base to a pending file, and the live runner starts it when its own run ends. `mutants status` shows the queue.
- **B.** Step 5 gets one line: on a refusal, add a dated line "mutation run pending: `mutants start --base <ref>`" to the effort's ticket, and start it in a later session.
- **C.** No change.

## Comments

- 2026-12-05 (owner, coordinator session `01a24807`): on 2026-12-05 the owner removed the mutation run from `/simple-after-plan` (old steps 5 and 8, and slice step 5). The reason: two efforts that both run the skill block each other on the one mutation run, and a per-effort run took 30 minutes or more. The same day the owner kept the run in `/chronicler-after-plan-workflow` (step 10) and `/chronicler-after-plan-workflow-plus-review` (step 13), so that mutation testing still happens. The question of this ticket (queue or a skill line on a refusal) still applies to those two skills. A second defect: `mutants start --list`, which is refused while a run is live, so no one can count a selection then (known, 2026-12-05).
- 2026-12-05 (owner decision, fix in branch `mutants-list`): the second defect is fixed. `mutants start --list` now works while a run is live. It never takes the run lock, and it never touches the `mutants` worktree or the run folders. It lists in a separate `mutants-listing` worktree at the same snapshot commit, under its own short lock. A second `--list` at the same moment is refused. `--list` does not compile, so it does not take the build slot. This ticket stays open for its queue question (a `start` without `--list` is still refused while a run is live). Ticket 140 named the same defect and was deleted as closed.
