# Uncomplect audit: llm

## Verdict

The braid that matters most is the choice of Connection mixed into the call mechanism. The Job reads the Connection once to size the prompt (`Job::call_plan`). Then each `LlmCallRecorder` reads the settings again, on every call, every retry and every log label, to pick the provider (`ProviderResolver`). One Job can therefore size a prompt for one Connection and send it to another. This braid is also why there are four recorders, two recorders in the Narrator and two recorder arguments in `AgentRunner`. The second braid is the rule for "what counts as a failed answer". The Agents decide it inside the recorder, before the save. The narrator decides it after the save. So the same empty answer gets two failure kinds and two role-health outcomes.

## Findings

### F1. The Connection of one call is read at plan time for the budget and again at call time for the provider

- **Braid.** Which Connection serves a call is a value that the Job decides once. Today it is also decided again by the call mechanism (the recorder), every time it runs. The two decisions can see different settings rows.
- **Evidence.**
  - `src/application/pipeline/job.rs` `Job::call_plan`: `let connection = Self::read(Record::Settings, settings.connection_for(preset_type))?;`. This builds `TokenBudget { max_context_tokens: connection.resolve_max_context_tokens(), ... }`.
  - `src/bootstrap/wiring.rs` `recorder_with_storage`: `let resolve: ProviderResolver = Arc::new(move || { let settings = resolver_storage.get_settings()?; let config = settings.connection_for(preset_type)?; ...`. This closure runs inside `LlmCallRecorder::complete_judged` (`let provider = self.provider()?;`).
  - The same resolver runs for each log line through `LlmCallRecorder::provider_label`. Callers are `memory/agent.rs:48`, `options/utils/orchestration.rs:46`, `quantifier/utils/orchestration.rs:85` and `narrator.rs:56`. It also runs once more per second try. One Agent call can read the settings four times.
  - Consequences in the wiring: four recorders, one per preset slot (`build_app_graph` lines 145–148). `Narrator` holds `recorder` and `impersonate_recorder` and picks with `recorder_for(preset_type)`. `AgentRunner::from_configs` takes `quantifier_recorder` and `options_recorder`.
  - The stated reason for the resolver is on `ProviderResolver`: "so a dashboard change to the narrator or quantifier connection takes effect on the next call without a restart." A resolve once per Job keeps that reason: the next Job sees the change. `Job::narrate` already promises one load for the cut.
- **Behaviour to keep.** A Connection edit applies without a restart. A dangling Connection id or a missing API key still fails the call as a configuration error. The StoryMemory writer keeps the Narration (System) slot.
- **Separation move.** `call_plan` builds the provider from the Connection it already read, with the same factory as `ConnectionTestService` (`ProviderFactory`). `CallPlan` carries it. The recorder keeps only the save closure and takes the provider per call.
- **Deletes.** `ProviderResolver`, `LlmCallRecorder::with_resolver`, `provider()` and `provider_label()`. Three of the four recorders in `build_app_graph`. `Narrator::impersonate_recorder` and `recorder_for`. One of the two recorder parameters of `AgentRunner::from_configs`. Three to four settings reads per Agent call.
- **Fence today and proposed.** Today: none. The one-load rule is a comment on `Job::narrate`. Proposed: a type. The recorder's call method takes the resolved provider (inside an application-side `CallPlan`), and the recorder holds no provider field. Then a second read of the Connection cannot be written without a visible extra settings read in the Job.
- **Severity.** High. Change amplification: a new preset slot touches wiring, the Narrator or the runner, and the resolver. The wrong state is a budget of one Connection applied to another Connection's model.
- **Status.** Known for the reads. Inferred for how reachable the mismatch is: I did not check whether a settings write is refused while a Game is busy.

### F2. "A failed answer" is judged in two places, so one empty answer gets two failure kinds and two role-health outcomes

