# Nuance sites of the whole repository (audit 2)

Source: `snapshot-2/` at git HEAD dad238e1. All paths are relative to the snapshot.
The candidates are in `candidates/`. The pilot sites `S01` to `S23` are in `sites.md`.

## How to read a site

- **Task**: the work in which an agent meets the choice.
- **Readings**: the ways the repository shows. Each is defensible from what the agent can see.
- **Rule**: what chooses between the readings today, if anything.
- **Wrong choice**: what happens when the agent takes a reading that you did not intend.
- **Evidence**: lines with the mark E in square brackets, then `path:line | token | note`. A script checks that the
  token is on that line of the snapshot, or within two lines of it.
- **Options**: possible dispositions. They are candidates, not recommendations.
- **Intended reading**: empty. Only you can fill it.

Status words: a count or a quote that the script checks is **known**. A statement about
what an agent will do is **inferred**. No reading was tested with a repeat probe.

## Priority

- **High**: an agent meets the choice in common work, a wrong choice passes every check,
  and the result changes behaviour or stored data, or a written rule says the opposite.
- **Medium**: one of the three is missing. The choice is common but the result is only
  inconsistent code, or the result is serious but the task is rare.
- **Low**: the task is rare and the result is cosmetic, or a rule already chooses and
  only prose holds it in a small area.

Inside one priority, the order is my judgement of the cost of a wrong choice.

# High priority

## N01. A value that is absent or does not parse: use a default, or refuse

- **Priority**: high. Every new form field, stored enum and data file field meets it. A wrong choice is silent and changes what the user gets.
- **Task**: read a request value, a stored value or a seed value that can be absent or invalid.
- **Readings**:
  1. Replace it with a default and continue (`parse_or_default`, `unwrap_or_default`, a `_ =>` arm).
  2. Refuse the request with `400`.
  3. Refuse with `409`.
  4. Let the axum extractor answer `415` or `422`.
  5. For a stored value: return a labelled error, or an unlabelled serde error.
  6. For an absent checkbox: "not offered", "keep the stored value", or `false`.
- **Rule**: none chooses. `CODING_STANDARDS.md:9` requires that a form struct accepts a partial body, which makes reading 1 and 6 possible for every field.
- **Wrong choice**: silent. The same value, the narrator mode, is defaulted in the World handler and refused in the Games handler.
- **Evidence**:
  - [E] src/adapters/driving/http/worlds/handlers/worlds.rs:201 | NarratorMode::parse_or_default | default in the World update
  - [E] src/adapters/driving/http/games/handlers/games.rs:203 | NarratorMode::from_str | refused in the Game update
  - [E] src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:278 | parse_or_default | an absent mode becomes Novel
  - [E] src/adapters/driving/http/settings/handlers/settings.rs:190 | _ => TextCheckMode::Disabled | default by a match arm
  - [E] src/adapters/driving/http/utils/handler_helpers.rs:24 | invalid_answer | refuse with 400
  - [E] src/adapters/driving/http/autoplay/handlers/autoplay.rs:26 | Budget::parse | refuse through `NotAccepted`
  - [E] src/adapters/driven/storage/models/game.rs:63 | parse_or_default | a stored value that does not parse becomes a default, with no error
  - [E] src/adapters/driven/storage/models/character.rs:51 | Failed to deserialize | a stored value that does not parse is a labelled error
  - [E] CODING_STANDARDS.md:9 | legacy poster | the rule that asks for partial bodies
  - Counts: `parse_or_default` appears 16 times in production code, definitions included. `#[serde(default)]` has 12 uses in the HTTP area and 69 in `src/application` and `src/domain`.
- **Merges**: pilot S06 and S12. HTTP jobs 3 and 4, application job 12a, storage job 9.
- **Options**: (a) one rule, "refuse at the request boundary, never default", with a guardrail that bans `parse_or_default` outside storage reads. (b) Make the type do it: a typed form field, so serde refuses. (c) Delete `parse_or_default` and let stored values fail loudly.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N02. Old stored data: keep it readable, migrate it, or wipe it

- **Priority**: high. The written rule says the opposite of the largest body of code. Every change of a stored form meets it. A wrong choice loses user data or adds dead code.
- **Task**: change a column, a stored JSON key or a stored name.
- **Readings**:
  1. No backward compatibility: change the form and wipe the old rows.
  2. Add a migration step that backfills the old rows.
  3. Add a column with a default and no backfill.
  4. Keep the old name with a serde `rename` or `alias`, or with a read-side guard.
  5. Keep the old columns and read both.
- **Rule**: `CODING_STANDARDS.md:5` says reading 1. No doc states a migration policy.
- **Wrong choice**: silent. Reading 1 deletes saved Games. Readings 4 and 5 leave names that the glossary says to avoid, and code that nothing removes.
- **Evidence**:
  - [E] CODING_STANDARDS.md:5 | Do not preserve backward compatibility | the rule
  - [E] src/adapters/driven/storage/utils/plumbing.rs:17 | LATEST_VERSION | 25 migration steps, v9 to v34
  - [E] src/adapters/driven/storage/utils/plumbing.rs:667 | DELETE FROM game_docks | step v28 wipes the saved Games
  - [E] src/domain/model/state/swipe_state.rs:21 | npc_encounter_log | an old stored key kept by a serde rename
  - [E] src/domain/model/scenario.rs:18 | alias = "npcs" | an old key of World files, still read
  - [E] src/adapters/driven/storage/presets.rs:67 | so a legacy | a scan in place of a `UNIQUE` constraint, so old duplicates still open
  - [E] src/domain/model/settings.rs:319 | legacy row | a read rule that repairs an old inconsistent row
  - [E] src/domain/model/llm_message.rs:25 | raw_request_json | old rows hold two prompt columns that no code writes now
  - Counts by step kind: 11 steps backfill, 6 add a column with a default, 4 drop a column, 2 wipe data, 2 create tables.
- **Merges**: pilot S05. Prose R01 and R22. Migration findings 5, 6 and 7. Storage job 5.
- **Options**: (a) State the real policy in one sentence, for example "the database of a developer is disposable, a migration only wipes", then delete the backfill steps and the aliases. (b) State the opposite, "stored Games survive", and replace the rule in `CODING_STANDARDS.md`. (c) Add a guardrail on serde `alias` and `rename` to old names.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N03. A refusal or an error: which type, which conversion, which helper

- **Priority**: high. Every new service method and handler branch meets it. The compiler accepts every form.
- **Task**: return a failure from a service, pass it across a layer, and answer it in a handler.
- **Readings**:
  1. The service returns `ApplicationError::validation(..)`.
  2. The service returns `EngineError::Validation(..)`.
  3. A typed not-found variant, `NotAccepted`, `PlanError`, a domain error enum, or `Result<_, String>`.
  4. Six ways to convert between the two error types.
  5. Seven helpers to answer a failed request in a handler.
