# Second reader answers

All paths are relative to `snapshot-2/`. I read nothing under `snapshot-2/tmp/`.

## T01
Verdict: MANY
Ways:
- Absent or unknown text falls back to Novel, with a warning in the log: `src/domain/model/settings.rs:54` `pub fn parse_or_default(s: &str) -> Self {` (it logs "falling back to Novel"). Used at `src/adapters/driving/http/worlds/handlers/worlds.rs:84` `.map(NarratorMode::parse_or_default)`, `worlds.rs:201` `world_card.narrator_mode = NarratorMode::parse_or_default(&mode);` and `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:278` `let mode = NarratorMode::parse_or_default(query.mode.as_deref().unwrap_or("novel"));` (3 uses). A spec pins this behaviour for one route: `docs/specs/worlds.md:44` `#### Scenario 25.3: An unknown posture value falls back to the domain default`.
- Unknown text is refused with a 400, and nothing is written: `src/adapters/driving/http/games/handlers/games.rs:203` `let mode = NarratorMode::from_str(&form.narrator_mode);` followed by `Err(e) => Err(ApplicationError::validation(e))`. Also `worlds.rs:256` `.map(NarratorMode::from_str)` followed by `return invalid_answer(e);` (2 uses). Specs pin this too: `docs/specs/games.md:261` `When the client POST /games/{game_id}/mode with narrator_mode="no_such_mode"` and `docs/specs/worlds.md:78` `When the client POST /worlds/{key}/posture with an invalid narrator_mode`.
- An absent field is handled in three ways:
  - The field is optional, and absence leaves the stored value as it is: `worlds.rs:200` `if let Some(mode) = form.narrator_mode {` and `worlds.rs:240` `pub narrator_mode: Option<String>,`.
  - The field is optional, and absence gives the default: `worlds.rs:85` `.unwrap_or_default(),`.
  - The field is required, so axum's `Form` extractor refuses an absent field: `games.rs:181` `pub narrator_mode: String,`.
Rule: none chooses between fall back and refuse. `CODING_STANDARDS.md:9` `HTTP form structs (...) must deserialize from partial urlencoded bodies. Mark fields a legacy poster may omit with #[serde(default)].` covers only absence, is prose only, and is not met by `GameModeForm` (`games.rs:181`). The guardrail `check_form_fields_urlencoded_safe` (`tests/infrastructure/guardrails/layers.rs:100`) checks only collection-typed fields. The specs pin each existing route on its own, and do not set a rule for a new handler.
Wrong way: silent. A new handler gets no test until someone writes its scenario. Changing an existing route's behaviour fails its spec test.
Not checked: the other enum fields (perspective, tense) beyond what the same lines show. I did not check whether axum answers 400 or 422 for the missing required field.

## T02
Verdict: MANY
Ways:
- Rename only the Rust field and keep the stored key with `#[serde(rename = "<old key>")]`: `src/domain/model/state/swipe_state.rs:21` `#[serde(rename = "npc_encounter_log")]`, `swipe_state.rs:26` `rename = "trigger_context",`, `src/domain/model/state/scene_state.rs:10` `#[serde(rename = "npcs_in_area")]`, and `src/domain/model/state/event_record.rs:10` and `:23` (5 uses in the Swipe state). This avoids the task instead of doing it, because the stored key does not change.
- A migration deletes the saved Games: `src/adapters/driven/storage/utils/plumbing.rs:717` `// The event record of a Swipe state changed from a Trigger reference to the whole event record, so the Games the older code saved cannot be read.`, followed by `exec("DELETE FROM games")?;`. The same at v28: `plumbing.rs:663` `// The Snapshot tables go, and so do the Games the older code saved` (2 uses). Tests: `src/adapters/driven/storage/utils/plumbing_tests.rs:544` `fn test_v30_deletes_the_saved_games()`.
- A migration rewrites the stored JSON in place: `plumbing.rs:496` `SET impersonated = COALESCE(json_extract(replay, '$.impersonate'), 0), \` (the Swipe replay blob). Also `plumbing.rs:396` `json_set(mode_preset_registry, ...)` (settings JSON) and the v31/v32 renames of tags in stored presets (`plumbing_tests.rs:579` `fn test_v31_renames_the_character_ids_tag_in_stored_presets()`).
- Read the old key with a serde alias: `src/domain/model/scenario.rs:18` `#[serde(default, rename = "characters", alias = "npcs")]` (World files, not the Swipe state; 1 use in domain).
Rule: `CODING_STANDARDS.md:5` `Do not preserve backward compatibility unless the user asks for it.`, prose only. It points away from the alias and the in-place rewrite. But it does not say whether to delete the saved Games (as v28/v30 do) or to leave them unreadable. Nothing checks it.
Wrong way: silent. Tests run on a fresh `:memory:` DB, so saved Games with the old key fail only at runtime, on a real DB.
Not checked: what the engine does at runtime when one Swipe state fails to deserialize (one Game breaks, or the whole load breaks).

