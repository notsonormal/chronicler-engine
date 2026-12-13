# The comment pass still cuts reasons after the fix of ticket 126

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Decision 126 (2026-12-05) changed `chronicler-comment-fixer/SKILL.md`: a part-2 deletion quotes the symbol and the words of the reason it carries, or the comment stays. Its record says "Unchecked: no comment pass since". The first pass since then still cut reasons at about the old rate. Does the fix need more, and what?

## Context

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a2474f`. This ticket names decision 126 in Decisions so far and brings new evidence against it.

- **known** The comment pass (implementer, 2026-12-06 00:55) read `.agents/skills/chronicler-comment-fixer/SKILL.md` after `96d5205f`. It deleted 63 comment lines and rewrote 11 in the worktree `spec-test-checks`.
- **known** The coordinator restored one deleted reason (`tests/http/swipe_new.rs`, 11.9: "the redo starts from the state before … that movement"). The standards reviewer found four more: `tests/http/swipe_new.rs` 22.4 (the test must keep the storage instance the app reads), `tests/http/settings.rs` `slot_settings` (each Connection has its own model name), `src/application/prompting/assembler_tests.rs` `unreserved_history_space` (the empty history is why the tolerance applies), `tests/http/prompt_presets.rs` (a panel-wide check could pass on another preset's badge).
- **inferred** 5 of 63 deletions, about 1 in 12, against the "about 1 in 10" recorded for 126. One sample, so the rate is rough.
- **unknown** Whether the pass quoted the reasons as the fixed skill asks. Its report does not show per-deletion quotes.

## Options to decide

- **A.** The fixer's report lists each part-2 deletion with its quote, so the coordinator checks them in one read.
- **B.** The comment pass deletes nothing in part 2; it only marks candidates, and the standards review decides.
- **C.** No change: the standards review catches the cuts, and its cost is small.

## Recurrence (2026-12-06, Game management tickets 07 and 08, coordinator `01a24b6a`)

Two more passes cut reasons. One pass ran with a brief that forbade it in plain words. The fixer quoted each reason as decision 126 asks, and the quote made each wrong deletion quick to find. But the quote did not stop the wrong judgement.

- **known** Ticket 07, comment fixer `01a24c5f-a0fc`: 22 deletions. Its "Quotes for deleted reasons" section listed 5. One was `gate.rs:178`, "The busy state is memory only, so its change counters are raised here", with the reason "the `raise_busy_changes` call in `hold` carries it". The coordinator restored it: the call shows what happens, not why. The Standards reviewer (`01a24c69-9ff9`) found 3 more: the `Numbers` lock doc, the `Tx` doc, and `NewGame.chosen_display_name`. The code fixer restored them. That is 4 of 22 deletions, about 1 in 5.
- **known** Ticket 08, comment fixer `01a24cd6-8e2f`. The brief (coordinator entry 382) said: "Do NOT delete a comment that states a reason, an ordering or lock rule, a hidden coupling, or why a value is chosen — even when the code 'shows' what happens". The fixer deleted 33 comments and cut 8 sentences. The coordinator restored 5 comments and 1 sentence: the Rename opener in `dashboard-dialog.js`, the Mode label coupling in `settings.rs`, the refusal path in `handlers/games.rs`, the dialog-close helper in `tests/browser/games.rs`, and a test step that says why the test saves twice. That is 6 of 41, about 1 in 7.
- **known** Each wrong deletion had the same reason: "the name X carries it", or "the call shows it". The name or the call shows the subject or the mechanism, not the reason. Decision 126 already put this test into KEEP part 2.
- **known** Option A of this ticket (a full list of deletions in the report) took place in both passes. The coordinator read each list once and found 7 of the 10 restorations.
- **unknown** Whether ticket 02's pass cut a reason. The coordinator accepted all 10 deletions, and neither review of ticket 02 flagged one.
- **inferred** A plain prohibition in the brief changed nothing: the ticket 08 rate is close to the ticket 07 rate. This points away from more rule text, toward option B, or toward keeping option A as a fixed step for the coordinator.

## Data point (2026-12-06, Game management ticket 06, coordinator `01a24b6a`)

- **known** The comment fixer (`01a24d76-b109`) had the same "Do NOT delete a comment that states a reason…" line in its brief as ticket 08. It classified 95 comments, deleted 3 and cut one sentence in a rewrite, all in `src/adapters/driven/storage/worlds.rs`. Its DELETED REASONS section quoted the symbol that carries each one (`WorldWriteMode` and its variant docs, the `Result<i64, _>` return type).
- **known** The coordinator accepted all four (22:27). Neither code reviewer (`01a24d7d-eaa5`, `01a24d7d-eac1`) flagged a deletion. So 0 of 4 were wrong, against about 1 in 5 and 1 in 7 in tickets 07 and 08.
- **inferred** The sample is too small to show that the fix or the brief line works. Each deletion here was a doc comment that repeats a type's own doc, which is the easy case.

## Recurrence (2026-12-07, Game management ticket 09, coordinator `01a24b6a`)

A comment that the coordinator restored after one pass was deleted again by the next pass, for the same kind of reason. A restored comment has nothing that protects it.

- **known** The comment fixer (`01a24db5-2428`) deleted 31 comments and rewrote 10. Its brief had the same "Do NOT delete a comment that states a reason…" line. The coordinator restored 4 (entry 503, 23:37): the Rename opener in `assets/dashboard-dialog.js`, the one-name-one-renderer reason of `SCREEN_PARTS` in `screen/handlers/parts.rs`, and the Options-preset notes on `active_preset_id` and `set_active_preset` in `src/domain/model/settings.rs`. That is 4 of 41, about 1 in 10. Neither code reviewer flagged a deletion.
- **known** The Rename opener comment is "An opener such as Rename asks for the whole text of the first field, so typing replaces it." The coordinator restored it after the ticket 08 pass. The ticket 09 pass deleted it with "The `data-select-text` attribute and `field.select()` carry 'whole text of the first field'. 'Typing replaces it' is derivable." This is again "the name or the call carries it".
- **inferred** Each pass judges every comment of a touched file from zero (decision 96). So a restoration is lost work when the next ticket touches the file.

### Further option from this recurrence

- **D. A restored comment is marked.** A restoration adds a marker that the comment finder reports as kept, or the fixer reads `git log -S` for the comment and keeps one that a commit restored.

## Recurrence (2026-12-09, docs-audit session `01a25755`)

A rewrite, not a deletion, made the comment wrong. And a cut inside a rewrite left a comment with no reason.

- **known** The comment fixer (`01a25c78-ac57`) classified 72 comment lines: it deleted 7 and rewrote 7. Its DELETED REASONS section quoted each symbol, as decision 126 asks.
- **known** It rewrote `src/bootstrap/load.rs` "Reject a dangling connection reference before writing anything: a file that names a narrator the connections list does not contain would otherwise seed successfully and fail later" to "A dangling narrator would otherwise seed successfully and fail later, mid-generation." `AppSettings::check_connection_slots` (`src/domain/model/settings.rs:637`) checks every Connection slot, so the rewrite narrowed a true claim into a false one. The Standards review found it.
- **known** It cut the reason "so the boot reads no state and writes nothing" from a comment in `src/bootstrap/run.rs` `prepare_state`. What stayed, "The Game's opening Narration and its Swipe state come from the create unit.", no longer said why it was there. The Standards review flagged it, and the coordinator deleted the rest.
- **inferred** 2 of 14 changes were wrong. The quote rule of 126 covers deletions only; nothing asks the fixer to check that a rewrite keeps the scope of the old claim.

## Recurrence (2026-12-09, issue 59 Author's Note, coordinator session `01a24bc7`)

- **known** The comment fixer (implementer `01a25cbe-e456`) deleted 15 comments and rewrote 11 in the worktree `authors-note`. Its report gave a reason for each deletion, naming the symbol.
- **known** The coordinator restored two. `job.rs` `run`: "Runs on the calling thread, so the run's loop starts no second Job before this one ends", deleted with "`-> JobEnd` return type carries 'runs to completion'". `agent.rs` `Cast`: a rewrite cut "The Characters present are not the cast".
- **known** The Standards review (`01a25cd2-385b`) found two more in `job.rs`: `write_entries` ("The writer is best effort … the Job goes on", deleted with "the `Err` arm logs and returns `Ok(Vec::new())`") and `EntriesLand::step` ("Only the write ahead saves into a Swipe the Job already saved", deleted with "`step()` body maps land → Step"). The coordinator restored both.
- **known** All four failed the same way as before: the cited type, arm or match shows the mechanism, not the reason.
- **inferred** 4 of 26 changes, about 1 in 6. Every one is in `job.rs` or `agent.rs`, files the change touched only lightly, so the whole-file scope of decision 96 brought them into the pass.

## Recurrence (2026-12-09, follow-ups branch: issues 67, 69, 70, 71)

- **known** The comment fixer deleted 18 comments and shortened 7 over the branch `followups`. The coordinator restored 6. The Standards review asked for one more (`NewGame::chosen_display_name`: "`None` derives the Display name from `name`"), which was restored.
- **known** Two of the six had been restored before. `EntriesLand::step` in `src/application/pipeline/job.rs` ("Only the write ahead saves into a Swipe the Job already saved …") is in the recurrence above, from issue 59. The refusal line of `save_game_settings_handler` ("A refusal answers a non-2xx error fragment, which the notice reports") was restored after Game management ticket 08. This is the third deletion of each.
- **known** Two shortenings removed the subject of the comment: "Inserted so the form never sends an empty preset." (it no longer said what is inserted), and "Empty lets the routing provider choose its own hosts." (it lost "tries, in order").
- **inferred** A comment that a coordinator restored has no mark, so the next pass judges it again from nothing. A marker, or a list of restored comments that the fixer reads, would stop the loop.

## Recurrence (2026-12-10, prompt-evals ticket 05, coordinator `01a25c6f`)

- **known** The comment fixer (`01a262e0-22f0`, worktree `quantifier-lines`) classified 70 comment lines in `src/adapters/driven/storage/utils/plumbing.rs` and `plumbing_tests.rs`: it deleted 8 and rewrote 19. Most of the edits were in older migration steps that the change did not touch. Its DELETED REASONS list quoted a symbol for each cut, as decision 126 asks.
- **known** The Spec review (`01a262e5-7844`) found one lost reason. In `create_memory_entries`, the pass cut "The entries hang on the Swipe whose cut wrote them". The quoted carrier was the DDL `swipe_id … ON DELETE CASCADE`, which shows the cascade but not which Swipe owns the entries. The coordinator restored the sentence.
- **known** The coordinator also undid a rewrite. "`snapshot_id` is deliberately not a FOREIGN KEY: a cascade would delete a swipe whenever its snapshot is deleted" had become "A FOREIGN KEY on `snapshot_id` would cascade a snapshot delete onto its swipes", which reads as if the key exists. The fixer called the old text a negative frame. It is now "`snapshot_id` has no FOREIGN KEY, so a snapshot delete keeps its swipes."
- **inferred** 2 of 27 changes were wrong, the same rate as before. Both failures are already recorded above: a carrier that shows the mechanism but not the reason, and a rewrite that nothing checks.

## A clean pass (2026-12-12, prompt-evals ticket 08, coordinator `01a25c6f`)

- **known** The comment fixer classified 41 comment lines in new Python files (`scripts/eval/`, `scripts/tests/test_eval_*.py`): 11 deleted, 4 rewritten, 26 kept. Every deletion was a docstring that restated its function. The coordinator checked the 4 rewrites and read the reasons for the 11 deletions, and undid none. The two reviews after it found no lost reason.
- **inferred** New code written in one session has fewer old reasons to lose than the migration files of ticket 05. This pass does not show that the rate of 1 in 6 to 1 in 13 has changed for older code.

## Recurrence on new code (2026-12-12, prompt-evals ticket 07, coordinator `01a25c6f`)

- **known** The comment fixer classified 77 comments in new Python files (`scripts/eval/checkers/`, `scripts/eval/*.py`, `scripts/tests/test_eval_*.py`): 27 deleted, 5 rewritten. Its DELETED REASONS list quoted a symbol for each cut.
- **known** 7 of the 32 changes were undone, about 1 in 5. The coordinator restored 4: why the case-set checksum also covers the cases (`CaseSet.set_sha256`), what a `None` scoring field means (`KindScoring`), why the cost meter counts per thread (`TrialContext.metered`), and the exact rule of `ends_on_question`. The Standards review restored 3 more as hidden constraints: `HttpReply.status` `None` means no HTTP answer came; `drop_failed_provider_rows` rewrites its file; `with_texts_replaced` moves each text to a new key.
- **inferred** The pass treats "the body shows it" as enough when the body shows the mechanism but not the reason or the side effect. Ticket 08's clean pass on new code did not hold for ticket 07's new code, so the rate is not a property of old code alone.
- **known, correction (2026-12-12, owner's prompt)** The coordinator judged these undos without reading the fixer's own KEEP test (`.agents/skills/chronicler-comment-fixer/SKILL.md`). Under that test, the `with_texts_replaced` undo was wrong: its docstring said only which key each text moves to, which the ten-line body shows, and it gave no reason. So 6 of 32 changes were wrong, not 7. The other six undos keep a reason or a meaning that no symbol carries.

## Ticket 13 and issue 80 passes (2026-12-12, coordinator `01a25c6f`)

- **known** Issue 80: 357 comments, 6 deleted and 1 rewritten. One deletion was wrong under the KEEP test: `# The pack lists the kinds of story call in this order.` above `STORY_CALL_LABELS` in `scripts/trial.py` states an ordering constraint, one of the classes the test keeps.
- **known** Prompt-evals ticket 13: 36 comments, 3 deleted and 4 rewritten, none wrong under the KEEP test. The coordinator first restored the `with_texts_replaced` docstring, then deleted it again after reading the test. The pass missed one fault: a rewrite kept "(rubric review item 7)", a reference to the task, which the skill forbids.
- **inferred** Part of the earlier "wrong" counts came from the reviewer of the pass, not the pass: a reviewer who does not apply the KEEP test restores comments that the test deletes. A brief that asks for a check of the fixer's changes should name the skill file as the rule.
- **known** Issue 78 (2026-12-12, judged under the KEEP test): 200 comments classified, 11 deleted, 30 rewritten, 5 merged (46 entries changed). 4 changes were wrong (~1 in 11): 3 deletions cut reasons no symbol carries (`HISTORY_RESERVE_TOKENS`, `HISTORY_RESERVE_WINDOW_PART`, `recorded_scene`), and 1 rewrite (`pin_provider_order`) turned positive wording into negative framing, breaking the skill's own rule.
- **known** Issue 81 (2026-12-12, judged under the KEEP test): 125 comments classified (excluding 14 SQL string literals misread by `comment_finder.py` as Python docstrings), 8 deleted and 23 rewritten (31 changed). 0 changes were wrong; Standards review confirmed every deletion and rewrite under the KEEP test.

## Recurrence on Python scripts (2026-12-13, session `01a26f72`, comment fixer `01a26fa1-8d69`)

- **known** Classified 27 comments in `scripts/remove_worktrees.py` and `scripts/tests/test_remove_worktrees.py`: 3 kept, 5 rewritten, 19 deleted.
- **known** Deleted `"""Parse ``git worktree list --porcelain``; the first entry is the main worktree."""` above `list_worktrees` (`scripts/remove_worktrees.py:90`), quoting "`is_main=not trees` in `list_worktrees` carries 'the first entry is the main worktree'". As in earlier recurrences, `is_main=not trees` shows the code's mechanism, not the external `git` contract. The Standards reviewer (`01a26fa8-db2d`) caught it, and the coordinator restored a one-line why-comment.
- **known** Also deleted two docstrings without applying the in-file rename rule of decision 44: `keep_tree` in `scripts/tests/test_remove_worktrees.py:80` (only the docstring said it dirties the tree) and `prune_target`'s `owner`/`veto` explanation (`scripts/remove_worktrees.py:237-243`). The Standards reviewer flagged both, and the coordinator renamed them to `dirty_tree`, `checkout`, and `keep_reason`.
