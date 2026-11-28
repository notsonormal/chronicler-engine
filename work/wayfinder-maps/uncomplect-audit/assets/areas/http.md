# Uncomplect audit: http

## Verdict

The braid that matters most is the write rules of Settings, Worlds and Prompt presets. They live in the HTTP handlers, because `SettingsService::update_settings` and `WorldCatalogue::update_world` offer only a whole-record write. The handlers parse the form and also decide the edit: which field changes, which preset may be active in which mode, which scenario stays the default. The second braid is the failure answer. The status code, the outcome and the amount of engine text are chosen in three separate places, and the call site picks the text policy. The Job path (`Job::start`, `GameWriter`, `NotAccepted`), the screen parts and the revision stamp are already cleanly separated, and guardrails fence them.

## Findings

### F1. Handlers compose the writes of Settings, Worlds and Prompt presets

**Braid.** Two concerns are woven together: the HTTP form parsing and the edit rule of a record. Each handler gets a whole record from a service, changes fields by itself, and gives the record back. So a new edit path, such as a CLI, a test or another route, must copy the rule or skip it.

**Evidence.**
- `src/application/settings_service.rs`, `SettingsService::update_settings` is a pass-through that runs any closure: `pub fn update_settings<T, F>(&self, f: F) -> Result<T> where F: FnOnce(&mut AppSettings) -> Result<T> { self.storage.update_settings(f) }`.
- `src/adapters/driving/http/settings/handlers/settings.rs`, `set_role`, `set_narrator_handler`, `set_quantifier_handler`: the handler checks the connection and writes the field. `if settings.find_connection(connection_id).is_none() { return Err(EngineError::Validation("Connection not found".to_string())); } assign(settings, connection_id);` with `settings.narration_connection_id = id.to_string();`.
- Same file, `delete_connection_handler` runs `settings.remove_connection(&id).map_err(|refusal| EngineError::Validation(remove_refusal_message(&refusal)))`. The words of a domain refusal (`RemoveConnectionError::InUse(roles)`) are built in the handler from `builders::headers::role_label`.
- Same file, `save_text_check_handler` parses the mode and writes it: `_ => TextCheckMode::Disabled,` then `settings.text_check.set_mode_and_auto_check(mode, form.enable_auto_check)` inside `update_settings`. An unknown value silently becomes Disabled. The screen spec asks for 400 on a bad value.
- `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs`, `activate_preset_handler`: the handler alone enforces "a mode-tagged preset must allow the mode". `if preset.preset_type.is_mode_tagged() && !preset.allows(mode) { return answer_for_error(ApplicationError::validation(format!("Preset not allowed for {} mode", ...)) ...` then `app_state.settings_service.update_settings(|settings| { settings.set_active_preset(preset.preset_type, mode, id.clone()); ... })`. `AppSettings::set_active_preset` (`src/domain/model/settings.rs`) does not check this rule. `builders/presets.rs` `mode_slot_actions` repeats the rule for the button (`} else if preset.allows(mode) {`).
- Same file, `duplicate_preset_handler` builds the copy by hand: `copy.id = generate_storage_id("preset"); copy.name = match app_state.prompt_preset_service.next_copy_name(&preset) {...}; copy.is_default = false;` then `save_preset(&copy)`. The record identity comes from `utils/handler_helpers.rs` `generate_storage_id`, so the driving adapter mints the storage keys.
- `src/application/world_catalogue.rs`, `WorldCatalogue::update_world(id, world_card, map)` replaces the whole record. `src/adapters/driving/http/worlds/handlers/worlds.rs` `update_world_handler` and `update_world_posture_handler` each do `get_world` and then `update_world`. The first one also holds a World rule: `world_card.default_scenario_id = world_card.default_scenario_id.filter(|id| scenarios.iter().any(|s| &s.id == id));`.
- The same field gets two parse policies. `update_world_handler` uses `world_card.narrator_mode = NarratorMode::parse_or_default(&mode);`, so a bad value becomes the default. `update_world_posture_handler` uses `NarratorMode::from_str` and answers `invalid_answer(e)` (400) for a bad value.