## T03
Verdict: MANY
Ways:
- Return `ApplicationError::validation("... not found")`, which `answer_for_error` maps to 400: `src/application/games/catalogue.rs:226` `.ok_or_else(|| ApplicationError::validation("Game not found"))` (10 uses: `catalogue.rs:46, 49, 71, 205, 226, 233, 239, 242`, `src/application/prompt_preset_service.rs:77, 113`).
- Return an `EngineError::*NotFound` variant. `answer_for_error` maps it to 500, and the `IntoResponse` path gives the generic text: `src/application/prompt_preset_service.rs:70` `.ok_or_else(|| EngineError::PresetNotFound(id.to_string()))` and `src/application/games/view_query.rs:65` `.ok_or_else(|| ApplicationError::from(EngineError::RoomNotFound(room_id.clone())))?;` (4 uses in `src/application`).
- Return `Ok(None)` and let the handler choose the answer:
  - 404: `src/adapters/driving/http/games/handlers/games.rs:101` `Ok(None) => not_found_answer("Game not found"),` (6 calls of `not_found_answer`).
  - 400: `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:71` `Ok(None) => return invalid_answer("Preset not found"),` and `worlds.rs:178`, `worlds.rs:276` (3 uses).
- The handler converts the error through `answer_for_error(e, item, AnswerPolicy::EngineText | SettingsSave | GenericText)` or through `impl IntoResponse for ApplicationError` (`src/adapters/driving/http/error.rs:13` `answer_for_error(self, None, AnswerPolicy::GenericText)`).
Rule: none. `src/adapters/driving/http/utils/error.rs:76` `/// The status follows the error: a validation or a bad request is 400, a refusal is 409, and every other error is 500.` only describes the mapping. `docs/diataxis/reference/frontend/dashboard.md:27` `a 404 for a dialog that opens a record that is gone` describes one case. Both are prose. `tests/STRATEGY.md:148` "Complete specs" asks a spec to cover each response of a route (review-only).
Wrong way: silent, unless a spec scenario pins the status for that route.
Not checked: every handler's policy choice.

## T04
Verdict: MANY
Ways:
- File-level allow: `src/test_support/context.rs:2` `#![allow(clippy::expect_used)]` (6 files: `context.rs`, `fixtures.rs`, `test_app_builder.rs`, `test_data_builder.rs`, `scripted_model.rs`, `chat_completions_mock.rs`).
- Item-level allow: `src/test_support/http.rs:3` `#[allow(clippy::expect_used)]` (7 uses: `http.rs:3, 13`, `chat_completions_mock.rs:78, 85, 90, 97, 119`. In `chat_completions_mock.rs` they sit on top of a file-level allow).
- Avoid `.expect()` and return a `Result`: `src/test_support/fixtures.rs:445` `.map_err(|e| crate::error::EngineError::Config(format!("seed_default_game_row: {e}")))?;`.
Rule: none. The deny is at `src/lib.rs:8` `clippy::expect_used,`. The test exemption `src/lib.rs:25` `#![cfg_attr(test, allow(...))]` does not cover `test_support`, because that module compiles under `#[cfg(feature = "testing")]` (`src/lib.rs:51`). No doc says which allow form to use.
Wrong way: silent. Both forms pass clippy.
Not checked: how arch-lint's `no-unwrap-expect` with `allow_in_tests = true` (`arch-lint.toml:26-29`) treats `src/test_support/`. The 48 existing `.expect(` calls there suggest that it passes.

