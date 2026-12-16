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

async fn choose_options_from_more_actions(page: &playwright_rs::Page) {
    let more = page.locator("#more-actions-btn").await;
    more.click(None) // settle-guard-exempt: opening More actions makes no htmx request.
        .await
        .unwrap();
    wait_until_visible(
        page,
        "#menu-action-options",
        std::time::Duration::from_secs(2),
    )
    .await;
    page.locator("#menu-action-options")
        .await
        .click(None) // settle-guard-exempt: clicking Options prefixes #command-input and sends no htmx request.
        .await
        .unwrap();
    wait_until_hidden(
        page,
        "#more-actions-menu",
        std::time::Duration::from_secs(2),
    )
    .await;
}

// [docs/specs/browser_options.md] SCENARIO: 26.8
async fn check_menu_options_prefixes_input_and_submitting_populates_dock(
    page: playwright_rs::Page,
    _port: u16,
) {
    send_action(&page, "look").await;
    wait_for_status_ready(&page).await;

    choose_options_from_more_actions(&page).await;
    let (value, focused, option_count): (String, bool, usize) = page
        .evaluate::<(), (String, bool, usize)>(
            r#"(() => {
                const input = document.getElementById('command-input');
                return [
                    input ? input.value : '',
                    !!input && document.activeElement === input,
                    document.querySelectorAll('#options-dock .option-item').length,
                ];
            })()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(value, "/options ");
    assert!(focused, "Options must focus #command-input");
    assert_eq!(
        option_count, 0,
        "Options must not submit or populate #options-dock before Enter"
    );

    page.keyboard().press("Enter", None).await.unwrap();
    wait_for_action_acknowledged(&page).await;
    wait_for_status_ready(&page).await;
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;

    send_action(&page, "wait").await;
    wait_for_status_ready(&page).await;
    let cleared_count: usize = page
        .evaluate::<(), usize>(
            "() => document.querySelectorAll('#options-dock .option-item').length",
            None,
        )
        .await
        .unwrap();
    assert_eq!(cleared_count, 0, "a normal Action clears #options-dock");

    let entries_before = count_log_entries(&page).await;
    page.locator("#command-input")
        .await
        .fill("open the chest", None)
        .await
        .unwrap();
    choose_options_from_more_actions(&page).await;
    let (guided_value, guided_focused, before_submit_count): (String, bool, usize) = page
        .evaluate::<(), (String, bool, usize)>(
            r#"(() => {
                const input = document.getElementById('command-input');
                return [
                    input ? input.value : '',
                    !!input && document.activeElement === input,
                    document.querySelectorAll('#options-dock .option-item').length,
                ];
            })()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(guided_value, "/options open the chest");
    assert!(guided_focused, "Options must focus #command-input");
    assert_eq!(
        before_submit_count, 0,
        "Options must not populate #options-dock before Enter"
    );

    page.keyboard().press("Enter", None).await.unwrap();
    wait_for_action_acknowledged(&page).await;
    wait_for_status_ready(&page).await;
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;
    assert_eq!(
        count_log_entries(&page).await,
        entries_before,
        "submitting /options open the chest generates Options without adding a story entry"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner.run(check_options_dock_survives_reload).await;
    runner
        .run(check_options_use_click_submits_rendered_option_text)
        .await;
    runner
        .run(check_menu_options_prefixes_input_and_submitting_populates_dock)
        .await;
}
