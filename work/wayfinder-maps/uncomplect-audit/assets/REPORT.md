# Uncomplect audit of Chronicler Engine

Date: 2026-11-28. Tree: commit `e42069cf` plus the uncommitted work in the model call path (19 changed Rust files). Skill: `.agents/skills/uncomplect/SKILL.md`.

This report is the summary. The evidence for each finding, with the quoted code, is in the four area reports:

- [`areas/domain-config.md`](areas/domain-config.md): domain model, settings, World and Persona services, error types, bootstrap wiring.
- [`areas/storage.md`](areas/storage.md): storage adapter, seed flow, change numbers.
- [`areas/llm.md`](areas/llm.md): Agents, prompt assembly, narrator, ports, LLM transport, text check.
- [`areas/http.md`](areas/http.md): HTTP handlers, templates, dashboard scripts.

I read the core myself: the writer rule and guard (`gate.rs`), the Job, Autoplay, the Game catalogue, the active-Game pointer, the view reads, the transaction, the change counters and the error types. Four reviewer agents read the four areas above, each file in full. Each finding has an id (`U1` to `U29`) and names the area finding that it comes from.

**Epistemic status.** "Known" means that I opened the cited lines. A dagger (†) marks a row where only the area reviewer read the lines. "Inferred" and "guessed" are stated where they apply. Nothing was compiled or run.

## Verdict

`More complicated locally, simpler overall`

The moves below add about a dozen small types and named operations. Each one deletes a second copy of a decision. No move adds a lifecycle state, a framework or a port.

The audit proposes no new architecture. The places where time matters most are already explicit: the busy state of a Game (`Holder` in `gate.rs`), the Job and its Steps, and the transaction that only the guard can open. Guardrail rows fence them, and the `verify-gate` skill model-checks the guard. The owner-reviewed design `work/_closed/turn-state-model/assets/sketch-25-new-design.md` is the accepted design of that core. I report only where today's code defeats it.

What remains has three shapes:

1. **A decision is made once, and then made again where it is used.** This is the main shape, with about 20 cases. Examples: the Connection of a model call, the history cut, the test for an empty answer, the kind of a Message, the rules of the last Message.
2. **A value depends on something outside it.** The Game rules read the clock and the hash order. Role health depends on how many rows the LLM message log keeps. One generation depends on the moment each Step reads the settings.
3. **A rule lives in the wrong layer.** HTTP handlers hold the edit rules of settings and Worlds. The application layer knows the output markers of one model family. The domain types are the stored format.

## Complection table

### Group A: a wrong result or a silent failure can happen today

