# Uncomplect audit: domain

## Verdict

The domain core is mostly well separated. The plan rules (`JobPlan::for_request`), the end-of-story rules (`Tail`), the one write rule of a new Swipe (`GenerationOrder::write`) and the Connection slot table are each written once. arch-lint keeps the model layer free of outer layers. The braid that matters most is in `game_rules::apply`. The docs call it "a pure function of the Swipe state", but it reads the wall clock to name an added room, and it uses `HashMap` order to choose which Trigger fires. The next problems are in the edges of the area: the composition root silently drops a bad Agent configuration, and the error envelope does not separate expected refusals from infrastructure failures.

## Findings

### F1. The game rules depend on the clock and on `HashMap` order, so the same Swipe state can give two different results

**Braid.** The game rules (a value-to-value function) are mixed with time and with the iteration order of a hash container. Identity of an added room is tied to the wall clock. "Which Trigger fires" is tied to the `HashMap` layout instead of a rule.

**Evidence.**
- `src/domain/model/map.rs:52-59`, `Room::new_dynamic`: `let timestamp = SystemTime::now()...as_secs();` then `id: format!("dynamic_{timestamp}")`.
- `src/domain/model/utils/game_rules.rs:124-133`, `attempt_movement` calls `Room::new_dynamic(destination, ...)` when `walk` fails. `apply` reaches it through `movement`.
- `game_rules.rs:86-89`, `fired_trigger`: `evaluate_triggers(state, world.characters).into_iter().next()`.
- `game_rules.rs:170`, `evaluate_triggers`: `for character in characters.values()` over `&HashMap<String, CharacterCard>`.
- `docs/diataxis/reference/game_flow.md`, *Trigger Evaluation*: "The first matching Trigger fires." The code has no defined "first" when two Characters each have a matching Trigger.
- Module doc of `game_rules.rs`: "as a pure function of the Swipe state".
- Two added rooms made in the same second get the same id. The second `insert` into `dynamic_rooms` replaces the first room (`game_rules.rs:129-132`).
- The tests can only assert `current_room_id.starts_with("dynamic_")` (`game_rules_tests.rs:299`, `:724`). They cannot state the id.

**Behaviour to keep.** An unknown destination becomes an added room, and the player stands in it. Added rooms already stored keep their ids (`dynamic_<secs>`). One Trigger at most fires per generation. A one-shot Trigger fires at most once. A Trigger reads `times_met` before the Character transitions advance it.

**Separation move.** Derive the added-room id from the Swipe state: for example `dynamic_{n}`, where `n` is one more than the largest number in `movement.dynamic_rooms`. `Room::new_dynamic` then takes the id as an argument. Define the Trigger order as a rule: Characters in id order (`CharacterCard::in_id_order` exists already for the prompt), then Trigger index. `evaluate_triggers` iterates in that order, or returns the first match directly.

**Deletes.** The `SystemTime` read in the domain. The same-second id collision and the silent overwrite of an added room. The undefined "first" of the Trigger choice. The loose `starts_with("dynamic_")` assertions, because a test can then state the exact id. `evaluate_triggers` no longer needs to build the full `Vec` of matches only to keep one.

**Fence.** Today: arch-lint `deny-scope-dep` from `model` to the outer layers and to `storage`. That rule blocks imports only. It does not block `std::time` or `chrono::Utc::now`. Proposed: a row in `tests/infrastructure/guardrails/` that forbids `SystemTime::now`, `Utc::now` and `Local::now` under `src/domain/model/`. It would also flag `utils/game_name.rs:7` and `message.rs:70`, which need a time argument. Add one property test: `apply` called twice on equal inputs returns equal outcomes, with several matching Triggers on different Characters.

**Severity.** High. The documented rule ("first matching Trigger") is not implemented. The stored event record can differ between two runs on the same input. Two added rooms in one second lose one room.

**Status.** Known.

### F2. The composition root silently drops a bad Agent configuration, and Agents read their configuration only at boot

**Braid.** Boot validation policy is mixed with the wiring mechanism. One Agent configuration error turns into "run with no Agents" without a log line. The Agent configuration also lives in the settings row, but it is read at a different time than every other setting.

