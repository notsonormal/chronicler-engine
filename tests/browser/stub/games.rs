use std::sync::{Arc, Mutex};
use std::time::Duration;

use crate::test_utils::RESET_CONFIRMATION;

use super::support::{
    ask_once_without_waiting, assert_busy_refusal, CANCEL_DIALOG, dialog_is_open, eval_string,
    hold_screen_loads, record_requests_to, recorded_requests, release_screen_loads, start_current,
    wait_for_held_screen_load, wait_until_dialog_closed, wait_until_focused, NOTICE,
};
use super::*;
use super::game_settings::read_the_narrator_mode_description;
use super::support::StubRunner;

const SAVED_GAME_ROWS: &str = ".games-list .game-item";
const PAGE_SIZE: usize = 50;

async fn saved_game_rows(page: &playwright_rs::Page) -> usize {
    page.query_selector_all(SAVED_GAME_ROWS)
        .await
        .unwrap_or_default()
        .len()
}

async fn wait_for_saved_game_rows(page: &playwright_rs::Page, rows: usize) {
    let shown = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        saved_game_rows(page).await == rows
    })
    .await;
    assert!(
        shown,
        "the Saved Games list must show {rows} Games, shows {}",
        saved_game_rows(page).await
    );
}

async fn pager_position(page: &playwright_rs::Page) -> String {
    page.locator(".games-page-position")
        .await
        .inner_text()
        .await
        .unwrap_or_default()
}

async fn pager_is_enabled(page: &playwright_rs::Page, control: &str) -> bool {
    page.locator(&format!(".games-page-{control}"))
        .await
        .is_enabled()
        .await
        .unwrap()
}

// [docs/specs/browser_games.md] SCENARIO: 3
async fn check_next_and_previous_move_between_the_pages_of_saved_games(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.games_handle().set_saved_games(PAGE_SIZE as u64 + 1);
    open_games_tab(&page).await;
    wait_for_saved_game_rows(&page, PAGE_SIZE).await;
    assert_eq!(pager_position(&page).await, "Page 1 of 2");
    assert!(!pager_is_enabled(&page, "previous").await);
    assert!(pager_is_enabled(&page, "next").await);

    page.locator(".games-page-next")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_saved_game_rows(&page, 1).await;
    assert_eq!(pager_position(&page).await, "Page 2 of 2");
    assert!(!pager_is_enabled(&page, "next").await);
    assert!(pager_is_enabled(&page, "previous").await);

    load_screen_now(&page).await;
    wait_for_saved_game_rows(&page, 1).await;
    assert_eq!(
        pager_position(&page).await,
        "Page 2 of 2",
        "a load of the screen keeps the page"
    );

    page.locator(".games-page-previous")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_saved_game_rows(&page, PAGE_SIZE).await;
    assert_eq!(pager_position(&page).await, "Page 1 of 2");
}