| Id | What is braided | Where | Effect today | Severity | Status |
|---|---|---|---|---|---|
| U1 | The Game rules, with the clock and the `HashMap` order | `domain/model/map.rs` `Room::new_dynamic`. `domain/model/utils/game_rules.rs` `fired_trigger` | Two rooms that are added in one second get one id, and the second replaces the first. When two Triggers match, the one that fires is undefined. `game_flow.md` says that the first one fires. | High | Known |
| U2 | The Agent configuration, with a silent default | `bootstrap/wiring.rs:149-156`: `AgentRunner::from_configs(..).unwrap_or_default()`. `domain/model/agent.rs`: `agent_type: String` | One wrong string gives a server that runs with no Quantifier and no Options, with no log line. `docs/specs/settings.md` says that a malformed settings file stops the boot. | High | Known |
| U3 | File reading, the skip policy and the database writes of the seed | `bootstrap/load.rs` `process_world_dir`, `seed_personas` | A bad `world.json` is skipped. A bad map file stops the loop, so each later World and each Persona is lost. `startup.md` says that a malformed file is skipped. | Medium | Known |
| U4 | The choice of a Connection, with the call mechanism | `application/pipeline/job.rs:584` `call_plan`. `bootstrap/wiring.rs:47-70` `recorder_with_storage` (`ProviderResolver`) | One model call reads its Connection twice. A settings write has no busy check. An edit between the two reads sizes the prompt for one Connection and sends it to another. | High | Known for the reads. Inferred for the mismatch: no test shows it |
| U5 | Role health, with the size limit of the LLM message log | `application/games/view_query.rs:249` `role_health`. `adapters/driven/storage/llm_messages.rs:11,39` | The log keeps the 50 newest rows of all Roles together. A Role that runs rarely (Trigger, Story memory) loses its newest attempt after 50 later calls. A failure then reads "no calls", although nothing succeeded. The comment in `role_health` states the opposite. | Medium | Known for the code. Inferred: 50 calls are about 13 to 16 Actions |
| U6 | The judgement of an answer, with the record of the call | `application/llm_recorder.rs` `complete_judged` (before the save). `application/narration/narrator.rs:153` (after the save) | An empty Narration is recorded as a success. The Narrator Role reads healthy while the Job fails. One fact has two failure kinds (`UnreadableAnswer`, `EmptyText`). | Medium | Known |
| U7 | The second try, with every kind of error | `application/llm_recorder.rs:76` `complete_read_tried_twice` | A failed record write after a good answer starts a second paid call. So do a configuration error, an HTTP 4xx answer and `AnswerTooLong`. | Medium | Known. This code has uncommitted work |
| U8 | A failed read, with the rendering | `http/prompt_presets/handlers/prompt_presets.rs:32-44` (`unwrap_or_default`, four times). `http/utils/fragment.rs` `render_or_error_fragment` | A storage fault shows an empty Prompt Presets part with status 200. | Medium | Known for the code. Inferred for what the player sees |
| U9 | A stored setting that nothing reads | `domain/model/world.rs:63,69`: both `default_scenario` functions return `scenarios.first()` | The World editor keeps `default_scenario_id` valid. A new Game ignores it. | Medium | Known |
| U10 | The class of a failure, its status code and its words | `http/utils/error.rs` `answer_for_error` with `AnswerPolicy` (about 30 call sites). `application/errors.rs` `into_engine_error` (9 call sites). `error.rs` `llm_error_string`. `games/catalogue.rs` `require_game` and `games/view_query.rs:57` | A missing Game answers 400 on one path and 500 on another. One database fault shows different words on four Games routes. An LLM failure has three sets of words. | Medium | Known |

### Group B: one rule has several homes, and they agree today