**Behaviour to keep.** Every answer keeps its status and words, including the `item_named` names. A refused activation answers 400 before any write. The text "Cannot delete the last connection" and the role-named sentences stay. A duplicate gets the name `<name> (Copy)` and is never a default. The default scenario is dropped when its scenario is gone. The settings write stays one storage transaction.

**Separation move.** Give each service named edit operations that own the rule and do the read-modify-write in one storage call. Examples: `SettingsService::assign_role(Role, &ConnectionId)`, `remove_connection(&str) -> Result<(), RemoveConnectionError>`, `activate_preset(&str, Option<NarratorMode>)`, `set_text_check(TextCheckMode, bool)`, `PromptPresetService::duplicate(&str)`, `WorldCatalogue::edit_world(&str, WorldEdit)` and `set_world_posture(&str, PostureEdit)`. The handler then parses the form into a typed edit and maps the typed error to an answer. The "preset allows mode" rule moves into `AppSettings::set_active_preset`, which then returns a `Result`. The id minting moves to the service.

**Deletes.** The four `update_settings` closures in the handlers. The two `get_world` and `update_world` pairs, plus the window between them where a posture auto-save and an Update World can overwrite each other. The `parse_or_default` branch of `update_world_handler`. The duplicate composition in `duplicate_preset_handler`. The `"Connection not found"` check in `set_role`. `generate_storage_id` leaves the adapter.

**Fence.** Today: none. `arch-lint.toml` only stops `application` from depending on `server`. Proposed (type/API): make `SettingsService::update_settings` and `WorldCatalogue::update_world` `pub(in crate::application)`. Then the adapter cannot write a whole record, and a new route must call a named operation.

**Severity.** High. Every new settings or World edit path repeats rules that the domain should hold. The preset-mode rule can be skipped by any caller of `update_settings`.

**Status.** Known for the rule placement and the two parse policies. Inferred for the lost update between the two World writes. I did not run two concurrent requests.

### F2. One failure is classified in three places, and the call site chooses its text

**Braid.** The kind of a failure (refused, invalid or failed), its status code and how much engine text it shows are separate decisions made at different points. The same engine error answers different words depending on how the handler returned it.

**Evidence.**
- `src/adapters/driving/http/error.rs`: `impl IntoResponse for ApplicationError { fn into_response(self) -> Response { answer_for_error(self, None, AnswerPolicy::GenericText) } }`. Every handler that uses `?` gets the text "Internal Server Error".
- `src/adapters/driving/http/utils/error.rs`, `answer_for_error`: `AnswerPolicy::EngineText => engine.to_string(), AnswerPolicy::SettingsSave => short_reason(&engine), AnswerPolicy::GenericText => GENERIC_FAILURE_TEXT.to_string(),`. The policy is a parameter of each call (about 40 call sites).
- `src/adapters/driving/http/games/handlers/games.rs`: `create_game_handler` and `rename_game_handler` return `Result<Response, ApplicationError>` and use `?`, so a database error there answers the generic text. `switch_game_handler` passes `AnswerPolicy::EngineText`, so the same error answers "Database error: ...". `delete_game_handler` passes `AnswerPolicy::GenericText` explicitly.
- `src/adapters/driving/http/utils/answer_words.rs`: `pub fn answer_response(status: StatusCode, answer: ErrorAnswer)`. The status and the outcome (`AnswerOutcome::Refused | Invalid | Failed`) are two arguments that must agree, and nothing makes them agree.
- Same file, `ErrorAnswer::unbuilt` works out the outcome again from the status: `let outcome = if status.is_server_error() { AnswerOutcome::Failed } else { AnswerOutcome::Invalid };`. `describe_answers` reads up to 64 KiB of a raw body to build it. The raw bodies come from `utils/response.rs` `bad_request` and `internal_error` (used by `screen_handler`), which skip `ErrorAnswer`.
- One invalid failure has two shapes: `ApplicationError::Validation(message) | ApplicationError::Engine(EngineError::Validation(message)) => (StatusCode::BAD_REQUEST, ...)`. The handlers in F1 create the second shape by returning `EngineError::Validation` from a closure and calling `e.into()`.

