# Forms of test jobs (group "tests")

Copy searched: `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/`. All paths and lines are copy paths. All searches ran with `rg` inside the copy.
"Unit" means `src/**/*_tests.rs` (92 files, 1105 test fns: `rg -c '^\s*#\[(tokio::)?test' src -g '*_tests.rs'`).
Tier 1 is `tests/http/` (471 test fns). Tier 2 is `tests/browser/stub/` (30 `#[tokio::test]` runners, 206 `check_*` fns). Tier 3 is `tests/browser/*.rs` (14 test fns in 6 files). Storage tier is `tests/storage/` (134 test fns).
Rule docs read in full: `tests/STRATEGY.md`, `tests/AGENTS.md`, `CODING_STANDARDS.md` (Testing is 3 lines), `docs/diataxis/reference/coding_standards/integration_test_standards.md`.
Guardrail files read: `tests/infrastructure/guardrails/{unit_test_allowlist,test_hygiene}.rs`, `scripts/validate_seam_cases.py` (header), `scripts/validate_feature_spec.py` (header, pins).

---

## 1. A new test: unit test in a legacy `_tests.rs` file, a seam contract, a tier-1 HTTP test, a storage test, or a browser test

Status: known (counts) / inferred (the "same kind of behaviour" overlap)
Met by: any task that adds a test for behaviour that already has tests at more than one tier.

- Form A: add to a unit file on the legacy list (74 files, 800 test fns).
  - Place: `tests/infrastructure/guardrails/unit_test_allowlist.rs:8` `    "adapters/driven/llm/providers/mock_tests.rs",`
  - Count: 74 files, 800 tests (search: `awk` over `LEGACY_UNIT_TEST_FILES` in `unit_test_allowlist.rs` gives 74 paths; `xargs rg -c '^\s*#\[(tokio::)?test|^\s*#\[rstest'` over them gives 800). 22 of the unit files sit in `src/adapters/driving/http/` (195 tests: `rg -c '^\s*#\[(tokio::)?test' src/adapters/driving -g '*_tests.rs'`).
- Form B: add to a seam-contract unit file with a `CASE` tag (7 files, 173 tests).
  - Place: `src/application/narration/narrator_tests.rs:255` `// CASE narrator-posture-macros: the narrator hands the resolved perspective and tense of its values to the prompt.`
  - Count: 7 files (`SEAM_CONTRACT_FILES`, `unit_test_allowlist.rs:~91`), 173 tests.
- Form C: add a tier-1 HTTP test with a SCENARIO tag.
  - Place: `tests/http/games_fragment.rs:18` `async fn test_games_fragment_renders_posture_controls_http() {`
  - Count: 471 tests in 40 files (search: `rg -c '^\s*#\[(tokio::)?test|^\s*#\[rstest' tests/http`), of which 67 are untagged quarantine tests in `tests/http/requires_migration/` (9 files).
- Form D: add a driven-adapter test in `tests/storage/`.
  - Place: `tests/storage/story_storage.rs:22` `fn new_game(name: &str) -> NewGame {` (file of 33 tests)
  - Count: 134 tests in 7 files. The older storage unit tests (140 tests in 11 files, all on the legacy list) hold the same kind of behaviour: `src/adapters/driven/storage/games_tests.rs:4` `fn seed_game(storage: &Storage, world_name: &str, world_key: &str, name: &str) -> u64 {` (search: `rg -c '^\s*#\[(tokio::)?test' src/adapters/driven/storage -g '*_tests.rs'`).
- Form E: add a stub-browser (tier 2) or full-stack browser (tier 3) test.
  - Place: tier 2 `tests/browser/stub/worlds.rs:167` `#[tokio::test]`; tier 3 `tests/browser/worlds.rs:9` `#[tokio::test]`
  - Count: tier 2: 30 runners / 206 `check_*` fns in 27 files (`rg -c 'async fn check_' tests/browser/stub`); tier 3: 14 tests in 6 files.

Rule found: yes, partly.
- `tests/STRATEGY.md` "The tiers" table, "The one rule" (unit tests: seam contract, `domain/model/` pure function, or legacy list) and "The UI placement rule" (three questions; "If two tiers fit, use the lower one").
- Enforced: `tests/infrastructure/guardrails/unit_test_allowlist.rs` `check_unit_test_allowlist` fails a NEW unit-test FILE outside the three places, and fails a stale list entry. `scripts/validate_seam_cases.py` fails an untagged test in a file that carries a `CASE` tag.
- Not enforced (STRATEGY says "Check: review-only"): the UI placement rule; "one behaviour has one test within a tier"; the entry-point clause of a seam contract.
- Gap (known): the legacy list holds files, not test counts (`unit_test_allowlist.rs:6` comment: "The list holds files, not test counts"). A new test inside an existing legacy file passes every check. STRATEGY says only "a legacy test whose behaviour breaks moves to its seam contract or its scenario".
Wrong choice: silent for a new test in a legacy file or a wrong UI tier. A new unit-test file outside the one rule: a test fails (guardrails binary).
Note: the same behaviour (for example the games fragment) has tests in `src/adapters/driving/http/games/handlers/games_tests.rs` (legacy unit) and `tests/http/games_fragment.rs` (tier 1).

---

## 2. A fake for the LLM: `ScriptedModel`, `MockBackend`, a hand-written `LlmProvider`, `ChatCompletionsMock`, or a mock connection over HTTP

Status: known
Met by: a new test of any code that makes a model call.

- Form A: `ScriptedModel` (strict, scripted, holdable).
  - Place: `tests/http/actions.rs:37` `ScriptedModel::new().turn("You see a small wooden room."),`
  - Count: tier 1: 24 files (`rg -l ScriptedModel tests/http`), 198 `ScriptedModel::` uses (`rg -c 'ScriptedModel::' tests/http`). Unit: 4 files, all seam contracts (`narrator_tests.rs`, `agent_tests.rs` of quantifier, memory, options) (`rg -c ScriptedModel src -g '*_tests.rs'`). Total lines incl. definition: 337 (`rg -c ScriptedModel src tests`).
