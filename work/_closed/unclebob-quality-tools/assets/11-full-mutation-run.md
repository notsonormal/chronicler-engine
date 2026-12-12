# Asset 11: what a mutation run over all production code finds

Ticket: [11](../issues/11-research-full-mutation-run.md). Run at commit `0c0a83d1`, worktree `tmp/mut-wt`, cargo-mutants with nextest over lib + `tests/{storage,bootstrap,http,llm}` (not browser, guardrails or architecture). Sorted on 2026-11-29 by three read-only scouts from `tmp/mut-sort/BRIEF.md`; the coordinator spot-checked their claims against the code.

## Totals

- **Run:** 2,455 mutants in 22 h serial: 1,714 caught (including the 2 timeouts, both caught on a re-run with a 1,800 s limit), 166 survived, 575 unviable (23 %, did not compile). Machine time: caught 16.7 h, missed 3.4 h, unviable 1.7 h, timeout 0.4 h.
- **Survival:** 166 of 1,880 viable mutants (8.8 %), against 95.2 % line coverage (ticket 01). The tests run nearly every line but do not check every line they run.

| Class | Adapters | Application | Domain, bootstrap, error, utils | Total |
|---|---|---|---|---|
| missing-test | 36 | 35 | 21 | **92** |
| low-value | 22 | 25 | 3 | **50** |
| dead-code | 9 | 0 | 3 | **12** |
| equivalent | 5 | 1 | 6 | **12** |
| total | 72 | 61 | 33 | 166 |

Test kind for the 92 missing tests: **68 example, 24 property, 0 model.** The property rows cluster in prompt fitting (`assembler.rs`, `token_budget.rs`), the brace scan of `sections.rs`, the picker lists of `view_models.rs`, the history cut and the Trigger count.

Caveats (inferred): survivors that only the browser, guardrails or architecture tiers would kill are counted as survivors (the adapters list names 3 in `screen_part_names`). "dead-code" on a migration step means a later step undoes its effect on a fresh database; deleting an applied step still needs a check against databases at older versions.

## Defects found

- **known** `src/adapters/driven/llm/transport/utils/response.rs:149` (still on `main` of this branch): `&error_body[..500]` slices a provider's error body at byte 500. When that byte falls inside a multi-byte character the call panics instead of returning the HTTP failure. Found by reading the code behind a survivor, not by a test.

## Most important missing tests

1. A Message whose active Swipe is not Swipe 0: the next generation must read the active Swipe's state (`stories.rs`); the storage tests only write a state on Swipe 0.
2. Prompt fitting: the tests check that the prompt fits, not that the cut keeps the most history that fits (`assembler.rs`, `token_budget.rs`, `history_cut.rs`); property tests.
3. The brace scan of the prompt sanitizer (`sections.rs`): mutants read past a trailing `{`; a property test against a reference scan kills all five.
4. Character sheets and Character seeding are not round-tripped (`models/character.rs`, `bootstrap/load.rs`).
5. Preset rules: deleting a preset used by the quantifier or impersonate slot (`settings.rs` `references`), boot seeding that overwrites an author's preset with only `writing_style` or `output_format` (`run.rs`), a one-mode preset create saved for both modes.
6. The HTTP picker lists and two forms (Connection `max_tokens_ceiling`, World rules and room images) have no HTTP assertion.
7. The Narrator's clamped response length (`narrator.rs`), the Quantifier fence reader with prose before the fence (`parser.rs`), the stopped-at-limit failure text (`error.rs`).

## Sorted survivors: Adapters (72; class codes MT missing-test, LV low-value, DC dead-code, EQ equivalent)

Read at commit 0c0a83d1 in `tmp/mut-wt`. Run tiers: lib + `storage`, `bootstrap`, `http`, `llm`. Not run: browser, guardrails, architecture.
Mutant column = the input line, without the `src/adapters/` prefix. Epistemic status: "known" = read in code; "inferred" = reasoned, not run.

Classes: missing-test (MT), equivalent (EQ), dead-code (DC), low-value (LV).