- **Rule**: partial. A guardrail refuses `Html<String>` as the return type of a `post` handler. Nothing chooses the type, the conversion or the helper.
- **Wrong choice**: mostly silent, and smaller than it looks. `answer_for_error` gives `400` for both `ApplicationError::Validation` and `Engine(EngineError::Validation)`, so the two conversions give the same answer for a validation. They differ for other variants.
- **Evidence**:
  - [E] src/application/errors.rs:25 | from_engine_error | keeps a validation as a validation
  - [E] src/application/errors.rs:34 | into_engine_error | the way back, used by the HTTP layer and bootstrap
  - [E] src/adapters/driving/http/utils/error.rs:80 | answer_for_error | the one status mapping
  - [E] src/adapters/driving/http/games/handlers/games.rs:102 | answer_for_error | helper form A, 33 uses
  - [E] src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:97 | invalid_answer | helper form B, 6 uses
  - [E] src/adapters/driving/http/games/handlers/games.rs:101 | not_found_answer | helper form C, 5 uses
  - [E] src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:62 | failed_answer | helper form D, 6 uses
  - [E] src/adapters/driving/http/games/handlers/games.rs:129 | create_game | form G: the handler returns `Result` and `?` converts, 2 uses
  - Counts: `ApplicationError::validation` 20 uses and `EngineError::Validation` 8 in `src/application` and `src/domain`. `map_err(Into::into)` 12, `from_engine_error` 4, `into_engine_error` 14.
- **Merges**: pilot S16. Application jobs 1, 2 and 12b. HTTP job 7.
- **Options**: (a) One error type per layer, with `From` as the only conversion, and delete `into_engine_error`. (b) Make every handler return `Result<Response, ApplicationError>` and delete the helpers. (c) Keep the helpers and add a guardrail table: which helper for which status.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N04. A new `.expect()`: how to switch off the panic rule

- **Priority**: high. It is the largest single source of comments in `src/`. Every fixture and every infallible call meets it.
- **Task**: write an `.expect()` or `.unwrap()` in a file under `src/`.
- **Readings**:
  1. An item-level `#[allow(clippy::expect_used)]`.
  2. A file-level `#![allow(..)]`.
  3. A line comment `// arch-lint: allow(no-unwrap-expect) reason="..."` above each call.
  4. Readings 1 and 3 together.
  5. Nothing, when the file name makes arch-lint treat the file as a test.
- **Rule**: none in a rule doc. The tools decide by file name and by item kind: arch-lint reads the clippy attribute only on a `fn` or a `mod`.
- **Wrong choice**: the build fails when the suppression is missing, so an agent adds forms until the build passes. The result is a new mix.
- **Evidence**:
  - [E] src/application/prompting/sanitize.rs:7 | allow(clippy::expect_used) | reading 1 alone
  - [E] src/adapters/driven/storage/core.rs:132 | allow(clippy::expect_used) | reading 4: the attribute and the line comment
  - [E] src/test_support/scripted_model.rs:174 | arch-lint: allow(no-unwrap-expect) | 18 line comments in this file
  - [E] arch-lint.toml:29 | allow_in_tests | the tool's own switch for tests, which `src/test_support/` does not get
  - Counts: 31 `arch-lint: allow` comments in 4 files. 18 clippy `allow` attributes for the panic lints in 11 files.
- **Merges**: pilot S01 and part of S22. Migration finding 9. Scripts job 11, forms A, B, C and G.
- **Options**: (a) Move `src/test_support/` to a place that both tools treat as test code, which removes about 45 suppressions. (b) One form only, enforced by a guardrail. (c) Return `Result` from fixtures and remove the calls.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N05. A new preset type, Role or Agent: the lists that the compiler does not check

- **Priority**: high. The task is rare, but a wrong result is silent and reaches the user: the new type is missing from a picker, a seed loop or a recorder.
- **Task**: add a fifth `PresetType` variant, a new Role, or a new Agent.
- **Readings**:
  1. An exhaustive `match`. The build fails until the new variant has an arm.
  2. A `match` with `_ =>`. The new variant takes the default.
  3. A hand-written list of the four variants. The new variant is left out.
  4. A configured Agent in `AgentRunner`, built from `AgentConfig`.
  5. An Agent that the composition root builds by hand.
- **Rule**: none. Guardrail rule 13 limits who calls an Agent hook. It does not say how an Agent is added.
- **Wrong choice**: silent for readings 2, 3 and 5. Also, a failure to build the `AgentRunner` is swallowed, so the server runs with no Agents.
- **Evidence**:
  - [E] src/domain/model/prompt_preset.rs:26 | PresetType::System => | reading 1
  - [E] src/application/narration/narrator.rs:82 | _ => &self.recorder | reading 2
  - [E] src/adapters/driving/http/games/handlers/games.rs:276 | PresetType::System | reading 3: the picker list
  - [E] src/bootstrap/wiring.rs:154 | unwrap_or_default | the `AgentRunner` build error is dropped
  - [E] src/domain/model/prompt_preset.rs:37 | PresetType::Options | a special case for one variant
  - Counts: 8 exhaustive matches, 1 wildcard, 6 hand-written lists (picker, seed loop, `slots()`, recorders, preset handler, connection slot table). The Python scripts read the same four fields by hand.
- **Merges**: application jobs 6 and 7. Pilot S08 for the connection slot table.
- **Options**: (a) One `PresetType::ALL` constant, and derive every list from it. (b) A guardrail that bans `_ =>` on these enums. (c) Make the story memory writer a configured Agent like the other two.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N06. A seed at boot: what happens when the record exists, and when the file is malformed

- **Priority**: high. `ENVIRONMENT.md` states one policy and the code has several. A wrong choice overwrites what the user edited, or hides a broken data file.
- **Task**: add a kind of seeded record, or change a seed.
- **Readings** for "the record exists":
  1. Skip it (`INSERT OR IGNORE`): settings, Characters, personas.
  2. Overwrite it (upsert): the SQL of Worlds and presets.
  3. A Rust check before the write that skips, which hides the upsert.
- **Readings** for "the file is malformed": warn and skip (World, Character), return an error that the caller turns into a warning (persona, preset), or stop the boot (settings).
- **Rule**: `ENVIRONMENT.md:99` says a data file is copied only when its record is missing. An explanation doc describes the failure policy. No test or lint holds either.
- **Wrong choice**: silent. `Storage::write_preset` overwrites `allowed_modes`, and only a guard in the boot code copies the stored value back first.
- **Evidence**:
  - [E] ENVIRONMENT.md:99 | only when its record is missing | the stated policy
  - [E] src/adapters/driven/storage/worlds.rs:217 | ON CONFLICT(key) DO UPDATE | overwrite
  - [E] src/adapters/driven/storage/characters.rs:63 | INSERT OR IGNORE | skip
  - [E] src/adapters/driven/storage/presets.rs:129 | ON CONFLICT(id) DO UPDATE | overwrite
  - [E] src/adapters/driven/storage/settings.rs:65 | OnlyIfAbsent | skip
  - [E] src/bootstrap/load.rs:115 | get_world | the Rust check that skips an existing World
  - [E] src/bootstrap/run.rs:64 | seed_settings | the only seed error that stops the boot
- **Merges**: pilot S09. Prose R05. Storage jobs 6 and 11B.
- **Options**: (a) One seed function with one policy, used by every kind. (b) Make the storage write say its policy in its name (`insert_if_absent`, `replace`). (c) Fail the boot on every malformed data file.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N07. A new unit test: the legacy file next to the code accepts it

- **Priority**: high. Every code change with a unit test meets it. The intended way is written, but the old way passes every check.
- **Task**: add a unit test for changed code.
- **Readings**:
  1. Add it to the existing `_tests.rs` file of the module, which is on the legacy list.
  2. Add it to a seam-contract file with a `CASE` tag.
  3. Add a tier-1 HTTP test with a `SCENARIO` tag.
