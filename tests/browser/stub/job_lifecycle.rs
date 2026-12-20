use std::time::Duration;

use chronicler_engine::domain::model::state::generation_status::GenerationFailureKind;

use super::support::{
    eval_string, hold_requests_ending_with, read_command_input,
    release_held_requests_and_wait_for_answers, wait_for_held_requests, StubRunner,
};
use super::*;

async fn send_action(page: &playwright_rs::Page, command: &str) {
    fill_command_input(page, command).await;
    page.locator("#submit-btn").await.click(None).await.unwrap();
}

async fn read_pending_row(page: &playwright_rs::Page) -> Option<String> {
    let row: serde_json::Value = page
        .evaluate::<(), serde_json::Value>(
            r#"() => {
                const input = document.querySelector('#story-log .log-entry.input[data-pending="input"] .text');
                return input ? input.textContent.trim() : null;
            }"#,
            None,
        )
        .await
        .unwrap();
    serde_json::from_value(row).unwrap()
}

async fn wait_for_pending_row(page: &playwright_rs::Page, shows: &str) -> String {
    let shown = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        read_pending_row(page).await.is_some()
    })
    .await;
    assert!(shown, "{shows}: the story log shows no pending row");
    read_pending_row(page).await.expect("the pending row shows")
}

async fn wait_for_command_input(page: &playwright_rs::Page, wanted: &str, shows: &str) {
    let reached = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        read_command_input(page).await == wanted
    })
    .await;
    assert!(
        reached,
        "{shows}: the Action input holds {:?}",
        read_command_input(page).await
    );
}

async fn fail_the_job(page: &playwright_rs::Page, stub: &StubServer) {
    stub.status_handle().set(StubStatus::Error(
        GenerationFailureKind::Other,
        "narration failed".to_string(),
    ));
    load_screen_now(page).await;
    assert!(
        status_display_text(page).await.contains("failed")
            || eval_string(
                page,
                "() => String(!!document.querySelector('#status-display [data-status=\"failed\"]'))"
            )
            .await
                == "true",
        "the status display shows the failure line"
    );
}

async fn read_send_controls_state(page: &playwright_rs::Page) -> (String, String, bool, bool) {
    page.evaluate::<(), (String, String, bool, bool)>(
        r#"(() => {
            const btn = document.getElementById('submit-btn');
            const sendIcon = btn && btn.querySelector('.send-icon-send');
            const contIcon = btn && btn.querySelector('.send-icon-continue');
            return [
                btn ? (btn.getAttribute('title') || '') : '',
                btn ? (btn.getAttribute('aria-label') || '') : '',
                !!sendIcon && getComputedStyle(sendIcon).display !== 'none',
                !!contIcon && getComputedStyle(contIcon).display !== 'none',
            ];
        })()"#,
        None,
    )
    .await
    .unwrap()
}

