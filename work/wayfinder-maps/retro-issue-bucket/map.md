# Map: retro issue bucket

Labels: wayfinder:map
Status: open

## Destination

Every retro finding about how agents work on this repo is dispositioned: decided by a grilling ticket, carried out as a fix, or dropped with a written reason. Findings arrive from `/retro` and `/reflect` sessions and become tickets; the bucket is kept empty of undispositioned findings.

## Notes

- **Domain.** How agents work on this repo: `AGENTS.md`, `CODING_STANDARDS.md`, `.agents/skills/`, `tests/infrastructure/guardrails/`, `scripts/`, `build.py`, the `.scratch` tracker, worktrees, and commits. Chronicler Engine product code is out of scope, except where a finding's fix is a guardrail or a script.
- **Every ticket is a grilling (HITL) ticket.** It decides a fix with the user. The agent never answers the user's side of the exchange.
- **Source.** A `/retro` or `/reflect` session. One finding, one ticket, with the source session and the `file:line` evidence in its Context.
- **Check Won't do before filing.** A new finding that matches a line in [Won't do](#wont-do) is not filed. It is filed only with new evidence that defeats the recorded reason, and the ticket names that line.
- **A closed ticket is deleted.** Its gist goes to [Decisions so far](#decisions-so-far) (a fix landed) or to [Won't do](#wont-do) (with the reason). The full text stays in git history.
- **This map carries execution.** Wayfinder's plan-only default is overridden. A grilling that adopts a fix applies a one-file edit in its own session; anything larger graduates into an implementation ticket on this map.
- **Evidence is re-checked, not trusted.** A finding is a hypothesis, and the tree moves. Re-check the cited `file:line` before deciding.
- **Concurrency.** Other efforts edit this checkout at the same time. The user decides the scope of each commit.
- **Skills.** `/grilling` and `/domain-modeling` for every ticket. `/writing-for-agents` for any skill or `AGENTS.md` edit. `/code-review` for an implementation ticket.
- **Numbering.** A new ticket takes the next number after the highest number used. Closed tickets are deleted, so read the number here, and update this line when you file a ticket. Numbers are never reused or reordered.
- **Audit.** [`audit.md`](./audit.md) (2026-10-25) sorts the open tickets by whether the fix changes what the next agent does.

## Decisions so far

<!-- one line per ticket whose fix landed: number and gist; the ticket file is deleted -->

- **03 — full gate once.** `python build.py --no-browser` is the iteration tier; the bare full gate runs once, at the end.
- **22 — gate provenance.** A machine stamp: the journal records the tree and per-tier test counts, and the epilogue prints each tier's count change.
- **30 — implementation of 03 and 22.** `build.py`, its tests, `AGENTS.md`, `tests/AGENTS.md`, `ENVIRONMENT.md`.
- **39 — Development Loop is information only.** A table of commands with coverage and cost; no "done" definition, because the work assignment sets it. Delete `unit`; `guardrails` takes in `architecture`; `fmt` and `check` leave `AGENTS.md`.
- **48 — implementation of 39.** `unit` and `architecture` subcommands gone (`guardrails` runs both binaries); `AGENTS.md` Development Loop is one command table; DB/data paragraph in `ENVIRONMENT.md`. Two stale pointers left: `.cargo/config.toml` (seed signature) and the permissions `reason` (user edit).
- **50 — dead-path guardrails.** Option C with A, built in core step C4 and merged to `main`. Residual: exemption paths are not checked.
- **37 and 29 — comment finder covers JavaScript and Python.** Every mode reads `.js` (all comment forms, `*.min.js` skipped); `--all` adds root and `scripts/` Python.
- **80 and 72 — slice mode for `/simple-after-plan`.** Five-step section: implementer cleans comments and runs `--no-browser`; one combined reviewer; fixes to the resumed implementer; full gate once, then commit; retro once per effort. `/code-review` unchanged.
- **12 — comment pass scope.** The user ruled (2026-10-11): the scope is every comment in each touched file, not only the added lines. `code-review` says that cleanup in touched files is expected, not scope creep. The string-literal part is open as 49.
- **62 and 70 — build timeout wording.** `AGENTS.md` Development Loop: run `build.py` in the foreground, with the `timeout` parameter of the bash tool set to 1200.
- **44 — comment pass applies an in-file rename or gate.** `chronicler-comment-fixer` KEEP test: a rename or a visibility or `cfg` gate in the judged file is made and reported as a rewrite; only a cross-file change or a design call raises a reshape flag.
- **52 — comment pass lists deleted reasons.** The `chronicler-comment-fixer` output format has a `DELETED REASONS` section: each deleted comment that states a why, in full, with the KEEP part it fails.
- **57 — docs step after the code steps.** In both after-plan skills, the docs step runs after the steps that change code and before the comment pass and the full build. A fix pass after the reviews is not covered.
- **104 — each run reads its own build log (2026-11-08).** `build.py` adds the PID to the log name, and the `AGENTS.md` Development Loop recipe sends the output to a file of the agent's own and reads the `Full build log:` line. Source: t10 read another agent's log while four agents built.
- **83 — moved out (2026-10-25).** The mutation-check script question moved to the [`unclebob-quality-tools`](../../_closed/unclebob-quality-tools/map.md) map; its evidence is in that map's ticket 03. The file is deleted.
- **25 — dropped (2026-11-01).** The `tdd` skill is deleted, so its description trigger no longer exists.
- **74 — `build_slot.py --status` gives one verdict.** A free slot prints only `Build slot: free.`; the stale-holder note is gone from the free branch. The held branch is unchanged.
- **76 — the wait helpers are in the test index.** The `http_requests.rs` module summary names `wait_idle`, `wait_settled` and `wait_for_jobs`, so `tests/AGENTS.md` lists them.
- **85 — comment finder flags change narration.** `comment_finder.py` ends a comment line that has a change word (`rename`, `renamed`, `became`, `stays`, `no longer`, `used to`, `was changed`) with `[change-word: …]`. Report-only; the fixer judges.
- **59 — review bundle of a ref plus the working tree.** `prepare_review_bundle.py --ref REF --worktree` diffs `REF` against the working tree, with untracked files.
- **18 and 73 — bundle README.** A row names `python scripts/healthcheck.py duplicates --ref <fixed point>` for the clone pairs in the changed files; "How to read" has an `awk` command that slices one file out of a patch; the "largest areas first" contradiction is gone.
- **65 (and 15) — route check.** `validate_docs.py` fails with `UNKNOWN_ROUTE` when `docs/**/*.md` (not `docs/plans/`) or `.agents/skills/*/SKILL.md` names a route that the generated `http_routes.md` does not list. Residual: a route whose first segment is in no listed route (such as `/check-text`) is not checked. Other backticked identifiers are not checked.
- **67 and 78 — a red gate names its cause.** The `build.py` epilogue prints a `--- Failures ---` block: each nextest `FAIL` test id with its first stderr or panic line (at most 20), and the last 1–3 output lines of a failed step that is not a nextest run.
- **60 — report-only steps in the timing summary.** The hook install, the worktree removal and `duplicates` have `(report-only)` rows with `[OK]` or `[WARN]`. Residual: the asset-copy and coverage-report steps still have no row.
- **68 — `clippy` checks formatting.** `python build.py clippy` runs `cargo fmt --check` first; on failure the Failures block lists the unformatted files and `fix: python build.py fmt`. The full gate and `--no-fmt` are unchanged.
- **49 — the probe marker is not a comment.** `tests/browser/stub/failure_display.rs` uses `__MEASURE_CLAMPED_TEXT__`, so the comment finder cannot list it.
- **`validate_docs.py --path` (found in the audit, 2026-10-25).** It compared a tuple with a list, so it rejected every file. Fixed, with a test that fails on the old code.
- **79 — `ScriptedModel` fails on an unused reply.** `Drop` also fails when a scripted reply was never used, and names each one. `.optional()` marks one reply as allowed to stay unused; only the stop-row script in `tests/http/races.rs` uses it. 23 tests lost a dead script line; no assertion changed.

- **91 — a live test says whether it ran.** The `llm` nextest profile shows the output of passing tests (`success-output = "immediate"`), and each test in `tests/llm/` prints `Running against <provider>` or `Skipping: <KEY> not set`, so the `--llm-only` log names what reached a provider.
- **101 — `clippy` runs the guardrails (2026-11-29).** Option A, built by [issue 45](../../issues/closed/45-task-apply-the-guardrail-value-audit.md): the step fell to about 13 s, so `python build.py clippy` runs it after the lint. [Ticket](./issues/101-free-fn-guardrail-only-in-the-full-gate.md).
- **97 — a worktree probe gets the API keys.** `build.py run` links the main checkout's `.env` into a linked worktree that has none, so the server reads the keys and the agent does not. The cwd route is rejected: it reads the main `data/`. [Ticket](./issues/97-worktree-probe-server-has-no-api-keys.md).
- **96 — whole-file comment scope is intended (2026-11-14).** Decision 12 stands: the changed-lines filter and the outside-the-diff rule are rejected. Step 1 of `chronicler-comment-fixer/SKILL.md` now says the pass cleans whole files, not a diff. The user also ruled that fewer comments is the goal, so a deletion the KEEP test justifies stands, even when the comment states a real rule.
- **118 — the prompt assembler has its own seam contract (2026-11-14).** The length cap was a symptom: `narrator_tests.rs` (1,978 lines for a 206-line `narrator.rs`) tested `PromptAssembler` through `narrate()`. The assembly cases moved, with `assembler-` ids, to `src/application/prompting/assembler_tests.rs` (58 cases, 1,482 lines), which call `assemble()` and `plan_cut()` directly. The Narrator keeps its own 27 cases (763 lines). `tests/STRATEGY.md` names the assembler as a box inside the Narrator. No guardrail change: the split-name exemption and a higher cap were not needed.

- **Coordinator fix, 2026-11-28 — a delegated `/code-review` is not the end of the task.** Two of two delegates that ran `/code-review` inside a larger task ended with the review report (sessions `185df44e-…`, `d0957484-…`), though the brief said not to stop. Step 5 of `.agents/skills/code-review/SKILL.md` now ends: "When this review is one step of a larger task, the report is not your final answer. Fix the findings, run the checks again, and finish the task." Unchecked: no delegated run since. Source: tickets [08](../../_closed/unclebob-quality-tools/issues/08-build-jscpd-summary-and-gate.md) and [09](../../_closed/unclebob-quality-tools/issues/09-task-clean-up-production-duplicates.md) of the Uncle Bob map.
- **132 — mutation runs test a snapshot commit.** `mutants start` (both forms; `--all` without `--commit` too) tests a snapshot commit of the caller's working tree, made through a temporary index with a fixed identity; the `src/`-only copy-in and its folder list are gone. Replay of ticket 26: 29 mutants instead of 182, baseline passed.
- **135 — no `tmp/` links in work records.** Fixed by `f9b4877b` (another session): the wiki page cites the git-ignored reports as paths; a fresh worktree passes the gate.
- **126 — a part-2 deletion quotes the reason the code carries (2026-12-05).** Options A, B and C in `chronicler-comment-fixer/SKILL.md`: KEEP part 2 says the symbol must carry the reason, not only the subject or the mechanism; each part-2 deletion, also a reason sentence cut inside a rewrite, quotes the symbol and the words of the reason, or the comment is kept; the worked-example table has its first KEEP row (an order of steps above a `?`). Cause found: the fixer misapplied its own test (five efforts, about 1 in 10 deletions restored by the standards review), not a strict reviewer. Unchecked: no comment pass since. The ticket text is in git history.
- **148 — a failed Vale step shows its errors (2026-12-06).** The Failures block of `build.py` prints the `error` alerts of the `vale` step with their file and line, then the summary line, so a warning after the error no longer hides it. Other plain steps keep the last lines.
- **149 — the probe start recipe works in a sub-agent (2026-12-06).** Option B. `chronicler-ui-investigator` starts the server with a plain background command, alone in its call, with no `nohup`. The skill keeps "use the real Connections": the owner sees no need for a free test Connection, because the default Connection serves a probe; the mock in that session came only from a brief that asked to save turns.
- **121 — the verify-gate warning has a short path (2026-12-06).** Option C. The warning and `verify-gate/SKILL.md` say: when the model describes nothing the change touches, run `record --function NAME` and state the judgement in the report, because `check.py` proves nothing when the model did not change.

- **157 — moved out (2026-12-10).** The replay question moved to the [`prompt-evals`](../prompt-evals/map.md) map, ticket [Decide what the eval loop must do](../prompt-evals/issues/03-eval-loop-design.md), which holds its options. The file is deleted.
- **167 — comment-fixer verification matches touched file types (2026-12-13).** `.agents/skills/chronicler-comment-fixer/SKILL.md` §3 (`Verify`) now picks checks by edited file type: `clippy` for `.rs`, `docstrings` + `py-tests` (scoped to matching test modules when clear) for `.py`, `guardrails` for `assets/*.js` or `assets/*.html` when no `.rs` changed, and finder re-run only for `.css`. The ticket file is deleted.
- **168 — `/simple-after-plan` is model-invocable (2026-12-13).** Removed `disable-model-invocation: true` from `.agents/skills/simple-after-plan/SKILL.md` and noted in its description to run it after a build branch finishes and before proposing a merge to `main`. The ticket file is deleted.
- **105 and 156 — no comments in `VerifyGate.tla`; keep rule docs only in `verify-gate/SKILL.md` (2026-12-13).** Checking verbatim spec quotes automates three-way copy-paste, and any comment edit inside `.tla` invalidates all 15 diagram hashes (156). Instead, `VerifyGate.tla` holds pure TLA+ with no comments, and `.agents/skills/verify-gate/SKILL.md` owns the rule-to-scenario index (scenario IDs plus short, stable invariant lines, with explicit rules on what belongs there). Existing comments and quotes are stripped in [`turn-flow` ticket 05](../turn-flow/issues/05-task-extend-verify-gate-for-status-read-preset-check-and-draft-game.md). Both ticket files are deleted.
- **146 — accept comment-fixer deletions unilaterally and run it after code review (2026-12-13).** Landed in `eef39e42`. Agents kept pushing back on and reverting `/chronicler-comment-fixer` deletions. `.agents/skills/simple-after-plan/SKILL.md` now runs `/document-review` and `/code-review` first (steps 2–3), then runs `/chronicler-comment-fixer` in step 4 and accepts its comment deletions and rewrites unilaterally (restoring a comment only if step 5 fails a guardrail), verifying only reshape flags. Slice mode step 2 checks `spec, standards and docs` rather than comments, and `.agents/skills/chronicler-comment-fixer/SKILL.md` dropped `; the caller checks each one` from `# DELETED REASONS:`. The ticket file is deleted.
- **165 — moved out (2026-12-13).** Settled in the [`test-suite-lean`](../test-suite-lean/map.md) map, ticket [Decide the spec-to-test contract](../test-suite-lean/issues/01-grilling-spec-to-test-contract.md) (answers 8 and 11): scenario numbers are unique per spec file, `validate_feature_spec.py` fails on a repeat in one file, and every scenario reference names its spec file. The build is [Implement the spec-to-test contract](../test-suite-lean/issues/08-task-implement-spec-to-test-contract.md). The ticket file is deleted.
- **150 — a child's task survives compaction (2026-12-15).** Blackhole's summary keeps each user message only up to 256 non-stop words, and a sub-agent's brief is its first user message. `agent-extensions` v0.1.10 (`6cadb99`) puts each child's full task back right after the newest compaction summary through pi's `context` event; it changes nothing before the first compaction. The roles that list their tools got `recall`. A live trial (3 arms × 3 runs, `implementer`): task put back 3/3, today 2/3, steps first (option A) 2/3 with the later rules lost. Options A, B, C and E are not adopted. Evidence: [`assets/150-compaction-trial/`](./assets/150-compaction-trial/) and `~/.local/share/chronicler-evidence/retro-issue-bucket/150-compaction-trial/`. The ticket file is deleted.

## Won't do

<!-- one line per dropped finding: the symptom, so a new finding can be matched, and the reason -->

**User decisions (2026-10-25, see `audit.md`).**

- **09 — Restructure `AGENTS.md` or move the generated Structure block out of it.** The always-loaded file, with the block, has value now.
- **Shared-checkout collisions (D2).** `git add -A` or "commit all" sweeps in another effort's work (13); a review bundle holds other efforts' files (32); a commit in the same message as its edit sees the old tree (46); the next free ticket number differs between checkouts (47); parallel tickets conflict on a shared counter such as `REQUIRES_MIGRATION_TEST_COUNT` (02); parallel briefs each write their own conventions (17); the resolve step falls between the coordinator and the commit session (01). Accepted: many efforts share one checkout, and the user often tells an agent on purpose to commit every change.
- **Ticket text against docs and code (D3).** A doc review deletes a line that a resolved ticket's Answer says the doc carries (42); a Done-when and its Answer state different rules (45); a plan's test rows or Done-when lines contradict its Content items or `CONTEXT.md` (81). Authority order: a ticket is the acceptance target only for the change that implements it; after that it is a record, and the specs, the docs and the code are the truth. `document-review` already skips `.scratch/`, and the Spec axis already reads only the change's own tickets.
- **82 — Lint the recurring `docs/diataxis/` review findings** (negative explaining, code-indexing, edge cases, term reuse). Measured on 25 findings in 10 slices: a lint would have saved 0 of 10 fix rounds. The review stays the check.
- **16 — Validate a skill edit with a clean-context run.** Not required; the first real run of the skill is its test.

**"Remember to check X" rules.** A rule in a skill or a brief does not hold, and the review already caught each case.

- **24 — A research answer leaves out the adjacent gaps the recon found.**
- **34 — A change to a port's contract does not list every caller.** The spec reviewer listed them without being told.
- **51 — A branch of a design rule has no test.** The doc review caught it.
- **75 — A lead's delegate brief has an unresolved reference, a stale premise, a UI name that does not exist (33), or an edit list not built from the tree (56).** The delegate's report caught each case.
- **84 — An implementer re-runs `clippy`, `test-pattern` and the gate many times in one task.** The rule from 03 did not hold; refusing a repeat on an unchanged tree saves little.

**Model slips and one-offs.** A loud error or the next run corrects them; a rule costs more than the slip.

- **06 — An escaping assertion uses the wrong entity form (`&lt;` against Askama's `&#60;`).** The test fails loudly.
- **08 — `read` with `limit=0` returns no content.** Harness behaviour.
- **19 — A GitHub-side push failure is retried many times.** An external outage; the `commit-and-push` skill is deleted.
- **20 — The agent does not know to recover a ticket's answer with `session_search` / `session_read`.** Naming the tool once was enough.
- **21 — A brief tells a reviewer to skip `tooling.patch`.** One hand-written brief.
- **58 — The fixed point of a review for a multi-branch effort is unclear.** The user named it once.
- **63 — `rg -r` / `rg -rn` read as recursive** (in ripgrep `-r` is `--replace`). The owner may still add a deny rule in the permission config.
- **66 — A scout reads "do not run `build.py`" as a ban on `validate_docs.py`.**
- **69 — Regex heredocs for a rewrite of many call sites fail.** Model capability; no codemod dependency.
- **77 — A plan asks for a free fn that the free-fn guardrail refuses.** The guardrail message teaches the fix.

**Other.**

- **28 — A usage-evidence phase in `chronicler-docs-hygiene`.** The user asks for usage archaeology when needed; no skill is needed for that.
- **61 — A close-out operation for a wayfinder execution map.** No agent failed because of it.
- **31 — Skip the browser tier when its inputs are unchanged.** `--no-browser` covers it; the skip would have saved no run.

**Audit closes (2026-10-25, user).**

- **71 — `/test-police` builds coverage in its own cold target dir (2 × 7.4 GiB, 877 s).** Deliberate: coverage overrides `RUSTC_WRAPPER` and needs a dedicated `--target-dir` (`ENVIRONMENT.md`, Coverage). The wrong `cd` line is gone.
- **27 — Review findings carry no evidence class, so the lead applies all.** Step 12 of the after-plan skill already says to verify each finding.
- **54 — A spec scenario's Given is a state no client request can reach.** The review found all six cases.
- **10 — Grilling questions cite opaque ids or ask about things the user cannot control.** `grilling/SKILL.md` already says to restate the context and assume the user has not read the files.
- **38 — Long "why" comment blocks in dense files.** `check_long_comment_runs` (`tests/infrastructure/guardrails/style.rs`) fails on 5 or more comment lines in a row.
- **05 — A test reads a body with `to_bytes(…, <literal>)` and truncates.** The panic names the limit; the fix is local.
- **04 — Four stub fixtures (`games.html`, `prompt_presets.html`, `visual_sidebar.html`, `worlds.html`) are hand copies of template output and drift.** The drift happens only when one of those templates changes; it costs one hand edit, and the stub tests fail loudly.
- **26 — The probe server is pinned to port 3001 and one target dir.** It matters only when two probes run at once.

**Skipped (2026-10-25, user).**

- **64 — A script that prints a spec scenario by number (`--show`, `--next`; 36 was folded in).** Skipped by the user.

**Stale.** The premise no longer holds.

- **07** — a settings test slice matched a class prefix (the classes were renamed). **11** — `scout` has no shell (every role grants `bash`). **14** — a hand-typed route count in a doc (removed). **40** — the lead lost its file tools (delegation is now `.pi/extensions/delegate/`). **41** — a long delegated report was cut (the cut names `result.json`). **43** — `reviewer` has no shell.

**Folded into another ticket.** 15 into 65 (a removed route left in a skill); 70 into 62 (run builds in the foreground); 53 into 80 (done); 55 into 23 (a test that turns green in the step that changes its subject).

## Not yet specified

- **Findings not yet discovered.** Any improvement a later `/retro` run surfaces. It graduates into a ticket the moment its question is sharp.

## Out of scope

- **Chronicler Engine product defects.** They belong to the effort that owns the code, not to this bucket.
- **Re-running a retro to confirm a fix held.** A later `/retro` is a fresh run, not a ticket here.

## Open tickets

All are grilling (HITL) and unblocked. Each ticket names its source session in its Context. Source evidence for 10–29: [`assets/reflect-2026-10-07/`](./assets/reflect-2026-10-07/README.md). Verdicts for every open ticket: [`audit.md`](./audit.md).

- [23 — Make the mutation check unconditional for state-repair tests and fixtures](./issues/23-unconditional-mutation-check.md)
- [35 — Lint a spec scenario's shape and vocabulary](./issues/35-lint-spec-scenario-shape.md)
- [86 — Per-stage implement, review and fix loops move the code away from the approved plan](./issues/86-staged-fixes-drift-from-the-plan.md)
- [87 — Repeat one test until it fails, without a hand-written loop](./issues/87-repeat-a-test-until-it-fails.md)
- [88 — Grilling questions use review IDs and rest on facts nobody checked](./issues/88-grilling-questions-unreadable-and-unchecked.md)
- [90 — `pkill -f` kills the shell that runs it](./issues/90-pkill-f-kills-its-own-shell.md)
- [94 — The full gate regenerates the two generated docs instead of failing on them](./issues/94-gate-regenerates-the-two-generated-docs.md) (implementation of 89; not grilling)
- [95 — A ticket's doc step dictates sentences that break the doc rules](./issues/95-ticket-doc-steps-break-the-doc-rules.md)
- [98 — New tests land in legacy-list files, and no check stops them](./issues/98-new-tests-in-legacy-files.md)
- [99 — A delegated agent is told to run `/simple-after-plan`, which it cannot run](./issues/99-delegated-agent-told-to-run-simple-after-plan.md)
- [100 — The review bundle takes the whole tree, also the files of another session](./issues/100-review-bundle-takes-the-whole-tree.md)
- [102 — A spec scenario that the ticket's rule changes stays as it was, and the Spec review passes it](./issues/102-spec-scenario-against-the-ticket-rule.md)
- [103 — A Narration wraps its paragraphs in XML speaker tags](./issues/103-narration-writes-xml-speaker-tags.md) (a product fault, filed here by the owner to track a second case)
- [106 — The `/statechart` TypeScript has no working type check and no tests](./issues/106-statechart-scripts-have-no-type-check.md)
- [107 — The first TLC run of `/statechart` has no bound](./issues/107-statechart-first-run-has-no-bound.md)
- [108 — A doc sentence that fails Vale reaches a commit and blocks every gate after it](./issues/108-vale-runs-only-in-the-gate.md)
- [109 — The `grep * . *` denial costs a turn because its reason starts with the problem](./issues/109-grep-denial-reason-names-no-fix-first.md)
- [110 — `test-pattern` cannot select the tests of a spec scenario](./issues/110-test-pattern-cannot-select-a-scenario.md)
- [111 — The *Avoid* terms of `CONTEXT.md` have no check, so only a reviewer finds them](./issues/111-context-avoid-terms-have-no-check.md)
- [112 — The comment finder does not read `.mjs` or `.ts` files](./issues/112-comment-finder-skips-mjs.md)
- [128 — A seam recipe in `tests/AGENTS.md` points at a file that no longer shows the recipe](./issues/128-seam-recipe-exemplar-goes-stale.md)
- [129 — A day-long mutation run keeps the build slot, and a build loop waits up to 20 minutes for each step](./issues/129-build-slot-has-no-order.md)
- [130 — A rule moved to another tool can leave the narrow build loop, and the plan review does not ask](./issues/130-moved-rule-leaves-the-narrow-loop.md)
- [131 — A five-part issue goes to one implementer, which runs 93 minutes with three compactions](./issues/131-five-part-issue-to-one-implementer.md)
- [133 — A name-matching script stood in for the reading that the owner's rule required](./issues/133-name-match-script-stands-in-for-a-reading.md)
- [134 — A decision made after a background agent starts cannot reach it](./issues/134-a-decision-cannot-reach-a-running-agent.md)
- [136 — `generate_tests_structure_index.py --help` rewrites `tests/AGENTS.md`](./issues/136-index-script-ignores-help.md)
- [137 — A grilling ticket asked the owner a question he cannot judge](./issues/137-hitl-ticket-the-owner-cannot-judge.md)
- [138 — The full gate removes other worktrees, so a session in a linked worktree runs the gate step by step](./issues/138-full-gate-acts-on-other-worktrees.md)
- [141 — The verify-gate model reads the active Game where the code takes a Game id from the request](./issues/141-gate-model-hides-a-request-carried-game-id.md)
- [142 — A "fails before the fix" run is made on a hand-reverted tree, and is reported as the old code](./issues/142-fails-before-run-on-a-hand-reverted-tree.md)
- [143 — `mutants start` is refused while another run is live, and nothing starts the effort's run later](./issues/143-mutants-start-refused-and-no-later-start.md)
- [147 — A test of many carried-over values was red on one value only, and two reviews each found part of the gap](./issues/147-carry-over-test-red-on-one-value-only.md)
- [151 — A screenshot of a native confirm dialog hangs, and the browser notes do not say so](./issues/151-native-confirm-dialog-blocks-the-shot.md)
- [152 — A look prototype assumed a structure that no ticket had decided, and a whole build was undone](./issues/152-look-prototype-assumed-an-undecided-structure.md)
- [158 — A migration bumps the schema version in ten test literals, and a missed one fails only in the gate](./issues/158-a-migration-bumps-the-schema-version-in-ten-test-literals.md)
- [159 — The document review reads a moving tree and a two-dot diff, so it reports work that is not in the change](./issues/159-document-review-reads-a-moving-tree.md)
- [160 — A stub scenario started from a state the engine cannot produce, so it did not test the bug](./issues/160-a-stub-scenario-starts-from-a-state-the-engine-cannot-make.md)
- [161 — An agent that cannot start a sub-agent starts `pi` itself, and the machine runs out of memory](./issues/161-an-agent-starts-pi-itself-and-escapes-the-agent-limit.md)
- [162 — A trial client that dies leaves Autoplay playing, and its pack is lost](./issues/162-a-dead-trial-client-leaves-autoplay-spending.md)
- [163 — A passing test prints a work-record violation, and agents report it as a real problem](./issues/163-a-passing-test-prints-a-work-record-violation.md)
- [164 — A commit links to work records that are not committed, and every other branch fails the gate](./issues/164-a-commit-links-to-work-records-that-are-not-committed.md)
- [166 — The comment finder reports Python triple-quoted SQL strings as docstrings](./issues/166-comment-finder-flags-python-sql-strings-as-docstrings.md)
- [169 — Comment-fixer carve-outs miss `sleep` reasons, `src/lib.rs` deny rationales, and `src/`-only enum doc scope](./issues/169-comment-fixer-carve-outs-miss-sleep-reason-and-deny-rationales.md)
- [170 — Comment finder prints `SCENARIO:` carve-outs by default, overflowing read limits on test branches](./issues/170-comment-finder-prints-scenario-carve-outs-by-default.md)
- [171 — A sub-agent that starts background sub-agents loses its final report](./issues/171-a-sub-agent-with-children-loses-its-final-report.md)
- [172 — Parallel branches pick the same scenario number, and the clash shows only at merge](./issues/172-parallel-branches-pick-the-same-scenario-number.md)
- [173 — Tickets that exist only uncommitted in the main checkout cannot be updated from a worktree](./issues/173-worktree-agents-cannot-update-uncommitted-tickets.md)
- [174 — A timed-out browser batch names the batch, not the check that hung](./issues/174-a-timed-out-browser-batch-names-no-check.md)
- [175 — `test-pattern` with no matching test fails without saying why](./issues/175-test-pattern-hides-why-no-test-ran.md)
- [176 — `validate_feature_spec.py` does not check the highest-`N` scenario numbering rule](./issues/176-spec-numbering-highest-n-rule-unchecked.md)
- [177 — `chronicler-comment-fixer` Verify step omits `verify_coverage.py` for `coverage.toml` functions](./issues/177-comment-fixer-verify-omits-verify-coverage.md)
- [178 — `verify_coverage.py check` ignores new unlisted functions in covered files](./issues/178-verify-coverage-ignores-new-unlisted-functions.md)
- [179 — Missing `?v=` cache-bust bumps in `assets/index.html` rely on review](./issues/179-asset-cache-bust-versions-unchecked.md)
- [180 — Unused `pub fn` items and un-gated test-only wrappers in `src/` pass `clippy` silently](./issues/180-unused-pub-fn-in-src-passes-clippy.md)
- [181 — `verify_coverage.py record --function` self-stamps without a `VerifyGate.tla` diff go unaudited](./issues/181-unaudited-verify-coverage-record-self-stamps.md)
- [182 — No guardrail stops tier-1 HTTP tests from reading `Storage` directly](./issues/182-tier-1-http-tests-read-storage-directly-unchecked.md)
- [183 — A coordinator proposes a merge before `/simple-after-plan` has run](./issues/183-a-merge-is-proposed-before-simple-after-plan.md)
- [184 — Deleted spec scenario IDs cited in `.agents/skills/` go unchecked by validators](./issues/184-deleted-spec-scenarios-in-skills-unchecked.md)
- [185 — Retired scenario numbers can be reused silently because `validate_feature_spec.py` checks only live specs](./issues/185-retired-scenario-numbers-reused-silently.md)
- [186 — `build.py --test-timings` is gate-only and rejects single-tier steps like `browser`](./issues/186-build-py-test-timings-rejects-single-tier-steps.md)
- [187 — `implement-batch` Step 6 runs the final full gate before syncing a moved `main`](./issues/187-implement-batch-step-6-runs-gate-before-syncing-main.md)