| Id | What is braided | Where | Effect today | Severity | Status |
|---|---|---|---|---|---|
| U11 | Form parsing, with the edit rules of settings, Worlds and prompt presets | `application/settings_service.rs:29` `update_settings` runs any closure. `http/settings/handlers/settings.rs` `set_role`, `save_text_check_handler`. `http/prompt_presets/handlers/prompt_presets.rs:283`. `domain/model/settings.rs:592` `set_active_preset` has no check | Any other caller can activate a preset in a mode that the preset does not allow. An unknown text-check mode becomes Disabled with no error. Two World handlers parse one field by two policies. | High | Known |
| U12 | The rules of a Message, with each caller of `Tx` | `adapters/driven/storage/transaction.rs` `insert_message`, `insert_swipe`, `set_swipe_text:246`, `set_swipe_state:258`. `generation/gate.rs:604,783,874` | Four call sites write Swipe 0 by hand. A text or state write to a wrong Swipe index succeeds and changes nothing. Three read paths treat a Message with no Swipe in three ways. | Medium | Known. Latent: every writer is in `gate.rs` |
| U13 | One fact stored three times: the kind of a Message | `domain/model/message.rs`: `message_type`, `kind`, `Swipe.impersonated`, `Swipe.event_header` | `Message::new` accepts a type and a kind that do not match. `MessageType::System` has no constructor. | Medium | Known. Guessed: no old stored row holds `System` |
| U14 | The rules of the last Message, in three layers | `domain/model/generation.rs:282` `JobPlan::require_last`. `generation/gate.rs:513,554`. `http/templates.rs:25` † | The template decides Delete and the Swipe controls from the window length and a string. Retrigger already comes from the domain. | Medium | Known |
| U15 | The plan of the history cut, with the rendering of the prompt | `application/narration/narrator.rs` `plan_cut`, `narrate`. `application/prompting/assembler.rs` `cut_prompt`, `cut_of` | One Narration computes its cut twice. The results agree only because the story memory reserve never reads the memory list. A comment and two tests hold that rule. | Medium | Known |
| U16 | A read model with no reader: the number of each kind of data | `adapters/driven/storage/changes.rs` `kinds_of_call` (40 arms), `kinds_of_write`. `domain/model/change.rs`. `assets/dashboard-screen.js:333` | The page compares `server` and `revision` only. Each new save path edits an enum, a map and a spec table. One stated reason is false: the Saved Games list orders by `updated_at`, not by the newest Message. | Medium | Known. `docs/specs/changes.md` specifies the numbers |
| U17 | The configuration of a generation, with the moment each Step reads it | `application/pipeline/job.rs`: `world_bundle()` in `room_check`, `narrate`, `analyse`, `update_state` and `options_step`. `narrate` loads once and holds the story memory writer | A settings or World edit during a Job gives one generation two configurations. Guardrail rule 7 pushed the story memory writer into `narrate`, so `narrate` calls two Roles. That breaks rule 8 of the accepted design, which has no guardrail row. | Medium | Known for the reads. The wanted freshness is the material question below |
| U18 | A failed call, coded as a confidence level | `application/agents/quantifier/utils/orchestration.rs:116,151,162`. `application/agents/runner.rs:72,76` | The fallback "keep the Characters present" is written twice. `QuantifierConfidence::Low` now means only "the call failed". | Medium | Known |
| U19 | The check-or-send rule of an Input, in the handler and in the service | `http/action/handlers/actions.rs` `action_check_handler`. `application/text_check_service.rs` `check_player_input` † | The handler holds the bypass, the auto-check flag and the fallback. The service checks Disabled again. | Medium | Known † |
| U20 | The domain types, as the stored format of the Swipe state | `domain/model/state/scene_state.rs:11`: `Vec<CharacterCard>`. Serde renames in `swipe_state.rs` and `event_record.rs`. `storage/utils/plumbing.rs` v28 and v30 † | Each Swipe row holds a full copy of each present Character. A domain refactor can break each saved Game. Two migrations deleted every Game. | Medium | Known † |

### Group C: smaller cases

| Id | What is braided | Where | Severity |
|---|---|---|---|
| U21 | Three hook traits with one implementation each, and no test fake | `application/agents/trait_def.rs`. `agents/runner.rs:61` matches the strings `"quantifier"` and `"options"` | Low |
| U22 | The output markers of a model family, in the application layer | `application/prompting/sanitize.rs`, `prompt_merge.rs`. `adapters/driven/llm/providers/chat_completions.rs` † | Low |
| U23 | A Role that crosses the recorder as a free string | `application/ports/llm_provider.rs` (`AGENT_*`). `games/view_query.rs:260` | Low |
| U24 | A second Game status that only the debug view uses | `domain/model/state/generation_status.rs:10` `GenerationStatus`. `games/view_query.rs:128`. The accepted design lists this type as deleted | Low |
| U25 | One screen load that reads the busy state up to six times, through three predicates | `http/layout/handlers/action_controls.rs` `busy_of_game`. `http/app_state.rs` † | Low |
| U26 | Test failure injection as a variant of the backend | `adapters/driven/storage/core.rs`: `Backend` has one variant and 41 one-arm matches. `BackendKind::Test` | Low |
| U27 | Dashboard copies of server rules | `assets/dashboard-errors.js` (the disclosure markup, three writers). `assets/dashboard-slash-menu.js` `SLASH_COMMANDS`. Hand-written `<option>` lists † | Low |
| U28 | Fence gaps | `tests/infrastructure/guardrails/walker_rows.rs`: no row for rule 8, and the rule 13 row does not see `story_memory_writer`. (Corrected 2026-11-28: the two dead-path guardrails in `layers.rs` were fixed by retro issue 50. `work/issues/pending/26` owns the dead exemption paths.) | Low |
| U29 | Three ways from a stored row to a domain value | `adapters/driven/storage/models/` (`DbGame::to_game` and others), `storage/mappers/`, and inline JSON parsing in `worlds.rs`, `docks.rs` and `stories.rs`. `message_type` has two decoders † | Low |

## Separation, deletion and fence for each finding

