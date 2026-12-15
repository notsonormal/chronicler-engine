use std::time::Duration;

use chrono::DateTime;
use chronicler_engine::application::games::view_query::RoleHealth;
use chronicler_engine::domain::model::agent::Role;

use super::support::{
    dialog_is_open, eval_string, hold_requests_ending_with, open_settings,
    release_held_requests_and_wait_for_answers, wait_for_count, wait_until_dialog_closed,
    wait_until_focused, StubRunner,
};
use super::*;

// [docs/specs/browser_settings.md] SCENARIO: 40.1
async fn check_settings_sub_tabs_keep_their_place_across_a_top_level_tab_change(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_settings(&page).await;

    page.locator("#subtab-text-check")
        .await
        .click(None)
        .await
        .unwrap();

    let after_switch: (String, bool, bool) = page
        .evaluate::<(), (String, bool, bool)>(
            r#"(() => {
                    const tab = document.getElementById('subtab-text-check');
                    const textPanel = document.getElementById('settings-text-check');
                    const connectionsPanel = document.getElementById('settings-connections');
                    return [
                        tab.getAttribute('aria-selected'),
                        !textPanel.hidden,
                        !connectionsPanel.hidden,
                    ];
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        after_switch.0, "true",
        "the sub-tab must report itself selected"
    );
    assert!(after_switch.1, "the Text Check panel must be visible");
    assert!(
        !after_switch.2,
        "the Connections panel must not be the visible one"
    );

    page.locator(r#"[data-tab="game"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    open_settings(&page).await;

    let kept: bool = page
        .evaluate::<(), bool>(
            r#"(() => {
                    const tab = document.getElementById('subtab-text-check');
                    return tab.getAttribute('aria-selected') === 'true'
                        && !document.getElementById('settings-text-check').hidden
                        && document.getElementById('settings-connections').hidden;
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        kept,
        "the selected sub-tab must survive a top-level tab change"
    );
}

// [docs/specs/browser_settings.md] SCENARIO: 40.2
async fn check_add_and_edit_open_the_connection_form_in_the_dialog(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let stub = stub.changes_handle();
    open_settings(&page).await;

    click_and_settle(&page, ".connection-add button", "#edit-dialog-body").await;
    wait_until_visible(
        &page,
        "#edit-dialog .connection-form",
        Duration::from_secs(5),
    )
    .await;
    let heading = page
        .locator("#edit-dialog h2")
        .await
        .inner_text()
        .await
        .unwrap_or_default();
    assert_eq!(heading, "Add Connection");

    page.locator("#edit-dialog [data-close-dialog]")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_hidden(&page, "#edit-dialog", Duration::from_secs(5)).await;
    assert!(
        wait_for_count(&page, "#edit-dialog-body > *", 0).await,
        "closing the dialog empties its body"
    );
    assert_eq!(
        stub.loads("/fragment/connections/new"),
        1,
        "Cancel sent no request: the only request was the one that opened the dialog"
    );

    let edit_selector = r#".connection-row:has(.connection-name:text-is("openrouter-gpt-4o-mini")) button:has-text('Edit')"#;
    click_and_settle(&page, edit_selector, "#edit-dialog-body").await;
    wait_until_visible(
        &page,
        "#edit-dialog .connection-form",
        Duration::from_secs(5),
    )
    .await;
    let heading = page
        .locator("#edit-dialog h2")
        .await
        .inner_text()
        .await
        .unwrap_or_default();
    assert!(
        heading.contains("openrouter-gpt-4o-mini"),
        "the Edit form must name the connection, got {heading:?}"
    );

    page.locator("#edit-dialog [data-close-dialog]")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_hidden(&page, "#edit-dialog", Duration::from_secs(5)).await;
}

// [docs/specs/browser_settings.md] SCENARIO: 40.3
async fn check_opening_and_closing_the_connection_dialog_keeps_keyboard_focus_where_the_player_works(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_settings(&page).await;

    let edit = r#"#connection-openrouter-gpt-4o-mini button[hx-get$="/edit"]"#;
    page.locator(edit).await.focus().await.unwrap();
    click_and_settle(&page, edit, "#edit-dialog-body").await;
    wait_until_visible(
        &page,
        "#edit-dialog .connection-form",
        Duration::from_secs(5),
    )
    .await;
    assert!(
        wait_until_focused(&page, "#conn_name", Duration::from_secs(2)).await,
        "opening the connection form must land focus in its first field"
    );

    page.locator("#edit-dialog [data-close-dialog]")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_hidden(&page, "#edit-dialog", Duration::from_secs(5)).await;
    assert!(
        wait_until_focused(&page, edit, Duration::from_secs(2)).await,
        "Cancel must land focus on the control that opened the dialog, not on the page body"
    );

    page.locator("#role-select-quantifier")
        .await
        .focus()
        .await
        .unwrap();
    page.locator("#role-select-quantifier")
        .await
        .select_option("openrouter-euryale", None)
        .await
        .unwrap();
    assert!(
        wait_until_focused(&page, "#role-select-quantifier", Duration::from_secs(2)).await,
        "changing a role must keep focus on that role's select"
    );
}

// [docs/specs/browser_settings.md] SCENARIO: 40.5
async fn check_the_test_result_of_a_saved_connection_opens_in_the_dialog_and_survives_a_load(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let changes = stub.changes_handle();
    open_settings(&page).await;

    let test_button = r#"#connection-openrouter-gpt-4o-mini button[hx-post$="/test"]"#;
    page.locator(test_button).await.focus().await.unwrap();
    click_and_settle(&page, test_button, "#edit-dialog-body").await;
    assert!(dialog_is_open(&page).await, "the row Test opens the dialog");
    let result = page
        .locator("#edit-dialog .connection-test-result.success")
        .await
        .inner_text()
        .await
        .unwrap_or_default();
    assert!(
        result.contains("OK"),
        "the dialog shows the result of the test, got {result:?}"
    );

    let loads_before = changes.loads("settings");
    changes.bump();
    let loaded = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        changes.loads("settings") > loads_before
    })
    .await;
    assert!(loaded, "the Settings panel loads after its number moved");
    assert!(
        dialog_is_open(&page).await
            && page
                .locator("#edit-dialog .connection-test-result.success")
                .await
                .count()
                .await
                .unwrap_or(0)
                == 1,
        "a Settings load must leave the result in the dialog"
    );

    page.keyboard().press("Escape", None).await.unwrap();
    wait_until_dialog_closed(&page, "Escape closes the result").await;
    assert!(
        wait_until_focused(&page, test_button, Duration::from_secs(2)).await,
        "closing the result returns focus to the Test control"
    );
}