## T05
Verdict: MANY
Ways (two kinds of enumeration of the variants):
- Exhaustive `match`, where the compiler forces the new arm: `src/domain/model/prompt_preset.rs:29` `PresetType::Options => "options",`, plus `game.rs:53`, `game.rs:62`, `settings.rs:168`, `settings.rs:177`, `settings_defaults.rs:46`, `prompt_presets/templates/prompt_presets.rs:143`, `narration/narrator.rs:81` and others (about 9 match sites).
- Hand-written lists, which the compiler does not check:
  - `src/bootstrap/run.rs:148` `for preset_type in [` (seed directories).
  - `src/adapters/driving/http/games/handlers/games.rs:275` `const PRESET_PICKER_TYPES: [PresetType; 4] = [`.
  - `src/domain/model/settings.rs:511` `const CONNECTION_SLOTS: [ConnectionSlot; 4] = [`.
  - `src/adapters/driving/http/view_models.rs:41` (modes, not types).
  - One `list_presets` call per type at `prompt_presets/handlers/prompt_presets.rs:31-43`.
  - `TryFrom<&str>` at `prompt_preset.rs:48-49` (a string match with a `_` arm).
- Places outside Rust:
  - Per-type DB columns: `plumbing.rs:547` `if !column_exists(conn, "games", "active_options_prompt_preset_id") {`. Also `DbGame` (`storage/models/game.rs:22`) and the SELECT strings in `storage/games.rs:16, 45, 111`.
  - Per-type seed folders: `data/prompt_presets/{system,quantifier,impersonate,options}`.
  - Settings schema: `data/schemas/settings.schema.json:159`.
  - Python lists: `scripts/trial.py:385` `("system", "impersonate", "quantifier", "options")` and `scripts/validate_data.py:15`.
  - `settings.rs:509` says `the Python scripts read the same four fields`.
Rule: none names one list of all variants. There is no `PresetType::ALL` (searched `prompt_preset.rs`). The enum is `/// [TRIVIAL_ENUM]` (`prompt_preset.rs:13`), so the variant-doc guardrail does not apply.
Wrong way: build fails for a missed `match`. Silent for a missed list, array, column, data folder or script.
Not checked: the dashboard JS (`assets/dashboard-slash-menu.js` mentions impersonate) and the complete list of match sites.

## T06
Verdict: MANY
Ways when the record is already in the DB:
- Skip it, and insert only when missing:
  - Worlds: `src/bootstrap/load.rs:115` `let world_with_map = storage.get_world(&world_key)?;`.
  - Characters: `load.rs:149` `if !existing_chars.contains(&character.id) {`.
  - Personas: `load.rs:177` `if storage.get_persona(&key)?.is_none() {`.
  - Settings: `src/adapters/driven/storage/settings.rs:122` `SettingsWrite::OnlyIfAbsent`.
  - 4 kinds use this way.
- Overwrite it when the stored record has no content: `src/bootstrap/run.rs:265` `if !has_content {` followed by `storage.save_preset(&preset)?;` (prompt presets, 1 kind).
Ways when the file is malformed:
- Skip it with a warning:
  - World manifest: `load.rs:105` `tracing::warn!(` ("Failed to parse world manifest").
  - Character: `load.rs:155` `tracing::warn!("Failed to parse Character {}: {e}", path.display())`.
  - A preset field that does not parse: `run.rs:189` `"Skipping prompt preset seed {}: invalid {key}: {e}",`.
  - A preset refused by validation: `run.rs:256`.
- Halt the boot with `?`:
  - Settings: `load.rs:64` `let settings: AppSettings = read_json_file(&settings_file)?;`.
  - Persona: `load.rs:178` `let persona: PersonaCard = read_json_file(&path)?;`.
  - Map: `load.rs:122` `let map: MapDef = read_json_file(&map_path)?;`.
  - Preset with invalid JSON: `run.rs:211` `let seed: serde_json::Value = serde_json::from_str(&content).map_err(|e| {`.