**Behaviour to keep.** 400 for a bad value, 404 for a dialog opener on a missing record, 409 with the refusal lines of `RefusalKind`, and 500 for an engine failure. The route words come from `ANSWER_WORDS`. The second line goes behind Details. No body starts with "Error: ".

**Separation move.** `AnswerOutcome` owns its status (`Refused -> 409`, `Invalid { missing_record: bool } -> 400/404`, `Failed -> 500`), so `answer_response(answer)` takes no `StatusCode`. Choose the failure text by the error kind, once, in `answer_for_error`. For example, a database or config error always shows its short reason, and every other error shows its full text. `ApplicationError::from_engine_error` already folds `EngineError::Validation`. Use it at the one boundary so that one shape remains.

**Deletes.** The `AnswerPolicy` enum and its argument at every call site. `GENERIC_FAILURE_TEXT` as a per-handler choice. The `StatusCode` argument of `answer_response`. `ErrorAnswer::unbuilt` and the body read in `describe_answers`. `response::bad_request` and `response::internal_error`.

**Fence.** Today: a guardrail row in `tests/infrastructure/guardrails/answer_words.rs` (`check_post_routes_have_words`, and "No `post` handler returns a plain `Html<String>`"). It fences the words, not the classification. Proposed (type/API): `answer_response(ErrorAnswer)` with the status derived inside, and `ErrorAnswer` the only way to build a non-2xx body. A raw 4xx or 5xx `Response` then cannot be written outside `answer_words.rs`.

**Severity.** Medium. The same database fault reads differently on four Games routes. A new handler must pick a policy without a rule to pick by.

**Status.** Known.

### F3. The check-or-send rule of a typed Input is split between the handler and the text-check service

**Braid.** The decision "preview or send" is application policy. It covers the engine-command bypass, the auto-check flag and the fallback when the check fails. That decision is woven into the HTTP handler, and the service decides half of it again.

**Evidence.** `src/adapters/driving/http/action/handlers/actions.rs`, `action_check_handler`:
`if Action::parse(&command).is_engine_command() { return dispatch_action(...); }`, then `let settings = match state.settings() { ... Err(e) => { tracing::error!(...); return dispatch_action(&state, game_id, command); } };`, then `if !settings.text_check.effective_enable_auto_check() { return dispatch_action(...); }`, then `check_player_input(...)` with `Err(e) => { ...; return dispatch_action(&state, game_id, command); }`.
`src/application/text_check_service.rs`, `check_player_input` decides again: `if mode == TextCheckMode::Disabled { return Ok(None); }`. `effective_enable_auto_check` already returns false for Disabled (`requested_auto_check && !matches!(self.mode, TextCheckMode::Disabled)`). The `Action` to `JobRequest` mapping (`dispatch_action`, `Action::FreeAction(text) => JobRequest::Action(text), ...`) sits in the same handler.

**Behaviour to keep.** Spec scenario 1.12 in `docs/specs/actions.md`: an engine command bypasses the check and dispatches at once. A failed settings read or a failed check sends the Input anyway. A check result answers 200 with the preview, and no result answers 200 empty after the dispatch.

**Separation move.** `TextCheckService::before_send(&self, command: &str) -> SendDecision` with `enum SendDecision { Preview(CheckResult), Send(JobRequest) }`. The service reads the settings itself and owns the bypass and the fallback. `impl From<Action> for JobRequest` moves next to `JobRequest` in `domain/model/generation.rs`.

**Deletes.** The three fallback branches and the settings read in the handler. The second Disabled check. `dispatch_action`'s match.

**Fence.** Today: none. Proposed (type/API): `check_player_input` becomes private, and `before_send` is the only public entry. The handler then has nothing to decide.

**Severity.** Medium.

**Status.** Known.

### F4. The story-log template decides which last Message can be deleted or swiped

**Braid.** Two Game rules about the last Message are computed inside the Askama template from view strings and the window length. A third rule of the same kind (Retrigger) comes from the domain. So the domain and the template can disagree.

