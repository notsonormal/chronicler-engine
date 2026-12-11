# A rule quote in a TLA+ model drifts from its spec scenario, and no check finds it

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A rule of `VerifyGate.tla` quotes the spec scenario that it covers. When the scenario text changes, the quote stays as it was, and `check.py` still passes. Must a check compare each quote with the spec?

## Context

Source: `/retro` 2026-11-08, the coordinator session of statechart-models tickets 08, 10, 11, 12, 13 and 16 (`01a1bd22`), and its subagent sessions (Spec review `a3bf53a2`).

- **known** The document review changed the Then of `docs/specs/autoplay.md` 41.27 to "Then the status display answers the label of the Job of the Action". The quote above `RunHoldsItsGame` in `.agents/skills/verify-gate/model/VerifyGate.tla` still said "the status display answers that the Job of the Action still holds the Game". Only the Spec review found it. The coordinator fixed the quote.
- **known** Ticket 12, Failure modes: "check.py never compares quotes with the spec, so a stale quote fails no check."
- **known** The quotes have one form: `\* <file>.md <number>: "<text>"`. `verify-gate/SKILL.md` repeats them in its Rule table.

## Options to decide

- **A.** `check.py` (or `scripts/verify_coverage.py check`) reads each quote and warns when its text is not in the named scenario. A warning, as the staleness warning is.
- **B.** The same check fails the gate.
- **C.** Review only, as now.

## Recurrence (2026-12-09, docs-audit session `01a25755`)

A quote of a diataxis doc, not of a spec scenario, went stale the same way.

- **known** The storage group of the docs audit (strong-implementer `01a25c67-7ea9`) moved the sentence "The active Game always names a Game that exists." from `docs/diataxis/reference/storage.md` to `reference/game_flow.md` §The Active Game, as "The pointer always names a Game that exists." The quote at `.agents/skills/verify-gate/model/VerifyGate.tla:812` and the Rule table row `ActiveExists` at `verify-gate/SKILL.md:139` still named `storage.md` and the old words.
- **known** `validate-docs`, `vale` and `verify_coverage.py check` passed. Only the document review (`01a25c78-ad6f`) found it. The coordinator fixed both quotes.
- **known** The fix of the quote changed the diagram input hash, so all 15 diagrams had to be written again (ticket 156).
- **inferred** A quote check for options A and B must also read the diataxis docs that a quote names, not only `docs/specs/`.