- Fall back to a default value: `run.rs:220` `"Invalid allowed_modes in {}: {e}; allowing all modes",`.
Rule: `docs/diataxis/reference/startup.md:14` `File seeding reads JSON seed files and creates any missing database rows. Seeding is idempotent.` and `ENVIRONMENT.md:99` `The boot copies a data file into the DB only when its record is missing.` The preset update branch does not follow them. `startup.md:24` `A malformed data/settings.json halts bootstrap — the one fail-loud exception to skip-and-continue.` and `startup.md:26` `A malformed world, persona, or preset file is skipped without halting bootstrap.` The persona, map and invalid-JSON preset paths do not follow them. All of this is prose only. Tests pin some branches: `src/bootstrap/load_tests.rs:17` `fn test_seed_game_data_invalid_world_json_skips()` and `load_tests.rs:187` `fn test_seed_settings_malformed_file_fails()`. The data step of `build.py` (`scripts/validate_data.py`) checks the files in the repo against their schemas. It does not check the loader's behaviour.
Wrong way: silent.
Not checked: whether `validate_data.py` would catch a malformed file of a new kind without a new schema.

## T07
Verdict: MANY
Ways:
- Add the test to the unit-test mirror `src/application/games/catalogue_tests.rs`, untagged and named by its function name (the file holds 32 tests). `tests/AGENTS.md:33` shows this mirror: `` `src/application/games/catalogue.rs` ↔ `src/application/games/catalogue_tests.rs` (unit test mirror) ``. The file is on the legacy list: `tests/infrastructure/guardrails/unit_test_allowlist.rs:52` `"application/games/catalogue_tests.rs",`.
- Write no unit test. Write a `docs/specs/` scenario and a tier-1 test in `tests/http/` with a `// [spec-path] SCENARIO: N.N` tag: `tests/STRATEGY.md:72` `Test a behaviour that a player can see as a **scenario** in docs/specs/` and `:73-74` `Every other module gets its coverage from the scenarios that pass through it.`. `GameCatalogue` is not a box on `SEAM_CONTRACT_FILES` (`unit_test_allowlist.rs:88-98`).
Tag: in the legacy file, no tag. `tests/STRATEGY.md:254-255` `At the unit and driven-adapter tiers, a test in a seam contract carries its CASE tag. Any other test names its behaviour in its function name.` A check enforces this part: `unit_test_allowlist.rs:217` fails a `CASE` tag in a file that is not on `SEAM_CONTRACT_FILES`. In `tests/http/` the tag is `SCENARIO:`, which `spec-coverage` enforces.
Rule: `tests/STRATEGY.md:64-69` says the legacy list "only shrinks", and that a legacy test changes in place only for a mechanical change. That points away from adding a test to the legacy file, but it is prose only. The guardrail checks files, not test counts: `unit_test_allowlist.rs:5-6` `// The list holds files, not test counts.`
Wrong way: silent if the test goes in `catalogue_tests.rs` without a tag. Test fails (guardrails) only if a `CASE` tag is added there.
Not checked: whether a scenario for the changed behaviour already exists.

## T08
Verdict: MANY
Ways:
- `ScriptedModel` (strict, holdable fake): `src/test_support/scripted_model.rs:96` `pub struct ScriptedModel {`. Used in 29 test files.
- `MockBackend` (lenient runtime provider): `src/adapters/driven/llm/providers/mock.rs:14` `pub struct MockBackend {`. Used in 9 test files, including 2 tier-1 files: `tests/http/settings.rs:935` `Arc::new(MockBackend::new().with_fail()) as Arc<dyn LlmProvider>` and `tests/http/settings_connection_form.rs:615`.
- `SilentModel` (browser tier, a narrator that never answers): `tests/test_utils/server.rs:285` `pub struct SilentModel {` (3 files).
- `ChatCompletionsMock` (a local HTTP endpoint for provider tests): `src/test_support/chat_completions_mock.rs:25` `pub struct ChatCompletionsMock {` (2 files).
Rule: by tier, prose only.
- `tests/STRATEGY.md:15`: unit `LLM (ScriptedModel, or MockBackend in legacy files)`.
- `tests/STRATEGY.md:16`: tier 1 `LLM (ScriptedModel, one script entry per call)`.
- `docs/diataxis/reference/coding_standards/integration_test_standards.md:150` `A tier-1 test scripts every model call its Job makes. ScriptedModel ... is a strict, holdable LlmProvider.`
- `integration_test_standards.md:164` `MockBackend is the lenient runtime provider that the browser tier and dev runs use.`
No guardrail checks which fake a test uses.
Wrong way: silent. A `MockBackend` in a new tier-1 test passes.
Not checked: why the two tier-1 settings files use `MockBackend` (perhaps the connection test calls its own provider).