**Evidence.**
- `src/bootstrap/wiring.rs:149-154`: `AgentRunner::from_configs(&settings.agents, ...).unwrap_or_default();`. The same at `:188-189` for tests.
- `src/application/agents/runner.rs:61-62`: `other => return Err(EngineError::Config(format!("Unknown agent type: {other}")))`. `QuantifierAgent::from_config(...)?` and `OptionsGeneratorAgent::from_config(...)?` can also fail.
- `AgentRunner::default()` has no after-narration Agent. `runner.rs` doc of `after_narration`: "A failed or missing Agent keeps the Room and the Characters present, and the Job continues." So a typo in `agent_type` gives a server with no movement, no Characters present and no Options, and nothing says so.
- `src/domain/model/agent.rs:188`: `pub agent_type: String`. Serde accepts any string, so `seed_settings` (`src/bootstrap/load.rs`) stores it. The documented contract says a malformed `data/settings.json` stops the boot (`docs/specs/settings.md`). For this field the code defeats that reason.
- `runner.rs:28-33` applies `AgentConfig::defaults()` again when the list is empty. `settings.rs:470` already has `#[serde(default = "AgentConfig::defaults")]`.
- `settings.agents` has no reader other than the two `from_configs` calls in `wiring.rs`. The settings contract says every consumer reads the settings row at the point of use.

**Behaviour to keep.** A settings file without an `agents` list runs the default Agents. A disabled Agent is skipped. A second Agent config for one hook replaces the first with a warning.

**Separation move.** Make `agent_type` a closed enum (`AgentType::Quantifier | AgentType::Options`) so serde refuses an unknown value at `seed_settings` and at the settings read. Let `build_app_graph` propagate the `from_configs` error with `?` instead of `unwrap_or_default`. Keep the empty-list default in one place: the serde default.

**Deletes.** The `other =>` arm and its `EngineError::Config` string. Both `unwrap_or_default()` calls. The second defaults fallback in `from_configs`. The silent no-Agent state of a running server.

**Fence.** Today: none. `from_configs` returns `Result`, but nothing stops a caller from discarding it, because `clippy::let_underscore_must_use` does not cover `unwrap_or_default`. Proposed: the enum type (an unknown Agent type cannot be written). Add a guardrail row that forbids `unwrap_or_default()` in `src/bootstrap/`.

**Severity.** High. One wrong string disables the Quantifier and the Options for the whole process, silently. It breaks the documented boot contract.

**Status.** Known.

### F3. The error types do not separate expected refusals from infrastructure failures, so "not found" has two shapes and two HTTP statuses

**Braid.** Expected domain refusals (not found, already exists, in use, invalid input), infrastructure failures (`Database`, `Io`, `Llm`) and defects (`Internal`, `Config`) share one enum, `EngineError`. The application layer then re-classifies some of them into a string, `ApplicationError::Validation(String)`. The HTTP adapter adds a third classification per variant.

**Evidence.**
- `src/error.rs`, `EngineError`: `GameNotFound(u64)`, `WorldNotFound(String)`, `PersonaNotFound(String)`, `PresetNotFound(String)`, `WorldAlreadyExists(String)` and `WorldHasGames { game_count }` sit next to `Database { context, source }`, `Io(String)` and `Internal(InternalError)`.
- `src/application/errors.rs`: `ApplicationError` is `Validation(String) | NotAccepted(NotAccepted) | Engine(EngineError)`. `from_engine_error` lifts `EngineError::Validation` to `Validation`, but the plain `From` keeps it on `Engine`. `into_engine_error` turns a `NotAccepted` into `EngineError::Validation(not_accepted.to_string())`.
- `src/application/world_catalogue.rs:46-48`: `EngineError::WorldAlreadyExists(_) => ApplicationError::validation(e.to_string())`.
- `src/adapters/driving/http/utils/error.rs` `answer_for_error`: two arms for one fact (`ApplicationError::Validation(message) | ApplicationError::Engine(EngineError::Validation(message))`), and one special arm `EngineError::WorldHasGames { .. } => 400`. Every other `EngineError` answers 500.
- A missing Game: `src/application/games/catalogue.rs` `require_game` answers `ApplicationError::validation("Game not found")` (400). `src/application/games/view_query.rs:57` uses `storage.require_game(...)?`, which gives `EngineError::GameNotFound` (500). The same holds for a missing World (`catalogue.rs` `create_game` versus `view_query.rs:58`).
- 11 sites build a "not found" refusal as a string (`catalogue.rs` 8, `prompt_preset_service.rs` 2, `connection_test_service.rs` 1). `prompt_preset_service.rs:70` uses the typed `EngineError::PresetNotFound` for the same absence.

