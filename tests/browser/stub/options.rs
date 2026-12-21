use std::time::Duration;

use super::*;
use super::support::{wait_for_count, StubRunner};

const SUBMIT_SETTLE: Duration = Duration::from_millis(500);

// [docs/specs/browser_options.md] SCENARIO: 3
async fn check_option_click_during_generation_does_not_submit(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let actions = stub.action_handle();
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;

    send_action(&page, "look").await;
    wait_until_visible(
        &page,
        "#status-display .status.thinking",
        Duration::from_secs(5),
    )
    .await;
    let requests_before = actions.count();
    assert_eq!(
        requests_before, 1,
        "the command submit is the only /action/check request so far"
    );

    let generating: bool = page
        .evaluate::<(), bool>(
            r#"(() => {
                    const status = document.getElementById('status-display');
                    return !!status && !!status.querySelector('.status.thinking');
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(generating, "the turn must be in flight before the click");

    let clicked: bool = page
        .evaluate::<(), bool>(
            r#"(() => {
                    const btn = document.querySelector('#options-dock .option-btn');
                    if (!btn) return false;
                    btn.click();
                    return true;
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(clicked, "the dock must render an option button");

    // Outlast an immediate regressed submit when proving no request is sent.
    tokio::time::sleep(SUBMIT_SETTLE).await;
    assert_eq!(
        actions.count(),
        requests_before,
        "an option click while a generation is in flight must not submit"
    );
}

// [docs/specs/browser_options.md] SCENARIO: 1
async fn check_options_dock_edit_fills_without_submitting(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;
    let option_text: String = page
        .evaluate::<(), String>(
            r#"(() => document.querySelector('#options-dock .option-btn').dataset.rawText)()"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        option_text.contains("*Mrs. R.*"),
        "the first option carries its Markdown marks: {option_text}"
    );

    let entries_before = page
        .locator("#story-log .log-entry")
        .await
        .count()
        .await
        .unwrap_or(0);

    let clicked: bool = page
        .evaluate::<(), bool>(
            r#"(() => {
                    const btn = document.querySelector('#options-dock .option-item .mini-btn');
                    if (!btn) return false;
                    btn.click();
                    return true;
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(clicked, "Edit click must find the edit button");

    let focused: bool = page
        .evaluate::<(), bool>(
            r#"(() => {
                    const input = document.querySelector('#command-form input[name="command"]');
                    return input.value.length > 0 && document.activeElement === input;
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(focused, "Edit must fill the command input and focus it");

    let input_value: String = page
        .evaluate::<(), String>(
            r#"(() => document.querySelector('#command-form input[name="command"]').value)()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        input_value, option_text,
        "Edit must fill the raw option text, with its Markdown marks"
    );

    let entries_after = page
        .locator("#story-log .log-entry")
        .await
        .count()
        .await
        .unwrap_or(0);
    assert_eq!(
        entries_after, entries_before,
        "Edit must not submit or create a story-log entry"
    );
}

// [docs/specs/browser_options.md] SCENARIO: 4
async fn check_options_use_click_sends_the_raw_option_text(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let actions = stub.action_handle();
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;

    click_and_settle(
        &page,
        "#options-dock .option-btn >> nth=0",
        "#status-display",
    )
    .await;

    assert_eq!(
        actions.last_command(),
        "Ask the bartender about *Mrs. R.* of the Test Realm",
        "the Action is the raw text of the option, not the text that the button shows"
    );
}

/// Waits past the frames in which a box change reaches the log, then reads how far the
/// log's end lies below its view.
async fn story_log_gap_to_its_bottom(page: &playwright_rs::Page) -> f64 {
    page.evaluate::<(), f64>(
        r#"() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => {
            const log = document.getElementById('story-log');
            resolve(log.scrollHeight - log.scrollTop - log.clientHeight);
        })))"#,
        None,
    )
    .await
    .unwrap()
}

// [docs/specs/browser_options.md] SCENARIO: 6
async fn check_the_dock_opening_or_growing_keeps_a_log_at_its_bottom(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let options = stub.options_handle();
    let story = stub.story_log_handle();
    options.show_the_dock(false);
    options.serve_alternate_set(true);
    story.set_long_story(true);
    load_screen_now(&page).await;
    assert!(
        wait_for_count(&page, "#options-dock .option-item", 0).await,
        "the dock starts empty"
    );

    // Chromium keeps a log that sits exactly at its end there when the box shrinks, so the log
    // rests a few pixels short, within the slack that the client counts as the bottom.
    let overflows: bool = page
        .evaluate::<(), bool>(
            r#"() => {
                const log = document.getElementById('story-log');
                log.scrollTop = log.scrollHeight - log.clientHeight - 4;
                return log.scrollHeight > log.clientHeight;
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(overflows, "the canned log must overflow its container");
    let before = story_log_gap_to_its_bottom(&page).await;
    assert!(
        (3.0..=5.0).contains(&before),
        "the log starts a few pixels short of its bottom, gap {before} px"
    );

    options.show_the_dock(true);
    wait_for_element_children(&page, "#options-dock .option-item", 2).await;
    let after_opening = story_log_gap_to_its_bottom(&page).await;
    assert!(
        after_opening <= 1.0,
        "the dock opening must keep the log at its bottom, gap {after_opening} px"
    );

    options.serve_alternate_set(false);
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;
    let after_growing = story_log_gap_to_its_bottom(&page).await;
    assert!(
        after_growing <= 1.0,
        "a taller dock must keep the log at its bottom, gap {after_growing} px"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_options_use_click_sends_the_raw_option_text,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_option_click_during_generation_does_not_submit,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_options_dock_edit_fills_without_submitting,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_dock_opening_or_growing_keeps_a_log_at_its_bottom,
        )
        .await;
}