// [docs/specs/browser_settings.md] SCENARIO: 40.4
async fn check_a_saved_text_check_change_shows_the_saved_line(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_settings(&page).await;
    page.locator("#subtab-text-check")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#check_mode", Duration::from_secs(5)).await;

    let shown_before = saved_flag_content(&page, "text-check-status").await;
    assert_eq!(
        shown_before, "none",
        "the status line must show no text before a save"
    );

    select_option_and_await_saved(&page, "#check_mode", "spell", "text-check-status").await;
}

async fn saved_flag_content(page: &playwright_rs::Page, flag_id: &str) -> String {
    let script =
        format!("() => getComputedStyle(document.getElementById('{flag_id}'), '::before').content");
    eval_string(page, &script).await
}

// [docs/specs/browser_settings.md] SCENARIO: 40.6
async fn check_the_saved_line_clears_when_the_next_save_starts(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_settings(&page).await;

    let passes = [
        (
            "#subtab-text-check",
            "#check_mode",
            "spell",
            "grammar",
            "/settings/text-check",
            "text-check-status",
        ),
        (
            "#subtab-connections",
            "#role-select-quantifier",
            "openrouter-euryale",
            "openrouter-gpt-4o-mini",
            "/connections/set-quantifier",
            "role-saved-quantifier",
        ),
    ];
    for (subtab, selector, first_value, next_value, route, flag_id) in passes {
        page.locator(subtab).await.click(None).await.unwrap();
        wait_until_visible(&page, selector, Duration::from_secs(5)).await;

        select_option_and_await_saved(&page, selector, first_value, flag_id).await;
        assert_eq!(saved_flag_content(&page, flag_id).await, "\"Saved\"");

        hold_requests_ending_with(&page, route).await;
        page.locator(selector)
            .await
            .select_option(next_value, None)
            .await
            .unwrap();
        let held = wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async { eval_string(&page, "() => String(window.heldRequestsSeen)").await == "1" },
        )
        .await;
        assert!(held, "the next save on {selector} is held in flight");
        assert_eq!(
            saved_flag_content(&page, flag_id).await,
            "none",
            "the Saved line of {flag_id} clears as soon as the next save starts"
        );

        release_held_requests_and_wait_for_answers(&page).await;
        let resaved = wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async { saved_flag_content(&page, flag_id).await == "\"Saved\"" },
        )
        .await;
        assert!(
            resaved,
            "the Saved line of {flag_id} returns once the screen shows the next save"
        );
    }
}

