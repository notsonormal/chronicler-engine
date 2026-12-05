# Unfinished migrations (snapshot-2)

All paths and line numbers are of `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/`, written without the prefix. All searches ran with `rg` inside the snapshot. "Excl. tests" means the count leaves out `*_tests.rs` and `src/test_support/`; each section says which counts do.

Method note (known): I ran the marker-word search (item 1) over `src tests scripts build.py` and the root docs and `.agents/skills/`. The marker search is:
`rg -in '\b(legacy|deprecated|obsolete|for now|temporary|temporarily|no longer|formerly|renamed|used to|migrate|migration|transitional|compat|compatibility|TODO|FIXME|HACK|quarantine|requires_migration)\b' src tests build.py AGENTS.md CODING_STANDARDS.md CONTEXT.md ENVIRONMENT.md README.md PRODUCT.md`
Most hits are plain history (the word "renamed" in rename-Game tests, "no longer the last Message" in answer text, SQL migration messages). I kept the hits that sit next to code of an old way. They became the sections below.

---

## 1. A unit test file: seam contract / `domain/model/` / the legacy list

Status: known
Met by: an agent adds `src/**/*_tests.rs` tests for a new or changed module.

- Old way: a `_tests.rs` file on `LEGACY_UNIT_TEST_FILES`.
  - Place: `tests/infrastructure/guardrails/unit_test_allowlist.rs:7` `pub const LEGACY_UNIT_TEST_FILES: &[&str] = &[`
  - Count: 74 entries, of which 15 are under `domain/model/` (that prefix is allowed anyway). Search: `awk '/LEGACY_UNIT_TEST_FILES: /,/^\];/' tests/infrastructure/guardrails/unit_test_allowlist.rs | rg -c '^\s+"'` gives 74; the same awk output piped to `rg -c 'domain/model/'` gives 15. All 74 entries name an existing file (loop `[ -f src/$f ]` printed no MISSING).
- New way: a seam-contract file (`SEAM_CONTRACT_FILES`, 7 entries, `unit_test_allowlist.rs:87`) with `// CASE <id>: ...` tags.
  - Count: `rg -n '^\s*// CASE [A-Za-z0-9_.-]+:' src tests -N | wc -l` gives 217 tags. Total unit test files: `find src -name '*_tests.rs' | wc -l` gives 92.
- Evidence that one replaces the other: "The list holds the `src/**/*_tests.rs` files that are older than this rule. It only shrinks." (`tests/STRATEGY.md:65-66`) and "An entry goes when the file's tests move under the one rule" (`unit_test_allowlist.rs:5`).
- Rule found: yes. A guardrail fails a `_tests.rs` file with a test that is on none of the three places (`unit_test_allowlist.rs:181-247`, run by `tests/infrastructure/guardrails/mod.rs:738`). It also fails a stale entry (`:188-196`). A file with `CASE` tags that is not on the seam list fails too. `tests/STRATEGY.md:64-69` says a legacy test changes in place for a mechanical change and moves for a behaviour change.
- Wrong choice: a new `_tests.rs` file that is on no list fails the guardrails binary. Adding tests to an existing legacy file passes silently (the list holds files, not test counts, `unit_test_allowlist.rs:6`).
- Note: the migration is a ratchet that is enforced. A rule chooses.

## 2. An HTTP test: tagged test in `tests/http/` or untagged in `tests/http/requires_migration/`

Status: known
Met by: an agent adds an HTTP end-to-end test.

- Old way: `tests/http/requires_migration/` (untagged, quarantine).
  - Place: `tests/http/mod.rs:40` `mod requires_migration;`
  - Count: 67 tests in 9 files. Search: `rg '#\[(tokio::)?test' tests/http/requires_migration | wc -l` gives 67. Pin: `scripts/validate_feature_spec.py:84` `REQUIRES_MIGRATION_TEST_COUNT = 67`.
