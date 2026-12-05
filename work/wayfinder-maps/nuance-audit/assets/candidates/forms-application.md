# Forms of jobs in the application and domain area (snapshot-2)

Scope: `src/application/`, `src/domain/`, and where a job crosses into `src/bootstrap/` or `src/adapters/`.
Every path and line is a path and line of `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/`.

Counting convention (known): every count excludes `*_tests.rs` and `src/test_support/`. The shell function used for all searches was:

    rgp() { rg "$@" -g '!*_tests.rs' -g '!src/test_support/**'; }

Run from the root of `snapshot-2`. "uses" means matching lines (or matches when `-o` is quoted). Counts of `-U` multi-line searches count matches.

Rules that were read for all jobs (known):
- `CODING_STANDARDS.md` (35 lines): says nothing about errors, ids, logging, retries, parsing or configuration.
- `docs/diataxis/reference/coding_standards/guardrails.md`: lists 9 clippy denies in `src/lib.rs`, the arch-lint layer rules in `arch-lint.toml`, and the `syn` walkers in `tests/infrastructure/guardrails/`. None of them chooses between the forms below, except where a job says so.
- `arch-lint.toml` has `require-tracing = false` and `no-sync-io = false` (lines "[rules.require-tracing] enabled = false").
- `clippy.toml` holds only thresholds.

---

## 1. Refuse a request from a service: `ApplicationError::validation`, a typed `EngineError`, `NotAccepted`, `PlanError`, or a service that returns `EngineError`

Status: known (counts), inferred (the reason for each form)
Met by: adding a service method, or a guard to a service method ("this Persona does not exist", "this preset is read-only").

- Form A: the service returns `Result<_, ApplicationError>` and refuses with `ApplicationError::validation("...")` (the HTTP layer answers it as a user-facing rejection).
  - Place: `src/application/games/catalogue.rs:71` `            return Err(ApplicationError::validation("Game not found"));`
  - Count: 20 calls in 4 files in `src/application/` (search: `rgp -c 'ApplicationError::validation\(' src/application src/domain`); 28 in 9 files in all of `src/`. 24 `pub fn` return `Result<_, ApplicationError>` in 6 files (search: `rgp -c 'pub (async )?fn [^;{]*ApplicationError>' src/application`).
- Form B: the service returns `Result<_, EngineError>` (or the alias `Result<T>`) and refuses with `EngineError::Validation(..)`.
  - Place: `src/application/settings_service.rs:67` `                        EngineError::Validation("Connection not found".to_string())`
  - Count: 8 calls in 3 files in application+domain (search: `rgp -c 'EngineError::Validation\(' src/application src/domain`; the 3 files are `settings_service.rs`, `errors.rs` (the conversion itself) and `domain/model/prompt_preset.rs`). 11 `pub fn` in `src/application/` return `EngineError` or the alias and do not name `ApplicationError` (search: `rgp -n 'pub (async )?fn [^;{]*(EngineError>|-> Result<[^,]*>\s*(\{|$|where))' src/application | rg -v ApplicationError`): `settings_service.rs` 2, `prompt_preset_service.rs` 3, `generation/gate.rs` 4, `games/view_query.rs` 1, `llm_recorder.rs` 1.
- Form C: refuse with a typed "not found" variant of `EngineError` (`PresetNotFound`, `RoomNotFound`, `GameNotFound`, ...).
  - Place: `src/application/prompt_preset_service.rs:70` `            .ok_or_else(|| EngineError::PresetNotFound(id.to_string()))`
  - Count: 4 uses in 4 files in application (search: `rgp -c 'EngineError::\w+NotFound\(' src/application`), 15 in 9 files in all of `src/` (the others are storage).
- Form D: the writer rule refuses with `NotAccepted` (a separate enum, returned as `Result<_, NotAccepted>`), and a Job request with `PlanError` (domain).
  - Place: `src/application/generation/gate.rs:538` `                Ok(None) => return Err(NotAccepted::BadRequest("Message not found".to_string())),`
  - Count: `NotAccepted::` 15 uses in 2 files, `PlanError::` 8 uses in 2 files, `NotAccepted::BadRequest`/`PlanError::BadRequest` 11 uses in 3 files (searches: `rgp -c 'NotAccepted::\w+' src/application src/domain`, `rgp -c 'PlanError::\w+' ...`, `rgp -c 'NotAccepted::BadRequest|PlanError::BadRequest' src/application src/domain`). 4 `pub fn` return `Result<_, NotAccepted>`.
- Form E: a domain type has its own error enum (`RemoveConnectionError`), or returns `Result<_, String>`.
  - Place: `src/domain/model/settings.rs:480` `pub enum RemoveConnectionError {`
  - Count: 3 uses in 1 file (search: `rgp -c 'RemoveConnectionError::\w+' src/application src/domain`); `Result<_, String>`: 1 in application/domain (`src/application/agents/quantifier/utils/parser.rs:64`, `try_parse_json_full`; search: `rgp -n 'Result<[^;{]*, *String>' src/application src/domain`), 6 more in `src/adapters` (search: `rgp -n 'Result<[^>]*, *String>' src/adapters | wc -l`).

Same-file mix (known): `src/application/prompt_preset_service.rs` has Form B (lines 38, 42, 66: `-> Result<Option<PromptPreset>>`, ...) and Form A (lines 56, 74, 83, 110: `-> std::result::Result<(), ApplicationError>`) in one service.
Same message in two forms (known): "Connection not found" is `ApplicationError::validation` at `src/application/connection_test_service.rs:57` and `EngineError::Validation` at `src/application/settings_service.rs:67` and `src/adapters/driving/http/settings/handlers/settings.rs:410`. "Message not found" is `EngineError::MessageNotFound` (`src/adapters/driven/storage/utils/records.rs:24`) and `NotAccepted::BadRequest` (`gate.rs:538`). "X not found" for World, Persona, Game and Preset is `ApplicationError::validation("... not found")` 11 times in application (search: `rgp -n -i 'validation\(\s*(format!\()?"[^"]*not found' src/application`) and `EngineError::WorldNotFound`/`PersonaNotFound`/`GameNotFound` in storage.

