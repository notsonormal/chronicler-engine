# Audit: the pending one-off issues (2026-12-15)

Read-only audit of the 32 issues in `work/issues/pending/`, HEAD `cb364e75`. Three `reviewer` sub-agents re-checked about 11 issues each against the tree: still real, covered elsewhere, value to a person playing or to the owner, and whether an agent could build it as written. The coordinator spot-checked 09, 10, 19, 23, 33 and 61. Per-issue verdicts are in the appendices, as the reviewers wrote them. The proposals below are not yet approved by the owner.

Housekeeping applied 2026-12-15 (owner): closes, merges and the two ready moves of Proposed actions. The owner decisions are still open.

## Proposed actions

- **Close, fixed or stale:** 09 (`17f9194c`), 10 (`92e4d77c`), 22 (replaced by `implement-batch`), 27 (a note), 33 (patches out of date; only the unused `parking_lot` dependency is left), 43 (build output left the checkout in issue 48).
- **Close, taken over by a map:** 19 and 23 (`story-log`).
- **Merge, then close:** 06 into `invariant-audit` ticket 04; 08 into `invariant-audit` ticket 07; 42 into `test-suite-lean`; 77 into `future-states` ideas; 94 into retro ticket 192.
- **Ready for an agent:** 21 (strip `</br>` in `sanitize_llm_output`), 26 (two dead guardrail exemptions).
- **Owner decisions:** 61, 88, 87, 89, 30, 60, 52, 82, 84, 86, 93, 34, 37, 40, 01, 03, 62.

## Owner decisions, by value

| Issue | Value | Question |
|---|---|---|
| 61 Memory view | 4 | Lift the hold of 2026-12-05? The write-ahead it waited on has landed. |
| 88 Response length per Game | 4 | Flexible / Short / Moderate; a preset without `{{length}}` ignores it; old Games default to Flexible; a change applies to the next Narration? |
| 87 Action history on the arrow keys | 3 | Browser storage per Game; typed Actions and slash commands, not Impersonate text; last 50; Up/Down only on the first/last line? |
| 89 Options button | 3 | Split the button from guided `/options`; button beside Send; typed text becomes the direction? |
| 30 Stream the Narration | 3 | Wait for `turn-flow` to land, then decide whether a refused Narration may show for a moment and whether Autoplay streams. |
| 60 Global rules into the description | 3 | How to rewrite Redmist's rules, and whether a seed overwrites a stored World. |
| 52 Domain reads the clock | 2 | Pass the time as an argument to the four constructors? |
| 82 Retry from any opening Swipe | 2 | Always show Retry on the last Message, or only on opening Swipes? |
| 84 Allowed Modes validation | 2 | Give the Create form Allowed Modes checkboxes? |
| 86 Dock and encounter tests | 2 | Remove the dead `currently_meeting` field now; keep or drop the two property-test machines? |
| 93 XML speaker tags | 2 | Leave it and add a tag-count checker to the prompt evals, or strip tags with 21? |
| 34 Windows dev-dependencies | 1 | Is native Windows supported? If not, close. |
| 37 Run only reachable tests | 2 | Park until `test-suite-lean` closes, then re-measure. |
| 40 Audit properties and Kani | 2 | Land the property tests as a chore; Kani yes or no? |
| 01 Two Games in two tabs | 2 | Park in `future-states`? |
| 03 Autoplay run history | 2 | Park in `future-states`? |
| 62 Story memory type | 2 | Keep parked behind 61. |


---

## Appendix A

### 01 — Open two Games in two browser tabs
- Kind: question; Status: known — the one active-Game pointer is still read per request (`src/adapters/driving/http/utils/current_game.rs:27-31`, `GameCatalogue::active_game_id`, 13 call sites); client polls still carry no Game id.
- Overlap: future-states (idea in `assets/owner-ideas.md:811`; research ticket 03 calls it the first step to multiplayer); turn-flow map Notes list it as "remains a separate pending issue".
- Pain / value: the owner wants it "later" (his Games-tab discussions). No one hits it today; a second tab just follows the server's active Game.
- Size: needs design (request carries the Game; every client poll changes); Ready for an agent: no — the issue is a question, with no Done-when and no spec.
- Value: 2/5 — wanted but deferred, and large; Recommend: decide (does the owner want this before any hosting/multiplayer work? If not, park it in future-states ideas.md with a dated line)

### 03 — Keep a history of Autoplay runs
- Kind: question; Status: known — no `autoplay_runs` anywhere in `src/`; a run is still in memory only (`src/application/autoplay/driver.rs`).
- Overlap: comparison-research ticket 11 links it as an input; turn-flow Notes keep it separate; future-states owner-ideas.md:515 lists it as open.
- Pain / value: helps the owner judge Autoplay output across runs, but no owner quote asks for the table; per-cycle tracing exists. Reverses Q4/Q18 of the old Autoplay plan.
- Size: needs design (row contents, writer through a save unit, schema); Ready for an agent: no — "what does a row hold" is open.
- Value: 2/5 — nice for evals, but evals now run through `scripts/eval/` and trial packs; Recommend: decide (does the owner want runs to survive a restart? If the evals need it, ask comparison-research ticket 11 first)