- New way: tests in `tests/http/*.rs` tagged with `// [spec] SCENARIO: X.Y`.
  - Count: `rg -c '#\[(tokio::)?test' tests/http --glob '!requires_migration/**' | awk -F: '{s+=$2;n++}END{print s, n}'` gives 471 tests in 40 files.
- Evidence: "`tests/http/requires_migration/` is the legacy quarantine: untagged by design, count-pinned ... (the count may only go down)" (`scripts/validate_feature_spec.py:11-13`); "legacy tests that wait for a spec, untagged, with size pinned" (`tests/STRATEGY.md:17`).
- Rule found: yes. `spec-coverage` fails an untagged test outside the quarantine, and fails when the quarantine count differs from the pin (`tests/STRATEGY.md:273-275`; `scripts/validate_feature_spec.py:353-357`: "New tests must carry SCENARIO tags").
- Wrong choice: build fails (the pin). Note: the script says "exceeded" (`:355`), and STRATEGY.md:273 says "differs from its pin". I did not check whether a lower count fails; inferred from `ratchet_exceeded = quarantine > REQUIRES_MIGRATION_TEST_COUNT` (`:307`) that only a higher count fails.
- Note: a rule chooses.

## 3. The LLM fake of a test: `ScriptedModel` or `MockBackend`

Status: known
Met by: an agent writes a test that needs a model answer.

- Old way: `MockBackend` (lenient provider).
  - Place: `src/adapters/driven/llm/providers/mock.rs:14` `pub struct MockBackend {`
  - Count: `rg -o '\bMockBackend\b' src tests | wc -l` gives 55 hits in 13 files. Of these, in `_tests.rs` files: `mock_tests.rs` 17, `llm_recorder_tests.rs` 12, `orchestration_tests.rs` 5, `connection_test_service_tests.rs` 4, `runner_tests.rs` 2, `wiring_tests.rs` 1 (all six files are on `LEGACY_UNIT_TEST_FILES`). Production: `src/bootstrap/wiring.rs` 3 (`:38` is the runtime provider of `LlmBackendType::Mock`). Outside the legacy files: `tests/http/settings_connection_form.rs` 3 hits and `tests/http/settings.rs` 2 hits (for example `settings.rs:935` `Arc::new(MockBackend::new().with_fail()) as Arc<dyn LlmProvider>`).
- New way: `ScriptedModel`.
  - Place: `src/test_support/scripted_model.rs:96` `pub struct ScriptedModel {`
  - Count: `rg -o '\bScriptedModel\b' src tests | wc -l` gives 340 hits in 32 files (excl. nothing; `scripted_model.rs` itself has 12).
- Evidence: "LLM (`ScriptedModel`, or `MockBackend` in legacy files)" (`tests/STRATEGY.md:15`); "`MockBackend` stays the lenient runtime provider of `LlmBackendType::Mock`" (`src/test_support/scripted_model.rs:8`); `tests/STRATEGY.md:16` names `ScriptedModel` for `tests/http/`.
- Rule found: partly. STRATEGY.md names the fake per tier. No guardrail forbids `MockBackend` in a new test. Search: `rg -n 'ScriptedModel|MockBackend' tests/infrastructure` gave no hit. The two `tests/http` files above use `MockBackend` against the table at `STRATEGY.md:16`: 2 files, 5 hits.
- Wrong choice: silent (a lenient mock answers an unscripted call; `ScriptedModel` fails the test on it, `scripted_model.rs:3-6`).
- Note: a third fake exists, `ChatCompletionsMock` (`src/test_support/chat_completions_mock.rs:25`), for provider HTTP tests. I did not count it.

## 4. A fresh in-memory `Storage` in a test: four helpers that build the same thing

Status: known
Met by: an agent writes a storage, unit or HTTP test that needs a `Storage`.

