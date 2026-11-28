# Nuance sites

Each site is a place where the codebase supports more than one reading, so the same agent can act in different ways. `PLAN.md` section 2 defines the terms, and section 7 defines the fields.

How to read this file:

- **Markers** are block ids of `classification.md`. A marker is a comment or an `allow` attribute that points at the site.
- A line that starts with `>` is a quote. `scripts/verify_quotes.py` checks that the text is on the cited line of the snapshot in `snapshot/src/`, or of the named file of the repository.
- Every reading is **inferred**. I read the code and found support for each reading. I did not test whether an agent in fact chooses it. Only a repeat probe can show that (`report.md`, section 7).
- **Exposure** says how an agent meets the site. High: a common task copies the pattern into new code. Medium: a narrower task that returns. Low: one local place.
- **Intended reading** is empty in every site. Only the user can fill it.
- A count such as "117 in 14 files" is a count of lines in the production files of the snapshot, with `*_tests.rs` and `src/test_support/` excluded, unless the sentence says otherwise.

The sites are in the order of their numbers, not of their rank. `report.md` has the rank.

---

## S01. A new `.expect()`: which suppression to add

**Markers (52):** A001, A003, A004, A006, A008 to A019, A021 to A023, P009, P085, P086, P087, P089 to P099, P101 to P118.

Two tools forbid `.expect()`: clippy (`clippy::expect_used`, denied in `src/lib.rs`) and arch-lint (`no-unwrap-expect`, in `arch-lint.toml`). Each tool has its own way to switch the rule off, and the code uses five combinations.

**Readings.** At a new `.expect()` call, an agent can do one of these:

- A. Put `#[allow(clippy::expect_used)]` on the function. This satisfies both tools, because arch-lint 0.4.3 accepts that attribute on a function (`arch-lint-rules-0.4.3/src/no_unwrap_expect.rs`, `visit_item_fn`).
- B. Put `// arch-lint: allow(no-unwrap-expect) reason="..."` above the call, and a clippy allow for the whole file.
- C. Put both A and B.
- D. Put only a clippy allow for the whole file, and name the file `test_*.rs`. arch-lint skips a file whose name starts with `test_` (`arch-lint-core-0.4.3/src/context.rs`, `detect_test_file`).
- E. Return an error and add no `.expect()`.

**Support.**

- A: three production files and `src/test_support/http.rs`.
  > `src/adapters/driving/http/utils/response.rs:8` #[allow(clippy::expect_used)]
- A with a reason in a doc comment: one file.
  > `src/application/agents/options/utils/parser.rs:9` #[allow(clippy::expect_used)]
- A without a reason: `src/application/prompting/sanitize.rs:7` covers four `.expect("valid regex")` calls. `parser.rs` wraps the same call in a helper function `compile`. So the same job, a constant regex, has two forms.
- B: 30 calls in three files of `src/test_support/` (`scripted_model.rs` 18, `fixtures.rs` 7, `context.rs` 5).
  > `src/test_support/context.rs:38` // arch-lint: allow(no-unwrap-expect) reason="test setup fixture panics on storage failure"
- C: one place.
  > `src/adapters/driven/storage/core.rs:132` #[allow(clippy::expect_used)]
  > `src/adapters/driven/storage/core.rs:134` // arch-lint: allow(no-unwrap-expect) reason="a fresh :memory: database cannot fail to open or migrate"
- D: `src/test_support/test_data_builder.rs` (4 calls) and `src/test_support/test_app_builder.rs` (2 calls) have no arch-lint line and no attribute on a function. `src/test_support/chat_completions_mock.rs` has both a file allow (line 6) and five function allows, where one of the two is enough for clippy.
- E: the rule itself.
  > `src/lib.rs:7` // No "should never happen" assumptions in production.

The root cause is that `src/test_support/` has no clear status. The `testing` feature is a default feature (`Cargo.toml`), so clippy and arch-lint both treat these files as production code, and the `cfg_attr(test, allow(...))` of `src/lib.rs` does not reach them.

**Exposure.** High. Every new fixture and every new fake meets this. The 30 arch-lint lines are 30 of the 207 plain comment lines in the production files.

**Candidate dispositions.**

- Remove: give `src/test_support/` one exemption in one place (an `exclude` entry in `arch-lint.toml`, and one `#![allow]` in `src/test_support/mod.rs`). Then delete the 30 arch-lint lines and the 14 attributes in `src/test_support/`.
- Enforce: for the production files, a guardrail that accepts only one form, for example the attribute on a helper function with a doc comment.
- State once: write the chosen form in `CODING_STANDARDS.md`.

**Intended reading:**

---

## S02. A fixture write that fails: ignore it or panic