- **Rule**: `tests/STRATEGY.md` says the legacy list only shrinks, and a guardrail fails a new file that is on no list. The list holds file names, not test counts.
- **Wrong choice**: silent for reading 1. The legacy files hold about 800 tests in 74 files (the count of the search agent, not checked again), so reading 1 is the local precedent in most modules.
- **Evidence**:
  - [E] tests/infrastructure/guardrails/unit_test_allowlist.rs:7 | LEGACY_UNIT_TEST_FILES | 74 entries
  - [E] tests/infrastructure/guardrails/unit_test_allowlist.rs:87 | SEAM_CONTRACT_FILES | 7 entries
  - [E] tests/STRATEGY.md:65 | older than this rule | the list only shrinks
  - [E] scripts/validate_feature_spec.py:84 | REQUIRES_MIGRATION_TEST_COUNT | the HTTP quarantine is pinned by count, so the same gap does not exist there
- **Merges**: tests job 1. Migration findings 1 and 2.
- **Options**: (a) Pin the test count of each legacy file, as the HTTP quarantine does. (b) Accept reading 1 and say so in the doc.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N08. The fake model of a test

- **Priority**: high. Every test that needs a model answer meets it. The lenient fake hides an unscripted call.
- **Task**: write a test that needs a model answer.
- **Readings**: `ScriptedModel` (strict), `MockBackend` (lenient), a hand-written `LlmProvider`, `ChatCompletionsMock`, a mock connection over HTTP, or the real provider.
- **Rule**: prose only. `tests/STRATEGY.md:15` gives unit tests "`ScriptedModel`, or `MockBackend` in legacy files", and tier 1 `ScriptedModel`. No guardrail names either fake.
- **Wrong choice**: silent. `MockBackend` answers a call that the test did not script.
- **Evidence**:
  - [E] tests/STRATEGY.md:15 | MockBackend | the rule for unit tests
  - [E] src/test_support/scripted_model.rs:8 | MockBackend | the strict fake states why the lenient one stays
  - [E] tests/http/settings.rs:10 | MockBackend | a tier-1 file that uses `MockBackend`, against the rule
  - Counts: `ScriptedModel` 337 places in 32 files. `MockBackend` 34 places in 10 files outside its own module, 5 of them in 2 tier-1 files.
- **Merges**: pilot S17. Prose R06. Tests job 2. Migration finding 3.
- **Options**: (a) A guardrail: `MockBackend` only in the files of the legacy list and in the browser tier. (b) Make `MockBackend` strict by default.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N09. New HTML: a template, a `format!` string, and how to escape

- **Priority**: high. Every UI change meets it. A wrong escaping choice is a security defect, and nothing checks it.
- **Task**: add a fragment, a form field or a select.
- **Readings**:
  1. An Askama template, which escapes by default.
  2. A `format!` builder with `html_escape` calls by hand.
  3. `SafeHtml::new`, which switches the escaping off.
  4. For a select: the shared `select_options_html`, or `<option>` markup in the template.
  5. For the place: a `templates` module, a `builders` module, or a `utils` module.