- **Braid.** Judging an answer (policy) and recording a call (mechanism) are combined for the Agents, but separated for the narrator. The narrator's judgement runs after the record is saved.
- **Evidence.**
  - `src/application/llm_recorder.rs` `complete_judged`: `result.text = sanitize_llm_output(&result.text); let verdict = judge(&result); ... message.error_message = verdict.as_ref().err().map(EngineError::llm_error_string); (*self.save_fn)(&message)?;`. A refusal by an Agent's reader becomes a failed row, and role health reads that row.
  - `src/application/narration/narrator.rs` `narrate` calls the plain `.complete(...)`, which passes `|_| Ok(())`. After the row is saved as a success, it checks `if text.trim().is_empty() { return Err(GenerationFailure::new(GenerationFailureKind::EmptyText, "the answer was empty")) }`. The Narrator Role shows healthy while the Job fails.
  - The transport already turns empty `content` into `LlmFailure::EmptyResponse` (`transport/utils/response.rs` `parse_chat_response`). `GenerationFailure::from_engine_error` maps that to `UnreadableAnswer`. So an answer empty on the wire reads "could not be read". An answer that becomes empty only after sanitising reads "gave an empty answer". The fact is the same.
  - `memory/parser.rs` `MemoryEntriesAnswer::read` repeats the empty-after-sanitise check: `if text.is_empty() { return Err(LlmFailure::EmptyResponse { ..., finish_reason: None }` .
  - `LlmCallRecorder::complete_checked` is the seam that would let the narrator judge before the save. It has no caller except `complete`.
- **Behaviour to keep.** An answer with no text after sanitising fails the Job, and no Message is saved. The Agent rows keep their refusal reasons. A truncated Narration is still accepted, and a truncated writer answer is still refused.
- **Separation move.** `complete_judged` refuses an empty sanitised text with `LlmFailure::EmptyResponse`, before any reader runs and before the save. The narrator keeps calling `complete`.
- **Deletes.** The narrator's empty-text branch. The empty branch of `MemoryEntriesAnswer::read`. `complete_checked`. `GenerationFailureKind::EmptyText`, its only producer is the narrator. Its line moves to the `EmptyResponse` mapping if that wording is wanted.
- **Fence today and proposed.** Today: none. Proposed: a type. A reader receives an answer whose text is a non-empty newtype, so no reader can see or re-check empty text.
- **Severity.** High. Wrong state: the health cell disagrees with the Job failure. Cognitive load: one fact has two kinds.
- **Status.** Known. I did not test how often sanitising alone empties an answer.

### F3. The second try retries every error, including the record write and permanent failures

- **Braid.** The retry policy is combined with every failure, whatever its kind. A failure to write the record is treated as a failure of the call.
- **Evidence.**
  - `llm_recorder.rs` `complete_read_tried_twice`: `let Err(error) = &outcome else { break }; ... outcome = self.complete_read(...)`. No error kind is checked.
  - On the success path `(*self.save_fn)(&message)?` turns a good answer into an `Err`. That `Err` starts a second paid call. On the failure path the same write failure is only logged: `if let Err(save_error) = (*self.save_fn)(&failure) { tracing::warn!(...) }`. The test `complete_propagates_closure_save_error` pins the success-path propagation.
  - `self.provider()?` errors are retried too: `connection_for` and `check_api_key_available` failures. So are HTTP 4xx answers (`LlmFailure::Http`). So is `AnswerTooLong`, which is resent with the same prompt and the same `max_tokens`.
  - `src/error.rs` documents `Http { status, body }` as "captured for forensics and retry decisions", but no code reads `status`.
  - The documented rule (agent_system docs) is a second try "on provider failure or parser refusal". A storage write failure is neither.
- **Behaviour to keep.** One more try with the same prompt after a transient provider failure or a reader refusal. Each try leaves its own row.
- **Separation move.** One exhaustive `match` on `LlmFailure`, with no wildcard, decides whether an error earns a second try. The record write returns its error as a value outside that loop.
- **Deletes.** The paid second call after a write failure, a configuration error or a 4xx answer. The asymmetric handling of a write failure on the two paths.
- **Fence today and proposed.** Today: none. Proposed: a type. A retry predicate on `LlmFailure` with an exhaustive match, so a new variant forces a decision. A distinct error type for the record write, which the predicate cannot accept.
- **Severity.** Medium. The risk is cost and a longer busy Game, not a wrong game state.
- **Status.** Known for the code paths. Inferred for the cost impact.