## T09
Verdict: MANY
Ways:
- An Askama template with inline `source` and `ext = "html"`, which escapes `{{ name }}` by default: `src/adapters/driving/http/templates.rs:16` `source = r##"<span class="game-title">Chronicler Engine</span><span class="game-name">{{ game_name }}</span>"##,` (24 `#[derive(Template)]` structs, all with `ext = "html"`).
- A `format!` string with an explicit call to `html_escape` (`src/adapters/driving/http/utils/response.rs:33` `pub fn html_escape(s: &str) -> String {`): `src/adapters/driving/http/builders/forms.rs:24` `value = html_escape(value),` (14 calls in 5 files: `builders/forms.rs`, `builders/headers.rs`, `utils/error.rs`, `layout/handlers/endpoints.rs`, `utils/response.rs`).
- Pre-built HTML passed through unescaped, with `SafeHtml` (`src/adapters/driving/http/view_models.rs:19` `pub struct SafeHtml(String);`) or `|safe` (`src/adapters/driving/http/games/templates/games.rs:67` `{{ posture_html|safe }}`).
Rule: none chooses between Askama and `format!`. The guardrail `check_template_raw_strings` (`tests/infrastructure/guardrails/style.rs:166`) only fixes the raw-string delimiter in template files. `integration_test_standards.md:175-178` ("XSS regression") only keeps existing escaping assertions.
Wrong way: silent. A `format!` without `html_escape` compiles and passes unless a test asserts the escaping.
Not checked: whether any of the `format!` builders interpolates user text without escaping.

## T10
Verdict: ONE (one way to add the column. Only some of the copies are kept equal by a check.)
Ways:
- One migration pattern: a new `if due(N)` block with a guarded `ALTER TABLE`, and a raise of `LATEST_VERSION`. Example: `src/adapters/driven/storage/utils/plumbing.rs:547` `if !column_exists(conn, "games", "active_options_prompt_preset_id") {` (15 `ALTER TABLE games ADD COLUMN` statements). The version constant is at `plumbing.rs:17` `const LATEST_VERSION: i32 = 34;`. The one drop-and-rebuild (`plumbing.rs:663`, v28) was for `NOT NULL` columns that SQLite cannot add in place.
Places that change:
- The migration.
- `DbGame` and its positional `from_row` at `src/adapters/driven/storage/models/game.rs:45` `active_options_prompt_preset_id: row.get(14)?,`, plus `to_game`.
- The domain `Game` (`src/domain/model/game.rs`).
- Three copies of the SELECT column list in `src/adapters/driven/storage/games.rs:16, 45, 111`.
- The INSERT at `src/adapters/driven/storage/transaction.rs:90` and any UPDATE (`transaction.rs:281`).
- The raw seed INSERT `src/test_support/fixtures.rs:441`.
- The `Game` literal in `tests/test_utils/stub_server.rs:185`.
- A migration test in `plumbing_tests.rs` (one per version, for example `plumbing_tests.rs:780`).
- `docs/diataxis/reference/storage.md` if it lists the column.
What keeps them equal:
- The compiler, for the `Game` and `DbGame` struct literals.
- Nothing static, for the three SELECT strings, the INSERT column list and the `row.get(N)` indexes. A mismatch shows only when a storage or tier-1 test reads a Game at runtime.
- A missed `LATEST_VERSION` raise skips the migration (`plumbing.rs:53` `let due = |step: i32| version < step && step <= up_to;`), so every query that names the column fails at runtime.
Rule: no doc rule found. The pattern is shown, not stated.
Wrong way: build fails for a missed struct field. Test fails for a missed SELECT, index or version raise, as far as tests read the column. Silent for a column that only one copy writes and no test reads.
Not checked: whether `storage.md` lists the `games` columns.