- Form B: `MockBackend` (lenient runtime provider of `LlmBackendType::Mock`).
  - Place: `src/application/llm_recorder_tests.rs:207` `let provider = Arc::new(MockBackend::new().with_fail());`
  - Count: unit: 6 files (`llm_recorder_tests`, `agents/runner_tests`, `connection_test_service_tests`, `bootstrap/wiring_tests`, `quantifier/utils/orchestration_tests`, `providers/mock_tests`), all on the legacy list. Tier 1: 2 files, 3 sites (`tests/http/settings.rs:935` `Arc::new(MockBackend::new().with_fail()) as Arc<dyn LlmProvider>`, `tests/http/settings_connection_form.rs:615` and `:733`). Search: `rg -n MockBackend src tests`.
- Form C: a hand-written `impl LlmProvider for <Struct>` local to a test file.
  - Place: `src/application/llm_recorder_tests.rs:22` `impl LlmProvider for BodyFailureProvider {`
  - Count: 7 impls in 3 unit files (`orchestration_tests.rs:115,135,152,169,386`; `llm_recorder_tests.rs:22`; `connection_test_service_tests.rs:39`) (search: `rg -n 'impl LlmProvider for' src tests`). All 3 files are on the legacy list.
- Form D: `ChatCompletionsMock` (a local HTTP endpoint for provider/transport tests).
  - Place: `src/adapters/driven/llm/transport/utils/request_tests.rs:52` `let endpoint = ChatCompletionsMock::start();`
  - Count: 2 files, both seam contracts (39 uses: 27 in `chat_completions_tests.rs`, 12 in `request_tests.rs`) (search: `rg -n 'ChatCompletionsMock::' src -g '*_tests.rs'`).
- Form E: browser tiers: engine server with a Mock connection added over HTTP (`TestServer::new_with_mock`), and `SilentModel` (a local listener that never answers) for a held run.
  - Place: `tests/test_utils/browser.rs:119` `let _server = TestServer::new_with_mock(port, world, persona).await;`; `tests/browser/autoplay.rs:80` `let silent_model = inject_silent_narrator(port).await;`
  - Count: `with_test_page` in 6 tier-3 files; `inject_silent_narrator` in 1 browser file (search: `rg -c 'new_with_mock|with_test_page' tests/browser tests/test_utils`; `rg -n 'SilentModel|inject_silent_narrator' tests`).
- Form F: real provider (`tests/llm/`, `#[ignore]`).
  - Place: `tests/llm/flow_llm_tests.rs:60` `let _server = TestServer::new(port, TEST_WORLD, TEST_PERSONA).await;`
  - Count: 3 tests in 1 file.

Rule found: yes, in prose only. `tests/STRATEGY.md:15` (tier table): Unit fakes the LLM with "`ScriptedModel`, or `MockBackend` in legacy files"; tier 1 fakes with "`ScriptedModel`, one script entry per call". `integration_test_standards.md` "7 — The scripted model": "`MockBackend` is the lenient runtime provider that the browser tier and dev runs use." No guardrail or script checks it (search: `rg -n 'ScriptedModel|MockBackend|scripted' tests/infrastructure scripts` found only an unrelated Python fake).
Breaks the rule (known): 2 tier-1 files use `MockBackend` (3 sites, all in connection-test provider factories). All 6 unit files with `MockBackend` and all 3 with hand-written providers are on the legacy list, so the unit rule is followed.
Wrong choice: silent. `MockBackend` is lenient: an unscripted call passes where `ScriptedModel` fails the test.

---

## 3. A Game in a test: builder default seeding, `seed_game_row`, the catalogue create, `POST /games`, or a raw SQL row

Status: known
Met by: any new test that needs a Game row.

- Form A: the app builder seeds a Game (`TestDataBuilder::seed_into` then opening Narration) and the test reads it with `active_game_of`.
  - Place: `tests/http/games_fragment.rs:234` `let app = TestAppBuilder::default_app();`
  - Count: `default_app()` 94 uses in 15 files; `default_test()` 205 uses in 33 files; `active_game_of(` 166 uses in tier 1 (search: `rg -c 'default_app\(\)' tests/http`, `rg -c 'default_test\(\)' tests/http`, `rg -c 'active_game_of' tests/http`). Plus the `app_with_*` helpers in `tests/http/support/app_wiring.rs`: 164 uses in 21 files (`rg -c 'app_with_\w+\(' tests/http -g '!**/support/**'`).
- Form B: direct row seed `seed_game_row(&storage, &test_new_game(..))`.
  - Place: `tests/http/games_create.rs:42` `let initial_game_id = chronicler_engine::test_support::seed_game_row(`
  - Count: 32 uses in 18 files overall (`rg -c 'seed_game_row\(' src tests -g '*.rs'`): tests/http non-support 9 uses in 6 files, tests/http/support 2, tests/storage 16 in 5 files, unit 3 in 3 files, plus `test_data_builder.rs:180` (inside form A).
- Form C: the production catalogue create `GameCatalogue::create_game`.
  - Place: `src/adapters/driving/http/games/handlers/games_tests.rs:29` `.create_game("test", "test_player")`
  - Count: 31 uses in 2 unit files (`games_tests.rs`, `application/games/catalogue_tests.rs`) and 2 uses in 1 tier-1 file (`tests/http/worlds.rs:366`) (search: `rg -c '\.create_game\(' src -g '*_tests.rs'`; `rg -c '\.create_game\(' tests`).
- Form D: the production HTTP create, `POST /games`.
  - Place: `tests/http/narrator_mode.rs:42` `let resp = post_form(&app, "/games", "world_key=if_world&persona_key=test_player").await;`
  - Count: 4 direct `post_form(.., "/games", ..)` in 3 files (`rg -n 'post_form\([^,]+, *"/games"' tests`) plus the helper `create_game_from` (`tests/http/support/http_fixtures.rs:45`), 7 call sites in 6 files, and 2 local wrappers (`tests/http/options.rs:52 async fn create_game`, `tests/http/settings.rs:1104 async fn create_the_game`).
