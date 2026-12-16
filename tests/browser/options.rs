use super::*;

// [docs/specs/browser_options.md] SCENARIO: 26.2
async fn check_options_dock_survives_reload(page: playwright_rs::Page, _port: u16) {
    send_action(&page, "look").await;
    wait_for_status_ready(&page).await;
    send_action(&page, "/options").await;
    wait_for_status_ready(&page).await;

    wait_for_element_children(&page, "#options-dock .option-item", 3).await;
    let option_text: String = page
        .evaluate::<(), String>(
            r#"(() => document.querySelector('#options-dock .option-btn').textContent)()"#,
            None,
        )
        .await
        .unwrap();
    assert!(!option_text.is_empty(), "the dock must show an option");

    page.reload(None).await.unwrap();
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;
    let reloaded_text: String = page
        .evaluate::<(), String>(
            r#"(() => document.querySelector('#options-dock .option-btn').textContent)()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        reloaded_text, option_text,
        "the offered set must survive a page reload"
    );
}

// [docs/specs/browser_options.md] SCENARIO: 26.4
async fn check_options_use_click_submits_rendered_option_text(
    page: playwright_rs::Page,
    _port: u16,
) {
    let entries_before = count_log_entries(&page).await;

    send_action(&page, "/options").await;
    wait_for_status_ready(&page).await;
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;

    let first_option_btn = "#options-dock .option-btn >> nth=0";
    let option_text: String = page
        .evaluate::<(), String>(
            r#"(() => {
                        const btn = document.querySelector('#options-dock .option-btn');
                        return btn ? btn.textContent : '';
                    })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(!option_text.is_empty(), "the dock must show an option");

    // `useOption` sends `/action/check`, whose screen load writes the status display,
    // so that part's settle is the end of the send.
    click_and_settle(&page, first_option_btn, "#status-display").await;
    wait_for_status_ready(&page).await;

    wait_for_element_children(&page, "#story-log .log-entry.input", 1).await;
    let newest_input: String = page
                .evaluate::<(), String>(
                    r#"(() => {
                        const entries = document.querySelectorAll('#story-log .log-entry.input .text');
                        const last = entries[entries.length - 1];
                        return last ? last.textContent : '';
                    })()"#,
                    None,
                )
                .await
                .unwrap();
    assert_eq!(
        newest_input.trim(),
        option_text.trim(),
        "the submitted command must be the option text read from the rendered button"
    );
    assert!(
        count_log_entries(&page).await > entries_before,
        "the submitted option must add a log entry"
    );
}

// [docs/specs/browser_options.md] SCENARIO: 26.8
async fn check_menu_new_options_requests_unguided_options_and_keeps_input(
    page: playwright_rs::Page,
    _port: u16,
) {
    send_action(&page, "look").await;
    wait_for_status_ready(&page).await;

    let input = page.locator("#command-input").await;
    input.fill("open the chest", None).await.unwrap();

    let more = page.locator("#more-actions-btn").await;
    more.click(None) // settle-guard-exempt: opening More actions makes no htmx request.
        .await
        .unwrap();
    wait_until_visible(
        &page,
        "#menu-action-options",
        std::time::Duration::from_secs(2),
    )
    .await;

    click_and_settle(&page, "#menu-action-options", "#status-display")
        .await
        .expect_settled("request unguided options from More actions");
    wait_for_status_ready(&page).await;
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;

    let remaining = page
        .locator("#command-input")
        .await
        .input_value(None)
        .await
        .unwrap_or_default();
    assert_eq!(
        remaining, "open the chest",
        "New Options must leave typed text in #command-input untouched"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner.run(check_options_dock_survives_reload).await;
    runner
        .run(check_options_use_click_submits_rendered_option_text)
        .await;
    runner
        .run(check_menu_new_options_requests_unguided_options_and_keeps_input)
        .await;
}
