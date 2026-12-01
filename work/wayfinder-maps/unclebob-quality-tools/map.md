# Map: Uncle Bob quality tools in build.py

Labels: wayfinder:map
Status: open

## Destination

`build.py` runs tools equivalent to Uncle Bob's [crapper](https://github.com/unclebob/crapper) (CRAP score), [mutator](https://github.com/unclebob/mutator) (mutation testing) and [dryer](https://github.com/unclebob/dryer) (structural duplicates) for this Rust codebase. A tool goes in only after an evaluation shows that it has value.

## Notes

- **Domain.** Dev-loop quality tooling: `build.py`, `scripts/`, `tests/infrastructure/guardrails/`, coverage (`cargo llvm-cov`), the build slot (`scripts/build_slot.py`, `ENVIRONMENT.md`).
- **This map carries execution.** Wayfinder's plan-only default is overridden: a ticket may build a tool. One ticket per session.
- **Any tool is allowed** (user, 2026-10-25): upstream as is, vendored, ported, or a third-party engine such as `cargo-mutants`.
- **A partial equivalent is no reason to skip a tool.** jscpd (`build.py duplicates`) and the `nesting.rs` guardrail exist; they can shape a tool, not cancel it.
- **The user sets each value bar after seeing real output.** Evaluation tickets are AFK research: they run the tool and explain what the output means. Each one graduates a grilling ticket in which the user decides value. Do not ask for a bar before there is output to look at.
- **Scope of analysis.** Production code under `src/`. Skip `*_tests.rs` siblings and `src/test_support/`. Upstream tools skip only `mod tests { }` and directories named `test`/`tests`, so they score this repo's test files unless told not to.
- **Build slot.** Every cargo compile or test run goes through `build.py` or the build slot. Never run `cargo test` bare: it runs the browser tier.
- **Shared tree.** Other agents edit this checkout at the same time. A mutation run must never leave a mutated file, and must not use `git stash`.
- **Prior work.** [Research asset](./assets/research-crapper-mutator-dryer.md) (2026-10-25: first runs of all three tools on a copy of `src/`); closed map [`crap-mutation-pilot`](../../_closed/crap-mutation-pilot/map.md) (its ticket 01 holds the join evidence); closed map [`wayfinder-uncle-bob`](../../_closed/wayfinder-uncle-bob/map.md). Related, not moved: retro-issue-bucket [23 — unconditional mutation check](../retro-issue-bucket/issues/23-unconditional-mutation-check.md) decides *when* a mutation check is required.
- **Skills.** `/research` for the AFK tickets; `/grilling` and `/domain-modeling` for the value tickets; `/codebase-design` when a tool's form is chosen; `/code-review` for a build ticket.
- **Scratch.** `tmp/unclebob/` holds the clones, a venv with the three tools installed, and the first run output. The system `python3` has no `pip`; the venv was bootstrapped with `get-pip.py`.

## Decisions so far

<!-- one line per closed ticket: [title](link) — gist -->