- Form E: fixed-id raw SQL row for the storage tier (`create_test_storage(id)` → `seed_default_game_row`, an `INSERT INTO games`).
  - Place: `tests/storage/preset_storage.rs:608` `let storage = create_test_storage(1);`
  - Count: `create_test_storage(` 13 uses in 3 files in `tests/storage`; `seed_default_game_row` 5 uses in 2 files; `sqlite_storage()` (Game id 1 pre-seeded) 23 uses in 8 files (search: `rg -c 'create_test_storage\(' tests`; `rg -c '\bsqlite_storage\(\)' src tests`).
- Form F: a test-local helper that wraps one of the above.
  - Place: `tests/storage/story_storage.rs:22` `fn new_game(name: &str) -> NewGame {`
  - Count: 5 local `new_game` helpers (4 storage files + `src/domain/model/game_tests.rs:58` which builds the struct by hand), 1 `create_game` wrapper (`tests/storage/transaction_storage.rs:28`), 1 `seed_game` (`src/adapters/driven/storage/games_tests.rs:4`).

Rule found: partial. `integration_test_standards.md` "Cross-cutting 6 — Which harness" picks the harness by what the test needs (service method or Job → wired `TestAppBuilder`; `Storage` method → `create_test_storage`/`empty_sqlite_storage`; router-only → `default_app()`). The doc comment of `seed_game_row` (`src/test_support/fixtures.rs:~480`) says: "A Game row a test only needs to write into". `tests/STRATEGY.md` says "A test may seed state through `Storage` and fixtures". Nothing says when to use the catalogue or `POST /games` instead of a seed. No guardrail (search: `rg -n 'seed_game_row|create_game' tests/infrastructure scripts` found nothing).
Wrong choice: silent. A seeded Game holds no opening Narration (`fixtures.rs` doc comment); the builder's seeding adds one; the production create adds its own. Tests that read the story see different starts. (inferred from the doc comment and `test_app_builder.rs:122` `seed_opening`.)

---

## 4. Assert on HTML: substring `contains`, a helper in `http_assertions.rs`/`html.rs`, a regex, a whole-string `assert_eq!`, or a live DOM (browser)

Status: known
Met by: any test of a fragment, screen part or template.

- Form A: `assert!(html.contains("..."))` / negated.
  - Place: `tests/http/story_log.rs:134` `body.contains("Message not found"),`
  - Count: tier 1: 668 `contains(` lines in 40 files (includes non-HTML strings), 105 single-line `assert!(..contains(` in 12 files, 231 negated (`rg -c 'contains\(' tests/http`; `rg -c '!.*\.contains\(' tests/http`). Unit: 613 lines in 43 files (`rg -c 'contains\(' src -g '*_tests.rs'`).
- Form B: a shared assertion or slice helper.
  - Place: `tests/http/support/http_assertions.rs:43` `pub fn assert_option_selected(html: &str, value: &str, msg: &str) {` (itself a `contains`). Others: `card_html_slice`, `panel_section_html_slice`, `part_of_screen` (`tests/test_utils/html.rs:12,29,43`), `opening_tag_of_id`, `assert_action_controls`.
  - Count: 49 uses in 14 files (search: `rg -c 'assert_option_selected|assert_story_log_ends_with_message|opening_tag_of_id|card_html_slice|part_of_screen|panel_section_html_slice|preset_card_html_slice' tests`).
- Form C: regex over the markup.
  - Place: `tests/http/support/http_requests.rs:183` `let last = Regex::new(r#"data-id="(\d+)""#)`
  - Count: 1 site in tier 1 support. The other 39 `Regex::new` lines under `tests/` are in guardrail files that scan templates (`tests/infrastructure/guardrails/screen.rs`, `answer_words.rs`) (search: `rg -c 'Regex::new|regex::' tests`). Unit tests: 0.
- Form D: whole-string `assert_eq!` on rendered output.
  - Place: `src/adapters/driving/http/templates_tests.rs:508` `assert_eq!(output, "<p>Plain text without quotes.</p>\n");`
  - Count: unit 39 lines in 6 files (`rg -c 'assert_eq!\(html|assert_eq!\(body|assert_eq!\(rendered|assert_eq!\(output' src -g '*_tests.rs'`; 3 of the 6 files are not HTML: llm transport, plumbing). Tier 1: 1 (`tests/http/worlds.rs:135` `assert_eq!(body, "", "a saved posture answers nothing");`).
- Form E: live DOM through Playwright locators/selectors (tiers 2 and 3).
  - Place: `tests/browser/stub/story_log_edit.rs:28` `page.locator(".log-entry.narration .text")`
  - Count: 221 `locator(` lines in 32 files (`rg -c 'locator\(' tests/browser tests/test_utils`); 540 lines of `locator(|query_selector|.evaluate|eval_on|wait_for_selector` in 39 files. Browser tests also use `contains(` 79 lines in 22 files.
- Not found (known): no DOM parser crate (`rg 'scraper|kuchiki|html5ever|Selector::parse' Cargo.toml src tests` → none), no snapshot crate (`rg -w 'insta|assert_snapshot|expect_test' src tests` → none).

Rule found: none for the form. `tests/STRATEGY.md` "Domain outcome" says a rendered fragment is a domain outcome and "Markup. A scenario names markup only as an element's `id` or `class`" (review-only). `integration_test_standards.md` "9 — XSS regression" keeps escaping assertions. No guardrail chooses a form.
Wrong choice: silent. A `contains` on a long attribute string breaks at any attribute reorder; a helper hides which substring is asserted. (inferred)

---

## 5. A fixture or builder: `src/test_support/`, `tests/http/support/`, `tests/test_utils/`, `tests/helpers/`, or a local helper in the test file