Rule found: none found. Searches: `rg -n -i 'ApplicationError|EngineError|map_err|into_engine_error' docs CODING_STANDARDS.md tests/STRATEGY.md tests/AGENTS.md .agents -g '*.md'` (only `docs/diataxis/reference/storage.md:89` on `EngineError::Database` and `integration_test_standards.md:73`); `rg -n 'ApplicationError|EngineError' tests/infrastructure` (0 hits). The doc comment at `src/application/errors.rs:25-33` says what `from_engine_error` and `into_engine_error` do, not which one a service returns. `AGENTS.md:170` calls `ApplicationError` "the error envelope of the application services".
Wrong choice: silent. The HTTP layer renders `ApplicationError` through `impl IntoResponse` (`src/adapters/driving/http/error.rs:11`). An `EngineError::Validation` that reaches a handler through `.map_err(ApplicationError::into_engine_error)` is a different path; whether both give the same status is not checked here (unknown).
Note: Form A and Form B differ in which services the HTTP layer must wrap: 14 call sites do `.map_err(ApplicationError::into_engine_error)` outside the application layer (job 2).

---

## 2. Convert an error between layers: `map_err(Into::into)`, `map_err(ApplicationError::from_engine_error)`, `?` through `From`, a `match` inside `map_err`, `into_engine_error`

Status: known
Met by: adding a service method that calls storage, or a handler that calls a service.

- Form A: `.map_err(Into::into)` from `EngineError` to `ApplicationError` (keeps every error as `Engine`).
  - Place: `src/application/games/catalogue.rs:102` `        self.storage.list_games().map_err(Into::into)`
  - Count: 12 uses in 4 files (search: `rgp -c 'map_err\(Into::into\)' src/application`): `games/catalogue.rs` 4, `games/view_query.rs` 3, `world_catalogue.rs` 4, `persona_catalogue.rs` 1.
- Form B: `.map_err(ApplicationError::from_engine_error)` (a domain validation stays `Validation`; the rest become `Engine`).
  - Place: `src/application/settings_service.rs:48` `            .map_err(ApplicationError::from_engine_error)`
  - Count: 4 uses in 2 files (search: `rgp -c 'map_err\(ApplicationError::from_engine_error\)' src/application`): `settings_service.rs` 2, `prompt_preset_service.rs` 2. Doc at `src/application/errors.rs:21-24` says it is "Distinct from the `From` impl".
- Form C: wrap one error by hand with `ApplicationError::from(EngineError::...)`.
  - Place: `src/application/games/view_query.rs:65` `            .ok_or_else(|| ApplicationError::from(EngineError::RoomNotFound(room_id.clone())))?;`
  - Count: 2 uses in 1 file (search: `rgp -c 'ApplicationError::from\(' src/application`).
- Form D: a `match` inside `map_err` that picks the variant.
  - Place: `src/application/world_catalogue.rs:47` `                EngineError::WorldAlreadyExists(_) => ApplicationError::validation(e.to_string()),`
  - Count: 1 use in 1 file (`rgp -n 'map_err\(\|e\| match' src/application`).
- Form E: go the other way, from `ApplicationError` to `EngineError`, in the HTTP layer and bootstrap: `.map_err(ApplicationError::into_engine_error)`.
  - Place: `src/adapters/driving/http/app_state.rs:100` `            .map_err(ApplicationError::into_engine_error)?;`
  - Count: 14 uses in 5 files (search: `rgp -c 'map_err\(ApplicationError::into_engine_error\)' src/adapters src/bootstrap`). The HTTP layer also has `impl IntoResponse for ApplicationError` (`src/adapters/driving/http/error.rs:11`) for handlers that return `ApplicationError` directly: 46 mentions of `ApplicationError` in 8 files under `src/adapters/driving/http` (`rgp -c 'ApplicationError' src/adapters/driving/http`).
- Form F: a failure of a Job step is converted to `GenerationFailure` with a named constructor, `GenerationFailure::from_engine_error(&e)` (2 uses in `narrator.rs:134,147`) or `GenerationFailure::contradiction/unreadable/save_failed` (6 uses in 2 files: `gate.rs`, `job.rs`).
  - Place: `src/application/narration/narrator.rs:134` `            .map_err(|e| GenerationFailure::from_engine_error(&e))?;`
  - Count: see above (searches: `rgp -c 'GenerationFailure::from_engine_error' src/application`, `rgp -c 'GenerationFailure::(contradiction|unreadable|save_failed)\(' src/application`).
- Form G (storage layer, outside this area but a visible rule): a rusqlite error becomes `EngineError` only through `.db_context("...")`. Place: `src/error.rs:239` (`fn db_context(self, context: &'static str) -> Result<T>;`). This one has a rule: `docs/diataxis/reference/storage.md:89` ("A rusqlite error becomes `EngineError` only through `db_context`") and no `From<rusqlite::Error>` impl.

`From` impls (known): 4 in application/domain (`rgp -n 'impl From<' src/application src/domain`): `application/errors.rs:70`, `application/generation/gate.rs:61` (`GenerationFailure -> JobFailure`), `application/ports/llm_provider.rs:42` (`EngineError -> LlmCallFailure`), `domain/model/world.rs:80` (not an error).

Rule found: none found for A-F. Rule exists for G (a doc sentence, enforced by the missing `From` impl, so a wrong form fails the build).
Wrong choice: A vs B is silent. Form A turns a domain `Validation` into `Engine`. The HTTP mapping of `ApplicationError::Engine` vs `::Validation` is in `src/adapters/driving/http/error.rs`; I did not read what status each gives (unknown).
Note: in the same file `world_catalogue.rs`, line 23 (`list_worlds`) uses Form A and line 47 uses Form D.

---

## 3. Call a model: `LlmCallRecorder::complete`, `complete_checked`, or `provider.complete` direct

Status: known
Met by: adding an Agent or another model call.

- Form A: `recorder.complete(agent_name, &prompt, call)` (records the call, sanitizes the answer).
  - Place: `src/application/agents/options/utils/orchestration.rs:79` `    match recorder.complete(AGENT_OPTIONS, prompt, call) {`
  - Count: 3 call sites in 3 files (search: `rgp -n 'recorder\.complete|\.complete_checked\(|provider\.complete\(|\.complete\(' src/application src/bootstrap src/adapters/driving`): `narrator.rs:139` (through `recorder_for(..)`), `quantifier/utils/orchestration.rs:98`, `options/utils/orchestration.rs:79`.
- Form B: `recorder.complete_checked(.., check)`: the same, plus a check that can refuse the answer before the save, so the refused call is recorded as failed.
  - Place: `src/application/agents/memory/agent.rs:71` `        let answer = self.recorder.complete_checked(`
  - Count: 1 use in 1 file (same search).