**Behaviour to keep.** The statuses of `docs/specs/games.md` and `docs/specs/settings.md` (for example 400 "Cannot delete the active game", 400 for a delete of a used Connection or World, 500 for a storage fault). The answer words of `answer_words.rs`. `Database` keeps its context and source.

**Separation move.** Add one typed refusal enum, for example `Refusal { NotFound(Record), AlreadyExists(String), InUse { count }, Invalid(String) }`. Carry it as `ApplicationError::Refused(Refusal)`. Storage `require_*` and the catalogues return it for absence. `EngineError` keeps only infrastructure failures and defects. `answer_for_error` then maps each `Refusal` once and every `EngineError` to 500.

**Deletes.** `EngineError::{GameNotFound, WorldNotFound, PersonaNotFound, PresetNotFound, MessageNotFound, WorldAlreadyExists, WorldHasGames, Validation}` as engine variants. `ApplicationError::from_engine_error` and its lift. The `map_err` in `world_catalogue.rs`. The double `Validation` arm and the `WorldHasGames` arm of `answer_for_error`. The 11 "not found" strings. The status that depends on which path saw the absence.

**Fence.** Today: `answer_words.rs` guardrail rows check the words, not the kinds. Proposed: the type. `answer_for_error` matches `Refusal` exhaustively and has no `EngineError` arm other than the 500 arm. A guardrail row forbids `ApplicationError::validation(` with a "not found" literal.

**Severity.** Medium. The risk is a wrong status (500 for a normal absence) and change amplification: one new refusal touches three layers.

**Status.** Known for the shapes and the two paths. Inferred that a user can reach the 500 path for a missing Game (`view_query` reads the active Game, which the catalogue keeps alive).

### F4. The "names the last Message" rule and the delete rule exist in the domain, in the guard and in the template

**Braid.** A rule about what a request may do (it must name the last Message; the story keeps one Message) is mixed with the guard mechanism and with the HTML template.

**Evidence.**
- `src/domain/model/generation.rs:282-288`, `JobPlan::require_last`: `if tail.last.id == named { Ok(()) } else { Err(PlanError::LastMessageChanged) }`.
- `src/application/generation/gate.rs:513`, `switch_swipe`: `if last.last.id != message { return Err(NotAccepted::LastMessageChanged); }`.
- `gate.rs:554`, `delete_last`: the same check again, then `if !last.can_delete()` (`Tail::can_delete`, `tail.rs`).
- `gate.rs:516`: `switch_swipe` checks `index >= last.last.swipes.len()`. `Message::set_active_swipe` (`message.rs:117-119`) silently ignores the same bad index.
- `src/adapters/driving/http/templates.rs:25`: `{% if loop.last && entries.len() > 1 %}` shows Delete. `{% if loop.last && (entry.log_type == "narration" || entry.log_type == "input") %}` shows the Swipe controls. Retrigger instead comes from the domain (`entry.show_retrigger`, from `Tail::retrigger_allowed`).

**Behaviour to keep.** Swipe switch and delete answer 409 when the named Message is not the last. Delete answers 400 on the last remaining Message. A bad Swipe index answers 400. The dashboard shows Delete, Swipe and Retrigger only on the last entry.

**Separation move.** Put the last-Message request rules on `Tail`: `Tail::accept_switch(named, index) -> Result<SwipeAt, PlanError>` and `Tail::accept_delete(named) -> Result<u64, PlanError>`. The gate calls them and maps `PlanError` the way it does for a Job. `Tail` also gives the offered controls (`can_delete`, `can_swipe`, `retrigger_allowed`) to the view model, like `show_retrigger` today.

**Deletes.** The two inline id checks and the inline bounds check in `gate.rs`. The silent early return in `Message::set_active_swipe` (the index is checked once). The `entries.len() > 1` and `log_type` conditions in the template.

**Fence.** Today: none. Proposed: `NotAccepted::LastMessageChanged` is produced only through `From<PlanError>`. A guardrail row forbids `.last.id !=` in `src/application/generation/` and `loop.last &&` conditions other than a view-model flag in `templates.rs`.

**Severity.** Medium. The rules agree today. Each new last-Message control must repeat them in three places.