| Id | Smallest move | Deletes | Fence |
|---|---|---|---|
| U1 | `MovementState::next_added_room_id()`. `Room::added(id, ..)`. Trigger order is Characters in id order, then the Trigger index. | The clock read. The id collision. The undefined order. | A guardrail row bans `SystemTime::now` and `Utc::now` under `domain/model/`. A property test: `apply` gives one result. |
| U2, U21 | A closed `AgentType` enum. `build_app_graph` returns the error. `AgentRunner` holds `Option<QuantifierAgent>` and `Option<OptionsGeneratorAgent>`. The Job holds the story memory writer by its type. | `unwrap_or_default`. The unknown-type arm. The second default list (`runner.rs:28-33`). `trait_def.rs`. Three `dyn` fields. The `name()` methods. | The type. Serde refuses an unknown kind, so the boot stops. |
| U3 | `read_seed(data_dir) -> SeedSet { worlds, personas, skipped }`, then `apply_seed(&Storage, &SeedSet)`. | The second idempotence check. The `Upsert` branch that never runs. The loss that depends on the `read_dir` order. | The type: `apply_seed` takes only a `SeedSet`. |
| U4 | See "One deep interface". | `ProviderResolver`, `with_resolver`, `provider()`, `provider_label()`. Three of four recorders. `Narrator::impersonate_recorder` and `recorder_for`. The `<unresolved>` label. | The type: the recorder holds no provider. |
| U5 | The prune keeps the newest row of each Role. | The state "no calls" for a Role that ran. The false comment. | A storage test: the prune keeps the newest row of each Role. |
| U6 | The recorder refuses an empty answer before the save. | The empty-text branch of the narrator. The empty branch of `MemoryEntriesAnswer::read`. `complete_checked`. `GenerationFailureKind::EmptyText`. | The type: a reader gets a text that is not empty. |
| U7 | One `match` on `LlmFailure`, with no wildcard, decides the second try. The record write returns its own error type. | The paid second call after a write failure, a configuration error or a 4xx answer. | The exhaustive match: a new variant forces a decision. |
| U8 | Each renderer returns `Result<String>`. A part uses `?`. A dialog opener uses `render_response`. | `render_or_error_fragment`. Four `unwrap_or_default` calls. | The helper is gone. A guardrail row refuses `unwrap_or_default()` on a service call under `http/`. |
| U9 | `default_scenario()` reads `default_scenario_id` and falls back to the first scenario. | The dead setting. The other choice deletes the field, the column and the schema key. | A unit test. |
| U10 | A typed `Refusal { NotFound(Record), AlreadyExists, InUse, Invalid }`. `AnswerOutcome` owns its status code. The error kind chooses the text, once. | `AnswerPolicy` and its argument at about 30 call sites. The `StatusCode` argument. `ErrorAnswer::unbuilt`. 11 not-found strings. `llm_error_string`. `into_engine_error` and its 9 call sites. | An exhaustive match in `answer_for_error`. `ErrorAnswer` is the only way to build a non-2xx body. |
| U11 | Named edit operations on the services, such as `assign_role`, `activate_preset`, `set_text_check`, `edit_world`. The mode rule moves into `AppSettings::set_active_preset`, which returns a `Result`. | Four handler closures. Two get-then-update pairs and the window between them. One of the two parse policies. Id minting in the adapter. | Visibility: `update_settings` and `update_world` become `pub(in crate::application)`. |
| U12 | `Tx::append_message(&NewMessage) -> SwipeAt`. `Tx::add_swipe` takes the next index in SQL. A text or state write checks the affected row. | Four hand-written Swipe 0 writes. The double write in `save_input`. The repair in `ensure_valid_swipe_index`. The index read outside the transaction. | `insert_swipe` becomes private. |
| U13 | `MessageKind::message_type()`. `Message::new` takes only the kind. | The `message_type` field and column. The `impersonated` field and column. Three setters with no production caller. `MessageType::System`. | The type. This move needs a migration. |
| U14 | `Tail::accept_switch` and `Tail::accept_delete` return a `PlanError`. `StoryWindow` carries `LastMessageControls { can_delete, can_retry, can_retrigger }`. | The inline checks in `gate.rs`. Two template conditions. The `show_retrigger` patch. | The template gets flags only. |
| U15 | `plan_cut` returns a `PlannedCut` with private fields. `narrate` and `assemble` take it and only render. | The second cut and its prompt renders. The rule that the reserve must not read the memory list. | The type: `assemble` cannot run without a `PlannedCut`. |
| U16 | If the owner agrees: one `Revision` counter, `StorageCall::writes() -> bool`, and `GET /changes` answers `server`, `game` and `revision`. | `GameKind`, `EngineKind`, `ChangeKind`, `GameVersions`, the per-Game map, the 40-arm body, `forget_game` and its order rule. Most of 401 source lines, 1,257 test lines and the 261-line spec. | The type. |
| U17 | One `GenerationInputs` value for each generation. It holds configuration only: settings, presets, World, Game config. The Steps borrow it. Story records still load late, by id. Story memory writing becomes its own Step. | Four of five `world_bundle()` reads. The second settings read, in `hook_settings`. The two hand-set `writer.step` calls. The special case in `narrate`. | The rule 7 row keeps the story records and drops `WorldBundle`. A new row for rule 8: one Role for each function. |
| U18 | The Quantifier call returns `Err`. The runner is the only place that keeps the Characters present. The parser reads the answer in one pass. | The synthetic `Low` reading. `process_quantifier_result`. `static_character_result`. `QuantifierConfidence`. `MovementType`. The repeated JSON passes. | A guardrail row: `keeping_present` is called only in `agents/runner.rs`. |
| U19 | `TextCheckService::before_send(command) -> SendDecision { Preview(CheckResult), Send(JobRequest) }`. | Three fallback branches and the settings read in the handler. The second Disabled check. | `check_player_input` becomes private. |
| U20 | A versioned `StoredSwipeState` in `storage/models/`. `SceneState` holds Character ids. | The card copy in each Swipe row. The serde renames in the domain. "Delete every Game" as the upgrade route. | A guardrail row: no `CharacterCard` under `domain/model/state/`. This move needs a migration. |
| U22 | The adapter returns text with no markers. `merge_single_user_message` moves into the adapter. | The sanitise step of the recorder. Two exemption rows in `free_fn.rs`. | `deny-scope-dep` from `application` to `driven-llm`. It holds today. |
| U23 | The recorder takes a `Role`. | `AGENT_DIALOGUE` and its mock branch. The public `AGENT_*` constants. | The type. |
| U24 | The debug view serializes from `Status`. | `GenerationStatus` and its mapping. | None needed. |
| U25 | The screen load reads `busy` once into `ScreenView`. | `busy_of_game`. The adapter calls of `is_busy` and `autoplay_holds`. | `PartRenderer` gets the snapshot. |
| U26 | Failure injection becomes a field of `Storage`. `Backend` becomes a struct. | 41 one-arm matches. `BackendKind::Test`. `StorageCall::SeedGameRow`. | The type. |
| U27 | One `<template>` for the disclosure. The server renders the command list. Each `<select>` uses `SelectOptionView`. | The script copies. Ten hand-written `<option>` lines. | A guardrail row for each copy. |
| U28 | Add the rule 8 row. Let the rule 13 row see the writer. | The gap in the two fences. | The rows. |
| U29 | One path: a `FromSql` impl for each JSON column type, and one `from_row` for each record. | The `mappers/` folder. The `*_json: String` fields and their parses. The second map parse in `worlds.rs`. The second decoder of `message_type`. | A guardrail row allows `serde_json::from_str` under `storage/` only inside a `FromSql` impl. |

