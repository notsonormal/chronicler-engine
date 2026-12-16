use std::time::Duration;

use serde::Deserialize;

use super::support::{eval_string, record_requests_to, recorded_requests, StubRunner};
use super::*;

const LAST_REWRITE_CONTROL: &str = "#story-log .rewrite-btn";
const WAIT: Duration = Duration::from_secs(5);

const NOT_STARTED: &str = "The last Message changed, so the Draft was not started.";
const NOT_SHOWN: &str = "The last Message changed, so the Draft was not shown.";
const NOT_USED: &str = "The last Message changed, so the Draft was not used.";
const NO_DRAFT: &str = "No Draft was written.";

async fn wait_for<Fut>(description: &str, condition: impl Fn() -> Fut)
where
    Fut: std::future::Future<Output = bool>,
{
    assert!(
        wait_for_condition_async(WAIT, POLL_INTERVAL, condition).await,
        "timed out waiting for: {description}"
    );
}

#[derive(Debug, Clone, PartialEq, Deserialize)]
struct Turn {
    request: String,
    draft: Option<String>,
    pending: Option<String>,
    failed: Option<String>,
    counter: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Deserialize)]
struct PanelView {
    open: bool,
    message: String,
    current: Option<String>,
    turns: Vec<Turn>,
    request: String,
    request_read_only: bool,
    request_disabled: bool,
    send_disabled: bool,
    sidebar_shown: bool,
}

impl PanelView {
    fn last_turn(&self) -> &Turn {
        self.turns.last().expect("the panel shows a request")
    }
}

async fn panel(page: &playwright_rs::Page) -> PanelView {
    page.evaluate::<(), PanelView>(
        r#"() => {
            const shown = (element) => !!element && element.getClientRects().length > 0;
            const text = (element) => (element ? element.textContent.trim() : null);
            const panel = document.getElementById('rewrite-panel');
            const part = panel.querySelector('[data-part="rewrite-panel"]');
            const request = document.getElementById('rewrite-request');
            return {
                open: shown(panel),
                message: part.dataset.rewriteMessage || '',
                current: text(part.querySelector('.rewrite-current')),
                turns: Array.from(part.querySelectorAll('.rewrite-turn')).map((turn) => {
                    const draft = turn.querySelector('.rewrite-draft');
                    const failed = turn.querySelector('.rewrite-failed');
                    return {
                        request: text(turn.querySelector('.rewrite-request')),
                        draft: draft ? text(draft.querySelector('.rewrite-draft-text')) : null,
                        pending: text(turn.querySelector('.rewrite-pending')),
                        failed: failed ? failed.firstChild.textContent.trim() : null,
                        counter: text(turn.querySelector('.rewrite-draft-counter')),
                    };
                }),
                request: request.value,
                request_read_only: request.readOnly,
                request_disabled: request.getAttribute('aria-disabled') === 'true',
                send_disabled:
                    document.getElementById('rewrite-send').getAttribute('aria-disabled') === 'true',
                sidebar_shown: shown(document.querySelector('.visual-sidebar')),
            };
        }"#,
        None,
    )
    .await
    .unwrap()
}

#[derive(Debug, Clone, Deserialize)]
struct RewriteEntryScrollBox {
    request_in_view: bool,
    request_at_top: bool,
    pending_in_view: bool,
    draft_start_in_view: bool,
    use_in_view: bool,
}

#[derive(Debug, Clone, Deserialize)]
struct PanelScroll {
    overflows: bool,
    scroll_top: f64,
    last_entry: Option<RewriteEntryScrollBox>,
}