**Status.** Known.

### F5. A model call resolves its Connection twice, once in the Job and once in a resolver that the composition root binds to a preset type

**Braid.** Settings resolution policy (which Connection serves a call) is mixed with the mechanism of the provider call, and is written in two layers at two times.

**Evidence.**
- `src/application/pipeline/job.rs:584`, `call_plan`: `settings.connection_for(preset_type)` gives `max_tokens`, `max_context_tokens` and `max_history_tokens`.
- `src/bootstrap/wiring.rs:46-70`, `recorder_with_storage`: a `ProviderResolver` closure calls `resolver_storage.get_settings()?`, `settings.connection_for(preset_type)?` and `config.check_api_key_available()?` on every call. `LlmCallRecorder::provider()` (`llm_recorder.rs:42-44`) runs it inside `complete`.
- `wiring.rs:145-148`: four recorders, each fixed at boot to one `PresetType`. The narrator picks one with `recorder_for(generation.preset_type())` (`narration/narrator.rs`).
- A slot edit between the two reads pairs the token budget of one Connection with the model of another Connection in one call.

**Behaviour to keep.** A Connection or slot change takes effect on the next request, with no restart. A dangling reference fails the call. An empty Impersonate or Options slot uses the Narration Connection. Each call records its backend and model name.

**Separation move.** Resolve the Connection once, in the Job's `call_plan`. Pass the `LlmConnection` (or the provider built from it) into `LlmCallRecorder::complete`. The composition root then wires one recorder and one `provider_from_config` function, and holds no settings policy.

**Deletes.** The `ProviderResolver` closure and its settings read. Three of the four recorders, and `recorder_for`. The second `get_settings` per call. The `<unresolved: ...>` path of `provider_label`. The time window between the two reads.

**Fence.** Today: none. Proposed: `complete` takes `&LlmConnection`, so a call cannot run without the Connection that the plan chose. A guardrail row forbids `get_settings` in `src/bootstrap/wiring.rs` closures.

**Severity.** Medium. The mismatch needs a settings edit during a Job. The double place costs every change to Connection selection.

**Status.** Known for the two reads. Inferred for the mismatch; no test covers it.

### F6. A Message stores its kind three times, and two setters have no production caller

**Braid.** One fact (what kind of Message this is) is stored as `message_type`, as `kind`, and again as per-Swipe flags.

**Evidence.**
- `src/domain/model/message.rs:54-61`: `Message { message_type: MessageType, kind: MessageKind, ... }`. Both are stored as separate JSON columns (`storage/models/message.rs`, `transaction.rs:143`).
- `MessageType` follows from `MessageKind`: `TypedInput` and `ImpersonateInput` are `Input`, `Narration` and `EventNarration` are `Narration`. `MessageType::System` has no constructor in `src/`.
- `Message::new(message_type, kind, swipe)` (`message.rs:65`) accepts a mismatched pair. `GenerationOrder::write` (`generation.rs:94-135`) is the only place that builds the pair today, plus `gate.rs:780` and `opening.rs:21`.
- `Swipe { event_header, impersonated, ... }` (`message.rs:26-37`): `impersonated` repeats `MessageKind::ImpersonateInput`. `event_header` repeats `EventRecord::header_name` of `MessageKind::EventNarration`.
- `Message::impersonated()` (`message.rs:96`), `set_stored_inputs` (`:166`) and `set_event_header` (`:160`) have no caller outside tests.

**Behaviour to keep.** Stored rows still read. Prompts and the dashboard still label Input and Narration. A Retry keeps the kind of the last Message (`JobPlan::redo`). Each Swipe keeps its own guide text and Impersonate direction.

**Separation move.** Make `MessageType` a method, `MessageKind::message_type()`. `Message::new` takes only the kind. Read the event header from the kind. Drop the per-Swipe `impersonated` flag.

**Deletes.** The `message_type` field and column. The `impersonated` field and column. `Message::impersonated`, `set_stored_inputs`, `set_event_header`. The `message_type` field of `NewSwipe`. The mismatched-pair state. `MessageType::System`, if no stored row holds it.

**Fence.** Today: none. Proposed: the type. With no `message_type` field, a mismatch cannot be written.

**Severity.** Medium. Today the pairs agree because one function builds them. Every new kind must still update three places.

**Status.** Known. Guessed whether old stored rows hold `System`.