// [docs/specs/browser_settings.md] SCENARIO: 40.7
async fn check_degraded_settings_role_row_shows_time_backend_model_without_story_words_or_clear_button(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let created_at = DateTime::from_timestamp(1_765_000_000, 0).expect("valid timestamp");
    let expected_stamp = created_at.format("%Y-%m-%d %H:%M:%S UTC");
    stub.failure_handle().set_degraded_roles(vec![RoleHealth {
        role: Role::Quantifier,
        id: Some(7),
        created_at: Some(created_at),
        backend_model: Some("Mock mock".to_string()),
        last_error: Some("timed out connecting".to_string()),
    }]);
    open_settings(&page).await;

    let (summary, has_clear_btn) = page
        .evaluate::<(), (String, bool)>(
            r#"() => {
                const cell = document.getElementById('role-health-quantifier');
                if (!cell) return ['', false];
                const buttons = Array.from(cell.querySelectorAll('button')).map((b) => b.textContent.trim());
                return [
                    cell.textContent.trim(),
                    buttons.some((label) => label.includes('Clear')),
                ];
            }"#,
            None,
        )
        .await
        .unwrap();

    assert!(
        summary.contains("Degraded")
            && summary.contains(&format!("Last call failed at {expected_stamp} — Mock mock")),
        "Settings row must display timestamp, backend and model: {summary:?}"
    );
    assert!(
        !summary.contains("keeping the Room") && !summary.contains("pausing"),
        "Settings role row must hold no story-effect wording: {summary:?}"
    );
    assert!(
        !has_clear_btn,
        "Settings role row must carry no Clear Degraded control"
    );

    page.locator("#role-health-quantifier .error-details-toggle")
        .await
        .click(None)
        .await
        .unwrap();
    let popover_text = page
        .evaluate::<(), String>(
            r#"() => {
                const pop = document.getElementById('role-health-quantifier-popover');
                return pop && !pop.hidden ? pop.textContent.trim() : '';
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        popover_text.contains("timed out connecting"),
        "Details disclosure must show the raw error: {popover_text:?}"
    );
}

