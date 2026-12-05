# Nuance sites: HTTP, assets and styles

Area searched: `src/adapters/driving/http/`, `assets/`, `styles/` of `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/`.
All paths, lines and counts are of the copy. Counts exclude `*_tests.rs` and `src/test_support/` unless a line says otherwise. Every search was run from the copy root.

## A new route: register it in `game_bound_routes` or in `build_router`

Status: known
Met by: adding an endpoint that a template or the screen script calls.

- Form A: a route that acts on the active Game, added to the group behind `refuse_stale_game`.
  - Place: `src/adapters/driving/http/builders/router.rs:28` `fn game_bound_routes(app_state: AppState) -> Router<AppState> {`
  - Count: 11 routes in 1 function (search: `sed -n '/fn game_bound_routes/,/^}/p' builders/router.rs | grep -c '\.route('`)
- Form B: a route outside that group, added to the one router.
  - Place: `src/adapters/driving/http/builders/router.rs:67` `        .merge(game_bound_routes(app_state.clone()))`
  - Count: 39 routes in 1 function (search: `sed -n '/pub fn build_router/,/^}/p' builders/router.rs | grep -c '\.route('`)

Rule found: the doc comment above the group states the choice: "The routes whose handler acts on the active Game, or reads its busy state. One layer checks the Game header of the page for all of them, before any handler runs, `Option<CurrentGame>` handlers included." (`src/adapters/driving/http/builders/router.rs:25`). A second rule is enforced: every `post` route needs a row in `ANSWER_WORDS` (`tests/infrastructure/guardrails/answer_words.rs:12`, `check_post_routes_have_words`).
Wrong choice: a test fails. A Game-bound route placed in `build_router` is still served, but the route that the answer-words guardrail compares against `ANSWER_WORDS` and the Game-header tests (`tests/http/screen.rs`) cover the group only; the guardrail tests fail on a missing or misnamed row.
Note: The two functions are the only place a route is registered; no module registers its own routes.

## A handler that needs the active Game: extract `CurrentGame` or read the pointer

Status: known
Met by: adding a handler that acts on the active Game.

- Form A: the extractor as a required parameter.
  - Place: `src/adapters/driving/http/chat_window/handlers/chat_window.rs:25` `    CurrentGame(game_id): CurrentGame,`
  - Count: 12 uses in 6 files (search: `rg -c 'CurrentGame\(game_id\): CurrentGame' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form B: the extractor as an optional parameter.
  - Place: `src/adapters/driving/http/layout/handlers/endpoints.rs:39` `    current: Option<CurrentGame>,`
  - Count: 1 use in 1 file (search: `rg -n 'Option<CurrentGame>' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form C: the pointer read directly from the catalogue.
  - Place: `src/adapters/driving/http/screen/handlers/screen.rs:73` `    let game = state.game_catalogue.active_game_id();`
  - Count: 2 uses in 2 files outside the extractor itself (`screen.rs:73`, `utils/request_layers.rs:45`) (search: `rg -n 'active_game_id\(\)' src --glob '!*_tests.rs'`)
- Form D: a request header read in a middleware layer.
  - Place: `src/adapters/driving/http/utils/request_layers.rs:44` `    if let Some(named) = request.headers().get(REQUEST_GAME_HEADER) {`
  - Count: 1 use in 1 file (search: `rg -n 'REQUEST_GAME_HEADER' src/adapters/driving/http`)

Rule found: two sentences state which form applies. `src/adapters/driving/http/utils/current_game.rs:15` says "A request under no active Game is a `400`" (the extractor's form). `src/adapters/driving/http/utils/request_layers.rs:36` says "A layer, not part of `CurrentGame`: axum turns a rejected `Option<CurrentGame>` into `None`, so such a handler would act on no Game and still answer `2xx`." No guardrail enforces it.
Wrong choice: silent. A handler that takes `Option<CurrentGame>` and acts on the Game can answer `2xx` with no Game.
Note: Form C in `screen.rs` is the screen load, which renders parts for a Game that may be absent; Form B in `changes_handler` needs the Game only as a filter. Whether that reason is stated: no (inferred).

## A new form or query: a typed field, a `String` the handler parses, or a `#[serde(default)]` field

Status: known
Met by: adding a control that posts a value.

- Form A: a typed field that serde decodes (`bool`, `Option<u64>`), so the handler never sees the text.
  - Place: `src/adapters/driving/http/settings/handlers/settings.rs:174` `    pub enable_auto_check: bool,`
  - Count: 23 `Form(...)` extractor parameters in 8 files (search: `rg -c 'Form\(' src/adapters/driving/http --glob '!*_tests.rs'`; the one hit in `templates.rs:25` is the template's `showEditForm(` call, not a field)
- Form B: a `String` field that the handler parses itself.
  - Place: `src/adapters/driving/http/autoplay/handlers/autoplay.rs:26` `    let budget = match Budget::parse(&form.cycles) {`
  - Count: 12 uses in 6 files (search: `rg -n '::from_str\(|\.parse::<|::try_from\(|::parse\(' src/adapters/driving/http --glob '!*_tests.rs'`, minus 3 that parse a header and 2 that parse stored JSON)
- Form C: an omitted field with `#[serde(default)]`, so the body may be partial.
  - Place: `src/adapters/driving/http/worlds/handlers/worlds.rs:44` `    #[serde(default)]`
  - Count: 12 uses in 5 files (search: `rg -c '#\[serde\(default\)\]' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form D: a query value held as `Option<String>` in a `Query` struct.
  - Place: `src/adapters/driving/http/screen/handlers/screen.rs:20` `    parts: Option<String>,`
  - Count: 3 `Query(...)` parameters in 2 files (search: `rg -n 'Query<' src/adapters/driving/http --glob '!*_tests.rs'`)

Rule found: `CODING_STANDARDS.md:9` — "HTTP form structs (`axum::extract::Form` payloads) must deserialize from partial urlencoded bodies. Mark fields a legacy poster may omit with `#[serde(default)]`. Encode checkbox groups as one boolean field per value." The last sentence is enforced by `tests/infrastructure/guardrails/layers.rs:100` (`check_form_fields_urlencoded_safe`). No rule chooses between a typed field and a `String` the handler parses.
Wrong choice: a test fails for a collection field (the guardrail at `layers.rs:100`); silent for a missing `#[serde(default)]` on an optional field (the extractor answers `422` instead of the handler's answer).
Note: `games/handlers/games.rs:181` takes `narrator_mode: String` and parses it, while `worlds/handlers/worlds.rs:39` takes the same value as `Option<String>`. Both are current code.

## A request value that is absent or does not parse: default it or refuse it

Status: known
Met by: adding a control whose value is not a whole number, or that a client may omit.

- Form A: replace it with a default and continue.
  - Place: `src/adapters/driving/http/worlds/handlers/worlds.rs:201` `        world_card.narrator_mode = NarratorMode::parse_or_default(&mode);`
  - Count: 12 uses in 2 files in the HTTP area (`worlds.rs` 6, `prompt_presets.rs` 1, plus 5 in `src/adapters/driven/storage/models/`) (search: `rg -n 'parse_or_default' src --glob '!*_tests.rs'`)
- Form B: default by a match arm.
  - Place: `src/adapters/driving/http/settings/handlers/settings.rs:190` `        _ => TextCheckMode::Disabled,`
  - Count: 2 in the HTTP area (this line, and `screen/handlers/screen.rs:27` for an absent page value) (search: `rg -n 'unwrap_or\("|_ => ' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form C: answer `400` with the error fragment.
  - Place: `src/adapters/driving/http/utils/handler_helpers.rs:24` `    invalid_answer("The request names no Message")`
  - Count: 6 `invalid_answer(` uses in 3 files, plus 9 `answer_for_error(ApplicationError::validation(...))` uses in 3 files (search: `rg -n '\binvalid_answer\(' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form D: answer `409`, the refusal.
  - Place: `src/adapters/driving/http/autoplay/handlers/autoplay.rs:26` `    let budget = match Budget::parse(&form.cycles) {` → `Err(not_accepted) => return not_accepted.into_response()`
  - Count: 5 `not_accepted.into_response()` uses in 4 files (search: `rg -n 'not_accepted\.into_response\(\)' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form E: let the axum extractor answer (`415`/`422`), with no handler code.
  - Place: `tests/http/answer_words.rs:804` `async fn test_a_message_that_is_not_a_number_answers_422_with_the_words_of_its_route() {`
  - Count: 2 answers pinned by tests (`415` at `tests/http/answer_words.rs:831`, `422` at `:804`) (search: `rg -n '422|415' tests/http/answer_words.rs`)

Rule found: none that chooses between them. `src/adapters/driving/http/utils/error.rs:39` states only what an invalid answer does ("The status is non-2xx, so htmx never swaps the element the failure describes").
Wrong choice: silent. Both answers pass today: a form value that is not a whole number either becomes a default (`NarratorMode::parse_or_default`) or answers `400` (`NarratorMode::from_str` in `games.rs:203`).
Note: the same value, the narrator mode, is defaulted in `worlds.rs:201` and refused in `games.rs:203`.

## A new piece of HTML: an Askama template, a `format!` builder, or a static file

Status: known
Met by: adding a fragment, a dialog form, or a status line.

- Form A: an Askama template with its source inline in a `templates` module.
  - Place: `src/adapters/driving/http/templates.rs:15` `    source = r##"<span class="game-title">Chronicler Engine</span><span class="game-name">{{ game_name }}</span>"##,`
  - Count: 24 templates in 7 files, all with an inline `source =` (search: `rg -c '#\[derive\(Template\)\]' src/adapters/driving/http --glob '!*_tests.rs'`); 20 of them live in `templates.rs` or a `*/templates/` module
- Form B: a `format!` builder function that returns HTML.
  - Place: `src/adapters/driving/http/layout/handlers/action_controls.rs:38` `    format!(`
  - Count: 57 `format!(` sites in the HTTP area (search: `rg -c 'format!\(' src/adapters/driving/http --glob '!*_tests.rs'`); the HTML ones are the 4 in `utils/error.rs`, 3 in `layout/handlers/endpoints.rs`, 2 in `layout/handlers/action_controls.rs` and 2 in `builders/forms.rs`
- Form C: a static file read at compile time.
  - Place: `src/adapters/driving/http/chat_window/handlers/chat_window.rs:20` `    Html(include_str!("../../../../../../assets/index.html").to_string())`
  - Count: 1 use in 1 file (search: `rg -n 'include_str!' src/adapters/driving/http`)

Rule found: none that chooses. `tests/infrastructure/guardrails/answer_words.rs:132` restricts only the `post` handler's return type (`Html<String>` is refused; `HTML_ANSWER_ALLOWED` at `:113` lists the two allowed Form tests).
Wrong choice: a test fails when a `post` handler returns `Html<String>`; otherwise silent.
Note: escaping splits too. Askama escapes `{{ }}` by default (24 templates); 13 hand-written builder sites call `html_escape(` (search: `rg -c 'html_escape\(' src/adapters/driving/http --glob '!*_tests.rs'`, minus its definition at `utils/response.rs:33`); 16 sites bypass escaping by wrapping with `SafeHtml::new(` (search: `rg -c 'SafeHtml::new' src/adapters/driving/http --glob '!*_tests.rs'`), which is the documented purpose of the type at `view_models.rs:22`.

## An answer to a control's request: an empty body or a rendered body

Status: known
Met by: writing a handler for a control in a template.

- Form A: an empty `200` body; the page learns the outcome from the status and the stamp.
  - Place: `src/adapters/driving/http/chat_window/handlers/chat_window.rs:28` `        Ok(()) => ok(""),`
  - Count: 27 uses in 9 files (search: `rg -c '\bok\("' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form B: a rendered fragment as the body, swapped into the target.
  - Place: `src/adapters/driving/http/utils/fragment.rs:25` `        Ok(html) => ok(html),`
  - Count: 16 sites in 8 files (search: `rg -c 'render_response\(|render_or_error_fragment\(' src/adapters/driving/http --glob '!*_tests.rs'`), plus 12 `Html(` sites (search: `rg -c 'Html\(' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form C: a `<template data-part>` envelope that only the screen loader applies.
  - Place: `src/adapters/driving/http/screen/handlers/screen.rs:79` `            Ok(html) => body.push_str(&format!("<template data-part=\"{name}\">{html}</template>")),`
  - Count: 1 use in 1 file (search: `rg -n 'data-part=\"' src/adapters/driving/http --glob '!*_tests.rs'`)

Rule found: `docs/diataxis/reference/frontend/dashboard.md:16` — "A `POST` saves data and answers only its outcome: a status code and the revision after its commit. Three `POST` routes also answer a result that no stored data holds". The three result routes are named there. `docs/diataxis/reference/frontend/dashboard.md:73` rules out out-of-band swaps: "No request targets a part element, and no answer writes out of band." No `hx-swap-oob` exists in the copy (search: `rg -rn 'hx-swap-oob|swap-oob' src assets`).
Wrong choice: silent for the body; a broken page for an out-of-band swap, because the shell holds no target for one.
Note: 36 `hx-swap="none"` uses against 15 `hx-swap="innerHTML"` uses (search: `rg -o 'hx-swap="[^"]*"' src/adapters/driving/http --glob '!*_tests.rs' | sort | uniq -c`). The inline reaction to an answer is `hx-on::after-request` in 5 places (`templates.rs` 4, `worlds/templates/worlds.rs` 1).

## A failed request: which helper writes the answer

Status: known
Met by: adding a handler branch that can fail.

- Form A: `answer_for_error(error, item, AnswerPolicy)`.
  - Place: `src/adapters/driving/http/games/handlers/games.rs:102` `        Err(e) => answer_for_error(e, None, AnswerPolicy::EngineText),`
  - Count: 32 uses in 7 files (search: `rg -n 'answer_for_error\(' src/adapters/driving/http --glob '!*_tests.rs'`, minus its definition at `utils/error.rs:80`)
- Form B: `invalid_answer(message)`, always `400`.
  - Place: `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:97` `        Err(_) => invalid_answer("Invalid preset type"),`
  - Count: 6 uses in 3 files (search: `rg -n '\binvalid_answer\(' src/adapters/driving/http --glob '!*_tests.rs'`, minus its definition)
- Form C: `not_found_answer(message)`, `404` for a dialog opener.
  - Place: `src/adapters/driving/http/games/handlers/games.rs:101` `        Ok(None) => not_found_answer("Game not found"),`
  - Count: 5 uses in 5 files (search: `rg -n 'not_found_answer\(' src/adapters/driving/http --glob '!*_tests.rs'`, minus its definition)
- Form D: `failed_answer(detail)`, always `500`.
  - Place: `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:62` `            Err(e) => return failed_answer(e),`
  - Count: 6 uses in 4 files (search: `rg -n 'failed_answer\(' src/adapters/driving/http --glob '!*_tests.rs'`, minus its definition)
- Form E: `bad_request(body)` / `internal_error(body)` with a pre-rendered body.
  - Place: `src/adapters/driving/http/screen/handlers/screen.rs:66` `        Err(message) => return bad_request(error_fragment(message)),`
  - Count: 3 uses in 1 file (search: `rg -n 'bad_request\(|internal_error\(' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form F: `NotAccepted::into_response()`, the `IntoResponse` impl.
  - Place: `src/adapters/driving/http/chat_window/handlers/chat_window.rs:58` `        Err(not_accepted) => not_accepted.into_response(),`
  - Count: 7 uses in 4 files (search: `rg -n 'not_accepted\.into_response\(\)' src/adapters/driving/http --glob '!*_tests.rs'`), through the impl at `src/adapters/driving/http/error.rs:17`
- Form G: return `Result<Response, ApplicationError>` and let `?` convert.
  - Place: `src/adapters/driving/http/games/handlers/games.rs:129` `        .create_game(&form.world_key, &form.persona_key)?;`
  - Count: 2 uses in 1 file (search: `rg -n 'Result<Response, ApplicationError>|-> Result<Response' src/adapters/driving/http --glob '!*_tests.rs'`)

Rule found: partial. `src/adapters/driving/http/utils/error.rs:76` states the status mapping inside `answer_for_error` ("a validation or a bad request is `400`, a refusal is `409`, and every other error is `500`. `WorldHasGames` is `400`"), and `utils/error.rs:44` says a `404` "Counts as an invalid answer, as a `400` does." The enforced rule is only the return type: a `post` handler may not return `Html<String>` (`tests/infrastructure/guardrails/answer_words.rs:132`), which is why the two connection-Test handlers appear in `HTML_ANSWER_ALLOWED` (`answer_words.rs:113`).
Wrong choice: a test fails for a `post` handler that returns `Html<String>`; silent otherwise — Forms B, C, D, E and G all answer a failure the page can read.
Note: Form G is used in the game create and rename handlers only; Form A is used everywhere else. Whether that split is deliberate: no (inferred).

## An element id or class that a template, a handler and a script share: one constant or a repeated literal

Status: known
Met by: adding a control that opens the dialog, reacts to a status, or names a Game header.

- Form A: one Rust constant, and the literal repeated in the scripts.
  - Place: `src/adapters/driving/http/utils/request_layers.rs:13` `pub const REVISION_HEADER: &str = "x-revision";`
  - Count: 3 header names, each a constant on the server and a literal in the scripts — `x-revision` (`request_layers.rs:13` vs `assets/dashboard-screen.js:302` and `assets/dashboard-errors.js:107`), `x-chronicler-game` (`request_layers.rs:14` vs `assets/dashboard-screen.js:6`), `x-game` (`screen/handlers/screen.rs:16` vs `assets/dashboard-screen.js:301`) (search: `rg -n 'x-revision|X-Revision|REVISION_HEADER' src assets --glob '!*.min.js'`)
- Form B: the bare literal repeated in templates and in the script.
  - Place: `assets/index.html:219` `      <div id="edit-dialog-body"></div>`
  - Count: `edit-dialog-body` 16 uses in 9 files; `command-form` 23 uses in 6 files; `status-error-popover` 2 uses in 2 files (search: `rg -n --glob '!*.min.js' --glob '!*_tests.rs' --glob '!tests/**' '<id>' src assets styles`)
- Form C: a `data-` attribute as the contract, named in Rust, the shell and the script.
  - Place: `src/adapters/driving/http/layout/handlers/endpoints.rs:72` `        "<span class=\"status {class}\" data-status=\"{state}\">{}</span>",`
  - Count: `data-status` 11 uses in 3 files (`endpoints.rs`, `assets/index.html`, `styles.css`, `dashboard-action-area.js`); `data-part` 20 uses in 5 files; `data-error-slot` 12 uses in 10 files (search: `rg -n --glob '!*.min.js' --glob '!*_tests.rs' --glob '!tests/**' 'data-<name>' src assets styles`)

Rule found: one partial rule. `docs/diataxis/reference/frontend/dashboard.md:114` states the dialog contract — "A swap into `#edit-dialog-body` opens the dialog, and the root of the fragment carries `data-dialog-form` and a heading with the id `edit-dialog-title`" — and `:116` requires an `id` on each opener. For `data-part`, a test compares the shell with the server's list: `tests/test_utils/screen_part_table.rs` against `assets/index.html` and `SCREEN_PARTS` (`src/adapters/driving/http/screen/handlers/parts.rs:27`), and `tests/infrastructure/guardrails/screen.rs:56` checks the shell. No test or doc covers `command-form`, `edit-dialog-body`'s id or the three header names.
Wrong choice: silent. A renamed id breaks the dialog or the CSS with no failing test.
Note: `SCREEN_PARTS` is the one list of part names (`parts.rs:27`), but the names also appear as literals in `assets/index.html` and `dashboard-screen.js`.

## A domain value that a template shows: `From` impl, template constructor, free mapper, or inline in the handler

Status: known
Met by: showing a new field or a new record in a fragment.

- Form A: `impl From<&Domain> for XView`.
  - Place: `src/adapters/driving/http/view_models.rs:151` `impl From<&StoryWindowEntry> for StoryRowView {`
  - Count: 4 impls in 1 file (search: `rg -n 'impl From<' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form B: an inherent constructor on the template or the view model.
  - Place: `src/adapters/driving/http/games/templates/games.rs:261` `    pub fn from_game(`
  - Count: 8 template `from_*` constructors and 11 template `new` constructors in 8 files; the same search also finds `AppState::from_wired` and `RouteWords::new` (search: `rg -n 'fn from_\w+\(|fn new\(' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form C: a free mapper function in `utils/view_mappers.rs`.
  - Place: `src/adapters/driving/http/utils/view_mappers.rs:7` `pub fn game_to_view(game: Game, run_held: bool) -> GameRowView {`
  - Count: 2 functions in 1 file (search: `rg -n '^pub fn' src/adapters/driving/http/utils/view_mappers.rs`)
- Form D: a struct literal or closure written inline in the handler.
  - Place: `src/adapters/driving/http/games/handlers/games.rs:83` `    .map(|p| PersonaRowView {`
  - Count: 6 sites in 4 files (`app_state.rs:127`, `games.rs:83`, `settings/templates/settings.rs:117`, `worlds/templates/worlds.rs:55`, `view_models.rs:193`, `screen/handlers/screen.rs:74`) (search: `rg -n 'View \{|RowView \{|PortraitView \{' src/adapters/driving/http --glob '!*_tests.rs'`)

Rule found: none that chooses. Two doc lines separate the kinds without ranking them: `src/adapters/driving/http/view_models.rs:2` ("View models decouple templates from domain types") and `src/adapters/driving/http/utils/view_mappers.rs:2` ("Distinct from `mappers/`, which convert DB rows ↔ domain"). The free-fn location guardrail (`tests/infrastructure/guardrails/free_fn.rs:1`) allows Form C only in a `utils/` or `mappers/` folder.
Wrong choice: silent; a free mapper placed outside those folders fails the guardrail.
Note: the same conversion, a domain row to a template view, is done all four ways in the current code.

## Reading application state in a handler: the wrapper method or the service field

Status: known
Met by: reading settings, a Game list, or the busy state in a new handler.

- Form A: the `AppState` wrapper method.
  - Place: `src/adapters/driving/http/action/handlers/actions.rs:61` `    let settings = match state.settings() {` (the wrapper is `app_state.rs:62`)
  - Count: 5 uses in 3 files (search: `rg -n 'state\.settings\(\)|app_state\.settings\(\)' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form B: the service field called directly.
  - Place: `src/adapters/driving/http/settings/handlers/settings.rs:193` `    let outcome = app_state.settings_service.update_settings(|settings| {`
  - Count: 5 uses in 2 files (search: `rg -n 'settings_service\.' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form C: a read-side query struct.
  - Place: `src/adapters/driving/http/screen/handlers/screen.rs:72` `    let stamp = state.game_view_query.change_versions(None).stamp();`
  - Count: 9 uses in 7 files for `game_view_query`, 11 in 5 files for `game_catalogue` (search: `rg -c 'game_view_query\.|game_catalogue\.' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form D: a field inside a bundle, called without a wrapper.
  - Place: `src/adapters/driving/http/debug/handlers/debug.rs:42` `    let (name, model) = state.job_deps.narrator.backend_info();`
  - Count: 5 uses in 4 files (search: `rg -c 'job_deps\.' src/adapters/driving/http --glob '!*_tests.rs'`)

Rule found: none for the choice between the wrapper and the field. A boundary rule exists for the source of the data instead: `tests/infrastructure/guardrails/layers.rs:166` forbids `SwipeState` in the HTTP layer ("read the state through `GameViewQuery`") and `:203` forbids driven `Storage`.
Wrong choice: a test fails for a whole-state type or a `Storage` reference; silent for the wrapper-versus-field choice.
Note: `settings/handlers/settings.rs` calls `app_state.settings()` at lines 31, 216 and 393 and `app_state.settings_service.` at lines 193, 246, 384 and 408, in the same file.

## Naming a handler function: the `_handler` suffix or a name without it

Status: known
Met by: adding a handler that the router names.

- Form A: a name that ends in `_handler`.
  - Place: `src/adapters/driving/http/games/handlers/games.rs:92` `pub async fn rename_game_form_handler(`
  - Count: 47 uses in 11 files (search: `rg -c 'pub async fn \w+_handler' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form B: a name without the suffix.
  - Place: `src/adapters/driving/http/settings/handlers/settings.rs:206` `pub async fn new_connection_form(State(_app_state): State<AppState>) -> Html<String> {`
  - Count: 3 handlers in 3 files (`new_connection_form`, `edit_connection_form`, `llm_message_record_fragment`); 4 more non-suffixed functions in the same tree are middleware and server bring-up (`stamp_request_answers`, `refuse_stale_game`, `describe_answers`, `run_server_with_config`) (search: `rg -n 'pub async fn \w+' src/adapters/driving/http --glob '!*_tests.rs' -o | sed 's/.*pub async fn //'`)

Rule found: none that names a handler. The location rule is enforced: a top-level free fn must live in a `handlers/`, `utils/`, `builders/`, `mappers/`, `test_support/` or `bootstrap/` folder (`tests/infrastructure/guardrails/free_fn.rs:1`).
Wrong choice: silent.
Note: `answer_words.rs:113` allows the two connection Test handlers a `Html<String>` return; both are also non-suffixed names.

## A page script that learns of a server answer: htmx event, custom event, or polling

Status: known
Met by: adding a client behaviour that runs after a request.

- Form A: a listener on an htmx event.
  - Place: `assets/dashboard-errors.js:169` `document.body.addEventListener("htmx:afterRequest", reportAnswer);`
  - Count: 12 listeners in 4 files (search: `rg -c 'htmx:(afterRequest|beforeRequest|afterSwap|beforeSwap|configRequest|onLoadError|confirm)' *.js --glob '!*.min.js'`)
- Form B: a listener on a custom document event that another script dispatches.
  - Place: `assets/dashboard-screen.js:44` `  document.dispatchEvent(new CustomEvent(name, { detail: detail }));`
  - Count: 14 uses in 6 files for the `screen:`, `notice:` and `banner:` events (search: `rg -c '"(screen|notice|banner):' *.js --glob '!*.min.js'`)
- Form C: a timed loop that asks the server for a stamp.
  - Place: `assets/dashboard-screen.js:372` `function screenTick() {`
  - Count: 1 loop, in 1 file (search: `rg -n 'setInterval|screenTick|pollMs' *.js --glob '!*.min.js'`)

Rule found: `docs/diataxis/reference/frontend/dashboard.md:85` states the loop ("The page asks `GET /changes` every `data-poll-ms` (1 s) while the browser shows the page"), and `:31` states the single reader: "One piece of browser code reads every request answer and shows every report." The second sentence names `dashboard-errors.js` as that reader by its behaviour, not by a path. No guardrail covers it.
Wrong choice: silent; two readers of one answer would both show a report.
Note: the custom events are the one path from the screen loop to the other modules, so Form B carries the screen state and Form A carries the request outcome.

## Where a template lives: a `templates` module, a builder module, or a static file

Status: known
Met by: adding a fragment and choosing its file.

- Form A: `templates.rs` or a `*/templates/<name>.rs` module, source inline.
  - Place: `src/adapters/driving/http/templates.rs:4` `use askama::Template;`
  - Count: 20 templates in 5 files (search: `rg -c '#\[derive\(Template\)\]' src/adapters/driving/http --glob '!*_tests.rs'` for `templates.rs`, `games/templates/games.rs`, `settings/templates/settings.rs`, `worlds/templates/worlds.rs`, `prompt_presets/templates/prompt_presets.rs`)
- Form B: a `builders/` module or a `utils/` module, source inline.
  - Place: `src/adapters/driving/http/builders/presets.rs:154` `    source = r##"<div class="preset-card…"##,`
  - Count: 4 templates in 2 files (`builders/presets.rs` 3, `utils/template_helpers.rs` 1) (search: `rg -c '#\[derive\(Template\)\]' src/adapters/driving/http --glob '!*_tests.rs'`)
- Form C: a static HTML file.
  - Place: `src/adapters/driving/http/chat_window/handlers/chat_window.rs:20` `    Html(include_str!("../../../../../../assets/index.html").to_string())`
  - Count: 1 use in 1 file (search: `rg -n 'include_str!' src/adapters/driving/http`)

Rule found: none. `AGENTS.md` names each module's role (`templates/<name>.rs` is "askama templates", `builders/` is "composition fns that assemble HTML, headers, and routes") but no test or rule forbids a template in a builder. The structure guardrail covers `mod.rs` purity and file length (`tests/infrastructure/guardrails/structure.rs`), not this.
Wrong choice: silent.

## (added) A select's `<option>` list: the shared renderer or raw markup in the template

Status: known
Met by: adding a select with a fixed or stored option list.

- Form A: `select_options_html(...)` with `SelectOptionView`s.
  - Place: `src/adapters/driving/http/games/templates/games.rs:271` `            mode_options: select_options_html(SelectOptionView::narrator_modes(game.narrator_mode)),`
  - Count: 6 call sites in 4 files (search: `rg -n 'select_options_html\(' src/adapters/driving/http --glob '!*_tests.rs'`, minus its definition at `utils/template_helpers.rs:23`)
- Form B: `<option>` markup written in the template, including a loop that repeats the shared markup.
  - Place: `src/adapters/driving/http/games/templates/games.rs:223` `                {% for opt in system_options %}<option value="{{ opt.value }}"{% if opt.selected %} selected{% endif %}>{{ opt.label }}</option>{% endfor %}`
  - Count: 15 `<option` sites in 2 template files (search: `rg -c '<option' src/adapters/driving/http --glob '!*_tests.rs'`: `games/templates/games.rs` 10, `settings/templates/settings.rs` 5)

Rule found: the module comment states the split and admits the second form: "Renders an `<option>` list from `SelectOptionView`s, so the selects that use it share one escaping and markup path. The game templates build their own option lists." (`src/adapters/driving/http/utils/template_helpers.rs:10`-`:12`). No test enforces either.
Wrong choice: silent. Both markups are escaped today, so the risk is drift, not an injection.
Note: `games/templates/games.rs:223`–`:238` repeat the exact markup that `utils/template_helpers.rs:15` renders, four times.

## One form

- Answering an out-of-band swap: there is none. No `hx-swap-oob` and no `HX-Trigger`, `HX-Redirect` or `HX-Location` header exists in `src/` or in the repo's scripts (search: `rg -rn 'hx-swap-oob|HX-Trigger|HX-Redirect|HX-Location' src assets --glob '!*.min.js'`). The screen-load `<template data-part>` envelope is the one way a part is written, and `docs/diataxis/reference/frontend/dashboard.md:73` forbids another.
- Where a handler branch returns `NotAccepted`: the `IntoResponse` impl in `src/adapters/driving/http/error.rs:17` is the only converter; the 7 call sites spell `.into_response()` and nothing else exists.
- The failure body's words: `describe_answers` (`src/adapters/driving/http/utils/answer_words.rs:265`) is the one writer of the first line, and `ANSWER_WORDS` (`:153`) is the one table. No second path writes a failure body.

## Not checked

- The `styles/Chronicler` source stylesheet and the built `assets/styles.css` were not compared; how a rule gets from the source stylesheet to the served one (a build step) is not in this area.
- `assets/index.html` was checked only for the ids, classes and `data-` attributes that the rest of the area names; its own structure (tabs, sprite, forms) was not audited.
- The vendored `assets/htmx.min.js` and `assets/idiomorph-ext.min.js` were excluded from every count by design.