**Markers (2):** P100, A020. The `reason` text of P087 to P096 supports the second reading.

**Readings.** In a new fixture, an agent can do one of these:

- A. Drop the result of the write with `let _ =`. The test's own assertions show the failure later.
- B. Call `.expect()` on the result, so the fixture panics at the failed write.

**Support.**

- A: a comment and an attribute for all of `src/test_support/`, and three calls in one file.
  > `src/test_support/mod.rs:3` // Fixtures deliberately ignore persistence results: their job is to arrange
  > `src/test_support/test_app_builder.rs:193` let _ = storage.save_settings(&self.settings);
- B: ten `.expect()` calls whose reason says the opposite.
  > `src/test_support/context.rs:38` // arch-lint: allow(no-unwrap-expect) reason="test setup fixture panics on storage failure"

So the module comment states a policy that 3 calls follow and 10 calls do not.

**Exposure.** Medium. Every new fixture meets it. A wrong choice costs time, not correctness: with reading A, a failed set-up shows as an unrelated assertion failure.

**Candidate dispositions.**

- Remove: choose B, change the three `let _ =` calls, and delete the comment and the attribute `#![allow(clippy::let_underscore_must_use)]`. Then the lint of `src/lib.rs` enforces B.
- State once: if A is intended, the ten `.expect()` calls are the exception, and the reason for each must say why.

**Intended reading:**

---

## S03. A new route for the active Game: inside the checked group or outside

**Markers (1):** D008.

One function, `game_bound_routes`, lists the routes that get the Game header check as a layer. Every other route is registered in `build_router`, with no check.

**Readings.** For a new handler that takes `CurrentGame`, an agent can do one of these:

- A. Register it in `game_bound_routes`, so the layer checks the Game header before the handler runs.
- B. Register it in `build_router` next to the routes of its feature. The `CurrentGame` extractor still gives it the Game.

**Support.**

- A: the doc comment, and 11 routes.
  > `src/adapters/driving/http/builders/router.rs:25` /// The routes whose handler acts on the active Game, or reads its busy state. One layer checks the Game
- B: two handlers take `CurrentGame` and are registered outside the group.
  > `src/adapters/driving/http/builders/router.rs:69` .route("/debug/state", get(debug::handlers::debug_state_handler))
  > `src/adapters/driving/http/builders/router.rs:74` .route("/changes", get(layout::handlers::changes_handler))
- B is silent for an optional extractor. The comment on the layer says why the check is a layer:
  > `src/adapters/driving/http/utils/request_layers.rs:37` /// turns a rejected `Option<CurrentGame>` into `None`, so such a handler would act on

The test for membership is a judgement: "acts on the active Game, or reads its busy state". `/debug/state` reads the active Game and is outside. I found no guardrail that names `game_bound_routes` or `refuse_stale_game` under `tests/infrastructure/`.

**Exposure.** High. Every new route meets it. A wrong choice is silent: the route works, and it acts on a Game that the page did not show.

**Candidate dispositions.**

- Enforce: a guardrail that fails when a handler with a `CurrentGame` parameter is registered outside `game_bound_routes`. The two existing routes need a decision first.
- Remove: make the check part of the type, so that a handler cannot get a `GameId` unless it is in the group.

**Intended reading:**

---

## S04. A new provider call: through the recorder or not

**Markers (2):** H002, P050.

**Readings.** For a new call to an LLM provider, an agent can do one of these:

- A. Call `LlmCallRecorder`, which saves every attempt as an LLM message.
- B. Build a provider and call `provider.complete` directly, so the call leaves no record.

**Support.**