## Domain language

**Terms to add.** Each one names a thing that the code already has, but that has no single name.

- **Call plan**: the Connection, the call settings and the token budget of one model call. The Job decides it once. (`CallPlan` exists as a private type in `job.rs`, without the provider.)
- **Planned cut**: the history cut that the Job planned for one Narration. The narrator call renders with it.
- **Refusal**: an expected "no" to a request: not found, already exists, in use, or invalid. It is not a failure of the engine. Today `NotAccepted` covers the Job path, and the other paths use strings.
- **Generation inputs**: the configuration that one generation uses from its start to its end.
- **Seed set**: the content of the seed files as a value, with the list of the skipped files.

**Terms that carry more than one meaning today.**

- **Step**: `CONTEXT.md` defines it as a part of a Job that the player sees. In `job.rs` a Step is also the scope in which a loaded record is fresh (guardrail rule 7), and a tracing span. Story memory writing is a Step for the player, but not a `run_step`.
- **`PresetType`**: one enum names a family of prompts, a Connection slot and the identity of a recorder.
- **`Low` confidence**: it now means "the call failed".
- **Kind of data**: a term with a spec and no reader (U16).
- **Hook and Agent**: each Hook holds at most one Agent, so the two words name the same three things (U21).

## One deep interface: the model call