- Form C: call the provider directly, with no record.
  - Place: `src/application/connection_test_service.rs:69` `        let (backend_name, model_name) = match provider.complete(`
  - Count: 1 use in 1 file (same search). Reason is stated at `src/application/connection_test_service.rs:3-7`: "The test must not pass through `LlmCallRecorder`, which persists every attempt: a row would move the role's health and the failure banner".
- Sub-choice: the agent name that is passed. Form A1: a `const AGENT_*` (`AGENT_OPTIONS` at `options/utils/orchestration.rs:79`, `AGENT_STORY_MEMORY` at `memory/agent.rs:72`): 2 uses. Form A2: `role.agent_name()` (`narrator.rs:140`): 1 use. Form A3: a bare literal `"quantifier"` (`src/application/agents/quantifier/utils/orchestration.rs:98` `        match recorder.complete("quantifier", &prompt, call) {`): 1 use. Form A4: a local const `TEST_AGENT_NAME` (`connection_test_service.rs:24`): 1 use. The constant `AGENT_QUANTIFIER` exists at `src/application/ports/llm_provider.rs:11` and has 0 uses elsewhere (search: `rgp -c 'AGENT_QUANTIFIER' src` -> 1, the definition).
- Sub-choice: how a recorder is built. Production: `LlmCallRecorder::with_resolver(resolve, save_fn)` (`src/bootstrap/wiring.rs:70`). In the Agents, under `#[cfg(feature = "testing")]`: `LlmCallRecorder::new(provider, make_noop_save_fn())` (`quantifier/agent.rs:47`, `options/agent.rs:44`), which imports `crate::test_support` from a production file.

Rule found: partial. Guardrail rule 13 (`tests/infrastructure/guardrails/walker_rows.rs:61`, "only `job.rs` calls the narrator and the Agent runner hooks") limits who calls the narrator and the Agents. It does not say how a model call is made inside them. A doc comment states the reason for Form C (above). No rule for the choice of agent-name form (search: `rg -n 'AGENT_|agent_name' tests/infrastructure` -> 0 hits).
Wrong choice: silent for A vs B. For C, the call leaves no LLM message, so role health does not move (stated at `connection_test_service.rs:3-7`). A bare literal that differs from `Role::agent_name()` would write rows under another name: silent.

---

## 4. Retry a model call: Quantifier loop, Options loop, or no retry

Status: known
Met by: adding an Agent that calls a model, or changing what happens on a bad answer.

- Form A: `for attempt in 1..=max_attempts` with a local `let max_attempts = 2;`. Retries on a failed call AND on a Low-confidence parse. When all attempts fail, it returns a default reading (keeps the Room and the Characters present) and logs a warning. It never returns an error.
  - Place: `src/application/agents/quantifier/utils/orchestration.rs:94` `    let max_attempts = 2;`
  - Count: 1 loop in 1 file (search: `rgp -n 'max_attempts|MAX_\w*ATTEMPTS' src/application`).
- Form B: `for attempt in 1..=MAX_OPTIONS_ATTEMPTS` with a file const `const MAX_OPTIONS_ATTEMPTS: u32 = 2;`. Retries on a failed call AND on an answer that parses to zero options. When all attempts fail, it returns the last error (`EngineError::Parse` or the call error).
  - Place: `src/application/agents/options/utils/orchestration.rs:18` `const MAX_OPTIONS_ATTEMPTS: u32 = 2;`
  - Count: 1 loop in 1 file (same search).
- Form C: no retry. The narrator (`narrator.rs:139`), the story memory writer (`memory/agent.rs:71`) and the connection test make one call and return the error. The player's own "Retry" is a `JobRequest::Retry`, not a loop.
  - Place: `src/application/narration/narrator.rs:139` `            .complete(`
  - Count: 3 call sites without a loop (same search as job 3).
- No transport-level retry exists in `src/adapters/driven/llm` (search: `rgp -n -i 'retry|retries|attempt|backoff|circuit' src/adapters/driven/llm` -> 0 hits). The only mention of a retry mechanism is a doc comment at `src/error.rs:52` (`LlmFailure::Timeout`: "circuit-breaker may engage"); I found no circuit breaker in `src/` (search: `rgp -n -i 'circuit' src` -> that one line).

Visible reason (stated, partly): `options/utils/orchestration.rs:16-17` says "Transport failures and zero-parse responses each get one retry, mirroring the quantifier's low-confidence retry." The doc comment of `Quantifier` failure is at `docs/diataxis/reference/narrative/agent_system.md:41` ("When a state writer fails, the Job keeps its part of the previous Swipe state and continues"). The difference in what a loop returns on exhaustion (default reading vs `Err`) is not explained anywhere I found (inferred: the Quantifier is a state writer, the Options Agent reports its failure to the dock).
Rule found: none found. Searches: `rg -n -i 'retry|retries|attempt' docs/diataxis/reference/narrative/agent_system.md docs/diataxis/explanation/agent_system_design.md CODING_STANDARDS.md` (no rule about model-call retries), `rg -n -i 'retry|attempt' tests/infrastructure` (only tests of the test hygiene walker).
Wrong choice: silent. A new Agent that copies Form A swallows its error; one that copies Form B reports it.
Note: each attempt goes through `recorder.complete`, so each attempt writes an LLM message row (known from `llm_recorder.rs:62-110`). Both loops log with different levels and prefixes (job 10).

---

## 5. Parse a model answer: four ways to treat a malformed answer

Status: known (what each does), inferred (that they are meant to differ)
Met by: adding an Agent, or a new model call whose answer is read.