// [docs/specs/browser_settings.md] SCENARIO: 40.8
async fn check_a_saved_role_change_shows_the_saved_sign_on_its_row(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_settings(&page).await;
    assert_eq!(
        saved_flag_content(&page, "role-saved-narrator").await,
        "none",
        "the Narrator row must show no Saved sign before a save"
    );
    assert_eq!(
        saved_flag_content(&page, "role-saved-quantifier").await,
        "none",
        "the Quantifier row must show no Saved sign before a save"
    );

    select_option_and_await_saved(
        &page,
        "#role-select-quantifier",
        "openrouter-euryale",
        "role-saved-quantifier",
    )
    .await;
    assert_eq!(
        saved_flag_content(&page, "role-saved-quantifier").await,
        "\"Saved\""
    );
    assert_eq!(
        saved_flag_content(&page, "role-saved-narrator").await,
        "none",
        "only the changed Role's row shows the Saved sign"
    );

    select_option_and_await_saved(
        &page,
        "#role-select-narrator",
        "openrouter-euryale",
        "role-saved-narrator",
    )
    .await;
    assert_eq!(
        saved_flag_content(&page, "role-saved-narrator").await,
        "\"Saved\""
    );
}

async fn delete_control_state(
    page: &playwright_rs::Page,
    connection_id: &str,
) -> (bool, bool, String) {
    let script = format!(
        r#"() => {{
            const row = document.getElementById('connection-{connection_id}');
            const button = row ? row.querySelector('.connection-actions .btn-danger') : null;
            return [
                !!button && button.disabled,
                !!button && button.hasAttribute('title'),
                button ? (button.getAttribute('title') || '') : '',
            ];
        }}"#
    );
    page.evaluate::<(), (bool, bool, String)>(&script, None)
        .await
        .unwrap()
}

// [docs/specs/browser_settings.md] SCENARIO: 40.10
async fn check_moving_a_role_updates_the_delete_controls_of_the_connections_it_leaves_and_joins(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    const A: &str = "openrouter-gpt-4o-mini";
    const B: &str = "openrouter-euryale";
    open_settings(&page).await;

    let (a_disabled, _, _) = delete_control_state(&page, A).await;
    let (b_disabled, b_has_title, _) = delete_control_state(&page, B).await;
    assert!(
        a_disabled,
        "Connection A's Delete must be disabled while both Roles use it"
    );
    assert!(
        !b_disabled && !b_has_title,
        "unused Connection B's Delete must be enabled with no title attribute"
    );

    select_option_and_await_saved(&page, "#role-select-quantifier", B, "role-saved-quantifier")
        .await;
    let moved_quantifier =
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            let (b_disabled, _, b_title) = delete_control_state(&page, B).await;
            let (a_disabled, _, a_title) = delete_control_state(&page, A).await;
            b_disabled
                && b_title.contains("Quantifier")
                && a_disabled
                && a_title.contains("Narrator")
                && !a_title.contains("Quantifier")
        })
        .await;
    assert!(
        moved_quantifier,
        "after Quantifier moves to B, B's Delete is disabled naming Quantifier and A's title names Narrator only"
    );

    select_option_and_await_saved(&page, "#role-select-narrator", B, "role-saved-narrator").await;
    let moved_narrator =
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            let (a_disabled, a_has_title, _) = delete_control_state(&page, A).await;
            !a_disabled && !a_has_title
        })
        .await;
    assert!(
        moved_narrator,
        "after Narrator moves to B, A's Delete is enabled and has no title attribute"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_settings_sub_tabs_keep_their_place_across_a_top_level_tab_change,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_add_and_edit_open_the_connection_form_in_the_dialog,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_opening_and_closing_the_connection_dialog_keeps_keyboard_focus_where_the_player_works,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_saved_text_check_change_shows_the_saved_line,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_test_result_of_a_saved_connection_opens_in_the_dialog_and_survives_a_load,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_saved_line_clears_when_the_next_save_starts,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_degraded_settings_role_row_shows_time_backend_model_without_story_words_or_clear_button,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_saved_role_change_shows_the_saved_sign_on_its_row,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_moving_a_role_updates_the_delete_controls_of_the_connections_it_leaves_and_joins,
        )
        .await;
}