Status: known (counts) / inferred (duplicates by name only)
Met by: any new test that needs a Connection, a Swipe, a World, an AgentConfig, a NewGame or a Character.

- Form A: shared library fixture in `src/test_support/` (compiled in the lib by the default `testing` feature).
  - Place: `src/test_support/fixtures.rs:457` `pub fn test_new_game(`
  - Count: 37 `pub fn` in `src/test_support/` (`rg -c '^pub (async )?fn ' src/test_support`).
- Form B: tier-1 support in `tests/http/support/`.
  - Place: `tests/http/support/http_fixtures.rs:26` `pub fn mock_connection(id: &str, model: &str) -> LlmConnection {`
  - Count: 61 `pub fn` (`rg -c '^pub (async )?fn ' tests/http/support`).
- Form C: `tests/test_utils/` (server, browser, wait, stub server) and `tests/helpers/fixtures.rs` (storage binary): 145 and 1 `pub fn` (`rg -c '^\s*pub (async )?fn ' tests/test_utils`; `tests/helpers`).
- Form D: a private helper in the test file.
  - Place: `src/application/settings_service_tests.rs:12` `fn mock_connection(id: &str, name: &str) -> LlmConnection {`
  - Count (approximate: top-level `fn` minus test attributes, search: `rg -c '^(async )?fn '` minus `rg -c '^#\[(tokio::)?test|^#\[rstest'`): 181 in unit files, 160 in tests/http (excl support), 31 in tests/storage.
  - Same-named local copies (search: `rg -l "^(pub )?(async )?fn <name>\b" src tests -g '*_tests.rs' -g 'tests/**'`):
    - `mock_connection`: 4 unit files (`settings_tests.rs:35` of http handlers, `bootstrap/wiring_tests.rs:31`, `settings_service_tests.rs:12`, `connection_test_service_tests.rs:20`) next to the shared `tests/http/support/http_fixtures.rs:26` and `src/test_support/fixtures.rs:40 test_connection`.
    - `new_game`: 5 files (4 in `tests/storage/`, 1 in `src/domain/model/game_tests.rs:58`), each a wrapper over the shared `test_new_game` except the last.
    - `swipe(text)`: 4 files (`tail_tests.rs`, `message_tests.rs`, `generation_tests.rs`, `tests/storage/story_storage.rs:45`), next to shared `dummy_swipe` (`fixtures.rs:621`). `state_in`: 3 files.
    - `config() -> AgentConfig`: 3 agent test files. `single_mock_settings`: 2 tier-1 files (`settings.rs:922`, `settings_connection_form.rs:24`). `always_on_world`: 2 files (`options.rs:34`, `autoplay/run.rs:309`). `make_character`: local in `game_rules_tests.rs:121` next to shared `src/test_support/quantifier.rs:22`.

Rule found: partial. `integration_test_standards.md` Pattern 1–3 and Cross-cutting 6 name which shared harness to use; `tests/STRATEGY.md` tier table labels `tests/http/support/` "request builders, seeding fixtures, HTML assertions, app wiring", `tests/helpers/` "storage fixtures shared by the `storage` binary", `tests/test_utils/` "server, browser, … helpers". Nothing states when a helper must move from a test file into a shared place (search: `rg -n -i 'duplicate|shared helper|promote|move.*helper' tests/STRATEGY.md tests/AGENTS.md CODING_STANDARDS.md docs/diataxis/reference/coding_standards/` → none). No guardrail on duplicate helper names (`rg -n 'test_support|helper' tests/infrastructure/guardrails/*.rs` shows only location/layer rules).
Wrong choice: silent.
Note: `tests/helpers/` holds one function; `tests/http/support/` is not reachable from other binaries, so tier-1 fixtures cannot be shared with unit or storage tests (inferred from the binary layout in `Cargo.toml`).

---

## 6. Inject a failure: `Storage::with_failure`, `with_test_failures()` handle, `set_write`, scripted model `.failed`, `MockBackend::with_fail*`, hand-written failing provider, `ChatCompletionsMock::failing`

Status: known
Met by: a test that checks a refusal, a banner or a recorded failure.

- Form A: `Storage::with_failure(StorageCall, TestOverride)` at construction.
  - Place: `tests/http/settings.rs:282` `let storage = Arc::new(empty_sqlite_storage().with_failure(`
  - Count: 20 uses in 12 files (`rg -c '\.with_failure\(' src tests -g '*.rs'`); tier 1: 12 in 8 files; unit: 5 in 2 files; storage: 3 in 2 files.
- Form B: `with_test_failures()` handle that sets and clears a failure mid-test.
  - Place: `tests/http/games_config.rs:16` `let (storage, failures) = empty_sqlite_storage().with_test_failures();`
  - Count: 55 uses in 22 files (`rg -c 'with_test_failures\(\)' src tests -g '*.rs'`); tier 1: 23 in 9 files; unit: 27 in 10 files; storage: 5 in 3 files.
- Form B2: the same handle, per-write: `failures.set_write(TxWrite, TestOverride)`.
  - Place: `tests/http/changes.rs:576` `failures.set_write(`
  - Count: 14 uses in 8 files (`rg -c '\.set_write\(' src tests -g '*.rs'`).
- Form C: `ScriptedModel` entry that fails: `.failed(Role::X)` (also `.empty(`, `.cut_off(`).
  - Place: `tests/http/story_memory.rs:503` `.failed(Role::StoryMemory)`
  - Count: 42 uses in 15 files for `.failed(Role`; 4 in 4 files for `.empty/.cut_off(Role` (search: `rg -c '\.failed\(Role' src tests`).
- Form D: `MockBackend::new().with_fail()` / `with_fail_first_n` / `with_trigger_narration_fail` / `with_empty_response`.
  - Place: `src/application/llm_recorder_tests.rs:250` `let provider = Arc::new(MockBackend::new().with_fail_first_n(1));`
  - Count: 13 uses in 6 files (`rg -c 'with_fail\(|with_fail_first_n|with_trigger_narration_fail' src tests`).
