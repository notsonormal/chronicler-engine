use std::time::Duration;

use chronicler_engine::domain::model::state::generation_status::GenerationFailureKind;

use super::support::{
    eval_string, hold_requests_ending_with, read_command_input,
    release_held_requests_and_wait_for_answers, StubRunner,
};
use super::*;

async fn send_action(page: &playwright_rs::Page, command: &str) {
    fill_command_input(page, command).await;
    page.locator("#submit-btn").await.click(None).await.unwrap();
}

/// The pending row of the story log: its kind and the Action it shows, or `None`.
async fn read_pending_row(page: &playwright_rs::Page) -> Option<(String, String)> {
    let row: serde_json::Value = page
        .evaluate::<(), serde_json::Value>(
            r#"() => {
                const row = document.querySelector('#story-log #pending-row');
                if (!row) return null;
                const text = row.querySelector('.pending-row-text');
                return [row.dataset.kind || '', text ? text.textContent.trim() : ''];
            }"#,
            None,
        )
        .await
        .unwrap();
    serde_json::from_value(row).unwrap()
}

async fn wait_for_pending_row(page: &playwright_rs::Page, shows: &str) -> (String, String) {
    let shown = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(25),
        || async { read_pending_row(page).await.is_some() },
    )
    .await;
    assert!(shown, "{shows}: the story log shows no pending row");
    read_pending_row(page).await.expect("the pending row shows")
}

async fn wait_for_command_input(page: &playwright_rs::Page, wanted: &str, shows: &str) {
    let reached = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(25),
        || async { read_command_input(page).await == wanted },
    )
    .await;
    assert!(
        reached,
        "{shows}: the Action input holds {:?}",
        read_command_input(page).await
    );
}

/// The running Job ends with a failure line, and the story log gains no entry.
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

async fn send_label(page: &playwright_rs::Page) -> String {
    eval_string(
        page,
        "() => document.getElementById('submit-btn').innerText.trim()",
    )
    .await
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.87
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

// [docs/specs/browser_dashboard.md] SCENARIO: 16.88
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

// [docs/specs/browser_dashboard.md] SCENARIO: 16.89
async fn check_the_pending_row_shows_the_action_and_the_saved_messages_replace_it(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    let entries_before = eval_string(
        &page,
        "() => String(document.querySelectorAll('#story-log .log-entry').length)",
    )
    .await;
    send_action(&page, "look at the door").await;

    let (kind, text) = wait_for_pending_row(&page, "the Job of the Action runs").await;
    assert_eq!(kind, "narration");
    assert_eq!(text, "look at the door", "the row shows the Action");
    assert_eq!(
        eval_string(
            &page,
            "() => String(document.querySelector('#story-log').lastElementChild.id)"
        )
        .await,
        "pending-row",
        "the pending row is the last row of the story log"
    );

    stub.story_log_handle()
        .append_narration("The door creaks open.");
    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;

    assert_eq!(
        read_pending_row(&page).await,
        None,
        "the saved text replaces the row"
    );
    let entries_after = eval_string(
        &page,
        "() => String(document.querySelectorAll('#story-log .log-entry').length)",
    )
    .await;
    assert_ne!(entries_after, entries_before, "the saved Message shows");
    assert_eq!(
        read_command_input(&page).await,
        "",
        "a Job that saved its text gives nothing back"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.90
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
                return {
                    inputVisible: visible(input),
                    inputEnabled: !input.disabled,
                    sendVisible: visible(document.getElementById('submit-btn')),
                    stopInAutoplay: !!document.querySelector('#autoplay-controls #stop-btn'),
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
            "sendVisible": true,
            "stopInAutoplay": false,
            "state": "generating",
        }),
        "a single Job keeps the Action input usable, with Stop beside Send"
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
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.94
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
    let held = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(25),
        || async { eval_string(&page, "() => String(window.heldRequestsSeen)").await == "1" },
    )
    .await;
    assert!(held, "the page holds the Stop request");
    // The engine has ended the Job, and the answer of the Stop has not come back yet.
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

// [docs/specs/browser_dashboard.md] SCENARIO: 16.91
async fn check_a_failed_impersonate_gives_its_action_back(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    send_action(&page, "/impersonate").await;
    let (kind, text) = wait_for_pending_row(&page, "the Impersonate Job runs").await;
    assert_eq!(kind, "impersonate");
    assert_eq!(text, "", "an Impersonate Job shows no Action");

    fail_the_job(&page, &stub).await;

    wait_for_command_input(
        &page,
        "/impersonate",
        "the failed Impersonate stored nothing, so its Action goes back into the input",
    )
    .await;
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.92
async fn check_an_empty_send_reads_continue(page: playwright_rs::Page, _stub: StubServer) {
    wait_for_screen_current(&page).await;
    assert_eq!(
        send_label(&page).await,
        "Continue",
        "an empty Action input makes Send narrate on from the story"
    );

    page.locator("#command-input")
        .await
        .fill("look", None)
        .await
        .unwrap();
    assert_eq!(
        send_label(&page).await,
        "Send",
        "text in the input makes Send send it"
    );

    page.locator("#command-input")
        .await
        .fill("", None)
        .await
        .unwrap();
    assert_eq!(
        send_label(&page).await,
        "Continue",
        "an emptied input reads Continue again"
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

// [docs/specs/browser_dashboard.md] SCENARIO: 16.93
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

#[tokio::test]
async fn run_job_lifecycle_checks() {
    let mut runner = StubRunner::launch().await;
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
    runner.finish().await;
}