## T11
Verdict: MANY
Ways for the route:
- Register it in `game_bound_routes`, behind the Game header layer: `src/adapters/driving/http/builders/router.rs:24` `/// The routes whose handler acts on the active Game, or reads its busy state. One layer checks the Game header of the page for all of them`, and `router.rs:61` `.route_layer(middleware::from_fn_with_state(app_state, refuse_stale_game))`. 10 POST routes plus 1 GET.
- Register it in `build_router`, outside the layer, with the Game id in the path: `router.rs:81-83` `"/games/:id/switch", post(games::handlers::switch_game_handler),` and `/games/:id/mode`, `/posture`, `/presets`, `/rename`, `/delete` (6 routes that act on a Game by id).
Ways for the handler to get the Game:
- The `CurrentGame` extractor, which reads the active-Game pointer once: `src/adapters/driving/http/utils/current_game.rs:17` `pub struct CurrentGame(pub GameId);` (12 handler uses, for example `src/adapters/driving/http/action/handlers/actions.rs:43` `CurrentGame(game_id): CurrentGame,`).
- `Option<CurrentGame>`: `src/adapters/driving/http/layout/handlers/endpoints.rs:39` `current: Option<CurrentGame>,` (1 use).
- `Path(id)`: `src/adapters/driving/http/games/handlers/games.rs:200` `Path(id): Path<u64>,` (the `/games/:id/*` handlers).
Rule:
- `router.rs:24-26`, a code comment and prose only, says which routes go in the group.
- `docs/diataxis/reference/frontend/dashboard.md:35` `A route layer refuses a Game-bound request that names another Game than the active Game.`, prose.
- Enforced, but neither of them chooses: guardrail rule 2 (`tests/infrastructure/guardrails/walker_rows.rs:42`) allows only `catalogue.rs` to call `ActiveGame::get`. The guardrail `post routes have words` (`tests/infrastructure/guardrails/answer_words.rs:12`) needs a `RouteWords` row for every POST route.
- A test pins the group's contents: `tests/http/screen.rs:411` `assert_eq!(rows.len(), 10, "the router has 10 Game-bound POST routes");`, plus a comparison with `game_bound_routes_of_router()` and with the stub server's `GAME_BOUND_ROUTES`.
Wrong way: test fails if the route goes into the group and the tables in `tests/http/screen.rs` and the stub server are not updated. Silent if a route that acts on the active Game is registered outside the group. Build/test fails (guardrails) if a POST route has no answer-words row.
Not checked: whether "changes the active Game" means a switch of the pointer (today `/games/:id/switch`, outside the group, `Path(id)`) or a change to the active Game's data. Both readings have precedents.

## T12
Verdict: MANY
Ways:
- A `Tx` write inside `Storage::transaction`, opened only by `GameWriter`/`JobWriter` in `gate.rs`: `src/application/generation/gate.rs:236` `self.storage.transaction(game, self.token.clone(), f)`. Each write is a `TxWrite` (`src/adapters/driven/storage/transaction.rs:19` `pub enum TxWrite {`, 13 kinds).
- A `Storage` method with its own rusqlite transaction inside `with_backend_mut`: `src/adapters/driven/storage/worlds.rs:177` `.unchecked_transaction()` (1 use, the World and its map). It is not a Game record, but nothing stops the same shape for one.
- A single-statement `Storage` method outside `Tx`, on the `games` row: `src/adapters/driven/storage/games.rs:83` `pub fn update_game_display_name(&self, id: u64, display_name: &str)` and `src/adapters/driven/storage/core.rs:260` `pub fn touch_game_updated_at(&self, game_id: GameId)` (2 uses).
Rule:
- `docs/diataxis/reference/storage.md:52` `Tx holds the record writes of one transaction, and every record write exists only on Tx.`, prose only.
- The guardrail rule 3 (`tests/infrastructure/guardrails/walker_rows.rs:51`) is enforced, but it checks only who calls `TxToken::new` (`gate.rs` and `test_support/`). It does not fail a new `Storage` method that writes Game rows outside `Tx`.
Wrong way: silent.
Not checked: whether "record" in `storage.md` covers the `games` row (the two non-`Tx` writes suggest it does not).