**Evidence.** `src/adapters/driving/http/templates.rs`, `NarrationLogTemplate` source: `{% if loop.last && entries.len() > 1 %}<button class="action-btn delete-btn" ...` and `{% if loop.last && (entry.log_type == "narration" || entry.log_type == "input") %}<div class="swipe-controls">`. The domain rule for delete is `src/domain/model/tail.rs` `Tail::can_delete`: `self.count > 1`. `GameWriter::delete_last` enforces it (`if !last.can_delete()` in `generation/gate.rs`). Retrigger already comes from the domain through `StoryWindow { retrigger_allowed }` (`templates.rs` `last.show_retrigger = retrigger_allowed;`). `log_type` is a string that `view_models.rs` `StoryRowView::from` maps from `MessageType`.

**Behaviour to keep.** Delete shows only on the last entry of a story with more than one Message. The swipe controls show on a last Narration or Input. All controls are disabled while an Autoplay run holds the Game.

**Separation move.** `StoryWindow` carries `last: LastMessageControls { can_delete: bool, can_retry: bool, can_retrigger: bool }`, built from `Tail` in the application. The template reads flags only.

**Deletes.** `entries.len() > 1` and the two `log_type ==` comparisons in the template. `StoryRowView.show_retrigger` and its patch in `NarrationLogTemplate::new`.

**Fence.** Today: the server refuses a wrong delete (`Tail::can_delete` in `GameWriter::delete_last`), so a stale button gets a 400, not a wrong write. Proposed (type/API): the template gets a `LastMessageControls` value and no `entries.len()`. A later change to `Tail::can_delete` (for example "keep the opening") then reaches the button without a template edit.

**Severity.** Medium. The two copies stay equal only while the window holds the newest Messages and a delete needs only two.

**Status.** Known for the duplication. Inferred that the swipe rule differs from the domain: `JobPlan::redo` accepts every `MessageKind`, and I did not check whether a `MessageType::System` last Message can occur.

### F5. A failed read inside a part or a dialog renders as a success

**Braid.** The failure of a read is woven into the rendering. Three helpers give three outcomes for the same kind of fault, so whether the player sees the fault depends on which helper the code calls.

**Evidence.**
- `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs`, `presets_template`: `app_state.prompt_preset_service.list_presets(PresetType::System).unwrap_or_default();`, and the same for the other three types. A storage failure renders the Prompt Presets part as a 200 with empty sections.
- `src/adapters/driving/http/utils/fragment.rs`, `render_or_error_fragment`: `template.render().unwrap_or_else(|e| { ...; error_fragment(format!("Template error: {e}")) })` returns a `String` inside a 200 answer. It is used by the dialog openers `new_connection_form` and `edit_connection_form` (`Html(render_or_error_fragment(&ConnectionFormTemplate::new(None)))`), by the preset view and edit forms (`builders/presets.rs`), and by the cards inside the Settings and Prompt Presets parts.
- `render_response` in the same file answers 500 through `failed_answer` for the same fault. It is used by the World and Game dialog openers.
- The screen spec says that one failing part fails the whole load with 500, and that a dialog opener opens only on a 2xx answer.

**Behaviour to keep.** The status display shows an unreadable Game as its failure line (`render_status_display`, documented). The Games posture controls render with "Presets unavailable" (documented in `posture_controls_html`). Every other part and dialog opener answers non-2xx on a failed read.

**Separation move.** Every renderer returns `Result<String>`. Part renderers propagate with `?` to `screen_handler`, which already turns one failure into a 500. Dialog openers use `render_response`. Keep the two documented fallbacks as explicit, named cases.

**Deletes.** `render_or_error_fragment`. The four `unwrap_or_default()` calls in `presets_template`.

**Fence.** Today: none. Proposed (type/API): delete `render_or_error_fragment`, so a template render can only return a `Result`. Then add a guardrail row that refuses `unwrap_or_default()` on a service call under `src/adapters/driving/http/`.

**Severity.** Medium. A player who sees an empty Prompt Presets tab cannot tell a storage fault from deleted presets.

**Status.** Known for the code. Inferred for the player effect.

### F6. The busy state is read once per part, through three different predicates

**Braid.** Two concerns are woven together: "one screen load shows one moment of the Game" and "each part asks the busy registry by itself". One load reads the registry up to six times, and reads the Game record three more times only to throw the failure line away.