- Form A: `Storage::new_in_memory()`
  - Place: `src/adapters/driven/storage/core.rs:133` `pub fn new_in_memory() -> Self {`
  - Count: `rg -o 'Storage::new_in_memory\(' src tests -N | wc -l` gives 151 in 30 files: 134 in `src/**/*_tests.rs`, 0 in other `src`, 17 in `tests/` (`tests/storage/world_storage.rs` 16, `preset_storage.rs` 1).
- Form B: `empty_sqlite_storage()`. The body is the same: `DbPool::new(":memory:")` then `Storage::new_sqlite(pool)`.
  - Place: `src/test_support/fixtures.rs:550` `pub fn empty_sqlite_storage() -> Storage {`
  - Count: `rg -o 'empty_sqlite_storage\(' src tests -N | wc -l` gives 145 (one is the definition) in 34 files: 138 in `tests/` (`tests/http` and `tests/storage`), 5 in `src/**/*_tests.rs`, 2 in `src/test_support/`.
- Form C: `sqlite_storage()`, the same with a seeded games row.
  - Place: `src/test_support/fixtures.rs:449` `pub fn sqlite_storage() -> Result<Storage, crate::error::EngineError> {`
  - Count: `rg -oP '(?<![a-z_])sqlite_storage\(' src tests -N | wc -l` gives 23 (one is the definition) in 8 files.
- Form D: `create_test_storage(game_id)`, the same with a seeded games row for a chosen id.
  - Place: `tests/helpers/fixtures.rs:7` `pub fn create_test_storage(game_id: u64) -> Storage {`
  - Count: `rg -o 'create_test_storage\(' tests src -N | wc -l` gives 14 (one is the definition) in 4 files.
- Form E: raw `DbPool::new(":memory:")` + `Storage::new_sqlite(pool)` in the test. `rg -o 'Storage::new_sqlite\(' src tests -N | wc -l` gives 35 in 10 files (`rg -l`), of which 3 are inside the helpers above and 1 is `src/bootstrap/run.rs:52` (production). The most repeated are `src/bootstrap/run_tests.rs` 19, `tests/storage/story_storage.rs` 4, `tests/storage/preset_storage.rs` 3.
- Rule found: partly. `docs/diataxis/reference/coding_standards/integration_test_standards.md:49-54` says Pattern 3 uses `create_test_storage(game_id)` and "a case that needs no seeded row uses `test_support::empty_sqlite_storage()`". It does not name `Storage::new_in_memory()`, which `tests/storage/world_storage.rs` uses 16 times (lines 140, 174, ...). Search: `rg -n 'new_in_memory|empty_sqlite_storage' tests/STRATEGY.md tests/AGENTS.md CODING_STANDARDS.md AGENTS.md docs/diataxis/reference/coding_standards` gave only the two lines of `integration_test_standards.md` (54 and 141), both for `empty_sqlite_storage`.
- Wrong choice: silent.
- Visible reason (inferred from counts): `src` unit tests use form A (134 of 139 uses in `src/**/*_tests.rs`), `tests/` binaries use form B (138 of 155). The split is not stated anywhere I found.

## 5. The key of a Character in stored and posted data: `characters` or `npcs` (the old word)

Status: known
Met by: an agent adds a field that names Characters in a World file, a Swipe state, or a Quantifier answer.

- Old way: the stored or posted key still says `npc`.
  - Place: `src/domain/model/state/event_record.rs:10` `#[serde(rename = "npc_id")]`; also `scene_state.rs:10` `#[serde(rename = "npcs_in_area")]`, `swipe_state.rs:21` `#[serde(rename = "npc_encounter_log")]`, `trigger.rs:52` `#[serde(rename = "npcs")]`, and the SQL column `plumbing.rs:82` `npc_encounter_log TEXT NOT NULL,`.
  - Count: `rg -n -i 'npc' src --glob '!*_tests.rs'` gives 15 lines in 7 files (`rg -l -i 'npc' src --glob '!*_tests.rs' | wc -l` gives 7), of which 2 are the SQL replace of migration v31 (`plumbing.rs:735`).
