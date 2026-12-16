use std::time::Duration;

use chronicler_engine::domain::model::state::generation_status::Step;

use super::support::{
    assert_busy_refusal, eval_string, hold_requests_ending_with,
    release_held_requests_and_wait_for_answers, start_current, StubRunner, NOTICE,
};
use super::*;

async fn show_status(page: &playwright_rs::Page, stub: &StubServer, status: StubStatus) {
    stub.status_handle().set(status);
    load_screen_now(page).await;
}

const HELD_REASON: &str = "A generation or an Autoplay run holds this Game. Stop it to save.";

async fn rows_carrying_the_run_marker(page: &playwright_rs::Page) -> Vec<String> {
    page.evaluate::<(), Vec<String>>(
        r#"() => Array.from(document.querySelectorAll('[data-part="games"] [data-run-held]'))
              .map((row) => row.id)"#,
        None,
    )
    .await
    .unwrap()
}

const TYPE_A_NAME: &str = r#"() => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    if (!form) return 'the dialog shows no Game settings form';
    form.elements.display_name.value = 'A typed name';
    window.__settingsForm = form;
    return '';
}"#;

const THE_TYPED_NAME_IS_KEPT: &str = r#"() => {
    const form = document.querySelector('#edit-dialog .game-settings-form form');
    if (!document.getElementById('edit-dialog').open) return 'the dialog closed';
    if (form !== window.__settingsForm) return 'the Game settings form is a new element';
    if (form.elements.display_name.value !== 'A typed name') return 'the typed name changed';
    return '';
}"#;

async fn is_visible(page: &playwright_rs::Page, selector: &str) -> bool {
    page.locator(selector).await.is_visible().await.unwrap()
}

async fn is_enabled(page: &playwright_rs::Page, selector: &str) -> bool {
    page.locator(selector).await.is_enabled().await.unwrap()
}

const BAR_CONTROLS_WITHOUT_MENU: [&str; 3] = ["#more-actions-btn", "#command-input", "#submit-btn"];
const HIDDEN_DURING_AUTOPLAY: [&str; 4] = [
    "#more-actions-btn",
    "#command-input",
    "#submit-btn",
    "#autoplay-btn",
];

