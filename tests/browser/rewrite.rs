use std::time::Duration;

use super::support::{
    ask_for_rewrite_draft, close_rewrite_panel, refusal_line, rewrite_panel as panel,
    send_rewrite_request as send_request, sidebar_shows_the_pictures, wait_for_within,
    LAST_REWRITE_CONTROL,
};
use super::*;

const ACTION_NARRATION: &str = "The door creaks open.";
/// The test World fires the Trigger of its ranger after each Action, so the story of
/// each test ends with this event Narration.
const EVENT_NARRATION: &str = "The ranger nods at you.";
const BARTENDER_PRESENT: &str = r#"{"characters_present": ["bartender"], "movement": null}"#;

const NOT_STARTED: &str = "The last Message changed, so the Draft was not started.";
const GONE: &str = "This Message is no longer in the story.";
const NO_DRAFT: &str = "No Draft was written.";
const WAIT: Duration = Duration::from_secs(10);

async fn wait_for<Fut>(description: &str, condition: impl Fn() -> Fut)
where
    Fut: std::future::Future<Output = bool>,
{
    wait_for_within(WAIT, description, condition).await;
}

#[derive(Debug, Clone, PartialEq, serde::Deserialize)]
struct LogEntry {
    id: String,
    text: String,
    swipe_counter: Option<String>,
}

async fn story_log(page: &playwright_rs::Page) -> Vec<LogEntry> {
    page.evaluate::<(), Vec<LogEntry>>(
        r#"() => Array.from(document.querySelectorAll('#story-log .log-entry[data-id]')).map((entry) => {
            const counter = entry.querySelector('.swipe-counter');
            return {
                id: entry.dataset.id,
                text: entry.querySelector('.text').textContent.trim(),
                swipe_counter: counter ? counter.textContent.trim() : null,
            };
        })"#,
        None,
    )
    .await
    .unwrap()
}

async fn last_entry(page: &playwright_rs::Page) -> LogEntry {
    story_log(page)
        .await
        .pop()
        .expect("the story log shows an entry")
}

async fn wait_for_status(page: &playwright_rs::Page, status: &str) {
    wait_for(&format!("the status display reads {status:?}"), || async {
        status_display_text(page).await == status
    })
    .await;
}

async fn play_an_action(page: &playwright_rs::Page, port: u16) -> FakeModel {
    let fake = FakeModel::wire(port).await;
    fake.answer_by_default(FakeCall::Quantifier, BARTENDER_PRESENT);
    fake.answer(FakeCall::Narration, ACTION_NARRATION);
    fake.answer(FakeCall::Narration, EVENT_NARRATION);
    send_action(page, "open the door").await;
    wait_for("the event Narration ends the story log", || async {
        last_entry(page).await.text == EVENT_NARRATION
    })
    .await;
    wait_for_status_ready(page).await;
    fake
}

async fn open_the_panel(page: &playwright_rs::Page) {
    let message = last_entry(page).await.id;
    click_and_settle(page, LAST_REWRITE_CONTROL, ".rewrite-part").await;
    wait_for("the panel shows the chat of the last Message", || async {
        let view = panel(page).await;
        view.open && view.message == message && view.current.is_some()
    })
    .await;
}

async fn ask_for_a_draft(page: &playwright_rs::Page, request: &str) {
    ask_for_rewrite_draft(page, WAIT, request).await;
    wait_for_status(page, "Ready").await;
}

