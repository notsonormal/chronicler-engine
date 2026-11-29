# Fix the findings of the review of `long-term-memory-2`

Source: the review of the branch `long-term-memory-2` against `main` on 2026-11-28, at HEAD `26f606cb`. The review notes are in `tmp/branchcmp-review/` (git-ignored, so they may be gone). Line numbers are at `26f606cb`; the symbols are the stable reference.

The coordinator checked every claim below against the code on 2026-11-28 (plan review). Claims that did not hold were removed or corrected; they are listed under "Claims that did not hold".

## Goal

Remove the defects and the accidental complexity that the review found, with no change to what a player sees. One fix per section, one commit per section, in the order below. Sections 1 and 2 touch the same code: do them in that order, in separate commits.

## 1. The history cut is computed twice

`Job::narrate` (`src/application/pipeline/job.rs`) gets a cut from `Narrator::plan_cut`, writes the memory entries, then calls `Narrator::narrate` with the new entries. `narrate` → `PromptAssembler::assemble` → `LayerRenderer::render_and_fit` → `cut_prompt` → `cut_of` computes the cut again.

The two agree today (traced): `cut_of` reserves the space when stored entries exist or the unreserved cut has blocks, and the writer writes only when the cut has blocks, so both calls take the same branch. Nothing enforces it. The doc of `cut_of` says "The reserve never reads the list", and `cut_of` reads it (`self.memory_entries.entries().is_empty()`). The two CASE tests `assembler-plan-cut-matches-the-assembly` and `narrator-plan-cut-matches-the-call` exist only to guard the agreement.

Fix: the cut is computed once per Job and passed into the narrator call. `ReservedCut` (the cut and its `memory_space`) becomes the plan that `plan_cut` returns and `narrate` takes. The choice between "render with a given plan" and a prepared prompt that also keeps the rendered system layer and history entries is the implementer's; take the smaller one.

- `PromptAssembler::assemble` has no production caller other than `Narrator::assemble`. If `narrate` takes the plan, `assemble` takes it too. Do not keep a plan-less `assemble` for the tests: the 58 cases of `assembler_tests.rs` and the 27 of `narrator_tests.rs` get a test helper that plans and then renders.
- Delete the two guard cases. `scripts/validate_seam_cases.py` lists files, not case ids, so it needs no edit.
- Correct the doc of `cut_of`, and the paragraph "The Job plans the cut before the story memory writer answers…" in `docs/diataxis/explanation/prompt_system_design.md`.

## 2. The rule of which Messages go to the writer is inline in `Job::narrate`

- `let first_uncovered = dropped.len() - memory_entries.uncovered(dropped).len();` turns a slice back into an index.
- `HistoryCut` gained writer-only methods (`dropped_within_one_space`, `writer_calls`) and keeps `entry_tokens` for them.
- `write_story_memory`: `let Some(hook_input) = StoryMemoryHookInput::new(..) else { break; };` cannot take the `else` today, because `writer_calls` gives only non-empty ranges. The `if leaving_calls.is_empty()` early return is a special case. `story_memory_call(settings)` is rebuilt on every pass of the loop.
- `match order.place { NewMessage => None, NewSwipeOnLast => Some(tail.last.id) }` is written twice in `Job::narrate`.

Fix: one pure domain function gives the Message ranges of the writer calls from the cut, the entry sizes and the memory entries, as non-empty slices. `MemoryEntries` gives the first uncovered index directly. The `Option`, the `break` and the early return go, the call settings are built once, and `before` is bound once. Keep the `history_cut_tests.rs` cases of `dropped_within_one_space` and `writer_calls` as cases of the new function.

## 3. The layers of `LlmCallRecorder`

`complete` → `complete_checked` → `complete_judged`, and `complete_read_tried_twice` → `complete_read` → `complete_judged` (`src/application/llm_recorder.rs`). `complete_checked` is `pub` and `complete` is its only caller. The name `complete_read_tried_twice` states the count that `AGENT_CALL_TRIES` sets.

Fix: remove `complete_checked` and `complete_read`, and rename the retry method so the name does not state the count. Update the comment in `llm_recorder_tests.rs` that names `complete_read`.

