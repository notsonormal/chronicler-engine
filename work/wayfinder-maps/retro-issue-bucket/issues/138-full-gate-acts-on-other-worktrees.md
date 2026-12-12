# The full gate removes other worktrees, so a session in a linked worktree runs the gate step by step

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`python build.py` removes every linked worktree of the repository that it judges safe to lose, and prunes their target dirs. An agent in a linked worktree of another person's checkout may not act on the other trees. Should the full gate offer a way to skip that cleanup, or skip it on its own when it runs in a linked worktree?

## Context

Source: `/retro` 2026-12-05 of [Write the story memory after the response, while the player reads](../../../_closed/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md), the coordinator session that resolved it.

- **known** The full gate runs `remove-worktrees` (`python scripts/remove_worktrees.py --apply --prune-targets`) before any check (`_plan_gate_steps` and the `REGISTRY` entry in `build.py`). Its end also cleans old files in the `tmp/` folder of the checkout's parent directory (`_gate_tail`). No flag skips either step.
- **known** The coordinator ran in a linked worktree with a standing rule to leave the owner's checkout and the other trees alone. So it ran each gate check as its own step (`python build.py <step>` for the 13 checks of `_GATE_CHECKS`, `duplicates`, `guardrails`, `integration`, then `browser`). That is 16 commands in place of one, and nothing checks that the list matches the gate's plan.
- **known** `remove_worktrees.py` refuses a tree that is dirty, locked, younger than 24 hours, unpushed, or in use by a live process. The trees it removes have nothing to lose, so the risk is a rule an agent must keep, not lost work.
- **Won't do check.** The D2 group (shared-checkout collisions) is about many efforts in one checkout. Here the gate acts on other checkouts.

## Options to decide

- **A.** A `--no-cleanup` flag on the full gate that skips `remove-worktrees` and the `tmp/` clean of `_gate_tail`.
- **B.** The full gate skips both when the checkout is a linked worktree, and runs them only in the main worktree.
- **C.** No change. The trees it removes are safe to lose, and an agent with a stricter rule runs the steps.