### F7. Every Swipe state holds full copies of World Characters

**Braid.** Static World data (the Character card, with its description and Triggers) is copied into the changing Game state (the Characters present of each Swipe).

**Evidence.**
- `src/domain/model/state/scene_state.rs:11`: `pub characters_present: Vec<CharacterCard>`.
- `game_rules.rs:67-71`: `world.characters.get(id).cloned()` into the state. `SwipeState::init_scenario_characters` does the same (`swipe_state.rs:80`, `:94`).
- In one generation the Triggers come from the World (`evaluate_triggers` reads `world.characters`), but the prompt reads the copies (`pipeline/job.rs:292`, `prompting/assembler.rs:506-519`).
- `GameViewQuery::get_character_headshots` (`games/view_query.rs`) looks each id up in the World again. The debug view keeps only ids.
- Today no path updates a stored Character: `seed_character` is `INSERT OR IGNORE`, and `bootstrap/load.rs` seeds only new ids. So the stale-copy risk is latent.

**Behaviour to keep.** The prompt lists the Characters present in id order with their card text. The stored key `npcs_in_area` of old rows still reads. A Character missing from the World is not present.

**Separation move.** Store `Vec<String>` (ids) in `SceneState`. Resolve ids against `GameWorld::characters` where a reader needs the card.

**Deletes.** A full card copy in every stored Swipe. The second source of Character data in one generation. The id re-lookup of `get_character_headshots` becomes the only lookup style. The dedupe on `n.id == *character_id` becomes a set operation on ids.

**Fence.** Today: none. Proposed: the type (`SceneState` holds ids). Add a guardrail row that no type under `src/domain/model/state/` holds a `CharacterCard`.

**Severity.** Medium. It is cognitive load and storage bloat today. It becomes a wrong state the day a Character edit path exists.

**Status.** Known for the copies. Inferred for the impact.

### F8. The stored default scenario of a World has no effect

**Braid.** Two meanings of "the default scenario" exist: the stored `default_scenario_id`, and "the first scenario in the list". Only the second one is used.

**Evidence.**
- `src/domain/model/world.rs`: `WorldManifest::default_scenario` and `WorldCard::default_scenario` both return `self.scenarios.first()`. Neither reads `default_scenario_id` (`world.rs:20`, `:49`).
- The id is still stored (`storage/models/world.rs`, `plumbing.rs` column `default_scenario_id`), declared in `data/schemas/world.schema.json`, and kept valid by the World editor (`http/worlds/handlers/worlds.rs:191-193`).
- `gate.rs:727` builds a new Game from `world.default_scenario()`.

**Behaviour to keep.** A World with no scenario starts with no scenario. The shipped Worlds start as they do now.

**Separation move.** Choose one meaning. Either `default_scenario()` returns the scenario that `default_scenario_id` names, else the first. Or delete the field.

**Deletes.** With the first choice: the "first" rule as an implicit default. With the second: the field, the column, the schema entry and the editor filter.

**Fence.** Today: none. Proposed: a unit test in `world_tests.rs` with two scenarios and a non-first default id.

**Severity.** Medium. A setting that the editor keeps has no effect, with no error.

**Status.** Known.

### F9. The domain has a second, debug-only Game status

**Braid.** One status fact has two models: `GenerationStatus` in the domain and `Status` in the application.

**Evidence.**
- `src/domain/model/state/generation_status.rs:10-18`: `GenerationStatus { Idle, Busy, Failed(GenerationFailure) }`.
- `src/application/games/view_query.rs:32-39`: `Status { Busy(Busy), Failed(GenerationFailure), Idle }`. `GameViewQuery::status` is the real rule.
- The only use of `GenerationStatus` is `view_query.rs:128-134`, which copies `Status` into `GenerationStatus` for `DebugStateView` (`application/debug/dto.rs:16`).

**Behaviour to keep.** The `/debug/state` JSON keeps its field names and values (`"Idle"`, `"Busy"`, `{"Failed": ...}`).

**Separation move.** Serialize the debug field from `Status` (or a serde-only projection in `debug/dto.rs`). Delete `GenerationStatus`.

**Deletes.** `GenerationStatus` and the mapping in `view_query.rs:128-134`.

**Fence.** Today: none. Proposed: none needed after the deletion.

**Severity.** Low.

**Status.** Known.