- Old-name readers (aliases): `src/domain/model/scenario.rs:18` `#[serde(default, rename = "characters", alias = "npcs")]`; `src/application/agents/quantifier/utils/parser.rs:14` `#[serde(default, alias = "npcs_in_room")]`; `scripts/validate_data.py:40` `return scenario.get("characters", scenario.get("npcs", []))`. Total: 2 serde aliases and 1 Python reader.
- New way: the key says `characters` (World files): `rg -c '"characters"' data` gives 3 files; `rg -c '"npcs"' data` gives 0 files.
- Evidence that the new word replaces the old: "The World files key them `characters`; older ones use `npcs`." (`scenario.rs:17`); "Older World files use the key `npcs`, which the engine still reads." (`data/schemas/world.schema.json:46`); `CONTEXT.md:39` "_Avoid_: NPC" and `CONTEXT.md:166` "_Avoid_: ... NPCs in the area". Migration v31 renamed `available_npc_ids` to `available_character_ids` in stored presets (`plumbing.rs:729-737`).
- Evidence for the other side: the doc comments "The stored key is `npcs_in_area`." (`scene_state.rs:9`), "The stored key is `npc_id`." (`event_record.rs:9`), "The stored key is `npcs`." (`trigger.rs:51`). The code keeps the old name on purpose in 4 stored keys. The one-off migrations (v31) renamed a different stored word.
- Rule found: partly. `CODING_STANDARDS.md:5` says "Do not preserve backward compatibility unless the user asks for it." The 3 aliases and the 4 renames keep old names. The glossary says to avoid the word NPC but names no stored-key rule. Search: `rg -n -i 'npc' CONTEXT.md AGENTS.md CODING_STANDARDS.md` gave only the two `_Avoid_` lines.
- Wrong choice: silent for a new key. A rename of a stored key (`npc_*`) without a migration fails `tests/storage/story_storage.rs:969-978`, which stores the old key JSON (inferred from the lines; I did not run it).
- Note: no World file under `data/` uses `npcs` (0 files), so the alias serves files outside the repo.

## 6. The record of a sent LLM request: `raw_request_json` (new) or the two prompt columns (old)

Status: known
Met by: an agent reads or writes an `LlmMessage`, or reads stored model calls (a dashboard view, a trial script).

- Old way: columns `system_prompt` and `user_prompt`.
  - Place: `src/adapters/driven/storage/utils/plumbing.rs:126` `system_prompt TEXT NOT NULL,` and `:127` `user_prompt TEXT NOT NULL,`.
  - Count: `rg -o '\b(system_prompt|user_prompt)\b' src --glob '!*_tests.rs' -N | wc -l` gives 52, but most are unrelated names (`build_system_prompt` etc.). On `LlmMessage`: the struct fields (`src/domain/model/llm_message.rs:15-16`), the DB model (`models/llm_message.rs:9-10`), the two mappers (`mappers/llm_message.rs:25-26,43-44`), the INSERT and 2 SELECTs (`llm_messages.rs:21-29,59,87`), and the fallback read `llm_message.rs:47-48`. Both writers write empty strings: `src/application/llm_recorder.rs:119-120` and `src/application/ports/llm_provider.rs:60-61`. Non-empty values appear only in tests and fixtures (for example `tests/storage/llm_message_storage.rs:23` `system_prompt: "system prompt".to_string(),`).
- New way: `raw_request_json` holds `messages`.
  - Place: `src/domain/model/llm_message.rs:27` `pub fn sent_parts(&self) -> Vec<PromptPart> {`, which reads the JSON first.
  - Count: `rg -c 'raw_request_json' src --glob '!*_tests.rs'` gives 16 files.