async fn accept_confirmations(page: &playwright_rs::Page) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.12
async fn check_only_the_last_draft_has_the_arrows_and_the_right_arrow_of_the_newest_writes_another(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    fake.answer(FakeCall::Draft, "First Draft.");
    ask_for_a_draft(&page, "Shorter").await;
    fake.answer(FakeCall::Draft, "Second Draft.");
    ask_for_a_draft(&page, "Darker").await;

    let view = panel(&page).await;
    assert_eq!(
        view.entries[0].counter, None,
        "the first request has no arrows"
    );
    assert_eq!(view.entries[1].counter.as_deref(), Some("1 / 1"));
    assert_eq!(
        page.locator("#rewrite-panel .rewrite-arrows")
            .await
            .count()
            .await
            .unwrap(),
        1
    );

    fake.answer(FakeCall::Draft, "Third Draft.");
    click_and_settle(
        &page,
        "#rewrite-panel .rewrite-arrows .rewrite-draft-new",
        ".rewrite-part",
    )
    .await;
    wait_for("the new Draft shows with the counter 2 / 2", || async {
        let entry = panel(&page).await.last_entry().clone();
        entry.counter.as_deref() == Some("2 / 2") && entry.draft.as_deref() == Some("Third Draft.")
    })
    .await;
    wait_for_status(&page, "Ready").await;

    click_and_settle(
        &page,
        "#rewrite-panel .rewrite-arrows .rewrite-draft-prev",
        ".rewrite-part",
    )
    .await;
    wait_for(
        "the first Draft of the request shows with the counter 1 / 2",
        || async {
            let entry = panel(&page).await.last_entry().clone();
            entry.counter.as_deref() == Some("1 / 2")
                && entry.draft.as_deref() == Some("Second Draft.")
        },
    )
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.13
async fn check_a_stop_during_a_draft_job_ends_it_and_the_panel_says_no_draft_was_written(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    fake.hold(FakeCall::Draft, "A Draft that comes too late.");
    send_request(&page, "Shorter").await;
    wait_for("the pending line under the request", || async {
        let view = panel(&page).await;
        view.entries
            .last()
            .is_some_and(|entry| entry.request == "Shorter" && entry.pending.is_some())
    })
    .await;
    wait_for_status(&page, "Writing a Draft…").await;

    click_and_settle(&page, "#stop-btn", "#status-display").await;

    wait_for_status(&page, "Ready").await;
    wait_for("the request says that no Draft was written", || async {
        let view = panel(&page).await;
        view.last_entry().failed.as_deref() == Some(NO_DRAFT) && !view.request_disabled
    })
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.14
async fn check_a_failed_draft_job_shows_its_failure_and_try_again_writes_a_draft(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    fake.fail(FakeCall::Draft);

    send_request(&page, "Shorter").await;

    wait_for_error_disclosure(
        &page,
        "#status-display",
        "the status display shows the failure line of the Draft Job",
    )
    .await;
    let (_, summary, detail) =
        crate::test_utils::read_error_disclosure(&page, "#status-display").await;
    assert!(
        !summary.is_empty()
            && (detail.contains("The fake model failed this call.")
                || summary.contains("500")
                || detail.contains("500")),
        "the status display names the failed Draft call: summary={summary:?}, detail={detail:?}"
    );
    wait_for("the request says that no Draft was written", || async {
        let view = panel(&page).await;
        let entry = view.last_entry();
        entry.request == "Shorter" && entry.failed.as_deref() == Some(NO_DRAFT)
    })
    .await;

    fake.answer(FakeCall::Draft, "A shorter Draft.");
    click_and_settle(&page, "#rewrite-panel .rewrite-try-again", ".rewrite-part").await;
    wait_for("a Draft under the request, and no failed line", || async {
        let view = panel(&page).await;
        view.entries.len() == 1
            && view.entries[0].draft.as_deref() == Some("A shorter Draft.")
            && view.entries[0].failed.is_none()
    })
    .await;
    wait_for_status(&page, "Ready").await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.20
async fn check_use_this_makes_the_draft_the_active_swipe_and_the_panel_marks_it(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    assert_eq!(
        last_entry(&page).await.swipe_counter.as_deref(),
        Some("1 / 1")
    );
    open_the_panel(&page).await;
    fake.answer(FakeCall::Draft, "The ranger waves at you.");
    ask_for_a_draft(&page, "Friendlier").await;
    fake.hold(FakeCall::Quantifier, BARTENDER_PRESENT);

    click_and_settle(&page, "#rewrite-panel .rewrite-use", ".rewrite-part").await;

    wait_for("the last entry shows the Draft as Swipe 2 / 2", || async {
        let entry = last_entry(&page).await;
        entry.text == "The ranger waves at you." && entry.swipe_counter.as_deref() == Some("2 / 2")
    })
    .await;
    wait_for_status(&page, "Quantifying…").await;
    fake.release();
    wait_for_status(&page, "Ready").await;
    wait_for("the panel marks the Draft as used", || async {
        let view = panel(&page).await;
        let entry = view.last_entry();
        view.open
            && entry.used
            && !entry.offers_use
            && view.current.as_deref() == Some("The ranger waves at you.")
    })
    .await;
}

enum StoryChange {
    Retry,
    SwipeArrow,
    Edit,
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.30
async fn check_a_retry_a_swipe_switch_or_an_edit_keeps_the_panel_and_the_next_draft_starts_from_the_new_text(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    ask_for_a_draft(&page, "Shorter").await;
    let entry = last_entry(&page).await.id;

    let rows = [
        (StoryChange::Retry, "Retry text."),
        (StoryChange::SwipeArrow, EVENT_NARRATION),
        (StoryChange::Edit, "Edited text."),
    ];
    for (change, text) in rows {
        let chat = panel(&page).await.chat();
        match change {
            StoryChange::Retry => {
                fake.answer(FakeCall::Narration, text);
                click_and_settle(
                    &page,
                    r#"#story-log .swipe-btn[aria-label="Retry"]"#,
                    "#story-log",
                )
                .await;
            }
            StoryChange::SwipeArrow => {
                click_and_settle(
                    &page,
                    r#"#story-log .swipe-btn[aria-label="Previous swipe"]"#,
                    "#story-log",
                )
                .await;
            }
            StoryChange::Edit => {
                page.locator(&format!("#entry-{entry} .edit-btn"))
                    .await
                    .click(None) // settle-guard-exempt: Edit opens the field in the page and sends no request.
                    .await
                    .unwrap();
                page.locator("#edit-textarea")
                    .await
                    .fill(text, None)
                    .await
                    .unwrap();
                click_and_settle(&page, &format!("#entry-{entry} .save-btn"), "#story-log").await;
            }
        }
        wait_for(&format!("the Narration shows {text:?}"), || async {
            last_entry(&page).await.text == text
        })
        .await;
        wait_for_status_ready(&page).await;
        wait_for("the panel shows the new text", || async {
            panel(&page).await.current.as_deref() == Some(text)
        })
        .await;
        let view = panel(&page).await;
        assert!(view.open, "the panel stays open");
        assert_eq!(
            view.chat(),
            chat,
            "the panel shows the same requests and Drafts"
        );

        ask_for_a_draft(&page, "Darker").await;
        assert_eq!(refusal_line(&page).await, "", "the panel shows no refusal");
    }
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.31
async fn check_an_action_leaves_the_panel_open_on_the_old_message_and_its_next_request_is_refused(
    page: playwright_rs::Page,
    port: u16,
) {
    let _fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    ask_for_a_draft(&page, "Shorter").await;
    let before = panel(&page).await;
    let entries = story_log(&page).await.len();

    send_action(&page, "look").await;
    wait_for("the Narration of the Action arrives", || async {
        story_log(&page).await.len() > entries
    })
    .await;
    wait_for_status_ready(&page).await;

    let view = panel(&page).await;
    assert!(
        view.open && view.form_shown,
        "the panel and its request field stay"
    );
    assert_eq!(view.message, before.message);
    assert_eq!(view.entries, before.entries, "the same request and Draft");
    assert!(
        view.last_entry().offers_use,
        "the Draft keeps its Use control"
    );

    send_request(&page, "Shorter").await;
    wait_for("the refusal of the request", || async {
        refusal_line(&page).await == NOT_STARTED
    })
    .await;
    assert_eq!(panel(&page).await.entries, before.entries, "the same chat");
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.32
async fn check_after_a_delete_the_panel_says_the_message_is_gone(
    page: playwright_rs::Page,
    port: u16,
) {
    let _fake = play_an_action(&page, port).await;
    accept_confirmations(&page).await;
    open_the_panel(&page).await;
    ask_for_a_draft(&page, "Shorter").await;

    click_and_settle(&page, "#story-log .delete-btn", "#story-log").await;

    wait_for("the panel says that the Message is gone", || async {
        panel(&page).await.gone.as_deref() == Some(GONE)
    })
    .await;
    let view = panel(&page).await;
    assert!(view.open, "the panel stays open");
    assert_eq!(view.part_children, 1, "the part holds only the gone line");
    assert!(!view.form_shown, "the request field is hidden");
    assert!(!view.sidebar_shown, "the picture sidebar is still hidden");

    close_rewrite_panel(&page, WAIT).await;
    wait_for("the picture sidebar shows again", || async {
        panel(&page).await.sidebar_shown
    })
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.34
async fn check_a_reload_closes_the_panel_and_the_rewrite_control_shows_the_stored_chat(
    page: playwright_rs::Page,
    port: u16,
) {
    let _fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    ask_for_a_draft(&page, "Shorter").await;
    let before = panel(&page).await;

    page.reload(None).await.unwrap();
    wait_for_story_log(&page).await;

    wait_for(
        "the sidebar shows the Room picture and a portrait",
        || async { sidebar_shows_the_pictures(&page).await },
    )
    .await;
    assert!(!panel(&page).await.open, "the panel is hidden");

    open_the_panel(&page).await;
    wait_for("the panel shows the same request and Draft", || async {
        panel(&page).await.entries == before.entries
    })
    .await;
}

pub(super) async fn run_panel_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_only_the_last_draft_has_the_arrows_and_the_right_arrow_of_the_newest_writes_another)
        .await;
    runner
        .run(check_a_stop_during_a_draft_job_ends_it_and_the_panel_says_no_draft_was_written)
        .await;
    runner
        .run(check_a_failed_draft_job_shows_its_failure_and_try_again_writes_a_draft)
        .await;
    runner
        .run(check_use_this_makes_the_draft_the_active_swipe_and_the_panel_marks_it)
        .await;
}

pub(super) async fn run_story_checks(runner: &mut FullStackRunner) {
    runner.run(check_a_retry_a_swipe_switch_or_an_edit_keeps_the_panel_and_the_next_draft_starts_from_the_new_text).await;
    runner
        .run(check_an_action_leaves_the_panel_open_on_the_old_message_and_its_next_request_is_refused)
        .await;
    runner
        .run(check_after_a_delete_the_panel_says_the_message_is_gone)
        .await;
    runner
        .run(check_a_reload_closes_the_panel_and_the_rewrite_control_shows_the_stored_chat)
        .await;
}