## 4. The Quantifier answer

- `read_room_report` (`quantifier/utils/parser.rs`) runs `parse_with_movement`, which falls back to a text scan for known ids. When the confidence is low, it calls `try_parse_json_full` on the same text only to get the JSON error back. Have the parse keep the JSON error, so the text is parsed once.
- `try_parse_json_full` tries a "Code fence" shape before "Extracted" (`json_object_in`: first `{` to last `}`). Drop the fence shape only if a case shows that an answer with a brace outside its fence still reads; otherwise keep it.
- `quantify_room_with_llm_call` (`orchestration.rs`) writes out a `QuantifierReading` equal to `QuantifierReading::default()` (`QuantifierConfidence::Low` is the `#[default]`).
- `quantify_room_with_llm_call` rebuilds `QuantifierPromptContext` field by field for `QuantifierPromptBuilder::new`. Let the builder borrow the context.

## 5. An empty Persona name in the writer prompt

`StoryMemoryPrompt::transcript_entry` (`memory/prompt.rs`) labels an Input with `cast.persona_name()` and has no empty-name check, so an empty Persona name gives `[#12 ]`. `AgentRoomContext::render_recent_history` (`room_context.rs`) already handles that case. The two labels for Narration differ on purpose: the writer prompt names its label in its own text ("Messages marked Narration are written by the narrator"). Fix the empty-name case in the writer prompt, with a case in `memory/agent_tests.rs` or a prompt test. Do not merge the two matches.

## 6. Smaller code findings

- `LlmFailure::AnswerTooLong { stopped_at_limit }` (`src/error.rs`): the only constructor (`memory/parser.rs`) sets `true`. Remove the field, `stopped_at_limit_suffix` if nothing else needs it, and the wording of the `false` case. `LlmCallResult::stopped_at_limit` (`ports/llm_provider.rs`) stays: the parser reads it.
- `CutPrompt.memory_space` and `ReservedCut.memory_space`: `0` means "no block", and `cut_with_reserve` branches on `reserve_tokens == 0`. Use a type that says it. Do this with section 1, which changes the same structs.
- `assembler.rs` grew from 492 to 687 lines. After section 1, move the story-memory layer (`render_story_memory_layer`, `opening_text`, `story_memory_block` and the `STORY_MEMORY_*`, `OPENING_*` and `MEMORY_ENTRIES_*` constants) to a module in `prompting/builders/`, beside `render_memory_entry`.
- The Options and Quantifier prompt builders return `(String, String)`, which always goes into `PromptPart::system_and_user`. If they return the parts, the two `jscpd:ignore-start only the shape matches` marks (`options/prompt.rs`, `quantifier/prompt.rs`) go.
- Rule 13 of `walker_rows.rs` (`GENERATION_CALLEES`, `GENERATION_CALLERS`) does not list the story memory writer call. Add it, so no second caller grows beside `job.rs`. Read how the walker matches a method call through the receiver name first; the writer's test file then needs a place in `GENERATION_CALLERS`, as `narrator_tests.rs` has.
- `scripts/trial.py` copies `estimate_tokens` and `render_memory_entry`, and `memory_entry_rows` copies the SQL of `StoryReads::memory_entries_of`. Only `CHARS_PER_TOKEN` cites its Rust source. Give each copy a line that names its Rust source.

## 7. The duplicate gate counts an edited old clone as new

`is_new_production_clone` (`scripts/healthcheck.py`) calls a clone new when one of its production sides overlaps a line that the branch adds. So one edited line inside an old clone fails the gate. Ticket 08 chose this on purpose, named the cost, and left the other rule to the owner (`08-build-jscpd-summary-and-gate.md`, "New"). Commit `c339cb22` needed the two marks of section 6 only because of it. Decision 1 keeps this rule: the cost stays, and the accept mark is the answer to an edited old clone. Nothing to build; record the decision under `## Answer`.

## 8. Names that `CONTEXT.md` avoids