// [docs/specs/browser_games.md] SCENARIO: 4
async fn check_the_page_of_saved_games_survives_a_tab_change_and_a_reload(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.games_handle().set_saved_games(PAGE_SIZE as u64 + 1);
    open_games_tab(&page).await;
    wait_for_saved_game_rows(&page, PAGE_SIZE).await;
    page.locator(".games-page-next")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_saved_game_rows(&page, 1).await;
    assert_eq!(pager_position(&page).await, "Page 2 of 2");

    open_worlds_tab(&page).await;
    open_games_tab(&page).await;

    wait_for_saved_game_rows(&page, 1).await;
    assert_eq!(
        pager_position(&page).await,
        "Page 2 of 2",
        "the tab change keeps the page"
    );

    page.reload(None).await.unwrap();
    wait_for_screen_current(&page).await;
    wait_for_saved_game_rows(&page, 1).await;
    assert_eq!(
        pager_position(&page).await,
        "Page 2 of 2",
        "the reload keeps the page, as it keeps the Settings sub-tab"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 5
async fn check_a_click_on_next_during_a_load_drops_the_old_answer(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.games_handle().set_saved_games(PAGE_SIZE as u64 + 1);
    start_current(&page).await;
    open_games_tab(&page).await;
    wait_for_saved_game_rows(&page, PAGE_SIZE).await;
    hold_screen_loads(&page).await;
    stub.changes_handle().bump();
    ask_once_without_waiting(&page).await;
    wait_for_held_screen_load(&page).await;

    page.locator(".games-page-next")
        .await
        .click(None)
        .await
        .unwrap();
    release_screen_loads(&page).await;

    wait_for_saved_game_rows(&page, 1).await;
    assert_eq!(
        pager_position(&page).await,
        "Page 2 of 2",
        "the old answer, which asked for page 1, must not hide page 2"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 6
async fn check_next_on_the_last_page_keeps_keyboard_focus_and_does_nothing(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.games_handle().set_saved_games(PAGE_SIZE as u64 + 1);
    open_games_tab(&page).await;
    wait_for_saved_game_rows(&page, PAGE_SIZE).await;

    page.locator(".games-page-next")
        .await
        .focus()
        .await
        .unwrap();
    page.keyboard().press("Enter", None).await.unwrap();
    wait_for_saved_game_rows(&page, 1).await;
    assert_eq!(pager_position(&page).await, "Page 2 of 2");
    assert!(
        wait_until_focused(&page, ".games-page-next", Duration::from_secs(5)).await,
        "Next must keep keyboard focus when it reaches the last page"
    );

    let requests_before = stub.changes_handle().screen_requests().len();
    page.keyboard().press("Enter", None).await.unwrap();
    load_screen_now(&page).await;
    wait_for_saved_game_rows(&page, 1).await;

    assert_eq!(
        stub.changes_handle().screen_requests().len(),
        requests_before + 1,
        "a press on Next at the last page must ask for no screen load; only the load of this check"
    );
    assert_eq!(pager_position(&page).await, "Page 2 of 2");
    assert!(
        wait_until_focused(&page, ".games-page-next", Duration::from_secs(5)).await,
        "Next must keep keyboard focus after a press that does nothing"
    );
}

const GAME_SETTINGS_FORM_STATE: &str = r#"() => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    if (!form) return 'no Game settings form';
    const value = (name) => {
        const field = form.elements[name];
        if (!field) return null;
        return field.type === 'checkbox' ? field.checked : field.value;
    };
    const shown = (name) => Array.from(form.elements[name].options)
        .filter((option) => !option.hidden).map((option) => option.value);
    return JSON.stringify({
        display_name: value('display_name'),
        persona_key: value('persona_key'),
        narrator_mode: value('narrator_mode'),
        narrative_perspective: value('narrative_perspective'),
        narrative_tense: value('narrative_tense'),
        options_always_on: value('options_always_on'),
        authors_note: value('authors_note'),
        system_preset_id: value('system_preset_id'),
        quantifier_preset_id: value('quantifier_preset_id'),
        objective_check_preset_id: value('objective_check_preset_id'),
        impersonate_preset_id: value('impersonate_preset_id'),
        options_preset_id: value('options_preset_id'),
        system_shown: shown('system_preset_id'),
        quantifier_shown: shown('quantifier_preset_id'),
        objective_check_shown: shown('objective_check_preset_id'),
        impersonate_shown: shown('impersonate_preset_id'),
        options_shown: shown('options_preset_id'),
    });
}"#;

async fn game_settings_form_state(page: &playwright_rs::Page) -> serde_json::Value {
    let text = eval_string(page, GAME_SETTINGS_FORM_STATE).await;
    serde_json::from_str(&text).unwrap_or_else(|_| panic!("the form state reads: {text}"))
}

pub(super) async fn choose_in_game_settings_form(
    page: &playwright_rs::Page,
    name: &str,
    value: &str,
) {
    page.evaluate::<(String, String), ()>(
        r#"([name, value]) => {
            const select = document.querySelector('#edit-dialog .game-settings-form form').elements[name];
            select.value = value;
            select.dispatchEvent(new Event('change', { bubbles: true }));
        }"#,
        Some(&(name.to_string(), value.to_string())),
    )
    .await
    .unwrap();
}

async fn open_game_settings_dialog(page: &playwright_rs::Page, opener: &str) {
    open_games_tab(page).await;
    click_and_settle(page, opener, "#edit-dialog-body").await;
    assert!(
        dialog_is_open(page).await,
        "{opener} opens the Game settings dialog"
    );
}

fn world_defaults(world: &str) -> serde_json::Value {
    match world {
        "test" => serde_json::json!({
            "narrator_mode": "interactive_fiction",
            "narrative_perspective": "third",
            "narrative_tense": "present",
            "options_always_on": true,
            "system_preset_id": "system_if_default",
            "quantifier_preset_id": "quantifier_if_default",
            "objective_check_preset_id": "objective_check_if_default",
            "impersonate_preset_id": "impersonate_if_default",
            "options_preset_id": "options_if_default",
            "system_shown": ["system_if_default", "system_both"],
            "quantifier_shown": ["quantifier_default", "quantifier_both", "quantifier_if_default"],
            "objective_check_shown": ["objective_check_if_default", "objective_check_both"],
            "impersonate_shown": ["impersonate_default", "impersonate_both", "impersonate_if_default"],
        }),
        "redmist_estate" => serde_json::json!({
            "narrator_mode": "novel",
            "narrative_perspective": "second",
            "narrative_tense": "past",
            "options_always_on": false,
            "system_preset_id": "system_default",
            "quantifier_preset_id": "quantifier_default",
            "objective_check_preset_id": "objective_check_default",
            "impersonate_preset_id": "impersonate_default",
            "options_preset_id": "options_default",
            "system_shown": ["system_default", "system_both"],
            "quantifier_shown": ["quantifier_default", "quantifier_both", "quantifier_novel_only"],
            "objective_check_shown": ["objective_check_default", "objective_check_both"],
            "impersonate_shown": ["impersonate_default", "impersonate_both"],
        }),
        other => panic!("the stub server serves no World {other:?}"),
    }
}

fn assert_shows(state: &serde_json::Value, expected: &serde_json::Value, when: &str) {
    for (field, value) in expected.as_object().expect("an object of fields") {
        assert_eq!(&state[field], value, "{when}: the field {field}");
    }
}

// [docs/specs/browser_games.md] SCENARIO: 9
async fn check_a_world_change_in_the_new_game_dialog_sets_the_defaults_of_the_new_world_and_keeps_the_typed_note(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    start_current(&page).await;
    open_game_settings_dialog(&page, "#game-new-open").await;
    assert_shows(
        &game_settings_form_state(&page).await,
        &world_defaults("redmist_estate"),
        "the form opens with the first World",
    );
    page.evaluate::<(), ()>(
        r#"() => {
            const form = document.querySelector('#edit-dialog .game-settings-form form');
            form.elements.display_name.value = 'A typed name';
            form.elements.authors_note.value = 'A typed note';
            form.elements.persona_key.value = 'test_player';
            form.elements.persona_key.dispatchEvent(new Event('change', { bubbles: true }));
        }"#,
        None,
    )
    .await
    .unwrap();
    // Presets that are the default of neither World, so each World change must replace them.
    choose_in_game_settings_form(&page, "quantifier_preset_id", "quantifier_both").await;
    choose_in_game_settings_form(&page, "options_preset_id", "options_two").await;

    choose_in_game_settings_form(&page, "world_key", "test").await;
    let state = game_settings_form_state(&page).await;
    assert_shows(&state, &world_defaults("test"), "after the second World");
    assert_eq!(
        state["display_name"], "A typed name",
        "the typed name stays"
    );
    assert_eq!(
        state["persona_key"], "test_player",
        "the chosen Persona stays"
    );
    assert_eq!(
        state["authors_note"], "A typed note",
        "the typed Author's Note stays"
    );

    choose_in_game_settings_form(&page, "quantifier_preset_id", "quantifier_both").await;
    choose_in_game_settings_form(&page, "options_preset_id", "options_two").await;
    choose_in_game_settings_form(&page, "world_key", "redmist_estate").await;
    let state = game_settings_form_state(&page).await;
    assert_shows(
        &state,
        &world_defaults("redmist_estate"),
        "after the first World again",
    );
    assert_eq!(
        state["authors_note"], "A typed note",
        "the typed Author's Note stays after the first World again"
    );
    assert_eq!(eval_string(&page, CANCEL_DIALOG).await, "");
}

// [docs/specs/browser_games.md] SCENARIO: 10
async fn check_a_mode_change_switches_the_mode_presets_limits_their_lists_and_sets_the_default_perspective(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    start_current(&page).await;
    open_game_settings_dialog(&page, "#game-settings-open-2").await;
    assert_shows(
        &game_settings_form_state(&page).await,
        &serde_json::json!({
            "narrator_mode": "novel",
            "narrative_perspective": "third",
            "narrative_tense": "present",
            "system_preset_id": "system_both",
            "quantifier_preset_id": "quantifier_both",
            "objective_check_preset_id": "objective_check_both",
            "impersonate_preset_id": "impersonate_both",
            "options_preset_id": "options_two",
        }),
        "the form opens with the Game settings of the Game",
    );

    choose_in_game_settings_form(&page, "narrator_mode", "interactive_fiction").await;
    assert_shows(
        &game_settings_form_state(&page).await,
        &serde_json::json!({
            "narrative_perspective": "second",
            "narrative_tense": "present",
            "system_preset_id": "system_if_default",
            "quantifier_preset_id": "quantifier_if_default",
            "objective_check_preset_id": "objective_check_if_default",
            "impersonate_preset_id": "impersonate_if_default",
            "options_preset_id": "options_if_default",
            "system_shown": ["system_if_default", "system_both"],
            "quantifier_shown": ["quantifier_default", "quantifier_both", "quantifier_if_default"],
            "objective_check_shown": ["objective_check_if_default", "objective_check_both"],
            "impersonate_shown": ["impersonate_default", "impersonate_both", "impersonate_if_default"],
            "options_shown": ["options_default", "options_if_default", "options_two"],
        }),
        "after Interactive Fiction",
    );
    assert_eq!(
        read_the_narrator_mode_description(&page).await.1,
        "You type short Actions. The narrator turns them into what your Persona does and says.",
        "the paragraph under the Narrator Mode select reads the Interactive Fiction description"
    );

    choose_in_game_settings_form(&page, "narrator_mode", "novel").await;
    assert_shows(
        &game_settings_form_state(&page).await,
        &serde_json::json!({
            "narrative_perspective": "third",
            "system_preset_id": "system_default",
            "quantifier_preset_id": "quantifier_default",
            "objective_check_preset_id": "objective_check_default",
            "impersonate_preset_id": "impersonate_default",
            "options_preset_id": "options_default",
            "system_shown": ["system_default", "system_both"],
            "quantifier_shown": ["quantifier_default", "quantifier_both", "quantifier_novel_only"],
            "objective_check_shown": ["objective_check_default", "objective_check_both"],
            "impersonate_shown": ["impersonate_default", "impersonate_both"],
            "options_shown": ["options_default", "options_two"],
        }),
        "after Novel again",
    );
    assert_eq!(
        read_the_narrator_mode_description(&page).await.1,
        "You write what your Persona does and says. The narrator plays the World and every Character.",
        "the paragraph under the Narrator Mode select reads the Novel description again"
    );
    assert_eq!(eval_string(&page, CANCEL_DIALOG).await, "");
}

// [docs/specs/browser_games.md] SCENARIO: 11
async fn check_the_game_settings_dialog_sends_no_save_with_an_empty_display_name(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    start_current(&page).await;
    open_game_settings_dialog(&page, "#game-settings-open-2").await;
    record_requests_to(&page, "/games/2/settings").await;
    assert_eq!(
        eval_string(
            &page,
            r#"() => {
                const form = document.querySelector('#edit-dialog .game-settings-form form');
                form.elements.display_name.value = '';
                let submitted = false;
                let refused = false;
                form.addEventListener('submit', () => { submitted = true; }, { once: true });
                form.addEventListener('invalid', () => { refused = true; }, { capture: true, once: true });
                form.querySelector('button[type=submit]').click();
                if (form.checkValidity()) return 'the form accepts an empty Display name';
                if (!refused) return 'the browser did not refuse the empty Display name';
                if (submitted) return 'the form fired a submit event';
                return '';
            }"#
        )
        .await,
        ""
    );
    assert_eq!(
        recorded_requests(&page).await,
        Vec::<String>::new(),
        "an empty Display name sends no Save"
    );
    assert!(
        dialog_is_open(&page).await
            && eval_string(
                &page,
                "() => document.querySelector('#edit-dialog .game-settings-form') ? '' : 'no form'"
            )
            .await
            .is_empty(),
        "the dialog stays open with the Game settings form"
    );
    assert_eq!(eval_string(&page, CANCEL_DIALOG).await, "");
}