- A: the narrator and both Agents.
  > `src/application/agents/options/utils/orchestration.rs:79` match recorder.complete(AGENT_OPTIONS, prompt, call) {
- B: the connection test, with a header comment that states it as a rule for that file.
  > `src/application/connection_test_service.rs:69` let (backend_name, model_name) = match provider.complete(

The rule "which calls are recorded" has no type and no guardrail. `tests/infrastructure/guardrails/walker_rows.rs` has no row for `provider.complete`. P050 adds a second local rule: a call that spends its whole token budget passes the connection test, and the same failure fails a Job.

**Exposure.** Medium. It is met when a new kind of model call is added (for example a memory Agent, or a second probe). A wrong choice is silent in both directions: a probe that is recorded moves the role health, and a real call that is not recorded is missing from the LLM record.

**Candidate dispositions.**

- Enforce: a call-site allowlist row in `walker_rows.rs`: `provider.complete` is called only in `llm_recorder.rs` and `connection_test_service.rs`. Then delete the header comment.
- Remove: give the connection test a provider type that the recorder cannot take.

**Intended reading:**

---

## S05. Data that an older version wrote: keep it readable or delete it

**Markers (20):** P013 to P031, D033.

**Readings.** For a change to the stored form of a record, an agent can do one of these:

- A. Write a migration step that converts the old rows, so no data is lost.
- B. Write a migration step that deletes the old rows.
- C. Keep the old stored key or the old value readable in the model code, with `#[serde(rename)]` or a branch for a "legacy row".
- D. Change the schema with no migration, because the rule says not to keep backward compatibility.

**Support.**

- D: the first rule of the coding standards.
  > `CODING_STANDARDS.md:5` Do not preserve backward compatibility unless the user asks for it.
- A: `src/adapters/driven/storage/utils/plumbing.rs` has 25 migration steps, and 23 of them keep the old rows. This file has 52 of the 207 plain comment lines.
- B: two steps.
  > `src/adapters/driven/storage/utils/plumbing.rs:671` exec("DELETE FROM games")?;
- C: old stored keys in the domain model, and two "legacy row" branches.
  > `src/domain/model/state/swipe_state.rs:22` #[serde(rename = "npc_encounter_log")]
  > `src/domain/model/settings.rs:319` /// [`Self::normalised_auto_check`]: a legacy row storing the inconsistent
- C also has a rule of its own, for forms:
  > `CODING_STANDARDS.md:9` HTTP form structs (`axum::extract::Form` payloads) must deserialize from partial urlencoded bodies. Mark fields a legacy poster may omit with `#[serde(default)]`. Encode checkbox groups as one boolean field per value.

The migration comments are history, not live rules. P018 says that nothing reads the per-game posture columns, and P020 brings the same columns back because the narration path reads them again.

**Exposure.** High. Every change to a stored record meets it. Reading A is the most work and gives the most comments, and it is the one the code shows most.

**Candidate dispositions.**

- State once: one sentence in `CODING_STANDARDS.md` that says what "backward compatibility" means for the database, for example "a schema change deletes the Games, and keeps settings, presets and Worlds".
- Remove: if old databases do not matter, replace the 25 steps with the current schema. That deletes the 52 comment lines and the `serde(rename)` keys.
- Enforce: a guardrail that fails on the word "legacy" and on a `serde(rename)` that differs from the field name in `src/domain/`.

**Intended reading:**

---

## S06. A checkbox field that is absent from a form

**Markers (3):** P042, P043, P047.

A browser sends a checkbox only when it is checked. So the handler cannot tell "unchecked" from "the form has no such field".

**Readings.** For a new boolean form field, an agent can read an absent value as one of these:

- A. `false`.
- B. "Not offered": use the default.
- C. "Not offered": keep the stored value.

**Support.** All three are in the code, and two of them are in one file, 33 lines apart.

- A: > `src/adapters/driving/http/worlds/handlers/worlds.rs:42` // Urlencoded checkbox: posts value="true" only when checked; an absent
- B: > `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:171` // Create forms render no checkboxes; both-false means "flags not
- C: > `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:205` // ignored. Both-false = flags absent — urlencoded checkboxes cannot

With B and C, a user who unchecks both boxes gets both modes back, and no message says so. P043 also says that the form sends a hidden `preset_type` input that the handler ignores.

**Exposure.** High. Every new checkbox meets it. The comment on A says "same grammar as the PresetForm flags", and the PresetForm handlers do not use reading A.

**Candidate dispositions.**

- Remove: send a hidden field with the value `false` before each checkbox, or one hidden field that says "this form offers the flags". Then absent means absent, and the three comments go.
- Enforce: one form type for a checkbox group, with the three states as an enum.

**Intended reading:**

---

## S07. A new piece of HTML: template, builder or `format!`

**Markers (2):** D010, D011.

**Readings.** For a new fragment of the page, an agent can do one of these:

- A. Write an Askama template (`#[derive(Template)]`).
- B. Write a function in `src/adapters/driving/http/builders/` that returns a `String`.
- C. Write `format!` with an HTML literal in the handler file.

**Support.**

- A: 24 templates in 7 files.
- B: `builders/headers.rs`, `builders/forms.rs`, `builders/presets.rs`.
- C: > `src/adapters/driving/http/layout/handlers/action_controls.rs:38` format!(
- Within A there are two ways to write an `<option>` list. The helper says so itself:
  > `src/adapters/driving/http/utils/template_helpers.rs:12` /// own option lists.
  > `src/adapters/driving/http/games/templates/games.rs:171` <option value="{{ p.key }}">{{ p.name }}</option>

Reading C carries a second risk. The control names an element id of the page shell (`form="autoplay-form"`, D010), and nothing checks that the shell has that id. Escaping also differs: Askama escapes by default, and `format!` does not.

**Exposure.** High. Every UI change meets it.

**Candidate dispositions.**

- Remove: move the `format!` controls and the builders to templates, and make the game templates use the `<option>` helper.
- Enforce: a guardrail that fails on an HTML tag in a string literal outside the template files. `tests/infrastructure/guardrails/mod.rs` already has a related rule: no post handler returns a plain `Html<String>`.

**Intended reading:**

---

## S08. Two places that must stay equal by hand

**Markers (8):** P003, P011, P033, P034, P035, P088, D009, D032. D013 is in S15.

Each marker is a comment that says "keep this equal to that". Nothing fails when the two differ.

| Marker | The first place | The second place |
|---|---|---|
| P033, P034 | The column list `WORLD_COLUMNS` in `src/adapters/driven/storage/worlds.rs` | The `params!` values of the insert and of the update, in column order |
| P011 | `ENTRY_COLUMNS` in `src/adapters/driven/storage/stories.rs` | `ENTRY_COLUMN_COUNT` and the positions that `story_row` reads |
| P035 | `DbWorld`, read by column name | `DbMap`, read by position |
| D009 | The preset lists of the posture picker | The field order of `GamePostureTemplate::from_game` |
| D032 | The table of Connection slots in `src/domain/model/settings.rs` | `scripts/validate_data.py` and `scripts/trial.py`, which read the same four fields |
| P003 | The answer of the mock provider | The output format that the seeded Options preset asks for |
| P088 | A preset id in the test fixture | The id that the default Interactive Fiction bundle selects |

**Readings.** For a new column or a new field, an agent can do one of these:

- A. Read the row by position and bind the values by position, and keep the order by hand.
- B. Read the row by column name.
- C. Derive both places from one list.

**Support.**

- A: `row.get(N)` with a number, 117 in 14 files.
  > `src/adapters/driven/storage/models/map.rs:15` id: row.get(0)?,
- B: `row.get("name")`, 13 in 1 file.
  > `src/adapters/driven/storage/models/world.rs:27` id: row.get("id")?,
- C, half done: the SQL text derives from the list, and the values do not.
  > `src/adapters/driven/storage/worlds.rs:197` let columns = WORLD_COLUMNS.join(", ");
  > `src/adapters/driven/storage/worlds.rs:196` // `params!` below binds the shared columns first, then `now`.

**Exposure.** High. Every new column meets it. A wrong order between two columns of the same type compiles and passes any test that does not read both columns back.

**Candidate dispositions.**

- Remove: choose one reader form for all rows. Reading by name removes the order rule, and the comments P011, P033, P034 and P035 go.
- Enforce: for the Python scripts, a test that reads the slot fields from the Rust table, or a generated file.
- Enforce: for P003 and P088, a test that feeds the mock answer to the parser of the seeded preset.

**Intended reading:**

---

## S09. A seed file against the database: who wins, and what a bad file does

**Markers (4):** P065, P068, D006, D024. P063 is in S10.

The boot reads seed files from `data/`. Each kind of record has its own answer to two questions.

| Kind | The record exists already | The seed file is malformed |
|---|---|---|
| World | The seed replaces it (`ON CONFLICT(key) DO UPDATE`) | A warning, and the boot goes on |
| Character | The database wins (`INSERT OR IGNORE`) | Not checked in this audit |
| Persona | The database wins (`INSERT OR IGNORE`) | Not checked in this audit |
| Settings | The database wins (insert only when absent) | The boot fails |
| Prompt preset | The database wins, except that a stored preset with four empty text fields is replaced, and `allowed_modes` is kept | A warning, and the file is skipped |

**Readings.** For a new kind of seeded record, or a new field of one, an agent can choose any cell of this table.

**Support.**

> `src/adapters/driven/storage/worlds.rs:217` "{insert} ON CONFLICT(key) DO UPDATE SET \
> `src/adapters/driven/storage/settings.rs:118` /// Insert the settings row only when it is absent — the boot seed, so after
> `src/bootstrap/run.rs:265` if !has_content {
> `src/bootstrap/run.rs:62` // Fatal on a malformed seed file. Runs before any reader of the settings
> `src/bootstrap/load.rs:106` "Failed to parse world manifest {}: {e}",

The names do not help. `seed_world` replaces, and `seed_character`, `seed_persona` and `seed_settings` do not.

**Exposure.** High for the boot code, which changes with every new kind of data. A wrong choice is visible only to a user: an edit in the dashboard is lost at the next boot, or an edit of a seed file has no effect.

**Candidate dispositions.**

- State once: one rule, for example "a seed is written only when the record is absent, and a malformed seed fails the boot". Then change the kinds that differ.
- Enforce: one seed function with the policy as a parameter of an enum type, as `SettingsWrite::OnlyIfAbsent` already does for settings.

**Intended reading:**

---

## S10. The same check in two places

**Markers (2):** P063, P069. P048 is a comment on the second filter of the Quantifier, and its class is `RESTATES`.

**Readings.** For a new validation, an agent can do one of these:

- A. Check at the place where the data enters, and trust it after that.
- B. Check again at each place that uses the data.

**Support.**

- B: `check_connection_slots` runs before the seed write, and again when the app graph is built. Each call has a comment with its own reason.
  > `src/bootstrap/load.rs:66` // Reject a dangling connection reference before writing anything: a file
  > `src/bootstrap/wiring.rs:141` // Fail fast on a dangling reference at boot: the resolvers would otherwise
- B: the Quantifier parser drops unknown Character ids (`src/application/agents/quantifier/utils/parser.rs:36`), and the orchestration drops them again.
  > `src/application/agents/quantifier/utils/orchestration.rs:172` // A Character the World does not know cannot be present.
- A: S13 shows the opposite choice: a preset id that did not change is not checked again.

**Exposure.** Medium. The second check is not wrong. Its cost is that neither place owns the rule, so a change to the rule must find both.

**Candidate dispositions.**

- Remove: make the check part of construction. A settings value that has passed the check has its own type, and the app graph takes only that type.
- State once: say which layer owns each rule.

**Intended reading:**

---

## S11. Failure safety that only a comment holds

**Markers (8):** P032, P045, P051, P054, P057, P066, P119, D020.

Each marker says "A comes before B, so a failed B leaves the state whole", or "these two writes land as one".

**Readings.** For an edit of one of these functions, or for a new function of the same kind, an agent can do one of these:

- A. Keep the order, and write a comment that gives the reason.
- B. Order the lines by what reads best, because nothing fails when the order changes.

This site is different from the others. The comment gives one reading, so a reader of that line has no doubt. The second reading is for an agent that writes a new function and has not read these lines.

**Support.**

> `src/application/games/catalogue.rs:59` // The pointer moves only after the create landed, so a failed create leaves the
> `src/application/generation/gate.rs:491` // The read goes before the remove, so a failed read leaves the Job running.
> `src/adapters/driven/storage/worlds.rs:174` // World and map are one write: a failed map write must not

I did not check which of the eight rules has a test with an injected failure. The storage layer has failure injection (`StorageCall`, `TxWrite`), so such a test is possible for each.

**Exposure.** Medium. The Game lifecycle and the gate change often.

**Candidate dispositions.**

- Enforce: for each rule, one test that injects the failure of B and asserts the state. Then delete the comment, because the test carries the rule. This is the "encode, then delete" rule of the Cursor `comment-sicko` agent.
- Remove: where A and B are two writes, put them in one unit, so the order does not matter.

**Intended reading:**

---

## S12. A form value that is absent or invalid: use a default or refuse

**Markers (1):** P044. P045 is in S11 and is three lines below it.

**Readings.** For a new request value, an agent can do one of these:

- A. Replace an absent or invalid value with a default, and go on.
- B. Answer `400` with a message.

**Support.** Both are in one handler, three lines apart.

- A: > `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:278` let mode = NarratorMode::parse_or_default(query.mode.as_deref().unwrap_or("novel"));
- B: > `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:281` // Answer `400` before any write so a rejected activation leaves settings
- A in numbers: `parse_or_default` 16 in 5 files, and `unwrap_or_default()` 44 in 22 files.
- B in numbers: `ApplicationError::validation(` 28 in 9 files, and `invalid_answer(` 7 in 4 files.

With reading A, a request with `mode=nvoel` activates the preset for Novel mode, and the answer does not say that the mode was replaced. P044 also shows a gap in the model: an Options preset carries mode flags that mean nothing for it, so the check needs `is_mode_tagged()`.

**Exposure.** High. Every new form field and every new query value meets it.

**Candidate dispositions.**

- Remove: make the request type hold the enum, so that serde refuses an invalid value before the handler runs. Then `parse_or_default` has no caller in the HTTP layer.
- State once: "a request value that does not parse is refused".
- Remove, for the Options preset: a preset type that has no mode flags.

**Intended reading:**

---

## S13. A preset id that points at nothing: prevented or handled

**Markers (3):** P052, D012, D022.

**Readings.** For a new reference to a preset, an agent can assume one of these:

- A. A reference always points at a preset, because the delete of a preset in use is refused. So no code handles a missing one.
- B. A reference can point at nothing, so every reader handles it.

**Support.**

- A: > `src/application/prompt_preset_service.rs:109` /// Options setting names as its default, and for a preset that a Game uses.
- B: > `src/application/games/catalogue.rs:199` // An unchanged id skips validation, so the form saves even when its stored
- B: `src/adapters/driving/http/view_models.rs:88-90` shows a stored selection "even when its preset is disallowed or gone".

The two do not exclude each other: a preset can become disallowed for a mode without a delete. But "gone" and "deleted" are states that reading A makes impossible.

**Exposure.** Medium. It is met with each new preset slot and each new picker.

**Candidate dispositions.**

- Remove: if A holds, delete the "stale or deleted" branches and the skip of the validation.
- State once: if B holds, say how a reference can lose its preset (a seed file that is removed, a database edit), and delete the refusal of the delete or keep it as a convenience.

**Intended reading:**

---

## S14. "Scenario": one name for two things

**Markers (1):** P062.

**Readings.** For the word "scenario" in code, a prompt or a doc, an agent can mean one of these:

- A. The Scenario of the glossary: a part of a World, the starting state of a new Game (`CONTEXT.md`).
- B. The `scenario` field of a Character card: a text about the Character.

**Support.**

- A: > `src/domain/model/scenario.rs:9` pub struct StartingScenario {
- B: > `src/domain/model/character.rs:30` pub scenario: String,
- The comment that separates them:
  > `src/application/prompting/assembler.rs:456` // The card field's own name, not the glossary's Scenario

`CODING_STANDARDS.md` asks for names that "map 1-to-1 with concepts in the `docs/`". The card field comes from the SillyTavern card format, so its name in the JSON file is external. Its name in the Rust struct is ours.

**Exposure.** Low. One comment, in one function.

**Candidate dispositions.**

- Remove: rename the Rust field (for example `card_scenario`) and keep the JSON key with `#[serde(rename)]`. Then the comment goes.
- State once: an entry in `CONTEXT.md` under Scenario, "not the `scenario` text of a Character card".

**Intended reading:**

---

## S15. A retry loop in each Agent

**Markers (1):** D013.

**Readings.** For a new Agent, or a change to the retry rule, an agent can do one of these:

- A. Copy the loop of the Options Agent (a named constant, the agent name as a constant).
- B. Copy the loop of the Quantifier (a local variable, the agent name as a string literal).
- C. Write no retry, as the narrator does.

**Support.**

> `src/application/agents/options/utils/orchestration.rs:18` const MAX_OPTIONS_ATTEMPTS: u32 = 2;
> `src/application/agents/quantifier/utils/orchestration.rs:94` let max_attempts = 2;
> `src/application/agents/quantifier/utils/orchestration.rs:98` match recorder.complete("quantifier", &prompt, call) {
> `src/application/agents/options/utils/orchestration.rs:79` match recorder.complete(AGENT_OPTIONS, prompt, call) {

The doc comment D013 says that the first loop is "mirroring" the second. The two retry on different conditions (a transport failure or zero parsed items, against low confidence).

**Exposure.** Medium. It is met with each new Agent, and with each change to the retry rule.

**Candidate dispositions.**

- Remove: one retry function that takes the condition as a parameter. Both Agents call it.
- State once: if the two loops are different on purpose, delete the word "mirroring".

**Intended reading:**

---

## S16. A refusal: `EngineError::Validation` or `ApplicationError`

**Markers (1):** H003.

**Readings.** For a new refusal of a user request in an application service, an agent can do one of these:

- A. Return `ApplicationError::validation(...)`.
- B. Return `EngineError::Validation(...)`, and let a caller convert it.

**Support.**

- A: 28 in 9 files.
- B: 12 in 6 files. The header of the settings service gives the reason for its use there:
  > `src/application/settings_service.rs:5` //! `EngineError::Validation` and convert at the boundary.
- The conversion runs in both directions. The HTTP layer converts an `ApplicationError` back to an `EngineError` at 15 places in 6 files.
  > `src/adapters/driving/http/app_state.rs:100` .map_err(ApplicationError::into_engine_error)?;

**Exposure.** High. Every new refusal meets it. The two types give different answers to the user only if a handler treats them differently, which I did not check.

**Candidate dispositions.**

- Remove: one error type for a refusal across the storage closure and the service. The storage closure can return a generic error type.
- Enforce: a walker row that bans `EngineError::Validation(` in `src/application/`.

**Intended reading:**

---

## S17. Test doubles: two LLM fakes, and two ways to make a Game

**Markers (2):** H005, D037.

**Readings.** In a new test, an agent can do one of these:

- A. Use `ScriptedModel`, which fails the test on a call that the test did not script.
- B. Use `MockBackend`, which answers every call.
- And: make the Game with the create unit, or write a Game row with `seed_game_row`.

**Support.**

- `tests/STRATEGY.md` gives the rule by tier: unit tests use `MockBackend`, and tier-1 tests use `ScriptedModel`.
- The code does not follow the tier rule in both directions. `ScriptedModel` is used in 4 unit-test files under `src/`, and `MockBackend` in 2 test files under `tests/http/`.
- `seed_game_row` is used in 16 test files, and the create unit in 6. The doc comment gives a judgement as the test:
  > `src/test_support/fixtures.rs:481` /// A Game row a test only needs to write into. The row lands whole and off any

**Exposure.** Medium. Every new test meets it. This site is outside the scope of the pilot (tests), and the markers are in `src/test_support/`.

**Candidate dispositions.**

- Enforce: a guardrail that fails on `MockBackend` under `tests/http/` and on `ScriptedModel` in `*_tests.rs`, after a decision about the six files.
- State once: nothing to add. The rule exists, and the code differs.

**Intended reading:**

---

## S18. A match arm that cannot run

**Markers (1):** P056.

**Readings.** For a match arm that the design makes impossible, an agent can do one of these:

- A. Return a normal value, with a comment that says "Unreachable".
- B. Call `unreachable!()`.

**Support.**

- A: > `src/application/generation/gate.rs:366` // Unreachable: the loop accepts one Job at a time.
- B: > `src/adapters/driven/text_check/harper_text_checker.rs:78` TextCheckMode::Disabled => unreachable!(),

`src/lib.rs` denies `clippy::panic`, with the reason "No explicit panics in production". That lint does not cover `unreachable!()`, so B passes the build.

**Exposure.** Low. Two places.

**Candidate dispositions.**

- Remove: change the type so the arm does not exist. In `gate.rs`, the holder of an Autoplay run between two Jobs can be its own variant.
- Enforce: add `clippy::unreachable` to the lint list of `src/lib.rs`, if A is intended.

**Intended reading:**

---

## S19. A suppression marker that no tool reads

**Markers (1):** P041.

> `src/adapters/driving/http/debug/handlers/debug.rs:41` // arch-lint: debug-direct — intentional exemption, see the hexagonal architecture docs.

The line has the form of an arch-lint directive. The text `debug-direct` is in no other file of `src/`, `tests/`, `scripts/`, `docs/diataxis/` or `arch-lint.toml`. So it switches nothing off.

**Readings.** For a handler that must reach past the application services, an agent can do one of these:

- A. Copy the marker, and believe that it grants an exemption.
- B. Add a method to an application service.

**Support.** A: the line above. B: the scope rule `server` to `storage` in `arch-lint.toml`, with the message "Use ApplicationService instead".

**Exposure.** Low. One place. The cost is that the line teaches a marker that does not exist.

**Candidate dispositions.**

- Remove: delete the line. If the handler breaks no rule, it needs no exemption. If it breaks one, the rule must fail.

**Intended reading:**

---

## S20. Other suppressions of a lint or a guardrail

**Markers (6):** A002, A005, A007, A024, D002, D003.

Each one is a rule with a local exception. None is copied often.

| Marker | The rule | The exception | The second reading |
|---|---|---|---|
| A005 | `clippy.toml`: at most 7 arguments, "Forces AI to use builder patterns or structs" | `src/application/prompting/assembler.rs:123` allows more | At eight arguments, add the attribute, or make a struct |
| A007, A024 | `src/lib.rs`: no `println!` in library code | `src/bootstrap/mod.rs` and `src/utils/cli.rs` allow it for the whole file | A new module of the boot can print, or must log |
| A002 | Unused variables are an error | `src/adapters/driven/storage/core.rs:216` allows one, for a parameter that only the `testing` feature reads | Allow, or name the parameter with `_` under `cfg` |
| D002, D003 | Every enum variant has a doc comment | The tag `[TRIVIAL_ENUM]` exempts an enum (19 uses in 13 files) | For a new enum, write the docs, or add the tag |

Found on the way, with no marker: `CODING_STANDARDS.md:13` says that every file in `src/` has a `//!` header, and names two exceptions. `src/lib.rs` and `src/main.rs` have a plain `//` header. The guardrail exempts them (`MODULE_DOC_EXEMPTIONS` in `tests/infrastructure/guardrails/structure.rs`), and the rule text does not.

**Exposure.** Low for each. `[TRIVIAL_ENUM]` is the one that returns: the guardrail offers two ways to pass, and gives no test for "trivial".

**Candidate dispositions.**

- Enforce: for `[TRIVIAL_ENUM]`, a test that the guardrail can apply, for example "no variant has fields".
- State once: add `lib.rs` and `main.rs` to the exception list of `CODING_STANDARDS.md:13`.

**Intended reading:**

---

## S21. A JSON column: how its type is shown, and where it is parsed

**Markers (13):** T001 to T013.

A storage model holds a JSON column as a `String`. The real type is in a comment at the end of the line.

**Readings.** For a new JSON column, an agent can do one of these:

- A. Name the field as the column, and add a `// JSON: <type>` comment.
- B. Name the field with the suffix `_json`, with no comment.
- And for the parse: in a method of the model, in a mapper file, or in the storage file that runs the query.

**Support.**

- A: 13 fields in 6 model files.
  > `src/adapters/driven/storage/models/character.rs:20` pub inventory: String,     // JSON: Vec<String>
- B: `failure_json`, `state_json`, `maker_json`, `message_type_json`, `kind_json`.
  > `src/adapters/driven/storage/models/swipe.rs:13` pub state_json: String,
- Parse in the model: 14 calls in 6 files.
  > `src/adapters/driven/storage/models/character.rs:50` let inventory: Vec<String> = serde_json::from_str(&self.inventory)
- Parse in a mapper: 6 calls in 1 file.
  > `src/adapters/driven/storage/mappers/message.rs:39` state: serde_json::from_str(&db_swipe.state_json)?,
- Parse in the storage file: 6 calls in 3 files.
  > `src/adapters/driven/storage/docks.rs:38` offered: serde_json::from_str(&row.0)?,

**Exposure.** High. Every new stored field of a list or a struct type meets it.

**Candidate dispositions.**

- Remove: a wrapper type, for example `JsonColumn<T>`, that implements the SQLite read and write. The field type then carries the real type, the 13 comments go, and the parse has one place.
- State once: choose the suffix or the comment.

**Intended reading:**

---

## S22. Test hooks in the production crate

**Markers (6):** P058, P064, P070, P071, D015, D017.

The `testing` feature is a default feature, so code for tests is part of the normal build.

**Readings.** When a test needs a hook into production code, an agent can do one of these:

- A. Add the hook to the production code under the `testing` feature, which is always on.
- B. Add the hook under `#[cfg(test)]`, so only unit tests see it.
- C. Pass a test double through a port or a constructor, and add no hook.
- D. Read an environment variable.

**Support.**

- A: > `src/application/autoplay/pause.rs:21` /// Built into production because the `testing` feature is a default one; with no
- A: `cfg(feature = "testing")` is in 8 production files, with 11 uses in `src/adapters/driven/storage/core.rs`.
- A: the bootstrap file holds a second wiring function for tests, `build_app_graph_for_tests`, under the feature. It calls `src/test_support/`.
  > `src/bootstrap/wiring.rs:179` let recorder = crate::test_support::make_test_recorder_with_storage(
- C: the `LlmProvider` port, with `ScriptedModel` behind it.
- D: > `src/bootstrap/logging.rs:14` if std::env::var("CHRONICLER_LOG_CONSOLE").is_ok() {

**Exposure.** Medium. It is met when a tier-1 test needs to hold or to watch a step. This is the root cause of S01: because the test code is production code for the lints, each `.expect()` in it needs a suppression.

**Candidate dispositions.**

- State once: say what the `testing` feature is for, and whether the packaged binary has it. `build.py` has no `--no-default-features`, so I infer that the packaged binary has it.
- Remove: move `src/test_support/` to a crate of its own, which the lints treat as test code.

**Intended reading:**

---

## S23. Code that runs under a lock

**Markers (4):** P010, D004, D005, D016.

**Readings.** For new code inside a storage unit or inside a function that the gate calls under its lock, an agent can do one of these:

- A. Call any `Storage` method or gate method that the code needs.
- B. Call nothing that takes the same lock, and pass the needed values in.

**Support.**

- B is a rule in a comment:
  > `src/adapters/driven/storage/transaction.rs:50` /// The closure makes no `Storage` call, which would wait on the backend mutex
  > `src/application/autoplay/driver.rs:108` /// The gate runs it under its lock, so it takes no `self`: it reads only the end
- A: nothing forbids it. A closure can capture an `Arc<Storage>`. D016 uses a type for half of the rule (the function takes no `self`), and D004 uses none.

A wrong choice is a deadlock, which a test shows only when it runs that path.

**Exposure.** Medium. It is met with each new write step of a Job.

**Candidate dispositions.**

- Enforce: a walker row that fails on a `Storage` method call inside a closure that is passed to `transaction`. The `verify-gate` skill model-checks the gate, and I did not check whether it covers this rule.
- Remove: give the closure a type that cannot capture a `Storage`.

**Intended reading:**