**Evidence.**
- `src/adapters/driving/http/layout/handlers/action_controls.rs`, `busy_of_game`: `match state.game_view_query.status(game_id) { Ok(Status::Busy(busy)) => Some(busy), Ok(Status::Failed(_) | Status::Idle) | Err(_) => None, }`. It is called separately by `render_send_control` and `render_autoplay_controls`. `GameViewQuery::status` reads `storage.get_game` when the Game is not busy.
- `layout/handlers/endpoints.rs`, `render_status_display`, calls `status(game_id)` a third time.
- `app_state.rs`, `render_options_dock`: `let is_busy = self.game_view_query.is_busy(game_id);`. `render_story_log`: `let view_only = self.game_view_query.autoplay_holds(game_id);`. `games/handlers/games.rs` `posture_controls_html`: `state.game_view_query.autoplay_holds(GameId(game.id))`.
- `screen/handlers/parts.rs`, `ScreenView { game: Option<GameId>, games_page: u64 }`, carries no snapshot.

**Behaviour to keep.** The facts stay distinct: a Job shows its step, and an Autoplay run shows its Cycle and Budget plus Stop. The options dock and the controls disable on any busy state, while the story log and the posture controls disable only while an Autoplay run holds the Game. The revision is read before rendering.

**Separation move.** `screen_handler` reads `GameViewQuery::busy(game) -> Option<Busy>` once, after the revision, into `ScreenView { busy: Option<Busy>, .. }`. Each part derives its flag from that value (`busy.is_some()`, `matches!(busy, Some(Busy::Autoplay { .. }))`).

**Deletes.** `busy_of_game`. The adapter calls of `is_busy` and `autoplay_holds`. Two of the three `get_game` reads per load.

**Fence.** Today: none. Proposed (type/API): `PartRenderer` receives the snapshot in `ScreenView`, and `GameViewQuery::is_busy` and `autoplay_holds` lose their adapter callers. `debug_is_busy_handler` can use `busy(..).is_some()`.

**Severity.** Low. A change of the busy state raises the busy counter, so a disagreement between parts lasts at most one ask (about 1 s). The cost is mostly cognitive load: a new control must choose among three predicates.

**Status.** Known for the reads. Inferred that two parts of one load can disagree.

### F7. The error-disclosure markup is written three times, and scripts read it by class name

**Braid.** One markup shape has three writers. The CSS line clamp and three script readers depend on its exact classes, so a change to the shape needs four coordinated edits.

**Evidence.** `src/adapters/driving/http/utils/error.rs` `error_disclosure` builds `<div class="error-disclosure"><span class="error-disclosure-message"><span class="error-disclosure-text">...`. `assets/dashboard-errors.js` `errorDisclosureHtml` says: "The markup mirrors the server's disclosure shape, which the status column's line clamp and the Details popover both key off". The same file's `markUnreachable` hand-writes a third copy: `'<div class="error-disclosure">' + '<span class="error-disclosure-message"><span class="error-disclosure-text">' + "The engine is unreachable..."`. The readers are `dashboard-action-area.js` `announceGenerationError` (`.error-disclosure-message`), `dashboard-errors.js` `noticeShows` (`.error-disclosure-text`, `.error-detail-raw`) and `announceStatusDisplay` (`.error-disclosure`).

**Behaviour to keep.** The same DOM shape for server and client reports, the `data-keep` lists on the toggle and the popover, and HTML escaping of the message and raw text.

**Separation move.** `index.html` holds one `<template id="error-disclosure">`. `errorDisclosureHtml` clones it and fills it with `textContent`, and `markUnreachable` calls it. The server's `error_disclosure` stays the one Rust writer.

**Deletes.** The string concatenation in `errorDisclosureHtml`, its `escapeHtml` use, and the inline markup in `markUnreachable`.

**Fence.** Today: none. The browser tests cover behaviour, not the shape. Proposed: a guardrail row that compares the class sequence of `error_disclosure`'s output with the shell template.

**Severity.** Low.

**Status.** Known.

### F8. Some option lists and their wire values are written by hand, outside `SelectOptionView`

**Braid.** For some enums, the form value of each variant is written in the template, the view mapping and the handler parse. `NarratorMode` instead goes through `SelectOptionView` and a domain `from_str`.