- **Rule**: none chooses. A guardrail limits only the return type of a `post` handler. The comment of the shared select helper admits that the game templates do not use it.
- **Wrong choice**: silent. A `format!` site with no `html_escape` compiles and passes.
- **Evidence**:
  - [E] src/adapters/driving/http/templates.rs:15 | source = | reading 1, 24 templates in 7 files
  - [E] src/adapters/driving/http/layout/handlers/action_controls.rs:38 | format!( | reading 2
  - [E] src/adapters/driving/http/utils/response.rs:33 | html_escape | the hand escape, 13 call sites
  - [E] src/adapters/driving/http/utils/template_helpers.rs:10 | share one escaping and markup path | the helper's own comment
  - [E] src/adapters/driving/http/games/templates/games.rs:223 | <option value= | raw option markup, 15 sites against 6 uses of the helper
  - [E] src/adapters/driving/http/builders/presets.rs:154 | preset-card | a template in a builder module
- **Merges**: pilot S07. HTTP jobs 5, 13 and 14.
- **Options**: (a) Templates only, with a guardrail that bans `<` in a `format!` string under `http/`. (b) A typed HTML builder, so a raw string does not compile as HTML.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N11. A handler for the active Game: which route group, and how to get the Game

- **Priority**: high. A route outside the group skips the stale-Game check with no failing test for the new route.
- **Task**: add an endpoint that acts on the active Game.
- **Readings**:
  1. Register it in `game_bound_routes`, behind `refuse_stale_game`.
  2. Register it in `build_router` with the other 39 routes.
  3. Get the Game with `CurrentGame`, with `Option<CurrentGame>`, or with `active_game_id()`.
- **Rule**: a doc comment above the group. No guardrail names the group or the layer.
- **Wrong choice**: silent. A handler with `Option<CurrentGame>` can answer `2xx` with no Game.
- **Evidence**:
  - [E] src/adapters/driving/http/builders/router.rs:28 | fn game_bound_routes | 11 routes
  - [E] src/adapters/driving/http/builders/router.rs:67 | merge(game_bound_routes | the other group
  - [E] src/adapters/driving/http/chat_window/handlers/chat_window.rs:25 | CurrentGame(game_id) | 12 uses
  - [E] src/adapters/driving/http/layout/handlers/endpoints.rs:39 | Option<CurrentGame> | 1 use
  - [E] src/adapters/driving/http/screen/handlers/screen.rs:73 | active_game_id() | read from the catalogue
- **Merges**: pilot S03. HTTP jobs 1 and 2.
- **Options**: (a) Make the check part of the `CurrentGame` extractor, so the group is not needed. (b) A guardrail: a handler that takes `CurrentGame` must be in the group.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N12. A storage write: inside the transaction unit, or a single statement

- **Priority**: high. Every new write meets it. A multi-row write outside a transaction can land in part.
- **Task**: add a write to storage.
- **Readings**:
  1. A `TxWrite` inside `Storage::transaction`, opened by the gate.
  2. A single statement through `with_backend_mut` (41 uses).
  3. `unchecked_transaction()` called inside a storage method.
- **Rule**: partial. Guardrail rule 3 limits who may create a `TxToken`. An explanation doc says a write of more than one row uses the transaction. Nothing checks it.
- **Wrong choice**: silent. The `games` table is written both ways. The change counters and the injected test failures go through the write guard only for reading 1.
- **Evidence**:
  - [E] src/adapters/driven/storage/transaction.rs:369 | pub fn transaction | reading 1
  - [E] src/adapters/driven/storage/games.rs:92 | UPDATE games | reading 2 on the same table
  - [E] src/adapters/driven/storage/worlds.rs:177 | unchecked_transaction | reading 3
  - [E] src/adapters/driven/storage/llm_messages.rs:15 | with_backend_mut | an insert and a prune in one closure, with no transaction
- **Merges**: storage job 7. Pilot S23 (code that runs under the backend lock).
- **Options**: (a) State which records belong to the transaction unit, and enforce it by type: those tables have no `with_backend_mut` writer. (b) Route every write through the write guard.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N13. A model call: recorded or not, retried or not, and what a bad answer becomes

- **Priority**: high. A new Agent copies one of these forms. The forms differ in what the user sees and in what the dashboard reports as health.
- **Task**: add a model call or an Agent.
- **Readings**:
  1. Call through `LlmCallRecorder::complete`, through `complete_checked`, or call the provider directly.
  2. Retry in a loop and return a default reading when every attempt fails (Quantifier).
  3. Retry in a loop and return the last error (Options).
  4. No retry (narrator, story memory, connection test).
  5. Record a refused answer as a failed call (story memory), or as a success (narrator).
- **Rule**: a comment in the connection test states why its call is not recorded. Nothing else.
- **Wrong choice**: silent. A copied reading 2 swallows an error. A direct provider call does not move role health.
- **Evidence**:
  - [E] src/application/llm_recorder.rs:71 | provider | the recorded path
  - [E] src/application/connection_test_service.rs:69 | complete( | the direct call
  - [E] src/application/agents/quantifier/utils/orchestration.rs:94 | max_attempts | the loop with a local number
  - [E] src/application/agents/options/utils/orchestration.rs:18 | MAX_OPTIONS_ATTEMPTS | the loop with a constant
  - [E] src/application/narration/narrator.rs:139 | complete | one call, no retry
  - [E] src/application/agents/memory/agent.rs:71 | complete_checked | the check before the save
- **Merges**: pilot S04 and S15. Application jobs 3, 4 and 5.
- **Options**: (a) One call helper that owns the retry count and the failure policy, with the policy as an argument. (b) Make the provider reachable only through the recorder, with a named exception type for the connection test.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N14. "If the new pattern is an improvement": the rule that lets two forms exist

- **Priority**: high. It is a cause of the other sites. It asks the agent to judge its own work, and to do a change of unknown size.
- **Task**: finish any implementation with an after-plan skill, or build a feature that has no natural place.
- **Readings**:
  1. Match the existing pattern, also when it is worse.
  2. Use a better pattern and update all the older code.
  3. Use a better pattern and update some of the older code.
  4. Stop and recommend a refactor (`AGENTS.md`).
- **Rule**: the two texts below. They do not agree on when to stop, and "improvement", "cleanly", "naturally" and "easy way" have no test.
- **Wrong choice**: silent. Reading 3 is the result when the update is larger than the task. It adds one more form to a site.
- **Evidence**:
  - [E] AGENTS.md:345 | If you cannot find an easy way to build it naturally | stop and recommend
  - [E] .agents/skills/chronicler-after-plan-workflow/SKILL.md:23 | if the new pattern is an improvement | update the older code
- **Merges**: prose R10, R16 and R19d.
- **Options**: (a) Delete the "improvement" clause: new code matches the existing pattern, and a better pattern is a separate task. (b) Keep it, and require the update to be complete in the same change, checked by a count.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

## N15. A commit: wait for approval, or commit as the skill says

- **Priority**: high. The two texts say opposite things about an action that cannot be taken back easily.
- **Task**: finish a slice with `simple-after-plan`.
- **Readings**:
  1. Do not commit without approval (`AGENTS.md`).
  2. Commit after the gate passes (the skill).
  3. The user started the skill, so that is the approval.
- **Rule**: the two texts. One other skill, `correct`, names the conflict and settles it for itself.
- **Wrong choice**: a commit that the user did not expect, or a stop that the user did not expect.
- **Evidence**:
  - [E] AGENTS.md:406 | Don't commit without explicit approval | the rule
  - [E] .agents/skills/simple-after-plan/SKILL.md:23 | Then commit | the skill
  - [E] .agents/skills/correct/SKILL.md:26 | where commits need approval | the skill that settles it
- **Merges**: prose R09.
- **Options**: (a) Change the skill line to "then ask to commit". (b) Say in `AGENTS.md` that a skill step which says "commit" is the approval.
- **Second reader**: MANY. The reader found two or more ways and no enforced rule.
- **Intended reading**:

# Medium priority

## N10. A new column: the list, the read and the bind are kept equal by hand

- **Priority**: medium. The second reader found one way to add a column and no choice of form. A wrong position is caught by a test when a test reads the column. It is silent only for a column that no test reads.
- **Task**: add or reorder a stored column.
- **Readings**:
  1. One shared column constant, with the SQL built from it (`WORLD_COLUMNS`).
  2. A shared constant with a count kept by hand (`ENTRY_COLUMNS`).
  3. The column list repeated in each SQL string (five storage files).
  4. Read by column name, or by position.
  5. Bind with `?`, with `?N`, with generated placeholders, or with an array.
- **Rule**: none.
- **Wrong choice**: silent when two neighbour columns have the same type.
- **Evidence**:
  - [E] src/adapters/driven/storage/worlds.rs:399 | WORLD_COLUMNS | reading 1
  - [E] src/adapters/driven/storage/stories.rs:21 | keep it equal | reading 2, the comment that holds the count
  - [E] src/adapters/driven/storage/games.rs:16 | SELECT | reading 3: the same list three times in this file
  - [E] src/adapters/driven/storage/models/world.rs:40 | row.get::<_, i64>("options_always_on") | read by name, 13 reads, all in this file
  - [E] src/adapters/driven/storage/models/game.rs:49 | row.get(17) | read by position, 103 reads in the model files
- **Merges**: pilot S08. Storage jobs 1, 2 and 3.
- **Options**: (a) Read by name everywhere, with a guardrail that bans `row.get(<number>)`. (b) One macro or helper that builds the list, the read and the bind from one definition.
- **Second reader**: ONE. The reader listed nine places that change and said that nothing static keeps the SQL lists and the `row.get(N)` indexes equal.
- **Intended reading**:

## N16. A name that Rust, the page shell, the scripts and the stylesheet share

- **Priority**: medium. The second reader found that the browser tests fail for a missed place in the shell, the scripts and the server render. A missed place is silent only in the stylesheet and the docs.
- **Task**: add or rename an element id, a class, a `data-` attribute or a header name.
- **Readings**:
  1. A Rust constant on the server, and the literal typed again in JavaScript.
  2. The bare literal in every place.
  3. A `data-` attribute as the contract.
- **Rule**: partial. A reference doc states the contract of the dialog only.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] src/adapters/driving/http/utils/request_layers.rs:14 | REQUEST_GAME_HEADER | reading 1
  - [E] assets/dashboard-screen.js:6 | X-Chronicler-Game | the same header as a literal
  - [E] assets/index.html:219 | edit-dialog-body | reading 2, 16 uses in 9 files
  - [E] src/adapters/driving/http/layout/handlers/endpoints.rs:72 | data-status | reading 3
  - Counts: `command-form` has 23 uses in 6 files: 2 in Rust, 1 in the shell, 9 in three scripts, 11 in the stylesheet.
- **Merges**: HTTP job 8.
- **Options**: (a) One generated file of names that Rust and the scripts both read. (b) A guardrail test that every id a script selects exists in a template.
- **Second reader**: ONE. The reader counted 49 more uses in the browser tests, which I had not counted. They are the check that I said did not exist.
- **Intended reading**:

## N17. A comment: delete it, or keep it because the code would surprise

- **Priority**: medium. The second reader read the two sentences as one rule: rename first, comment only for a hidden constraint. So the text is not ambiguous. The finding that stays is the pilot's: the keep test does not separate our own code from code that we cannot change.
- **Task**: write or review a comment.
- **Readings**:
  1. Rename or reshape the code and write no comment.
  2. Keep a comment that explains a hidden constraint.
- **Rule**: `CODING_STANDARDS.md:18` has both sentences. The `chronicler-comment-fixer` skill has the same keep test. Neither separates our own code from code that we cannot change.
- **Wrong choice**: silent. The pilot found that 158 of 202 comment blocks are about our own code or a suppression.
- **Evidence**:
  - [E] CODING_STANDARDS.md:18 | rename the symbols rather than comment | reading 1
  - [E] CODING_STANDARDS.md:18 | a hidden constraint | reading 2
- **Merges**: prose R13, R19b and R30. The pilot's main result.
- **Options**: (a) Change the keep test: a comment stays only when it is about something the repository cannot change. (b) Leave the test, and treat each kept comment as a marker for a later change.
- **Second reader**: ONE. The reader found one small difference: the comment-fixer skill deletes a comment that a change across files could carry, and `CODING_STANDARDS.md` does not cover that case.
- **Intended reading**:

## N18. "Not set": `Option`, an empty string, `NULL`, or the id `0`

- **Priority**: medium. Every new optional field meets it. A wrong choice is silent, but most code already handles both forms at each place.
- **Task**: add a field that can have no value.
- **Readings**: `Option<String>`, an empty `String`, a required field next to an optional field of the same kind, the id `0` for "not saved yet", a blank-string filter at read time, `NULL` in the column, or `''` in the column.
- **Rule**: none.
- **Wrong choice**: silent. A check for `None` misses an empty string, and the reverse.
- **Evidence**:
  - [E] src/domain/model/llm_message.rs:20 | Option<String> | the optional form
  - [E] src/domain/model/llm_message.rs:17 | pub system_prompt: String | the empty-string form
  - [E] src/domain/model/settings.rs:460 | narration_connection_id: String | a required id next to optional ids of the same kind
  - [E] src/application/llm_recorder.rs:115 | id: 0 | the id `0` as "not saved"
  - [E] src/domain/model/settings.rs:404 | non_blank | a blank string treated as absent at read time
  - [E] src/adapters/driven/llm/providers/chat_completions.rs:40 | is_empty | an empty connection id means no connection
- **Merges**: application job 9. Storage job 11A. Prose R25.
- **Options**: (a) `Option` in the domain and `NULL` in storage, with a guardrail that bans `is_empty()` as an absence check on these fields. (b) A newtype for "id not yet saved".
- **Intended reading**:

## N19. An id between steps: `GameId`, or a raw number

- **Priority**: medium. A doc states the rule and about 9 places break it. A wrong choice compiles, and can mix a Game id with a Message id.
- **Task**: add a function that takes an id.
- **Readings**: the `GameId` newtype, a raw `u64` Game id, a raw `u64` or `i64` Message id, a `String` key.
- **Rule**: `docs/diataxis/reference/storage.md` says Game-scoped calls take a `GameId`. Guardrail row 7 bans passing a loaded record. Nothing bans a raw number.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] docs/diataxis/reference/storage.md:19 | GameId | the rule
  - [E] src/application/games/view_query.rs:159 | game_id: GameId | the newtype
  - [E] src/application/games/catalogue.rs:68 | id: u64 | a raw Game id
  - [E] src/application/games/view_query.rs:245 | id: i64 | a raw record id with another width
  - [E] src/application/generation/gate.rs:533 | message: u64 | a newtype and a raw id in one signature
- **Merges**: application job 8. Prose R25.
- **Options**: (a) A newtype for each id, and a guardrail that bans `id: u64` in a `pub fn`. (b) Accept raw Message ids, and state it.
- **Intended reading**:

## N20. A written test rule that the check does not hold as written

- **Priority**: medium. An agent that reads the doc and an agent that reads the check get different rules.
- **Task**: write a test with a sleep, add a storage test, or read state in a tier-1 test.
- **Readings**:
  1. The doc: never a fixed sleep. The check: a sleep with a comment above it passes.
  2. The doc: a seam test carries a `CASE` tag. The check: only in a file that already has one tag.
  3. The doc: tier 1 reads state through a read seam. No check. Tier-1 files hold 29 lines that name `Storage`.
  4. Eleven rules are marked "review-only".
- **Rule**: the texts and the checks below.
- **Wrong choice**: silent. Three storage test files with 73 tests carry no tag and pass.
- **Evidence**:
  - [E] docs/diataxis/reference/coding_standards/integration_test_standards.md:40 | a fixed `sleep` | the doc
  - [E] tests/infrastructure/guardrails/test_hygiene.rs:35 | has no `//` comment on the line above | the check
  - [E] tests/STRATEGY.md:93 | read seam | the tier-1 read rule
  - [E] tests/STRATEGY.md:5 | review-only | the definition of the mark
  - [E] tests/storage/preset_storage.rs:608 | create_test_storage | a storage test file with 38 tests and no `CASE` tag
- **Merges**: tests jobs 7 and 9. Prose R07.
- **Options**: (a) Make each doc sentence say what the check does. (b) Tighten the checks to the doc. (c) Delete the review-only rules that nobody reviews.
- **Intended reading**:

## N21. Test setup: the Storage, the Game, the app and the place of a helper

- **Priority**: medium. Every new test meets it. The result is a different starting state, which a test can depend on by accident.
- **Task**: set up a test.
- **Readings**:
  1. A fresh Storage: `Storage::new_in_memory()`, `empty_sqlite_storage()`, `sqlite_storage()`, `create_test_storage(id)`, or a raw pool.
  2. A Game: the builder's seeding, `seed_game_row`, the catalogue create, `POST /games`, or a local `new_game`.
  3. A helper: `src/test_support/`, `tests/http/support/`, `tests/test_utils/`, `tests/helpers/`, or a local copy.
- **Rule**: partial. A reference doc names a harness for each need. It does not name the most used Storage helper.
- **Wrong choice**: silent. A seeded Game has no opening Narration, and a created Game has one.
- **Evidence**:
  - [E] src/adapters/driven/storage/core.rs:133 | new_in_memory | 151 uses
  - [E] src/test_support/fixtures.rs:550 | empty_sqlite_storage | 145 uses
  - [E] src/test_support/fixtures.rs:449 | sqlite_storage | 23 uses
  - [E] tests/helpers/fixtures.rs:7 | create_test_storage | 14 uses
  - [E] tests/http/support/http_fixtures.rs:26 | mock_connection | the shared helper
  - [E] src/application/settings_service_tests.rs:12 | fn mock_connection | one of 4 local copies
- **Merges**: pilot S17. Tests jobs 3, 5 and 10b. Migration findings 4 and 10.
- **Options**: (a) One Storage helper and one Game helper, and delete the others. (b) A guardrail that bans a local helper with the name of a shared one.
- **Intended reading**:

## N22. A failed setup step in a fixture: panic, or ignore

- **Priority**: medium. An ignored failure makes a test run on a half-built app.
- **Task**: write a fixture step that can fail.
- **Readings**: `.expect("test setup: ..")`, `.unwrap()`, `let _ =`, return a `Result`, or `panic!`.
- **Rule**: none.
- **Wrong choice**: silent for `let _ =`.
- **Evidence**:
  - [E] src/test_support/test_data_builder.rs:171 | test setup: seed world | panic with a reason
  - [E] src/test_support/test_app_builder.rs:193 | let _ = storage.save_settings | ignore
  - [E] tests/helpers/fixtures.rs:9 | unwrap() | bare unwrap
  - [E] src/test_support/fixtures.rs:449 | Result<Storage | return the error
- **Merges**: pilot S02. Tests job 8.
- **Options**: (a) A fixture always panics with a reason, and a guardrail bans `let _ =` under `src/test_support/`.
- **Intended reading**:

## N23. A test that changes settings: with the guard, or without it

- **Priority**: medium. The doc states a rule. 6 files do not follow it, and the reason for the guard is not stated.
- **Task**: write an HTTP test that saves settings.
- **Readings**: start with `SettingsTestGuard::new()`, or save with no guard.
- **Rule**: prose in a reference doc. No check. I do not know what global state the guard protects, so I do not know whether the 6 files are wrong.
- **Wrong choice**: silent, or a flaky test.
- **Evidence**:
  - [E] docs/diataxis/reference/coding_standards/integration_test_standards.md:104 | SettingsTestGuard::new() | the rule
  - [E] tests/test_utils/settings_guard.rs:18 | pub fn new | the guard
  - [E] tests/http/options.rs:1014 | save_settings | a save with no guard
- **Merges**: tests job 10d.
- **Options**: (a) Delete the guard if each test has its own in-memory Storage. (b) Put the guard inside the builder.
- **Intended reading**:

## N24. Waiting in a test, and sending a request in a test

- **Priority**: medium. A dominant form exists, so the risk is the old forms that still read as valid.
- **Task**: wait for a Job, or send a request in tier 1.
- **Readings**: `wait_settled` (250 uses), `wait_for_jobs` (26), `wait_idle` (5), a polling loop with a sleep. For a request: a shared helper (679 uses), or a raw `Request::builder()` (about 100).
- **Rule**: three texts that do not fully agree on the wait. None for the request.
- **Wrong choice**: a flaky test. `wait_idle` skips the check for a stray model call (inferred). A raw request omits the `HX-Request` header unless the test sets it (inferred).
- **Evidence**:
  - [E] tests/http/actions.rs:42 | wait_settled | the dominant wait
  - [E] tests/http/races.rs:237 | wait_for_jobs | the second wait
  - [E] tests/http/races.rs:239 | wait_idle | the third wait
  - [E] tests/http/requires_migration/text_check.rs:30 | sleep | a polling loop
  - [E] tests/http/games_fragment.rs:238 | Request::builder() | a raw request
- **Merges**: tests jobs 7 and 10a.
- **Options**: (a) Make `wait_for_jobs` and `wait_idle` private to the race tests. (b) A guardrail that bans `Request::builder` outside `tests/http/support/`.
- **Intended reading**:

## N25. JSON in a `String` column: the mark, and the place of the parse

- **Priority**: medium. Every new structured column meets it.
- **Task**: store structured data in a column.
- **Readings**: a trailing `// JSON: <type>` comment, a `_json` suffix, or no mark. The parse is in a model method, in a mapper, or in the storage file that ran the query.
- **Rule**: none.
- **Wrong choice**: silent. An unmarked field reads as plain text.
- **Evidence**:
  - [E] src/adapters/driven/storage/models/character.rs:20 | // JSON: | the comment mark, 13 fields
  - [E] src/adapters/driven/storage/models/swipe.rs:13 | _json | the suffix mark
  - [E] src/adapters/driven/storage/mappers/message.rs:39 | serde_json::from_str | the parse in a mapper
  - [E] src/adapters/driven/storage/docks.rs:38 | serde_json::from_str | the parse in the storage file
- **Merges**: pilot S21. Storage jobs 4 and 8.
- **Options**: (a) A `Json<T>` wrapper type that implements the SQL conversion, which removes the mark and the parse sites. (b) The `_json` suffix everywhere.
- **Intended reading**:

## N26. Something that must happen in every place, and only prose says so

- **Priority**: medium. Each rule has one meaning, but an agent that adds a new place does not meet the rule.
- **Task**: add a second caller or a second place of the same kind.
- **Readings**: follow the rule, or not know that it exists.
- **Rule**: a comment at one of the places.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] src/application/games/catalogue.rs:59 | The pointer moves only after the create landed | an order held by a comment
  - [E] src/application/games/catalogue.rs:256 | The pointer moves only after the replace landed | the same order at a second place
  - [E] src/bootstrap/wiring.rs:143 | check_connection_slots | the same check at boot
  - [E] src/bootstrap/load.rs:69 | check_connection_slots | and before the seed write
  - [E] src/application/agents/quantifier/utils/orchestration.rs:172 | does not know | unknown Characters are filtered here and in the parser
  - [E] src/domain/model/settings.rs:508 | scripts | the connection slot table that two Python scripts read by hand