### F4. The Quantifier's "keep the Characters present" fallback is written twice, behind a confidence value that now only means "the call failed"

- **Braid.** A call failure (an effect) is encoded as a confidence level (a value of the reading). That value is then decoded back into the fallback, which the runner also applies.
- **Evidence.**
  - `quantifier/utils/orchestration.rs` `quantify_room_with_llm_call`: on `Err(error)` it builds `QuantifierReading { characters: QuantifierParseResult { character_ids: Vec::new(), confidence: QuantifierConfidence::Low }, ... }`.
  - `process_quantifier_result` maps `QuantifierConfidence::Low => static_character_result(world, ...)`, which calls `QuantifierResult::keeping_present(world.present)`.
  - `agents/runner.rs` `after_narration`: `agent.run(input, settings).unwrap_or_else(|e| { ...; QuantifierResult::keeping_present(input.world.present) })`.
  - `parser.rs` `read_room_report` refuses every `Low` reading. So after the uncommitted change, `Low` reaches `process_quantifier_result` only through the synthetic reading built on failure.
  - The High and Medium branch filters ids by `world.characters.contains_key(id)`. The parser already filtered by `known_ids`, which is built from the same `world.characters`.
  - `QuantifierReading::into_result` drops `movement_type`, so `MovementType` feeds only a log line.
  - `read_room_report` calls `try_parse_json_full` again only to get the error text. `parse_with_movement` and `extract_characters` each called it before. One refused answer runs up to three JSON passes of three shapes each.
- **Behaviour to keep.** A failed or missing Quantifier keeps the Room and the Characters present, and the Job continues. The Medium text fallback still accepts an answer that names known ids.
- **Separation move.** `determine_characters_present` returns the `Err` of `complete_read_tried_twice`. The runner stays the only place that applies `keeping_present`. The parser returns `Result<QuantifierReading, String>` in one pass.
- **Deletes.** The synthetic `Low` reading. `process_quantifier_result`. `static_character_result`. `QuantifierConfidence` (no downstream reader once `Low` is gone). `MovementType`. The repeated `try_parse_json_full` calls.
- **Fence today and proposed.** Today: none. Proposed: a type, `AfterNarrationAgent::run` returns `Err` on a failed call. Also a guardrail row: `QuantifierResult::keeping_present` may be called only from `agents/runner.rs`.
- **Severity.** Medium. Change amplification: the fallback rule needs two edits. There is no wrong state today.
- **Status.** Known.

### F5. The history cut is computed twice per Narration, and the two results agree only by reasoning

- **Braid.** The history cut (a policy that the Job plans) is combined with rendering (the mechanism of the narrator call). The narrator call computes the cut again from new inputs.
- **Evidence.**
  - `job.rs`: `let cut = self.narrator.plan_cut(&order.generation, &planned, &preset, call.budget);`. Later the Job calls `self.narrator.narrate(..., &NarrationValues { memory_entries: &shown, ..planned }, ...)`.
  - `narrate` → `PromptAssembler::assemble` → `render_and_fit` → `cut_prompt` → `cut_of` runs the whole cut again. `cut_of` calls `cut_with_reserve` twice, and each call renders the prompt in `excess_chars` and for `room_tokens`. One Narration renders the prompt about six times.
  - Equality depends on `cut_of` reading only `self.memory_entries.entries().is_empty()`. The comment says: "The reserve never reads the list, so the planned cut and the cut of the call that shows the list are one." Two tests guard it (`narrator-plan-cut-matches-the-call` and the assembler row test).