// [docs/specs/browser_games.md] SCENARIO: 12
async fn check_switch_reset_and_new_game_show_the_game_tab(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let prompt = Arc::new(Mutex::new(None::<String>));
    let seen = Arc::clone(&prompt);
    page.on_dialog(move |dialog| {
        let seen = Arc::clone(&seen);
        async move {
            *seen.lock().unwrap() = Some(dialog.message().to_string());
            dialog.accept(None).await
        }
    })
    .await
    .unwrap();

    let games = stub.games_handle();
    games.set_reset_succeeds(true);
    games.set_create_succeeds(true);

    open_games_tab(&page).await;
    page.locator(r#".games-list button[hx-post="/games/2/switch"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    let switched = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        active_tab(&page).await == "game"
    })
    .await;
    assert!(switched, "Switch shows the Game tab");

    open_games_tab(&page).await;
    page.locator(".game-item.active .btn-reset-small")
        .await
        .click(None)
        .await
        .unwrap();
    let reset = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        active_tab(&page).await == "game"
    })
    .await;
    assert!(reset, "Reset shows the Game tab");
    assert_eq!(prompt.lock().unwrap().as_deref(), Some(RESET_CONFIRMATION));

    open_games_tab(&page).await;
    click_and_settle(&page, "#game-new-open", "#edit-dialog-body").await;
    page.locator("#edit-dialog .game-settings-form form button[type=submit]")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_dialog_closed(&page, "New Game closes the dialog").await;
    let created = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        active_tab(&page).await == "game"
    })
    .await;
    assert!(created, "Start New Game shows the Game tab");
}