The deepest seam in the findings is one model call. It collects U4, U6, U7 and U23.

```rust
// application/pipeline/job.rs: the Job decides this once for each call.
struct CallPlan {
    provider: Arc<dyn LlmProvider>, // built from the Connection that is read here
    settings: CallSettings,
    budget: TokenBudget,
}

// application/llm_recorder.rs: mechanism only.
impl LlmCallRecorder {
    /// One try. The narrator uses it.
    pub fn call(&self, plan: &CallPlan, role: Role, prompt: &[PromptPart])
        -> Result<Answer, CallError>;

    /// A second try when `LlmFailure::earns_second_try` allows it. The Agents use it.
    pub fn call_read<T>(&self, plan: &CallPlan, role: Role, prompt: &[PromptPart],
        read: impl Fn(&Answer) -> Result<T, Refused>) -> Result<T, CallError>;
}

enum CallError { Failed(LlmFailure), Refused(Refused), NotRecorded(EngineError) }
```

The interface hides the record of each try, the empty-answer rule, the second try and the label of the Role. The caller supplies only what it decides: the plan, the Role, the prompt and the reader.

**Designed twice.** The other design keeps the settings read in the recorder: `recorder.session(preset_type)` reads the settings once and returns a handle with the provider and the Connection. It changes fewer signatures. But the recorder still reads storage, so the record of a call stays mixed with the choice of a Connection, and only bootstrap can build the storage closure. The design above puts the choice where the budget is already chosen. It deletes `ProviderResolver` and three recorders, and the tests keep `ScriptedModel`. The comparison is in `areas/llm.md`.

**Behaviour to keep.** A Connection edit applies with no restart, because the next call plans again. A dangling Connection id or a missing API key fails the call as a configuration error. An empty Impersonate or Options slot uses the Narration Connection. Each try leaves its own LLM message.

## Pure decision types

| Type or function | It decides | Its input |
|---|---|---|
| `LlmFailure::earns_second_try() -> bool` | Which failure gets a second try | The failure |
| `Refusal` | The class of an expected "no" | The request and the records |
| `LastMessageControls` | What the page may do with the last Message | `Tail` |
| `PlannedCut` | Which Messages leave the history, and the story memory space | Entry sizes and the budget |
| `SendDecision` | Preview or send | The Input and the text-check settings |
| `SeedSet` | What to seed and what was skipped | The seed files |
| `AgentType` | Which Agents exist | The settings |
| `MovementState::next_added_room_id` | The id of an added Room | The stored state |

Each one is a value or a function of values. None of them reads storage, the clock or the settings.

## Effects and lifecycle

**Lifecycle.** No change. The busy state of a Game is an explicit enum (`Holder::Job`, `Holder::Autoplay`), a Job id check refuses a write after a stop, and `JobWriter::drop` ends the holder. The `verify-gate` skill checks these in a TLA+ model. The Autoplay loop owns its Budget and its Cycles in one task. I found no hidden mode that needs a state machine.

**Effects that sit inside decisions today.**

| Effect | Where it sits | Where it goes |
|---|---|---|
| The clock | `Room::new_dynamic` in the domain | Removed. The id comes from the stored state (U1). |
| A settings read | Inside the recorder, for each call, each try and each log label | The Job, once for each call (U4). |
| File reads | In the same loop as the database writes of the seed | `read_seed`, before `apply_seed` (U3). |
| The record write | Inside the second-try loop | Outside the loop, with its own error type (U7). |
| A storage read | In each part renderer, with the failure hidden | The renderer returns the failure (U8). |