### 06 — A prompt that still overflows asks for a 1-token answer
- Kind: bug; Status: known, partly stale — the one-shot `drop_to_free` is gone (now `cut.drop_until_fits`, `src/application/prompting/assembler.rs:296-300`, commit 37402702), but a fixed part that alone overflows still passes: `response_tokens` clamps with `.max(1)` (`token_budget.rs:85`) and errors only when the system prompt alone is too big (`:67-72`). Code lines in the issue (`:188`, `:67`, `:76`) are out of date.
- Overlap: invariant-audit ticket 04 (open; llm-06 / llm-10 and the 16,000-character Player Input limit, which closes the default-window path and says it does not replace this issue).
- Pain / value: only at a small window or a very long edit; the player gets an unnamed narrator failure instead of `ContextOverflow`. Rare once the Input limit lands.
- Size: small (a check after the guard, plus the two named tests; probe files exist in `work/issues/assets/agent-text-audit-2026-12-04/`); Ready for an agent: partly — Done-when is right, but names must be refreshed (`reserve_cut`, not `render_cut_prompt`).
- Value: 3/5 — clear small fix, low frequency; Recommend: merge into invariant-audit ticket 04 (same files and tests), and refresh the function names

### 08 — A World update writes the World row and the map row with no transaction
- Kind: bug; Status: known — `Storage::update_world` still runs `UPDATE worlds` then `write_map_row` on the bare connection (`src/adapters/driven/storage/worlds.rs:253-291`; map write at `:287`); `write_world` still wraps both in a transaction.
- Overlap: invariant-audit ticket 07 (open, AFK; storage-04 is this defect, and it asks for the note in both).
- Pain / value: needs a failing map write (full disk, lock) after a successful World write; owner on a dev machine, very rare. Cost is a half-written World.
- Size: one-file (one transaction + a failure test through the existing write guard); Ready for an agent: yes — Done-when is right, and the audit supplies a property test and `fix-08.patch`.
- Value: 3/5 — cheap and clear but rare; Recommend: merge into invariant-audit ticket 07 (which also covers the reset race), then close this issue

