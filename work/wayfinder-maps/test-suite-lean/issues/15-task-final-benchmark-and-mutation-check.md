# Run final wall-time benchmark and targeted mutation check

Type: task (AFK)
Status: claimed
Blocked by: 14

## Question

Verify the Destination of [Lean and fast integration and browser tests](../map.md) after [Prune and re-tier the browser test suite](14-build-prune-and-re-tier-browser-tests.md) lands on `main`:

1. **Before/after wall-time benchmark:** Run `python build.py integration`, `python build.py browser`, and full `python build.py` on an uncontended checkout, and compare wall times and test/scenario counts against the `chronicler-engine@1ba2812b` baseline (`browser` 200–228 s, `integration` 21–30 s uncontended, full gate 373–376 s; 720 scenarios; 49 Chromium launches). Note host differences (`wsl` vs `minipc`) clearly.
2. **Targeted mutation check:** Run `python build.py mutants` on production modules touched by deleted or merged tests across [ticket 06](06-task-drain-requires-migration-quarantine.md), [ticket 09](09-task-http-shared-rule-cleanup.md), [ticket 10](10-task-move-markup-and-style-checks.md), and [ticket 14](14-build-prune-and-re-tier-browser-tests.md) to confirm fault-detection coverage did not drop. Any new surviving mutant is either caught by a test or presented to the owner for explicit acceptance.
3. **Ambition audit Idea 1 check:** After ticket 14 lands, check how much repeated test set-up remains across `tests/http/` and `tests/browser/` (Idea 1 in `map.md` `Not yet specified`) so the owner can decide whether to close the map or add one last setup-dedup ticket.

## Done when

- Benchmark numbers and targeted mutation results are recorded under `## Answer` (with raw logs in `~/.local/share/chronicler-evidence/test-suite-lean/` if kept).
- Any regression in surviving mutants is resolved or explicitly accepted by the owner.
- Map readiness to close (and Idea 1 disposition) is reported to the owner.