- Form E: hand-written failing `LlmProvider` (`BodyFailureProvider`, `ErrBackend`, `SpentBudgetProvider`): 7 impls in 3 files (see job 2).
- Form F: a failing HTTP endpoint.
  - Place: `src/adapters/driven/llm/providers/chat_completions_tests.rs:809` `let endpoint = ChatCompletionsMock::failing("500 Internal Server Error", r#"{"erro…`
  - Count: 1 use (`rg -c 'ChatCompletionsMock::failing' src tests`).
- Form G: a stored failure state seeded through the builder: `TestAppBuilder::failure(GenerationFailure)` → `set_game_failure` (`src/test_support/test_app_builder.rs:68`). 4 uses in 2 files (`rg -c '\.failure\(' src/test_support tests/http`). This is a seeded state, not an injected error.

Rule found: yes. `tests/AGENTS.md:42` "Inject a storage failure → `Storage::with_failure` + `TestOverride::internal`, exemplar `tests/http/settings.rs`"; `tests/STRATEGY.md:57` seam contracts use `Storage::with_failure` with `TestOverride::internal`; `integration_test_standards.md` Pattern 5 says `with_test_failures()` is for "set and clear a failure in the middle of a test", and that `TestOverride::internal` vs `TestOverride::config` "map to different `EngineError` arms" (84 uses of the two; `internal` 69 in 27 files, `config` 15 in 10 files). The model-failure forms (C–F) have no stated rule except the per-tier fake choice of job 2.
Wrong choice: silent (a test that sets a failure after the point it matters still passes).
Note: the choice between A and B has a stated reason (mid-test set/clear); `set_write` (B2) is mentioned in no doc (`rg -n set_write tests/*.md docs` → none, known).

---

## 7. Wait for a Job or a background task: `wait_settled`, `wait_for_jobs`, `wait_idle`, `wait_for_jobs_running_at_most`, a polling `sleep` loop, `ScriptedModel` hold waits, or browser settle/wait helpers

Status: known
Met by: a new tier-1 test that starts a Job, or a new browser test.

- Form A: `wait_settled(&state, ms)` (waits for the holder to go, then checks no unscripted call).
  - Place: `tests/http/actions.rs:42` `assert!(wait_settled(&state, 2000).await, "action should complete");`
  - Count: 250 uses in 25 files (`rg -c 'wait_settled\(' tests src -g '*.rs'`). Doc comment `tests/http/support/http_requests.rs:~223`: "Every tier-1 test whose Job runs an analysis ends here."
- Form B: `wait_for_jobs(&state, ms)` (waits on `JobTasks` handles).
  - Place: `tests/http/races.rs:237` `assert!(wait_for_jobs(&state, 2000).await, "both Jobs should end");`
  - Count: 26 uses in 10 files (`rg -c 'wait_for_jobs\(' tests src`). Doc comment: used after a stop or reset, "while the Job's thread lives on".
- Form B2: `wait_for_jobs_running_at_most(&state, limit, ms)`: 4 uses in 2 files (`tests/http/autoplay/run.rs:972`).
- Form C: `wait_idle(&state, ms)` (holder only, no stray-call check).
  - Place: `tests/http/races.rs:239` `wait_idle(&state, 2000).await,`
  - Count: 5 call sites in 2 files outside the definition (`rg -n 'wait_idle\(' tests/http -g '!**/support/**'`).
- Form D: `ScriptedModel::hold` waits: `wait_started` / `wait_taken` / `release`.
  - Place: `tests/http/races.rs:47` `hold.wait_started(1000),`
  - Count: 61 uses in 14 tier-1 files (`rg -c 'wait_started\(|wait_taken\(' tests/http`). This waits for a model call, not for the end of a Job.
- Form E: a hand-made poll loop with `sleep`.
  - Place: `tests/http/requires_migration/text_check.rs:30` `tokio::time::sleep(std::time::Duration::from_millis(100)).await;` (comment above: "Poll interval: the story log changes only after the background work ends.")
  - Count: tier 1: 1; tests/llm: 1 (`tests/llm/flow_llm_tests.rs:41`). Unit: 1 (`src/adapters/driven/storage/llm_messages_tests.rs:77`, a time gap, not a wait).
- Form F: browser polling helpers `wait_for_condition_async` (115 uses in 28 files under `tests/browser`), `wait_for_status_ready` etc. in `tests/test_utils/wait.rs` (43 uses in 11 files), and the htmx settle helpers `click_and_settle`, `await_panel_ready`, `select_option_and_settle` (34 uses in 10 files).
  - Place: `tests/browser/stub/dialog.rs:64` `click_and_settle(&page, ADD_BUTTON, "#edit-dialog-body").await;`
- Form G: a fixed `sleep` with a comment, in the stub browser tier (negative checks: "nothing arrives").
  - Place: `tests/browser/stub/action_controls.rs:142` `tokio::time::sleep(Duration::from_millis(200)).await;`
  - Count: 5 sites in 5 files under `tests/browser/stub/` (`htmx_events.rs:216`, `options.rs:64`, `action_controls.rs:142,458`, `screen.rs:415`). All carry a comment above. (search: `rg -n 'sleep\(' tests src -g '*_tests.rs' -g 'tests/**'`: 33 lines in 15 files, of which 15 in `tests/test_utils` and 4 are guardrail test strings.)

