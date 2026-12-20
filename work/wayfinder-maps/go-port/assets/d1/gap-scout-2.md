# Gap scout 2: the 19 blind-design gaps against current Rust

Read-only. Worktree: `/workspace/worktrees/chronicler-engine/issue-104-gaps`, branch
`issue-104/busy-state-gap-scenarios`. No build, no edits to source. All "Rust" statements below
are known from the files cited; "spec" statements are quotes from `spec.md` or the branch's
`docs/specs/`. The rule applied: current Rust behaviour is the default answer unless it clashes
with a scenario or the spec contradicts itself.

## Part 1: the 19 rows

### 1. Failed Impersonate: stores nothing, or keeps the Input after a Quantifier failure?

- **Rust.** The save precedes the Quantifier: `Job::generate` (`src/application/pipeline/job.rs:373-420`) saves the text at line ~399 and only then calls `analyse`/`update_state`. A narrator/room/save failure before the save yields no Message (`Job::generate` `?`; `Job::run_story` at `job.rs:309-345`, failure line via `Job::end` at `job.rs:1056`). A failed Quantifier is *not* a Job failure: `AgentRunner::after_narration` (`src/application/agents/runner.rs:63-71`) returns `QuantifierResult::keeping_present` on error, so the saved Input stays and no failure line is written (R10).
- **Scenario.** `actions 31/32` (Impersonate writes an Input); `failure_display 8/19` (before-save failure stores nothing); `failure_display 21`, `actions 22/24` (failed Quantifier keeps prior Characters and the Job goes on).
- **Class.** In D1: Job outcome and failure line (R8/R9/R10/R13).
- **Requirement.** "A failed Impersonate call stores no Message and gives its Action back; a failed Quantifier does not fail the Job, so an already saved Impersonate Input stays."
- **BUG? No** for Rust; the spec text contradicts itself (R13's "A failed Impersonate Job stores nothing" vs R9 "A failure after the text save keeps the text" + R10). Clarify the spec, not the engine.

### 2. When is a write ahead "due"?

- **Rust.** `Job::write_ahead_of_the_next_cut` (`job.rs:813-875`) plans the cut for each possible next call from `NextCall::candidates` (`src/domain/model/generation.rs:268-286`), picks the candidate whose cut keeps the fewest Messages, and calls the writer only for Messages that cut leaves uncovered. If nothing leaves, no call. The busy state only holds a step label: `Busy::writes_story_memory` (`gate/busy.rs:74-80`), `Step::WritingAhead` (`generation_status.rs:236-250`). It never knows the rule.
- **Scenario.** `story_memory 18`, `story_memory 25`, `story_memory 33/34`; R4 step 7, R7 label, R24 tail.
- **Class.** Outside D1: **port story-memory-policy** supplies "due"; D1 keeps "write ahead is the last Step; it shows 'Writing the story memory…' and can be Stopped".
- **Requirement.** (D1 part) "The last Step of a Job may write memory before the next Job; it shows the story-memory label and leaves Send free." The when/why is outside D1.
- **BUG? No.** No scenario fixes a threshold; the blind designs' "always" / "8 Messages" are inventions.

### 3. When must the history be cut (pre-call memory writer)?

- **Rust.** `Job::write_story_memory` (`job.rs:473-480`) and `reserve_cut_and_write_memory` (`job.rs:617-660`) reserve the cut with `Narrator::reserve_cut` (`src/application/narration/narrator.rs:213-224`), sized from the Connection's token budget, and call the writer for the Messages that leave. This runs before a Narration or Draft call; `write_ahead` handles the same policy after a save (`job.rs:800-813`). The busy state only sees `Step::WritingStoryMemory`.
- **Scenario.** `story_memory 1, 2, 9, 13, 17, 29`; spec §7 explicitly puts "the history cut and the story memory entries" out of scope.
- **Class.** Outside D1: **port story-memory-policy** supplies it.
- **Requirement.** "outside D1: port story-memory-policy supplies it" (D1 keeps only the label and Step order of R4/R7).
- **BUG? No.** Rust has no invented 24/8 constants; those were a blind design's.

### 4. What is "a story with no text" for `/options`?

- **Rust.** `GameWriter::story_has_text` (`gate/game_writer.rs:263-270`) calls `Storage.stories().has_text`, which is `SELECT EXISTS(... TRIM(COALESCE(s.text,'')) <> '')` over the **active Swipe** of each Message (`src/adapters/driven/storage/stories.rs:141-155`). `JobPlan::for_request` refuses `/options` when false with 400 "No scene to generate options for yet" (`src/domain/model/generation.rs:413-415`). So "no text" means no active-Swipe text, not "story length ≤ 1".
- **Scenario.** `options 2` pins the empty opening Narration case exactly; R18.
- **Class.** In D1: accept refusal of a Job request (R18/R25).
- **Requirement.** "An `/options` request on a Game whose active Swipes hold no text answers 400 and starts no Job."
- **BUG? No.** A fresh Game with an opening that has text may offer Options; Rust does that.

### 5. Where does the Connection name in the missing-key line come from?

- **Rust.** The provider factory calls `LlmConnection::check_api_key_available` (`src/bootstrap/wiring.rs:39-41`; `src/domain/model/settings.rs:529-558`), which raises `EngineError::MissingApiKey { connection, env_var, detail }` with `connection` = the Connection's display `name` or its `id`. `GenerationFailure::from_engine_error` formats `{connection} (export {var})` or `{connection} (set in Settings)` (`src/domain/model/state/generation_status.rs:186-200`), and `GenerationFailureKind::MissingApiKey.line` gives "No key: {named}." (`generation_status.rs:34`).
- **Scenario.** `failure_display 12` names both the Settings and env-var forms; R37 row "Narrator's connection has no API key".
- **Class.** In D1 for the line's words and outcome; the Connection's name/credentials come through the **port model-client / settings** (the D1 `CallError` need not carry them as a field).
- **Requirement.** "The missing-key line names the Connection of the call and says where to set its key; at its default address it names the environment variable instead."
- **BUG? No.** The name is available from settings, not from `CallError`; the design's objection is about the fixed interface, not Rust.

### 6. No Options Agent vs other Options failures; is an empty set a failure?

- **Rust.** `AgentRunner::end_of_job` returns `Ok(None)` when no Agent is configured, and `Err` when the Agent fails (`src/application/agents/runner.rs:73-88`). `Job::options_step` maps them to two distinct `OptionsResult::Unavailable` reasons — "Options agent is not available" and "Options generation failed" — and `JobWriter::save_options` writes them into the dock (`job.rs:965-1000`; `gate/job_writer.rs:297-330`). An answer with no parseable option is an error: `read_options` refuses an empty parse (`src/application/agents/options/utils/parser.rs:47-52`), so an empty set never succeeds as a set; it becomes an Options failure with an empty dock.
- **Scenario.** `options 3` (missing agent, old set kept until Stop), `options 15/16/32`; R18/R19.
- **Class.** In D1: the Job's Options outcome and dock/failure-line distinction; the Agent itself is a port.
- **Requirement.** "The Options Step reports a missing Options Agent separately from a failed Options call. A failed or empty Options answer empties the set and shows the Options failure in the dock and banner, with the status Ready."
- **BUG? No.** Rust distinguishes the two; blind design C used the missing-key line for this, which is wrong.

### 7. What is `Call.Input` for Retry, Retrigger and event calls?

- **Rust.** Prompts are assembled in `Narrator::narrate`/`user_message` (`narrator.rs:227-275, 352-383`), from `Generation` and `NarrationValues`: a Retry of a Narration reuses the last Input text in history (`previous_input`), an event/Retrigger call sends "Previous narration: … / Trigger direction: …", an Impersonate sends its direction, a Draft sends an empty user message with a rewrite block. `GenerationOrder::redo`/`rewrite_order` supply the generation of the retried Message (`generation.rs:570-600`).
- **Scenario.** No D1 scenario; §7 puts "the writing of the prompts" out of scope. Prompt content is checked in e.g. `story_memory 17`, `rewrite 21`.
- **Class.** Outside D1: **port prompt-assembly** supplies it. The D1 layer passes the order/kind, not the text.
- **Requirement.** "outside D1: port prompt-assembly supplies it".
- **BUG? No.**

### 8. Who enforces the model-call timeout, and how long?

- **Rust.** The HTTP client sets `reqwest` `.timeout(Duration::from_secs(timeout_secs))` from `call.connection.resolve_call_timeout_secs()` (`src/adapters/driven/llm/transport/utils/client.rs:22-27`); the default is `DEFAULT_CALL_TIMEOUT_SECS = 180` (`src/domain/model/settings.rs:484, 582-583`). A timeout becomes `LlmFailure::Timeout` → `GenerationFailureKind::TimedOut` (`generation_status.rs:196-197`), whose line is "The language model took too long to answer." (`generation_status.rs:19`). No engine-level Clock timer exists.
- **Scenario.** `failure_display 25` pins the timeout line; R37.
- **Class.** Outside D1: **port model-client** enforces it; D1 keeps the failure line/outcome.
- **Requirement.** "outside D1: port model-client supplies it" (D1 keeps "a call that runs past its timeout ends the Job with the timeout line").
- **BUG? No.** The spec never gives a duration; 180 s is a Connection setting, not a D1 constant.

### 9. What does an accepted Stop return?

- **Rust.** The HTTP handler writes the literal body `"reset"` on success (`src/adapters/driving/http/layout/handlers/endpoints.rs:92-97`); `NotAccepted` maps to 500/409 in `src/adapters/driving/http/utils/error.rs:58-65`. The engine's `GameWriter::stop` itself removes the holder and clears the failure line and dock (`gate/game_writer.rs:123-130`).
- **Scenario.** R27 "The answer of a Stop is 'reset'"; `dashboard 4`, `dashboard 16`, `games 54`.
- **Class.** Outside D1: **port http** supplies the body; D1 keeps "Stop ends the Job and clears the line".
- **Requirement.** "outside D1: port http supplies it" (R27 already names the words).
- **BUG? No.**

### 10. Rewrite accept with an unreadable start state

- **Rust.** `GameWriter::require_start_state` (`gate/game_writer/accept.rs:200-214`) returns a missing-start-state failure; `not_accepted_with_failure` writes the failure line and returns `NotAccepted::Failed` (`gate/game_writer.rs:200-225`); the HTTP error mapper turns that into 500 with the failure's line (`utils/error.rs:65`). No Job starts, so no model call and no chat request (`accept_in_tx`, `accept.rs:216-231`, adds a Rewrite request only after the plan succeeds).
- **Scenario.** `rewrite 26`; R20 last sentence, R37 last paragraph.
- **Class.** In D1: accept outcome and failure line.
- **Requirement.** "If a Rewrite request cannot read its start state, it answers 500 with the missing-data line, writes that line, and writes nothing in the chat."
- **BUG? No.** The "model has no action for it" is expected: it is an accept-time failure, not a model call.

### 11. A failed Trigger call: no fire, Role Degraded, Job goes on?

- **Rust.** Event calls use `Role::Trigger` (`Kind::role`, `src/domain/model/agent.rs:78-83`), so a failed call is recorded under Trigger and its banner row follows `newest_llm_message_of_role` (`view_query.rs:337-350`; recorder `src/application/llm_recorder.rs:115-190`). Any event failure is remapped to the event line by `GenerationFailure::of_generation` (`generation_status.rs:173-178`); `Job::run_story` keeps the Narration that fired it and runs the Options Step but no write ahead (`job.rs:309-365`, `run_tail_steps` at `job.rs:348-370`). The Job then ends.
- **Scenario.** `actions 21`, `retrigger 9/10`, `failure_display 2/3/24`; R11, R12, R39.
- **Class.** In D1 (failure line, tail, health outcome); the call recorder is a port.
- **Requirement.** "A failed event call adds no event Message, keeps the Narration that fired it, degrades the Trigger Role, lets the Options Step run when the toggle is on, and writes nothing ahead."
- **BUG? No.** R39 explicitly says the model does not hold the Trigger Role as state; Rust derives health from the recorded call, which matches it.

### 12. Kind of a SaveReading storage error that is not a contradiction

- **Rust.** `JobWriter::save_state_update` (`gate/job_writer.rs:281-287`) maps **any** error from the state write to `GenerationFailure::contradiction` (`Tx::set_swipe_state`, `src/adapters/driven/storage/transaction.rs:475-485`). So a storage failure saving the reading is reported with the contradiction line, not the save-failed line. The text is already saved, as R9 requires.
- **Scenario.** `failure_display 9/17`, `options 18`; R9, R37 "state update contradicts the World".
- **Class.** In D1: which failure line the Job writes; storage errors themselves come through the port storage.
- **Requirement.** "A failure to write the player's place or Characters after the text is saved ends the Job with the contradiction line; the saved text stays."
- **BUG? No.** The spec is silent on this kind; Rust's answer is the default. Blind design A's separate mapper was an invention.

### 13. Does a failed save in the Event step degrade the Narrator?

- **Rust.** No. The event call is `Role::Trigger` (`agent.rs:78-83`), and health moves only from recorded model-call outcomes (`llm_recorder.rs:115-190`). A failed storage write of the event text is a `save_failed` line remapped to `EventNarrationFailed` (`Job::generate` → `error.of_generation(Kind::Event)`, `job.rs:380-390`; `generation_status.rs:173-178`); no call row is written, so no Role moves. The Narrator is unaffected by event-step failures.
- **Scenario.** `actions 21`, `failure_display 3/24`, `retrigger 9`; R11/R39.
- **Class.** In D1: Role health and event failure outcome; the recorder is a port.
- **Requirement.** "Only a failed model call moves its Role's health; a failed save in the event Step writes the event failure line and moves no Role."
- **BUG? No.** The spec does not say a save degrades the Narrator.

### 14. Autoplay label between two Jobs

- **Rust.** `AutoplayRun::decide` (`src/application/autoplay/driver.rs:109-135`) builds `AutoplayProgress { done, budget }`; `AutoplayProgress::cycle()` is `done + 1` (`gate/holder.rs:79-83`), and `Holder::busy()` returns `Busy::Autoplay { progress, job: None }` between Jobs (`holder.rs:237-252`). So the label between Job 1 and Job 2 is "Autoplay: cycle 2/2…"; there is no separate clamp because the run finishes when `done >= budget`.
- **Scenario.** `autoplay 15` pins "Autoplay: cycle 1/2" between the Jobs of a 2-Cycle run; R7/R23d.
- **Class.** In D1: status display of the busy state.
- **Requirement.** "Between two Jobs the run reports the Cycle about to play, counted as the finished Cycles plus one."
- **BUG? No.** The blind designs' explicit `min(cycles+1, budget)` is a harmless guard, not a Rust behaviour.

### 15. Is there a maximum number of Swipes?

- **Rust.** No cap. `JobWriter::write_new_swipe` appends at `tail.last.swipes.len()` (`gate/job_writer.rs:396-410`); the only story-size constant is `STORY_LIMIT = i32::MAX` used for history rows (`src/adapters/driven/storage/stories.rs:21`). No refusal for a Retry count exists.
- **Scenario.** None; R14 is silent.
- **Class.** Outside D1: **port story-log/storage** supplies any cap; Rust has none.
- **Requirement.** "outside D1: port story-log supplies it" (D1 keeps: a Retry adds a Swipe and starts a Job).
- **BUG? No** for Rust; blind design C's `maxSwipes = 5` is invented and would wrongly refuse a Retry.

### 16. Does role health persist across processes?

- **Rust.** Yes. `GameView::role_health` derives each Role from `storage.newest_llm_message_of_role(role)` (`src/application/games/view_query.rs:337-350`); `LlmCallRecorder` writes those rows and reads them back for the banner (`src/application/llm_recorder.rs:115-190`, `src/adapters/driving/http/builders/headers.rs:121-180`). Health is not an in-memory flag.
- **Scenario.** `failure_display 1/3/23` (banner, pruning of newest call per Role); R39 says health covers every Game.
- **Class.** In D1 as an observable (R39); **port storage/call-recorder** supplies persistence.
- **Requirement.** "Role health is read from each Role's newest recorded call, covers every Game, and survives a new server process."
- **BUG? No.** R41 only says the revision restarts; that does not say health does.

### 17. May an older unused Draft of the last request be used?

- **Rust.** Yes. `RewriteChat::check_use` (`src/domain/model/rewrite.rs:127-133`) searches all requests for the Draft id and refuses only when it is missing or already used. The "only the last request" check exists solely in `check_show` (`rewrite.rs:116-125`). `JobPlan::for_request` uses `check_use` for `UseDraft` (`generation.rs:487-493`).
- **Scenario.** `rewrite 24/25` (not found; show of earlier request refused), `rewrite 20` (already used); R20b lists the refusals and does not include this case.
- **Class.** In D1: accept refusal of a Job request (R20b/R25 words).
- **Requirement.** "Any unused Draft in the last Message's chat may be used; only a show is limited to the last request. A used Draft is refused."
- **BUG? No.** The spec is silent; Rust's allowance is the default.

### 18. Stop on an idle Game whose dock cannot be read

- **Rust.** `GameWriter::stop` reads the dock *before* removing the holder and opening the clearing transaction (`gate/game_writer.rs:123-130`: `let record = DockRecord { offered: self.dock_of(game)?.offered, failure: None };` then `holders.remove`). It reads the dock even when there is no Job, so an unreadable dock makes Stop fail with 500 and leaves the Job running.
- **Scenario.** `dashboard 8` pins the busy case ("A Stop that cannot read the dock answers 500 and the Job goes on", R27a). Idle is not stated.
- **Class.** In D1: Stop behaviour and its check order.
- **Requirement.** "A Stop first reads the dock; if that read fails it answers 500 and leaves the Game and any Job as they were, also on an idle Game."
- **BUG? No** relative to a scenario. An idle Stop depending on dock readability looks odd, but R27a fixes the order and there is no contradicting scenario. Record it as a deliberate outcome, not a bug.

### 19. Settings save during an Autoplay run: which check first?

- **Rust.** `GameWriter::save_game_settings` (`gate/game_writer.rs:104-119`) checks `Holder::locks_game_settings` first (`holder.rs:225-227`, `Busy::locks_game_settings` at `gate/busy.rs:66-72`) and returns `NotAccepted::StillThinking` before `storage.get_game` and `check_presets`. A run's Busy is never send-free, so it is refused before the Display name/preset checks.
- **Scenario.** `autoplay 14` pins 409 with "Still thinking..." and no change of Display name or settings; `actions 30` for a plain Job; R26 "before its preset checks". R25's "The order of the checks… a Game settings save checks the Display name first" contradicts them.
- **Class.** In D1: the order of the busy refusal (R25/R26).
- **Requirement.** "A Save of the Game settings during a run is refused with 409 before the Display name or preset check."
- **BUG? No** for Rust; it follows `autoplay 14` and R26. **Spec bug:** R25's "Display name first" must go.

## Part 2: D1 requirements that now disagree with branch scenarios

All four below are disagreements between `spec.md` and scenarios added on
`issue-104/busy-state-gap-scenarios` (`git diff main...HEAD -- docs/specs`). Rust agrees with the
new scenarios in each case.

### A. R21 (and R35) vs `rewrite 46`

- **R21:** "on a typed Input it starts no Job. It skips the Quantifier, leaves the dock alone and keeps the failure line".
- **R35:** "The use of a Draft on a typed Input starts no Job and does not clear the line".
- **`rewrite 46`:** "A used Draft on a typed Input saves its text as a Swipe. The Job holds the Game until it ends, because its write ahead may run. No Narrator, Quantifier or Options call runs." Then: "And the Game is busy until the Job ends … And the status display still carries that failure line … When D fills the history space … the model received one story memory writer call".
- Rust: `JobPlan::starts_no_generation` (`generation.rs:505-516`) explicitly exists for this case and only suppresses the *failure-line clear* (`accept_in_tx`, `accept.rs:216-231`) and the analysis; the Job itself is accepted and held, and `write_ahead` runs (`job.rs:800-875`). Fix the two sentences to "starts no generation, but holds the Game for a possible write ahead, and does not clear the line".

### B. R9/R37 vs `failure_display 13`

- **R9 table:** "the World, at the first step | the world | none of the Job" — and only "the start state, after the narrator call | the start state | none of the Job" covers a post-call read.
- **R37:** "The record is the game, the persona, the start state, the settings, the story, the saved state, the world, or the preset (the line names it)".
- **`failure_display 13` (new text):** "The Job reads the Game settings once, at its accept (`options.md` 31), so a later read of the Game record does not choose a preset. The Job still reads the Game record to find its World after the Narration call. That read fails here, and the line names the world." Then: "Then the status response carries the missing-data line that names the world … And the story log holds the Narration of that Action beside the opening".
- Rust: `Job::world_bundle` uses `Record::World` (`job.rs:1101-1109`, called from `load_narration` at `job.rs:680-690` and `room_check` at `job.rs:435-440`); the settings used for presets were captured at accept in `Job::game_settings` (`job.rs:200-208`). Fix R9's table: add "the world, after the narrator call | the world | the Input and the Narration".

### C. R26 (and §7) vs `options 31`

- **R26:** "The Job reads the settings that it started with: a Save that is accepted during its tail does not change what the Job already did. A Save during the Options Step starts no step and cancels none: the step answers, and its set shows. The next Job reads the new settings."
- **§7:** "The writing of the prompts … Only their order and their outcome … matter here."
- **`options 31`:** "A Job reads the Game settings once, when it starts … That Save reaches no step of the running Job. The Options Step and the write ahead keep the toggle, the author's note, the presets, the perspective and the tense that the Job started with." Then: "Then the model received one Options call / And its prompt carries 'Keep the room cold.' and not 'Make the room warm.'" plus the write-ahead/toggle-off case.
- Rust: `Job::game_settings` is captured from `AcceptedJob.settings` (`job.rs:200-208, 259-266`; accept reads the Game row at `accept.rs:130-145`), and `hook_settings`/`load_narration` use that copy for author's note, perspective, tense and presets (`job.rs:680-710, 1010-1030`). Fix R26 to say the Save reaches **no step** of the Job, including steps not yet run, and remove §7's blanket exclusion of prompt *content* for the Game settings the Job keeps.

### D. R35 vs `failure_display 26`

- **R35:** "What clears the failure line, and only this: the accept of any request that starts a Job … a delete of a Message … a reset of the Game, or the removal of the Game. The use of a Draft on a typed Input starts no Job and does not clear the line."
- **`failure_display 26`:** "Only six events clear a line: the accept of a Job that starts a generation; the start of an Autoplay run …; a Stop; a swipe switch …; a delete of the last Message; a Reset." It also states the rule "a Job that writes a failure line replaces the line on the status display, whichever Job wrote last".
- Three differences: (1) "any request that starts a Job" is narrowed to "a Job that starts a generation" — the typed-Input Draft case of A; (2) "a delete of a Message" is narrowed to "the last Message"; (3) "or the removal of the Game" is dropped from the six. Rust `accept_in_tx` clears only when `!plan.starts_no_generation()` (`accept.rs:216-231`), `GameWriter::delete` clears via the delete transaction, and `JobWriter::save_failure` lets a tail Job write after a newer accept (`job_writer.rs:289-295`). Fix R35's list to match the six, and add the "last writer wins" sentence.

## Other new scenarios checked and found consistent

`browser_dashboard 70/71/72` (R28/R38), `failure_display 19/27` (R40), `games 54` (R27),
`options 15/16/18/32` (R19/R12/R19a), `reset 8` (R29), `retrigger 10` (R17), `story_log 27`
(R35), `swipe_new 11/31` (R14/R16), `rewrite 45` (R21), `failure_display 13` (B above).

Ideal fix: the same — align those four stale D1 sentences with the new scenarios and name the four ports for the out-of-D1 answers.

## Follow-up: reads that fail at the accept vs inside a Step

### 1. `/options` with unreadable Game settings at the accept

**Rust: 500 with "The data for this request is missing: the game." No Job is accepted.** The
Game settings are columns of the game row, so a broken read of them fails `Storage::get_game`;
`GameWriter::game_or_not_accepted` (`src/application/generation/gate/game_writer.rs:189-195`)
maps an error to `unreadable(game, Record::Game)`, called from
`require_game_and_persona` (`src/application/generation/gate/game_writer/accept.rs:188-194`) via
`plan_and_start` (`accept.rs:130-145`). `not_accepted_with_failure`
(`game_writer.rs:199-211`) writes the line into the Game and returns `NotAccepted::Failed`;
the HTTP mapper turns that into 500 with `failure.line()`
(`src/adapters/driving/http/utils/error.rs:58-65`), and `Record::Game.name()` is "the game"
(`src/domain/model/state/generation_status.rs:107-122`). The Job's `game_settings` copy is only
made after this read succeeds (`accept.rs:216-231`, `job.rs:200-208, 259-266`). **Scenario/R text:**
R37 last paragraph pins the 500 for an unreadable Game; `actions 23` pins the same shape for the
Persona record. There is no scenario that makes the Game *settings* line appear at the accept.

**Where options 23's settings line comes from — confirmed, it is the Options Step.** The scenario
(`docs/specs/options.md:281-290`) breaks the stored settings by naming an Options Connection that
is not in the connections list, so the request is accepted and the failure happens in
`Job::options_step` (`job.rs:965-971`). Its `hook_settings(PresetType::Options)` reads
`storage.get_settings()` under `Record::Settings` (`job.rs:1163-1168`), and `preset_and_plan` →
`call_plan` resolves the slot via `settings.connection_for(preset_type)` (`job.rs:1130-1156`),
also under `Record::Settings`. `AppSettings::connection_for` raises a Config error naming the
missing Connection (`src/domain/model/settings.rs:710-715`); `GenerationFailure::unreadable`
builds "The data for this request is missing: the settings." with that raw text in the
disclosure (`generation_status.rs:148-155`). The Job ends with that line
(`Job::run_story` → `Job::end`, `job.rs:309-370, 1056-1075`). So the line is a **Step** failure,
not a failed accept. (A broken global settings read is never an accept read in Rust at all.)

### 2. Typed Action with unreadable Messages at the accept

**Rust: 500 with "The data for this request is missing: the story." No Job.** `accept` calls
`story_end_or_not_accepted` before planning (`accept.rs:37-52`); that calls
`tail_or_not_accepted`, whose `stories().tail(game)` error maps to `Record::Story`
(`game_writer.rs:178-187`), and `story_has_text` errors the same way (`game_writer.rs:263-270`).
The line and 500 come from `not_accepted_with_failure` and the HTTP mapper as above. Pinned by
R37 last paragraph and R9's record table; `actions 23` pins the equivalent persona case.

**The start state is the same kind of accept failure, with a different record name.** After the
plan is built, `require_start_state` checks `stories().swipe_state`; a missing row or a read error
becomes `Record::StartState` (`accept.rs:200-214`) → 500 with "…the start state." Scenario
`failure_display 15` pins exactly this ("the response is 500 … names the start state … story log
is unchanged"). A start-state read that fails *inside* a Step is different: `failure_display 14`
row 2 keeps the opening only, and R9's table names "the start state" with none of the Job saved.

### Requirement sentences for R18, R9 and R37

- **R18:** "An `/options` request whose Game record cannot be read answers 500 with the missing-data line naming the game and starts no Job; only a failure to resolve the settings inside its Options Step ends an accepted Job with the missing-data line naming the settings."
- **R9:** "A read that fails before a Job is accepted writes nothing of the request and shows its line on a Game that stays idle; a read that fails inside a Step ends the Job with that line and keeps whatever earlier Steps saved, naming the record that Step read."
- **R37:** "The missing-data line names the record the failed read actually used — the game, persona, story or start state at the accept, or the settings, story, start state, saved state or world inside a Step; an accept failure answers 500 with no Job, while a Step failure ends the Job with the line."