- [Research: what a CRAP report shows on this codebase](./issues/01-research-crap-report.md) — on fresh coverage the report runs in 4 s; whether `?` counts as a branch decides the ranking (it is 25.7 % of all CC and puts 7 `from_row` lists in the top 20); 85.5 % of functions are fully covered, so the report is mostly a complexity list; no branch coverage on this toolchain. Value decision graduated to [Grilling: does the CRAP report have value here, and which CC rule?](./issues/05-grilling-crap-report-value.md).
- [Research: which mutation engine works on this codebase, and what it shows](./issues/03-research-mutation-engines.md) — both cargo-mutants and a driver over `build.py test-pattern` run (in a worktree); 10 survivors on `parser.rs` and `gate.rs`, all equivalent, one sign of redundant code; cargo-mutants has no tree proof and leaves a mutant after `SIGKILL`, the driver does not. Graduated to [Grilling: does mutation testing have value here, with which engine?](./issues/06-grilling-mutation-testing-value.md) and [Grilling: how does a mutation run keep its result and its tree in step?](./issues/07-grilling-mutation-shared-tree-safety.md).
- [Research: what a structural duplicate report shows beside jscpd](./issues/02-research-duplicate-report.md) — dryer finds 52 production pairs at defaults: 10 real (3 that the gate's jscpd misses; its printed summary shows only 1 of the 10), 42 idiom noise that 7 structural rules remove; dryer has no ignore mechanism; test code gives 409 + 1,016 pairs. Value decision graduated to [Grilling: does the duplicate report have value here…](./issues/04-grilling-duplicate-report-value.md).
- [Grilling: does the duplicate report have value here…](./issues/04-grilling-duplicate-report-value.md) — 2026-11-28: no dryer; fix the jscpd summary (production first, same-file clones in, at most 10 test clones for changed test files) and gate on a new production clone of 8+ lines against `main`, with an accept mark. Graduated to [Build: production-first jscpd summary and a gate…](./issues/08-build-jscpd-summary-and-gate.md) and [Task: clean up the real production duplicate pairs](./issues/09-task-clean-up-production-duplicates.md).
- [Build: production-first jscpd summary and a gate on new production duplicates](./issues/08-build-jscpd-summary-and-gate.md) — 2026-11-28: built and reviewed, full gate green (`build_20261128_122818_399421`), committed as `ff9be650`; a production clone of 8+ lines over lines the branch adds fails the gate; accept mark `// jscpd:ignore-start <reason>`; no base → listing only, gate skipped.
- [Grilling: does the CRAP report have value here, and which CC rule?](./issues/05-grilling-crap-report-value.md) — 2026-11-28: no CRAP report and no CC limit for now; production CC is low (median 1, one function ≥ 15); split that one, `migrate_up_to`. Dead clippy `cognitive-complexity-threshold` deleted. Graduated to [Task: split `migrate_up_to`…](./issues/10-task-split-migrate-up-to.md).
- [Task: clean up the real production duplicate pairs](./issues/09-task-clean-up-production-duplicates.md) — 2026-11-28: 8 of 10 fixed (shared helpers; `room_context.rs` for the Room, Characters and history an Agent reads), 2 accepted (settings handlers: one route each; `list_*`: the rusqlite read idiom); full gate green (`build_20261128_154251_600666`), committed as `c339cb22`.
- [Task: split `migrate_up_to` into one function per migration step](./issues/10-task-split-migrate-up-to.md) — 2026-11-28: 26 step functions in `MIGRATION_STEPS` with a compile-time order check; same SQL (script-checked, reviewer-checked); step 25 has a frozen copy of the display-name rule; full gate green (`build_20261128_154917_629736`), committed as `0c0a83d1`. Follow-up from the branch review: [Grilling: how should the schema change, without a chain of steps that only grows?](./issues/12-grilling-migration-model.md).
- [Research: what a mutation run over all production code finds](./issues/11-research-full-mutation-run.md) — 2026-11-29: 166 of 1,880 viable mutants survived (8.8 %); sorted 92 missing-test (68 example, 24 property), 50 low-value, 12 dead-code, 12 equivalent; one live defect (`response.rs:149` byte slice). Feeds [ticket 06](./issues/06-grilling-mutation-testing-value.md).
- [Grilling: does mutation testing have value here, with which engine?](./issues/06-grilling-mutation-testing-value.md) — 2026-11-29: yes. On demand only, never a gate: a review-time run on changed functions plus a periodic full run, with cargo-mutants from a locked worktree ([19](./issues/19-task-build-mutation-command.md), blocked by 07). All 92 missing tests to be written ([14](./issues/14-task-missing-tests-prompt-fitting.md)–[18](./issues/18-task-missing-tests-agents-llm.md)); the crash fix in [13](./issues/13-task-fix-error-body-slice.md); the redundant-test run after them ([20](./issues/20-research-redundant-tests.md)).
- [Grilling: how does a mutation run keep its result and its tree in step?](./issues/07-grilling-mutation-shared-tree-safety.md) — 2026-11-29: always a locked linked worktree, the result names its commit, a dead run is reset in its worktree, no `git stash`; hand-run breaks follow the same rules (retro 23). The after-plan workflow runs the changed-functions form and each survivor needs a test or an accepted mark; the full run only on the owner's request.
- [Task: stop the LLM error snippet from panicking on a multi-byte character](./issues/13-task-fix-error-body-slice.md) — 2026-11-29: a refused call's body is cut before the character that byte 500 would split, with a regression test; committed as `38ae6aa8`.
- [Task: build the mutation command](./issues/19-task-build-mutation-command.md) — 2026-11-30: `python build.py mutants start [--all]`, `status`, `stop`; whole changed functions against `HEAD` by default, one locked worktree, results outside the checkout, exclusions and accepted survivors with reasons in `.config/mutation.toml`; never a gate. Full-form proof accepted as the list diff at `0c0a83d1` plus a 22-mutant run; the first periodic full run compares with ticket 11. Committed as `03af198d`.
- [Grilling: where may a unit test live?](./issues/21-grilling-unit-test-rule.md) — 2026-11-29: the one rule goes. Any module may have unit tests beside it, at its public interface, with only the ports faked; the mutation run shows where tests are missing. The legacy list, the `CASE` tags and their checker go; `tests/STRATEGY.md` keeps only the obvious rules. Graduated [ticket 22](./issues/22-task-cut-test-strategy.md).

## Not yet specified

- Nothing. Ticket 19 settled the form, the home and the place in `build.py` of the mutation command, and its changed-functions form.

## Out of scope

- crapper (CRAP report): ruled out on 2026-11-28 in [Grilling: does the CRAP report have value here…](./issues/05-grilling-crap-report-value.md); a CC-limit guardrail is the fallback if long flat functions come back.
- dryer (structural duplicates): ruled out on 2026-11-28 in [Grilling: does the duplicate report have value here…](./issues/04-grilling-duplicate-report-value.md); it returns only as a fresh effort.
- The `.metrics/*.edn` snapshot format and Uncle Bob's `uml-viewer`.
- Languages other than Rust (the upstream tools also cover Clojure, Java, Go, TypeScript, Python).