async fn panel_scroll(page: &playwright_rs::Page) -> PanelScroll {
    page.evaluate::<(), PanelScroll>(
        r#"() => {
            const part = document.querySelector('#rewrite-panel .rewrite-part');
            const view = part.getBoundingClientRect();
            const inView = (el) => {
                if (!el) return false;
                const r = el.getBoundingClientRect();
                return r.top >= view.top - 1 && r.bottom <= view.bottom + 1;
            };
            const startsInView = (el) => {
                if (!el) return false;
                const r = el.getBoundingClientRect();
                return r.top >= view.top - 1 && r.top < view.bottom - 1;
            };
            const entries = part.querySelectorAll('.rewrite-turn');
            const last = entries[entries.length - 1];
            let last_entry = null;
            if (last) {
                const req = last.querySelector('.rewrite-request');
                const pending = last.querySelector('.rewrite-pending');
                const draftText = last.querySelector('.rewrite-draft-text');
                const useBtn = last.querySelector('.rewrite-use');
                const reqRect = req ? req.getBoundingClientRect() : null;
                last_entry = {
                    request_in_view: inView(req),
                    request_at_top: !!reqRect && reqRect.top >= view.top - 1 && reqRect.top <= view.top + 32,
                    pending_in_view: inView(pending),
                    draft_start_in_view: startsInView(draftText),
                    use_in_view: inView(useBtn),
                };
            }
            return {
                overflows: part.scrollHeight > part.clientHeight,
                scroll_top: part.scrollTop,
                last_entry,
            };
        }"#,
        None,
    )
    .await
    .unwrap()
}

async fn scroll_rewrite_part(page: &playwright_rs::Page, top: f64) {
    page.evaluate::<f64, ()>(
        "(top) => { document.querySelector('#rewrite-panel .rewrite-part').scrollTop = top; }",
        Some(&top),
    )
    .await
    .unwrap();
}

async fn scroll_element_to_view_bottom(page: &playwright_rs::Page, selector: &str) {
    page.evaluate::<String, ()>(
        r#"(selector) => {
            const part = document.querySelector('#rewrite-panel .rewrite-part');
            const el = document.querySelector(selector);
            const partRect = part.getBoundingClientRect();
            const rect = el.getBoundingClientRect();
            part.scrollTop = Math.max(0, part.scrollTop + (rect.bottom - partRect.top) - part.clientHeight);
        }"#,
        Some(&selector.to_string()),
    )
    .await
    .unwrap();
}

async fn assert_pending_in_view(page: &playwright_rs::Page, context: &str) -> PanelScroll {
    let scroll = panel_scroll(page).await;
    let entry = scroll.last_entry.as_ref().unwrap();
    assert!(
        entry.request_in_view && entry.pending_in_view,
        "the request and its pending line are in view of .rewrite-part ({context}): {scroll:?}"
    );
    scroll
}

async fn assert_draft_in_view(page: &playwright_rs::Page, context: &str) -> PanelScroll {
    let scroll = panel_scroll(page).await;
    let entry = scroll.last_entry.as_ref().unwrap();
    assert!(
        entry.request_in_view && entry.draft_start_in_view && entry.use_in_view,
        "the request, the start of the Draft, and Use this are in view ({context}): {scroll:?}"
    );
    scroll
}

fn multi_paragraph_draft(count: usize) -> String {
    (1..=count)
        .map(|i| format!("Paragraph {i} of the Draft."))
        .collect::<Vec<_>>()
        .join("\n\n")
}

async fn last_entry_id_and_text(page: &playwright_rs::Page) -> (String, String) {
    page.evaluate::<(), (String, String)>(
        r#"() => {
            const entries = document.querySelectorAll('#story-log .log-entry[data-id]');
            const last = entries[entries.length - 1];
            return [last.dataset.id, last.querySelector('.text').textContent.trim()];
        }"#,
        None,
    )
    .await
    .unwrap()
}

async fn open_the_panel(page: &playwright_rs::Page) {
    let (message, _) = last_entry_id_and_text(page).await;
    page.locator(LAST_REWRITE_CONTROL)
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_screen_current(page).await;
    wait_for("the panel shows the chat of the last Message", || async {
        let view = panel(page).await;
        view.open && view.message == message && view.current.is_some()
    })
    .await;
}