**Evidence.** `src/adapters/driving/http/settings/templates/settings.rs`, `TextCheckCardTemplate`: `<option value="spell_grammar" {% if text_check_mode == "spell_grammar" %}selected{% endif %}>` and `from_settings`: `TextCheckMode::SpellGrammar => "spell_grammar",`. `settings/handlers/settings.rs` `save_text_check_handler`: `"spell_grammar" => TextCheckMode::SpellGrammar, _ => TextCheckMode::Disabled,`. `games/templates/games.rs` `GamePostureTemplate` writes `<option value="second"{% if perspective == "second" %} selected{% endif %}>` by hand, while `mode_options: select_options_html(SelectOptionView::narrator_modes(game.narrator_mode))`. `utils/template_helpers.rs` says: "The game templates build their own option lists".

**Behaviour to keep.** The same values, labels and selected state. The text-check mode change also normalises auto-check.

**Separation move.** Add `TextCheckMode::as_str` and `FromStr` in the domain, as `NarrativePerspective` and `NarrativeTense` have. Add `SelectOptionView::text_check_modes`, `perspectives` and `tenses`. Every `<select>` renders through `select_options_html`.

**Deletes.** Two `TextCheckMode` matches in the adapter. Ten hand-written `<option>` lines. The silent `_ => Disabled` fallback, which becomes a 400.

**Fence.** Today: none. Proposed: a guardrail row that refuses `<option value=` in a Rust template string outside `template_helpers.rs`.

**Severity.** Low.

**Status.** Known.

### F9. The slash palette copies the engine-command list of `Action::parse`

**Braid.** The set of engine commands is a rule of the engine. The script keeps its own copy, so a new command needs a script edit or the palette lies.

**Evidence.** `assets/dashboard-slash-menu.js`: `const SLASH_COMMANDS = [ { cmd: "/impersonate", ... }, { cmd: "/guide", ... }, { cmd: "/options", ... } ];`. `src/domain/model/action.rs` `Action::parse`: `"guide" => ..., "impersonate" => ..., "options" if argument.is_empty() => Self::Options, _ => Self::FreeAction(input.to_string()),`.

**Behaviour to keep.** The palette lists exactly the commands that bypass the text check, with their descriptions.

**Separation move.** `Action` exposes `const ENGINE_COMMANDS: [(&str, &str); 3]`, which `parse` matches against. The server renders the list into the `send-control` part as a `<template>` or `data-*` list, and the script reads it.

**Deletes.** The `SLASH_COMMANDS` constant in the script.

**Fence.** Today: none. Proposed: the server renders the list, which makes the copy unnecessary. Until then, a guardrail row could compare `SLASH_COMMANDS` with `Action::parse`'s arms.

**Severity.** Low.

**Status.** Known.

## Design it twice

The top finding is F1: the write rules of Settings sit in the handlers.

**Design A: one named method per edit, on the existing services.**

```rust
impl SettingsService {
    pub fn assign_role(&self, role: Role, connection_id: &str) -> Result<(), ApplicationError>;
    pub fn remove_connection(&self, id: &str) -> Result<(), ApplicationError>; // Validation carries the words
    pub fn activate_preset(&self, preset_id: &str, mode: Option<NarratorMode>) -> Result<(), ApplicationError>;
    pub fn set_text_check(&self, mode: TextCheckMode, auto_check: bool) -> Result<(), ApplicationError>;
    pub(in crate::application) fn update_settings<T, F>(&self, f: F) -> Result<T>;
}
impl WorldCatalogue {
    pub fn edit_world(&self, key: &str, edit: WorldEdit) -> Result<(), ApplicationError>;
    pub fn set_world_posture(&self, key: &str, posture: PostureEdit) -> Result<(), ApplicationError>;
}
```

**Design B: one typed command enum per record, with one entry point.**

```rust
pub enum SettingsEdit {
    AssignRole { role: Role, connection_id: String },
    RemoveConnection { id: String },
    ActivatePreset { preset_id: String, mode: Option<NarratorMode> },
    SetTextCheck { mode: TextCheckMode, auto_check: bool },
}
pub enum SettingsRefusal { ConnectionNotFound, LastConnection, ConnectionInUse(Vec<Role>), PresetNotAllowed(NarratorMode) }
impl SettingsService {
    pub fn apply(&self, edit: SettingsEdit) -> Result<(), Refused<SettingsRefusal>>;
}
```