**Already at the edge.** A model call never runs inside a database transaction: the Job calls the model, and then opens a short transaction through `JobWriter`. Expected refusals of the Job path are typed (`NotAccepted`, `PlanError`).

## State count: old and proposed

| What | Today | After |
|---|---|---|
| Reads of the Connection for one model call | 2, and more with the log labels and a second try | 1 |
| Recorders that boot wires | 4 | 1 |
| Failure kinds for an empty answer | 2 | 1 |
| Type and kind pairs that a Message can hold | 12, of which 4 are legal | 4 |
| Outcomes of a Quantifier call | 3 confidence levels and `Err` | `Ok` or `Err` |
| Homes of the Quantifier fallback | 2 | 1 |
| Types for the status of a Game | 2 | 1 |
| Homes of the rules of the last Message | 3 | 1 |
| History cuts for one Narration | 2 | 1 |
| Reads of the World in one generation | 4, and 1 more for Options | 1 |
| Inputs that choose an HTTP failure answer | A status code, an outcome and a text policy, each chosen alone | The outcome |
| Answers of a failed render | 3: status 500, status 200 with an error fragment, status 200 with an empty part | 1, and 2 named fallbacks |
| Busy reads in one screen load | Up to 6, through 3 predicates | 1 |
| Agent slots | 3 `dyn` slots that a string match fills | 2 optional Agents and 1 fixed writer |
| Change numbers | 8 kinds and `revision` | `revision`, if the owner accepts U16 |
| New lifecycle states | | 0 |

## What becomes impossible, what becomes obvious

**Impossible.**

- A prompt that is sized for one Connection and sent to another.
- Two different results of the Game rules for one Swipe state.
- A server that runs with no Agents because of one wrong string.
- A Message whose type does not match its kind, and a Message with no Swipe 0 from the `Tx` API.
- A preset that is active in a mode that it does not allow, through any caller.
- A second paid call after a failed record write.
- A failure answer whose status code and outcome disagree.

**Obvious.**

- Where a Connection is chosen: `Job::call_plan`.
- Which failures get a second try: one `match`.
- What an edit of the settings can be: the methods of `SettingsService`.
- What the page may do with the last Message: three flags from `Tail`.
- What a seed run skipped: `SeedSet.skipped`.

**What disappears** is the "Deletes" column above.

## Rewrite horizon

| Unit | Production lines | Could one person rewrite it in about a week? | What blocks it |
|---|---|---|---|
| Game rules and plan rules (the pure domain) | | Yes (inferred) | The stored JSON shape of the Swipe state (U20). The serde defaults of the settings row are the real migration logic, and no test lists the old shapes. |
| Model call path: recorder, three Agents, parsers | About 1,000 | Yes, after U4 | Four recorders that only bootstrap can build. |
| `application/prompting/assembler.rs` | 681 | No | The cut and the rendering are one unit (U15). |
| The Job | 614 | Yes | Nothing structural. U17 is local. |
| Autoplay | 275 | Yes | Nothing. |
| Writer rule and guard (`gate.rs`) | 942 | No, and that is intended | It is the stable core: a TLA+ model, guardrail rows and a documented lock order. |
| Storage adapter | 4,386 | No | The domain-shaped stored JSON (U20). 35 ordered migrations in one function †. Test files that reach in through `StorageCall`, `TxWrite` and `with_backend_mut` †. |
| HTTP adapter, Rust | 5,559 | Yes (inferred) | Rules that live in handlers and that no spec states (U11, U19). |
| Dashboard scripts | About 1,800 † | No | Only the browser tests describe the morph keep rules and the screen waiters. |

## Moves that I rejected: more machinery, no net simplification