async fn close_the_panel(page: &playwright_rs::Page) {
    page.locator("#rewrite-panel .rewrite-close")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for("the panel closes", || async { !panel(page).await.open }).await;
}

async fn send_request(page: &playwright_rs::Page, request: &str) {
    let field = page.locator("#rewrite-request").await;
    field.fill(request, None).await.unwrap();
    field.press("Enter", None).await.unwrap();
}

async fn ask_for_a_draft(page: &playwright_rs::Page, request: &str) {
    let requests = panel(page).await.turns.len();
    send_request(page, request).await;
    wait_for(
        &format!("a Draft under the request {request:?}"),
        || async {
            let view = panel(page).await;
            view.turns.len() == requests + 1
                && view
                    .turns
                    .last()
                    .is_some_and(|turn| turn.request == request && turn.draft.is_some())
        },
    )
    .await;
}

async fn sidebar_shows_the_pictures(page: &playwright_rs::Page) -> bool {
    page.evaluate::<(), bool>(
        r#"() => {
            const shown = (element) => !!element && element.getClientRects().length > 0;
            const sidebar = document.querySelector('.visual-sidebar');
            return shown(sidebar)
                && shown(sidebar.querySelector('.location-image img'))
                && Array.from(sidebar.querySelectorAll('.character-portrait img')).some(shown);
        }"#,
        None,
    )
    .await
    .unwrap()
}

async fn panel_answers(page: &playwright_rs::Page) -> u64 {
    page.evaluate::<(), u64>("() => window.__panelAnswers", None)
        .await
        .unwrap()
}

async fn count_panel_answers(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        r#"() => {
            window.__panelAnswers = 0;
            document.body.addEventListener('htmx:afterRequest', (evt) => {
                if (evt.detail.elt.closest('#rewrite-panel')) window.__panelAnswers += 1;
            });
        }"#,
        None,
    )
    .await
    .unwrap();
}

async fn refusal_line(page: &playwright_rs::Page) -> String {
    let (shown, line, _) = read_error_disclosure(page, "#rewrite-panel .rewrite-refusal").await;
    if shown { line } else { String::new() }
}

#[derive(Debug, PartialEq, Deserialize)]
struct DraftMarks {
    plain: bool,
    marked: bool,
    cut: Vec<String>,
    added: Vec<String>,
}

async fn draft_marks(page: &playwright_rs::Page) -> Vec<DraftMarks> {
    page.evaluate::<(), Vec<DraftMarks>>(
        r#"() => {
            const shown = (element) => !!element && element.getClientRects().length > 0;
            const words = (draft, tag) => Array.from(draft.querySelectorAll(tag))
                .filter(shown).map((mark) => mark.textContent.trim());
            return Array.from(document.querySelectorAll('#rewrite-panel .rewrite-draft')).map((draft) => ({
                plain: shown(draft.querySelector('.rewrite-draft-text')),
                marked: shown(draft.querySelector('.rewrite-changes')),
                cut: words(draft, 'del'),
                added: words(draft, 'ins'),
            }));
        }"#,
        None,
    )
    .await
    .unwrap()
}

fn plain() -> DraftMarks {
    DraftMarks {
        plain: true,
        marked: false,
        cut: vec![],
        added: vec![],
    }
}

fn marked(cut: &str, added: &str) -> DraftMarks {
    DraftMarks {
        plain: false,
        marked: true,
        cut: vec![cut.to_string()],
        added: vec![added.to_string()],
    }
}