| mutant | class | test kind | reason |
|---|---|---|---|
| driven/storage/changes.rs:115:9: replace ChangeCounters::log with () | LV | - | `log` only writes a `tracing::debug!` line. |
| driven/storage/changes.rs:115:12: delete ! in ChangeCounters::log | LV | - | Same debug line: it would log only for an empty kind list. |
| driven/storage/changes.rs:123:9: replace ChangeCounters::forget_game with () | MT | example | `forget_game` is called from `gate.rs` (delete Game, lines 585/593) and no test reads the counters afterwards. Test: raise a Game kind, delete the Game through the gate, assert `versions(Some(id)).game.numbers` is all zero. Known: `versions()` reads a missing entry as zeros, so the effect is visible. |
| driven/storage/stories.rs:410:9: replace StoryReads<'_>::active_swipe_index -> Result<usize, EngineError> with Ok(0) | MT | example | Used by `read_tail` to pick the Swipe state of the Message before the last one. With `Ok(0)` the tail takes the state of Swipe 0 even when the player swiped that Message to Swipe 1 and then went on. No test gives the second-to-last Message an active Swipe above 0 with a different state. Test: swipe a Narration (new Swipe with a moved Room), play on, assert `state_before_last` is the Swipe 1 state. (A model test over swipe/new/switch sequences would also kill it.) |
| driven/storage/worlds.rs:211:39: replace match guard Self::is_unique_violation(&e) with true in Storage::write_world_row | MT | example | Any non-unique SQLite failure on an Insert would answer "World already exists". Only the duplicate-key case is tested (`world_storage.rs:388`, `:589`). Test: make the insert fail another way (a `RAISE(ABORT)` trigger on `worlds`) and assert `EngineError::Database`. Low value: that failure is rare. |
| driven/storage/worlds.rs:234:9: replace Storage::is_unique_violation -> bool with true | MT | example | Same test as the guard mutant above: `is_unique_violation` has this one caller. |
| driven/utils/harper.rs:56:28: replace > with == in apply_suggestions | MT | example | Skips empty-span lints (`start == end`, a pure insertion) and lets an inverted span through. `harper_tests.rs` uses replace spans and one out-of-bounds span. Test: a lint with span `3..3` and an insert suggestion is applied; a lint with an inverted span is skipped. Inferred: Harper emits empty-span lints. |
| driven/utils/harper.rs:56:28: replace > with >= in apply_suggestions | MT | example | Skips every empty-span insertion lint. The same insertion test kills it. |
| driven/utils/mock.rs:12:5: replace extract_player_input -> Option<String> with None | LV | - | Mock LLM utility: only the echo text of the mock narration changes. |
| driven/utils/mock.rs:12:5: replace extract_player_input -> Option<String> with Some(String::new()) | LV | - | Mock code, as above. |
| driven/utils/mock.rs:12:5: replace extract_player_input -> Option<String> with Some("xyzzy".into()) | LV | - | Mock code, as above. |
| driven/utils/mock.rs:15:32: replace == with != in extract_player_input | LV | - | Mock code, as above. |
| driven/utils/mock.rs:29:5: replace between -> Option<String> with None | LV | - | Mock code: helper of `extract_player_input`. |
| driven/utils/mock.rs:29:5: replace between -> Option<String> with Some(String::new()) | LV | - | Mock code, as above. |
| driven/utils/mock.rs:29:5: replace between -> Option<String> with Some("xyzzy".into()) | LV | - | Mock code, as above. |
| driven/utils/mock.rs:29:34: replace + with - in between | LV | - | Mock code, as above. |
| driving/http/app_state.rs:82:9: replace AppState::template_failure_context -> String with String::new() | LV | - | Only the wording of an `EngineError::Template` message after an askama render failure, which no test can reach. |
| driving/http/app_state.rs:82:9: replace AppState::template_failure_context -> String with "xyzzy".into() | LV | - | Same message wording. |
| driving/http/view_models.rs:52:9: replace SelectOptionView::providers -> Vec<Self> with vec![] | MT | example | The provider `<select>` of the connection form would have no options, so the player could not pick a provider. `tests/http/settings*.rs` post provider values but never read the form. Test: GET the add and edit connection forms, assert the three providers are listed and the stored one is `selected`. |
| driving/http/view_models.rs:57:46: replace == with != in SelectOptionView::providers | MT | example | Marks every provider selected except the current one. The same form test kills it. |
| driving/http/view_models.rs:95:44: replace \|\| with && in SelectOptionView::presets | MT | property | The picker would list only a preset that is both allowed and selected. No HTTP test reads the preset `<option>`s (only the browser tier does). Property: for any presets, mode and selected id, the options are exactly the presets that allow the mode plus the selected one, in input order. |
| driving/http/view_models.rs:95:52: replace == with != in SelectOptionView::presets | MT | property | A selected preset that the mode disallows drops out and shows as "(missing) id". The same property kills it. |
| driving/http/view_models.rs:115:12: delete ! in SelectOptionView::from_presets | MT | property | Adds a "(missing)" duplicate when the selected preset is present and omits the entry when it is gone. Property: exactly one option is selected, its value is the selected id, and no value appears twice. |
| driving/http/view_models.rs:115:44: replace == with != in SelectOptionView::from_presets | MT | property | Same property as above (the "(missing)" entry depends on the `any` test). |
| driving/http/view_models.rs:190:9: replace PreviewIssueView::from_check_result -> Vec<Self> with vec![] | MT | example | The text-check preview would show no issues. No test renders `TextCheckPreviewTemplate` with issues (`tests/http` only has the text-check settings save). Test: render with two issues, assert both messages and kinds appear. |
| driven/llm/providers/mock.rs:132:50: replace % with / in <impl LlmProvider for MockBackend>::complete | LV | - | Mock provider cycling through `with_narrations`. (With `/`, the second call repeats the first, or the index runs out of range.) Mock code. |
| driven/storage/models/character.rs:28:47: replace + with * in DbCharacterSheet::from_row | MT | property | Reads `description` from the `name` column for a Character (first column 3). `world_storage.rs` stores sheets but never asserts description/personality/summary. Property: any `CharacterSheet` (8 distinct non-empty fields) round-trips through the world store, as a Character and as a Persona. |
| driven/storage/models/character.rs:29:47: replace + with * in DbCharacterSheet::from_row | MT | property | `personality` read from the wrong column for a Character (3*2 = 6, the `scenario` column). It is the same index for a Persona (2+2 = 2*2), so only the Character round trip kills it. Same property. |
| driven/storage/models/character.rs:32:43: replace + with * in DbCharacterSheet::from_row | MT | property | `summary` read from the wrong column. Same property. |
| driven/storage/models/character.rs:46:54: delete ! in DbCharacterSheet::to_sheet | MT | example | A stored non-empty summary would read as none, and an empty one as `Some("")`. Test: round trip a non-empty summary and an empty one. |
| driven/storage/models/character.rs:47:66: delete ! in DbCharacterSheet::to_sheet | MT | example | Same for `profile_image`. |
| driven/storage/models/character.rs:78:45: replace + with - in DbCharacter::from_row | DC | - | `DbCharacter.updated_at` is read from the row and no code reads it again (`to_card` ignores it). Remove the field and its column read. |
| driven/storage/models/persona.rs:26:45: replace + with * in DbPersona::from_row | DC | - | `DbPersona.created_at` is never read after `from_row` (`to_card` ignores it). Same dead read as above. |
| driven/storage/utils/plumbing.rs:81:17: replace < with == | EQ | - | The `const _` step-order assertion. The mutant empties the loop, so the check passes. On the correct list this changes nothing at run time. |
| driven/storage/utils/plumbing.rs:81:17: replace < with > | EQ | - | Same: the loop never runs. |
| driven/storage/utils/plumbing.rs:87:18: replace > with < | EQ | - | `index < 0` is never true for `usize`, so the chain check is skipped. The list is correct, so the result is the same. |
| driven/storage/utils/plumbing.rs:146:5: replace games_with_unknown_world -> Result<Vec<String>, EngineError> with Ok(vec![]) | LV | - | Its only use is the `tracing::warn!` loop in `warn_games_with_unknown_world`. |
| driven/storage/utils/plumbing.rs:146:5: replace games_with_unknown_world -> Result<Vec<String>, EngineError> with Ok(vec![String::new()]) | LV | - | Same warn line. |
| driven/storage/utils/plumbing.rs:146:5: replace games_with_unknown_world -> Result<Vec<String>, EngineError> with Ok(vec!["xyzzy".into()]) | LV | - | Same warn line. |
| driven/storage/utils/plumbing.rs:164:5: replace warn_games_with_unknown_world -> Result<(), EngineError> with Ok(()) | LV | - | Only writes migration warn lines. |
| driven/storage/utils/plumbing.rs:385:5: replace backfill_game_world_key -> Result<(), EngineError> with Ok(()) | MT | example | Step 12 matters only on a database that is older than the step-9 `games` shape (no `world_key`). The migration tests run the whole chain on a fresh database, where step 9 already creates the column, and then reset `user_version` (`plumbing_tests.rs`), so every early step sees a current schema. Test: build the old-shape `games` table by hand, migrate, assert the column and the backfill. Low value if no such database exists anywhere (I don't know). The backfilled rows are erased by step 28 anyway. |
| driven/storage/utils/plumbing.rs:417:5: replace drop_world_starting_room -> Result<(), EngineError> with Ok(()) | MT | example | Step 14 drops `worlds.starting_room_id`, which no create statement in this file adds, so only an old database has it. Same missing old-shape fixture. Test: a `worlds` table with the column, migrate, assert the column is gone and a world insert works. |
| driven/storage/utils/plumbing.rs:425:5: replace add_swipe_replay -> Result<(), EngineError> with Ok(()) | DC | - | Step 15 adds `message_swipes.replay`. Step 22 reads and drops it (nothing existed to copy on a database that lacked it), and step 28 drops and rebuilds `message_swipes` anyway. The final schema and data are the same. Collapse step 15 to a no-op. |
| driven/storage/utils/plumbing.rs:425:8: delete ! in add_swipe_replay | DC | - | As above: on a fresh chain it skips the `ALTER`, and steps 22 and 28 hide the difference. |
| driven/storage/utils/plumbing.rs:445:5: replace drop_message_sender -> Result<(), EngineError> with Ok(()) | DC | - | Step 28 drops and rebuilds `messages` without `sender`, so dropping the column at step 17 changes no final state. |
| driven/storage/utils/plumbing.rs:453:5: replace add_settings_narrative_posture -> Result<(), EngineError> with Ok(()) | DC | - | Step 18 adds `settings.narrative_perspective` and `narrative_tense`, and step 19 drops both. Nothing reads them in between. |
| driven/storage/utils/plumbing.rs:453:8: delete ! in add_settings_narrative_posture | DC | - | Same pair (18 adds, 19 drops). |
| driven/storage/utils/plumbing.rs:460:8: delete ! in add_settings_narrative_posture | DC | - | Same pair, `narrative_tense`. |
| driven/storage/utils/plumbing.rs:651:5: replace drop_game_posture_copies -> Result<(), EngineError> with Ok(()) | DC | - | Step 21 drops `games.narrative_perspective/tense`. Step 23 adds them back if missing and rewrites every row from the World, so the final schema and data match. Steps 21 and 23 cancel. |
| driving/http/builders/headers.rs:77:9: replace RoleHealthState<'a>::is_failed -> bool with true | MT | example | `banner_detail` uses it for the CSS class `error-role degraded`. `failure_display.rs` checks the "last call succeeded" line and the role name, never the class. Test: a banner with one failed role and one healthy role; only the failed one has `degraded`. |
| driving/http/builders/headers.rs:77:9: replace RoleHealthState<'a>::is_failed -> bool with false | MT | example | Same test: no role would be marked degraded. |
| driving/http/utils/answer_words.rs:13:44: replace * with + | MT | example | The read limit of an unbuilt failure body becomes 1088 bytes instead of 64 KiB; a longer body reads as empty (`unwrap_or_default`). Test: a route that answers 4xx with a 2 KiB plain body; assert the wrapped answer holds the text. |
| driving/http/utils/fragment.rs:19:5: replace render_failure_response -> Response<Body> with Response::new(Default::default()) | MT | example | A template render failure would answer an empty 200 instead of the failed answer. Tests render only working templates. Test: `render_response` with a hand-written `Template` whose `render` fails; assert status 500 and "Template error". |
| driving/http/utils/fragment.rs:19:5: replace render_failure_response -> Response<Body> with Response::from(Default::default()) | MT | example | Same test. |
| driving/http/utils/view_models.rs:34:23: replace < with <= in render_quote_events | EQ | - | Only adds an empty `Event::Text("")` before a quote at the text start. `push_html` writes nothing for empty text, so the HTML is the same. Only a test of the raw event `Vec` could tell. |
| driving/http/utils/view_models.rs:41:19: replace < with <= in render_quote_events | EQ | - | Same: an empty trailing `Event::Text("")` writes nothing. |
| driven/llm/transport/utils/request.rs:15:5: replace next_request_id -> u64 with 0 | LV | - | The id is only in `[LLM][req:N]` log lines (`client.rs`, `response.rs`). |
| driven/llm/transport/utils/request.rs:15:5: replace next_request_id -> u64 with 1 | LV | - | Same log correlation id. |
| driven/llm/transport/utils/response.rs:148:43: replace > with == in handle_response | MT | example, property | A failed HTTP answer with a body over 500 bytes would keep its whole body in the error and in the stored LLM message, and an exactly-500-byte body would get a "..." suffix. `response_tests.rs:214` checks one HTTP error, not the cut. Test: 600-byte body gives 500 bytes plus "..."; 500 bytes stays whole. Property: for any body, no panic and the snippet is at most 503 bytes. Inferred, a likely real bug: `&error_body[..500]` panics when byte 500 falls inside a multi-byte character, so a non-ASCII error body would kill the call thread. |
| driven/llm/transport/utils/response.rs:148:43: replace > with >= in handle_response | MT | example | An exactly-500-byte body would get a "..." added though nothing was cut. The same boundary test kills it. |
| driving/http/prompt_presets/handlers/prompt_presets.rs:173:52: replace \|\| with && in save_preset_handler | MT | example | A create post with only one mode checked would save the preset for both modes. The test at `tests/http/prompt_presets.rs:1150` posts both flags true, and the default case posts none. Test: post `allowed_mode_novel=true` only; assert stored `allowed_modes == [Novel]`. (Four flag combinations as a table.) |
| driving/http/prompt_presets/templates/prompt_presets.rs:83:9: replace PromptPresetsTemplate::impersonate_cards -> Vec<SafeHtml> with vec![] | MT | example | The Impersonate section of the presets panel would show no cards. Panel tests do not read the impersonate list. Test: render the panel and assert each of the four lists shows its seeded preset names. |
| driving/http/screen/handlers/parts.rs:49:5: replace screen_part_names -> impl Iterator<Item =&'static str> with ::std::iter::empty() | LV | - | The doc says only the guardrail and parity tests call it (`tests/infrastructure/guardrails/mod.rs:481`, `:494`), which the run did not include. The guardrails tier probably kills it (inferred). |
| driving/http/screen/handlers/parts.rs:49:5: replace screen_part_names -> impl Iterator<Item =&'static str> with ::std::iter::once("") | LV | - | Same: guardrails-only caller, out of the run's tiers. |
| driving/http/screen/handlers/parts.rs:49:5: replace screen_part_names -> impl Iterator<Item =&'static str> with ::std::iter::once("xyzzy") | LV | - | Same. |
| driving/http/settings/handlers/settings.rs:273:17: delete field max_tokens_ceiling from struct LlmConnection expression in edit_connection_handler | MT | example | Editing a Connection through the form would erase its `max_tokens_ceiling` (the form cannot set it, so the handler copies it over). No test edits a Connection that has a ceiling. Test: seed a Connection with `max_tokens_ceiling: Some(n)`, edit it by form, assert the ceiling is still `Some(n)`. |
| driving/http/worlds/handlers/worlds.rs:59:9: replace WorldForm::global_rules_list -> Vec<String> with vec![] | MT | example | The only world form post in `tests/http/worlds.rs` sends `global_rules=""`. A saved World would lose all its rules. Test: post "a\n\n  b  \n" to create and update; assert the stored rules are `["a","b"]`. |
| driving/http/worlds/handlers/worlds.rs:59:9: replace WorldForm::global_rules_list -> Vec<String> with vec![String::new()] | MT | example | Same test. |
| driving/http/worlds/handlers/worlds.rs:59:9: replace WorldForm::global_rules_list -> Vec<String> with vec!["xyzzy".into()] | MT | example | Same test. |
| driving/http/worlds/handlers/worlds.rs:61:25: delete ! in WorldForm::global_rules_list | MT | property | Keeps only the blank lines. Property: for any text, the rules equal its trimmed non-blank lines, in order. |
| driving/http/worlds/handlers/worlds.rs:80:68: delete ! in WorldForm::into_world_card | MT | example | On create, an empty image field would be kept as `Some("")` and a real path dropped. Test: create with `default_room_image=/x.png` and with an empty value; assert `Some("/x.png")` and `None`. |
| driving/http/worlds/handlers/worlds.rs:198:72: delete ! in update_world_handler | MT | example | The same on update. Same test through the update route. |

### Per-file summary

Counts: MT 36, EQ 5, DC 9, LV 22 = 72.

- driven/storage/changes.rs: 3 survivors. LV 2, MT 1 (`forget_game`: no test of a deleted Game's counters).
- driven/storage/stories.rs: 1 survivor. MT 1 (the Swipe state before the last Message, after a swipe).
- driven/storage/worlds.rs: 2 survivors. MT 2 (a non-duplicate insert error reads as a duplicate), low value.
- driven/utils/harper.rs: 2 survivors. MT 2 (empty-span insertion lints are skipped).
- driven/utils/mock.rs: 8 survivors. LV 8 (mock narration text).
- driving/http/app_state.rs: 2 survivors. LV 2 (error wording).
- driving/http/view_models.rs: 7 survivors. MT 7 (provider and preset picker options; the preview issue list).
- driven/llm/providers/mock.rs: 1 survivor. LV 1.
- driven/storage/models/character.rs: 6 survivors. MT 5 (no sheet round trip), DC 1 (`updated_at` never read).
- driven/storage/models/persona.rs: 1 survivor. DC 1 (`created_at` never read).
- driven/storage/utils/plumbing.rs: 17 survivors. EQ 3 (const check), LV 4 (warn lines), MT 2 (steps 12 and 14: no old-shape database fixture), DC 8 (steps 15, 17, 18 and 21 are undone or erased by steps 19, 22, 23 and 28).
- driving/http/builders/headers.rs: 2 survivors. MT 2 (the `degraded` class of the failure banner).
- driving/http/utils/answer_words.rs: 1 survivor. MT 1 (the 64 KiB read limit).
- driving/http/utils/fragment.rs: 2 survivors. MT 2 (the template failure answer).
- driving/http/utils/view_models.rs: 2 survivors. EQ 2.
- driven/llm/transport/utils/request.rs: 2 survivors. LV 2.
- driven/llm/transport/utils/response.rs: 2 survivors. MT 2 (the 500-byte error snippet; a likely UTF-8 panic).
- driving/http/prompt_presets/handlers/prompt_presets.rs: 1 survivor. MT 1 (one-mode create).
- driving/http/prompt_presets/templates/prompt_presets.rs: 1 survivor. MT 1 (impersonate cards).
- driving/http/screen/handlers/parts.rs: 3 survivors. LV 3 (only the guardrails tier calls it).
- driving/http/settings/handlers/settings.rs: 1 survivor. MT 1 (edit keeps `max_tokens_ceiling`).
- driving/http/worlds/handlers/worlds.rs: 6 survivors. MT 6 (the rules list and the room image of the World form).

## Sorted survivors: Application (61)

Run commit 0c0a83d1, read in `tmp/mut-wt`. Epistemic status: the code reads are **known**; the claims that no test checks a thing come from reading the tests that run the code (not from running them), so they are **inferred** from that read. Mutant lines are as in `part-application.txt`.

Classes: missing-test (35), low-value (25), equivalent (1), dead-code (0).

| mutant | class | test kind | reason |
|---|---|---|---|
| src/application/connection_test_service.rs:73:17: delete field max_tokens from struct CallSettings expression in ConnectionTestService::test_connection | missing-test | example | The probe asks for `TEST_MAX_TOKENS = 8`; without the field it asks for `CallSettings::default()` (the default response length). `connection_test_service_tests.rs` runs `test_connection` against `MockBackend`, which ignores the length, and `SpentBudgetProvider`, which ignores its settings. Kill: a capturing provider asserts the settings it receives have `max_tokens == 8`. |
| src/application/errors.rs:57:9: replace <impl std::fmt::Debug for ApplicationError>::fmt -> std::fmt::Result with Ok(Default::default()) | low-value | – | Debug output only (it forwards to Display, which is tested). |
| src/application/errors.rs:63:9: replace <impl std::error::Error for ApplicationError>::source -> Option<&(dyn std::error::Error +'static)> with None | low-value | – | Nothing in `src/` or the tests calls `.source()` or walks an error chain; only the trait contract changes. |
| src/application/errors.rs:64:13: delete match arm Self::Engine(e) in <impl std::error::Error for ApplicationError>::source | low-value | – | Same as the line above: no reader of `source()`. |
| src/application/llm_recorder.rs:31:9: replace <impl std::fmt::Debug for LlmCallRecorder>::fmt -> std::fmt::Result with Ok(Default::default()) | low-value | – | Debug output only. |
| src/application/llm_recorder.rs:54:9: replace LlmCallRecorder::provider_label -> String with String::new() | low-value | – | Callers are `tracing::info!` lines (options, quantifier, memory writer, wiring) and the `Narrator` Debug impl. Log text only. |
| src/application/llm_recorder.rs:54:9: replace LlmCallRecorder::provider_label -> String with "xyzzy".into() | low-value | – | Same: log text only. |
| src/application/autoplay/driver.rs:124:9: replace AutoplayRun::log_cycles with () | low-value | – | It only writes one `tracing::info!` line per ended cycle. |
| src/application/autoplay/driver.rs:124:26: replace > with == in AutoplayRun::log_cycles | low-value | – | Decides whether the log line is written; no state changes. |
| src/application/autoplay/driver.rs:124:26: replace > with < in AutoplayRun::log_cycles | low-value | – | Same: log line only. |
| src/application/autoplay/driver.rs:124:26: replace > with >= in AutoplayRun::log_cycles | low-value | – | Same: log line only. |
| src/application/autoplay/pause.rs:92:9: replace <impl Drop for PauseHandle>::drop with () | low-value | – | Test-only pause point (`PauseHandle`). The drop only frees a loop when a test panics before `release`; a passing test calls `release` itself. |
| src/application/games/catalogue.rs:249:37: replace == with != in GameCatalogue::reset | missing-test | example | The `==` at col 37 is `g.world_key == world_key`, the filter that collects the names of the other Games of the same World. `test_reset_replaces_current_game` has one Game in one World, so the list is empty either way. Kill: two Games of one World, reset the first, assert the new Game's stable name differs from the sibling's (with the mutant the sibling is not counted and the name can collide). |
| src/application/games/view_query.rs:111:53: replace == with != in GameViewQuery::get_character_headshots | missing-test | example | Picks the card of each present Character by id. The only tests on this function are "Game missing" and `test_get_character_headshots_scene_only_empty` (no Character present). Nothing tests a present Character with an image. Kill: a World with 3 Characters, 1 present with an image, assert exactly that one `(image_path, name)`. A player would see the wrong Character's headshot, or none. |
| src/application/generation/gate.rs:751:9: replace JobWriter::job_id -> u64 with 0 | low-value | – | Callers: tracing span fields and `warn!` lines in `job.rs`. The gate checks the Job with its own private `id`, not this getter. |
| src/application/generation/gate.rs:751:9: replace JobWriter::job_id -> u64 with 1 | low-value | – | Same: log and span text only. |
| src/application/generation/job_tasks.rs:16:33: delete ! in JobTasks::watch | low-value | example | Test-support watch (`wait` and `running` serve tier-1 tests and `tests/http` helper). The mutant drops a still-running Job's handle from the watch when another Job is watched, so a test would stop waiting early. A 3-line example (watch a running task, watch a second, `running() == 2`) kills it, but it protects only test plumbing. |
| src/application/generation/job_tasks.rs:27:9: replace JobTasks::running -> usize with 0 | low-value | example | Only caller is the `<= limit` poll in `tests/http/support/http_requests.rs`; `running() == 0` makes that poll pass at once. Test plumbing. |
| src/application/generation/job_tasks.rs:27:9: replace JobTasks::running -> usize with 1 | low-value | example | Same: the poll only needs `<= limit`. |
| src/application/generation/job_tasks.rs:30:30: delete ! in JobTasks::running | low-value | example | Same: counts finished tasks instead of running ones; test plumbing. |
| src/application/narration/narrator.rs:55:9: replace <impl std::fmt::Debug for Narrator>::fmt -> std::fmt::Result with Ok(Default::default()) | low-value | – | Debug output only. |
| src/application/narration/narrator.rs:145:21: delete field max_tokens from struct CallSettings expression in Narrator::narrate | missing-test | example | The narrator sends `assembled.max_tokens` (the length clamped to the room the prompt leaves), not `call.max_tokens`. `test_the_preset_samplers_and_the_game_reach_the_model_call` asserts 700, but the test builds `call` from the same budget (700) and the window is large, so the clamp changes nothing. Kill: a small context window where `response_tokens` is below the budget's `max_tokens`; assert the model call carries the clamped length. A player would see a call that asks for more than the window holds. |
| src/application/narration/narrator.rs:202:31: replace match guard !text.is_empty() with true in Narrator::user_message | missing-test | example | With `Some("")` the mutant sends an empty user message instead of the Input that ends the window. The assembler leaves the Player Input out when the last kept history entry is that Input, so the output is the same unless the history space keeps no entry. `test_a_continue_answers_the_input_that_ends_the_window` fits the whole history. Kill: a Continue after an Input with a history space too small to keep it; assert the prompt still holds the Input (as the Player Input block). Edge case, low impact. |
| src/application/narration/narrator.rs:223:9: replace Narrator::previous_input -> Option<&str> with None | missing-test | example | Same example as the line above: it differs only when the last Input is not kept in the history. |
| src/application/narration/narrator.rs:223:9: replace Narrator::previous_input -> Option<&str> with Some("") | missing-test | example | Same example as above (an empty message is the same as none). |
| src/application/pipeline/job.rs:138:9: replace Job::record_on_span with () | low-value | – | Records `job`, `kind` and `step` into the tracing span; log context only. |
| src/application/pipeline/job.rs:380:13: delete field game from struct CallSettings expression in Job::story_memory_call | missing-test | example | The Game on the call settings feeds the provider session header (`chat_completions.rs` reads `settings.game`). `agents/memory/agent_tests.rs:308` checks the Game only because that test sets it by hand. No Job-level test checks the settings that the story memory writer call gets. Kill: a Job test with `ScriptedModel` and a cut history; assert the writer call carries `game == Some(the Game)` and the ceiling-limited `max_tokens`. A player would see lost provider session affinity (cache) for memory writer calls. |
| src/application/prompting/assembler.rs:309:47: replace == with != in LayerRenderer<'a>::cut_with_reserve | missing-test | property | `reserve_tokens == 0` picks whether the overflow guard subtracts the opening block. Tests such as `test_a_full_list_fits_beside_a_player_input_of_any_length` only check that the prompt fits, not that the cut is the largest one that fits. Kill: proptest over history sizes, window sizes, opening length, memory entries and Player Input length; assert the prompt fits `input_limit` and that keeping one more older entry would not. |
| src/application/prompting/assembler.rs:315:17: replace + with - in LayerRenderer<'a>::cut_with_reserve | missing-test | property | The opening block length plus the 2-char separator; `-` shifts the guard by 4 chars. Same property as above (an exact-boundary example also kills it, but only a 4-char boundary). |
| src/application/prompting/assembler.rs:315:17: replace + with * in LayerRenderer<'a>::cut_with_reserve | missing-test | property | `*` doubles the opening length in the guard, so history is dropped too early. Fits-the-limit tests do not see over-cutting; the maximal-cut property does. |
| src/application/prompting/assembler.rs:319:25: replace > with >= in LayerRenderer<'a>::cut_with_reserve | equivalent | – | `excess_chars >= 0` always holds, so `drop_to_free(.., 0)` runs, but its loop `while freed < excess` never starts and it pushes no block (`history_cut.rs:53`). No change in the cut. |
| src/application/prompting/assembler.rs:346:60: replace * with + in LayerRenderer<'a>::excess_chars | missing-test | property | The rounding allowance `(parts-1) * 4` becomes `(parts-1) + 4`. A change of a few chars on the guard threshold; only the maximal-cut property or an exact-boundary example sees it. |
| src/application/prompting/assembler.rs:346:60: replace * with / in LayerRenderer<'a>::excess_chars | missing-test | property | `(parts-1) / 4` is 0 or 1 instead of about 8, so the guard lets the prompt run over the limit by the rounding of each part. The property "prompt tokens (whole tokens per part) <= input_limit" kills it. |
| src/application/prompting/assembler.rs:380:13: replace + with - in LayerRenderer<'a>::fixed_tokens | missing-test | property | The fixed-token cost of the user parts and the tags feeds `history_space`; the sign change moves the history start. Existing tests assert the start moves in whole entries, not at the exact token boundary. Kill: the maximal-cut property (the cut equals the largest suffix whose rendered cost fits). |
| src/application/prompting/assembler.rs:379:13: replace + with - in LayerRenderer<'a>::fixed_tokens | missing-test | property | Same, on the term before the tags. |
| src/application/prompting/assembler.rs:380:32: replace * with + in LayerRenderer<'a>::fixed_tokens | missing-test | property | `FIXED_USER_PARTS * MESSAGE_OVERHEAD_TOKENS` is 8; with `+` it is 6. A 2-token shift of the history space. Only an exact-boundary example or the property sees it. |
| src/application/prompting/assembler.rs:380:32: replace * with / in LayerRenderer<'a>::fixed_tokens | missing-test | property | With `/` the term is 0: history space is 8 tokens too large. Same property. |
| src/application/prompting/assembler.rs:653:32: replace + with - in LayerRenderer<'a>::layer_tokens | missing-test | example | `layer_tokens` decides which memory entry blocks fit `memory_space`; `-` makes a block count 1 token less. Kill: a memory block whose cost is exactly the space (and one char over); assert the block is kept at the space and dropped one char over. `assembler-story-memory-drops-oldest` does not sit on that edge. |
| src/application/prompting/token_budget.rs:23:5: replace history_reserve_tokens -> usize with 0 | missing-test | example | No test pins the reserve that the history leaves for the Player Input and the Guide (1024 or a part of a small window). With 0 the Player Input moves the history start more often. Kill: `history_space` examples at windows 32768 (reserve 1024) and 4096 (reserve 512); assert the exact space. |
| src/application/prompting/token_budget.rs:23:5: replace history_reserve_tokens -> usize with 1 | missing-test | example | Same example. |
| src/application/prompting/token_budget.rs:23:51: replace / with % in history_reserve_tokens | missing-test | example | `ctx % 8` is 0 for the usual windows, so the reserve is 0; same example (a window that is a multiple of 8 gives 0). Also the "a small window keeps its history" part of the rule is unpinned. |
| src/application/prompting/token_budget.rs:75:61: replace > with >= in TokenBudget::response_tokens | missing-test | example | Boundary: a system layer of exactly `max_context - 256 - 512` tokens must still fit. Kill: that exact size passes, one token more fails. `assembler-context-overflow` uses a clearly too long prompt. |
| src/application/prompting/token_budget.rs:78:63: replace + with * in TokenBudget::response_tokens | missing-test | example | Only the `max` in the `ContextOverflow` error text ("exceeds max N"), which the player reads in the failure line; `*` makes it 0. `error_tests.rs` builds the error by hand; no test reads the number from a real overflow. Kill: assert the error's `max` for a known window. |
| src/application/prompting/token_budget.rs:84:78: replace + with - in TokenBudget::response_tokens | missing-test | example | Third clamp (`max_context - system - min_input - safety`) becomes 512 tokens looser. It matters when the prompt is shorter than the minimum input budget and `max_tokens` is large, such as a small window with a short prompt; tests use large windows or long prompts. Kill: window 4096, short prompt, `max_tokens` 4000; assert the response length. |
| src/application/agents/memory/agent.rs:30:9: replace <impl BeforeNarrationAgent for StoryMemoryWriter>::name -> &str with "" | low-value | – | `name()` is only used in `warn!` lines (`runner.rs`, `job.rs`). |
| src/application/agents/memory/agent.rs:30:9: replace <impl BeforeNarrationAgent for StoryMemoryWriter>::name -> &str with "xyzzy" | low-value | – | Same: log text only. |
| src/application/agents/options/agent.rs:27:9: replace <impl EndOfJobAgent for OptionsGeneratorAgent>::name -> &str with "" | low-value | – | Same: log text only. |
| src/application/agents/options/agent.rs:27:9: replace <impl EndOfJobAgent for OptionsGeneratorAgent>::name -> &str with "xyzzy" | low-value | – | Same: log text only. |
| src/application/agents/quantifier/agent.rs:30:9: replace <impl AfterNarrationAgent for QuantifierAgent>::name -> &str with "" | low-value | – | Same: log text only. |
| src/application/agents/quantifier/agent.rs:30:9: replace <impl AfterNarrationAgent for QuantifierAgent>::name -> &str with "xyzzy" | low-value | – | Same: log text only. |
| src/application/agents/quantifier/prompt.rs:35:12: delete ! in QuantifierPromptBuilder<'a>::build_system_prompt | missing-test | example | Controls the blank-line separator between the preset's own Quantifier text and the `<available_character_ids>` block. The prompt tests only use `contains`; no test checks that the override text and the list are separated, or that a prompt with no override does not start with two newlines. The model sees a glued or padded system prompt. Kill: exact-layout assertion for an override and for none. |
| src/application/prompting/builders/sections.rs:15:37: replace < with <= in sanitize_for_prompt | missing-test | property | With `<=`, text that ends in a lone `{` reads `chars[i+1]` past the end and panics. The `assembler-input-*` tests cover `{{x}}`, unclosed `{{`, empty and single braces, but not a `{` as the last char. A player or author text ending in `{` would crash the call. Kill: proptest over strings from an alphabet of `{`, `}` and letters; assert no panic, and compare with a simple reference scan. |
| src/application/prompting/builders/sections.rs:15:33: replace + with * in sanitize_for_prompt | missing-test | property | `i * 1 < len` is always true in the loop, so the same trailing-`{` panic. Same property. |
| src/application/prompting/builders/sections.rs:34:17: replace < with <= in scan_filtered_block | missing-test | property | An unclosed block whose text ends in `}` (`{{a}`) reads one char past the end and panics. Same property. |
| src/application/prompting/builders/sections.rs:34:13: replace + with * in scan_filtered_block | missing-test | property | `k * 1 < len` always true: the same out-of-range read for `{{a}`. Same property. |
| src/application/prompting/builders/sections.rs:35:39: replace + with * in scan_filtered_block | missing-test | property | `chars[k*1]` makes a single `}` close a block: `{{a}b}}` filters up to the first `}` and leaves `b}}`. No test has a lone `}` inside a block. Same property (reference scan). |
| src/application/prompting/builders/sections.rs:145:28: replace == with != in render_present_relationships | missing-test | example | The lookup of the partner's name by id. `assembler-character-relationships-present` has a related Character present, but it only asserts `contains("Partner")`, and that name also appears in the Character blocks elsewhere in the prompt, so the wrong name in the relationship line passes (the mutant takes the first Character whose id differs). Kill: three Characters, assert the relationship line names the right partner. A player would see the wrong name in the prompt, so the narrator writes about the wrong person. |
| src/application/agents/quantifier/utils/parser.rs:117:5: replace extract_json_from_code_fence -> Option<String> with None | missing-test | example | The "Extracted" shape (`json_object_in`, first `{` to last `}`) reads every fenced answer that has no braces in the prose around it, so `test_parse_json_with_markdown_code_fence` passes without the fence reader. The fence reader differs only when the prose has braces. Kill: `"I weighed {two options}.\n```json\n{\"characters_present\":[\"carla\"]}\n```"` must parse to carla at High confidence. |
| src/application/agents/quantifier/utils/parser.rs:117:5: replace extract_json_from_code_fence -> Option<String> with Some(String::new()) | missing-test | example | Same example (the empty text fails the parse, then the other shape runs). Also changes the refused-answer error text when there is no `{`. |
| src/application/agents/quantifier/utils/parser.rs:117:5: replace extract_json_from_code_fence -> Option<String> with Some("xyzzy".into()) | missing-test | example | Same example. |
| src/application/agents/quantifier/utils/parser.rs:121:35: replace + with * in extract_json_from_code_fence | missing-test | example | `start_idx * 7` is 0 only when the fence opens the answer, the one case tested. With prose before the fence (very common: "Here is the answer:\n```json") the slice start lands elsewhere or past the end, and the slice panics. Kill: the same prose-before-fence example (also add one with prose that has multibyte chars). |

### Per-file summary

- connection_test_service.rs: 1 missing-test (probe response length unchecked).
- errors.rs: 3 low-value (Debug, `source()` with no reader).
- llm_recorder.rs: 3 low-value (Debug, log label).
- autoplay/driver.rs: 4 low-value (cycle log line).
- autoplay/pause.rs: 1 low-value (test pause point).
- games/catalogue.rs: 1 missing-test (reset name collision with sibling Games).
- games/view_query.rs: 1 missing-test (headshots of present Characters).
- generation/gate.rs: 2 low-value (`job_id` getter, log only).
- generation/job_tasks.rs: 4 low-value (test watch plumbing).
- narration/narrator.rs: 1 low-value (Debug), 4 missing-test (clamped response length; previous Input when history keeps none).
- pipeline/job.rs: 1 low-value (span), 1 missing-test (Game on the memory writer call).
- prompting/assembler.rs: 10 missing-test (overflow guard and token-count boundaries; a maximal-cut property kills most), 1 equivalent (`excess_chars >= 0`).
- prompting/token_budget.rs: 6 missing-test (history reserve, overflow boundary, overflow message, third clamp).
- agents/{memory,options,quantifier}/agent.rs: 6 low-value (`name()` in logs).
- agents/quantifier/prompt.rs: 1 missing-test (prompt separator).
- prompting/builders/sections.rs: 6 missing-test (5 `sanitize_for_prompt` edge cases that panic or mis-filter, 1 relationship partner name).
- agents/quantifier/utils/parser.rs: 4 missing-test (fence reader never needed in the tests).

## Sorted survivors: Domain, bootstrap, error and utils (33)

Epistemic status: every class below comes from reading the function, its callers and the tests that run it (known). Where a claim rests on an invariant I did not run, the reason says "inferred".

| mutant | class | test kind | reason |
|---|---|---|---|
| src/error.rs:120:9: replace LlmFailure::stopped_at_limit_suffix -> String with String::new() | missing-test | example | The suffix is in the `Display` of `AnswerTooLong` and in `llm_error_string` (the error text stored on the LLM message and shown to the player when a cut-off answer fails the story memory writer). `error_tests.rs` (`test_llm_error_string_maps_user_facing_messages`) has rows for `TokenBudgetSpent`/`EmptyResponse` but none for `AnswerTooLong`. `memory/agent_tests.rs:344` only `matches!` the variant. Example: `AnswerTooLong{stopped_at_limit:true}` gives `"... size limit (finish_reason: length)"` and `false` gives no suffix. |
| src/error.rs:120:9: replace LlmFailure::stopped_at_limit_suffix -> String with "xyzzy".into() | missing-test | example | Same row. A `false` case asserting the exact text with no suffix kills this one too. |
| src/error.rs:295:13: delete match arm EngineError::Llm(LlmFailure::AnswerTooLong{stopped_at_limit, ..}) in EngineError::llm_error_string | missing-test | example | Without the arm the text falls to `_ => "LLM Error: {self}"`, which reads "LLM Error: LLM answer is longer than its size limit ..." instead of "LLM Error: the answer is longer than its size limit...". No test passes `AnswerTooLong` through `llm_error_string`. Same example row in `error_tests.rs` kills it. |
| src/bootstrap/load.rs:144:54: replace != with == in process_world_dir | missing-test | example | This is the `.json` extension filter of the Character seed loop. Flipped, no Character file is read and every non-json file is parsed as one. `load_tests.rs` only seeds a World with no `characters/<world>` dir (it returns early at `!chars_dir.is_dir()`); `run_branches.rs` runs real `run()` with real data but asserts no Character. Example: a temp data dir with a World and two Character JSON files plus a `notes.txt`; after `seed_game_data`, `list_characters` returns the two. |
| src/bootstrap/load.rs:149:20: delete ! in process_world_dir | missing-test | example | `if !existing_chars.contains(..)`: without the `!` only Characters already in storage are seeded, so a new World gets no cast. The same example kills it, run twice (second run adds no duplicate, a Character file added between runs is seeded). |
| src/bootstrap/logging.rs:26:8: delete ! in init_logging | equivalent | n/a | `if !log_dir.exists() { create_dir_all }`. The flipped check skips the create, but `RollingFileAppender::builder().build(log_dir)` (tracing-appender 0.2.5, `rolling.rs:795`) runs `create_dir_all` on the dir itself. Also `init_logging` installs a global subscriber and is called only from `main.rs`, so no in-process test can reach it. |
| src/bootstrap/run.rs:264:17: replace \|\| with && in process_preset_file | missing-test | example (table) | In `has_content = role \|\| instructions \|\| writing_style \|\| output_format`, `&&` binds tighter, so a stored preset whose only filled field is `writing_style` or `output_format` reads as empty and the seed file overwrites the author's text at boot. `run_tests.rs` has one existing-preset case, with only `role` set (`skips_existing_preset_with_content`). Add one row per field: an existing preset with just that field set keeps it. |
| src/bootstrap/run.rs:263:17: replace \|\| with && in process_preset_file | missing-test | example (table) | Same function: `instructions \|\| writing_style` becomes `instructions && writing_style`, so a preset with only `instructions` or only `writing_style` is overwritten at boot. The same per-field table kills it. |
| src/bootstrap/wiring.rs:204:13: delete field storage from struct JobDeps expression in build_app_graph_for_tests | low-value | n/a | `#[cfg(feature = "testing")]` test-graph builder. Without the field, `..job_deps` supplies the override's own storage. The only caller that passes an override (`TestAppBuilder`) builds it from the same storage `Arc`, so nothing differs. Test-support code. |
| src/utils/cli.rs:92:5: replace list_available_worlds -> crate::error::Result<()> with Ok(()) | low-value | n/a | The function only prints to stdout (`--list-worlds`) and propagates `scan_worlds` errors, which have their own tests. `run_branches.rs` asserts `is_ok()` only. A test would have to capture stdout, or the function would return the lines instead of printing them. |
| src/domain/model/change.rs:104:9: replace <impl std::fmt::Display for ChangeKind>::fmt -> std::fmt::Result with Ok(Default::default()) | low-value | n/a | `Display` of a `ChangeKind` is read only in assertion messages (`{kind}` in the browser stubs, which this run did not cover). The wire token comes from `token()`, tested elsewhere. |
| src/domain/model/history_cut.rs:40:31: replace > with >= in HistoryCut::of | missing-test | property | `while kept_tokens > keep_after_cut`: with `>=` the cut drops one more Message whenever the kept history lands exactly on 75% of the space, so the story memory loses a Message early. `history_cut_tests.rs` has only example sizes that never land on exactly 75%. Property: for random `entry_tokens` and space, after the cut the kept tokens are `<= 75%` of the space and are minimal (adding back the last dropped Message would pass 75%). |
| src/domain/model/memory_entry.rs:31:9: replace MemoryEntries::none -> &'static Self with Box::leak(Box::new(Default::default())) | equivalent | n/a | `Default` of `MemoryEntries` is the empty list, equal to the static `NONE`, so every value-based read is the same. The mutant only leaks a few bytes per call. |
| src/domain/model/message.rs:110:9: replace Message::is_input_or_narration -> bool with true | dead-code | n/a | Nothing in `src/` calls it; the only callers are two `.filter(...)` in `tests/http/actions.rs` (472, 981), where the filter matters only if the story holds a Message of another type, and the story never does. Delete the method (the old retry design in `work/_closed/` is what used it) and the two filters. |
| src/domain/model/prompt_preset.rs:137:9: replace PromptPreset::allows_interactive_fiction -> bool with true | missing-test | example | Feeds the "Interactive Fiction" checkbox of the preset edit form. `tests/http/prompt_presets.rs:1138-1143` renders the form with both modes allowed (both checked), and `prompt_presets_tests.rs` calls the method only on the stored preset. No test renders a Novel-only preset. Example: a preset with `allowed_modes = [Novel]` renders `allowed_mode_if` without `checked`. A player who saves that form would then turn IF on. |
| src/domain/model/settings.rs:217:17: replace \|\| with && in ModePresetRegistry::references | missing-test | example (per slot) | `system \|\| quantifier \|\| impersonate` becomes `system \|\| (quantifier && impersonate)`: a preset that only one of the quantifier or impersonate slots names no longer counts as a mode default, so `delete_preset` allows deleting it and leaves a dangling slot. Both existing refusal tests (`tests/http/prompt_presets.rs:660`, `prompt_presets_tests.rs:~395`) set only `system_prompt_preset_id`. Example per slot: name the preset in one slot, delete, expect the refusal "Preset is a mode default". |
| src/domain/model/trigger.rs:98:49: replace < with <= in Encounters::check_condition | missing-test | property | The `Lt` arm. With `<=`, "met fewer than 3 times" also fires at exactly 3, so a Trigger fires one meeting too many. `trigger_tests.rs` tests only `Eq` at 0; `game_rules_tests.rs` uses `Lt 3` but only with a fixed `times_met` of 1. Property: for operator, threshold and `times_met` in 0..threshold+2, `check_condition` equals the plain comparison. Include the boundary `times_met == threshold`. |
| src/domain/model/world.rs:64:9: replace WorldManifest::default_scenario -> Option<&StartingScenario> with None | dead-code | n/a | No production caller: the code that reads the default scenario (`gate.rs:727`, `opening.rs:16`) uses `WorldCard::default_scenario`. The manifest method is called only by `world_tests.rs:31`, which checks `is_none` on a manifest with no scenarios. Delete it with that assert. |
| src/domain/model/utils/game_rules.rs:116:25: replace != with == in movement | dead-code | n/a | Inferred: the loop sets `currently_meeting = true` for every Character of the result that is present. Each one that Entered gets it from `apply_character_transitions`, and each one already present has it true (the starting state and `Entered` set it, and `Left` clears it only for a Character that is no longer present). The only reader of `currently_meeting` outside tests is the stored state. So the `movement` loop changes nothing for any state the rules can reach. Only a hand-built inconsistent state (present, `currently_meeting == false`) could tell the two apart. Remove the loop, or keep it and add that inconsistent-state example. |
| src/domain/model/utils/game_rules.rs:246:5: replace assert_room_exists -> Result<()> with Ok(()) | missing-test | example | Runs under `diagnostics` (the `testing` feature turns it on, so this run did compile it). `apply` checks the state before the rules run, so a Swipe state whose room is no longer in the map (World edited after the Game began) and no destination should give `Err(Internal "current_room_id ... not found")`. No test builds that state. `tests/http/failure_display.rs:479` uses only a raw string. Example: `apply` with a state in an unknown room, `destination: None`, expects `Err(Internal)`. |
| src/domain/model/utils/game_rules.rs:260:5: replace assert_character_consistency -> Result<()> with Ok(()) | missing-test | example | Same entry check. A previous Swipe state whose `characters_present` names a Character the World no longer has should give `Err(Internal "... not in the characters map")`. Only the post-rules call is made safe by the `filter_map`, so the first call is the one that can fire. No test. |
| src/domain/model/utils/settings_defaults.rs:5:5: replace default_enable_auto_check -> bool with false | missing-test | example | Serde default of `TextCheckSettings.enable_auto_check` and its `Default`. `settings_tests.rs:486` starts from `default()` but sets the flag explicitly before asserting. Without a test, a stored `text_check: {"mode":"Spell"}` (flag absent) turns auto-check off, and the new-install value of the "check before sending" box is wrong. Example: `serde_json::from_str({"mode":"Spell"})` and `TextCheckSettings::default()` both give `enable_auto_check == true` (and `effective_enable_auto_check() == true` for Spell). |
| src/domain/model/utils/settings_defaults.rs:15:5: replace default_active_system_prompt_preset_id -> String with String::new() | missing-test | example | Serde default of `ModePresetBundle.system_prompt_preset_id`. A stored bundle written without the id would select the empty preset and the Narrator would find no preset. No test deserializes a partial bundle. Example: `{"mode":"novel"}` deserializes to `system_default`, `quantifier_default`, `impersonate_default`. One test kills all six id mutants. |
| src/domain/model/utils/settings_defaults.rs:15:5: replace default_active_system_prompt_preset_id -> String with "xyzzy".into() | missing-test | example | Same partial-bundle example. |
| src/domain/model/utils/settings_defaults.rs:19:5: replace default_active_quantifier_prompt_preset_id -> String with String::new() | missing-test | example | Same partial-bundle example (quantifier id). |
| src/domain/model/utils/settings_defaults.rs:19:5: replace default_active_quantifier_prompt_preset_id -> String with "xyzzy".into() | missing-test | example | Same partial-bundle example. |
| src/domain/model/utils/settings_defaults.rs:23:5: replace default_active_impersonate_prompt_preset_id -> String with String::new() | missing-test | example | Same partial-bundle example (impersonate id). |
| src/domain/model/utils/settings_defaults.rs:23:5: replace default_active_impersonate_prompt_preset_id -> String with "xyzzy".into() | missing-test | example | Same partial-bundle example. |
| src/domain/model/utils/settings_defaults.rs:56:5: replace default_narrator_mode -> crate::domain::model::settings::NarratorMode with Default::default() | equivalent | n/a | `NarratorMode` derives `Default` with `#[default] Novel`, the value this function returns. If the derive's default changed, the two would split, but today they are the same value. |
| src/domain/model/utils/world_defaults.rs:11:5: replace default_world_narrator_mode -> NarratorMode with Default::default() | equivalent | n/a | Same: `NarratorMode::default()` is `Novel`. |
| src/domain/model/utils/world_defaults.rs:15:5: replace default_world_narrative_perspective -> NarrativePerspective with Default::default() | equivalent | n/a | `NarrativePerspective` derives `Default` with `#[default] Third`, the value the function returns. |
| src/domain/model/utils/world_defaults.rs:19:5: replace default_world_narrative_tense -> NarrativeTense with Default::default() | equivalent | n/a | `NarrativeTense` derives `Default` with `#[default] Past`, the value the function returns. |
| src/domain/model/utils/world_defaults.rs:23:5: replace default_options_always_on -> bool with true | missing-test | example | Serde default of `options_always_on` in `world.json`. `world_tests.rs::test_world_manifest_defaults` parses a minimal manifest but asserts only `map_file`. With `true`, every World that omits the key would show Options after every Narration. Example: assert the minimal manifest has `options_always_on == false` (and, as a guard, Novel / Third / Past). |

### Per-file summary

- src/error.rs: 3 mutants, all missing-test. One `error_tests.rs` row for `AnswerTooLong` (both flag values, through `Display` and `llm_error_string`) kills all three.
- src/bootstrap/load.rs: 2 missing-test. No test seeds a Character file.
- src/bootstrap/logging.rs: 1 equivalent.
- src/bootstrap/run.rs: 2 missing-test. A per-field table of "existing preset with only this field set is kept".
- src/bootstrap/wiring.rs: 1 low-value (test graph).
- src/utils/cli.rs: 1 low-value (stdout print).
- src/domain/model/change.rs: 1 low-value (Display).
- src/domain/model/history_cut.rs: 1 missing-test (property on the 75% rule).
- src/domain/model/memory_entry.rs: 1 equivalent.
- src/domain/model/message.rs: 1 dead-code (`is_input_or_narration`).
- src/domain/model/prompt_preset.rs: 1 missing-test.
- src/domain/model/settings.rs: 1 missing-test (quantifier and impersonate slots unprotected).
- src/domain/model/trigger.rs: 1 missing-test (`Lt` boundary).
- src/domain/model/world.rs: 1 dead-code (`WorldManifest::default_scenario`).
- src/domain/model/utils/game_rules.rs: 3 mutants: 2 missing-test (diagnostics checks), 1 dead-code (movement meeting loop, inferred).
- src/domain/model/utils/settings_defaults.rs: 8 mutants: 7 missing-test, 1 equivalent.
- src/domain/model/utils/world_defaults.rs: 4 mutants: 1 missing-test, 3 equivalent.

### Counts

- missing-test: 21 (example 17, property 2, example table 2; the property pair is history_cut and trigger)
- equivalent: 6
- dead-code: 3
- low-value: 3
- total: 33
