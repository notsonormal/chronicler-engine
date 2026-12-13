# Grilling: does the duplicate report have value here, which settings and ignore rules, and what happens to jscpd?

Type: grilling (HITL)
Status: resolved
Blocked by: 02

## Question

Does a structural duplicate report (dryer) earn a place in the dev loop of Chronicler Engine, which settings and ignore rules does it run with, and does jscpd stay?

## Context

Evaluation: [Research: what a structural duplicate report shows beside jscpd](./02-research-duplicate-report.md), asset [02-duplicate-report.md](../assets/02-duplicate-report.md). At the defaults, 52 production pairs: 10 real, 42 idiom. Three real pairs are ones the gate's jscpd misses (A1, A2, B8). A reader of the gate's printed summary sees only 1 of the 10 real pairs: the summary drops same-file clones, and test clones fill its top 25 (see the addendum in ticket 02). Seven structural rules (R1–R7) remove the 42 and cost one real pair (`from_config`). Test code yields 409 (`*_tests.rs` + `src/test_support/`) + 1,016 (`tests/`) pairs, and 92.5% of the gate's jscpd report is test clones. dryer has no ignore mechanism, so every rule is a port or patch feature. dryer costs 7.8 s on production against 0.2 s for jscpd.

If every jscpd clone were fixed, dryer would still report 43 production pairs: 3 real (A1, A2, B8) and 40 idiom. Up to 3 more real pairs (B5, B6, B7) have only a partial jscpd clone. See the asset, section *What dryer still finds after every jscpd clone is fixed*.

## Decisions wanted

1. Value: are the three pairs jscpd misses (the `assembler.rs` renderer pair, the two agent `Debug` impls, `list_games`/`list_personas`) enough to carry a tool step? Or does a change to the jscpd summary filter (same-file clones, a production-first ranking) give most of the gain without dryer?
2. Rules: adopt R1–R7? They hide `from_config`, which is real.
3. Settings: defaults plus rules, or `--min-nodes 100` plus rules?
4. Scope: production only, or test code too (it needs its own rule for `page.evaluate` wrappers)?
5. Place: on-demand subcommand, report-only full-gate step, or a gate?
6. jscpd: keep as is, narrow it, or replace it?

## Out of scope

The build of the tool. This ticket decides value and shape; a build ticket follows.

## Answer

Grilled with the owner on 2026-11-28. HEAD at the time: `aa715e6f`.

1. **Value: no dryer.** The owner chose to fix the jscpd summary instead. Reason: the build's jscpd report already holds 7 of the 10 real production pairs, but its printed summary shows 1 (it drops same-file clones, and test clones fill its top 25). dryer adds 3 small pairs (A1, A2, B8) at the cost of a port with 7 ignore rules and 7.8 s per run. dryer can return only as a fresh effort, if duplicates still slip through after the fix.
2. **Rules and settings (R1–R7, `--min-nodes`):** moot, because dryer is not adopted.
3. **Scope (summary layout):** production clones print first, cross-file and same-file alike. Below them, at most 10 test clones, only for changed test files. Test clones stay in the JSON report in full.
4. **Place: a gate on new production duplicates.** The build fails when a changed production file has a new clone of 8 or more lines, measured against `main`. Existing clones (about 180) do not fail the build. An intended duplicate needs a short, explicit way to be marked as accepted.
5. **jscpd: stays**, with the summary and the gate above. Its jscpd settings (`--min-lines 3 --min-tokens 30`) are not changed by this decision.
6. **Cleanup:** one task fixes the real production pairs (A1, A2, B1–B8) or marks each one as accepted.

Coordinator choices left to the build ticket (not owner decisions): the exact rule for "new" (for example, a clone whose span overlaps lines added in the diff against `main`), the accept mechanism (for example, jscpd's ignore comments with a reason), and where the 8-line floor lives.

Graduated: [Build: production-first jscpd summary and a gate on new production duplicates](./08-build-jscpd-summary-and-gate.md), [Task: clean up the real production duplicate pairs](./09-task-clean-up-production-duplicates.md).