// [docs/specs/browser_autoplay.md] SCENARIO: 42.2
async fn check_status_shows_the_run_progress_and_the_action_area_offers_only_stop(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    show_status(
        &page,
        &stub,
        StubStatus::Autoplay {
            done: 1,
            budget: 10,
            step: Some(Step::Narrating),
        },
    )
    .await;
    assert_eq!(
        status_display_text(&page).await,
        "Autoplay: cycle 2/10 Generating narration…"
    );
    assert!(
        is_visible(&page, "#autoplay-controls #stop-btn").await,
        "Stop shows during a run"
    );
    for selector in HIDDEN_DURING_AUTOPLAY {
        assert!(
            !is_visible(&page, selector).await,
            "{selector} is out of sight while a run holds the Game"
        );
    }

    show_status(
        &page,
        &stub,
        StubStatus::Autoplay {
            done: 1,
            budget: 10,
            step: None,
        },
    )
    .await;
    assert_eq!(status_display_text(&page).await, "Autoplay: cycle 2/10");
    assert!(
        is_visible(&page, "#autoplay-controls #stop-btn").await,
        "Stop shows between two Jobs of the run"
    );

    show_status(&page, &stub, StubStatus::Idle).await;
    assert_eq!(status_display_text(&page).await, "Ready");
    assert!(
        !is_visible(&page, "#stop-btn").await,
        "Stop is gone once the run ends"
    );
    for selector in BAR_CONTROLS_WITHOUT_MENU {
        assert!(
            is_visible(&page, selector).await && is_enabled(&page, selector).await,
            "{selector} is usable again once the run ends"
        );
    }
    super::support::open_autoplay_menu(&page).await;
    assert!(
        is_visible(&page, "#autoplay-btn").await && is_enabled(&page, "#autoplay-btn").await,
        "#autoplay-btn is usable inside the menu once the run ends"
    );
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.5
async fn check_a_save_refused_for_a_held_game_keeps_the_editor_open(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.save_handle().set_story_writes_refused_as_busy(true);
    page.locator(".log-entry.narration .edit-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#edit-textarea", Duration::from_millis(500)).await;
    page.locator("#edit-textarea")
        .await
        .fill("Text typed before the run started", None)
        .await
        .unwrap();
    page.locator("[data-editing] .save-btn")
        .await
        .click(None)
        .await
        .unwrap();

    assert_busy_refusal(&page, NOTICE, "the refused save reports in the notice").await;
    let textarea = page.locator("#edit-textarea").await;
    assert_eq!(
        textarea.input_value(None).await.unwrap(),
        "Text typed before the run started",
        "the editor keeps the player's text"
    );
    let editing: bool = page
        .evaluate::<(), bool>(
            "(() => !!document.querySelector('#story-log .log-entry[data-editing]'))()",
            None,
        )
        .await
        .unwrap();
    assert!(editing, "the entry stays in edit while the editor is open");
    let locked: bool = page
        .evaluate::<(), bool>(
            "(() => document.getElementById('story-log').hasAttribute('data-editing-entry'))()",
            None,
        )
        .await
        .unwrap();
    assert!(locked, "the lock stays while the editor is open");
    assert!(
        !read_error_disclosure(&page, "[data-editing] .edit-actions > [data-error-slot]")
            .await
            .0,
        "a refusal shows in the notice, not in the slot of the entry"
    );
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.12
async fn check_a_swipe_switch_refused_for_a_held_game_shows_the_busy_message(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.swipe_handle().set_two_swipes();
    load_screen_now(&page).await;
    let counter = "#story-log .swipe-counter";
    wait_until_visible(&page, counter, Duration::from_millis(2000)).await;
    assert_eq!(
        page.locator(counter)
            .await
            .text_content()
            .await
            .unwrap()
            .unwrap_or_default()
            .trim(),
        "2 / 2",
        "the two-swipe log starts on its second Swipe"
    );
    stub.save_handle().set_story_writes_refused_as_busy(true);

    page.locator("#story-log .swipe-btn[aria-label=\"Previous swipe\"]")
        .await
        .click(None)
        .await
        .unwrap();

    assert_busy_refusal(&page, NOTICE, "the refused write reports in the notice").await;
    assert_eq!(
        page.locator(counter)
            .await
            .text_content()
            .await
            .unwrap()
            .unwrap_or_default()
            .trim(),
        "2 / 2",
        "the refused switch leaves the story log on its Swipe"
    );
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.13
async fn check_a_delete_refused_for_a_held_game_shows_the_busy_message(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();
    stub.save_handle().set_story_writes_refused_as_busy(true);
    let entries_before = count_log_entries(&page).await;
    assert!(
        entries_before > 1,
        "the fixture must show an entry that carries a delete control"
    );

    page.locator("#story-log .log-entry:last-child .delete-btn")
        .await
        .click(None)
        .await
        .unwrap();

    assert_busy_refusal(&page, NOTICE, "the refused write reports in the notice").await;
    assert_eq!(
        count_log_entries(&page).await,
        entries_before,
        "the refused delete leaves the log as it was"
    );
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.6
async fn check_a_start_refused_for_a_busy_game_reports_in_the_notice(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    super::support::open_autoplay_menu(&page).await;
    page.locator("#autoplay-btn")
        .await
        .click(None)
        .await
        .unwrap();

    assert_busy_refusal(&page, NOTICE, "the refused start reports in the notice").await;
    for selector in ["#command-input", "#autoplay-btn"] {
        assert!(
            is_enabled(&page, selector).await,
            "{selector} stays enabled after a refused start"
        );
    }
    assert_eq!(
        own_state_text(&page).await,
        "",
        "a refusal leaves no pending state"
    );
}

async fn own_state_text(page: &playwright_rs::Page) -> String {
    page.evaluate::<(), String>(
        "(() => document.getElementById('action-status').textContent.trim())()",
        None,
    )
    .await
    .unwrap()
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.7
async fn check_a_retry_refused_for_a_busy_game_reports_in_the_notice(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.save_handle().set_story_writes_refused_as_busy(true);
    page.locator(".swipe-btn[title='Retry']")
        .await
        .click(None)
        .await
        .unwrap();

    assert_busy_refusal(&page, NOTICE, "the refused write reports in the notice").await;
    assert_eq!(
        own_state_text(&page).await,
        "",
        "a refusal leaves no pending state"
    );
    for selector in ["#command-input", "#submit-btn"] {
        assert!(
            is_enabled(&page, selector).await,
            "{selector} stays enabled after a refused retry"
        );
    }
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.8
async fn check_an_open_game_settings_dialog_enables_save_when_the_run_ends(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    start_current(&page).await;
    stub.games_handle().set_run_held(Some(1));
    open_games_tab(&page).await;
    assert_eq!(
        rows_carrying_the_run_marker(&page).await,
        vec!["game-row-1".to_string()],
        "the Games panel marks the Game that the run holds"
    );
    click_and_settle(&page, "#game-settings-open-1", "#edit-dialog-body").await;
    assert_eq!(
        game_settings_save_state(&page).await,
        (true, HELD_REASON.to_string()),
        "a Game that a run holds opens its dialog with Save disabled and the reason"
    );
    assert_eq!(eval_string(&page, TYPE_A_NAME).await, "");

    stub.games_handle().set_run_held(None);
    load_screen_now(&page).await;

    assert_eq!(
        rows_carrying_the_run_marker(&page).await,
        Vec::<String>::new(),
        "the load that ends the run drops the marker"
    );
    assert_eq!(
        game_settings_save_state(&page).await,
        (false, String::new()),
        "the load that drops the marker enables Save and hides the reason"
    );
    assert_eq!(eval_string(&page, THE_TYPED_NAME_IS_KEPT).await, "");
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.9
async fn check_an_open_game_settings_dialog_disables_save_when_a_run_starts(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    start_current(&page).await;
    open_games_tab(&page).await;
    assert_eq!(
        rows_carrying_the_run_marker(&page).await,
        Vec::<String>::new(),
        "no run holds a Game, so no item carries the marker"
    );
    click_and_settle(&page, "#game-settings-open-1", "#edit-dialog-body").await;
    assert_eq!(
        game_settings_save_state(&page).await,
        (false, String::new()),
        "a Game that no run holds opens its dialog with Save enabled and no reason"
    );
    assert_eq!(eval_string(&page, TYPE_A_NAME).await, "");

    stub.games_handle().set_run_held(Some(1));
    load_screen_now(&page).await;

    assert_eq!(
        rows_carrying_the_run_marker(&page).await,
        vec!["game-row-1".to_string()],
        "the load that starts a run marks the Game that it holds"
    );
    assert_eq!(
        game_settings_save_state(&page).await,
        (true, HELD_REASON.to_string()),
        "the load that adds the marker disables Save and shows the reason"
    );
    assert_eq!(eval_string(&page, THE_TYPED_NAME_IS_KEPT).await, "");

    stub.games_handle().set_run_held(Some(2));
    load_screen_now(&page).await;

    assert_eq!(
        rows_carrying_the_run_marker(&page).await,
        vec!["game-row-2".to_string()],
        "the run holds another saved Game, so the marker leaves the item of the dialog's Game"
    );
    assert_eq!(
        game_settings_save_state(&page).await,
        (false, String::new()),
        "a run that holds another Game leaves the Save of the open dialog enabled"
    );
    assert_eq!(eval_string(&page, THE_TYPED_NAME_IS_KEPT).await, "");
}

async fn action_area_state(page: &playwright_rs::Page) -> String {
    eval_string(
        page,
        "() => document.getElementById('action-area').dataset.state || ''",
    )
    .await
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.11
async fn check_autoplay_takes_clicks_while_checking(page: playwright_rs::Page, _stub: StubServer) {
    wait_for_screen_current(&page).await;
    hold_requests_ending_with(&page, "/action/check").await;

    fill_command_input(&page, "look around").await;
    page.locator("#submit-btn").await.click(None).await.unwrap();
    let checking = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(25),
        || async { action_area_state(&page).await == "checking" },
    )
    .await;
    assert!(checking, "the action area enters Checking");
    super::support::open_autoplay_menu(&page).await;
    assert!(
        is_enabled(&page, "#autoplay-btn").await,
        "#autoplay-btn stays enabled while Checking"
    );
    let autoplay_clickable = page
        .evaluate::<(), bool>(
            "() => getComputedStyle(document.getElementById('autoplay-btn')).pointerEvents !== 'none'",
            None,
        )
        .await
        .unwrap();
    assert!(
        autoplay_clickable,
        "#autoplay-btn takes clicks while the action area is Checking"
    );
    page.locator("#autoplay-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(
        &page,
        "#autoplay-controls #stop-btn",
        Duration::from_secs(5),
    )
    .await;
    release_held_requests_and_wait_for_answers(&page).await;
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.14
async fn check_autoplay_takes_clicks_while_preview(page: playwright_rs::Page, _stub: StubServer) {
    wait_for_screen_current(&page).await;

    fill_command_input(&page, "look at the casle").await;
    page.locator("#submit-btn").await.click(None).await.unwrap();
    wait_until_visible(&page, ".text-check-preview", Duration::from_secs(5)).await;
    assert_eq!(
        action_area_state(&page).await,
        "preview",
        "the action area is in Preview"
    );

    super::support::open_autoplay_menu(&page).await;
    page.locator("#autoplay-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(
        &page,
        "#autoplay-controls #stop-btn",
        Duration::from_secs(5),
    )
    .await;
    assert_eq!(
        action_area_state(&page).await,
        "autoplay",
        "Autoplay starts while Preview was open"
    );
    assert!(
        is_visible(&page, ".text-check-preview").await,
        "the preview stays in the page when Autoplay starts"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_status_shows_the_run_progress_and_the_action_area_offers_only_stop,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_save_refused_for_a_held_game_keeps_the_editor_open,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_swipe_switch_refused_for_a_held_game_shows_the_busy_message,
        )
        .await;
    runner
        .run_accepting_delete_confirmation(
            StubActionOutcome::Pending,
            check_a_delete_refused_for_a_held_game_shows_the_busy_message,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Refused,
            check_a_start_refused_for_a_busy_game_reports_in_the_notice,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_retry_refused_for_a_busy_game_reports_in_the_notice,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_an_open_game_settings_dialog_enables_save_when_the_run_ends,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_an_open_game_settings_dialog_disables_save_when_a_run_starts,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_autoplay_takes_clicks_while_checking,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_autoplay_takes_clicks_while_preview,
        )
        .await;
}