- **Merges**: pilot S08, S10 and S11.
- **Options**: (a) Move each rule into the one function that both places call. (b) A test for each order.
- **Intended reading**:

## N27. Test hooks in the production crate

- **Priority**: medium. It is the cause of N04, and it puts test-only functions into production files.
- **Task**: make something reachable from a test.
- **Readings**: `#[cfg(test)]`, `#[cfg(feature = "testing")]`, the `diagnostics` feature, or a public function with a test name. The code goes in `src/test_support/` or next to the production code.
- **Rule**: none. `Cargo.toml` makes `testing` a default feature, so the gate is on in a normal build.
- **Wrong choice**: silent. Test hooks are compiled into the binary that `build.py` packages (inferred from the default feature).
- **Evidence**:
  - [E] Cargo.toml:55 | default = ["testing"] | the test feature is on in a default build
  - [E] src/bootstrap/wiring.rs:168 | cfg(feature = "testing") | a test-only wiring function in a bootstrap file
  - [E] src/lib.rs:52 | test_support | the module behind the same feature
  - Counts: 23 `testing` gates in 8 production files.
- **Merges**: pilot S22.
- **Options**: (a) Move `test_support` to its own crate. (b) Remove `testing` from the default features, and build the release without it.
- **Intended reading**:

## N28. The glossary says "avoid this word", and the code uses it

