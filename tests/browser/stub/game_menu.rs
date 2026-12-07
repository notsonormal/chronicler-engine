use std::time::Duration;

use super::support::{
    assert_busy_refusal, dialog_is_open, eval_string, hold_screen_loads, open_section, NOTICE,
    release_screen_loads, wait_for_held_screen_load, wait_until_dialog_closed, wait_until_focused,
    CANCEL_DIALOG,
};
use super::support::StubRunner;
use super::*;

const WAIT: Duration = Duration::from_secs(5);
const MENU_BUTTON: &str = "#game-menu-button";

const MENU_STATE: &str = r#"() => {
    const menu = document.getElementById('game-menu');
    const button = document.getElementById('game-menu-button');
    const focused = document.activeElement;
    return JSON.stringify({
        open: !!menu && !menu.hidden,
        expanded: !!button && button.getAttribute('aria-expanded') === 'true',
        focused: focused && focused.id ? focused.id : (focused ? focused.localName : ''),
    });
}"#;

#[derive(serde::Deserialize, Debug, PartialEq)]
struct MenuState {
    open: bool,
    expanded: bool,
    focused: String,
}

async fn menu_state(page: &playwright_rs::Page) -> MenuState {
    serde_json::from_str(&eval_string(page, MENU_STATE).await)
        .expect("the menu state reads as JSON")
}

fn open_on(focused: &str) -> MenuState {
    MenuState {
        open: true,
        expanded: true,
        focused: focused.to_string(),
    }
}

fn closed_on(focused: &str) -> MenuState {
    MenuState {
        open: false,
        expanded: false,
        focused: focused.to_string(),
    }
}

async fn press(page: &playwright_rs::Page, key: &str) {
    page.keyboard().press(key, None).await.unwrap();
}

async fn click(page: &playwright_rs::Page, selector: &str) {
    page.locator(selector)
        .await
        .click(None)
        .await
        .unwrap_or_else(|e| panic!("click('{selector}') failed: {e}"));
}

async fn open_menu(page: &playwright_rs::Page) {
    wait_until_visible(page, MENU_BUTTON, WAIT).await;
    click(page, MENU_BUTTON).await;
    assert_eq!(
        menu_state(page).await,
        open_on("game-menu-rename"),
        "the Game menu opens"
    );
}

async fn wait_for_dialog_form(page: &playwright_rs::Page, form: &str) {
    wait_until_visible(page, &format!("#edit-dialog {form}"), WAIT).await;
}

async fn cancel_and_expect_focus_on_the_menu_button(page: &playwright_rs::Page, opened: &str) {
    assert_eq!(eval_string(page, CANCEL_DIALOG).await, "");
    wait_until_dialog_closed(page, "the Cancel closes the dialog").await;
    assert!(
        wait_until_focused(page, MENU_BUTTON, WAIT).await,
        "focus returns to the Game menu button after the dialog of {opened} closes"
    );
}

/// The Tab order of the page: each control that the keyboard reaches, in DOM order. No
/// control of the page sets a positive `tabindex`.
const FOCUS_IS_ON_THE_CONTROL_AFTER_THE_MENU_BUTTON: &str = r#"() => {
    const selector = 'a[href], button, input, select, textarea, summary, [tabindex]';
    const reachable = Array.from(document.querySelectorAll(selector)).filter((element) =>
        element.tabIndex >= 0 && !element.disabled && element.getClientRects().length > 0);
    const button = document.getElementById('game-menu-button');
    const next = reachable[reachable.indexOf(button) + 1];
    if (!next) return 'no control follows the Game menu button';
    const describe = (element) => element ? (element.id || element.outerHTML.slice(0, 80)) : 'nothing';
    return document.activeElement === next
        ? ''
        : `focus is on ${describe(document.activeElement)}, the next control is ${describe(next)}`;
}"#;

