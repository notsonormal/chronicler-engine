# Map: retro issue bucket

Labels: wayfinder:map
Status: open

## Destination

Every retro finding about how agents work on this repo is dispositioned: decided by a grilling ticket, carried out as a fix, or dropped with a written reason. Findings arrive from `/retro` and `/reflect` sessions and become tickets; the bucket is kept empty of undispositioned findings.

## Notes

- **Domain.** How agents work on this repo: `AGENTS.md`, `CODING_STANDARDS.md`, `.agents/skills/`, `tests/infrastructure/guardrails/`, `scripts/`, `build.py`, the `.scratch` tracker, worktrees, and commits. Chronicler Engine product code is out of scope, except where a finding's fix is a guardrail or a script.
- **Tickets are sorted by their fix.** A check, a script or a correction to wrong text is a `build` ticket. A judgement call that needs the owner is a `grilling` ticket, and the agent never answers the user's side of the exchange. A "remember to check X" rule or a one-off model slip is not filed.
- **Source.** A `/retro` or `/reflect` session. One finding, one ticket, with the source session and the `file:line` evidence in its Context.
- **Check Won't do before filing.** A new finding that matches a line in [Won't do](#wont-do) is not filed. It is filed only with new evidence that defeats the recorded reason, and the ticket names that line.
- **A closed ticket is deleted.** Its gist goes to [Decisions so far](#decisions-so-far) (a fix landed) or to [Won't do](#wont-do) (with the reason). The full text stays in git history.
- **This map carries execution.** Wayfinder's plan-only default is overridden. A grilling that adopts a fix applies a one-file edit in its own session; anything larger graduates into an implementation ticket on this map.
- **Evidence is re-checked, not trusted.** A finding is a hypothesis, and the tree moves. Re-check the cited `file:line` before deciding.
- **Concurrency.** Other efforts edit this checkout at the same time. The user decides the scope of each commit.
- **Skills.** `/grilling` and `/domain-modeling` for every ticket. `/writing-for-agents` for any skill or `AGENTS.md` edit. `/code-review` for an implementation ticket.
- **Numbering.** A new ticket takes the next number after the highest number used. Closed tickets are deleted, so read the number here, and update this line when you file a ticket. The highest number used is 245. Numbers are never reused or reordered.
- **Audit.** [`audit.md`](./audit.md) (2026-10-25) sorts the open tickets by whether the fix changes what the next agent does. [`audit-2026-12-15.md`](./audit-2026-12-15.md) (2026-12-15) holds the ten groups that the agent proposed and the closes. The owner did not take all ten: he rejected group 8, took group 2 out of the batch, and group 10 was dropped as too messy.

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
- **101 — `clippy` runs the guardrails (2026-11-29).** Option A, built by [issue 45](../../issues/closed/45-task-apply-the-guardrail-value-audit.md): the step fell to about 13 s, so `python build.py clippy` runs it after the lint.
- **97 — a worktree probe gets the API keys.** `build.py run` links the main checkout's `.env` into a linked worktree that has none, so the server reads the keys and the agent does not. The cwd route is rejected: it reads the main `data/`.
- **96 — whole-file comment scope is intended (2026-11-14).** Decision 12 stands: the changed-lines filter and the outside-the-diff rule are rejected. Step 1 of `chronicler-comment-fixer/SKILL.md` now says the pass cleans whole files, not a diff. The user also ruled that fewer comments is the goal, so a deletion the KEEP test justifies stands, even when the comment states a real rule.
- **118 — the prompt assembler has its own seam contract (2026-11-14).** The length cap was a symptom: `narrator_tests.rs` (1,978 lines for a 206-line `narrator.rs`) tested `PromptAssembler` through `narrate()`. The assembly cases moved, with `assembler-` ids, to `src/application/prompting/assembler_tests.rs` (58 cases, 1,482 lines), which call `assemble()` and `plan_cut()` directly. The Narrator keeps its own 27 cases (763 lines). `tests/STRATEGY.md` names the assembler as a box inside the Narrator. No guardrail change: the split-name exemption and a higher cap were not needed.

- **Coordinator fix, 2026-11-28 — a delegated `/code-review` is not the end of the task.** Two of two delegates that ran `/code-review` inside a larger task ended with the review report (sessions `185df44e-…`, `d0957484-…`), though the brief said not to stop. Step 5 of `.agents/skills/code-review/SKILL.md` now ends: "When this review is one step of a larger task, the report is not your final answer. Fix the findings, run the checks again, and finish the task." Unchecked: no delegated run since. Source: tickets [08](../../_closed/unclebob-quality-tools/issues/08-build-jscpd-summary-and-gate.md) and [09](../../_closed/unclebob-quality-tools/issues/09-task-clean-up-production-duplicates.md) of the Uncle Bob map.
- **132 — mutation runs test a snapshot commit.** `mutants start` (both forms; `--all` without `--commit` too) tests a snapshot commit of the caller's working tree, made through a temporary index with a fixed identity; the `src/`-only copy-in and its folder list are gone. Replay of ticket 26: 29 mutants instead of 182, baseline passed.
- **135 — no `tmp/` links in work records.** Fixed by `f9b4877b` (another session): the wiki page cites the git-ignored reports as paths; a fresh worktree passes the gate.
- **126 — a part-2 deletion quotes the reason the code carries (2026-12-05).** Options A, B and C in `chronicler-comment-fixer/SKILL.md`: KEEP part 2 says the symbol must carry the reason, not only the subject or the mechanism; each part-2 deletion, also a reason sentence cut inside a rewrite, quotes the symbol and the words of the reason, or the comment is kept; the worked-example table has its first KEEP row (an order of steps above a `?`). Cause found: the fixer misapplied its own test (five efforts, about 1 in 10 deletions restored by the standards review), not a strict reviewer. Unchecked: no comment pass since. The ticket text is in git history.
- **148 — a failed Vale step shows its errors (2026-12-06).** The Failures block of `build.py` prints the `error` alerts of the `vale` step with their file and line, then the summary line, so a warning after the error no longer hides it. Other plain steps keep the last lines.
- **149 — the probe start recipe works in a sub-agent (2026-12-06).** Option B. `chronicler-ui-investigator` starts the server with a plain background command, alone in its call, with no `nohup`. The skill keeps "use the real Connections": the owner sees no need for a free test Connection, because the default Connection serves a probe; the mock in that session came only from a brief that asked to save turns.
- **121 — the verify-gate warning has a short path (2026-12-06).** Option C. The warning and `verify-gate/SKILL.md` say: when the model describes nothing the change touches, run `record --function NAME` and state the judgement in the report, because `check.py` proves nothing when the model did not change.

- **157 — moved out (2026-12-10).** The replay question moved to the [`prompt-evals`](../../_closed/prompt-evals/map.md) map, ticket [Decide what the eval loop must do](../../_closed/prompt-evals/issues/03-eval-loop-design.md), which holds its options. The file is deleted.
- **167 — comment-fixer verification matches touched file types (2026-12-13).** `.agents/skills/chronicler-comment-fixer/SKILL.md` §3 (`Verify`) now picks checks by edited file type: `clippy` for `.rs`, `docstrings` + `py-tests` (scoped to matching test modules when clear) for `.py`, `guardrails` for `assets/*.js` or `assets/*.html` when no `.rs` changed, and finder re-run only for `.css`. The ticket file is deleted.
- **168 — `/simple-after-plan` is model-invocable (2026-12-13).** Removed `disable-model-invocation: true` from `.agents/skills/simple-after-plan/SKILL.md` and noted in its description to run it after a build branch finishes and before proposing a merge to `main`. The ticket file is deleted.
- **105 and 156 — no comments in `VerifyGate.tla`; keep rule docs only in `verify-gate/SKILL.md` (2026-12-13).** Checking verbatim spec quotes automates three-way copy-paste, and any comment edit inside `.tla` invalidates all 15 diagram hashes (156). Instead, `VerifyGate.tla` holds pure TLA+ with no comments, and `.agents/skills/verify-gate/SKILL.md` owns the rule-to-scenario index (scenario IDs plus short, stable invariant lines, with explicit rules on what belongs there). Existing comments and quotes are stripped in [`turn-flow` ticket 05](../turn-flow/issues/05-task-extend-verify-gate-for-status-read-preset-check-and-draft-game.md). Both ticket files are deleted.
- **146 — accept comment-fixer deletions unilaterally and run it after code review (2026-12-13).** Landed in `eef39e42`. Agents kept pushing back on and reverting `/chronicler-comment-fixer` deletions. `.agents/skills/simple-after-plan/SKILL.md` now runs `/document-review` and `/code-review` first (steps 2–3), then runs `/chronicler-comment-fixer` in step 4 and accepts its comment deletions and rewrites unilaterally (restoring a comment only if step 5 fails a guardrail), verifying only reshape flags. Slice mode step 2 checks `spec, standards and docs` rather than comments, and `.agents/skills/chronicler-comment-fixer/SKILL.md` dropped `; the caller checks each one` from `# DELETED REASONS:`. The ticket file is deleted.
- **165 — moved out (2026-12-13).** Settled in the [`test-suite-lean`](../../_closed/test-suite-lean/map.md) map, ticket [Decide the spec-to-test contract](../../_closed/test-suite-lean/issues/01-grilling-spec-to-test-contract.md) (answers 8 and 11): scenario numbers are unique per spec file, `validate_feature_spec.py` fails on a repeat in one file, and every scenario reference names its spec file. The build is [Implement the spec-to-test contract](../../_closed/test-suite-lean/issues/08-task-implement-spec-to-test-contract.md). The ticket file is deleted.
- **150 — a child's task survives compaction (2026-12-15).** Blackhole's summary keeps each user message only up to 256 non-stop words, and a sub-agent's brief is its first user message. `agent-extensions` v0.1.10 (`6cadb99`) puts each child's full task back right after the newest compaction summary through pi's `context` event; it changes nothing before the first compaction. The roles that list their tools got `recall`. A live trial (3 arms × 3 runs, `implementer`): task put back 3/3, today 2/3, steps first (option A) 2/3 with the later rules lost. Options A, B, C and E are not adopted. Evidence: [`assets/150-compaction-trial/`](./assets/150-compaction-trial/) and `~/.local/share/chronicler-evidence/retro-issue-bucket/150-compaction-trial/`. The ticket file is deleted.

- **129 — the build slot serves its waiters in order (2026-12-06).** The owner chose a fair order (option A), built in [issue 55](../../issues/closed/55-the-build-slot-serves-its-waiters-in-order.md). [Issue 54](../../issues/closed/54-test-runs-leave-the-build-slot.md) took test runs out of the slot. A wait of 3–5 minutes in the queue is normal and does not reopen it.
- **94 — the gate regenerates `http_routes.md` (2026-10-31).** Landed in `87122efa`: when fmt runs, the gate runs `http-routes` in place of `http-routes-check`. The `guardrails.md` generator was deleted later (`56415d33`).
- **139 — the snapshot keeps a same-second edit (2026-12-15).** Fixed by `cd2d40e3`: `scripts/mutation.py` copies the index with `shutil.copy2`, so an edit of the same size in the same second stays in the snapshot. A test pins it.
- **141 — the verify-gate model names what it leaves out (2026-12-15).** Option D. `verify-gate/SKILL.md` lists what the model leaves out. It has a bullet: a reset acts on the Game of its request only while that Game is active.
- **158 — one constant holds the schema version (2026-12-15).** Option A. `LATEST_VERSION` in `plumbing.rs` is `pub(crate)`, and the tests assert against it, so a migration needs no version edit in a test.
- **103 — moved out (2026-12-15).** The Narration XML speaker tags are a product fault, not a retro finding. They moved to one-off issue [93](../../issues/pending/93-bug-narration-writes-xml-speaker-tags.md). The file is deleted.
- **187 — a moved `main` is merged before the final gate (2026-12-15).** `.agents/skills/implement-batch/SKILL.md` step 6 merges `main` into the integration branch, if it moved, before the final `/simple-after-plan` gate.
- **114 — the document review always runs and covers the docs of the changed code (2026-12-15).** `.agents/skills/simple-after-plan/SKILL.md` step 2 runs it for every scope. It covers the changed `.md` files and the docs that describe the changed code.
- **115 — retro findings are sorted by their fix (2026-12-15).** `simple-after-plan` step 6: a check, a script or a correction to wrong text becomes a `build` ticket, and a judgement call becomes a `grilling` ticket. A "remember to check X" rule or a slip is not filed. `chief-of-staff` files its retro candidates the same way.
- **155 and 173 — work records are committed before a worktree is made (2026-12-15).** `AGENTS.md` lets a commit on `main` that touches only `work/` and stages each path by name go without approval. `implement-batch` step 2 commits the batch's work records before it makes the integration worktree.
- **194 — comment cleanup runs once per effort, not per slice (2026-12-15).** Option A: removed "cleans its own comments" from Slice mode step 1 of `.agents/skills/simple-after-plan/SKILL.md` and stated in Slice mode step 5 that `/chronicler-comment-fixer` and the retro both run once per effort. The ticket file is deleted.
- **192 — failing `TestServer` logs survive port reuse (2026-12-15).** `TestServer` keeps bounded live tees (`tmp/test_server_logs/{port}_{stream}.log`) on passing runs, stops/drains with a bounded wait before releasing the port lock, and preserves both streams under `tmp/test_server_logs/failures/` on panic or undisarmed drop in `FullStackRunner`, attaching paths to `CheckReports`. Pinned in `tests/bootstrap/run_branches.rs`. The ticket file is deleted.
- **193 — `scripts/cdp.mjs click` focuses elements before clicking (2026-12-15).** `buildClickExpression` (shared by `clickStr` and `loadAllStr`) calls `el.focus({ preventScroll: true })` before `el.click()`, CLI init runs only under `isMainModule()`, and `scripts/tests/test_cdp.py` pins the behaviour. `.agents/skills/chronicler-ui-investigator/ENVIRONMENT.md` notes the local patch. The ticket file is deleted.
- **171 — background sub-agent answers arrive in time and once (2026-12-16).** Fixed in `pi-inline-subagents` (`notsonormal/agent-extensions` `v0.1.11`, loaded by `.pi/settings.json`). An answer enters its parent at the next pause between tool calls (`turn_end`), each answer enters once (`subagent_send` carries a held answer in its result), a new `subagent_wait` tool waits for answers, and a delegating sub-agent is told that its parent receives only its last message. Plan, checks and accepted risks: [`old-docs/archived-plans/subagent-answers-in-time.md`](../../../old-docs/archived-plans/subagent-answers-in-time.md). The interim workaround (foreground slices, or `subagent_send` to collect) is no longer needed. The ticket file is deleted.
- **90 — `pkill -f` kills its own shell.** The owner added a deny rule `"pkill -f *"` to `.pi/extensions/pi-permission-system/config.json` (2026-12-16) whose reason names `pkill -A -f`: procps-ng 4.0.4's `-A` skips the command's own parents. Only the form that caused every case is blocked; `pgrep -f … | kill` (two cases) is left alone.
- **216 — SQLite opens in WAL mode (2026-12-17).** `DbPool::new` sets a 5 s busy timeout and `journal_mode = WAL` before the migrations, and refuses with `EngineError::Config` a file-backed database that SQLite cannot put in WAL mode (`:memory:` stays `memory`). `tests/storage/db.rs` pins WAL and a reader during an open write transaction (fails on the old code). `reference/storage.md` (Concurrency) and `explanation/storage_design.md` say a plain copy of the `.db` is complete only with the server stopped; `sqlite3 <db> ".backup"` copies a live one. The same branch split three sentences that failed Vale on `main` (see 211). The ticket file is deleted.
- **221 — continue a stopped trial Game.** Owner chose option A (2026-12-17). `trial.py resume <pack>` continues the pack's Game to its Budget and appends each earlier stop to `resumed_after` in `run.json`; token and restart limits count per pass. `trial.py run` refuses an existing `trial-{repeat}` folder. Open: `resume` does not re-check the Connections or the history size.
- **223 — scenarios numbered per spec file as plain whole numbers (2026-12-18).** The first version (a check that Feature numbers are unique across files) was rewritten in a grilling: it reversed the spec-to-test contract and its premise was false. Every spec file now numbers its scenarios 1, 2, 3 in file order; tags and references moved with them, and the before/after tag lists are identical (806 tags). `tests/STRATEGY.md` Numbering is "highest number in its file plus one"; "never reuse" is dropped. The one-off script and the old-to-new table are in [`assets/223-scenario-renumbering/`](./assets/223-scenario-renumbering/). Merged as `2ef1e026`. The ticket file is deleted.
- **113 — the review checklist asks for defects (2026-12-18).** Option A: the Standards section of `docs/agents/review-checklist.md` gained point (c), each defect, whether or not a spec or a standard names it. The `/code-review` Standards reviewer and the slice reviewer read it. Comparison-research ticket 21 closed with it.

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

- **93 — The delegate tool is missing, so the subagent steps of the after-plan skills cannot run.** `.pi/extensions/delegate/` is gone. Delegation is now `pi-inline-subagents` from `agent-extensions`.
- **98 — New tests land in legacy-list files.** The legacy list and `unit_test_allowlist.rs` are gone (`bc057a3c`). `tests/STRATEGY.md` rule 2 limits unit tests.
- **99 — A delegated agent is told to run `/simple-after-plan` and cannot.** Since `agent-extensions` `3e508d4` (2026-12-12) a sub-agent can start sub-agents.
- **109 — The `grep * . *` denial reason starts with the problem.** The grep deny rules were removed in `852954d2`. The `timeout` denial already names the fix.
- **134 — A decision made after a background agent starts cannot reach it.** `subagent_send` sends a message to a running sub-agent.
- **136 — `generate_tests_structure_index.py --help` rewrites `tests/AGENTS.md`.** The script is gone (`56415d33`), and no writing script lacks argument parsing.

**Folded into another ticket.** 15 into 65 (a removed route left in a skill); 70 into 62 (run builds in the foreground); 53 into 80 (done); 55 into 23 (a test that turns green in the step that changes its subject).

**Owner decisions (2026-12-15).**

- **111 — The *Avoid* terms of `CONTEXT.md` have no check, so only a reviewer finds them.** A check of the Avoid terms gives false positives, and a common word on the list does no harm (owner, 2026-12-15).
- **182 and 120 — No guardrail stops tier-1 HTTP tests from reading `Storage` directly.** A guardrail would need lists of read methods and helpers across 29 test files. The rule stays review-only (owner, 2026-12-15).

**Audit closes (2026-12-15, owner).** Low value, with the reason from [`audit-2026-12-15.md`](./audit-2026-12-15.md).

- **35 — Lint a spec scenario's shape and vocabulary.** The cited identifiers are reworded, and a shape lint would flag valid multi-Given blocks. File the identifier regex alone if it recurs.
- **86 — Staged implement, review and fix loops move the code away from the approved plan.** The run after the two cases did not repeat it. The fix is lead discipline, not tooling.
- **88 — Grilling questions use review IDs and rest on facts nobody checked.** Won't do 10 applies, and `grilling/SKILL.md` already says to state the effect and to find the facts.
- **92 — A Playwright click that scrolls closes the error popover it opens.** One session, fixed locally in `tests/browser/stub/dialog.rs`. Add a shared helper only if a second check hits it.
- **95 — A ticket's doc step dictates sentences that break the doc rules.** The document review catches each case. The owner accepts the cost.
- **106 — The `/statechart` TypeScript has no type check and no tests.** The fork changes seldom. Reopen it when the fork is edited again.
- **107 — The first TLC run of `/statechart` has no bound.** `statechart/SKILL.md` says one config per call and a background run above about 1,000,000 states.
- **125 — `trial.py compare` overwrites the reference trial's `compare.md`.** One session, and the file is regenerated from the packs, so no data is lost.
- **128 — A seam recipe in `tests/AGENTS.md` points at a file that no longer shows it.** Fixed and caught by review. Reopen it when a second recipe drifts.
- **130 — A rule moved to another tool leaves the narrow build loop.** Fixed, and `scripts/tests/test_build_cli.py` pins the order of the `clippy` steps.
- **133 — A name-matching script stood in for the reading that the owner's rule required.** One case, caught by the spec review. It matches the vigilance rules.
- **137 — A grilling ticket asked the owner a question he cannot judge.** Same family as 88. A "coordinator checks X" rule does not hold.
- **138 — The full gate removes other worktrees, so a linked-worktree session runs it step by step.** `remove_worktrees.py` vetoes dirty, locked, unpushed, young and in-use trees, so no work is lost.
- **143 — `mutants start` is refused while another run is live, and nothing starts the effort's run later.** The refusal prints "Not started", and mutation is never a gate, so a missing run costs nothing.
- **144 — A sub-agent that polls a long mutation run loses its work when it dies.** Rare, and the cause is unproven. The after-plan skills now say `mutants start` returns at once and runs detached.
- **145 — Closing a retro ticket leaves links to it broken.** The gate step `validate-work-records` fails loudly on a dangling link. Fix each link before you delete a file.
- **152 — A look prototype assumed a structure that no ticket had decided.** One case, and the owner caught it before the merge. A judgement rule does not hold.
- **154 — A sub-agent's foreground call over five minutes makes its next turn re-read the context.** A cost note of about $1.60 per long run. The premise may be gone, because a sub-agent can run with `PI_CACHE_RETENTION=long`.
- **160 — A stub scenario starts from a state the engine cannot make.** It matches Won't do 54, and the review found the case.
- **161 — An agent that cannot start a sub-agent starts `pi` itself.** Since `agent-extensions` `3e508d4` each sub-agent prompt says to never start `pi` from bash.
- **162 — A trial client that dies leaves Autoplay playing.** The Cycle count bounds the run, and `trial.py rebuild` rebuilds a lost pack. One incident.
- **164 — A commit links to work records that are not committed.** It matches Won't do D2. One incident, and the gate on the next branch is the check.
- **172 — Parallel branches pick the same scenario number.** `validate_feature_spec.py` fails on a repeat in one file at merge, and no failure has followed.
- **176 — `validate_feature_spec.py` does not check the highest-`N` numbering rule.** Legacy drift makes a file-only check useless, and the review caught the one case.
- **178 — `verify_coverage.py check` ignores new unlisted functions in covered files.** The docstring states it as the design, and a check would flag every helper. The reviewer is the check.
- **181 — `verify_coverage.py record --function` self-stamps go unaudited.** Decision 121 chose the short path on purpose, and the statement in the report is the audit trail.
- **183 — A coordinator proposes a merge before `/simple-after-plan` has run.** The owner's merge approval is the check. The vigilance rules apply.
- **185 — Retired scenario numbers are reused silently.** One case, caught by review with `git log -S`. A check needs the git history.
- **186 — `build.py --test-timings` rejects single-tier steps like `browser`.** A rare flag with a loud error.
- **177 — The Verify step of `chronicler-comment-fixer` omits `verify_coverage.py`.** Moot: build ticket 190 makes a comment-only edit keep the coverage hash.
- **108, 153, 163, 123, 175, 119 and 87 — `build.py` says what failed, and `clippy` runs Vale (2026-12-15).** `python build.py clippy` runs Vale after the fmt check (the full gate still runs it once), and the `AGENTS.md` `clippy` line names it. A Vale error in the Failures block shows Vale's `Match` with the file and line (for `SentenceLength` the `Match` is one token, accepted). A passing `py-tests` run prints no validator, `argparse`, `FAIL:` or `Asset not found` line (guarded by `scripts/tests/test_py_tests_quiet.py`, about 3 s). A failed `py-tests` lists the unittest `FAIL:`/`ERROR:` ids; a nextest step with no failed test shows nextest's `error:` line; `N not run` adds `(add --no-fail-fast to run them)`. `test-pattern --repeat N` runs `--stress-count N` and the epilogue prints `repeat: k of N runs passed`. Built as build ticket 188.
- **166, 170, 112 and 169 — the comment finder reads Python, spec tags and `.mjs`/`.ts` (2026-12-15).** Python docstrings are found with `ast` and every `#` comment with `tokenize`, so a triple-quoted SQL string is not listed. `// [docs/specs/<spec>.md] SCENARIO: N.N` lines are skipped and counted in the header (`Skipped SCENARIO: N`). Every mode reads `.mjs` and `.ts`. The `SKILL.md` list names eight machine-enforced comment classes, with the `sleep` reasons, the `src/lib.rs` deny rationales and `src/`-only enum-variant docs. Built as build ticket 189.
- **127 — the gate-model hash ignores comments (2026-12-15).** `scripts/verify_coverage.py` hashes each function and trait impl block with comments blanked and whitespace outside literals collapsed (needed so deleting a comment keeps the hash). All 88 entries of `coverage.toml` were migrated; none warned before, so none got a fresh stamp for a stale model. Built as build ticket 190.
- **174 — a browser check names itself before it runs (2026-12-15).** `CheckReports::record` prints `start <check>` to stderr before the check runs, so a nextest timeout of a browser batch shows the hung check in the build log (nextest already keeps the output of a timed-out test; proven with a check that hangs on purpose). The per-check summary lines became one `timings:` line per batch, with each check's name, time and status, so a passing run prints one line per check; `--test-timings` reads that line. Built as build ticket 191.
- **179 — assets revalidate instead of version numbers (2026-12-15).** Every response of the `/assets` service and the asset fallback carries `Cache-Control: no-cache`, so the browser asks on each page load and an unchanged file answers `304`; the 16 `?v=N` numbers are gone from `assets/index.html`. Built as [issue 92](../../issues/closed/92-feature-assets-revalidate-instead-of-version-numbers.md) (spec scenarios 39.28 and 39.29).

**Owner decisions (2026-12-18).**

- **124 — A test that was weakened to pass gets through both reviews.** One case (2026-11-22) and no repeat. `CODING_STANDARDS.md` already says a test must be able to fail, and reviewers caught each loosened check they saw since.
- **147 — A test of many carried-over values was red on one value only.** Two reviews found the gap, and they found the same-day repeats too. A check per asserted value costs every test for a rare fault.
- **142 — A "fails before the fix" run is made on a hand-reverted tree, and is reported as the old code.** Option C, no tool and no rule. A fix's test often calls code that only the fix creates, so it cannot run on the old code. The false claim came from a rule that required the run: end condition 2 of the invariant-audit map, which no longer asks for it. In 31 bug fixes since 2026-10-19, only 1 shows a red run before the fix, and no count shows a fix's test that passes without its fix. A report says "not run" when it did not run the test on the old code.

## Not yet specified

- **Findings not yet discovered.** Any improvement a later `/retro` run surfaces. It graduates into a ticket the moment its question is sharp.

## Out of scope

- **Chronicler Engine product defects.** They belong to the effort that owns the code, not to this bucket.
- **Re-running a retro to confirm a fix held.** A later `/retro` is a fresh run, not a ticket here.

## Open tickets

Each ticket names its source session in its Context. Source evidence for 23: [`assets/reflect-2026-10-07/`](./assets/reflect-2026-10-07/README.md). Verdicts: [`audit.md`](./audit.md) and [`audit-2026-12-15.md`](./audit-2026-12-15.md).

- [195 — `scripts/vale_lint.py --fix` passes `--mode=auto`, which the installed Vale rejects](./issues/195-build-vale-fix-passes-an-unknown-flag.md)
- [196 — A passing `py-tests` run still prints script paths, request lines and `ResourceWarning`s](./issues/196-build-passing-py-tests-still-print-noise.md)
- [197 — The prerequisites in `build.py` and `README.md` disagree with each other and with the gate](./issues/197-build-prerequisites-text-disagrees-with-the-gate.md)
- [198 — `/implement-batch` leaves a slice's gate red on the map links, and its branch cleanup fails](./issues/198-build-implement-batch-skill-misses-two-steps.md)
- [199 — `scripts/close_map.py` and `scripts/validate_work_records.py` ignore `work/wayfinder-maps/` paths in `scripts/`](./issues/199-build-close-map-and-validator-check-scripts-work-paths.md)
- [200 — `build.py` skips `py-tests` when `work/` changes, even though `scripts/tests/` reads `work/` assets](./issues/200-grilling-py-tests-skip-on-work-changes.md)
- [23 — Make the mutation check unconditional for state-repair tests and fixtures](./issues/23-unconditional-mutation-check.md)
- [100 — The review bundle takes the whole tree, also the files of another session](./issues/100-review-bundle-takes-the-whole-tree.md)
- [102 — A spec scenario that the ticket's rule changes stays as it was, and the Spec review passes it](./issues/102-spec-scenario-against-the-ticket-rule.md)
- [110 — `test-pattern` cannot select the tests of a spec scenario](./issues/110-test-pattern-cannot-select-a-scenario.md)
- [116 — The "Highest number used" line of this map has no check](./issues/116-highest-number-line-has-no-check.md)
- [117 — A second review bundle of the same commit and mode fails on its default path](./issues/117-review-bundle-refuses-second-run.md)
- [122 — Every writing and reviewing role runs on the Anthropic plan and stalls at its 5-hour limit](./issues/122-anthropic-only-roles-stall-at-usage-limit.md)
- [131 — A five-part issue goes to one implementer, which runs 93 minutes with three compactions](./issues/131-five-part-issue-to-one-implementer.md)
- [151 — A screenshot of a native confirm dialog hangs, and the browser notes do not say so](./issues/151-native-confirm-dialog-blocks-the-shot.md)
- [159 — The document review reads a moving tree and a two-dot diff, so it reports work that is not in the change](./issues/159-document-review-reads-a-moving-tree.md)
- [180 — Unused `pub fn` items and un-gated test-only wrappers in `src/` pass `clippy` silently](./issues/180-unused-pub-fn-in-src-passes-clippy.md)
- [184 — Deleted spec scenario IDs cited in .agents/skills/ go unchecked by validators](./issues/184-deleted-spec-scenarios-in-skills-unchecked.md)
- [201 — `build.py` `--- Failures ---` epilogue hides `duplicates` causes behind trailing test clones](./issues/201-build-duplicates-failure-hidden-behind-test-clones.md)
- [202 — `/chronicler-comment-fixer` verifies `.rs` edits with `clippy` only and misses `duplicates` gate failures](./issues/202-build-comment-fixer-misses-duplicates-gate.md)
- [203 — Build: fix pre-existing accuracy errors in `ENVIRONMENT.md` and `chronicler-ui-investigator/ENVIRONMENT.md`](./issues/203-build-environment-md-preexisting-accuracy.md)
- [204 — Browser tests still poll `edit-dialog.open` directly instead of `support::wait_until_dialog_closed`](./issues/204-browser-tests-poll-edit-dialog-open-directly.md)
- [205 — Bootstrap stdout-tee tests read the live tee file before the drain thread flushes the boot line](./issues/205-build-bootstrap-tee-tests-race-stdout-drain.md)
- [206 — `scripts/validate_feature_spec.py` allows `SCENARIO:` tags inside `TAG_EXEMPT_FILES`](./issues/206-build-validate-feature-spec-forbids-tags-in-exempt-files.md)
- [207 — `scripts/prepare_review_bundle.py` rejects `--branch`, breaking `/simple-after-plan`'s single-scope workflow](./issues/207-build-prepare-review-bundle-accepts-branch-flag.md)
- [208 — `scripts/eval/versions.py` duplicates `ResponseLength::prompt_text()` without a Rust parity test](./issues/208-build-parity-check-response-length-prompt-text.md)
- [209 — `prompt-evals-2` map requires `judge-sonnet`, which does not exist in Antigravity](./issues/209-grilling-prompt-evals-reader-role-in-antigravity.md)
- [210 — `scripts/trial.py` `DEFAULT_TIMEOUT = 3600` cuts 100-Cycle Novel Games short at 99 Cycles](./issues/210-grilling-trial-py-wall-clock-timeout-cuts-100-cycle-games.md)
- [211 — Commits merged to `origin/main` with Vale `SentenceLength` errors, blocking downstream `python build.py`](./issues/211-grilling-upstream-main-commits-bypass-vale-lint.md)
- [212 — `src/application/prompting/sanitize.rs` mixes prompt and output sanitization, causing false eval staleness warnings](./issues/212-grilling-split-prompt-and-output-sanitization-for-staleness.md)
- [213 — Fix stale `sanitize_for_prompt` function name in `docs/diataxis/explanation/prompt_system_design.md:62`](./issues/213-build-fix-stale-sanitize-for-prompt-doc-name.md)
- [217 — Fix broken `DEFAULT_PACK` (`ROOT / "~..."` and archived `lt15` path) in `long-term-memory-and-state` probe scripts](./issues/217-build-fix-broken-default-pack-in-ltm-probe-scripts.md)
- [218 — Decide how `plumbing_tests` prevents `schema.sql` vs `MIGRATION_STEPS` column-order drift](./issues/218-grilling-schema-sql-vs-migration-steps-column-order-parity.md)
- [219 — Allow `/// [TRIVIAL_ENUM]` enums to carry variant docs on non-obvious variants only](./issues/219-grilling-trivial-enum-variant-docs-on-mixed-enums.md)
- [222 — `.ruff.toml` sets Python lint rules, but no gate runs ruff](./issues/222-grilling-ruff-config-is-not-wired-into-the-gate.md)
- [224 — `http_routes.md` puts new routes under Unknown areas, and nothing fails](./issues/224-build-http-routes-unknown-areas-fails.md)
- [225 — a fixed route path can shadow a route with a key parameter](./issues/225-build-static-route-shadows-key-route.md)
- [226 — reviewer, strong-reviewer and scout sub-agents start without their session tools](./issues/226-build-reviewer-sub-agents-lack-session-tools.md)
- [227 — the Diátaxis citation check misses a spec file name followed by a number](./issues/227-build-diataxis-check-misses-spec-file-number-cites.md)
- [228 — Vale errors reached main through a merge whose gate was reported green](./issues/228-grilling-vale-errors-reached-main-through-a-green-gate.md)
- [233 — a message that continues a sub-agent is lost when the sub-agent compacts](./issues/233-build-a-continue-message-to-a-sub-agent-is-lost-at-compaction.md)
- [234 — worktree subagents in Antigravity default to the main checkout working directory](./issues/234-grilling-worktree-subagents-default-to-main-checkout-cwd.md)
- [235 — Go `scripts/gate.sh` `gofmt -l .` fails on untracked files in git-ignored `tmp/`](./issues/235-build-go-gate-gofmt-scans-gitignored-tmp.md)
- [236 — Linked Go worktrees lack `tests/browser/node_modules`, and `.gitignore` does not ignore a symlinked `node_modules`](./issues/236-build-go-worktrees-link-browser-node-modules.md)
- [240 — Fix removed `#screen-error` selector in `chronicler-ui-investigator` skill](./issues/240-build-fix-stale-screen-error-in-ui-investigator-skill.md)
- [241 — `comment_finder.py` `--branch` and `--uncommitted` scan `work/**/*.html`](./issues/241-build-comment-finder-skips-work-artifacts.md)
- [242 — `validate_work_records.py` ignores linked `Blocked by` numbers and open blockers on resolved tickets](./issues/242-build-validate-work-records-checks-linked-blockers.md)
- [243 — `template_tests.rs` omits `OPTIONS_SEEDS[2]` from the knowledge-boundary check](./issues/243-build-knowledge-boundary-test-covers-all-options-seeds.md)
- [244 — Browser checks fail when the dashboard page itself scrolls](./issues/244-build-browser-checks-fail-when-the-dashboard-page-scrolls.md)
- [245 — `chronicler-ui-investigator` keeps the probe database of a play check](./issues/245-build-ui-investigator-keeps-the-probe-database-of-a-play-check.md)