### F10. One LLM failure is turned into words in three places

**Braid.** The classification of a model failure is mixed with three sets of display words.

**Evidence.**
- `src/error.rs`, the `thiserror` `Display` of `LlmFailure`.
- `src/error.rs:268-305`, `EngineError::llm_error_string`: a second text for each `LlmFailure` variant (`"LLM Error: request timed out"`, and so on). Its callers are `llm_recorder.rs:140` and `:164`, which store it in `LlmMessage::error_message`.
- `generation_status.rs:204-225`, `GenerationFailure::from_engine_error`: a third classification into `GenerationFailureKind`, with its line words in `GenerationFailureKind::line`.

**Behaviour to keep.** The LLM record dialog and role health show the raw failure. The status column shows the short line.

**Separation move.** Store `error.to_string()` with an "LLM Error:" prefix at the recorder, so `Display` is the one long text. Keep `GenerationFailureKind` as the one classification.

**Deletes.** `EngineError::llm_error_string` and its second copy of the suffix helpers.

**Fence.** Today: none. Proposed: none needed after the deletion.

**Severity.** Low.

**Status.** Known.

## Design it twice

The top finding is F1. Both designs keep `apply` as the single entry point.

**Design A: the state names its own ids, and the rule order is part of the World view.**

```rust
impl MovementState {
    /// The next free added-room id: `dynamic_{n}`, one past the largest stored n.
    pub fn next_added_room_id(&self) -> String;
}
impl Room {
    pub fn added(id: String, name: &str, description: &str) -> Self;
}
pub struct GameWorld<'a> {
    pub map: &'a MapDef,
    /// Characters in id order: the order the Trigger check reads.
    pub characters: &'a [CharacterCard],
    pub persona_name: &'a str,
}
pub fn apply(state: SwipeState, result: &QuantifierResult, world: &GameWorld<'_>, kind: Kind)
    -> Result<RulesOutcome>;
```

**Design B: the caller passes the sources of variation in.**

```rust
pub struct RuleInputs<'a> {
    pub world: GameWorld<'a>,              // characters stay a HashMap
    pub new_room_id: &'a dyn Fn() -> String,
    pub trigger_order: TriggerOrder,       // ById | AsAuthored
}
pub fn apply(state: SwipeState, result: &QuantifierResult, inputs: &RuleInputs<'_>, kind: Kind)
    -> Result<RulesOutcome>;
```

**Caller burden.** A: the caller builds a sorted slice once (`CharacterCard::in_id_order` exists). B: every caller supplies an id function and an order policy, including the tests.

**Hidden knowledge.** A hides both rules inside the domain: the id scheme in `MovementState`, the order in the type of `characters`. B pushes the id scheme out to the Job, where it can go back to the clock.

**Failure semantics.** A has no new failure. A stored state with ids `dynamic_<secs>` still gives a free next id, because `n` is taken past the largest stored number. B can still collide if the injected function does.

**Deletes.** A deletes the clock read, the collision and the undefined order, and needs no new type. B deletes the clock read from the domain only, and adds a policy enum and a closure.

**Choice.** Design A. It removes the variation instead of moving it, and it keeps `apply` a pure function of values.

## Already separated

- Model layer purity on imports: `arch-lint.toml` `deny-scope-dep` from `model` to `server`, `narrative`, `application`, `storage` and `storage-models`.
- The plan of a request is a pure function: `JobPlan::for_request` reads the request and `Tail`, and returns `PlanError` (`generation.rs`).
- One write rule of a new Swipe: `GenerationOrder::write` builds the kind, the type, the maker, the stored inputs and the event header (`generation.rs:94-135`).
- No current-state record: `Tail::current_state` and `Tail::start_at` derive it from the stored Swipes (`tail.rs`), as `game_flow.md` documents.
- The Connection slots are one table: `CONNECTION_SLOTS` in `settings.rs` serves `connection_for`, `check_connection_slots`, `remove_connection` and `slot_field`.
- A Connection removal refuses before its first change, with a typed reason: `RemoveConnectionError { NotFound, LastConnection, InUse(Vec<Role>) }` (`settings.rs`).
- Role health is not stored in settings. It is derived from the newest LLM Message per role (`docs/specs/settings.md`, `view_query.rs`).
- The process environment is behind a seam: `LlmConnection::resolve_api_key_with` and `check_api_key_available_with` take the lookup as a function (`settings.rs:400`, `:414`).
- A stored failure keeps kind, named part and raw text. The line is derived at render: `GenerationFailure { kind, named, raw }` and `GenerationFailure::line`.
- A rusqlite error reaches `EngineError` only through `DatabaseContext::db_context` (`src/error.rs`).
- The story window headers and the saved-games page are pure rules: `StoryWindow::room_headers`, `saved_games_page.rs`.