- `.expect("the forensics read back")` in `options/agent_tests.rs` (3), `memory/agent_tests.rs` (2) and `quantifier/agent_tests.rs` (1). The glossary word is LLM record. `llm_recorder_tests.rs` (`complete_happy_path_calls_provider_and_persists_forensics` and one message) and `orchestration_tests.rs` (`test_quantifier_routes_through_recorder_for_forensics` and its message) use it too, from before the branch; fix them in the same commit.
- `const NEXT_TURN` in `tests/http/story_memory.rs`: "Turn" is deprecated.
- `#[serde(rename = "WritingMemory")] WritingStoryMemory` (`generation_status.rs`): the variant is new on this branch, and no file in `assets/`, `tests/` or `scripts/` reads `"WritingMemory"`. Drop the rename and its comment.

## 9. Tests

- `test_the_measured_writer_answers_read` (`memory/agent_tests.rs`) reads `work/wayfinder-maps/long-term-memory-and-state/assets/scene-entries` at run time and pins 25 answers. Write the 25 complete answers (`first`, `last`, `answer`, `entries`) into one fixture file beside the test, read it with `include_str!`, as `template_tests.rs` reads `data/`. The pin of 25 then goes. Its comparison with the entries that the Python tool's reader kept is a check against a second reader; keep it.
- Scenario 46.13, `test_one_cut_writes_at_most_one_history_space` (`tests/http/story_memory.rs`): `writer_tokens < LONG.window` with a length/4 count can almost never fail. Use the engine's token count against the history space, as `cut_tokens_of` does, or delete the assertion.
- `long_story_app` (`tests/http/support/app_wiring.rs`) ends its script with `.story_memory(..).optional()`, so its 8 callers accept a writer call that may not happen. Give the optional call only to the callers that need it, and a required one to the callers whose window always cuts.
- A `quantifier/agent_tests.rs` case asserts the whole `serde_json` error text ("invalid type: string \"nobody\", expected a sequence at line 1 column 31"). Assert the part the engine writes, and that a JSON error is present.
- No case covers an opening larger than its space (`render_story_memory_layer` shows it whole), or a window between 1× and 1.5× of the history size, where the history and the list do not split evenly. Ticket 17's Answer admits both. Add an assembler case that pins each behaviour as it is.

## 10. Code that comments were covering up

- `scripts/vale_lint.py`, `print_text_report`: both branches of `if quiet:` write the same output, so `quiet` does nothing. Remove the parameter, or make it change the output.
- `Narrator::recorder` is public, and only `bootstrap/wiring_tests.rs` calls it. `GameViewQuery::story_messages` → `StoryReads::messages` is called only from `tests/`. Gate both behind `#[cfg(feature = "testing")]`, as `core.rs` does. `testing` is a default feature, so this marks them as test-only; it does not shrink the default build.
- `gate.rs`: `// Unreachable: the loop accepts one Job at a time.` marks a live match arm that returns `NotAccepted::StillThinking`, and the doc of `AutoplayAccept::NotAccepted` says the same of a path. Make the type rule the case out, or test the arm and drop the word "Unreachable". If the gate changes, run `/verify-gate`.

## Decisions

The owner's answers go here before the build starts.

1. **Which clone is new (section 7): keep the overlap rule** (owner, 2026-11-28). An edit inside an old clone makes it new, and an accept mark answers it.

Settled by the plan review, not asked:

- `BeforeNarrationAgent` stays a trait. Every hook trait has one implementation (`QuantifierAgent`, `OptionsGeneratorAgent`, `StoryMemoryWriter`), so a trait with one implementation is the pattern of the hooks here.
- `Role::StoryMemory => "memory"` stays. It is the stored agent name of the LLM records, beside `"options"` and `"trigger"`, and `GameViewQuery::role_health` and `trial.py` count rows by it.

## Claims that did not hold

- "`drop_to_free` still takes the sizes, so the data has two sources" (thermo-nuclear review). `drop_to_free` takes character counts, and `entry_tokens` holds token counts: the overflow guard counts characters on purpose.
- "Share one sender-label function" (two reviews). The Narration labels differ on purpose; only the empty-name case is a defect (section 5).
- "The replay test compares the reader with itself" (test police). It compares the engine's reader with the Python tool's reader.
- "scene entry" in `src/` (standards review). It is not there.

