# Move the Quantifier prompt builder into the repo and record fresh Quantifier cases

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Can the builder that swaps a Quantifier preset into stored requests live in `scripts/eval/` with a test that stops the defect of ticket 15 from coming back, and can a fresh Quantifier case set be recorded with today's engine?

## Context

- **Known.** Both Quantifier case sets, `quantifier-issue73` and `quantifier-jev-second`, were recorded before prompt-evals ticket 15. Their requests do not list the added Rooms the way today's engine does ([jev-quantifier ticket 06](../../jev-quantifier/issues/06-find-why-the-quantifier-moves-a-persona-that-stays.md)).
- **Inferred (jev-quantifier ticket 06).** Most of the stays loss on `quantifier-jev-second` (84.6 % against 96.2 %) is a property of those old requests: the current place is not in `<available_rooms>`, so the model names it again. Not tested: a request that lists the current place. A fresh set tests it.
- **Known.** The fixed builder is `~/.local/share/chronicler-evidence/prompt-evals-2/ticket-15/remeasure/make_versions_fixed.py` (original: `.../prompt-evals/ticket-15/remeasure/`). It lives outside the repo. Its predecessor, `make_versions.py`, split the system text at the first `<available_character_ids>`, which sits inside the old rules. So the `today` and `rewrite1` prompts of ticket 15's first measurement carried the new preset followed by a stale copy of the old rules ([the correction](../../../_closed/prompt-evals/assets/quantifier-added-rooms.md#correction-2026-12-15)). The shipped preset was never affected.
- **Known.** The fixed builder replaces everything before the last data block and asserts, for every case, version and set, that the head equals the rendered preset, the data block is unchanged, and `<output_format>` and `</instructions>` each appear once (`check-output.txt`: 160, 24, 168, 80 and 84 prompts, all OK).
- **Known.** `scripts/eval/loop.py cases` has no builder for the Quantifier cases of a pack. `quantifier-jev-second` was made by a one-off script outside the repo (`build_set.py`), against the rule of the old map that every trial runs through `scripts/eval/`.
- **Known.** A case set names the commit that made it in its `set.json`, and its labels are frozen with a hash before the first variant call.
- **Inferred.** The Quantifier's request is built from the Rooms of the map and the added Rooms of the Swipe state, so a fresh Autoplay run on today's `main` lists added Rooms by the name the Quantifier wrote. A story that leaves the map is needed for off-map cases; the second set got them from 25-Cycle runs with an Author's Note that sends the story off the estate ([second-quantifier-case-set.md](../../jev-quantifier/assets/second-quantifier-case-set.md)).

## Done when

- The builder is in `scripts/eval/` with a unit test that builds a prompt for every case of a small fixture set and asserts that each built prompt equals the rendered preset: one `<output_format>`, one `</instructions>`, the data block unchanged. The test fails on a stale copy of the old rules, as the negative control of ticket 15 did.
- A fresh Quantifier case set is recorded from Autoplay runs on `main` (the commit named in `set.json`), through `scripts/eval/` and not a script outside the repo, with off-map moves, stays, returns to an added Room and Rooms of the map. Its cases are labelled, and the labels are frozen with a hash before any variant is run.
- One run of the shipped preset on the fresh set reports the stays and off-map figures, so that the question of jev-quantifier ticket 06 (a request that lists the current place) has a number.
- The change merges to `main` with the owner's approval.

## Answer

Resolved, except the merge into `main`, which needs the owner's approval. Report: [fresh-quantifier-cases.md](../assets/fresh-quantifier-cases.md). Cost in `list_cost`: $0.3123 (four Autoplay runs $0.1419, one trial $0.1704). Raw files: `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-04/`.

- **The builder is in the loop (known).** `scripts/eval/versions.py` has a version kind `{"name": ..., "preset": "<repo path>" or "git:<rev>:<path>"}`. It renders the preset, replaces everything before the case's data block, and asserts on every case, before any call, that the head equals the rendered preset and that `<output_format>` and `</instructions>` each appear once. `scripts/tests/test_eval_preset_versions.py` builds every case of a fixture set and has the negative control of ticket 15 (a cut at the first `<available_character_ids>`, which leaves a stale copy of the old rules): with the builder mutated to cut there (`negative-control-mutation.diff`), 3 tests fail and 182 error, as expected, and all 12 pass on the real builder.
- **A Quantifier case builder is in the loop (known).** `loop.py cases quantifier-candidates`, `from-quantifier-packs` and `sheet` (`scripts/eval/quantifier_cases.py`, tests in `test_eval_quantifier_cases.py`) list the Quantifier calls of reading packs, build a set from a chosen list and print what a reader labels from, with no stored answer. No one-off script outside the repo made the set.
- **`quantifier-fresh-main` has 93 cases, labels frozen (known).** From four 25-Cycle Autoplay runs on `src/` and `data/` of `main` at `cb364e75`: 56 stays (50 in an added Room that the request lists), 2 moves to a map Room, 5 returns to an added Room, 30 off-map moves; 77 clear, 16 ambiguous. All 93 requests list the current place.
- **One run of the shipped preset: stays 99.3 %, off-map moves 84.1 % (known, 3 repeats, DeepSeek V4.1 Flash, effort low).** The stays loss of `quantifier-jev-second` (84.6 %) does not appear on requests that list the current place. This is the number that ticket 06 of jev-quantifier lacked (inferred: it supports the cause named there; the sets differ, so the comparison is between two sets).
- **Caveats (known).** One reader labelled the set, with no second reader. The `engine-moved` stratum (39 cases) was chosen with the engine's next Room, which can favour moves. Map-Room moves are 2 cases, too few for a figure. `c59`, `c13` and `c16` are labels the model contradicts with a fair reading; no label was changed after the freeze.
