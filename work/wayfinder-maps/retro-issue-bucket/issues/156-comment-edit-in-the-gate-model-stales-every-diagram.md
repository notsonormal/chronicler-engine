# A comment edit in the gate model makes every diagram stale, and the rewrite takes minutes

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The input hash of the verify-gate diagrams covers the whole text of `model/VerifyGate.tla`, its comments too. So a change to one quote comment makes all 15 diagrams stale, and the only fix is a full diagram run. Must a comment-only change of the model leave the diagrams current?

## Context

Source: `/retro` 2026-12-09 of the docs-audit session `01a25755` (worktree `docs-audit`, branch `docs/diataxis-audit`).

- **known** The docs audit moved the sentence "The active Game always names a Game that exists." from `reference/storage.md` to `reference/game_flow.md`, as "The pointer always names a Game that exists." The quote comment above `ActiveExists` in `.agents/skills/verify-gate/model/VerifyGate.tla:812` named the old file and words, so the session changed that one comment line.
- **known** Then `python scripts/verify_coverage.py check` warned `15 of 15 diagrams are older than their inputs`. `diagram_inputs` in `scripts/verify_coverage.py:298` hashes every `model/*.tla` file byte for byte.
- **known** `python3 .agents/skills/verify-gate/check.py --diagrams` ran for 504 s (`diagrams: wrote 15 pages … (504 s)`). `verify-gate/SKILL.md` says "about 90 s". A browser test run of another agent was live at the same time, so the 504 s is probably not typical (inferred).
- **known** The 15 pages changed only their marker line: `inputs 29c719abfa6ddd12` became `inputs da58bb3062a2b668`. No diagram content changed.
- **inferred** Every fix of a stale quote (ticket 105) has the same cost, so this ticket and 105 meet: a quote check makes quote fixes more frequent.

## Options to decide

- **A.** `diagram_inputs_hash` strips TLA+ comments (`\*` lines and `(* … *)` blocks) before it hashes a `.tla` file. A comment edit then leaves the diagrams current.
- **B.** Keep the hash. A comment-only change of the model gets a `record`-style command that writes the new hash into the 15 markers without a TLC run.
- **C.** No change: the cost is a few minutes of machine time, and the agent waits.