Rule found: yes, in three places that do not agree fully.
- Guardrail `check_sleep_has_reason` (`tests/infrastructure/guardrails/test_hygiene.rs:37`, wired at `guardrails/mod.rs:~367,~377`): a `sleep(` in `src/**/*_tests.rs` or `tests/` (not `llm/`, not `test_utils/`) needs a `//` comment on the line above. All 6 non-exempt sleep sites have one.
- Guardrail `check_browser_interactions_use_htmx_settle` (`tests/infrastructure/guardrails/structure.rs`; STRATEGY "Readiness gates"): a raw interaction call in tier-3 files fails.
- Doc `integration_test_standards.md` Pattern 2: "Poll real conditions with the helpers in `tests/test_utils/wait.rs`. Never use a fixed `sleep`." The guardrail allows a commented sleep, so doc and guardrail differ. STRATEGY: "At every tier, wait on an htmx-settle helper or a DOM condition" (review-only).
- No rule picks between `wait_settled`, `wait_for_jobs` and `wait_idle` beyond their doc comments.
Wrong choice: a test reads before the Job has ended → flaky test (silent until it flakes). `wait_idle` skips the stray-call check (inferred from the code at `http_requests.rs:211-231`).

---

## 8. A failed setup step in a fixture: `.expect("test setup: …")`, `.unwrap()`, `let _ =`, `?` with a `Result`, or `panic!`

Status: known
Met by: a new fixture or builder that writes to storage or starts a server.

- Form A: `.expect("<message>")`, with the prefix `test setup:` in some files.
  - Place: `src/test_support/test_data_builder.rs:171` `.expect("test setup: seed world");`
  - Count: `.expect(` 48 in `src/test_support`, 5 in `tests/helpers`, 31 in `tests/http/support`, 92 in `tests/test_utils` (search: `rg -c '\.expect\(' <dir>`). The prefix `expect("test setup` appears 17 times in 5 files (`rg -c 'expect\("test setup' src tests`).
- Form B: `.unwrap()`.
  - Place: `tests/helpers/fixtures.rs:9` `chronicler_engine::test_support::seed_default_game_row(&pool, game_id).unwrap();`
  - Count: 0 in `src/test_support`, 1 in `tests/helpers`, 15 in `tests/http/support` (`tests/http/support/http_requests.rs:26` `let req = Request::builder().uri(uri).body(Body::empty()).unwrap();`), 14 in `tests/test_utils`.
- Form C: `let _ =` (the failure is dropped).
  - Place: `src/test_support/test_app_builder.rs:193` `let _ = storage.save_settings(&self.settings);` (also `:190` seed_opening, `:211` set_game_failure)
  - Count: 3 in `src/test_support` (all in this builder), 0 in `tests/helpers` and `tests/http/support`, 24 in `tests/test_utils` (`tests/test_utils/browser.rs:107` `let _ = browser.close().await;`, mostly teardown).
- Form D: return a `Result` and let the caller decide.
  - Place: `src/test_support/fixtures.rs:449` `pub fn sqlite_storage() -> Result<Storage, crate::error::EngineError> {` (and `seed_default_game_row` at `:435`, which maps the error with `?` at `:445`)
  - Count: 1 `pub fn … -> Result` in `src/test_support`; 4 in `tests/test_utils` (`wait.rs:10`, `server.rs:413,427,513`).
- Form E: `panic!` with a message after a diagnostic capture.
  - Place: `tests/test_utils/wait.rs:68` `panic!("wait_for_element_children('{selector}'): expected ≥ {min_count}, found {last_count}");`
  - Count: 27 in `tests/test_utils`, 4 in `tests/http/support`. (Documented in `integration_test_standards.md` "5 — Failure diagnostics".)
- Search commands: `rg -c '\.unwrap\(\)|let _ = |panic!\(|\)\?;|\.expect\(' <dir>` per dir, one call each.

Rule found: partial.
- `src/lib.rs:4-17` denies `clippy::unwrap_used`, `expect_used`, `panic`, `let_underscore_must_use` in the lib, and `src/lib.rs:22-31` allows them under `cfg(test)`. `src/test_support/*` files carry `#![allow(clippy::expect_used)]` (11 files have a file-level allow: `rg -l 'allow\(clippy::(expect_used|unwrap_used)' src tests`). `arch-lint.toml:26` `no-unwrap-expect` has `allow_in_tests = true`; `src/test_support` is not a test file for arch-lint, so 31 `// arch-lint: allow(no-unwrap-expect) reason="…"` comments sit in 4 files (`rg -c 'arch-lint: allow\(no-unwrap-expect\)' src tests`).
- The rule that chooses between `expect`, `unwrap` and `let _ =` for a fixture step: none found (`rg -n -i 'test setup|fixture.*(panic|expect|unwrap)' tests/STRATEGY.md tests/AGENTS.md CODING_STANDARDS.md docs/diataxis/reference/coding_standards/*.md` → none).
Wrong choice: silent for `let _ =` (the test runs against a half-built app: `save_settings` and `seed_opening` failures are dropped); a build fails only for a missing `allow`.
Note: `let _ = storage.save_settings(..)` in the shared builder is the only drop of a storage write in `src/test_support`; every other storage write there uses `.expect("test setup: …")` (inferred from the counts above).

---

## 9. Tag a test: `// [spec] SCENARIO: N.N`, `// CASE <id>: …`, no tag (name only), quarantine, and the test-function name style

Status: known
Met by: a new test at any tier.

- Form A: `// [docs/specs/<feature>.md] SCENARIO: N.N` above the test.
  - Place: `tests/http/actions.rs:33` `// [docs/specs/actions.md] SCENARIO: 1.1`
  - Count: 608 lines in 62 files (`rg -c 'SCENARIO:' tests src -g '*.rs'`): tier 1 404 in 31 files, browser (incl. stub) 204 in 31 files.
- Form B: `// CASE <id>: <what it pins>` (or `[label]`).
  - Place: `tests/storage/changes.rs:136` `// CASE storage-changes-tx-each-write: each kind of write, committed alone, raises exactly the kinds of its row`
  - Count: 11 files with CASE tags: 7 unit seam contracts (`narrator_tests.rs:255`) and 4 of 7 `tests/storage/` files (`rg -l '^\s*// CASE ' src tests -g '*.rs'`). 3 storage files carry no tag: `llm_message_storage.rs` (7 tests), `preset_storage.rs` (38), `world_storage.rs` (28).