## T13
Verdict: MANY
Ways for the call: one way. All three Agents call through `LlmCallRecorder`:
- `src/application/agents/quantifier/utils/orchestration.rs:98` `match recorder.complete("quantifier", &prompt, call) {`
- `src/application/agents/options/utils/orchestration.rs:79` `match recorder.complete(AGENT_OPTIONS, prompt, call) {`
- `src/application/agents/memory/agent.rs:71` `let answer = self.recorder.complete_checked(`
Ways for retries:
- Two attempts: `quantifier/utils/orchestration.rs:94` `let max_attempts = 2;` (it retries on a failed call and on low confidence), and `options/utils/orchestration.rs:18` `const MAX_OPTIONS_ATTEMPTS: u32 = 2;` (it retries on a failed call and on zero parsed options).
- No retry: `memory/agent.rs:71` (one call).
Ways for a malformed answer:
- It becomes a fallback value with no error: `quantifier/utils/orchestration.rs:147` `"[Quantifier] All attempts failed, keeping the Room and the Characters present. Last error: {}",`, which returns an empty `QuantifierReading` with `Low` confidence.
- It becomes `Err(EngineError::Parse)`: `options/utils/orchestration.rs:57` `last_error = Some(EngineError::Parse(`.
- It becomes `Err(LlmFailure::…)` from a check function, recorded as a failed call: `memory/agent.rs:37` `return Err(LlmFailure::EmptyResponse {`.
Rule:
- For the call, prose: `tests/STRATEGY.md:58` `a box that records its model call through LlmCallRecorder has two cases`.
- Enforced, but it does not choose: guardrail rule 13 (`walker_rows.rs:61`), which lets only `job.rs` call the Agent hooks. The arch-lint row `agent-edge` → `storage` (`guardrails.md:40`).
- For retries and malformed answers: none found. `CONTEXT.md:158` `When it fails, the Job keeps that part of the previous Swipe state.` covers only state writers.
Wrong way: silent.
Not checked: whether the hook trait signature (`src/application/agents/trait_def.rs`) forces `Result` for every hook.

## T14
Verdict: MANY
Ways:
- Update the older code to match: `.agents/skills/chronicler-after-plan-workflow/SKILL.md:23` `Check to make sure that the code is consistent with any existing patterns or, if the new pattern is an improvement, that older code is updated to match.` The same sentence is at `.agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md:19`.
- Stop and recommend the refactor first: `AGENTS.md:345` `If you cannot find an easy way to build it naturally, stop your work ahead of time. Say so, and recommend the refactor that makes the whole thing clean.`
- Leave the older code as legacy: `tests/STRATEGY.md:64-69` (the legacy unit-test list "only shrinks", and a legacy test changes in place only for a mechanical change). Also `tests/STRATEGY.md:15` `MockBackend in legacy files`, and the quarantine `tests/http/requires_migration/` (`STRATEGY.md:17`).
- Raise a flag instead of changing it: `.agents/skills/chronicler-comment-fixer/SKILL.md:56` `Across files, or a design call: delete the comment and raise a reshape flag.` (this is for comments only).
Rule: none chooses. All are prose, and each applies in a different context (an after-plan skill, the root instructions, test rules).
Wrong way: silent.
Not checked: `docs/agents/*.md` and the wayfinder skill in full.