### 09 — A World seed file with a missing or bad map stops the seeding of the other Worlds and of all Personas
- Kind: bug; Status: stale — fixed by 17f9194c (2026-12-09): `process_world_dir` now reads the map with `read_seed_file::<MapDef>` and skips the World on failure (`src/bootstrap/load.rs:~115-122`); `docs/diataxis/reference/startup.md:26` says "A malformed map file skips its World"; the commit added 44 lines to `src/bootstrap/load_tests.rs`.
- Overlap: none now.
- Pain / value: none; the premise is gone.
- Size: none; Ready for an agent: n/a.
- Value: 1/5 — fixed; Recommend: close (resolved by 17f9194c; the audit's `fix-09.patch` is not needed)

### 10 — Two texts say the Games list is ordered by the newest Message, but it is ordered by `updated_at`
- Kind: bug (docs); Status: stale — both false texts are gone: `docs/specs/changes.md` has no such line, and `changes.rs` no longer holds `kinds_of_write` (per-kind counters replaced by one revision, 92e4d77c, 2026-12-13). `list_games` still orders by `updated_at DESC, id DESC` (`storage/games.rs:17`, `:47`, `:126`), and `startup.md` says the boot pick uses the same order.
- Overlap: Apply ticket 04's list/boot-pick question (closed work).
- Pain / value: none today.
- Size: none; Ready for an agent: n/a.
- Value: 1/5 — premise gone; Recommend: close (the texts were removed by the one-revision refactor 92e4d77c)

### 19 — Idea: Scroll back through the whole story
- Kind: feature; Status: known — still true: `STORY_WINDOW_SIZE` window of 50 in `src/application/games/view_query.rs`; the header says it is taken over by the story-log map.
- Overlap: map story-log (open; tickets 01, 03, 04, 05 hold its open questions, and its Notes list this issue as "taken over").
- Pain / value: serves the owner's stated wish (Destination of the story-log map), but it is now tracked there.
- Size: needs design (map tickets); Ready for an agent: no — by design, tickets on the map own it.
- Value: 1/5 as a pending issue (the value lives in the map); Recommend: close (taken over by map story-log; move to `closed/` with a pointer, or delete the stub)

### 21 — Plan: Remove HTML line-break tags from model answers
- Kind: bug (a plan); Status: known — `sanitize_llm_output` (`src/application/prompting/sanitize.rs:33`) has no line-break-tag rule, and no `line_break_tag` test exists (`git log -S` finds only the plan commit 7a256be0). The "waits for `prompt-flexibility` merge" gate is gone: `origin/prompt-flexibility` is an ancestor of HEAD.
- Overlap: issue 93 (XML speaker tags) is the same place (`sanitize_llm_output`) and the same family; decide them together.
- Pain / value: 1 entry in about 505 trial entries; the page shows a literal `</br>` and the tag goes into later prompts. Few players hit it, but the fix is tiny.
- Size: small (one regex, two seam cases `narrator-cleanup-break-*`); Ready for an agent: yes — steps, test names, pattern and Done-when are written; drop the Branch section.
- Value: 3/5 — rare, but fully specified and cheap; Recommend: ready (strike the `prompt-flexibility` wait; consider one pass with issue 93)

### 22 — Parallel ticket runs without commits
- Kind: note (a draft plan); Status: stale — `implement-spec` no longer exists: it was replaced by `implement-batch` on an integration branch (1774b1ff), the flow this plan rejected. Item 3 exists: `scripts/validate_feature_spec.py:22` already fails on a scenario number declared twice. No `merge_worktree.py`. Item 6 (empty-diff exit of `prepare_review_bundle.py`) is not done (no empty-diff check).
- Overlap: retro-issue-bucket tickets 02, 17, 32, 59, 64 (named in the plan); `/implement-batch` skill.
- Pain / value: every open question Q1–Q9 is unanswered, and the owner's practice has moved on. Only item 6 still stands alone.
- Size: needs design (nine open questions); Ready for an agent: no — "Do not implement until each question has an answer".
- Value: 1/5 — superseded; Recommend: close (superseded by `implement-batch`; if wanted, file item 6 as a small issue of its own)

### 23 — Plan: How the player reads earlier Messages of a long story
- Kind: question; Status: known — the cursor read exists with no caller using `before` (`src/adapters/driven/storage/stories.rs:175`); taken over by the story-log map (header, and map Notes).
- Overlap: map story-log tickets 01 (cost), 03 (older entries), 04 (loading), 05; issue 19.
- Pain / value: the candidates A–E and Q1–Q5 are all on the map's tickets now.
- Size: needs design (map); Ready for an agent: no.
- Value: 1/5 as a pending issue; Recommend: close (taken over by map story-log; move to `closed/` with a pointer)

### 26 — Two guardrail registers carry entries that no longer refer to anything
- Kind: chore; Status: known — `application/generation/slot.rs` and `application/pipeline/spawn.rs` still do not exist, but still sit in `PATH_EXEMPT_PATHS` (`tests/infrastructure/guardrails/free_fn.rs:19-25`); nothing checks that an entry names a file; `clippy.toml:4-5` is still a comment block with no key.
- Overlap: uncomplect-audit ticket 12 (open; lists this issue as "exemption paths near U28" and leaves them out of scope); closed issue 45 left it out too.
- Pain / value: low. A deleted file leaves a permanent exemption, and a future file at that path gets it unreviewed. Cost is drift and a confusing register.
- Size: one-file (two list entries, one test, a comment block); Ready for an agent: yes — Done-when is exact.
- Value: 2/5 — small and clean, little pain; Recommend: ready (it can ride with uncomplect-audit ticket 12)

### Clusters
- Overflow guards of the prompt: 06 with invariant-audit ticket 04 (and its 16,000-character Input limit).
- All-or-nothing writes: 08 with invariant-audit ticket 07 (storage-04 is 08).
- Model-answer cleanup in `sanitize_llm_output`: 21 with 93 (XML speaker tags) and invariant-audit "a message never closes a prompt block" (G3). One pass over the file.
- Story log reaches the whole story: 19 and 23 are both inside the open story-log map.
- Many Games / second screen / multiplayer: 01 with future-states ticket 03; 03 with comparison-research ticket 11.
- Guardrail registers: 26 with uncomplect-audit ticket 12 and 27.

### Hygiene
- 09 and 10 are fixed, but they are still in `pending/`; close them. 10's false texts went with the revision refactor 92e4d77c, and 09 was fixed by 17f9194c.
- 19 and 23 say "Taken over (2026-12-15)" by the story-log map, yet sit in `pending/`; they are stubs. Move them to `closed/`, and fix the map's links.
- 06 cites code that moved (`render_cut_prompt:188`, `token_budget.rs:67/76`); the code is now `reserve_cut` / `cut_with_reserve` and `token_budget.rs:60-90`. Update before use.
- 21 says it "waits for the merge of `prompt-flexibility`"; that is merged, so the Branch section is wrong.
- 22 names `implement-spec`, which no longer exists; its "Decided in conversation" contradicts the current `implement-batch` skill (the integration branch is back).
- 08 and invariant-audit ticket 07 already point at each other; once one lands, close the other.

---

## Appendix B

### 27 — Claims from the 2026-11-28 guardrail audit that did not hold
- Kind: note; Status: known — claim 2 still true (`tests/infrastructure/guardrails/layers.rs:47` `HTTP_ADAPTER_SCOPE`); claim 4 still true (`scripts/check_test_structure.py` applies the inline-test rule to `src/` only); issues 24/25 are closed, 26 is still pending
- Overlap: none (a record of rejected audit findings; sibling of issue 26)
- Pain / value: costs nothing to leave it. It only stops a later agent from redoing five wrong findings. No code or decision follows from it.
- Size: one-file (nothing to build); Ready for an agent: n/a — it is a note, not a task
- Value: 1/5 — no action to take; Recommend: close (the information is kept in the file under `closed/`; wiki or `work/` is the right home, not the `pending/` queue)

### 30 — Stream the Narration to the screen
- Kind: feature; Status: known — still `payload["stream"] = json!(false)` at `src/adapters/driven/llm/transport/utils/request.rs:77`; no draft or SSE path exists
- Overlap: map turn-flow (Notes line 15 and Out of scope line 43 keep the pending-row rule so streaming can plug in later); not a ticket
- Pain / value: every player waits 2.5 to 3.3 s of blank pending row before the first word (about 1 to 1.5 s sooner when streamed, measured on 3 calls). It serves "a turn that feels fast" but does not shorten the time until Send works again.
- Size: needs design (port, in-memory draft, change counter or SSE, screen part, failure clearing); Ready for an agent: no — the issue itself says the design is open, and two owner questions remain (may a Narration that the Job later refuses show for a moment? does Autoplay stream?)
- Value: 3/5 — a real, felt gain but a cross-layer build, and turn-flow is still moving the pending row; Recommend: decide (answer the two questions, then grill the draft/screen design after turn-flow lands)

### 33 — Land the deletions of the ambition audit
- Kind: chore; Status: stale in part — `tests/http/requires_migration/` no longer exists (deleted by test-suite-lean ticket 06, `e7693dc3`), so patch D is void. `parking_lot = "0.12"` is still in `Cargo.toml:28` with no use in any `.rs` file (patch A not landed). The three Agent traits still exist (`src/application/agents/trait_def.rs:10,23,32`; patch C not landed; each has one impl). `tests/http/actions.rs` is now 1,574 lines, so patch B is far out of date.
- Overlap: map test-suite-lean (ticket 09 removed 52 repeats, ticket 06 drained the quarantine); closed long-term-memory ticket 21 (the writer step landed as `BeforeNarrationAgent`, which is the check the issue asked for)
- Pain / value: the patches are at `d0c84fc1` and 15 days old. D and B are obsolete. A and C are small and can be redone by hand in minutes (drop `parking_lot`, collapse 3 traits).
- Size: small if redone by hand; patches themselves are unusable. Ready for an agent: no — the Done-when names patches that no longer apply
- Value: 2/5 — saves about 40 lines, no behaviour gain; Recommend: close (obsolete); open one small chore for "remove unused `parking_lot` dep" plus the one-impl-trait collapse if wanted

### 34 — The lib tests need dev-dependencies that Windows does not get
- Kind: bug; Status: inferred (known that `Cargo.toml:41` still gates `proptest`, `tempfile`, `tower`, `chrono` and others to non-Windows, and `src/domain/model/utils/` tests still use `proptest`); the Windows claim was never built
- Overlap: none. `ENVIRONMENT.md` shows the second machine is WSL 2 Ubuntu (Linux), not native Windows, and `VISION.md` and `CODING_STANDARDS.md` do not name Windows
- Pain / value: nobody hits it. Both machines run Linux (the container and WSL). Only a native Windows `cargo test` would fail.
- Size: one-file (`Cargo.toml` plus a line in `ENVIRONMENT.md`); Ready for an agent: no — Done-when starts with an owner decision (does Windows run the tests?)
- Value: 1/5 — no known user; Recommend: decide (one question: "Native Windows is not supported; tests run in Linux or WSL only?"). If yes, close with a line in `ENVIRONMENT.md` and delete the `cfg(not(windows))` table.

### 37 — Run only the tests that a change can reach
- Kind: feature; Status: known — the gate still runs everything, and `build.py` has only the docs/tooling skips (py-tests, pi-tests) from test-suite-lean ticket 07, no per-module selection. The counts (1,754 integration, 206 browser) are stale after test-suite-lean cuts (about 900 integration tests now).
- Overlap: test-suite-lean map (names it as "stays a separate pending issue, out of scope here"); wiki `build-and-test-speed` work stream
- Pain / value: every agent pays a full gate on every code change (about 6 min). Large, but test-suite-lean already cut browser to about 115 s and integration to about 25 s, so the remaining gain is smaller than the issue's "100x".
- Size: needs design (coverage map, freshness, full-gate fallback); Ready for an agent: no — Done-when is a design plus a measurement
- Value: 2/5 — big idea, risky (a missed test is a missed bug), and the baseline moved; Recommend: decide (wait until test-suite-lean closes and re-measure before choosing; park the issue until then)

### 40 — Keep the passing properties and proofs of the ambition audit as regular checks
- Kind: chore; Status: known — `src/domain/model/kani_proofs.rs` does not exist, there is no Kani step in `build.py`; `plan_cut` is now `reserve_cut` (`src/application/prompting/assembler.rs`); the patches are still unlanded. Part 1 (five fixed-bug properties) is not verified for fit here; I did not apply the patch.
- Overlap: map invariant-audit (open; ticket 19 and others are fed by the same audit, and its checks may hold some properties); not a ticket
- Pain / value: protects five already-fixed bugs and a few cut/memory rules against regression. Cost: patch rework to a guardrail-legal home, plus a toolchain and RAM decision for Kani (3.7 GB per harness, 20 to 600 s).
- Size: multi-file build; Ready for an agent: no — Kani in the gate is an open owner decision, and the patches need rebase and a new location under `tests/STRATEGY.md`
- Value: 2/5 — regression protection only; Recommend: decide (split: land the proptest properties as one chore; Kani proofs yes or no, and if yes as a separate `build.py` step)

### 42 — The other deletion ideas of the ambition audit
- Kind: chore; Status: stale in part — idea 2 (the 53 tests of `requires_migration/`) is gone (deleted, `e7693dc3`). Idea 1 (dedup of test set-up) overlaps test-suite-lean tickets 09 and 11. Idea 4 holds: `Storage::save_settings` is at `src/adapters/driven/storage/settings.rs:95`, but it is no longer production-only dead: `src/test_support/test_app_builder.rs:201` and many tests use it (it is a test-seeding helper, so no 5-line saving). Ideas 3 and 5 are speculation.
- Overlap: map test-suite-lean (Destination: leaner suites); issue 33
- Pain / value: a menu of ideas with no Done-when beyond "a decision". Nobody hits a problem. The saving is only line count.
- Size: needs design; Ready for an agent: no — no single task to build
- Value: 1/5 — idea list, half stale, rest covered by test-suite-lean; Recommend: merge into map test-suite-lean (as a note for ticket 11) then close

### 43 — Named target folders in the main checkout are never pruned
- Kind: chore; Status: stale — build output moved out of every checkout (issue 48, `5527e684`). `ENVIRONMENT.md:41` says one target dir per checkout under `~/.cache/chronicler-targets/`. `scripts/remove_worktrees.py` now handles `all_target_dirs()` and `orphan_targets` (line 288) and caps the non-main kept at 8 (`d7784623`). No `target/` exists in the main checkout.
- Overlap: closed issue 48 and the cap in `remove_worktrees.py`
- Pain / value: premise gone. An agent who still passes `--target-dir` to a path inside the repo is a possible leftover, but `tmp/` clean-up and the cache pruning cover it.
- Size: n/a; Ready for an agent: no — the Done-when names a folder that no longer exists
- Value: 1/5 — stale; Recommend: close (superseded by issue 48)

### 52 — The domain code reads the clock
- Kind: chore; Status: known, partly stale — `Room::new_dynamic` is gone (no hit in `src/`; the id code is now in the adapter, `src/adapters/driving/http/utils/handler_helpers.rs:51`), so the issue 05 cause is fixed. Domain clock reads remain at `src/domain/model/message.rs:89`, `src/domain/model/utils/game_name.rs:6`, plus two the issue missed: `src/domain/model/state/message_types.rs:57` and `src/domain/model/generation.rs:164`. No guardrail forbids them.
- Overlap: none (issue 05 closed); map invariant-audit is nearby but does not hold it
- Pain / value: players never see it. It costs test fixing time (tests depend on the wall clock) and the Message timestamp is not testable at fixed time. No bug today.
- Size: multi-file build (4 constructors take a time argument, many call sites, one guardrail); Ready for an agent: no — Done-when is right in intent but says "three files" and names Room, which no longer holds. It needs a one-line choice: pass a `now` into constructors, or inject a clock.
- Value: 2/5 — purity and tests, no user pain; Recommend: decide (edit the issue to four sites and pick "time as an argument"; then ready)

### 60 — Merge the World's global rules into its description
- Kind: chore; Status: known — `global_rules` is still in 37 non-test production places (domain, prompt preset, assembler, storage column in `schema.sql`, World edit form, `data/schemas/world.schema.json`). `redmist_estate/world.json` has 6 rules and a 477-char description; `death_flag` has `[]`. The owner decided this on 2026-12-06 ("Decision (owner)").
- Overlap: issue 63 and 59 (closed, related); map new-worlds not touching it
- Pain / value: removes a mislabelled field that puts lore in the system message beside the narrator's rules. Wrong-layer text and one extra form field. The owner decided, but the migration questions are open.
- Size: multi-file build (about 20 files plus a storage migration); Ready for an agent: no — open triage questions: does the seed overwrite a stored World, and how to write the Redmist text (prose or list). The "Done when" is only a draft.
- Value: 3/5 — owner-decided, clean, but only one World uses it; Recommend: decide (two questions: Redmist rewrite style, and the migration rule for stored Worlds; then ready)

### 61 — Build the memory view
- Kind: feature; Status: known — no Memory tab exists (no memory view under `src/adapters/driving/http/`). The blocker, the write-ahead (closed long-term-memory ticket 21), is resolved and merged. The owner's hold of 2026-12-05 is still written in the issue.
- Overlap: issue 62 (memory type a person chooses, also parked); closed map long-term-memory-and-state tickets 19 and 21
- Pain / value: a person can't read or correct the story memory. It fits the VISION.md aim of a player who can read and steer the story (inferred; not checked against its wording). It is fully specified, but the owner holds it.
- Size: multi-file build (migration, storage, prompt, dashboard, docs, `/verify-gate` maybe); Ready for an agent: yes in content, but no while the hold stands
- Value: 4/5 — specified, large visible value; Recommend: decide (does the owner lift the hold now that the write-ahead has landed? If yes, move to ready/)
```

### Clusters
- **Ambition audit remnants (27, 33, 34, 37, 40, 42):** one source, patches at `d0c84fc1`, all aged. 33, 42 and part of 40 overlap test-suite-lean (`requires_migration` deleted, repeats removed). Handle in one pass: close 27, 33, 42, 43. Keep only the proptest-properties part of 40 and the Kani decision.
- **Test and build speed (37, 42-idea-1, test-suite-lean map):** decide 37 only after test-suite-lean's final benchmark.
- **Memory (61, 62):** both parked by the owner, one hold decision unblocks both.
- **Clock purity (52 with closed issue 05):** the domain purity theme also relates to invariant-audit.

### Hygiene
- 33 and 42 cite `tests/http/requires_migration/` (53 or 67 tests); it was deleted at `e7693dc3`. Their numbers (1,047-line `actions.rs`, 1,754 integration tests) are stale.
- 43 describes a main-checkout `target/` that no longer exists (issue 48 moved output to `~/.cache/chronicler-targets/`).
- 52 names `Room::new_dynamic`, which is gone, and misses two clock reads (`message_types.rs:57`, `generation.rs:164`).
- 34's Windows premise conflicts with `ENVIRONMENT.md` (the second machine is WSL Linux).
- 27 is a note in `pending/`; `triage-labels.md` has no folder for notes, so it belongs in `closed/` or the wiki.
- `parking_lot` is still in `Cargo.toml:28` unused. The audit patch A never landed, so the issue 33 claim "the audit deleted it" is only true on its branch.

---

## Appendix C

### 62 — Decide the story memory type a person chooses
- Kind: question; Status: known — no short-form summary writer in `src/` (grep "Summaries" finds nothing); memory entries exist (`src/application/prompting/builders/story_memory_tests.rs`); the Memory tab (issue 61) is still pending.
- Overlap: issue 61 (Memory tab, the owner's hold); closed map long-term-memory-and-state (ticket 23 moved here).
- Pain / value: nobody hits it today. The owner chose on 2026-12-05 to offer the short form (78 % vs 92 % recall, 65 vs 105 tokens) but parked the design on purpose.
- Size: needs design (where the choice lives, mid-Game change, Memory tab for summaries); Ready for an agent: no — the first round of questions was never answered.
- Value: 2/5 — parked by the owner, and it builds on 61, which is itself on hold; Recommend: decide (keep parked until 61 is built; then ask "Connection field, preset, or per-Game setting?")

### 77 — An agent that corrects a Narration after it is written
- Kind: note; Status: known — nothing in `src/` edits a written Narration automatically; the Rewrite panel (built 2026-12-13, `work/wayfinder-maps/rewrite/map.md`) covers the player-driven edit, not an automatic corrector.
- Overlap: future-states (idea 4 "work on the whole story as text", `assets/ideas.md`); rewrite map; game-rules map lists 77 as out of scope; closed prompt-evals tickets 01/02 count the faults.
- Pain / value: an idea with no failure it answers today. The corrector would need a fault detector that prompt-evals shows only partly works (a judge must pass a check first). The owner mentioned it in passing and did not ask for it.
- Size: needs design; Ready for an agent: no — no Goal, no Done-when ("Not yet triaged").
- Value: 1/5 — an idea, not a task; Recommend: merge into future-states (add a dated line to `ideas.md`, then close 77)

### 82 — Allow Retry from any opening Swipe in the dashboard swipe controls
- Kind: feature; Status: known — Retry shows only when `next_swipe_index` is `None` (`src/adapters/driving/http/templates.rs:20`, one-line template; `view_models.rs:173,204`). Line numbers in the issue are stale; the logic is unchanged. Redmist's default opening is Swipe 1 of 2, so it shows Next, not Retry.
- Overlap: closed issue 81 (cause); rewrite map (a Rewrite now gives a Draft of the opening, a partial substitute).
- Pain / value: only a World with two or more starting scenarios (Redmist) on its opening Message. A player who dislikes Swipe 1 must go to the last Swipe first. Cost is a small detour, no lost data.
- Size: small (template and view model, one spec change, one stub test); Ready for an agent: no — the issue itself says "Decide the layout" (separate Retry button beside `< 1 / 2 >`, or only on `WorldOpening` Swipes).
- Value: 2/5 — rare World, small cost, easy detour; Recommend: decide (always show a Retry button beside the arrows on the last Message, or only on opening Swipes?)

### 84 — Validate the Allowed Modes of a preset and the presets of the mode preset registry
- Kind: feature; Status: known — `allowed_modes: []` is still accepted (`src/bootstrap/run.rs:229-237`, `src/domain/model/prompt_preset.rs:73`); `edit_preset` sets modes with no registry read (`src/application/prompt_preset_service.rs:89`) while `delete_preset` reads it; no `check_preset_slots` / `AllowedModes` exists; `check_connection_slots` is at `settings.rs:613`. Line numbers in the issue are current enough.
- Overlap: closed machines D3/D4 of state-machines-next; turn-flow map names them as unrelated.
- Pain / value: reached only by a hand-edited seed or a custom preset edited with Allowed Modes cleared, or by editing a preset that a Mode bundle uses. Result: a preset no Mode can pick, or a bundle that names a preset that does not allow its Mode. Rare, and the owner is the only editor.
- Size: multi-file build (type, two handlers, service, seed, specs, browser test); Ready for an agent: no — the Create form has no Allowed Modes checkboxes (only the edit form does, `builders/presets.rs:76`; `prompt_presets.rs:180` says create "omits mode checkboxes"), so "both clear on Create is a validation error" would reject every Create from the UI. The issue does not say how to handle it (add the checkboxes to Create, or error only when the field is present).
- Value: 2/5 — decisions are made but the hit rate is very low; Recommend: decide (should the Create form gain Allowed Modes checkboxes, so that "both clear" can be an error?)

### 86 — Sequence tests of the dock record and the encounters, and a walk back into an added Room
- Kind: feature; Status: stale in part — section 3 is done: `room_id_named` finds an added Room by name and the Quantifier room list includes them (`src/domain/model/utils/added_rooms.rs:35-52`, `orchestration.rs:41`, commit f7cea890, prompt-evals ticket 15; scenario in `docs/specs/actions.md`). Sections 1 and 2 are still open: no dock proptest (`gate.rs` has been restructured, the "nine places" are now `clear_failure_and_put_dock` / `put_dock`); `currently_meeting` is still in `src/domain/model/trigger.rs:45`, written at `game_rules.rs:133,139` and `swipe_state.rs:119`, read only by tests (`is_currently_meeting`, `game_rules_tests.rs:279,488`).
- Overlap: closed state-machines-next machines B2/B3/B4/B9; turn-flow ticket 02 (N1 answered, atomic save built `d5caea49`); rooms-and-transitions map.
- Pain / value: no player hit; tests guard today's behaviour against drift, and the dead `currently_meeting` field is a small deletion (with a serde default).
- Size: multi-file build (two reference machines plus a field removal); Ready for an agent: no — rewrite the issue first: drop section 3, re-derive section 1 from the current `gate.rs`, and split the `currently_meeting` removal out as a chore.
- Value: 2/5 — test-only safety net plus one dead-field removal; Recommend: decide (split: remove `currently_meeting` as a small chore now; keep the two proptest machines or drop them?)

### 87 — Action input history with the arrow keys
- Kind: feature; Status: known — Up/Down in `#command-input` do nothing outside the slash menu (`assets/dashboard-slash-menu.js:124-129` handles arrows only for the menu; `docs/specs/browser_slash_menu.md:39`). The issue cites `lastSubmittedAction`, which is not in the tree; the restore of an Action after a failure exists in `assets/dashboard-action-area.js:96` and Scenarios 16.87/16.90/16.91 of `docs/specs/browser_dashboard.md`.
- Overlap: none; turn-flow ticket 06 (closed, restore built) is a neighbour, not a cover.
- Pain / value: a player who resends or tweaks an earlier Action retypes it, in every session. Shell-style history is a common request in the family of chat apps. The owner asked for it as a standalone feature (decision 11 of turn-flow ticket 02).
- Size: small (one JS module, a spec, a stub browser test, a doc line); Ready for an agent: no — storage place, slash command entries, entry limit and multi-line caret rule are open.
- Value: 3/5 — daily-use convenience, clear owner request, modest build once five choices are made; Recommend: decide (accept the proposal: browser `localStorage` keyed by Game, typed Actions and slash commands included, model-written Impersonate Inputs excluded, last 50 entries, Up/Down walk only on the first/last line?)

### 88 — Per-Game response length setting
- Kind: feature; Status: known — length is a fixed "Response Length: flexible…" paragraph inside `output_format` of both default Narrator presets (`data/prompt_presets/system/default.json`, `if_default.json`); `GameSettings` (`src/domain/model/game.rs:117`) has no length field; no `{{length}}` placeholder in `src/domain/model/template.rs`. The ticket 09 data are in closed prompt-evals (`assets/trial-results.md`).
- Overlap: closed prompt-evals ticket 09; prompt-evals-2 map lists it as a related issue; closed issue 71 (settings as one value) makes the field cheap to add.
- Pain / value: players cannot choose a Narration length without cloning a preset. Marinara has a `length` variable, so it moves toward the family (`VISION.md`). The owner approved filing it (2026-12-13) and said stories and styles want different lengths. Measured: Short and Moderate hit their range 60/60.
- Size: multi-file build (migration, `GameSettings`, template variable, built-in preset seeds, settings form, specs, HTTP and browser tests); Ready for an agent: no — three open decisions (option set, placeholder missing in a user preset, mid-Game change).
- Value: 4/5 — owner-approved, evidence in hand, a visible per-Game setting; Recommend: decide (proposal: Flexible/Short/Moderate; a preset without `{{length}}` ignores it; default Flexible for old Games; change applies to the next Narration, as other settings) then ready

### 89 — Options button and guided `/options`
- Kind: feature; Status: known — `Action::Options` takes no argument (`src/domain/model/action.rs:17,38`); the only Options controls are the `/options` slash entry (`assets/dashboard-slash-menu.js:6`) and the refresh icon in `#options-dock` (`assets/dashboard-action-area.js:259`).
- Overlap: prompt-evals-2 ticket 03 lists it as "Blocked by" (inferred only; that ticket's own text says it is not known whether Autoplay can pick an Option without a button).
- Pain / value: a player with `options_always_on` off must type `/options` to get Options; steering needs a new argument. Interactive Fiction players rely on Options, so a visible trigger helps often; the owner raised it while planning ticket 14.
- Size: multi-file build (action parser, `JobRequest`, prompt builder, button and status line, specs, stub tests); Ready for an agent: no — four open decisions (button place, what a click does with typed text, framing of the direction, slash menu text). Two features in one issue: the button is small, the steering needs a prompt design.
- Value: 3/5 — the button alone is useful and cheap; the guided part is speculative and also gates a research ticket; Recommend: decide (split the button from the guided `/options`; proposal: button beside Send, typed text becomes the direction and clears the input)

### 93 — A Narration wraps its paragraphs in XML speaker tags
- Kind: bug; Status: known for the code (`sanitize_llm_output`, `src/application/prompting/sanitize.rs:33-55`, strips thought, channel and turn markers only; no tag rule in the default `output_format`); stale for the evidence (`~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/` now holds only a DB copy, so the one case cannot be re-read). One case in about 200 entries; no rate.
- Overlap: pending issue 21 (a `</br>` tag in a Narration: same sanitiser, one more tag shape); prompt-evals-2 map lists it; Option B now means a checker in `scripts/eval/checkers/`, and `scripts/trial.py` has no tag count.
- Pain / value: a player sees the tags as literal text in a Narration, rarely; the tags then persist in the history and in later prompts. One occurrence on a prompt format that has since changed.
- Size: one-file for A, B or D; small for C; Ready for an agent: no — the issue asks the owner which option.
- Value: 2/5 — one sighting, no rate; Recommend: decide (A: leave it, and add a tag-count checker to the prompt-evals checkers so the next trial shows a rate; C only if a second case appears)

### 94 — `check_a_delete_of_another_game_leaves_the_panel_open` times out under concurrent browser load
- Kind: bug; Status: known — the check is still at `tests/browser/rewrite.rs:1357-1390`, with a 10 s `wait_for` (`rewrite.rs:26`) after about 8.7 s of setup; root cause not found, only a hypothesis.
- Overlap: retro-issue-bucket ticket 192 (preserve failing test-server logs; status "claimed"); it is the way to get the evidence this issue needs.
- Pain / value: the owner and agents hit it on the full gate under concurrent browser load (twice on 2026-12-15, passed on rerun): a red gate, about 20 s lost per failure plus a rerun of a batch.
- Size: small to one-file once the cause is known; Ready for an agent: no — its Done-when starts with "reproduce or trace the cause", which needs 192's log first.
- Value: 3/5 — recurring, but the cost is a rerun; Recommend: merge into retro-issue-bucket ticket 192 (add as a first user of the preserved log); keep 94 until 192 lands, then trace

### Clusters
- **Dashboard action area and swipe controls:** 82 (Retry beside the arrows), 87 (input history), 89 (Options button, guided `/options`), and the Retry/Rewrite work of the rewrite map touch the same files (`templates.rs`, `dashboard-action-area.js`, the slash menu). One owner layout decision on the action bar would unblock three of them.
- **Per-Game and preset choices:** 88 (response length) and 84 (Allowed Modes) both change preset and settings forms (`builders/presets.rs`, `game.rs`); 88's `{{length}}` edit of the built-in seeds should be built with 84's seed validation in mind.
- **Model markup leaking into a Narration:** 93 (`<Jezebel>` tags) and 21 (`</br>`) both fix in `sanitize_llm_output`, and a tag-count checker would serve both.
- **prompt-evals-2:** 89 (blocker of ticket 03, inferred), 88 and 93 are all listed in that map as related issues. Resolve 89's blocker claim first.
- **state-machines-next leftovers:** 84 and 86 come from the same closed grilling (ticket 06); both carry 2026-11-09 line numbers.
- **Test-infrastructure:** 94 depends on retro-issue-bucket 192.

### Hygiene
- **86** mixes three jobs; section 3 is already built (f7cea890), section 1's premise (nine writers in `gate.rs`) is out of date. Rewrite or split before it moves to `ready/`.
- **84** needs an added line on the Create form (no Allowed Modes checkboxes), or its "both clear on Create" decision cannot be built.
- **87** cites `lastSubmittedAction`, which no longer exists in the tree (the restore lives in `assets/dashboard-action-area.js`).
- **93** points to evidence under `~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/` that is gone on this machine, so its "known" claims cannot be re-checked; its Option B names `scripts/trial.py` where the product's checkers now live in `scripts/eval/checkers/`.
- **82** cites `templates.rs:21` and `view_models.rs:168-172`; the template is now one long line at `templates.rs:20`, and `next_swipe_index` is at `view_models.rs:173,204`.
- **77** has no Type line and no Done-when; it is an idea that belongs in `future-states/assets/ideas.md`.
- **prompt-evals-2 ticket 03** lists issue 89 as "Blocked by", but the ticket says that is inferred. Not a one-off issue, so the link crosses the tracker's rules.