- **Caller burden.** A: the handler calls one method per route. That is the same shape as `add_connection`, which exists today. B: the handler builds an enum value and maps a refusal enum to words. That is more code in the adapter.
- **Hidden knowledge.** Both hide the field layout of `AppSettings` and the preset-mode rule. B also hides which edits exist behind one entry, and that suits a future CLI. A keeps each rule next to its own name.
- **Failure semantics.** A reuses `ApplicationError::Validation(String)`, so the words come from the service. Today's role-named sentence moves there, but `role_label` lives in `builders/headers.rs`, so it must move with it. B returns typed refusals. The HTTP layer writes the words, and `remove_refusal_message` stays in the adapter as pure mapping. The domain already has `RemoveConnectionError`.
- **What each deletes.** Both delete the four handler closures and make `update_settings` crate-private to `application`. B also deletes the `EngineError::Validation` round trip (the second invalid shape of F2). A deletes less in F2.

**Choice: A.** It matches the existing `add_connection` and `update_connection` methods, and a small team can do it in a day. Take one part of B: return the typed `RemoveConnectionError` from `remove_connection` instead of a string. Then the words stay in the adapter, `role_label` does not move, and F2's double shape loses one producer.

## Already separated

- The Job path: handlers call `Job::start`, `AutoplayRun::start` and `GameWriter` and map the typed `NotAccepted` (`action/handlers/actions.rs` `dispatch_action`, `chat_window.rs`, `history.rs`). No handler writes a story record.
- The Game config writes go through named `GameCatalogue` methods (`games.rs`: `switch_mode`, `set_posture`, `set_preset_selection`).
- Busy facts are distinct, not one generic status: `Busy::Job(step)` and `Busy::Autoplay { progress, step }` render as `data-status="thinking"` and `"autoplay"` (`endpoints.rs` `busy_answer`), and `Status` keeps Busy, Failed and Idle apart (`view_query.rs`).
- The screen parts have one list, `SCREEN_PARTS` (`screen/handlers/parts.rs`). The guardrail `check_shell_parts_match_the_server` (`tests/infrastructure/guardrails/screen.rs`) fences it against the shell and the stub.
- Only `dashboard-screen.js` writes a part or calls `fetch(`. Fenced by `check_scripts_write_no_part` and `check_scripts_fetch_only_the_screen_reads`.
- The revision stamp lives in one layer (`request_layers.rs` `stamp_request_answers`), and a stale Game is refused before the handler (`refuse_stale_game`).
- `GET /changes` decides nothing: `changes_handler` forwards `GameViewQuery::change_versions`.
- The Retrigger permission comes from the domain (`Tail::retrigger_allowed` through `StoryWindow.retrigger_allowed`).
- The browser's own pending state is kept apart from the engine state: `sendPending` writes only `#action-status`, never the `status-display` part (`dashboard-action-area.js` `renderActionStatus`). The design doc states this.
- The refusal words have one table (`ANSWER_WORDS`), fenced by `check_post_routes_have_words`.

## Rewrite horizon

Yes, inferred. About a week for the Rust side (66 files, about 5,500 lines), because `docs/specs/screen.md`, `changes.md` and `failure_display.md` fix the contract, and `tests/http/` plus the browser tier check it. What blocks it: F1 and F3 first. Today a rewrite of the handlers must find and copy rules that no spec states as rules of a service, such as the default-scenario drop, the preset-mode check and the check-or-send fallback. The scripts (about 1,800 lines) are harder. The morph keep rules, the screen waiters and the draft-Game pinning are subtle, and only the browser tests describe them in full.

## Unknowns

