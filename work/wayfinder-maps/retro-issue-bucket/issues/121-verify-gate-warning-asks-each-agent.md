# The `verify-gate` warning asks each agent that changed a function to update the model

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The warning says the agent that changed a listed function runs `/maintain-formal-verification-skill` before it ends its task. Must it say "before the commit" instead?

## Context

Source: `/retro` 2026-11-13, the long-term-memory-and-state session `01a1cc56` (base story memory, ticket 14, and its `/simple-after-plan` pass), with the sessions `98c41966`, `d3622523` and `ed66e704`.

- **known** The model was updated at 00:49 on 2026-11-12; two later fix rounds changed `Job::narrate` again, and their briefs told them not to touch the model. The lead checked the model twice more.
- **known** The text is at `scripts/verify_coverage.py:49`.

## Options to decide

- **A.** "before the commit"; the lead runs the skill once after the last fix round.
- **B.** Nothing.

## More evidence (2026-12-06): the warning has no branch for a change the model does not describe

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a24b6a`, Game management ticket 02 (a Reset keeps the Display name and the Game settings).

- **known** The change touched only the values that `GameCatalogue::create_game` and `reset` put into the new Game. The TLA+ model covers holders, Game ids and the active pointer, not those values.
- **known** The implementer (`01a24bb3-5d04`, 14:16) read the first 60 lines of `/maintain-formal-verification-skill` and grepped the model, judged "no effect", and ran `verify_coverage.py record`. It asked the coordinator to revert `coverage.toml` if a full pass was wanted.
- **known** The code fixer (`01a24bc8`, 14:37) made the same judgement again and asked "Please confirm that skipping `check.py` is acceptable." The coordinator read `verify-gate/SKILL.md` (14:40) and agreed.
- **known** The warning text (`scripts/verify_coverage.py:371-374`) names only the full skill, then `record`. `verify-gate/SKILL.md` says "a pass proves nothing until you have brought the model in line with the code", but it does not say what to do when the model needs no change.
- **Option C.** The warning adds one branch: "If the change leaves every step that the model describes as it was (holders, Game ids, the active pointer, the busy state), record the hashes and say so in the report." The same sentence goes in `verify-gate/SKILL.md` *When to use it*.
- Related to [127](127-gate-hash-changes-on-a-comment.md) (comment-only changes), which removes a different false alarm.