// [docs/specs/browser_dashboard.md] SCENARIO: 54
async fn check_a_failed_job_gives_the_action_back(page: playwright_rs::Page, stub: StubServer) {
    wait_for_screen_current(&page).await;
    send_action(&page, "look at the door").await;
    wait_for_pending_row(&page, "the Job of the Action runs").await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;

    fail_the_job(&page, &stub).await;

    wait_for_command_input(
        &page,
        "look at the door",
        "the failed Job stored nothing, so the Action goes back into the input",
    )
    .await;
    assert_eq!(
        read_pending_row(&page).await,
        None,
        "the pending row is gone"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 55
async fn check_text_typed_during_the_job_stays_after_the_job_fails(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    send_action(&page, "look at the door").await;
    wait_for_pending_row(&page, "the Job of the Action runs").await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;
    page.locator("#command-input")
        .await
        .fill("open the door", None)
        .await
        .unwrap();

    fail_the_job(&page, &stub).await;
    // The give-back runs at the load that shows the failure, so one more load shows that
    // it did not write.
    load_screen_now(&page).await;

    assert_eq!(
        read_command_input(&page).await,
        "open the door",
        "the new text that the player typed during the Job stays"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 70
async fn check_a_failed_job_whose_failure_line_cannot_be_saved_still_gives_the_action_back(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    send_action(&page, "look at the door").await;
    wait_for_pending_row(&page, "the Job of the Action runs").await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;

    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;

    wait_for_status_ready(&page).await;
    assert_eq!(
        eval_string(
            &page,
            "() => String(!!document.querySelector('#status-display [data-status=\"failed\"]'))"
        )
        .await,
        "false",
        "the status display carries no failure line"
    );
    wait_for_command_input(
        &page,
        "look at the door",
        "the Job ended without a new entry, so the Action goes back into the input",
    )
    .await;
}

// [docs/specs/browser_dashboard.md] SCENARIO: 71
async fn check_the_action_that_was_sent_is_lost_when_the_action_input_holds_new_text(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    send_action(&page, "look at the door").await;
    wait_for_pending_row(&page, "the Job of the Action runs").await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;
    page.locator("#command-input")
        .await
        .fill("open the door", None)
        .await
        .unwrap();

    fail_the_job(&page, &stub).await;
    load_screen_now(&page).await;
    assert_eq!(
        read_command_input(&page).await,
        "open the door",
        "after a failed Job the new text stays and the sent Action is not given back"
    );

    // The input holds the new text, so the player sends it, and the Stop of its Job comes next.
    send_action(&page, "open the door").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;
    page.locator("#command-input")
        .await
        .fill("close the door", None)
        .await
        .unwrap();

    page.locator("#stop-btn").await.click(None).await.unwrap();
    wait_for_status_ready(&page).await;
    load_screen_now(&page).await;
    assert_eq!(
        read_command_input(&page).await,
        "close the door",
        "after a Stop the new text stays and the sent Action is not given back"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 72
async fn check_a_failed_or_stopped_options_or_guide_action_is_given_back(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;

    send_action(&page, "/guide the guard turns away").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;
    page.locator("#stop-btn").await.click(None).await.unwrap();
    wait_for_status_ready(&page).await;
    wait_for_command_input(
        &page,
        "/guide the guard turns away",
        "the stopped /guide goes back into the input",
    )
    .await;
    clear_command_input(&page).await;

    send_action(&page, "/options").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;
    fail_the_job(&page, &stub).await;
    wait_for_command_input(
        &page,
        "/options",
        "the /options that failed before it stored anything goes back into the input",
    )
    .await;
    clear_command_input(&page).await;

    send_action(&page, "/options").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;
    stub.options_handle().set_failure(true);
    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;
    wait_for_status_ready(&page).await;
    assert_eq!(
        eval_string(
            &page,
            "() => String(!!document.querySelector('#options-dock .options-notice'))"
        )
        .await,
        "true",
        "the dock shows the Options failure"
    );
    wait_for_command_input(
        &page,
        "/options",
        "the /options whose Options call failed goes back into the input",
    )
    .await;
    clear_command_input(&page).await;

    // A /options that works stores no entry either: its set is its effect, and nothing goes back.
    stub.options_handle().set_failure(false);
    send_action(&page, "/options").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;
    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;
    wait_for_status_ready(&page).await;
    load_screen_now(&page).await;
    assert_eq!(
        read_command_input(&page).await,
        "",
        "a /options that works gives nothing back"
    );
}

async fn clear_command_input(page: &playwright_rs::Page) {
    page.locator("#command-input")
        .await
        .fill("", None)
        .await
        .unwrap();
}

// [docs/specs/browser_dashboard.md] SCENARIO: 56
async fn check_the_pending_row_shows_the_action_and_the_saved_messages_replace_it(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    let entries_before = eval_string(
        &page,
        "() => String(document.querySelectorAll('#story-log .log-entry[data-id]').length)",
    )
    .await;
    send_action(&page, "look at the door").await;

    let text = wait_for_pending_row(&page, "the Job of the Action runs").await;
    assert_eq!(
        text, "look at the door",
        "the pending Input row shows the Action"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => String(document.querySelector('#story-log').lastElementChild.dataset.pending || '')"
        )
        .await,
        "input",
        "the pending Input row is the last row of the story log"
    );

    stub.story_log_handle()
        .append_narration("The door creaks open.");
    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;

    assert_eq!(
        read_pending_row(&page).await,
        None,
        "the saved text replaces the pending rows"
    );
    let entries_after = eval_string(
        &page,
        "() => String(document.querySelectorAll('#story-log .log-entry[data-id]').length)",
    )
    .await;
    assert_ne!(entries_after, entries_before, "the saved Message shows");
    assert_eq!(
        read_command_input(&page).await,
        "",
        "a Job that saved its text gives nothing back"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 57
async fn check_a_single_job_stop_leaves_ready_and_gives_the_action_back(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    send_action(&page, "look at the door").await;
    wait_for_pending_row(&page, "the Job of the Action runs").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;

    let during: serde_json::Value = page
        .evaluate::<(), serde_json::Value>(
            r#"() => {
                const visible = (el) => !!el && el.checkVisibility();
                const input = document.getElementById('command-input');
                const more = document.getElementById('more-actions-btn');
                return {
                    inputVisible: visible(input),
                    inputEnabled: !input.disabled,
                    submitPresent: !!document.getElementById('submit-btn'),
                    stopInSend: visible(document.querySelector('#send-control #stop-btn')),
                    stopInAutoplay: !!document.querySelector('#autoplay-controls #stop-btn'),
                    moreDisabled: !!more && more.disabled,
                    state: document.getElementById('action-area').dataset.state,
                };
            }"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        during,
        serde_json::json!({
            "inputVisible": true,
            "inputEnabled": true,
            "submitPresent": false,
            "stopInSend": true,
            "stopInAutoplay": false,
            "moreDisabled": true,
            "state": "generating",
        }),
        "a single Job keeps the Action input usable, replaces Send with Stop, and disables More actions"
    );

    page.locator("#stop-btn").await.click(None).await.unwrap();

    wait_for_status_ready(&page).await;
    wait_for_command_input(
        &page,
        "look at the door",
        "the stopped Job stored nothing, so the Action goes back into the input",
    )
    .await;
    assert_eq!(
        read_pending_row(&page).await,
        None,
        "the stop drops the pending row"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => String(!!document.querySelector('#status-display [data-status=\"failed\"]'))"
        )
        .await,
        "false",
        "a stop leaves no failure line"
    );
    assert_eq!(
        eval_string(&page, "() => String(!!document.getElementById('stop-btn'))").await,
        "false",
        "Stop leaves with the Job"
    );
    assert_eq!(
        eval_string(
            &page,
            "() => String(!!document.getElementById('submit-btn') && !document.getElementById('more-actions-btn').disabled)"
        )
        .await,
        "true",
        "Send and More actions return enabled once the Job stops"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 61
async fn check_a_screen_load_before_the_stop_answers_keeps_the_action(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    send_action(&page, "look at the door").await;
    wait_for_pending_row(&page, "the Job of the Action runs").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;
    hold_requests_ending_with(&page, "/status/reset-busy").await;

    page.locator("#stop-btn").await.click(None).await.unwrap();
    let held = wait_for_held_requests(&page, 1).await;
    assert!(held, "the page holds the Stop request");
    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;
    wait_for_status_ready(&page).await;
    assert_eq!(
        read_pending_row(&page).await,
        None,
        "the screen load shows the Game idle"
    );

    release_held_requests_and_wait_for_answers(&page).await;
    wait_for_command_input(
        &page,
        "look at the door",
        "the Stop answered after the screen showed the Game idle, so the Action goes back",
    )
    .await;
}

// [docs/specs/browser_dashboard.md] SCENARIO: 58
async fn check_a_failed_impersonate_gives_its_action_back(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    send_action(&page, "/impersonate").await;
    wait_until_visible(&page, "#send-control #stop-btn", Duration::from_secs(5)).await;
    assert_eq!(
        read_pending_row(&page).await,
        None,
        "an Impersonate Job has no typed Action and renders no pending row"
    );

    fail_the_job(&page, &stub).await;

    wait_for_command_input(
        &page,
        "/impersonate",
        "the failed Impersonate stored nothing, so its Action goes back into the input",
    )
    .await;
}

// [docs/specs/browser_dashboard.md] SCENARIO: 59
async fn check_an_empty_send_reads_continue(page: playwright_rs::Page, _stub: StubServer) {
    wait_for_screen_current(&page).await;
    let (title, aria, send_icon, cont_icon) = read_send_controls_state(&page).await;
    assert_eq!(
        title,
        "Continue — the narrator writes what happens next (Enter)"
    );
    assert_eq!(aria, title);
    assert!(
        !send_icon && cont_icon,
        "an empty Action input shows the Continue icon"
    );

    page.locator("#command-input")
        .await
        .fill("look", None)
        .await
        .unwrap();
    let (title, aria, send_icon, cont_icon) = read_send_controls_state(&page).await;
    assert_eq!(title, "Send your action (Enter)");
    assert_eq!(aria, title);
    assert!(
        send_icon && !cont_icon,
        "text in the input switches to the Send icon"
    );

    page.locator("#command-input")
        .await
        .fill("", None)
        .await
        .unwrap();
    let (title, aria, send_icon, cont_icon) = read_send_controls_state(&page).await;
    assert_eq!(
        title,
        "Continue — the narrator writes what happens next (Enter)"
    );
    assert_eq!(aria, title);
    assert!(
        !send_icon && cont_icon,
        "an emptied input returns to the Continue icon"
    );
}

async fn switch_to_game(page: &playwright_rs::Page, game: u64) {
    page.evaluate::<String, ()>(
        "(url) => fetch(url, { method: 'POST' }).then(() => {})",
        Some(&format!("/games/{game}/switch")),
    )
    .await
    .expect("the stub switches the Game");
    load_screen_now(page).await;
}

// [docs/specs/browser_dashboard.md] SCENARIO: 60
async fn check_a_switch_to_another_game_keeps_the_action_of_its_game(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    switch_to_game(&page, 1).await;
    send_action(&page, "look at the door").await;
    wait_for_pending_row(&page, "the Job of the Action runs").await;
    wait_for_command_input(&page, "", "the send cleared the Action input").await;

    stub.status_handle().set(StubStatus::Error(
        GenerationFailureKind::Other,
        "narration failed".to_string(),
    ));
    switch_to_game(&page, 2).await;
    load_screen_now(&page).await;
    assert_eq!(
        read_command_input(&page).await,
        "",
        "the screen of Game 2 shows a failure line, but the Action belongs to Game 1"
    );

    switch_to_game(&page, 1).await;
    wait_for_command_input(
        &page,
        "look at the door",
        "the failed Job of Game 1 stored nothing, so its Action goes back on its screen",
    )
    .await;
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_failed_job_gives_the_action_back,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_text_typed_during_the_job_stays_after_the_job_fails,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_failed_job_whose_failure_line_cannot_be_saved_still_gives_the_action_back,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_action_that_was_sent_is_lost_when_the_action_input_holds_new_text,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_failed_or_stopped_options_or_guide_action_is_given_back,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_pending_row_shows_the_action_and_the_saved_messages_replace_it,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_single_job_stop_leaves_ready_and_gives_the_action_back,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_screen_load_before_the_stop_answers_keeps_the_action,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_failed_impersonate_gives_its_action_back,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_an_empty_send_reads_continue,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_switch_to_another_game_keeps_the_action_of_its_game,
        )
        .await;
}