- **Priority**: medium. Every new name meets it. `CODING_STANDARDS.md` asks for names that match the docs one to one.
- **Task**: name a type, a field or a UI label.
- **Readings**: the glossary term, or the word that the code already uses.
- **Rule**: `CONTEXT.md` lists the avoided words. No check.
- **Wrong choice**: silent. The count of the avoided word grows.
- **Evidence**:
  - [E] src/domain/model/state/scene_state.rs:8 | SceneState | "Scene" is avoided for the Characters present
  - [E] src/adapters/driven/storage/core.rs:79 | Direct(Backend) | "Backend" is avoided for Connection, and also names the storage enum
  - [E] src/domain/model/agent.rs:16 | Role | "role" names a kind of model call
  - [E] src/domain/model/prompt_part.rs:6 | PromptRole | and the role of a prompt part
  - [E] src/error.rs:60 | at stage | "stage" is avoided for Step
  - Counts: `backend` 259 uses in 41 files. `posture` 70 uses in 17 files, with no glossary entry. `scene` 22 uses in 13 files.
- **Merges**: pilot S14. Prose R04, R20, R21, R23 and R24.
- **Options**: (a) Rename the code to the glossary. (b) Change the glossary to the code's words. (c) A word list check on new identifiers.
- **Intended reading**:

## N29. The work after a plan: three skills, kept equal by hand

- **Priority**: medium. The skills already differ on steps that matter, and one conflicts with `tests/STRATEGY.md`.
- **Task**: finish an implementation.
- **Readings**: `chronicler-after-plan-workflow`, `chronicler-after-plan-workflow-plus-review`, or `simple-after-plan`.
- **Rule**: the user starts each skill by name. The first two say that one is a copy of the other.
- **Wrong choice**: a different set of checks runs. One skill asks for 80% coverage, and the test strategy calls the percentage a diagnostic only.
- **Evidence**:
  - [E] .agents/skills/chronicler-after-plan-workflow/SKILL.md:19 | 80% | the coverage step
  - [E] tests/STRATEGY.md:76 | diagnostic only | the opposite statement
  - [E] .agents/skills/test-police/SKILL.md:17 | 80% | the same number in a second skill
  - [E] .agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md:26 | This is intentionally a copy | the hand-kept copy