- Form C: no tag; the behaviour is named in the function name.
  - Place: `src/domain/model/tail_tests.rs:91` `fn start_at_names_the_active_swipe_of_the_message_before_the_last_one() {`; legacy unit files (800 tests).
  - Count: the 74 legacy unit files plus 11 non-legacy `domain/model` files (132 tests).
- Form D: untagged quarantine, count-pinned.
  - Place: `scripts/validate_feature_spec.py:84` `REQUIRES_MIGRATION_TEST_COUNT = 67`
  - Count: 67 tests in 9 files (`rg -c '#\[(tokio::)?test' tests/http/requires_migration`).
- Form E (the name style): a `test_` prefix, a `_http` suffix, or neither.
  - Count (search: `rg -A2 '^\s*#\[(tokio::)?test' <dir> --no-filename | rg -c '^\s*(async )?fn test_'` against total):
    unit 801 of 1105; tier 1 457 of 471 (153 end in `_http`); storage 73 of 134; bootstrap 4 of 4; llm 3 of 3; infrastructure 189 of 314; tests/browser (incl stub) 14 of 44.
  - Place without prefix: `tests/storage/changes.rs` `fn each_kind_of_write_raises_exactly_its_kinds() {`; `tests/browser/stub/worlds.rs` `async fn run_world_checks() {` (stub runner naming is stated in STRATEGY: `run_*` runner, `check_*` fn).
- `#[ignore]`: 11 lines in 3 files: `tests/llm/flow_llm_tests.rs` (3), plus 8 inside guardrail files as test strings (`rg -c '#\[ignore' src tests`). One form (see One form).

Rule found: yes for tags, none for test fn names.
- `tests/STRATEGY.md` "SCENARIO tags": tier 1 and browser carry SCENARIO; "At the unit and driven-adapter tiers, a test in a seam contract carries its `CASE` tag. Any other test names its behaviour in its function name." Enforced by `scripts/validate_feature_spec.py` (untagged test under `tests/http`/`tests/browser`, undeclared scenario, pin) and `scripts/validate_seam_cases.py` (scans `src/**/*_tests.rs` and `tests/storage/`).
- Gap (known): `validate_seam_cases.py` fails an untagged test only in a file that already carries a `CASE` tag ("declaring file"). The 3 storage files with no tag (73 tests) pass. STRATEGY says the storage contract lives in `tests/storage/`. Whether those 3 files are contracts is not stated (known: not stated).
- Test fn name style: no rule found (`rg -n 'test_ prefix|fn name' tests/STRATEGY.md tests/AGENTS.md CODING_STANDARDS.md docs/diataxis/reference/coding_standards/` → only STRATEGY.md:255 "names its behaviour in its function name").
Wrong choice: a missing SCENARIO tag in tier 1/browser → build step `spec-coverage` fails; a missing CASE tag in a declaring file → build fails; a name style → silent.

---

## 10a. (Not in the list) Send a request in a tier-1 test: a helper (`fetch_body`, `post_form`, `post_action`, …) or a raw `Request::builder()` + `oneshot`

Status: known
Met by: any new tier-1 test.

- Form A: helpers in `tests/http/support/http_requests.rs` (18 request helpers, lines 16–200).
  - Place: `tests/http/actions.rs:1121` `let resp = post_form(&app, "/action", "command=look").await;`
  - Count: 679 calls in 34 files outside support (`rg -c '\b(fetch_body|post_form|post_empty|fetch_part|fetch_answer|post_action|post_action_check|post_on_message|post_on_last_message|get_with_headers|post_form_with_headers|post_form_with_hx)\(' tests/http -g '!**/support/**'`).
- Form B: a raw `Request::builder()` and `app.clone().oneshot(req)` in the test file.
  - Place: `tests/http/games_fragment.rs:238` `Request::builder()`
  - Count: 81 `Request::builder()` lines in 24 files and 104 `.oneshot(` lines in 23 files outside support (`rg -c 'Request::builder\(\)' tests/http -g '!**/support/**'`; `rg -c '\.oneshot\(' tests/http -g '!**/support/**'`). Pattern 4 in the integration doc names `tower::ServiceExt::oneshot` as "the dominant HTTP test shape".
- Form C: call a handler fn directly with `State(..)` in a unit test: 66 uses in 9 unit files (`rg -c 'State\(' src -g '*_tests.rs'`), all legacy.

Rule found: none for A vs B (`rg -n 'post_form|oneshot' tests/STRATEGY.md tests/AGENTS.md` → only the Pattern 4 line). 
Wrong choice: silent. A raw request omits the `HX-Request` header unless the test sets it (helpers set it at `http_requests.rs:~203`). (inferred)

## 10b. (Not in the list) Build the app of a tier-1 test: `default_app()`, `default_test()….build()`, `build_service()` / `build_service_with_storage()`, `app_with_*` helpers, `build_router(state)`

Status: known
Met by: any new tier-1 test.

- Form A: `TestAppBuilder::default_app()`: 94 uses in 15 files (`rg -c 'default_app\(\)' tests/http`), e.g. `tests/http/games_fragment.rs:234`.
- Form B: `TestAppBuilder::default_test()` + options + `.build()`: 205 `default_test()` uses in 33 files, e.g. `tests/http/games_fragment.rs:286` `let app = TestAppBuilder::default_test().skip_seeding(true).build();`.
- Form C: `.build_service()` / `.build_service_with_storage()` then `build_router(state)`: 30 uses in 6 files (`rg -c 'build_service_with_storage\(\)|build_service\(\)' tests/http`), `build_router(` 31 uses in 7 files. Place: `tests/http/games_fragment.rs:110` `let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();`.
- Form D: the `app_with_*` / `long_story_app` / `two_game_app` helpers of `tests/http/support/app_wiring.rs`: 164 uses in 21 files (`rg -c 'app_with_\w+\(' tests/http -g '!**/support/**'`).