- Whether a `MessageType::System` Message can be the last one, and whether Retry on it is legal on the server (F4). I did not trace message creation.
- Whether `AnswerPolicy::GenericText` on create, rename and delete Game is deliberate. I found no spec or doc that names it (searched `docs/specs` and `docs/diataxis` for "GenericText" and "EngineText").
- Whether the World lost update (F1) occurs in practice. The posture auto-save and the Update World form are in the same dialog, but I ran nothing.
- A weaker candidate that I did not report: `builders/headers.rs` `RoleHealthState::classify` derives Failed, Succeeded and NoCalls from the option fields of `RoleHealth`, and `connections_degraded` and `failure_banner_html` each test `last_error.is_some()` again. A typed `RoleHealth` enum in `GameViewQuery` would delete the classification, but the copies agree today.
- I did not read the test files, so I don't know how many tests pin today's 200-with-error-fragment answers of F5.

## Coverage

Read in full:
- Brief and context: `tmp/uncomplect-audit/BRIEF.md`, `.agents/skills/uncomplect/SKILL.md`, `CONTEXT.md`, `docs/diataxis/explanation/architecture.md`, `docs/diataxis/reference/architecture_system.md`, `docs/diataxis/explanation/dashboard_design.md`, `docs/diataxis/reference/frontend/dashboard.md`, `docs/specs/screen.md`, `docs/specs/changes.md`, `docs/specs/failure_display.md`.
- Every production file under `src/adapters/driving/http/` (66 files): `mod.rs`, `error.rs`, `app_state.rs`, `templates.rs`, `view_models.rs`; `action/{mod.rs, handlers/mod.rs, handlers/actions.rs}`; `autoplay/{mod.rs, handlers/mod.rs, handlers/autoplay.rs}`; `bootstrap/{mod.rs, server.rs}`; `builders/{mod.rs, forms.rs, headers.rs, presets.rs, router.rs}`; `chat_window/{mod.rs, handlers/mod.rs, handlers/chat_window.rs}`; `debug/{mod.rs, handlers/mod.rs, handlers/debug.rs}`; `games/{mod.rs, handlers/mod.rs, handlers/games.rs, templates/mod.rs, templates/games.rs}`; `history/{mod.rs, handlers/mod.rs, handlers/history.rs}`; `layout/{mod.rs, handlers/mod.rs, handlers/action_controls.rs, handlers/endpoints.rs}`; `prompt_presets/{mod.rs, handlers/mod.rs, handlers/prompt_presets.rs, templates/mod.rs, templates/prompt_presets.rs}`; `screen/{mod.rs, handlers/mod.rs, handlers/parts.rs, handlers/screen.rs}`; `settings/{mod.rs, handlers/mod.rs, handlers/settings.rs, templates/mod.rs, templates/settings.rs}`; `utils/{mod.rs, answer_words.rs, current_game.rs, error.rs, fragment.rs, handler_helpers.rs, request_layers.rs, response.rs, template_helpers.rs, view_mappers.rs, view_models.rs}`; `worlds/{mod.rs, handlers/mod.rs, handlers/worlds.rs, templates/mod.rs, templates/worlds.rs}`.
- Assets: `assets/index.html`, `assets/dashboard-screen.js`, `dashboard-action-area.js`, `dashboard-errors.js`, `dashboard-story-log.js`, `dashboard-saves.js`, `dashboard-panels.js`, `dashboard-dialog.js`, `dashboard-slash-menu.js` (all eight `dashboard-*.js` files).
- Outside the scope, read to confirm owners: `src/application/world_catalogue.rs`, `src/application/games/catalogue.rs`, `src/application/settings_service.rs`, `src/application/prompt_preset_service.rs`, `src/application/errors.rs`, `src/application/text_check_service.rs`, `src/domain/model/action.rs`, `src/domain/model/tail.rs`.

Read in part: `src/application/games/view_query.rs` (`RoleHealth`, `Status`, `status`, `is_busy`, `autoplay_holds`, `dock`, `role_health`), `src/application/generation/gate.rs` (`NotAccepted`), `src/domain/model/generation.rs` (`JobPlan::for_request`, `redo`), `src/domain/model/settings.rs` (`TextCheckMode`, `effective_enable_auto_check`, `active_preset_id`, `set_active_preset`), `arch-lint.toml` (the scopes and the `deny-scope-dep` rules), and `tests/infrastructure/guardrails/screen.rs` and `answer_words.rs` (the rule doc comments).

Scope files not read: none.