- Evidence: "A row from before `raw_request_json` holds two columns in its place" (`llm_message.rs:25`); "`raw_request_json` is the one record of what was sent: a new row writes no `system_prompt` and no `user_prompt`." (`ports/llm_provider.rs:52-53`); "An old row holds the two prompt columns and no more ... A new row leaves the columns empty" (`scripts/trial.py:821-824`); a second reader at `scripts/trial.py:923` "An old row holds the history in `<ConversationHistory>` of its one user text."
- Rule found: none. Search: `rg -n 'system_prompt|user_prompt' CODING_STANDARDS.md AGENTS.md tests/STRATEGY.md tests/AGENTS.md` (not run for the docs tree).  `CODING_STANDARDS.md:5` says not to keep backward compatibility.
- Wrong choice: silent. A new write that fills the columns would still read, because `sent_parts` prefers the JSON.
- Note: three places read the old shape (1 in `src`, 2 in `scripts/trial.py`); no code writes it.

## 7. A legacy duplicate-name or inconsistent-row guard (read-side tolerance of old stored data)

Status: known
Met by: an agent adds a uniqueness or consistency rule to a stored record.

- Form A: a scan instead of a `UNIQUE` constraint, so old duplicates still open. `src/adapters/driven/storage/presets.rs:67-69` "The check is a scan, not a `UNIQUE` constraint, so a legacy database that already holds duplicates still opens." Test: `tests/storage/preset_storage.rs:636` "a legacy database may hold duplicate names; the raw insert must succeed".
- Form B: a read rule that fixes an inconsistent row: `src/domain/model/settings.rs:319` "a legacy row storing the inconsistent pair (`mode: Disabled` with `enable_auto_check: true`) still reads false". Count of callers: `rg -n 'normalised_auto_check' src tests` gives 4 lines, all in `settings.rs`.
- Form C: a SQL migration that rewrites old rows (`plumbing.rs`, 25 `if due(N)` steps from 9 to 34; `rg -o 'if due\((\d+)\)' src/adapters/driven/storage/utils/plumbing.rs`).
- Rule found: `CODING_STANDARDS.md:5` "Do not preserve backward compatibility unless the user asks for it." Forms A, B and section 5 and 6 keep old data readable. I found no sentence that says when a read-side tolerance replaces a migration.
- Wrong choice: silent.

## 8. A grandfathered list that names files that no longer exist (no stale check)

Status: known
Met by: an agent adds a file with a top-level free function.

- Place: `tests/infrastructure/guardrails/free_fn.rs:20-22`
  `// TODO: This is a grandfathered list of files. Do not any add any others to this list.`
  `const PATH_EXEMPT_PATHS: &[&str] = &[`
- Size: 5 entries. Check: `for f in application/generation/slot.rs application/pipeline/spawn.rs application/prompting/prompt_merge.rs application/prompting/sanitize.rs application/prompting/token_budget.rs; do ls src/$f; done` found 3 files; `application/generation/slot.rs` and `application/pipeline/spawn.rs` do not exist. (Neither is in the structure index of `AGENTS.md`.)
- Evidence of intent: "The plan is to eventually get rid of them, only keeping `main.rs`." (`free_fn.rs:21`).
- Rule found: yes for new entries (the TODO sentence). No check fails a stale entry here. The unit-test list does have one (`unit_test_allowlist.rs:188-196`). Search: `rg -n 'PATH_EXEMPT_PATHS' tests` gives `free_fn.rs:22` and `:43` only (one definition, one read).
- Wrong choice: silent. A stale entry would free the path name for a new file.
- Note: this is the only `TODO` in `src` and `tests` outside strings (search item 1: `rg -in '\bTODO\b' src tests` printed one line, plus the `clippy::todo` lint at `src/lib.rs:12`).

## 9. A suppression of `expect`/`unwrap`: `#[allow(clippy::...)]` or `// arch-lint: allow(no-unwrap-expect)`

Status: known
Met by: an agent writes a test helper or an infallible `expect` in a file under `src/`.