- **Merges**: prose R08 and R26.
- **Options**: (a) One skill with a `review` switch. (b) Delete the coverage step.
- **Intended reading**:

## N30. A review finding: who fixes it, and how far a fix may go

- **Priority**: medium. Two rules give opposite instructions, and the likely intended split is not written.
- **Task**: run a review, or fix a failing test that the task did not touch.
- **Readings**:
  1. A review never changes code (`AGENTS.md`).
  2. Fix each valid finding (`simple-after-plan`).
  3. Stay strictly in scope (`AGENTS.md`).
  4. Fix every failing test, also an unrelated one (the after-plan skills).
- **Rule**: the texts. The likely split is that the review agent reports and its caller fixes (inferred).
- **Wrong choice**: a review that edits code, or an agent that changes another agent's uncommitted work.
- **Evidence**:
  - [E] AGENTS.md:343 | during code reviews you should not make code changes | reading 1
  - [E] .agents/skills/simple-after-plan/SKILL.md:11 | Fix each valid finding | reading 2
  - [E] AGENTS.md:422 | Be strict about the scope | reading 3
- **Merges**: prose R11, R12 and R27.
- **Options**: (a) One sentence in `AGENTS.md`: the reviewer reports, the caller decides and fixes. (b) Say what "unrelated failing test" means when other agents work in the same tree.
- **Intended reading**:

## N31. A decision record or a spec: a locked skill names a folder that does not exist

- **Priority**: medium. The skills are locked, so an agent that follows them writes where nothing reads.
- **Task**: record a decision with `domain-modeling`, or find the spec in `code-review`.
- **Readings**: `docs/adr/` as the skill says, or one of the layers that `docs/AGENTS.md` names. `.scratch/` as the skill says, or `work/`.
- **Rule**: `docs/agents/issue-tracker.md` translates `.scratch/` to `work/`. Nothing translates `docs/adr/`.
- **Wrong choice**: silent. A new folder that no index or validator reads.
- **Evidence**:
  - [E] .agents/skills/improve-codebase-architecture/SKILL.md:13 | docs/adr/ | the folder that does not exist
  - [E] .agents/skills/code-review/SKILL.md:29 | .scratch/ | the old path
  - [E] docs/agents/issue-tracker.md:5 | .scratch/ | the translation
- **Merges**: prose R14 and R15.
- **Options**: (a) Add the translation for `docs/adr/` to `docs/agents/domain.md`. (b) Create the folder and add it to the doc layers.
- **Intended reading**:

## N32. A new rule: which layer enforces it, and how it is switched off

- **Priority**: medium. The retro skill asks agents to add rules. The rule doc describes three of the four layers.
- **Task**: add a guardrail, or suppress one.
- **Readings**: a clippy lint in `src/lib.rs`, an arch-lint rule, a syn walker in Rust, or a Python script. To switch off: an attribute, a line comment, an entry in a list, or a count pin.
- **Rule**: none chooses the layer. Lists differ: the legacy test list fails a stale entry, and the free-function list does not.
- **Wrong choice**: silent. Two rules of the same shape are in different layers. 2 of 5 entries of the free-function list name files that no longer exist.
- **Evidence**:
  - [E] src/lib.rs:6 | clippy::unwrap_used | layer 1
  - [E] arch-lint.toml:90 | deny-scope-dep | layer 2
  - [E] tests/infrastructure/guardrails/test_hygiene.rs:37 | check_sleep_has_reason | layer 3
  - [E] scripts/check_test_structure.py:8 | inline | layer 4, a rule of the same shape as layer 3
  - [E] tests/infrastructure/guardrails/free_fn.rs:20 | Do not any add any others | a list whose only rule is a comment
  - [E] src/adapters/driving/http/debug/handlers/debug.rs:41 | debug-direct | a suppression mark that no tool reads
- **Merges**: pilot S19 and S20. Scripts jobs 10 and 11. Migration finding 8.
- **Options**: (a) One sentence per layer in the guardrails doc: what kind of rule goes there. (b) Every exemption list fails a stale entry.
- **Intended reading**:

## N33. A generator script: `--check` writes the file

- **Priority**: medium. It is a defect more than a choice. An agent that runs a check to change nothing changes a tracked file.
- **Task**: check or refresh a generated doc.
- **Readings**: a script that compares and never writes (2 scripts), a script that always writes (2), or a script whose `--check` writes (1). The block is refreshed by `build.py`, by the pre-commit hook, or by hand.
- **Rule**: `AGENTS.md` says the hook regenerates the indexes. `--no-fmt` checks two of the five generated docs.
- **Wrong choice**: silent. `docs/AGENTS.md` changes during a check.
- **Evidence**:
  - [E] scripts/generate_docs_index.py:112 | write_text | the write that `--check` reaches
  - [E] scripts/generate_docs_index.py:134 | do not write | the help text
  - [E] scripts/generate_guardrails_doc.py:387 | current != new_content | a compare-only check
  - [E] scripts/generate_structure_index.py:169 | write_text | a script with no check mode
- **Merges**: scripts jobs 8 and 9.
- **Options**: (a) Fix `--check`, and give every generator the same two modes from one shared helper.
- **Intended reading**:

## N34. A new check script or build step: its shape

- **Priority**: medium. Every new script meets it. The gate reads only the exit code, so the forms differ for a person, not for the build.
- **Task**: add a script under `scripts/`, or a step to `build.py`.
- **Readings**: four ways to find the repository root, three failure prefixes, two streams, three exit codes, six `__main__` forms, a test file or none, and three ways to register a step.
- **Rule**: partial. `build.py` says the registry is the one source of the command strings.
- **Wrong choice**: mostly silent. A script that uses a relative `src` path fails when it runs from another folder. A bare `main()` call drops the exit code of a `main` that returns one.
- **Evidence**:
  - [E] scripts/validate_seam_cases.py:55 | Path(__file__).parent.parent | the root from the file
  - [E] scripts/check_test_structure.py:83 | Path("src") | the root from the working folder
  - [E] scripts/install_git_hooks.py:19 | rev-parse | the root from git
  - [E] scripts/parse_coverage.py:170 | main() | a bare call that drops the exit code
  - [E] build.py:1136 | check=False | one of three failure policies of a step
- **Merges**: scripts jobs 1 to 7, 12 and 13.
- **Options**: (a) One small shared module: root, failure print, exit. (b) A template script that the docs name.
- **Intended reading**:

## N35. A suppression in Python that no tool reads

- **Priority**: medium. An agent that sees 38 of them will add more, or will add a linter config to make them mean something.
- **Task**: write Python that a linter would flag.
- **Readings**: add `# noqa` or `# type: ignore` as the neighbours do, or add nothing.
- **Rule**: none. The repository has no Python linter or type checker config, and no build step runs one.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] build.py:108 | noqa: E402 | one of 36
  - [E] scripts/build_slot.py:88 | type: ignore | one of 2
- **Merges**: scripts job 11, forms E and F.
- **Options**: (a) Delete the 38 comments. (b) Add ruff to the gate, so that they mean something.
- **Intended reading**:

## N36. A writing standard: the em dash, and which skill governs