async fn toggle_changes(page: &playwright_rs::Page, draft: usize) {
    page.locator(&format!(
        "#rewrite-panel .rewrite-turn:nth-child({}) .rewrite-diff-toggle",
        draft + 1
    ))
    .await
    .click(None)
    .await
    .unwrap();
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.2
async fn check_the_rewrite_control_opens_the_panel_in_the_place_of_the_picture_sidebar(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for(
        "the sidebar shows the Room picture and a portrait",
        || async { sidebar_shows_the_pictures(&page).await },
    )
    .await;
    let narration_text = stub.story_log_handle().last_entry_text();

    open_the_panel(&page).await;

    let view = panel(&page).await;
    assert!(!view.sidebar_shown, "the picture sidebar is hidden");
    assert_eq!(view.current.as_deref(), Some(narration_text.as_str()));
    let (beside, focused) = page
        .evaluate::<(), (bool, String)>(
            r#"() => {
                const panel = document.getElementById('rewrite-panel');
                const log = document.getElementById('story-log');
                const a = log.getBoundingClientRect();
                const b = panel.getBoundingClientRect();
                const beside = panel.parentElement.classList.contains('main-container')
                    && panel.parentElement === log.parentElement
                    && b.left >= a.right - 1 && b.top < a.bottom && a.top < b.bottom;
                return [beside, document.activeElement ? document.activeElement.id : ''];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        beside,
        "the panel sits inside .main-container, right of the story log"
    );
    assert_eq!(focused, "rewrite-request", "the request field has focus");
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.4
async fn check_the_close_control_brings_the_picture_sidebar_back_and_the_chat_stays(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_the_panel(&page).await;
    ask_for_a_draft(&page, "Shorter").await;
    let chat = panel(&page).await.turns;

    close_the_panel(&page).await;
    wait_for(
        "the sidebar shows the Room picture and a portrait again",
        || async { sidebar_shows_the_pictures(&page).await },
    )
    .await;

    open_the_panel(&page).await;
    wait_for("the panel shows the same request and Draft", || async {
        panel(&page).await.turns == chat
    })
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.10
async fn check_the_rewrite_panel_locks_while_writing_and_keeps_requests_and_drafts_in_view(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let rewrite = stub.rewrite_handle();
    open_the_panel(&page).await;

    rewrite.queue_draft(&multi_paragraph_draft(30));
    ask_for_a_draft(&page, "Shorter").await;
    assert!(
        panel_scroll(&page).await.overflows,
        "the Rewrite panel overflows so scroll assertions are non-trivial"
    );

    scroll_rewrite_part(&page, 0.0).await;
    let draft_text = "A longer Draft.\n\nSecond paragraph.";
    rewrite.queue_draft(draft_text);
    rewrite.hold_xhr(true);
    rewrite.set_hold_next_draft(true);

    send_request(&page, "Make it longer").await;

    wait_for(
        "in-flight request locks #rewrite-request without clearing it",
        || async {
            let view = panel(&page).await;
            view.request == "Make it longer"
                && view.request_read_only
                && view.request_disabled
                && view.send_disabled
        },
    )
    .await;

    rewrite.release_xhr();
    rewrite.hold_xhr(false);

    wait_for(
        "the pending request clears the box and locks controls",
        || async {
            let view = panel(&page).await;
            let turn = view.last_turn();
            turn.request == "Make it longer"
                && turn.pending.as_deref() == Some("Writing a Draft…")
                && view.request.is_empty()
                && view.request_read_only
                && view.request_disabled
                && view.send_disabled
        },
    )
    .await;
    let controls_disabled = eval_string(
        &page,
        r#"() => {
            const uses = Array.from(document.querySelectorAll('#rewrite-panel .rewrite-use'));
            return String(uses.length > 0 && uses.every((el) => el.disabled));
        }"#,
    )
    .await;
    assert_eq!(
        controls_disabled, "true",
        "Use controls disable while writing"
    );
    let pending_scroll = assert_pending_in_view(&page, "after sending a request").await;
    assert!(
        pending_scroll.scroll_top > 0.0,
        "sending a request scrolled .rewrite-part down from top: {pending_scroll:?}"
    );

    scroll_rewrite_part(&page, 0.0).await;
    rewrite.complete_pending_draft();
    wait_for(
        "the Draft shows under the request and unlocks input",
        || async {
            let view = panel(&page).await;
            let turn = view.last_turn();
            turn.draft.as_deref() == Some(draft_text)
                && turn.pending.is_none()
                && view.request.is_empty()
                && !view.request_read_only
                && !view.request_disabled
        },
    )
    .await;
    let arrived_scroll = assert_draft_in_view(&page, "when the Draft arrives").await;
    assert!(
        arrived_scroll.scroll_top > 0.0,
        "the arrived Draft scrolled .rewrite-part down from top: {arrived_scroll:?}"
    );

    // .rewrite-draft-new scrolls pending then Draft into view; .rewrite-draft-prev keeps scrollTop.
    scroll_element_to_view_bottom(&page, "#rewrite-panel .rewrite-arrows .rewrite-draft-new").await;
    let before_new_draft = panel_scroll(&page).await;
    rewrite.queue_draft("Third Draft.");
    rewrite.set_hold_next_draft(true);
    page.locator("#rewrite-panel .rewrite-arrows .rewrite-draft-new")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for(
        "the pending line shows after clicking new-Draft arrow",
        || async {
            panel(&page).await.last_turn().pending.as_deref() == Some("Writing a Draft…")
        },
    )
    .await;
    let arrow_disabled = eval_string(
        &page,
        r#"() => String(document.querySelector('#rewrite-panel .rewrite-arrows .rewrite-draft-new').disabled)"#,
    )
    .await;
    assert_eq!(
        arrow_disabled, "true",
        "new-Draft arrow disables while writing"
    );
    let new_draft_pending_scroll =
        assert_pending_in_view(&page, "after clicking .rewrite-draft-new").await;
    assert!(
        new_draft_pending_scroll.scroll_top > before_new_draft.scroll_top,
        "clicking .rewrite-draft-new scrolled down to .rewrite-pending: before={before_new_draft:?}, after={new_draft_pending_scroll:?}"
    );
    scroll_rewrite_part(&page, 0.0).await;
    rewrite.complete_pending_draft();
    wait_for("the second Draft shows with counter 2 / 2", || async {
        let turn = panel(&page).await.last_turn().clone();
        turn.counter.as_deref() == Some("2 / 2") && turn.draft.as_deref() == Some("Third Draft.")
    })
    .await;
    let new_draft_scroll = assert_draft_in_view(&page, "after .rewrite-draft-new arrives").await;
    assert!(
        new_draft_scroll.scroll_top > 0.0,
        "the Draft from .rewrite-draft-new scrolled .rewrite-part down: {new_draft_scroll:?}"
    );

    let before_prev = (new_draft_scroll.scroll_top - 10.0).max(0.0);
    scroll_rewrite_part(&page, before_prev).await;
    page.locator("#rewrite-panel .rewrite-arrows .rewrite-draft-prev")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for("previous Draft shows with counter 1 / 2", || async {
        let turn = panel(&page).await.last_turn().clone();
        turn.counter.as_deref() == Some("1 / 2") && turn.draft.as_deref() == Some(draft_text)
    })
    .await;
    let after_prev = panel_scroll(&page).await;
    assert!(
        (after_prev.scroll_top - before_prev).abs() < 1.0,
        "switching to previous Draft keeps scrollTop: before={before_prev}, after={after_prev:?}"
    );

    // A failed request lets Try again scroll pending and its arriving Draft into view.
    scroll_rewrite_part(&page, 0.0).await;
    rewrite.set_hold_next_draft(true);
    send_request(&page, "Failed once").await;
    wait_for("pending shows before failure", || async {
        let turn = panel(&page).await.last_turn().clone();
        turn.request == "Failed once" && turn.pending.is_some()
    })
    .await;
    rewrite.fail_pending_draft("Stub draft failure");
    wait_for(".rewrite-failed shows with Try again enabled", || async {
        let view = panel(&page).await;
        view.last_turn().failed.as_deref() == Some(NO_DRAFT) && !view.request_disabled
    })
    .await;
    scroll_rewrite_part(&page, 0.0).await;
    rewrite.queue_draft("Recovered Draft.");
    page.locator("#rewrite-panel .rewrite-try-again")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for("pending shows after Try again", || async {
        panel(&page).await.last_turn().pending.as_deref() == Some("Writing a Draft…")
    })
    .await;
    let try_pending = assert_pending_in_view(&page, "after clicking .rewrite-try-again").await;
    assert!(
        try_pending.scroll_top > 0.0,
        "Try again scrolled to .rewrite-pending: {try_pending:?}"
    );
    scroll_rewrite_part(&page, 0.0).await;
    rewrite.complete_pending_draft();
    wait_for("Recovered Draft arrives after Try again", || async {
        panel(&page).await.last_turn().draft.as_deref() == Some("Recovered Draft.")
    })
    .await;
    let try_draft = assert_draft_in_view(&page, "after .rewrite-try-again arrives").await;
    assert!(
        try_draft.scroll_top > 0.0,
        "the Draft after Try again scrolled into view: {try_draft:?}"
    );

    // Long Draft puts its request and start at the top; unrelated screen loads keep scrollTop.
    scroll_rewrite_part(&page, 0.0).await;
    rewrite.set_hold_next_draft(false);
    rewrite.queue_draft(&multi_paragraph_draft(35));
    ask_for_a_draft(&page, "Even longer").await;
    let long_scroll = panel_scroll(&page).await;
    let long_entry = long_scroll.last_entry.as_ref().unwrap();
    assert!(
        long_entry.request_at_top && long_entry.draft_start_in_view,
        "a long Draft puts its request and start at the top of .rewrite-part: {long_scroll:?}"
    );

    scroll_rewrite_part(&page, 25.0).await;
    stub.story_log_handle()
        .append_narration("An unrelated narration arrives.");
    wait_for("the unrelated narration loads into #story-log", || async {
        last_entry_id_and_text(&page).await.1 == "An unrelated narration arrives."
    })
    .await;
    wait_for_screen_current(&page).await;
    let after_unrelated = panel_scroll(&page).await;
    assert!(
        (after_unrelated.scroll_top - 25.0).abs() < 1.0,
        "an unrelated screen load keeps scrollTop at 25: {after_unrelated:?}"
    );
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.11
async fn check_a_blank_request_cannot_be_sent(page: playwright_rs::Page, _stub: StubServer) {
    open_the_panel(&page).await;
    record_requests_to(&page, "/rewrite").await;

    let field = page.locator("#rewrite-request").await;
    field.fill("   ", None).await.unwrap();
    assert!(
        panel(&page).await.send_disabled,
        "the Send control shows as disabled"
    );

    field.press("Enter", None).await.unwrap();
    assert!(
        recorded_requests(&page).await.is_empty(),
        "a blank request sends no XHR"
    );

    field.fill("Shorter", None).await.unwrap();
    assert!(
        !panel(&page).await.send_disabled,
        "a real request can be sent"
    );
    field.press("Enter", None).await.unwrap();
    wait_for("the Draft of the real request", || async {
        panel(&page)
            .await
            .turns
            .iter()
            .any(|turn| turn.draft.is_some())
    })
    .await;
    assert_eq!(recorded_requests(&page).await.len(), 1);
    assert_eq!(panel(&page).await.turns.len(), 1);
}

enum PanelControl {
    PressEnter,
    Click(&'static str),
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.15
async fn check_each_control_of_the_panel_shows_its_refusal_in_the_panel_and_the_chat_stays(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let rewrite = stub.rewrite_handle();
    open_the_panel(&page).await;
    rewrite.queue_draft("First Draft.");
    ask_for_a_draft(&page, "Make it longer").await;
    rewrite.queue_draft("Second Draft.");
    page.locator("#rewrite-panel .rewrite-draft-new")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for("the request has two Drafts", || async {
        panel(&page).await.last_turn().counter.as_deref() == Some("2 / 2")
    })
    .await;

    page.locator("#rewrite-request")
        .await
        .fill("Shorter", None)
        .await
        .unwrap();

    let (narrated_id, narrated_text) = last_entry_id_and_text(&page).await;
    let chat = panel(&page).await.turns;
    stub.story_log_handle()
        .append_narration("A newer Narration ended the story.");
    wait_for("the newer Narration loads in #story-log", || async {
        last_entry_id_and_text(&page).await.1 == "A newer Narration ended the story."
    })
    .await;
    count_panel_answers(&page).await;

    let rows = [
        (PanelControl::PressEnter, NOT_STARTED),
        (
            PanelControl::Click("#rewrite-panel .rewrite-draft-new"),
            NOT_STARTED,
        ),
        (
            PanelControl::Click("#rewrite-panel .rewrite-draft-prev"),
            NOT_SHOWN,
        ),
        (PanelControl::Click("#rewrite-panel .rewrite-use"), NOT_USED),
    ];
    for (control, line) in rows {
        let answers = panel_answers(&page).await;
        match control {
            PanelControl::PressEnter => page
                .locator("#rewrite-request")
                .await
                .press("Enter", None)
                .await
                .unwrap(),
            PanelControl::Click(selector) => {
                page.locator(selector).await.click(None).await.unwrap()
            }
        }
        wait_for(&format!("the refusal {line:?}"), || async {
            panel_answers(&page).await > answers && refusal_line(&page).await == line
        })
        .await;
        let view = panel(&page).await;
        assert_eq!(view.turns, chat, "the panel shows the same chat");
        assert_eq!(view.request, "Shorter", "the request field keeps its text");
        let preserved = eval_string(
            &page,
            &format!(
                "() => document.querySelector('#story-log .log-entry[data-id=\"{narrated_id}\"] .text').textContent.trim()"
            ),
        )
        .await;
        assert_eq!(preserved, narrated_text);
        let swipe_count = eval_string(
            &page,
            &format!(
                "() => String(document.querySelectorAll('#story-log .log-entry[data-id=\"{narrated_id}\"] .swipe-counter').length)"
            ),
        )
        .await;
        assert_eq!(swipe_count, "0", "the Narration gained no new Swipe");
    }
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.16
async fn check_each_draft_shows_plain_text_and_show_changes_highlights_what_changed(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let rewrite = stub.rewrite_handle();
    let base = "The ranger nods at you.";
    stub.story_log_handle().append_narration(base);
    wait_for("the base Narration loads", || async {
        last_entry_id_and_text(&page).await.1 == base
    })
    .await;

    open_the_panel(&page).await;
    rewrite.queue_draft("The ranger waves at you.");
    ask_for_a_draft(&page, "Friendlier").await;
    rewrite.queue_draft("The guard waves at you.");
    ask_for_a_draft(&page, "Make him a guard").await;
    assert_eq!(draft_marks(&page).await, [plain(), plain()]);

    toggle_changes(&page, 0).await;
    assert_eq!(
        draft_marks(&page).await,
        [marked("nods", "waves"), plain()],
        "the first Draft marks its words against the current text"
    );

    toggle_changes(&page, 1).await;
    assert_eq!(
        draft_marks(&page).await,
        [marked("nods", "waves"), marked("ranger", "guard")],
        "the second Draft marks its words against the first Draft"
    );

    toggle_changes(&page, 0).await;
    assert_eq!(
        draft_marks(&page).await,
        [plain(), marked("ranger", "guard")]
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_rewrite_control_opens_the_panel_in_the_place_of_the_picture_sidebar,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_close_control_brings_the_picture_sidebar_back_and_the_chat_stays,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_rewrite_panel_locks_while_writing_and_keeps_requests_and_drafts_in_view,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_blank_request_cannot_be_sent,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_each_control_of_the_panel_shows_its_refusal_in_the_panel_and_the_chat_stays,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_each_draft_shows_plain_text_and_show_changes_highlights_what_changed,
        )
        .await;
}