- Form A: Quantifier, a tiered parser that never fails: JSON, then a ```json fence, then the `{..}` substring, then a text search for known ids. The result carries a `confidence` (High / Medium / Low); the caller reacts to Low.
  - Place: `src/application/agents/quantifier/utils/parser.rs:142` `pub(crate) fn parse_with_movement(`
  - Count: 1 parser in 1 file (206 lines; search: `rgp -n 'fn (parse|extract)\w*' src/application src/domain`).
- Form B: Options, a parser that returns `Vec<String>`: the first of three regexes that yields any item wins; an empty vector means "malformed". The caller turns an empty vector into a retry and finally `EngineError::Parse`.
  - Place: `src/application/agents/options/utils/parser.rs:28` `pub fn parse_options(response: &str, count: u32) -> Vec<String> {`
  - Count: 1 parser in 1 file (42 lines).
- Form C: Story memory writer, a check inside `complete_checked` that returns `LlmFailure::EmptyResponse` or `LlmFailure::AnswerTooLong` before the save, so the call is recorded as failed.
  - Place: `src/application/agents/memory/agent.rs:37` `            return Err(LlmFailure::EmptyResponse {`
  - Count: 1 check in 1 file (2 return sites: lines 37, 44).
- Form D: Narrator, a check after the save: empty text gives `GenerationFailure::new(GenerationFailureKind::EmptyText, ...)`. The call is already recorded as a success.
  - Place: `src/application/narration/narrator.rs:152` `        if text.trim().is_empty() {`
  - Count: 1 check in 1 file (search: `rgp -n 'GenerationFailureKind::EmptyText' src`).
- The one error type that exists for this, `LlmFailure::ParseError`, is built only in the transport adapter (`src/adapters/driven/llm/transport/utils/response.rs:21,121`) and never in the application layer (search: `rgp -n 'LlmFailure::ParseError' src`). Options uses `EngineError::Parse` (`options/utils/orchestration.rs:57`) for a malformed model answer; `EngineError::Parse`'s own doc says "Hand-rolled parser (scenarios, triggers, templates) rejected input" (`src/error.rs:150`).
- "Empty answer" has two typed outcomes: `LlmFailure::EmptyResponse` (memory `agent.rs:37`, transport `response.rs:110`) and `GenerationFailureKind::EmptyText` (narrator).

Rule found: none found. Searches: `rg -n -i 'malformed|unparse|parse' docs/diataxis/reference/narrative/agent_system.md` (no hit), `rg -n 'parse' CODING_STANDARDS.md` (no hit).
Wrong choice: silent. Whether an answer that is refused is recorded as a failed call (Form C) or as a success (Form D) changes role health in the dashboard (`record` is read by `role_health`, `view_query.rs:249`; inferred).

---

## 6. Add an Agent: a configured Agent in `AgentRunner`, or a hard-wired Agent in the composition root

Status: known
Met by: adding a new Agent (the documented task).

- Form A: a configured Agent. It implements `AfterNarrationAgent` or `EndOfJobAgent`; `AgentRunner::from_configs` matches a string `agent_type` ("quantifier", "options") and stores the Agent in a field (`after_narration`, `end_of_job`); the default list is `AgentConfig::defaults()`.
  - Place: `src/application/agents/runner.rs:41` `                "quantifier" => {`
  - Count: 2 Agents (Quantifier, Options); 2 string matches in 1 file (search: `rgp -n '"quantifier"|"options"' src/application/agents/runner.rs src/domain/model/agent.rs`). Each hook slot holds one Agent, and a second config replaces the first with a warning (`runner.rs:45`).
- Form B: a hard-wired Agent. `StoryMemoryWriter` implements `BeforeNarrationAgent`, has no `AgentConfig`, and is built in the composition root and held as `Arc<dyn BeforeNarrationAgent>` in `JobDeps`.
  - Place: `src/bootstrap/wiring.rs:113` `        story_memory_writer: Arc::new(StoryMemoryWriter::new(Arc::clone(&recorder))),`
  - Count: 1 Agent (search: `rgp -n 'StoryMemoryWriter|BeforeNarrationAgent' src | rg -v 'application/agents/(memory|trait_def)'`).
- Form C: a model role that is not an Agent in this sense: the Narrator is a struct (`narrator.rs:47`) and the Trigger is only a `Role` (`src/domain/model/agent.rs:20` `    Trigger,`). `Role::ALL` has 5 entries (`agent.rs:32`); `Role::` is used in 5 files (search: `rgp -l 'Role::(Narrator|Quantifier|Options|Trigger|StoryMemory)' src`).
- Other places an Agent touches (known): 4 `PresetType` values and 4 recorders in `wiring.rs:145-148` (job 7), the connection slot table `settings.rs:513-535`, `AgentConfig::defaults()` (`agent.rs:160`), the unknown-type error `EngineError::Config("Unknown agent type")` (`runner.rs:62`). A wiring failure is swallowed: `AgentRunner::from_configs(..).unwrap_or_default()` at `wiring.rs:149-153` and `wiring.rs:188`.
- Documentation: `docs/diataxis/reference/narrative/agent_system.md:8` defines an Agent as "any type implementing one of the hook traits" and says optional Agents load from `AppSettings`. It does not say which hook gets a config entry and which gets a wired field.

Rule found: partial. Guardrail rule 13 (`tests/infrastructure/guardrails/walker_rows.rs:61`) restricts who may call an Agent hook. The `agent-edge` arch-lint scope (`arch-lint.toml`, "agent-edge" -> "storage") restricts what an Agent imports. Neither chooses Form A or B.
Wrong choice: silent for the `unwrap_or_default()` fallback (an Agent that fails to build gives an empty runner). A missing `match` arm in `from_configs` fails at runtime with `EngineError::Config`, which `wiring.rs` then swallows.

---

## 7. Add a preset type: where `PresetType` is matched or listed

Status: known
Met by: adding a new kind of prompt preset (a fifth `PresetType` variant).

`PresetType` has 4 variants (`src/domain/model/prompt_preset.rs:14-19`). It is named in 15 files (search: `rgp -c 'PresetType' src | wc -l` -> 15 lines). Forms by how a site handles the variants:

- Form A: exhaustive `match` with one arm per variant. A new variant fails the build here.
  - Place: `src/domain/model/prompt_preset.rs:26` `            PresetType::System => "system",`
  - Count: 8 matches in 5 files (search: `rgp -c 'PresetType::\w+ *=>' src` gives arm lines per file): `prompt_preset.rs` 1 (`as_str`; the `TryFrom<&str>` match has string arms like `"system" => Ok(PresetType::System)`), `game.rs` 2 (`:50`, `:59`), `settings.rs` 2 (`:165`, `:174`), `settings_defaults.rs` 1 (`:40`), `templates/prompt_presets.rs` 1 (`:140`), plus the `TryFrom<&str>` match in `prompt_preset.rs:46` as a string-to-variant match. `narrator.rs` has 1 arm line, but that match is Form B.
- Form B: `match` with a wildcard `_ =>`. A new variant compiles and takes the default arm.
  - Place: `src/application/narration/narrator.rs:82` `            _ => &self.recorder,`
  - Count: 1 in `src/application/narration/narrator.rs:80-83`. Also `src/domain/model/generation.rs:46` `            _ => PresetType::System,` (this one matches on `Generation`, not on `PresetType`).
- Form C: a hand-written list of the four variants. A new variant compiles and is left out.
  - Place: `src/adapters/driving/http/games/handlers/games.rs:276` `    PresetType::System,` (a `const PRESET_PICKER_TYPES: [PresetType; 4]`)
  - Count: 6 lists: `games.rs:275-280`, `bootstrap/run.rs:149-154` (seeding loop), `domain/model/game.rs:93-96` (`slots()` returns `[(PresetType, &str); 4]`), `bootstrap/wiring.rs:145-148` (4 recorders), `http/prompt_presets/handlers/prompt_presets.rs:31-43` (4 `list_presets` calls), `domain/model/settings.rs:513-535` (`CONNECTION_SLOTS: [ConnectionSlot; 4]`). Three of these lists are fixed-size arrays `[_; 4]` (`games.rs:275`, `game.rs:92`, `settings.rs:508`). The length `4` is written by hand, so adding a fifth variant does not change the type of the array and the build passes (inferred).
- Form D: a test of one variant with `!=` or `matches!`.
  - Place: `src/domain/model/prompt_preset.rs:37` `        !matches!(self, PresetType::Options)`
  - Count: 3 uses in 2 files (search: `rgp -n 'matches!\(.*PresetType|[!=]= PresetType::|PresetType::\w+ [!=]=' src`): `prompt_preset.rs:37`, `prompt_preset.rs:115`, `templates/prompt_presets.rs:148`.
- Form E: the variant as a string outside the type: a SQL literal and file folders and scripts.
  - Place: `src/adapters/driven/storage/utils/plumbing.rs:776` `                 WHERE preset_type = 'system' AND output_format IS NOT NULL \`
  - Count: 1 SQL literal; 4 seed folders `data/prompt_presets/{system,quantifier,impersonate,options}/` (known: `rg -n -i 'preset_type' data -l` shows 6 JSON files); `scripts/validate_data.py`, `scripts/trial.py` and `settings.rs:508` ("the Python scripts read the same four fields (`scripts/validate_data.py`, `scripts/trial.py`)").
- Same fact in two places: the connection slot of a preset type is both in `AppSettings::connection_for` / `CONNECTION_SLOTS` and in the 4 `*_connection_id` fields (`settings.rs:460-467`); the active preset is in 4 `active_*_prompt_preset_id` fields of `Game` (`game.rs:50-62`) and 3 of `PromptPresetSlots` (`settings.rs:165-177`, with `Options => None`).

Rule found: none found. Searches: `rg -n 'PresetType' tests/infrastructure` (0 hits), `rg -n -i 'new preset type|add(ing)? a (new )?preset' docs .agents` (0 hits); `docs/diataxis/reference/narrative/prompt_system.md` names the types but gives no checklist.
Wrong choice: build fails for Form A; silent for B, C, D, E (the new type is missing from a picker, a seed loop or a recorder).

---

## 8. Pass an id between steps: `GameId`, raw `u64`, raw `i64`, `String` key

Status: known
Met by: adding a service or storage method that takes a Game or a Message.

- Form A: `GameId` newtype (`pub struct GameId(pub u64);`, `src/domain/model/game.rs:14`).
  - Place: `src/application/games/view_query.rs:159` `    pub fn story_window(&self, game_id: GameId) -> Result<StoryWindow, ApplicationError> {`
  - Count: 80 parameters named `game`/`game_id`/`id`/`current_id` typed `GameId` in `src/` (search: `rgp -o '\b(game|game_id|id|current_id)\w*: &?GameId' src | wc -l`); `GameId` appears 79 times in 7 files in `src/application/` (`rgp -c '\bGameId\b' src/application`).
- Form B: raw `u64` for the Game id, in `GameCatalogue` methods and the storage reads they call; the newtype is rebuilt with `GameId(id)` inside.
  - Place: `src/application/games/catalogue.rs:68` `    pub fn switch_game(&self, id: u64) -> Result<(), ApplicationError> {`
  - Count: in application: `catalogue.rs` 68, 79, 90, 158, 223 (5 `pub`/private fns) plus 2 multi-line params (`:150`, `:194`); in storage `get_game(id: u64)`, `require_game(id: u64)`, `update_game_display_name(id: u64, ..)`, `world_bundle_for(game_id: u64)`; `Game.id` is `pub id: u64` (`game.rs:24`); 6 hand-built `GameId(..)` values from a raw id in `catalogue.rs:74,92,97,218` and `http/games/handlers/games.rs:96,137` (searches: `rgp -n '\b(game|game_id|id)\b: u64' src`, `rgp -n 'GameId\(' src`).
- Form C: raw `i64`, for rows of other tables and for the LLM message id.
  - Place: `src/application/games/view_query.rs:245` `    pub fn llm_message(&self, id: i64) -> Result<Option<LlmMessage>, ApplicationError> {`
  - Count: `LlmMessage.id: i64` (`src/domain/model/llm_message.rs:11`); storage `get_world_by_id(id: i64)`, `load_message(conn, id: i64)`, `get_llm_message(id: i64)`; `game_id: i64` in a DB row `storage/models/message.rs:6` (search: `rgp -n '\b(id|game_id): i64' src`). Casts `as i64`/`as u64` in `src/` are concentrated in storage: 17 in `transaction.rs`, 10 in `stories.rs`, 6 in `games.rs` (search: `rgp -c ' as i64| as u64' src`).
- Form D: raw `u64` for a Message id (no `MessageId` type exists: `rgp -c '\bMessageId\b' src/application` -> 0).
  - Place: `src/application/generation/gate.rs:533` `    pub fn edit(&self, game: GameId, message: u64, text: &str) -> Result<(), NotAccepted> {`
  - Count: `gate.rs:533,547`, `domain/model/generation.rs:158` (`Retry(u64)`), `generation.rs:282`, `storage/stories.rs:129`, `Option<u64>` in `http/utils/handler_helpers.rs:14`; and a `Message` id of `i64` in storage `load_message`. So one Message id is `u64` in services and `i64` at the row.
- Form E: `String` keys for World (`world_key: &str`), Persona (`persona_key`), Preset (`id: &str`), Connection (`connection_id`), Room (`room_id: &str`) (search: `rgp -c 'fn \w+\([^)]*\b(world_key|key|persona_key|preset_id|connection_id)\b: &?(str|String)' src/application` -> 2 files; many more by other names).
- Sentinel for "unsaved": `LlmMessage { id: 0, .. }` (job 9).

Rule found: partial.
- `docs/diataxis/reference/storage.md:17-20`: "Every game-scoped read and write takes its Game as the first argument, typed `GameId`. The storage adapter unwraps the newtype where it meets a row or an SQL parameter, so no caller converts." The count of Form B in application (7 fns) and storage `get_game`/`require_game` breaks this sentence (inferred: those are reads that find a Game by id, `storage.md:72` says "This read takes no `GameId`, because it finds a Game", but `rename_game`/`switch_mode`/`delete_game` in `catalogue.rs` do not find a Game).
- Guardrail rule 1 (`walker_rows.rs:13`, banned `static`/`Atomic*` for a hidden Game id) and rule 7 (`walker_rows.rs:82`, `job.rs` holds no record, only ids) enforce neither the type of the id.
Wrong choice: silent (the compiler accepts a `u64` where `GameId` is built by hand; a `Message` id mixed with a Game id as `u64` compiles).

---

## 9. Represent "not set": `Option<String>`, empty `String`, id `0`, `Option<u64>`

Status: known
Met by: adding a field to a domain record, a preset, a settings slot or a stored LLM message.

- Form A: `Option<String>` field.
  - Place: `src/domain/model/llm_message.rs:20` `    pub error_message: Option<String>,`
  - Count: 27 `pub` fields in 13 files of `src/domain` (search: `rgp 'pub \w+: Option<String>' src/domain | wc -l`), e.g. `settings.rs:464` `pub impersonate_connection_id: Option<String>`, `prompt_preset.rs:69-72` (`role`, `instructions`, `writing_style`, `output_format`).
- Form B: empty `String` that means "nothing" in the same record or call.
  - Place: `src/domain/model/llm_message.rs:17` `    pub system_prompt: String,` (and `user_prompt`, `parsed_response`), written as `String::new()` at `src/application/llm_recorder.rs:119-123` and `src/application/ports/llm_provider.rs:60-61`.
  - Count: `String::new()` 19 uses in 9 files in application+domain (search: `rgp -c 'String::new\(\)' src/application src/domain`; many are builders, not "not set"). `unwrap_or_default()` 13 uses in 9 files. Also `Action::FreeAction(String::new())`-style: `generation.rs:170` `Self::Action(String::new())`; `generation_status.rs:142` `named: String::new()`.
- Form C: a required `String` slot next to an optional `Option<String>` slot, with the same meaning of "id of a Connection".
  - Place: `src/domain/model/settings.rs:460` `    pub narration_connection_id: String,` vs `:464` `    pub impersonate_connection_id: Option<String>,`
  - Count: 2 required, 2 optional (`settings.rs:460-467`). The reason is visible in the type table: `SlotKind::Required(Role)` vs `SlotKind::Optional(..)` (`settings.rs:515-535`); inferred (not stated) that an unset impersonate/options slot falls back to another slot.
- Form D: id `0` for "not yet stored".
  - Place: `src/application/llm_recorder.rs:115` `            id: 0,`
  - Count: 3 uses in 3 files (search: `rgp '\bid: 0\b' src/application src/domain`): `message.rs:67`, `llm_provider.rs:56`, `llm_recorder.rs:115`.
- Form E: `Option<u64>` for an absent id or number. 
  - Place: `src/adapters/driving/http/utils/handler_helpers.rs:14` `    message: Option<u64>,`
  - Count: 2 uses in 2 files in application+domain (`domain/model/change.rs:167`, `application/pipeline/job.rs:453`; search: `rgp -n 'Option<u64>' src/application src/domain`); 12 in `src/` overall (`rgp -c 'Option<u64>' src`).
- Form F: an empty or blank string that is read as "absent" at the point of use, by a filter.
  - Place: `src/domain/model/settings.rs:404` `        let non_blank = |key: String| (!key.trim().is_empty()).then_some(key);`
  - Count: 9 sites in `src/` (search: `rgp -n 'then_some|filter\(\|[a-z]+\| !?[a-z]+\.(trim\(\)\.)?is_empty' src/application src/domain src/adapters/driving` -> 9 lines in 7 files; 5 of them in application/domain: `settings.rs:404`, `options/prompt.rs:40`, `options/utils/parser.rs:34`, `prompting/builders/sections.rs:81`, `prompting/assembler.rs:415`).
- Form G: a default value in place of unset (`#[serde(default)]`, `settings_defaults::default_*`).
  - Place: `src/domain/model/prompt_preset.rs:66` `    #[serde(default = "settings_defaults::default_allowed_modes")]`
  - Count: `#[serde(default` 69 uses in 14 files in application+domain (search: `rgp -c 'serde\(default' src/application src/domain`); 21 `fn default_*` and 8 `const DEFAULT_*` (searches: `rgp -n 'fn default_\w+\(' src/application src/domain | wc -l`, `rgp -n 'const DEFAULT_\w+' ... | wc -l`).

Same-record mix (known): `LlmMessage` (`src/domain/model/llm_message.rs:10-22`) holds an `Option<String>` (`error_message`) and four `String` fields that are empty when unset, plus `id: i64` with `0` as the unsaved sentinel, while `Message.id` is `u64` (job 8).

Rule found: none found. Searches: `rg -n -i 'Option<|sentinel|empty string|not set' CODING_STANDARDS.md AGENTS.md tests/STRATEGY.md docs/diataxis/reference/coding_standards/*.md` (0 relevant hits).
Wrong choice: silent (a `serde` field without `default` fails when an old row lacks it, which is a runtime failure on load; a sentinel `0` stored as a real id would collide: inferred).

---

## 10. Log: message prefix and level

Status: known
Met by: adding any log line.

Library code uses only `tracing::` macros; there is no `log::`, no `println!` or `eprintln!` outside the allowed files (search: `rgp -n 'println!|eprintln!|dbg!|print!\(' src` -> `src/utils/cli.rs:95-99` and `src/bootstrap/logging.rs:28,43,44`, each under `#![allow(clippy::print_stdout, clippy::print_stderr)]` at `src/utils/cli.rs:4` and `src/bootstrap/mod.rs:3`). `tracing::` calls in `src/application`: 47 (search: `rgp -U -o --no-filename --no-line-number 'tracing::\w+!\(\s*"?.' src/application | rg -c 'tracing::'`).

- Form A: bracketed prefix in the format string.
  - Place: `src/application/agents/options/utils/orchestration.rs:50` `    tracing::info!("[Options] Calling provider: {}", recorder.provider_label());`
  - Count: 29 of 47 in application (search: `... 'tracing::\w+!\(\s*"\[' src/application`); 24 of 40 in `src/adapters`; 0 in `src/bootstrap` (25) and `src/domain` (7). Prefix words seen: `[Quantifier]`, `[Quantifier Parser]`, `[Options]`, `[Memory]`, `[LLM]`, `[LLM][req:{id}]`.
- Form B: plain sentence, with a subject word but no brackets.
  - Place: `src/application/agents/runner.rs:75` `            tracing::warn!("Agent {} failed: {e}", agent.name());`
  - Count: 14 of 47 in application (search: `... 'tracing::\w+!\(\s*"[^\[]' src/application`); 25 of 25 in bootstrap.
- Form C: structured fields (`game = %..`, `run = ?..`) then a message.
  - Place: `src/application/autoplay/driver.rs:55` `        tracing::info!(game = %game, run = ?run, budget = budget.cycles(), "autoplay run started");`
  - Count: 4 of 47 in application (all in `autoplay/driver.rs`), 3 in domain (`game_rules.rs:180-204`), 1 in storage (`changes.rs:116`). Also 3 `#[instrument(.. fields(game = %..))]` spans in `application/pipeline/job.rs:77,109,221`.
- Level for "a model call failed": `warn!` in all Agents (`quantifier/utils/orchestration.rs:137`, `options/utils/orchestration.rs:90`, `runner.rs:75,94`, `job.rs:342`); `error!` in the transport adapter for the same event class (`src/adapters/driven/llm/transport/utils/response.rs:59,116`, 12 `error!` calls in `response.rs`/`client.rs`). Levels in application: error 1 (`gate.rs:655`), warn 16, info 17, debug 13, trace 0 (search: `rgp 'tracing::(error|warn|info|debug|trace)!' src/application | ...` per level). Levels in adapters: error 18, warn 7, info 8, debug 7.
- Level for "bad config value, fall back to default": `warn!` (`settings.rs:56,242,280`) in domain.
- Level for the same kind of Agent event is not equal: the Quantifier logs its parsed result at `info!` (`quantifier/utils/orchestration.rs:114-125`) and the response preview at `debug!` (`:108`); the Options Agent logs its parsed count at `info!` (`options/utils/orchestration.rs:82`).

Rule found: partial. `arch-lint.toml` has `[rules.require-tracing] enabled = false` (a rule that would require logging, disabled) and `guardrails.md:54` states "The project logs through `tracing` with no `log` or `env_logger` dependency". The 9 clippy denies forbid print macros in library code. Nothing chooses prefix style or level (search: `rg -n -i 'tracing|log level|logging' CODING_STANDARDS.md tests/STRATEGY.md tests/AGENTS.md docs/diataxis/reference/coding_standards/`: only `guardrails.md` lines 25 and 54).
Wrong choice: silent.

---

## 11. Read an outside value (environment, working directory, arguments): where it sits

Status: known
Met by: adding a setting that can come from the environment, or a path that depends on where the program runs.

- Form A: `std::env::var(name)` inside a domain method, with a `_with(lookup)` twin that a test can inject.
  - Place: `src/domain/model/settings.rs:400` `        self.resolve_api_key_with(|name| std::env::var(name).ok())`
  - Count: 2 `std::env::var` uses in 1 file in `src/domain/` (`settings.rs:400,414`); the variable name comes from `LlmBackendType::api_key_env_var` (`src/domain/model/llm_backend.rs:104`, `OPENROUTER_API_KEY`). Called from the adapter (`chat_completions.rs:47-50`) and bootstrap (`wiring.rs:52,58`).
- Form B: `std::env::var(..)` in bootstrap with no injection point.
  - Place: `src/bootstrap/logging.rs:14` `    if std::env::var("CHRONICLER_LOG_CONSOLE").is_ok() {`
  - Count: 1 use. Also `EnvFilter::try_from_default_env()` (reads `RUST_LOG`) at `logging.rs:16,54` (2 uses).
- Form C: `dotenv::dotenv().ok()` once in `main`. Place: `src/main.rs:14` `    dotenv::dotenv().ok();`. Count: 1.
- Form D: command-line arguments with `clap` `#[arg(long, default_value = ..)]`. Place: `src/utils/cli.rs:31` `    #[arg(long, default_value = "3000")]`. Count: 5 args (`world`, `persona`, `list_worlds`, `port`, `host`), 0 `env =` attributes (search: `rgp -n '#\[arg' src/utils/cli.rs`; `rgp -n 'arg\(.*env' src` -> 0).
- Form E: the location of the running program, resolved twice in two files: `src/utils/cli.rs:45` `    if let Ok(exe_path) = std::env::current_exe() {` (data folder, falls back to `"data"`) and `src/bootstrap/run.rs:46` `    let db_dir = std::env::current_exe()` (database folder, falls back to the data folder). Count: 2 uses in 2 files (search: `rgp -n 'current_exe' src`).
- Form F: a compile-time value, `env!("CARGO_PKG_VERSION")` at `src/adapters/driven/llm/transport/utils/request.rs:19`; the CLI version string is the literal `#[command(version = "0.1.0")]` at `src/utils/cli.rs:19` (inferred: the two can disagree).
- Layers (known from the search `rgp -n 'env::var|env!\(|option_env|std::env::|env::args|from_env|dotenv' src`): domain 2, bootstrap 2 (+2 `EnvFilter`), utils 1, binary 1, adapters 1 (compile-time). Application: 0.
- In tests, env reading is a fifth place: `tests/test_utils/server.rs:200` reads `CARGO_TARGET_DIR`, `tests/test_utils/browser.rs:78` reads `HEADED` (not counted above).

Rule found: none found. The arch-lint rule `model` -> `server, narrative, application, storage, storage-models` (`arch-lint.toml`) restricts imports of crate layers, not `std::env`. Searches: `rg -n 'env::var' tests/infrastructure` (0), `rg -n -i 'environment variable|env var' CODING_STANDARDS.md AGENTS.md ENVIRONMENT.md` (ENVIRONMENT.md covers the build, not the engine's own variables; checked headings only).
Wrong choice: silent. Form A with `_with` is testable; a new variable that copies Form B has no injection point (inferred).

---

## 12a. Added job (not in the list): turn an unknown string into an enum

Status: known
Met by: adding an enum that is stored or sent as text (narrator mode, tense, backend, preset type, action).

- Form A: `FromStr` with `type Err = String`, plus a `parse_or_default` that logs a `warn!` and returns a default.
  - Place: `src/domain/model/settings.rs:54` `    pub fn parse_or_default(s: &str) -> Self {`
  - Count: 3 enums have `parse_or_default` (`NarratorMode`, `NarrativePerspective`, `NarrativeTense`: `settings.rs:54,240,278`); `FromStr` with `Err = String` on 4 types (`settings.rs:72,131,248,286`). 10 call sites of `parse_or_default` in `src/`, all in `src/adapters` (search: `rgp -n 'parse_or_default\(' src | rg -v 'domain/model/settings.rs'`): storage `models/game.rs` 3, `models/world.rs` 3, worlds handler 3, preset handler 1.
- Form B: `FromStr` that returns an `EngineError::Config` and has no default; the doc says why.
  - Place: `src/domain/model/llm_backend.rs:25` `    fn from_str(s: &str) -> Result<Self, Self::Err> {` with the comment at `:23` "An unrecognised name is an error; a silent `Mock` fallback would serve canned text."
  - Count: 1 type.
- Form C: `TryFrom<&str>` with `Error = String` and the caller maps the string into `EngineError::Parse`.
  - Place: `src/domain/model/prompt_preset.rs:41` `impl TryFrom<&str> for PresetType {`; caller `src/adapters/driven/storage/models/prompt_preset.rs:46` `            PresetType::try_from(self.preset_type.as_str()).map_err(EngineError::Parse)?;`
  - Count: 1 type.
- Form D: a parser that refuses with a user-facing `NotAccepted::BadRequest`.
  - Place: `src/application/autoplay/budget.rs:14` `    pub fn parse(cycles: &str) -> Result<Self, NotAccepted> {`
  - Count: 1 (`Budget::parse`, 2 `BadRequest` returns).
- Form E: a parser that never fails and falls through to a default meaning (`Action::parse` -> `FreeAction`).
  - Place: `src/domain/model/action.rs:22` `    pub fn parse(input: &str) -> Self {`
  - Count: 1.

Visible reason (stated): Form B's comment above. For A vs C vs D, the reason is not stated (inferred: A is for stored text that may be old, D for a form field).
Rule found: none found (`rg -n -i 'FromStr|parse_or_default|TryFrom' CODING_STANDARDS.md docs/diataxis/reference/coding_standards tests/infrastructure` -> 0 hits).
Wrong choice: silent. Form A on a new enum would make a bad stored value turn into a default without failing.

## 12b. Added job (not in the list): write the result type of a fallible function: alias `Result<T>` or `Result<T, EngineError>`

Status: known
Met by: writing any fallible function in `src/application` or `src/domain`.

- Form A: the crate alias `crate::error::Result<T>` (defined `src/error.rs:305` `pub type Result<T> = std::result::Result<T, EngineError>;`, re-exported `src/lib.rs:44`).
  - Place: `src/application/settings_service.rs:25` `    pub fn get_settings(&self) -> Result<AppSettings> {`
  - Count: 15 signatures in 4 files in application+domain (search: `rg -c -g '!*_tests.rs' -g '!src/test_support/**' -e '->\s*(crate::error::|crate::)?Result<[^,;{]*>\s*(\{|where|$)' src/application src/domain`); 56 in 13 files in all of `src/`.
- Form B: explicit `Result<T, EngineError>`.
  - Place: `src/application/llm_recorder.rs:41` `    pub fn provider(&self) -> Result<Arc<dyn LlmProvider>, EngineError> {`
  - Count: 38 uses in 17 files in application+domain (search: `rgp -c 'Result<[^;{()]*,\s*(crate::error::)?EngineError>' src/application src/domain`); 116 in 43 files in all of `src/`.
- Same file mix (known): `src/application/settings_service.rs:13` imports both `EngineError` and `Result`; `src/application/prompt_preset_service.rs:38` uses the alias and `:56` writes `std::result::Result<(), ApplicationError>` (inferred: because the imported alias `Result<T>` takes one argument).

Rule found: none found (`rg -n 'Result' CODING_STANDARDS.md docs/diataxis/reference/coding_standards/guardrails.md` -> only `clippy::unwrap_used`'s "Propagate errors with `?`").
Wrong choice: silent (build still passes).

---

## One form

- Handling a poisoned `Mutex` in application code: one form, `.lock().unwrap_or_else(|e| e.into_inner())` (16 `.lock()` in 5 files; 14 of them in `src/application` use `unwrap_or_else(.. into_inner())`; `gate.rs:184` names the closure parameter `poisoned` and `catalogue.rs` uses the `ActiveGame` wrapper that does it inside `active.rs:32,38`). Searches: `rgp -n '\.lock\(\)' src/application src/domain`, `rgp -n 'into_inner|PoisonError' src`. (In `src/adapters/driven/storage/core.rs:157,187,227` a `match ... Err(poisoned) => poisoned.into_inner()` form exists; storage is out of this area.)
- Spawn a thread or task in application code: one form, `tokio::spawn`/`spawn_blocking` (5 uses in 3 files; `std::thread` 0 uses). Searches: `rgp -c 'std::thread|thread::spawn' src/application src/domain`, `rgp -c 'tokio::(spawn|task)|spawn_blocking' src/application src/domain`.
- Use of `unwrap`/`expect`/`panic!` in production: one form (denied by clippy in `src/lib.rs:6-21`, with `#[allow(clippy::expect_used)]` once at `src/application/agents/options/utils/parser.rs:9`).
- Print to the terminal from library code: one form, none (clippy deny), with allowed files `src/utils/cli.rs`, `src/bootstrap/logging.rs`, `src/main.rs`.

## Not checked

- Jobs 1-11 were finished. Job 12 was added as 12a and 12b and the "One form" list.
- I did not read what status code `ApplicationError::Engine` vs `ApplicationError::Validation` gives in `src/adapters/driving/http/error.rs` and `utils/error.rs` (unknown), so the effect of choosing Form A or B in job 1 is "silent" only as far as the compiler is concerned.
- The count of `?`-based implicit `From<EngineError> for ApplicationError` conversions (job 2) was not measured, because `?` has no searchable text.
- Python scripts under `scripts/` and `tests/` were not searched for the forms above (outside this area).