- **Priority**: medium. Four skills state writing rules. The standard for a skill file breaks the rule of the other three.
- **Task**: write or edit a doc or a skill.
- **Readings**: no em dash (`unslop`, `document-review`, `technical-writing`), or the style of `writing-for-agents`, which uses them.
- **Rule**: none says which standard governs which file.
- **Wrong choice**: a review finding either way.
- **Evidence**:
  - [E] .agents/skills/unslop/SKILL.md:37 | em dashes | the ban
  - [E] .agents/skills/document-review/SKILL.md:95 | em dashes | the ban again
  - [E] .agents/skills/writing-for-agents/SKILL.md:6 | — | the standard that uses them
- **Merges**: prose R29.
- **Options**: (a) One sentence in `docs/AGENTS.md`: which skill governs docs, and which governs skills.
- **Intended reading**:

## N37. Judgement words in the delegation and communication rules

- **Priority**: medium. An agent applies these rules in every session, and no reader can check the result.
- **Task**: decide whether to delegate, to which role, and how deep to review the result.
- **Readings**: any. "Substantial", "short", "expensive", "when it matters" and "not totally off" each allow a wide range.
- **Rule**: the words themselves.
- **Wrong choice**: not detectable.
- **Evidence**:
  - [E] AGENTS.md:410 | substantial | when to delegate
  - [E] AGENTS.md:349 | when it matters | when to label the status of a statement
  - [E] AGENTS.md:424 | not totally off | how deep to review
  - [E] AGENTS.md:406 | avoided in general | which git commands
- **Merges**: prose R17, R18, R19a and R19c.
- **Options**: (a) Replace each word with a test, for example a list of the destructive git commands. (b) Delete the rules that cannot be tested.
- **Intended reading**:

## N38. The header of a source file: the rule and its exemptions

- **Priority**: medium. The rule contradicts itself in two adjacent lines, and the check has a third list.
- **Task**: add a file under `src/`.
- **Readings**: every file has the two header lines, or `test_support` files are exempt, or `lib.rs`, `main.rs` and `mod.rs` are exempt.
- **Rule**: `CODING_STANDARDS.md:13` exempts `src/test_support/`. Line 15 asks for a summary line there too. The guardrail exempts `lib.rs`, `main.rs` and `test_support/`.
- **Wrong choice**: the build fails for a missing header outside the list. Inside the list it is silent.
- **Evidence**:
  - [E] CODING_STANDARDS.md:13 | test_support | the exemption
  - [E] CODING_STANDARDS.md:15 | test_support | the requirement
  - [E] tests/infrastructure/guardrails/structure.rs:8 | MODULE_DOC_EXEMPTIONS | the list of the check
  - [E] CODING_STANDARDS.md:16 | Function-level anchors removed | a leftover sentence
- **Merges**: prose R02 and R03.
- **Options**: (a) Write the rule from the check's list. (b) Remove the exemptions and add the headers.
- **Intended reading**:
# Low priority

## N39. A data file with no schema

- **Priority**: low. Only prompt preset files are affected, and the task is rare.
- **Task**: add or edit a file under `data/prompt_presets/`.
- **Readings**: validate against a schema as the other four kinds do, or read it as loose JSON as the boot does.
- **Rule**: none. `scripts/validate_data.py` does not name the presets.
- **Wrong choice**: a malformed preset is skipped at boot with a warning. A missing id becomes `"default"`.
- **Evidence**:
  - [E] src/bootstrap/run.rs:211 | serde_json::Value | the loose read
  - [E] scripts/validate_data.py:1 | Validate JSON data files | the validator. It holds no occurrence of `prompt_preset`
- **Merges**: storage job 10. Pilot S13.
- **Options**: (a) Add a schema. (b) Read the preset into a typed struct and fail on error.
- **Intended reading**:

## N40. A `match` arm that cannot be reached

- **Priority**: low. Two places.
- **Task**: write an arm for a case that the caller excludes.
- **Readings**: `unreachable!()`, or a comment and a returned value.
- **Rule**: none. The panic lints are denied only for `unwrap`, `expect` and `panic`.
- **Wrong choice**: silent. A returned value hides a broken assumption.
- **Evidence**:
  - [E] src/application/generation/gate.rs:366 | Unreachable | a comment and a value
  - [E] src/adapters/driven/text_check/harper_text_checker.rs:78 | unreachable!() | the macro
- **Merges**: pilot S18.
- **Options**: (a) Remove the case with a type. (b) Always the macro.
- **Intended reading**:

## N41. The name of a handler, and the place of a view mapping

- **Priority**: low. The result is only inconsistent code.
- **Task**: add a handler, or show a domain value in a template.
- **Readings**: a name with `_handler` (47) or without (3). A `From` impl, a constructor on the template, a free mapper, or a mapping written in the handler.
- **Rule**: none.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] src/adapters/driving/http/games/handlers/games.rs:92 | rename_game_form_handler | with the suffix
  - [E] src/adapters/driving/http/settings/handlers/settings.rs:206 | new_connection_form | without
  - [E] src/adapters/driving/http/view_models.rs:151 | impl From<&StoryWindowEntry> | a `From` impl
  - [E] src/adapters/driving/http/utils/view_mappers.rs:7 | game_to_view | a free mapper
  - [E] src/adapters/driving/http/games/handlers/games.rs:83 | PersonaRowView | a mapping in the handler
- **Merges**: HTTP jobs 9, 10 and 11.
- **Options**: (a) Rename the 3 handlers. (b) One place for mappings.
- **Intended reading**:

## N42. A log line: the prefix and the form

- **Priority**: low. Cosmetic, but a log search by prefix misses lines.
- **Task**: add a log line.
- **Readings**: a bracketed prefix (29), a plain sentence (14), or structured fields (4).
- **Rule**: none.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] src/application/agents/options/utils/orchestration.rs:50 | [Options] | bracketed
  - [E] src/application/agents/runner.rs:75 | Agent {} failed | plain
  - [E] src/application/autoplay/driver.rs:55 | game = %game | structured
- **Merges**: application job 10.
- **Options**: (a) Structured fields everywhere.
- **Intended reading**:

## N43. The result type of a fallible function, and the place of an outside value

- **Priority**: low. Both forms of the result type are the same type.
- **Task**: write a fallible function, or read an environment variable.
- **Readings**: the alias `Result<T>`, or `Result<T, EngineError>`. An environment read in the domain model, in bootstrap, or in `main`.
- **Rule**: none for the alias. The architecture rule keeps the domain model pure, and one environment read is in it.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] src/application/settings_service.rs:25 | Result<AppSettings> | the alias
  - [E] src/application/llm_recorder.rs:41 | EngineError> | the long form
  - [E] src/domain/model/settings.rs:400 | std::env::var | an environment read in the domain model
  - [E] src/bootstrap/logging.rs:14 | std::env::var | an environment read in bootstrap
- **Merges**: application jobs 11 and 12b.
- **Options**: (a) The alias everywhere. (b) Pass the environment reader in from bootstrap.
- **Intended reading**:

## N44. A function over a clippy threshold

- **Priority**: low. One place of each kind.
- **Task**: write a function with more than 7 arguments.
- **Readings**: add `#[allow(clippy::too_many_arguments)]`, or group the arguments in a struct.
- **Rule**: `clippy.toml` sets the threshold. Nothing says what to do when a function crosses it.
- **Wrong choice**: silent.
- **Evidence**:
  - [E] src/application/prompting/assembler.rs:123 | too_many_arguments | the one allow
  - [E] clippy.toml:13 | too-many-arguments-threshold = 7 | the threshold
- **Merges**: pilot S20.
- **Options**: (a) Ban the allow, so the threshold is a hard limit.
- **Intended reading**:
