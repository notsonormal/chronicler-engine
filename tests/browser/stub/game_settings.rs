use std::time::Duration;

use super::support::{
    after_settle, eval_string, open_section, start_current, StubRunner, CANCEL_DIALOG,
};
use super::*;
use super::games::choose_in_game_settings_form;

const LOADS_AROUND_THE_DIALOG: usize = 3;

pub(super) const OPEN_RENAME: &str = concat!(
    "async () => {",
    after_settle!(),
    r#"
    await afterSettle(() => document.getElementById('game-rename-open-2').click());
    const input = document.querySelector('#edit-dialog input[name="display_name"]');
    if (!input) return 'the dialog did not open with the Game settings form';
    const title = document.getElementById('edit-dialog-title');
    window.__renameOpening = {
        title: title ? title.textContent.trim() : '',
        focused: document.activeElement === input,
        selected: input.value.length > 0 && input.selectionStart === 0
            && input.selectionEnd === input.value.length,
    };
    input.value = 'A typed name';
    input.focus();
    window.__renameForm = document.querySelector('#edit-dialog .game-settings-form');
    window.__renameInput = input;
    return document.activeElement === input ? '' : 'the name field has no focus';
}"#
);

const RENAME_OPENED_WITH_THE_NAME_SELECTED: &str = r#"() => {
    const opening = window.__renameOpening;
    if (opening.title !== 'Game settings') return 'the dialog title is ' + opening.title;
    if (!opening.focused) return 'the Display name field had no focus';
    return opening.selected ? '' : 'the whole Display name was not selected';
}"#;

pub(super) const RENAME_IS_INTACT: &str = r#"() => {
    const dialog = document.getElementById('edit-dialog');
    const form = document.querySelector('#edit-dialog .game-settings-form');
    const input = form ? form.querySelector('input[name="display_name"]') : null;
    if (!dialog.open) return 'the dialog closed';
    if (form !== window.__renameForm) return 'the Game settings form is a new element';
    if (input !== window.__renameInput) return 'the name field is a new element';
    if (input.value !== 'A typed name') return 'the typed name changed: ' + input.value;
    if (document.activeElement !== input) return 'the name field lost focus';
    return '';
}"#;

/// The wait for a macrotask lets the page's own `afterRequest` listener run first: it sits on
/// the body, and this listener sits on the form.
pub(super) const SAVE_RENAME: &str = r#"async () => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    const ended = new Promise((resolve) =>
        form.addEventListener('htmx:afterRequest', resolve, { once: true }));
    form.querySelector('button[type=submit]').click();
    await ended;
    await new Promise((resolve) => setTimeout(resolve, 0));
    await window.__waitForScreen();
    return '';
}"#;

const OPEN_NEW_GAME_FORM: &str = concat!(
    "async () => {",
    after_settle!(),
    r#"
    await afterSettle(() =>
        document.getElementById('game-new-open').click());
    const name = document.getElementById('game-settings-name');
    const world = document.getElementById('game-settings-world');
    const persona = document.getElementById('game-settings-persona');
    if (!name || !world || !persona) return 'the dialog did not open with the New Game form';
    name.value = 'A typed name';
    window.__newGameForm = document.querySelector('#edit-dialog .game-settings-form');
    window.__newGameName = name;
    window.__newGameWorld = world;
    window.__newGamePersona = persona;
    return '';
}"#
);

const THE_SECOND_WORLD: &str = "test";
const THE_TEST_PERSONA: &str = "test_player";

const NEW_GAME_CHOICE: &str = r#"() => {
    const world = document.getElementById('game-settings-world');
    const persona = document.getElementById('game-settings-persona');
    return [world.value, persona.value];
}"#;

pub(super) async fn open_new_game(page: &playwright_rs::Page) -> String {
    let opened = eval_string(page, OPEN_NEW_GAME_FORM).await;
    if !opened.is_empty() {
        return opened;
    }
    choose_the_second_world(page).await;
    choose_in_game_settings_form(page, "persona_key", THE_TEST_PERSONA).await;
    let (world, persona) = page
        .evaluate::<(), (String, String)>(NEW_GAME_CHOICE, None)
        .await
        .unwrap();
    if world != THE_SECOND_WORLD {
        return format!("the World choice did not take: {world}");
    }
    if persona != THE_TEST_PERSONA {
        return format!("the Persona choice did not take: {persona}");
    }
    String::new()
}

pub(super) const NEW_GAME_IS_INTACT: &str = r#"() => {
    const dialog = document.getElementById('edit-dialog');
    const name = document.getElementById('game-settings-name');
    const world = document.getElementById('game-settings-world');
    const persona = document.getElementById('game-settings-persona');
    if (!dialog.open) return 'the dialog closed';
    if (document.querySelector('#edit-dialog .game-settings-form') !== window.__newGameForm) return 'the New Game form is a new element';
    if (name !== window.__newGameName) return 'the Display name field is a new element';
    if (name.value !== 'A typed name') return 'the typed name changed: ' + name.value;
    if (world !== window.__newGameWorld) return 'the World select is a new element';
    if (persona !== window.__newGamePersona) return 'the Persona select is a new element';
    if (world.value !== 'test') return 'the World choice changed: ' + world.value;
    if (persona.value !== 'test_player') return 'the Persona choice changed: ' + persona.value;
    return '';
}"#;

const NEW_GAME_IS_RENDERED: &str = r#"() => {
    const name = document.getElementById('game-settings-name');
    const world = document.getElementById('game-settings-world');
    const persona = document.getElementById('game-settings-persona');
    if (name.value !== '') return 'the Display name field keeps the typed name: ' + name.value;
    if (world.selectedIndex !== 0) return 'the World select keeps the choice: ' + world.value;
    if (persona.selectedIndex !== 0) return 'the Persona select keeps the choice: ' + persona.value;
    return '';
}"#;

async fn assert_games_panel_loads_around_the_dialog(
    page: &playwright_rs::Page,
    changes: &StubChangesHandle,
    check: &str,
) {
    let before = changes.loads("games");
    for load in 1..=LOADS_AROUND_THE_DIALOG {
        changes.bump();
        ask_once(page).await;
        assert_eq!(eval_string(page, check).await, "", "after load {load}");
    }
    assert_eq!(
        changes.loads("games"),
        before + LOADS_AROUND_THE_DIALOG,
        "the panel loads once for each move of the revision"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 27.4
async fn check_an_open_game_settings_dialog_keeps_its_typed_name_and_focus_through_three_loads(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let changes = stub.changes_handle();
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;

    assert_eq!(eval_string(&page, OPEN_RENAME).await, "");
    assert_games_panel_loads_around_the_dialog(&page, &changes, RENAME_IS_INTACT).await;
}

// [docs/specs/browser_games.md] SCENARIO: 27.5
async fn check_rename_opens_the_game_settings_dialog_with_the_name_selected_and_a_save_shows_the_name(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let changes = stub.changes_handle();
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;

    assert_eq!(eval_string(&page, OPEN_RENAME).await, "");
    assert_eq!(
        eval_string(&page, RENAME_OPENED_WITH_THE_NAME_SELECTED).await,
        "",
        "Rename opens the Game settings form with the Display name selected"
    );
    let before = changes.loads("games");
    assert_eq!(eval_string(&page, SAVE_RENAME).await, "");
    assert_eq!(
        changes.loads("games"),
        before + 1,
        "the saved Game settings must load the panel exactly once"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => document.getElementById('edit-dialog').open ? 'the dialog is still open' : ''"
        )
        .await,
        "",
        "an accepted save closes the dialog"
    );
    let shown = page
        .locator("#game-row-2 .game-name")
        .await
        .inner_text()
        .await
        .unwrap();
    assert_eq!(shown, "A typed name", "the load shows the renamed Game");
}

async fn read_the_saved_flag_of_row(page: &playwright_rs::Page, game: u64) -> serde_json::Value {
    page.evaluate::<(), serde_json::Value>(
        &format!(
            r#"() => {{
                const flag = document.getElementById('game-row-saved-{game}');
                if (!flag) return {{ flag: false, inRow: false, saved: false, label: '' }};
                return {{
                    flag: true,
                    inRow: flag.closest('#game-row-{game}') !== null,
                    saved: flag.hasAttribute('data-saved'),
                    label: getComputedStyle(flag, '::before').content,
                }};
            }}"#
        ),
        None,
    )
    .await
    .unwrap()
}

async fn wait_until_the_row_says_saved(page: &playwright_rs::Page, game: u64) {
    let shown = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        read_the_saved_flag_of_row(page, game)
            .await
            .get("saved")
            .and_then(serde_json::Value::as_bool)
            .unwrap_or(false)
    })
    .await;
    assert!(
        shown,
        "the row of Game {game} says Saved once the screen shows the save: {}",
        read_the_saved_flag_of_row(page, game).await
    );
    let flag = read_the_saved_flag_of_row(page, game).await;
    assert_eq!(
        flag["inRow"],
        serde_json::json!(true),
        "the saved flag of Game {game} sits in its own row"
    );
    assert_eq!(
        flag["label"],
        serde_json::json!("\"Saved\""),
        "the saved flag draws the word Saved"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 27.28
async fn check_an_accepted_save_of_the_game_settings_says_saved_on_the_row_and_a_refused_save_does_not(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;

    assert_eq!(eval_string(&page, OPEN_RENAME).await, "");
    let before = read_the_saved_flag_of_row(&page, 2).await;
    assert_eq!(
        before["flag"],
        serde_json::json!(true),
        "the row of the saved Game carries a saved flag"
    );
    assert_eq!(
        before["saved"],
        serde_json::json!(false),
        "no save was sent yet, so the row says nothing"
    );
    assert_eq!(eval_string(&page, SAVE_RENAME).await, "");
    assert_eq!(
        eval_string(
            &page,
            "() => document.getElementById('edit-dialog').open ? 'the dialog is still open' : ''"
        )
        .await,
        "",
        "an accepted save closes the dialog"
    );
    wait_until_the_row_says_saved(&page, 2).await;

    stub.games_handle().set_game_settings_saves_refused(true);
    assert_eq!(eval_string(&page, OPEN_RENAME).await, "");
    assert_eq!(eval_string(&page, SAVE_RENAME).await, "");
    assert_eq!(
        eval_string(
            &page,
            "() => document.getElementById('edit-dialog').open ? 'open' : ''"
        )
        .await,
        "open",
        "a refused save keeps the dialog open"
    );
    assert_eq!(
        read_the_saved_flag_of_row(&page, 2).await["saved"],
        serde_json::json!(false),
        "a refused save takes the Saved line of the row away"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 27.6
async fn check_the_new_game_dialog_keeps_the_players_name_world_and_persona_through_a_load(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let changes = stub.changes_handle();
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;

    assert_eq!(open_new_game(&page).await, "");
    assert_games_panel_loads_around_the_dialog(&page, &changes, NEW_GAME_IS_INTACT).await;
}

// [docs/specs/browser_games.md] SCENARIO: 27.7
async fn check_cancelling_the_new_game_dialog_discards_the_choice(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let changes = stub.changes_handle();
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;

    assert_eq!(open_new_game(&page).await, "");
    changes.bump();
    ask_once(&page).await;
    assert_eq!(eval_string(&page, NEW_GAME_IS_INTACT).await, "");

    assert_eq!(eval_string(&page, CANCEL_DIALOG).await, "");
    assert_eq!(
        eval_string(&page, OPEN_NEW_GAME_WITHOUT_CHOOSING).await,
        "",
        "the New Game control opens a fresh form"
    );
    assert_eq!(
        eval_string(&page, NEW_GAME_IS_RENDERED).await,
        "",
        "the form that opens again shows the first options, not the discarded choice"
    );
}

const OPEN_NEW_GAME_WITHOUT_CHOOSING: &str = concat!(
    "async () => {",
    after_settle!(),
    r#"
    await afterSettle(() =>
        document.getElementById('game-new-open').click());
    return document.getElementById('game-settings-world') ? '' : 'the dialog did not open with the New Game form';
}"#
);

// [docs/specs/browser_games.md] SCENARIO: 27.29
async fn check_the_narrator_mode_select_says_what_the_chosen_mode_does_and_follows_a_change(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    const NOVEL_DESCRIPTION: &str = "You write what your Persona does and says. \
        The narrator plays the World and every Character.";
    const INTERACTIVE_FICTION_DESCRIPTION: &str = "You type short Actions. \
        The narrator turns them into what your Persona does and says.";

    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;
    assert_eq!(eval_string(&page, OPEN_NEW_GAME_WITHOUT_CHOOSING).await, "");

    assert_eq!(
        read_the_narrator_mode_description(&page).await,
        ("novel".to_string(), NOVEL_DESCRIPTION.to_string()),
        "the form opens on Novel and says what the Novel narrator does"
    );

    choose_in_game_settings_form(&page, "narrator_mode", "interactive_fiction").await;
    assert_eq!(
        read_the_narrator_mode_description(&page).await,
        (
            "interactive_fiction".to_string(),
            INTERACTIVE_FICTION_DESCRIPTION.to_string()
        ),
        "choosing Interactive Fiction moves the description with the Narrator Mode"
    );

    choose_in_game_settings_form(&page, "narrator_mode", "novel").await;
    choose_the_second_world(&page).await;
    assert_eq!(
        read_the_narrator_mode_description(&page).await,
        (
            "interactive_fiction".to_string(),
            INTERACTIVE_FICTION_DESCRIPTION.to_string()
        ),
        "a World whose Narrator Mode is Interactive Fiction moves the description too"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 27.30
async fn check_the_description_under_the_world_and_the_persona_selects_follows_each_select(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;
    assert_eq!(eval_string(&page, OPEN_NEW_GAME_WITHOUT_CHOOSING).await, "");

    assert_eq!(
        read_the_description(&page, "game-settings-world-description").await,
        "A coastal estate.",
        "the paragraph under the World select reads the description of its first World"
    );
    assert!(
        read_the_description(&page, "game-settings-persona-description")
            .await
            .starts_with("Julian "),
        "the paragraph under the Persona select reads the description of its first Persona"
    );

    choose_the_second_world(&page).await;
    assert_eq!(
        read_the_description(&page, "game-settings-world-description").await,
        "A small testing kingdom for UI tests",
        "the paragraph under the World select follows its select"
    );

    assert_eq!(eval_string(&page, CHOOSE_THE_TEST_PLAYER).await, "");
    let persona_description =
        read_the_description(&page, "game-settings-persona-description").await;
    assert!(
        persona_description.starts_with("Test Player "),
        "the paragraph under the Persona select follows its select: {persona_description}"
    );
}

const READ_PERSONA_FILTER_STATE: &str = r#"() => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    const select = document.getElementById('game-settings-persona');
    const picker = form.querySelector('.game-settings-persona-picker');
    const empty = form.querySelector('.game-settings-persona-empty');
    const submit = form.querySelector('button[type=submit]');
    const description = document.getElementById('game-settings-persona-description');
    const visible = Array.from(select.options)
        .filter((opt) => !opt.hidden)
        .map((opt) => opt.value);
    const hidden = Array.from(select.options)
        .filter((opt) => opt.hidden)
        .map((opt) => opt.value);
    return JSON.stringify({
        sameSelect: select === window.__filterPersonaSelect,
        value: select.value,
        visible,
        hidden,
        pickerHidden: picker.hidden,
        emptyHidden: empty.hidden,
        emptyText: empty.textContent.trim(),
        submitDisabled: submit.disabled,
        description: description ? description.textContent.trim() : '',
    });
}"#;

async fn persona_filter_state(page: &playwright_rs::Page) -> serde_json::Value {
    let text = eval_string(page, READ_PERSONA_FILTER_STATE).await;
    serde_json::from_str(&text).unwrap_or_else(|_| panic!("persona state reads: {text}"))
}

// [docs/specs/browser_games.md] SCENARIO: 27.31
async fn check_a_world_change_filters_personas_and_keeps_a_free_persona(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;
    assert_eq!(eval_string(&page, OPEN_NEW_GAME_WITHOUT_CHOOSING).await, "");
    eval_string(
        &page,
        "() => { window.__filterPersonaSelect = document.getElementById('game-settings-persona'); return ''; }",
    )
    .await;

    let initial = persona_filter_state(&page).await;
    assert_eq!(initial["value"], "julian");
    assert_eq!(
        initial["visible"],
        serde_json::json!(["julian", "test_player"])
    );
    assert_eq!(initial["hidden"], serde_json::json!(["test_resident"]));

    choose_the_second_world(&page).await;
    let on_test = persona_filter_state(&page).await;
    assert_eq!(on_test["sameSelect"], serde_json::json!(true));
    assert_eq!(
        on_test["visible"],
        serde_json::json!(["test_resident", "test_player"])
    );
    assert_eq!(on_test["hidden"], serde_json::json!(["julian"]));
    assert_eq!(
        on_test["value"], "test_resident",
        "choosing another World selects its first visible Persona when the old one hides"
    );
    assert!(
        on_test["description"]
            .as_str()
            .unwrap()
            .starts_with("Test Resident "),
        "Persona description updates with the auto-selected Persona: {}",
        on_test["description"]
    );

    choose_in_game_settings_form(&page, "persona_key", "test_player").await;
    choose_in_game_settings_form(&page, "world_key", "redmist_estate").await;
    let back_on_redmist = persona_filter_state(&page).await;
    assert_eq!(back_on_redmist["sameSelect"], serde_json::json!(true));
    assert_eq!(
        back_on_redmist["value"], "test_player",
        "a free Persona stays selected across World changes"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 27.32
async fn check_switching_to_a_world_with_no_personas_shows_empty_state_and_disables_submit(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    use chronicler_engine::adapters::driving::http::games::templates::game_settings::PersonaChoiceView;

    stub.games_handle()
        .set_new_game_personas(vec![PersonaChoiceView {
            key: "julian".to_string(),
            world_key: Some("redmist_estate".to_string()),
            name: "Julian".to_string(),
            description: "Julian of Redmist Estate.".to_string(),
        }]);
    start_current(&page).await;
    open_section(&page, "games", ".games-panel").await;
    assert_eq!(eval_string(&page, OPEN_NEW_GAME_WITHOUT_CHOOSING).await, "");
    eval_string(
        &page,
        "() => { window.__filterPersonaSelect = document.getElementById('game-settings-persona'); return ''; }",
    )
    .await;

    let initial = persona_filter_state(&page).await;
    assert_eq!(initial["pickerHidden"], serde_json::json!(false));
    assert_eq!(initial["emptyHidden"], serde_json::json!(true));
    assert_eq!(initial["submitDisabled"], serde_json::json!(false));

    choose_the_second_world(&page).await;
    let on_empty_world = persona_filter_state(&page).await;
    assert_eq!(on_empty_world["pickerHidden"], serde_json::json!(true));
    assert_eq!(on_empty_world["emptyHidden"], serde_json::json!(false));
    assert_eq!(
        on_empty_world["emptyText"],
        "No personas available. Create a persona first."
    );
    assert_eq!(on_empty_world["submitDisabled"], serde_json::json!(true));

    choose_in_game_settings_form(&page, "world_key", "redmist_estate").await;
    let restored = persona_filter_state(&page).await;
    assert_eq!(restored["pickerHidden"], serde_json::json!(false));
    assert_eq!(restored["emptyHidden"], serde_json::json!(true));
    assert_eq!(restored["submitDisabled"], serde_json::json!(false));
    assert_eq!(restored["value"], "julian");
}

async fn read_the_description(page: &playwright_rs::Page, id: &str) -> String {
    page.evaluate::<String, String>(
        r#"(id) => {
            const description = document.getElementById(id);
            return description ? description.textContent.trim() : '';
        }"#,
        Some(&id.to_string()),
    )
    .await
    .unwrap()
}

const CHOOSE_THE_TEST_PLAYER: &str = r#"() => {
    const persona = document.getElementById('game-settings-persona');
    persona.value = 'test_player';
    persona.dispatchEvent(new Event('change', { bubbles: true }));
    return '';
}"#;

pub(super) async fn read_the_narrator_mode_description(
    page: &playwright_rs::Page,
) -> (String, String) {
    page.evaluate::<(), (String, String)>(
        r#"() => {
            const select = document.getElementById('game-settings-mode');
            const description = document.getElementById('game-settings-mode-description');
            return [select.value, description ? description.textContent.trim() : ''];
        }"#,
        None,
    )
    .await
    .unwrap()
}

pub(super) async fn choose_the_second_world(page: &playwright_rs::Page) {
    choose_in_game_settings_form(page, "world_key", THE_SECOND_WORLD).await;
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_an_open_game_settings_dialog_keeps_its_typed_name_and_focus_through_three_loads,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_rename_opens_the_game_settings_dialog_with_the_name_selected_and_a_save_shows_the_name,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_new_game_dialog_keeps_the_players_name_world_and_persona_through_a_load,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_an_accepted_save_of_the_game_settings_says_saved_on_the_row_and_a_refused_save_does_not,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_cancelling_the_new_game_dialog_discards_the_choice,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_narrator_mode_select_says_what_the_chosen_mode_does_and_follows_a_change,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_description_under_the_world_and_the_persona_selects_follows_each_select,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_world_change_filters_personas_and_keeps_a_free_persona,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_switching_to_a_world_with_no_personas_shows_empty_state_and_disables_submit,
        )
        .await;
}