- Form A: clippy attribute only. `src/application/prompting/sanitize.rs:7` `#[allow(clippy::expect_used)]`. Count: `rg -o 'allow\(clippy::(expect_used|unwrap_used)\)' src -N | wc -l` gives 18 in 11 files (`rg -l` gives 11; this counts `#![allow]` module attributes and `#[allow]` on items). In production files without a marker: `sanitize.rs`, `adapters/driving/http/utils/response.rs:8`, `agents/options/utils/parser.rs:9`.
- Form B: clippy attribute plus a line marker for arch-lint. `src/adapters/driven/storage/core.rs:132-134` `#[allow(clippy::expect_used)]` and `// arch-lint: allow(no-unwrap-expect) reason="a fresh :memory: database cannot fail to open or migrate"`. Count of the markers: `rg -o 'arch-lint: allow\([a-z-]+\)' src tests -N | wc -l` gives 31 in 4 files (`scripted_model.rs` 18, `fixtures.rs` 7, `context.rs` 5, `core.rs` 1). The three files of `test_support` also carry the module attribute (`fixtures.rs:2-3`, `context.rs:2`, `scripted_model.rs:9`).
- Rule found: none. Search: `rg -n -i 'arch-lint|allow\(' CODING_STANDARDS.md AGENTS.md tests/AGENTS.md` gave only the `architecture.rs` index line. `arch-lint.toml` excludes `*_tests.rs` (`:14`) and sets `allow_in_tests = true`; it does not mention `src/test_support/`.
- Wrong choice: I do not know. Production files with form A only (3 files) exist next to form B in the same crate. Whether arch-lint flags form A files I did not check; I did not run the tool.

## 10. Dead or one-caller helpers next to the builders that replaced them (candidate, weak)

Status: inferred (from counts)
Met by: an agent builds test data (a World, a map, a Character).

- Old way: fixtures with 0 or 1 caller. `src/test_support/fixtures.rs:324` `pub fn create_test_world() -> WorldCard {` (0 calls: `rg -n '\bcreate_test_world\(' src tests` printed only the definition); `fixtures.rs:310` `pub fn hero() -> CharacterSheet {` (0 calls); `create_test_world_with_scenario` and `create_test_map` 1 call each, both in `tests/helpers/storage_ext.rs:25-26`; `shopkeeper_character` 1 call (`game_rules_tests.rs:672`).
- New way: `TestDataBuilder` (`src/test_support/test_data_builder.rs:12`). Count: `rg -o 'TestDataBuilder' src tests -N | wc -l` gives 55 in 16 files. `TestAppBuilder`: 353 in 48 files.
- Evidence one replaces the other: none, inferred from counts.
- Rule found: none.
- Wrong choice: silent.

## 11. Dead exemption entries in doc-checking scripts: checked and not dead

Status: known
- `old-docs` is listed in `scripts/validate_docs.py:175,197` and `scripts/vale_lint.py:53`. The folder is not in the snapshot (`ls docs` shows `agents diataxis external_applications specs`). `docs/agents/issue-tracker.md:27` says an implemented plan "moves to `old-docs/archived-plans/`". So the entry has a stated owner. I did not check whether the folder exists in the live repository.
- `_PILOT_NOTES.md` (`scripts/validate_docs.py:192`) names a file that is not in the snapshot (`find . -name '_PILOT_NOTES.md'` printed nothing). Inferred: dead. No doc says what creates it.

---

## One form (searched, only one way found)