## T15
Verdict: MANY
Ways:
- Commit: `.agents/skills/simple-after-plan/SKILL.md:23` `4. Run the full gate once: python build.py. Then commit.` (Slice mode, which `simple-after-plan/SKILL.md:18` scopes as `Use when the plan or the owner asks for it: one commit of a multi-slice build, done by an implementer subagent.`).
- Do not commit without explicit approval: `AGENTS.md:406` `Don't commit without explicit approval.`
- The normal (non-slice) mode of the same skill has no commit step: `simple-after-plan/SKILL.md:7-14`.
Rule: none resolves the conflict. Both are prose. It is unclear whether "the owner asks for slice mode" counts as explicit approval to commit. No hook or check blocks a commit (the pre-commit hook only regenerates the indexes, `AGENTS.md:357`).
Wrong way: silent.
Not checked: whether the agent harness itself blocks commits.

## T16
Verdict: ONE (one way: change every reference. Only some missed places fail a check.)
Ways:
- Rename every occurrence. References to `command-form` (count per file):
  - The shell: `assets/index.html:118` `id="command-form"` (1).
  - Scripts: `assets/dashboard-action-area.js` (5), `assets/dashboard-screen.js` (2), `assets/dashboard-slash-menu.js` (2).
  - CSS: `assets/styles.css` (11).
  - Server render: `src/adapters/driving/http/layout/handlers/action_controls.rs:25` `r#"<button type="submit" id="submit-btn" form="command-form"{disabled}>{label}</button>"#` (2).
  - Tier-1 assertion: `tests/http/support/http_assertions.rs:204` `send_tag.contains(r#"form="command-form""#),` (3).
  - Browser tests: `tests/browser/dashboard.rs` (4) and 13 files under `tests/browser/stub/` (49 in total). Helpers `tests/test_utils/browser.rs`, `tests/test_utils/wait.rs` (1 each).
  - A guardrail test fixture: `tests/infrastructure/guardrails/screen_tests.rs:74` (1).
  - Specs: `docs/specs/browser_dashboard.md` (6), `docs/specs/dashboard.md` (2), `browser_screen.md` (1), `browser_slash_menu.md` (1). Reference doc: `docs/diataxis/reference/frontend/dashboard.md` (1).
Rule: `tests/STRATEGY.md:143-146` `A scenario names markup only as an element's id or class that the frontend or a browser test selects on. A change to that id or class breaks the client. **Check:** review-only.`
What tells you that you missed a place:
- The tier-1 test fails if the server render and `http_assertions.rs` disagree.
- The stub and full browser tiers (`python build.py browser`, part of the full gate) fail if the shell, the JS and the browser tests disagree.
- Nothing fails for a missed selector in `assets/styles.css`, or for a missed id in the specs or the reference doc.
Wrong way: test fails for the shell, the JS, the server render and the tests. Silent for CSS and docs.
Not checked: the `styles/` folder (a theme folder, `styles/Chronicler`) for compiled copies of the selector. The stub fixtures under `tests/test_utils/stub_fixtures/` have no hit.

## T17
Verdict: ONE
Ways:
- First try to make the code carry the reason with a rename. Write a short WHY comment only when the reason is a hidden constraint or a surprise:
  - `CODING_STANDARDS.md:18` `Never write comments that paraphrase what the code does. If the code isn't clear, rename the symbols rather than comment. Comments explain the WHY only when non-obvious: a hidden constraint, behavior that would surprise a reader.`
  - The same rule as a two-part test: `.agents/skills/chronicler-comment-fixer/SKILL.md:48-51` (`Keep a comment only when both hold: 1. Non-obvious ... 2. Not carried by the code.`).
- Many existing WHY comments follow this, for example `src/adapters/driven/storage/worlds.rs:174` `// World and map are one write: a failed map write must not leave a re-seeded world behind a stale map.`
Rule: prose only (two places that agree). Checks touch only the form of comments, not the decision:
- `long comment runs` warns at five or more lines (`tests/infrastructure/guardrails/style.rs:125`).
- `separator comments` warns (`style.rs:245`).
- `enum variant docs` requires variant docs (`tests/infrastructure/guardrails/enums.rs:119`).
One small difference: for a reason that a change across files could carry, the comment fixer says `delete the comment and raise a reshape flag` (`chronicler-comment-fixer/SKILL.md:56`). `CODING_STANDARDS.md` does not cover that case.
Wrong way: n/a (ONE).
Not checked: `CODING_STANDARDS.md:20` (no task references), which is a separate rule.