// [docs/specs/browser_games.md] SCENARIO: 27.19
async fn check_the_game_menu_opens_from_the_display_name_and_works_with_the_keyboard_and_the_mouse(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_menu(&page).await;
    press(&page, "ArrowDown").await;
    assert_eq!(menu_state(&page).await, open_on("game-menu-settings"));
    press(&page, "End").await;
    assert_eq!(menu_state(&page).await, open_on("game-menu-reset"));
    press(&page, "ArrowDown").await;
    assert_eq!(
        menu_state(&page).await,
        open_on("game-menu-rename"),
        "ArrowDown wraps to the first item"
    );
    press(&page, "ArrowUp").await;
    assert_eq!(
        menu_state(&page).await,
        open_on("game-menu-reset"),
        "ArrowUp wraps to the last item"
    );
    press(&page, "Home").await;
    assert_eq!(menu_state(&page).await, open_on("game-menu-rename"));

    press(&page, "Escape").await;
    assert_eq!(
        menu_state(&page).await,
        closed_on("game-menu-button"),
        "Escape closes the menu"
    );

    press(&page, "ArrowDown").await;
    assert_eq!(
        menu_state(&page).await,
        open_on("game-menu-rename"),
        "ArrowDown on the button opens the menu"
    );
    page.evaluate::<(), ()>(
        "() => document.getElementById('game-menu-button').focus()",
        None,
    )
    .await
    .unwrap();
    assert_eq!(
        menu_state(&page).await,
        open_on("game-menu-button"),
        "focus on the button keeps the menu open"
    );
    press(&page, "Escape").await;
    assert_eq!(
        menu_state(&page).await,
        closed_on("game-menu-button"),
        "Escape on the button closes the open menu"
    );
    press(&page, "ArrowDown").await;
    assert_eq!(menu_state(&page).await, open_on("game-menu-rename"));
    press(&page, "Tab").await;
    let after_tab = menu_state(&page).await;
    assert!(
        !after_tab.open && !after_tab.expanded,
        "Tab closes the menu: {after_tab:?}"
    );
    assert_eq!(
        eval_string(&page, FOCUS_IS_ON_THE_CONTROL_AFTER_THE_MENU_BUTTON).await,
        "",
        "Tab moves focus to the control after the Game menu button: {after_tab:?}"
    );

    open_menu(&page).await;
    click(&page, "#story-log").await;
    let after_click = menu_state(&page).await;
    assert!(
        !after_click.open && !after_click.expanded,
        "a click elsewhere closes the menu: {after_click:?}"
    );
}

// [docs/specs/browser_games.md] SCENARIO: 27.20
async fn check_an_open_game_menu_stays_open_through_a_screen_load_and_keeps_its_focus(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    open_menu(&page).await;
    press(&page, "ArrowDown").await;
    page.evaluate::<(), ()>(
        "() => { window.__settingsItem = document.getElementById('game-menu-settings'); }",
        None,
    )
    .await
    .unwrap();

    hold_screen_loads(&page).await;
    stub.games_handle().set_saved_games(4);
    wait_for_held_screen_load(&page).await;
    release_screen_loads(&page).await;

    let listed = wait_for_condition_async(WAIT, Duration::from_millis(25), || async {
        eval_string(
            &page,
            "() => Array.from(document.querySelectorAll('#game-menu .game-menu-switch-name')).map((n) => n.textContent).join('|')",
        )
        .await
            == "Saga 01|Saga 02|Saga 03"
    })
    .await;
    assert!(listed, "the Switch Game section lists the new saved Games");
    assert_eq!(
        menu_state(&page).await,
        open_on("game-menu-settings"),
        "the load keeps the menu open and its focus"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => window.__settingsItem === document.getElementById('game-menu-settings') ? '' : 'replaced'",
        )
        .await,
        "",
        "the load keeps the Game settings item as the same element"
    );
    press(&page, "Escape").await;
}

const DIALOG_NAME_STATE: &str = r#"() => {
    const input = document.querySelector('#edit-dialog input[name="display_name"]');
    const title = document.getElementById('edit-dialog-title');
    if (!input) return JSON.stringify(null);
    const focused = document.activeElement === input;
    const all = input.value.length > 0 && input.selectionStart === 0 && input.selectionEnd === input.value.length;
    const none = input.selectionStart === input.selectionEnd;
    return JSON.stringify([title ? title.textContent.trim() : '', input.value,
        focused ? (all ? 'all' : none ? 'none' : 'part') : 'unfocused']);
}"#;

async fn dialog_name_state(page: &playwright_rs::Page) -> Option<(String, String, String)> {
    serde_json::from_str(&eval_string(page, DIALOG_NAME_STATE).await).unwrap()
}