// [docs/specs/browser_games.md] SCENARIO: 13
async fn check_a_refused_switch_or_an_invalid_new_game_from_the_games_tab_keeps_the_open_tab(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    start_current(&page).await;
    open_games_tab(&page).await;
    stub.games_handle().set_switches_refused(true);
    page.locator(r#".games-list button[hx-post="/games/2/switch"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    assert_busy_refusal(&page, NOTICE, "the refused switch reports in the notice").await;
    assert_eq!(
        active_tab(&page).await,
        "games",
        "a refused switch keeps the tab"
    );

    click_and_settle(&page, "#game-new-open", "#edit-dialog-body").await;
    assert!(
        dialog_is_open(&page).await,
        "the New Game control opens the dialog"
    );
    page.locator("#edit-dialog .game-settings-form form button[type=submit]")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_error_disclosure(
        &page,
        "#edit-dialog [data-error-slot]",
        "the rejected New Game reports in the slot of its form",
    )
    .await;
    assert!(
        dialog_is_open(&page).await,
        "a rejected New Game keeps the dialog open"
    );
    assert_eq!(
        active_tab(&page).await,
        "games",
        "a rejected New Game keeps the tab"
    );
    assert_eq!(eval_string(&page, CANCEL_DIALOG).await, "");
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_next_and_previous_move_between_the_pages_of_saved_games,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_page_of_saved_games_survives_a_tab_change_and_a_reload,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_click_on_next_during_a_load_drops_the_old_answer,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_next_on_the_last_page_keeps_keyboard_focus_and_does_nothing,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_world_change_in_the_new_game_dialog_sets_the_defaults_of_the_new_world_and_keeps_the_typed_note,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_mode_change_switches_the_mode_presets_limits_their_lists_and_sets_the_default_perspective,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_game_settings_dialog_sends_no_save_with_an_empty_display_name,
        )
        .await;
    runner
        .run_accepting_delete_confirmation(
            StubActionOutcome::Pending,
            check_switch_reset_and_new_game_show_the_game_tab,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_refused_switch_or_an_invalid_new_game_from_the_games_tab_keeps_the_open_tab,
        )
        .await;
}