## Rewrite horizon

The pure core (`game_rules`, `generation`, `tail`, `story_window`, `saved_games_page`, `settings` without serde) could be rewritten in about a week. Its rules have unit and property tests, and the specs state the behaviour. Three things block a clean rewrite:

- The stored JSON shape of the Swipe state. It has renamed keys (`npcs_in_area`, `npc_encounter_log`, `trigger_context`) and full Character copies (F7). Any rewrite must read old rows.
- The error types. They cross every layer, and the HTTP status depends on which path met an absence (F3).
- The serde defaults of the settings row (`settings_defaults.rs`, `#[serde(default = ...)]`). They are the real migration logic of old rows, and no test lists which old shapes must still read.

## Unknowns

- Whether a user can reach `EngineError::GameNotFound` as a 500 in practice. The active Game pointer normally keeps the Game alive. Not verified.
- Whether the connection mismatch of F5 has happened. No log or test shows it. Inferred from the code only.
- Whether any stored row holds `MessageType::System` (F6). No constructor exists, but old databases were not checked.
- Whether any author relies on the order of Trigger choice (F1). The shipped data has Triggers on two Characters (`gabriella`, `ranger`) in different Worlds, so the shipped Worlds may never have two matches at once. Guessed.
- The `movement` step sets `currently_meeting` for every present Character when the room changes (`game_rules.rs:104-110`). `apply_character_transitions` also sets it for each entered Character. The two writers of one field depend on order. I did not prove a wrong state, so it is not a finding.
- `settings.rs` keys the Connection slots by `PresetType`, while role health is keyed by `Role` (`Role::Narrator`, `Role::Trigger` and `Role::StoryMemory` all use the Narration slot). `SettingsService::update_connection` returns `(is_narrator, is_quantifier)` by string comparison. I suspect that the Role-to-slot map is written again in the Settings handler, but I did not trace it in full.

## Coverage

**Read in full:** `src/domain/model/{action,character,dock,game,generation,map,message,quantifier,saved_games_page,scenario,settings,story_window,tail,trigger,world}.rs`, `src/domain/model/state/{event_record,generation_status,message_types,mod,movement,scene_state,swipe_state}.rs`, `src/domain/model/utils/{game_name,game_rules,mod,name_uniqueness,opening,scenario_defaults,settings_defaults,world_defaults,xml}.rs`, `src/domain/mod.rs`, `src/domain/model/mod.rs`, `src/error.rs`, `src/application/errors.rs`, `src/application/settings_service.rs`, `src/application/prompt_preset_service.rs`, `src/application/world_catalogue.rs`, `src/application/persona_catalogue.rs`, `src/application/debug/{mod,dto}.rs`, `src/bootstrap/{run,wiring,logging}.rs`, `src/utils/cli.rs`, `src/lib.rs`, `arch-lint.toml`.

**Read for context only (parts):** `src/application/generation/gate.rs`, `src/application/pipeline/job.rs`, `src/application/games/{catalogue,view_query}.rs`, `src/application/agents/runner.rs`, `src/application/llm_recorder.rs`, `src/application/narration/narrator.rs`, `src/adapters/driving/http/utils/error.rs`, `src/adapters/driving/http/templates.rs`, `src/adapters/driving/http/worlds/handlers/worlds.rs`, `src/adapters/driving/http/settings/handlers/settings.rs`, `src/bootstrap/load.rs`, `src/domain/model/agent.rs`, `src/domain/model/utils/game_rules_tests.rs`, `src/domain/model/world_tests.rs`.

**Scope files not read in full:** none of the production files in scope. The excluded `src/domain/model/` files (`agent.rs`, `prompt_preset.rs`, `prompt_part.rs`, `generation_parameters.rs`, `llm_message.rs`, `llm_backend.rs`, `history_cut.rs`, `memory_entry.rs`, `template.rs`, `change.rs`) were read only for context, or not at all.