- Old `// CASE` forms in seam tests: finished. Old forms `//! CASE` and `// CASE:` count 0 (`rg -n '^\s*//! CASE' src tests` and `rg -n '^\s*// CASE: ' src tests` both 0), the new form 217, and `scripts/validate_seam_cases.py:73-79` fails on the old forms.
- `[DOC: ...]` anchors: the suffix form (`— section "..."`) count 0 against 231 path-only anchors (`rg -o '\[DOC: [^]]*\]' src tests`). `scripts/validate_docs.py:163-165` calls the suffix form legacy and does not match it.
- Cargo features: `Cargo.toml` has `default = ["testing"]`, `diagnostics`, `testing = ["diagnostics"]`. The one `cfg(not(feature))` pair is `src/domain/model/utils/game_rules.rs:223-241` (`assert_state_consistency` real versus no-op). No second path for the same job other than that pair. All other `cfg(feature = "testing")` gates (about 25 lines in 10 files) only hide test hooks.
- `#[deprecated]`: `rg -n '#\[deprecated' src tests` printed nothing. `#[ignore]`: `rg -c '#\[ignore' src tests` matches 14 lines; the real attributes are the 3 in `tests/llm/flow_llm_tests.rs`, and the rest are docs and guardrail test strings. `tests/infrastructure/guardrails/test_hygiene.rs:10` rejects `#[ignore]` elsewhere.
- Migration step guard: `plumbing.rs` uses `if due(N)` for every step from 9 to 34 (25 blocks; v10 and v11 share one block). Inside steps, `column_exists` guards 50 times. Only one style of version gate.
- The Options output parser accepts three shapes (`<suggestion>` tags, a numbered list, `Suggestion N:`). Stated reason at `src/application/agents/options/utils/parser.rs:2` ("accepts both seeded prompt shapes"). Not an unfinished migration.
- `settle-guard-exempt` marker: 3 uses outside the guardrail (`tests/browser/prompt_presets.rs:68`, `tests/browser/autoplay.rs:59`, and the doc line `tests/STRATEGY.md:225`), and the guardrail reads it (`tests/infrastructure/guardrails/structure.rs:287`). Not dead.
- `DRAFT_CONTROL_EXCEPTIONS` (`screen.rs:563`, 1 row) and `HTML_ANSWER_ALLOWED` (`answer_words.rs:113`, 2 rows) carry a reason per row; the first says a row fails when its file no longer renders the control (`screen.rs:553-555`).
- `WIREDAPP_SCOPE_ALLOWLIST_PREFIXES` (`layers.rs:5`, 3 prefixes) and `MODULE_DOC_EXEMPTIONS` (`structure.rs:8`, 3 entries): permanent scope rules, not marked as temporary.
- Storage getters: `get_X` returns `Option`, `require_X` returns the error. Both exist for world (`worlds.rs:84,121`; 26 and 7 non-test calls), game (`games.rs:105,129`; 18 and 22) and persona (`personas.rs:28,48`; 5 and 5). Presets have only `get_preset` (`presets.rs:38`; 46 calls). `get_world_by_id` has 2 calls next to `get_world` 26. Counts: `rg -o '\bNAME\(' src tests -N --glob '!*_tests.rs' | wc -l`. No doc says when to take which; I did not look at how the 46 `get_preset` callers handle None. This is a two-form job (Option versus error) but not a migration, so I did not write a full section.

## Not checked

- `docs/` was not searched for marker words (the brief limits the search to `src tests scripts build.py`, the root rule docs and `.agents/skills/`). Only `docs/diataxis/reference/coding_standards/integration_test_standards.md` was read, for the storage rule.
- Item 3 beyond the lists above: I counted the callers of the `pub fn` of `src/adapters/driven/storage/` (excluding `models/`) and of the main `src/test_support/` helpers. I did not do the same for every function of `src/application/`; I looked only at `ApplicationError` (`validation` 28 calls, the other two have 0 direct path calls).
- `.agents/skills/` has `chronicler-after-plan-workflow` and `chronicler-after-plan-workflow-plus-review`, two skill folders whose text overlaps (marker lines `SKILL.md:13` and `:16`). I did not read them for which one is current.
- I did not run `build.py` or any test, so every "fails" in the Wrong choice lines comes from reading the guardrail code, except where I wrote otherwise.
- `data/`, `assets/` and `styles/` were not searched for old names (only `data` for the `npcs` key).