// [docs/specs/browser_games.md] SCENARIO: 27.21
async fn check_rename_game_settings_and_new_game_open_the_dialog_and_focus_returns_to_the_menu_button(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let active = eval_string(
        &page,
        "() => document.querySelector('#game-menu-button .game-name').textContent",
    )
    .await;
    assert_ne!(
        Some(&active),
        stub.games_handle().saved_names().first(),
        "the active Game and the first saved Game have different Display names"
    );

    open_menu(&page).await;
    click(&page, "#game-menu-rename").await;
    assert!(!menu_state(&page).await.open, "the Rename hides the menu");
    wait_for_dialog_form(&page, ".game-settings-form").await;
    let selected = wait_for_condition_async(WAIT, Duration::from_millis(25), || async {
        dialog_name_state(&page).await
            == Some((
                "Game settings".to_string(),
                active.clone(),
                "all".to_string(),
            ))
    })
    .await;
    assert!(
        selected,
        "Rename selects the whole name: {:?}",
        dialog_name_state(&page).await
    );
    cancel_and_expect_focus_on_the_menu_button(&page, "Rename").await;

    open_menu(&page).await;
    click(&page, "#game-menu-settings").await;
    wait_for_dialog_form(&page, ".game-settings-form").await;
    let unselected = wait_for_condition_async(WAIT, Duration::from_millis(25), || async {
        dialog_name_state(&page).await
            == Some((
                "Game settings".to_string(),
                active.clone(),
                "none".to_string(),
            ))
    })
    .await;
    assert!(
        unselected,
        "Game settings selects no text: {:?}",
        dialog_name_state(&page).await
    );
    cancel_and_expect_focus_on_the_menu_button(&page, "Game settings").await;

    open_menu(&page).await;
    click(&page, "#game-menu-new").await;
    wait_for_dialog_form(&page, "#game-settings-world").await;
    assert_eq!(
        eval_string(
            &page,
            "() => document.getElementById('edit-dialog-title').textContent.trim()"
        )
        .await,
        "New Game"
    );
    cancel_and_expect_focus_on_the_menu_button(&page, "New Game").await;
}

// [docs/specs/browser_games.md] SCENARIO: 27.22
async fn check_all_saved_games_opens_the_games_tab(page: playwright_rs::Page, stub: StubServer) {
    open_menu(&page).await;
    click(&page, "#game-menu-all-games").await;
    assert!(!menu_state(&page).await.open, "the item hides the menu");
    wait_until_visible(&page, ".games-panel .games-list", WAIT).await;
    assert_eq!(
        eval_string(
            &page,
            "() => Array.from(document.querySelectorAll('.games-list .game-item .game-name')).map((n) => n.textContent.trim()).join('|')",
        )
        .await,
        stub.games_handle().saved_names().join("|"),
        "the Games panel shows the saved Games"
    );
    assert_eq!(active_tab(&page).await, "games", "the Games tab is active");
}

// [docs/specs/browser_games.md] SCENARIO: 27.27
async fn check_a_switch_from_the_game_menu_shows_the_chosen_game_on_the_game_tab(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_section(&page, "worlds", ".worlds-panel").await;
    open_menu(&page).await;
    let item = eval_string(
        &page,
        "() => document.querySelectorAll('#game-menu .game-menu-switch')[1].id",
    )
    .await;
    let game = item
        .strip_prefix("game-menu-switch-")
        .expect("a Switch item names its Game in its id")
        .to_string();
    click(&page, &format!("#{item}")).await;
    assert!(!menu_state(&page).await.open, "the switch hides the menu");
    let shown = wait_for_condition_async(WAIT, Duration::from_millis(25), || async {
        eval_string(&page, "() => document.documentElement.dataset.game || ''").await == game
    })
    .await;
    assert!(shown, "the page shows the Game {game} of the item");
    assert_eq!(active_tab(&page).await, "game", "the Game tab is active");
}

// [docs/specs/browser_games.md] SCENARIO: 27.26
async fn check_a_refused_switch_or_an_invalid_new_game_from_the_game_menu_keeps_the_open_tab(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    open_section(&page, "worlds", ".worlds-panel").await;
    stub.games_handle().set_switches_refused(true);
    open_menu(&page).await;
    click(&page, "#game-menu-switch-2").await;
    assert_busy_refusal(&page, NOTICE, "the refused switch reports in the notice").await;
    assert_eq!(
        active_tab(&page).await,
        "worlds",
        "a refused switch keeps the tab"
    );

    open_menu(&page).await;
    click(&page, "#game-menu-new").await;
    wait_for_dialog_form(&page, "#game-settings-world").await;
    click(
        &page,
        "#edit-dialog .game-settings-form form button[type=submit]",
    )
    .await;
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
        "worlds",
        "a rejected New Game keeps the tab"
    );
}

#[tokio::test]
async fn run_game_menu_checks() {
    let mut runner = StubRunner::launch().await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_game_menu_opens_from_the_display_name_and_works_with_the_keyboard_and_the_mouse,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_an_open_game_menu_stays_open_through_a_screen_load_and_keeps_its_focus,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_rename_game_settings_and_new_game_open_the_dialog_and_focus_returns_to_the_menu_button,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_all_saved_games_opens_the_games_tab,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_refused_switch_or_an_invalid_new_game_from_the_game_menu_keeps_the_open_tab,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_switch_from_the_game_menu_shows_the_chosen_game_on_the_game_tab,
        )
        .await;
    runner.finish().await;
}