## Not in scope

- The migration code and the `assert_eq!(version, 35)` repeats: [Grilling: how should the schema change…](../../wayfinder-maps/unclebob-quality-tools/issues/12-grilling-migration-model.md).
- The behaviour change of ticket 20 (a refused Quantifier or Options answer is a failed call). The owner accepted it.
- The delegate queue bug and its limit per provider: [issue 29](../closed/29-bug-a-cancel-keeps-a-place-of-the-delegate-queue.md).
- The overlap of `narrator_tests.rs::test_the_narrator_hands_over_the_world_global_rules` and `assembler_tests.rs::test_the_global_rules_render_into_the_system_prompt`. The two call different entry points, and the narrator case fails if the narrator stops passing the values.
- The coverage gaps under 80 % (the `name()` methods and `tracing` arguments).
- Pair B8 of ticket 09 and the `--all` listing of test clones.

## What already exists

- `ReservedCut` in `assembler.rs`: the plan of section 1.
- `MemoryEntries::uncovered` and `HistoryCut::writer_calls`: the logic of section 2, to move, not rewrite.
- `AgentRoomContext::render_recent_history`: the empty-name rule of section 5.
- `QuantifierReading::default()`: section 4.
- `#[cfg(feature = "testing")]` in `storage/core.rs`: section 10.
- `include_str!` of a data file in `template_tests.rs`: section 9.

## Failure modes

- **Section 1:** a plan made for one set of narration inputs and used with another. The plan must come from the same load of inputs; the Job already loads them once (`planned`, `..planned`). A failed narrator call after the plan changes nothing: the Job fails as today.
- **Section 2:** a writer range that falls outside the history. Today `history.get(range).unwrap_or_default()` hides it as an empty call; the new function gives slices of the history, so it cannot happen.
- **Section 4:** an answer that read before and is refused after. The Quantifier cases of `parser_tests.rs` and `agent_tests.rs` stay unchanged and must pass.

## Done when

- Every section is fixed as written, or has a line under `## Answer` that says why it stays.
- **Outside check: no existing assertion changes, except the ones a section names.** The behaviour of sections 1 to 6 must not move, so `git diff` of `tests/http/story_memory.rs`, `assembler_tests.rs`, `narrator_tests.rs` and the Agent test files shows only the named edits, the helper of section 1 and the removed guard cases. A reviewer checks this diff.
- `python build.py` passes, and `/verify-gate` if section 10 changed the gate.
- The specs and Diátaxis docs that a fix makes false are updated (section 1 at least).

## Answer

- **Section 7 stays as it is** (Decision 1, owner, 2026-11-28). `is_new_production_clone` keeps the overlap rule: an edit inside an old clone makes it new, and an accept mark answers it. Nothing was built.
- **Section 6, the builders that return the parts: not done.** On 2026-11-28 the Options and Quantifier `build()` methods still matched as a 9-line clone after they returned the parts, and `python build.py duplicates` failed. The two `jscpd:ignore-start only the shape matches` marks stay.
- **Section 8, the glossary word:** `CONTEXT.md` names the stored record of a model call **LLM message**, not "LLM record", so the renames use "LLM message".
- **Section 9, `long_story_app`:** on 2026-11-28 it had 3 callers, not 8, all in `tests/http/settings_connection_form.rs`, and each cuts the history once. So all three take a required writer call, and the optional one is gone.
- **Section 10, the `gate.rs` arm: comment only.** The word "Unreachable" is gone from the arm and from the doc of `AutoplayAccept::NotAccepted`. The arm comment now says it guards against a caller that breaks the one-Job-at-a-time order. The doc of `AutoplayAccept::NotAccepted` now names the case as a refusal while the run's own Job is in flight. No test was added: only the Autoplay loop calls `accept_for_autoplay`, so no HTTP scenario reaches the arm. A type rule was not chosen, because it would add a proof token to the gate API. `/verify-gate` holds, with every mutant caught.