Rule found: partial. `integration_test_standards.md` "6 — Which harness": Job → `TestAppBuilder`; router-only → `default_app()` / `.build()`; `build_service_with_storage()` "so a test can assert through the read seams and still read storage directly". `tests/AGENTS.md` "Seam recipes" names the exemplar. No check.
Wrong choice: silent; `.skip_seeding(true)` needs `.active_game(id)` when the test seeds a Game itself (`integration_test_standards.md` Pattern 1) — the builder cannot see it (`test_app_builder.rs:102` doc comment).

## 10c. (Not in the list) Read what a model call carried: `ScriptedModel::calls()` or the recorded LLM messages through a read seam

Status: known
Met by: any test that asserts a prompt.

- Form A: `model.calls()` on the fake (`ModelCall::system_prompt()/user_prompt()`).
  - Place: `tests/http/story_memory.rs:87` `let seen = self.model.calls().len();`
  - Count: 38 uses in 10 files (tier 1: 13 in 6 files; unit: 25 in 4 files) (`rg -c '\.calls\(\)' tests src -g '*.rs'`).
- Form B: the stored record through `list_latest_llm_messages` (read seam), with `make_test_recorder_with_storage` in unit tests.
  - Place: `tests/http/swipe_new.rs:1505` `.list_latest_llm_messages(10)`
  - Count: 59 uses in 19 files (tier 1: 14 in 8 files; unit: 45 in 11 files) (`rg -c 'list_latest_llm_messages\(' tests/http src -g '*_tests.rs'`). `make_test_recorder_with_storage`: 34 uses in 12 files.

Rule found: yes. `tests/STRATEGY.md` "Domain outcome": "A test may read the prompt and the call settings of a model call from the LLM port fake (`ScriptedModel::calls()`)"; `tests/AGENTS.md` "Seam recipes": "Assert what the narrator was sent → storage-backed recorder (`make_test_recorder_with_storage`) + `GameViewQuery::list_latest_llm_messages`". The two sentences give two forms; neither says which wins (known).
Wrong choice: silent.

## 10d. (Not in the list) `SettingsTestGuard`: guard a settings-changing HTTP test, or not

Status: known (counts) / inferred (whether the unguarded sites "change settings")
Met by: any new tier-1 test that saves a preset, a connection or settings.

- Form A: `let _guard = SettingsTestGuard::new();` at the top of the test.
  - Place: `tests/test_utils/settings_guard.rs:18` `pub fn new() -> Self {` (a process-wide `Mutex`)
  - Count: 104 uses in 8 files (`rg -c 'SettingsTestGuard::new\(\)' tests`): e.g. `prompt_presets.rs` 42 of 43 tests, `settings.rs` 24 of 28, `story_memory.rs` 1 of 13, `changes.rs` 5 of 16, `screen_load.rs` 3 of 7.
- Form B: no guard, settings or presets written through `storage.save_settings` / `save_preset` into the test's own storage.
  - Place: `tests/http/options.rs:1014` `storage.save_settings(&settings).expect("the settings save");`
  - Count: 7 sites in 6 files: `options.rs:118,1014`, `swipe_new.rs:1495`, `autoplay/run.rs:662`, `answer_words.rs:781`, `games_config.rs:142`, `races.rs:608` (search: `rg -n 'post_\w+\([^;]*"/(settings|connections|prompt_presets|presets)[/"?]|\.save_settings\(|\.save_preset\(' <file>` over the files without `SettingsTestGuard`).

Rule found: yes, in prose: `integration_test_standards.md` "Cross-cutting 1": "Every HTTP test that changes settings (settings, connections, prompt presets) starts with `let _guard = SettingsTestGuard::new();`. A read-only test does not need it." No guardrail (`rg -n SettingsTestGuard tests/infrastructure scripts` → none). `story_memory.rs` (1 guard in 13 tests) and `changes.rs` (5 in 16) show a per-test choice inside one file.
Wrong choice: silent (cause of the lock is not stated in the doc; the guard file says "serializes tests that mutate global settings state"; I did not find that global state, so whether B-sites need it is "I don't know").

---

## One form

- Where `#[ignore]` is allowed: only `tests/llm/` (3 tests). One form, enforced by `guardrails_no_ignored_tests_tests` (`tests/infrastructure/guardrails/mod.rs:~355`). Search: `rg -c '#\[ignore' src tests`.
- Parse-HTML crate / snapshot crate: none exists (one form is "string match"; see job 4 for the other forms).
- `#[should_panic]`: 0 uses (`rg -c '#\[should_panic' src tests`).
- Which port a tier-2/tier-3 browser test gets: one helper `get_available_port` with a lock under `/tmp` (`integration_test_standards.md` "2 — Port locks"). Not searched for competing forms.
- How unit test files are registered: `#[cfg(test)] mod <name>_tests;` in the parent module: 92 files, one form (`src/lib.rs:54-55` `#[cfg(test)]` / `mod error_tests;`; `scripts/check_test_structure.py` checks it per `AGENTS.md` description; the script itself was not read, so "enforced" is inferred).

## Not checked

- Job 1: I did not run `scripts/check_test_structure.py`'s rule list (I only read its one-line summary in `AGENTS.md`).
- Job 4: the counts of `contains(` are line counts, not HTML-only counts. I did not separate HTML from error-message asserts.
- Job 5: the duplicate list is by function name only. I did not compare bodies, except `new_game` and `mock_connection` which I opened.
- Job 7: unit tests that wait for a Job: I found none (`rg -c 'tasks\.wait\(|wait_for_jobs' src -g '*_tests.rs'` → 0). I did not read how unit tests of `Job` end.
- Job 8: tests/browser and tests/http test bodies (not fixtures) were not counted.
- Tier-2 stub fixtures (`tests/test_utils/stub_fixtures/`, canned fragments) as a "how to add a fixture" form: not searched.