- **A statechart or a state machine library for the busy state.** The enum is explicit and model-checked. A library adds a dependency and deletes nothing.
- **A typed effect system.** The project has none. The skill says that plain code is the simpler choice in that case.
- **A storage port trait.** The docs record the decision that storage is concrete. No second implementation exists.
- **A stored active-Game pointer.** The boot picks the newest Game of the World, as `startup.md` documents. A stored pointer adds a record and a second source of truth.
- **A stored busy state.** The docs record that a restart leaves every Game idle.
- **The removal of the pass-through reads in `GameViewQuery`.** They exist because the HTTP layer must not import storage.
- **A nested `run_step` for the story memory label only.** U17 removes the cause.

## Earlier decisions that answer some findings

Added after the overlap check (`overlap.md`). Earlier owner decisions already answer six findings:

- U1, the fence only: the clock ban was measured and not adopted (hex-comparison, ticket 16).
- U5: the LLM log stays a debug record of 50 rows (owner, 2026-10-31, in fable-audit's decisions).
- U7: one more try when the call fails or its reader refuses (long-term-memory-and-state, ticket 20).
- U18: the `Low` reading that keeps the Characters present is the accepted path (prompt-flexibility, ticket 23; fable-audit D20).
- U21: the hook traits are a design preference (hex-comparison, ticket 16).
- U26: keep the `Backend` enum (platform-choice, ticket 11).

## Watch items, not findings

These delete no code, so they are not findings. I record them because they surprised me.

- `Cargo.toml` has `default = ["testing"]`, and `build.py` never builds without the default features. So the shipped binary holds the storage failure injection and `AutoplayPause`. `AutoplayPause::hold` can panic through `assert!`. The code comments say that this is deliberate.
- An Autoplay run records why it ended (`RunEnd`) only in the log. The player does not see the reason.
- One failure slot of a Game holds a Job failure, a refused request and a failed edit. `GenerationFailureKind::Contradiction` also names a failed storage write. A failed event Narration loses its raw text in `GenerationFailure::of_generation`.
- The comment at `storage/core.rs:259` says that the `updated_at` touch orders Games that hold no Message. Each production Game has an opening Message. The real effect of the touch is the order of the Saved Games list.
- `GameCatalogue::create_game` reads the World, and then the guard reads it again to build the opening.

## Risks

- **Uncommitted work.** The model call path has uncommitted changes (the single second-try loop, the reader refusals). U6, U7 and U18 touch the same code. Do them after that work lands.
- **Stored data.** U13 and U20 change stored columns and stored JSON. Each needs a migration that reads the old rows.
- **Specs.** U16 changes `docs/specs/changes.md`. U6 changes the words for an empty answer. U8 changes answers that tests can pin. I did not read the tests of the HTTP area.
- **The guard model.** U12 and U14 change functions in `gate.rs` that `verify-gate` tracks by hash. Run the skill after them.
- **Reach.** The mismatch of U4 is inferred from the two reads. No log and no test shows that it happened.
- **Review depth.** I did not open each line that the area reviewers cite. The rows with a dagger rest on their reading.

## The one material question

**Inside one generation, must each Step read the newest configuration, or does the whole generation use the configuration that it started with?**

Today each Step reads the settings and the World again, except `narrate`, which loads once. Scenario 6.4 of `docs/specs/actions.md` fixes one point only: the event Narration, which is a new generation, uses the preset that is active when it runs. No scenario that I found says which Connection the Quantifier call uses when the settings change while the narrator call of the same generation runs.

The answer decides U17, and it decides how far U4 goes: one plan for each call, or one set of inputs for each generation. I recommend one set of inputs for each generation. It satisfies scenarios 6.4, 20.8 and 20.14 as they are written, and it makes the room check, the prompt and the Game rules of one generation use one World.

Three smaller decisions also belong to the owner:

- U16: is a reader planned for the per-kind change numbers? If not, they can go.
- U9: does a new Game read `default_scenario_id`, or does the field go?
- U6: which words does the player see for an empty answer?

## A possible order of work

1. **Small corrections that need no decision:** U1, U2, U3, U5, U8, U9, U24, U28.
2. **The model call:** U4 first, then U6, U7, U23, U22 and U18.
3. **The inputs of a generation:** U17 and U15, after the material question.
4. **Refusals and answers:** U10 first, then U11, U19 and U14.
5. **The stored shape:** U12, U13 and U20 with their migrations, then U16, U26 and U29.