- **Behaviour to keep.** The cut that chose the leaving Messages is the cut that the call sends. The StoryMemory block gets half the history space, minus the overflow guard.
- **Separation move.** `plan_cut` returns a `PlannedCut` (the `HistoryCut` and `memory_space`, as in today's private `ReservedCut`). `narrate` and `assemble` take it and only render.
- **Deletes.** The second cut computation and its renders. The rule that the reserve must never read the entry list. The two "plan matches call" tests become true by construction.
- **Fence today and proposed.** Today: two tests and a comment. Proposed: a type. `PlannedCut` has private fields and only `plan_cut` builds it. `assemble` cannot run without one.
- **Severity.** Medium. Wrong state is guarded by tests today. Cognitive load is high, because every change to `cut_of` must keep an unstated invariant.
- **Status.** Known.

### F6. Knowledge of model output formats lives in the application layer

- **Braid.** Details of a model's chat template (transport knowledge) are combined with the application's recording of a call.
- **Evidence.**
  - `application/prompting/sanitize.rs` `sanitize_llm_output` strips `<channel|>`, `<thought>…</thought>`, `<|channel>thought…<channel|>` and `<|turn>model`. `LlmCallRecorder::complete_judged` calls it.
  - The adapter `chat_completions.rs` `close_gemma4_thinking_channel` appends the matching Gemma markers. Its doc says "`sanitize_llm_output` removes any marker that still leaks". One Gemma concern lives in two layers.
  - `application/prompting/prompt_merge.rs` `merge_single_user_message` has one caller, the adapter (`chat_completions.rs:11`).
  - `prompt_merge.rs` and `sanitize.rs` are on the grandfathered `PATH_EXEMPT_PATHS` list in `tests/infrastructure/guardrails/free_fn.rs`, which says "The plan is to eventually get rid of them".
- **Behaviour to keep.** `raw_response_json` keeps the markers. `parsed_response` and every reader get text without markers. Single-user-message merging stays a per-Connection option.
- **Separation move.** `ChatCompletionsBackend` returns marker-free text in `LlmCallResult.text`, with the raw body unchanged. `merge_single_user_message` moves into the adapter. `json_object_in` stays with the parsers that use it.
- **Deletes.** The sanitise step and its import in the recorder. The `prompt_merge.rs` exemption row. The cross-layer Gemma comment. The `sanitize.rs` row also goes if `json_object_in` moves under `agents/`.
- **Fence today and proposed.** Today: `ports` cannot import `driven-llm`, but there is no `application → driven-llm` rule. Proposed: add `[[deny-scope-dep]] from = "application" to = ["driven-llm"]`. It holds today, because no application file imports `adapters::driven::llm`. Also a written contract on `LlmCallResult::text`: the text has no chat-template markers.
- **Severity.** Medium.
- **Status.** Known for the facts. Inferred that `<thought>` is only a model-format concern.

### F7. The three hook traits each have one implementation, and the runner dispatches by a kind string

- **Braid.** When an Agent runs (the hook) is combined with which Agent runs (the kind), through a string match on configuration.
- **Evidence.**
  - `agents/trait_def.rs` defines `BeforeNarrationAgent`, `AfterNarrationAgent` and `EndOfJobAgent`. Each has exactly one `impl` in `src` and `tests`. Tests fake at the `LlmProvider` port (`ScriptedModel`), not at these traits.
  - `runner.rs`: `match config.agent_type.as_str() { "quantifier" => ..., "options" => ..., other => Err(...) }`. A second config "replaces the first" with only a warning.
  - `QuantifierAgent::from_config(_config, ...)` and `OptionsGeneratorAgent::from_config` ignore the config. `name()` serves only log lines.
  - The stated reason (`agent_system_design.md`): "The trait-plus-runner shape keeps the Job indifferent to which optional Agents exist. Adding an agent of a known type is a wiring change." The facts that defeat it: each hook holds at most one Agent, so a second Agent of a known type can only replace the first. Each result type is specific to one Agent (`QuantifierResult`, `OfferedSet`, `Vec<MemoryEntry>`), so a new Agent needs a new hook anyway.
- **Behaviour to keep.** The `enabled` flags in `settings.json`. The defaults when `agents` is empty. A missing Agent keeps the Characters present or makes Options unavailable.
- **Separation move.** `AgentRunner` holds `Option<QuantifierAgent>` and `Option<OptionsGeneratorAgent>`, built from the two `enabled` flags. The Job holds `StoryMemoryWriter` directly.
- **Deletes.** `trait_def.rs`. Three `Box`/`Arc<dyn …>` fields. The `name()` methods. The "replaces the first" path. The unused `from_config` parameter.
- **Fence today and proposed.** Today: the compiler checks the result type per hook. Proposed: concrete types. A typed `agent_type` enum in `AgentConfig` instead of a `String`.
- **Severity.** Low.
- **Status.** Known for the facts. Inferred for the judgement against the documented reason.

### F8. A Role crosses the recorder and the port as a free string

- **Braid.** Role identity (a domain enum) is combined with a log label, a session-cache key and a switch in the mock script.
- **Evidence.**
  - `LlmCallRecorder::complete*` and `LlmProvider::complete` take `agent_name: &str`. Role health matches rows by `message.agent_name == role.agent_name()` (`view_query.rs` `role_health`).
  - `ports/llm_provider.rs` defines `AGENT_DIALOGUE = "dialogue"`, which matches no `Role` and has no production producer. Only `MockBackend` (`mock.rs:120`) and `ScriptedModel` read it.
  - `MockBackend` branches on a name to choose canned answers.
  - The other `AGENT_*` constants are now derived from `Role::agent_name()`. That is an improvement in the uncommitted change, but a literal `&str` still compiles.
- **Behaviour to keep.** The session header `"{id}:{agent_name}"` keeps one Role's cache apart from another's. The connection test (`TEST_AGENT_NAME`) stays out of role health.
- **Separation move.** The recorder takes `Role`. The port keeps a string label, which the recorder derives from the Role, so the connection test can keep its own label.
- **Deletes.** `AGENT_DIALOGUE` and its mock branch. `AGENT_NARRATOR`, `AGENT_QUANTIFIER`, `AGENT_OPTIONS`, `AGENT_STORY_MEMORY` and `AGENT_TRIGGER` as public constants. The `name: String` field of the Agents.
- **Fence today and proposed.** Today: the constants are derived from `Role`. Proposed: a type, `Role` in the recorder signature.
- **Severity.** Low.
- **Status.** Known.

## Design it twice (F1)

**Interface A: a resolved call value.** `Job::call_plan(settings, preset_type, preset)` reads the Connection once and returns an application-side `CallPlan { provider: Arc<dyn LlmProvider>, settings: CallSettings, budget: TokenBudget }`. It builds the provider with the injected `ProviderFactory` (the type `ConnectionTestService` already uses). `LlmCallRecorder` shrinks to `{ save_fn }`, with `fn call<T>(&self, plan: &CallPlan, role: Role, prompt: &[PromptPart], read: impl Fn(&LlmCallResult) -> Result<T, EngineError>) -> Result<T, EngineError>`. The Narrator and the Agents receive the `CallPlan` next to their domain inputs. `AgentSettings` stays in the domain, because the model scope cannot hold `dyn LlmProvider`. Wiring builds one recorder.

**Interface B: a session handle from the recorder.** The recorder keeps a resolver keyed by `PresetType`. `recorder.session(preset_type) -> Result<CallSession, EngineError>` reads the settings once and returns `CallSession { provider, connection }`. The Job takes the budget from `session.connection()`, and the Agents call `session.call(role, prompt, read)`.

**Comparison.** Both remove the second read. B changes fewer signatures, but the recorder keeps reading storage settings, so recording stays mixed with the choice of Connection. B also keeps a storage closure in the recorder that only bootstrap can build. A puts the Connection choice where the budget is already chosen, and the recorder becomes pure mechanism (call, record, retry). A deletes `ProviderResolver` and three recorders. Tests keep injecting `ScriptedModel`, through the factory instead of the recorder. **Chosen: A.**

## Already separated

- Transport failures are typed in one place: `parse_chat_response` returns `ChatAnswer`, `TokenBudgetSpent`, `EmptyResponse`, `ParseError` with an `expected_format`, or `Http` (including a 200 response with an `"error"` key).
- Recording is a closure seam: `SaveLlmMessageFn` is wired to `Storage::save_llm_message` in `bootstrap/wiring.rs`. `arch-lint.toml` denies `agent-edge → storage`.
- The history-space formula exists once: `TokenBudget::history_space`. `HistoryCut` (domain) takes entry token counts and knows nothing of rendering.
- The connection test bypasses the recorder: `ConnectionTestService` calls the provider directly, so a probe leaves no row and no health change.
- Each reader states its own refusal reason through `LlmCallResult::refused(expected_format, reason)`. This is in the uncommitted change.
- The text checker is one port with one adapter: `TextChecker` / `HarperTextChecker`. The Harper types stay in `adapters/driven/utils/harper.rs`.
- Request-body precedence is one rule: `build_request_payload` writes `CallSettings.custom` first, then the engine keys. `GenerationParameters::refused_custom_key` refuses the clash when a preset is saved.

## Judgement on the uncommitted change

The change removes braids, but it leaves one move half done.

- **It removes three copies of the retry loop.** The loops in `memory/agent.rs`, `options/utils/orchestration.rs` and `quantifier/utils/orchestration.rs` became one `complete_read_tried_twice`.
- **It removes the special Options path.** The empty-parse loop became a reader refusal (`read_options`).
- **It removes the Quantifier's literal name.** `"quantifier"` became `AGENT_QUANTIFIER`.
- **A refused Quantifier answer now shows as a failed row.**
- **It does not add a new braid.** Retrying a record write failure existed in every old loop too. It is now in one place, which makes F3 a single edit.
- **It leaves one move half done.** `read_room_report` now refuses `Low`. But the downstream `Low` branch (`process_quantifier_result`, `static_character_result`) and the synthetic `Low` reading built on failure were kept. So `Low` now means "the call failed" (F4).
- **It does not change the narrator.** The narrator still judges after the save (F2).

## Rewrite horizon

The recorder, the three Agent orchestrations and the parsers are about 1,000 lines. A rewrite to Interface A, with the F2–F4 moves, fits in a week, and the Agent tests at the `ScriptedModel` port stay valid. `prompting/assembler.rs` (681 lines) is the one unit outside the horizon as it stands. After F5 (planning versus rendering), the cut part and the render part could each be rewritten alone.

## Unknowns

- I do not know whether a settings or Connection write is refused while a Game is busy. That decides how reachable the F1 mismatch is.
- I do not know how often a real model returns text that only sanitising empties (F2), or how often a 4xx or `AnswerTooLong` is retried in practice (F3). The build logs and LLM rows were not read.
- I did not decide whether the Options and Quantifier presets should be flattened by `assemble_text(&[], None)` (`job.rs` `hook_settings`). That flattening ignores the before-history and after-history field split that `builders/sections.rs` applies to Narration. It is not a finding, because I found no stated rule for Agents.
- I do not know which wording the Product wants for an empty answer, if F2 merges `EmptyText` into `UnreadableAnswer`.

## Coverage

**Read in full (production, in scope):**
- All 48 files under `src/application/agents/`, `src/application/prompting/`, `src/application/narration/`, `src/application/ports/`, `src/adapters/driven/llm/`, `src/adapters/driven/text_check/` and `src/adapters/driven/utils/`.
- `src/application/llm_recorder.rs`, `src/application/connection_test_service.rs` and `src/application/text_check_service.rs`.
- In `src/domain/model/`: `agent.rs`, `prompt_preset.rs`, `prompt_part.rs`, `generation_parameters.rs`, `llm_message.rs`, `llm_backend.rs`, `history_cut.rs`, `memory_entry.rs` and `template.rs`.

**Read to confirm behaviour (outside scope or tests):**
- Parts of `src/application/pipeline/job.rs`: `narrate`, `call_plan`, `hook_settings`, `write_story_memory`, `options_step` and `analyse`.
- `src/bootstrap/wiring.rs`, `src/domain/model/state/generation_status.rs` and `src/error.rs` (`LlmFailure`).
- `src/application/games/view_query.rs` (`role_health`) and `src/adapters/driving/http/builders/headers.rs` (the health cell).
- `src/domain/model/settings.rs` (`connection_for`), `src/test_support/scripted_model.rs` (role map), `arch-lint.toml` and `tests/infrastructure/guardrails/free_fn.rs`.
- Parts of `llm_recorder_tests.rs`, `assembler_tests.rs` and `narrator_tests.rs`.
- `git diff` of the uncommitted files in scope.

**Scope files not read:** none.
