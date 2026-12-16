use std::time::Duration;

use serde::Deserialize;

use super::*;

const ACTION_NARRATION: &str = "The door creaks open.";
/// The test World fires the Trigger of its ranger after each Action, so the story of
/// each test ends with this event Narration.
const EVENT_NARRATION: &str = "The ranger nods at you.";
const BARTENDER_PRESENT: &str = r#"{"characters_present": ["bartender"], "movement": null}"#;

const NOT_STARTED: &str = "The last Message changed, so the Draft was not started.";
const NOT_SHOWN: &str = "The last Message changed, so the Draft was not shown.";
const NOT_USED: &str = "The last Message changed, so the Draft was not used.";
const GONE: &str = "This Message is no longer in the story.";
const NO_DRAFT: &str = "No Draft was written.";

const LAST_REWRITE_CONTROL: &str = "#story-log .rewrite-btn";

async fn wait_for<Fut>(description: &str, condition: impl Fn() -> Fut)
where
    Fut: std::future::Future<Output = bool>,
{
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, condition).await,
        "timed out waiting for: {description}"
    );
}

#[derive(Debug, Clone, PartialEq, Deserialize)]
struct LogEntry {
    id: String,
    class: String,
    text: String,
    rewrite_control: bool,
    swipe_counter: Option<String>,
}

async fn story_log(page: &playwright_rs::Page) -> Vec<LogEntry> {
    page.evaluate::<(), Vec<LogEntry>>(
        r#"() => Array.from(document.querySelectorAll('#story-log .log-entry[data-id]')).map((entry) => {
            const counter = entry.querySelector('.swipe-counter');
            return {
                id: entry.dataset.id,
                class: entry.className,
                text: entry.querySelector('.text').textContent.trim(),
                rewrite_control: !!entry.querySelector('.rewrite-btn'),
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

#[derive(Debug, Clone, PartialEq, Deserialize)]
struct Turn {
    request: String,
    draft: Option<String>,
    pending: Option<String>,
    failed: Option<String>,
    counter: Option<String>,
    used: bool,
    offers_use: bool,
}

#[derive(Debug, Clone, PartialEq, Deserialize)]
struct PanelView {
    open: bool,
    message: String,
    current: Option<String>,
    gone: Option<String>,
    part_children: u32,
    turns: Vec<Turn>,
    form_shown: bool,
    request: String,
    request_disabled: bool,
    send_disabled: bool,
    sidebar_shown: bool,
}

impl PanelView {
    fn chat(&self) -> Vec<(String, Option<String>)> {
        self.turns
            .iter()
            .map(|turn| (turn.request.clone(), turn.draft.clone()))
            .collect()
    }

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
                gone: text(part.querySelector('.rewrite-gone')),
                part_children: part.children.length,
                turns: Array.from(part.querySelectorAll('.rewrite-turn')).map((turn) => {
                    const draft = turn.querySelector('.rewrite-draft');
                    const failed = turn.querySelector('.rewrite-failed');
                    return {
                        request: text(turn.querySelector('.rewrite-request')),
                        draft: draft ? text(draft.querySelector('.rewrite-draft-text')) : null,
                        pending: text(turn.querySelector('.rewrite-pending')),
                        failed: failed ? failed.firstChild.textContent.trim() : null,
                        counter: text(turn.querySelector('.rewrite-draft-counter')),
                        used: !!draft && draft.classList.contains('rewrite-used'),
                        offers_use: !!turn.querySelector('.rewrite-use'),
                    };
                }),
                form_shown: shown(document.getElementById('rewrite-form')),
                request: request.value,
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

async fn refusal_line(page: &playwright_rs::Page) -> String {
    let (shown, line, _) = read_error_disclosure(page, "#rewrite-panel .rewrite-refusal").await;
    if shown { line } else { String::new() }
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

async fn wait_for_status(page: &playwright_rs::Page, status: &str) {
    wait_for(&format!("the status display reads {status:?}"), || async {
        status_display_text(page).await == status
    })
    .await;
}

async fn wire_the_fake_model(port: u16) -> FakeModel {
    let fake = FakeModel::wire(port).await;
    fake.answer_by_default(FakeCall::Quantifier, BARTENDER_PRESENT);
    fake
}

async fn play_an_action(page: &playwright_rs::Page, port: u16) -> FakeModel {
    let fake = wire_the_fake_model(port).await;
    play_an_action_with(page, &fake).await;
    fake
}

async fn play_an_action_with(page: &playwright_rs::Page, fake: &FakeModel) {
    fake.answer(FakeCall::Narration, ACTION_NARRATION);
    fake.answer(FakeCall::Narration, EVENT_NARRATION);
    send_action(page, "open the door").await;
    wait_for("the event Narration ends the story log", || async {
        last_entry(page).await.text == EVENT_NARRATION
    })
    .await;
    wait_for_status_ready(page).await;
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
                && view.turns.last().is_some_and(|turn| {
                    turn.request == request && turn.draft.is_some() && turn.pending.is_none()
                })
        },
    )
    .await;
    wait_for_status(page, "Ready").await;
}

async fn close_the_panel(page: &playwright_rs::Page) {
    page.locator("#rewrite-panel .rewrite-close")
        .await
        .click(None) // settle-guard-exempt: the close control sends no request.
        .await
        .unwrap();
    wait_for("the panel closes", || async { !panel(page).await.open }).await;
}

async fn accept_confirmations(page: &playwright_rs::Page) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();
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

async fn panel_answers(page: &playwright_rs::Page) -> u64 {
    page.evaluate::<(), u64>("() => window.__panelAnswers", None)
        .await
        .unwrap()
}

async fn show_tab(page: &playwright_rs::Page, tab: &str) {
    page.evaluate::<String, ()>(
        "(tab) => document.querySelector(`.tab[data-tab=\"${tab}\"]`).click()", // settle-guard-exempt: a tab switch makes no htmx request.
        Some(&tab.to_string()),
    )
    .await
    .unwrap();
}

async fn start_a_second_game(page: &playwright_rs::Page) {
    let id = page
        .evaluate::<(), u64>(
            r#"async () => {
                const form = await (await fetch('/fragment/games/new', { cache: 'no-store' })).text();
                const world = new DOMParser().parseFromString(form, 'text/html')
                    .querySelector('#game-settings-world option[value="test"]');
                const settings = Object.entries(JSON.parse(world.dataset.settings))
                    .filter(([, value]) => value !== null);
                const body = new URLSearchParams([
                    ['world_key', 'test'], ['persona_key', 'test_player'], ['display_name', 'Second'],
                    ...settings,
                ]);
                const answer = await fetch('/games', { method: 'POST', body });
                if (!answer.ok) throw new Error(`POST /games answered ${answer.status}`);
                const screen = await fetch('/screen?parts=header', { cache: 'no-store' });
                return Number(screen.headers.get('X-Game'));
            }"#,
            None,
        )
        .await
        .unwrap();
    wait_for("the page shows the second Game", || async {
        page.evaluate::<(), String>("() => document.documentElement.dataset.game || ''", None)
            .await
            .unwrap()
            == id.to_string()
    })
    .await;
    wait_for(
        "the story log of the second Game shows its opening",
        || async { story_log(page).await.len() == 1 },
    )
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.1
async fn check_the_rewrite_control_shows_on_the_last_message_only(
    page: playwright_rs::Page,
    port: u16,
) {
    let _fake = play_an_action(&page, port).await;
    let log = story_log(&page).await;
    assert!(
        log.iter().any(|entry| entry.class.contains("input")),
        "the story log holds an Input: {log:?}"
    );
    let (last, earlier) = log.split_last().unwrap();
    assert!(last.rewrite_control, "{log:?}");
    assert!(
        earlier.iter().all(|entry| !entry.rewrite_control),
        "only the last entry carries the Rewrite control: {log:?}"
    );

    accept_confirmations(&page).await;
    click_and_settle(&page, "#story-log .delete-btn", "#story-log").await;
    wait_for("the Narration of the Action ends the story log", || async {
        last_entry(&page).await.text == ACTION_NARRATION
    })
    .await;
    click_and_settle(&page, "#story-log .delete-btn", "#story-log").await;
    wait_for("the Input ends the story log", || async {
        let entry = last_entry(&page).await;
        entry.class.contains("input") && entry.text == "open the door"
    })
    .await;
    let log = story_log(&page).await;
    let (last, earlier) = log.split_last().unwrap();
    assert!(last.rewrite_control, "the Input carries it: {log:?}");
    assert!(
        earlier.iter().all(|entry| !entry.rewrite_control),
        "only the Input carries the Rewrite control: {log:?}"
    );
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.2
async fn check_the_rewrite_control_opens_the_panel_in_the_place_of_the_picture_sidebar(
    page: playwright_rs::Page,
    port: u16,
) {
    let _fake = play_an_action(&page, port).await;
    wait_for(
        "the sidebar shows the Room picture and a portrait",
        || async { sidebar_shows_the_pictures(&page).await },
    )
    .await;

    open_the_panel(&page).await;

    let view = panel(&page).await;
    assert!(!view.sidebar_shown, "the picture sidebar is hidden");
    assert_eq!(view.current.as_deref(), Some(EVENT_NARRATION));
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
    port: u16,
) {
    let _fake = play_an_action(&page, port).await;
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
async fn check_a_request_shows_at_once_with_a_pending_line_until_its_draft_arrives(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    fake.answer(FakeCall::Draft, &multi_paragraph_draft(30));
    ask_for_a_draft(&page, "Shorter").await;
    assert!(
        panel_scroll(&page).await.overflows,
        "the Rewrite panel overflows so scroll assertions are non-trivial"
    );
    scroll_rewrite_part(&page, 0.0).await;
    let draft_text = "A longer Draft.\n\nSecond paragraph.";
    fake.hold(FakeCall::Draft, draft_text);

    send_request(&page, "Make it longer").await;

    wait_for("the request shows with its pending line", || async {
        let view = panel(&page).await;
        let turn = view.last_turn();
        turn.request == "Make it longer"
            && turn.pending.as_deref() == Some("Writing a Draft…")
            && view.request_disabled
    })
    .await;
    let pending_scroll = assert_pending_in_view(&page, "after sending a request").await;
    assert!(
        pending_scroll.scroll_top > 0.0,
        "sending a request scrolled .rewrite-part down from top: {pending_scroll:?}"
    );
    wait_for_status(&page, "Writing a Draft…").await;
    let uses_disabled = page
                .evaluate::<(), bool>(
                    r#"() => {
                        const uses = Array.from(document.querySelectorAll('#rewrite-panel .rewrite-use'));
                        return uses.length > 0 && uses.every((use) => use.disabled);
                    }"#,
                    None,
                )
                .await
                .unwrap();
    assert!(uses_disabled, "every Use control of the panel is disabled");
    wait_for(
        "Stop replaces Send and More actions is disabled",
        || async {
            page.evaluate::<(), bool>(
                r#"() => {
                        const shown = (element) => !!element && element.getClientRects().length > 0;
                        const stop = document.querySelector('#send-control #stop-btn');
                        const more = document.getElementById('more-actions-btn');
                        return shown(stop) && !stop.disabled
                            && !document.getElementById('submit-btn')
                            && shown(document.getElementById('command-form'))
                            && !!more && more.disabled;
                    }"#,
                None,
            )
            .await
            .unwrap()
        },
    )
    .await;

    scroll_rewrite_part(&page, 0.0).await;
    fake.release();
    wait_for("the Draft shows under the request", || async {
        let view = panel(&page).await;
        let turn = view.last_turn();
        turn.draft.as_deref() == Some(draft_text)
            && view.turns.iter().all(|turn| turn.pending.is_none())
    })
    .await;
    wait_for_status(&page, "Ready").await;
    wait_for("the request field is empty and enabled", || async {
        let view = panel(&page).await;
        view.request.is_empty() && !view.request_disabled
    })
    .await;
    let arrived_scroll = assert_draft_in_view(&page, "when the Draft arrives").await;
    assert!(
        arrived_scroll.scroll_top > 0.0,
        "the arrived Draft scrolled .rewrite-part down from top: {arrived_scroll:?}"
    );

    scroll_rewrite_part(&page, 0.0).await;
    let long_draft = multi_paragraph_draft(35);
    fake.answer(FakeCall::Draft, &long_draft);
    ask_for_a_draft(&page, "Even longer").await;
    let long_scroll = panel_scroll(&page).await;
    let long_entry = long_scroll.last_entry.as_ref().unwrap();
    assert!(
        long_entry.request_at_top && long_entry.draft_start_in_view,
        "a long Draft puts its request and start at the top of .rewrite-part: {long_scroll:?}"
    );

    scroll_rewrite_part(&page, 25.0).await;
    let entries = story_log(&page).await.len();
    let answer = reqwest::Client::new()
        .post(format!("http://127.0.0.1:{port}/action"))
        .form(&[("command", "look")])
        .send()
        .await
        .unwrap();
    assert!(answer.status().is_success(), "an unrelated Action starts");
    wait_for("the unrelated Action updates the story log", || async {
        story_log(&page).await.len() > entries
    })
    .await;
    wait_for_status_ready(&page).await;
    let after_unrelated = panel_scroll(&page).await;
    assert!(
        (after_unrelated.scroll_top - 25.0).abs() < 1.0,
        "an unrelated screen load keeps .rewrite-part scrollTop at 25: {after_unrelated:?}"
    );
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.11
async fn check_a_blank_request_cannot_be_sent(page: playwright_rs::Page, port: u16) {
    let _fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    page.evaluate::<(), ()>(
        r#"() => {
                    window.__rewriteSends = 0;
                    const open = XMLHttpRequest.prototype.open;
                    XMLHttpRequest.prototype.open = function (method, url, ...rest) {
                        if (String(url).split('?')[0] === '/rewrite') window.__rewriteSends += 1;
                        return open.call(this, method, url, ...rest);
                    };
                }"#,
        None,
    )
    .await
    .unwrap();
    let field = page.locator("#rewrite-request").await;
    field.fill("   ", None).await.unwrap();
    assert!(
        panel(&page).await.send_disabled,
        "the Send control shows as disabled"
    );

    field.press("Enter", None).await.unwrap();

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
    assert_eq!(
        page.evaluate::<(), u64>("() => window.__rewriteSends", None)
            .await
            .unwrap(),
        1,
        "only the real request was sent"
    );
    assert_eq!(panel(&page).await.turns.len(), 1);
    wait_for_status(&page, "Ready").await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.12
async fn check_only_the_last_draft_has_the_arrows_and_the_right_arrow_of_the_newest_writes_another(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    fake.answer(FakeCall::Draft, &multi_paragraph_draft(30));
    ask_for_a_draft(&page, "Shorter").await;
    fake.answer(FakeCall::Draft, "Second Draft.");
    ask_for_a_draft(&page, "Darker").await;

    let view = panel(&page).await;
    assert_eq!(
        view.turns[0].counter, None,
        "the first request has no arrows"
    );
    assert_eq!(view.turns[1].counter.as_deref(), Some("1 / 1"));
    assert_eq!(
        page.locator("#rewrite-panel .rewrite-arrows")
            .await
            .count()
            .await
            .unwrap(),
        1
    );

    scroll_element_to_view_bottom(&page, "#rewrite-panel .rewrite-arrows .rewrite-draft-new").await;
    let before_new_draft_click = panel_scroll(&page).await;
    assert!(
        before_new_draft_click.overflows,
        "the Rewrite panel overflows before clicking the new-Draft arrow"
    );
    fake.hold(FakeCall::Draft, "Third Draft.");
    click_and_settle(
        &page,
        "#rewrite-panel .rewrite-arrows .rewrite-draft-new",
        ".rewrite-part",
    )
    .await;
    wait_for("the pending line shows under the second Draft", || async {
        panel(&page).await.last_turn().pending.as_deref() == Some("Writing a Draft…")
    })
    .await;
    let pending_scroll = assert_pending_in_view(&page, "after clicking the new-Draft arrow").await;
    assert!(
        pending_scroll.scroll_top > before_new_draft_click.scroll_top,
        "clicking the new-Draft arrow scrolled down to show .rewrite-pending: before={before_new_draft_click:?}, after={pending_scroll:?}"
    );
    scroll_rewrite_part(&page, 0.0).await;
    fake.release();
    wait_for("the new Draft shows with the counter 2 / 2", || async {
        let turn = panel(&page).await.last_turn().clone();
        turn.counter.as_deref() == Some("2 / 2") && turn.draft.as_deref() == Some("Third Draft.")
    })
    .await;
    wait_for_status(&page, "Ready").await;
    let new_draft_scroll = assert_draft_in_view(&page, "for the new Draft from the arrow").await;
    assert!(
        new_draft_scroll.scroll_top > 0.0,
        "the new Draft from the arrow scrolled .rewrite-part down from top: {new_draft_scroll:?}"
    );

    let before_prev = (new_draft_scroll.scroll_top - 10.0).max(0.0);
    scroll_rewrite_part(&page, before_prev).await;
    click_and_settle(
        &page,
        "#rewrite-panel .rewrite-arrows .rewrite-draft-prev",
        ".rewrite-part",
    )
    .await;
    wait_for(
        "the first Draft of the request shows with the counter 1 / 2",
        || async {
            let turn = panel(&page).await.last_turn().clone();
            turn.counter.as_deref() == Some("1 / 2")
                && turn.draft.as_deref() == Some("Second Draft.")
        },
    )
    .await;
    let after_prev = panel_scroll(&page).await;
    assert!(
        (after_prev.scroll_top - before_prev).abs() < 1.0,
        "switching to an existing Draft keeps .rewrite-part scrollTop: before={before_prev}, after={after_prev:?}"
    );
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
        view.turns
            .last()
            .is_some_and(|turn| turn.request == "Shorter" && turn.pending.is_some())
    })
    .await;
    wait_for_status(&page, "Writing a Draft…").await;

    click_and_settle(&page, "#stop-btn", "#status-display").await;

    wait_for_status(&page, "Ready").await;
    wait_for("the request says that no Draft was written", || async {
        let view = panel(&page).await;
        view.last_turn().failed.as_deref() == Some(NO_DRAFT) && !view.request_disabled
    })
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.14
async fn check_a_failed_draft_job_shows_its_failure_and_try_again_writes_a_draft(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    let long_narration = "Long narration sentence. ".repeat(120).trim().to_string();
    fake.answer(FakeCall::Narration, &long_narration);
    click_and_settle(
        &page,
        r#"#story-log .swipe-btn[aria-label="Retry"]"#,
        "#story-log",
    )
    .await;
    wait_for("the Narration shows the long Swipe", || async {
        last_entry(&page).await.text == long_narration
    })
    .await;
    wait_for_status_ready(&page).await;
    open_the_panel(&page).await;
    assert!(
        panel_scroll(&page).await.overflows,
        "the Rewrite panel overflows before Try again"
    );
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
        let turn = view.last_turn();
        turn.request == "Shorter" && turn.failed.as_deref() == Some(NO_DRAFT)
    })
    .await;

    scroll_rewrite_part(&page, 0.0).await;
    fake.hold(FakeCall::Draft, "A shorter Draft.");
    click_and_settle(&page, "#rewrite-panel .rewrite-try-again", ".rewrite-part").await;
    wait_for("the pending line shows after Try again", || async {
        panel(&page).await.last_turn().pending.as_deref() == Some("Writing a Draft…")
    })
    .await;
    let try_pending = assert_pending_in_view(&page, "after Try again").await;
    assert!(
        try_pending.overflows && try_pending.scroll_top > 0.0,
        "Try again scrolled .rewrite-part to show the pending line: {try_pending:?}"
    );
    scroll_rewrite_part(&page, 0.0).await;
    fake.release();
    wait_for("a Draft under the request, and no failed line", || async {
        let view = panel(&page).await;
        view.turns.len() == 1
            && view.turns[0].draft.as_deref() == Some("A shorter Draft.")
            && view.turns[0].failed.is_none()
    })
    .await;
    wait_for_status(&page, "Ready").await;
    let try_draft = assert_draft_in_view(&page, "after Try again").await;
    assert!(
        try_draft.scroll_top > 0.0,
        "the Draft after Try again scrolled .rewrite-part down from top: {try_draft:?}"
    );
}

enum PanelControl {
    PressEnter,
    Click(&'static str),
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.15
async fn check_each_control_of_the_panel_shows_its_refusal_in_the_panel_and_the_chat_stays(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    fake.answer(FakeCall::Draft, "First Draft.");
    ask_for_a_draft(&page, "Make it longer").await;
    fake.answer(FakeCall::Draft, "Second Draft.");
    click_and_settle(&page, "#rewrite-panel .rewrite-draft-new", ".rewrite-part").await;
    wait_for("the request has two Drafts", || async {
        panel(&page).await.last_turn().counter.as_deref() == Some("2 / 2")
    })
    .await;
    wait_for_status(&page, "Ready").await;
    page.locator("#rewrite-request")
        .await
        .fill("Shorter", None)
        .await
        .unwrap();

    let before = story_log(&page).await;
    let answer = reqwest::Client::new()
        .post(format!("http://127.0.0.1:{port}/action"))
        .form(&[("command", "look")])
        .send()
        .await
        .unwrap();
    assert!(
        answer.status().is_success(),
        "the other tab's Action starts"
    );
    wait_for("the other tab's Action shows in the story log", || async {
        story_log(&page).await.len() > before.len()
    })
    .await;
    wait_for_status_ready(&page).await;
    let narration = before.last().unwrap().clone();
    let entries = story_log(&page).await.len();
    let chat = panel(&page).await.turns;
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
            PanelControl::Click(selector) => page
                .locator(selector)
                .await
                .click(None) // settle-guard-exempt: a refusal loads no part; the check waits for the refusal line.
                .await
                .unwrap(),
        }
        wait_for(&format!("the refusal {line:?}"), || async {
            panel_answers(&page).await > answers && refusal_line(&page).await == line
        })
        .await;
        let view = panel(&page).await;
        assert_eq!(view.turns, chat, "the panel shows the same chat");
        assert_eq!(view.request, "Shorter", "the request field keeps its text");
        let log = story_log(&page).await;
        assert_eq!(log.len(), entries, "the story log has no new entry");
        let shown = log.iter().find(|entry| entry.id == narration.id).unwrap();
        assert_eq!(
            shown.text, narration.text,
            "the Narration shows the same text"
        );
    }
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
    .click(None) // settle-guard-exempt: Show changes sends no request.
    .await
    .unwrap();
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.16
async fn check_each_draft_shows_plain_text_and_show_changes_highlights_what_changed(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    fake.answer(FakeCall::Draft, "The ranger waves at you.");
    ask_for_a_draft(&page, "Friendlier").await;
    fake.answer(FakeCall::Draft, "The guard waves at you.");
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
        let turn = view.last_turn();
        view.open
            && turn.used
            && !turn.offers_use
            && view.current.as_deref() == Some("The ranger waves at you.")
    })
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.21
async fn check_after_a_trigger_that_follows_a_use_the_panel_keeps_its_chat_and_refuses_a_request(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = play_an_action(&page, port).await;
    accept_confirmations(&page).await;
    // The use must be on a Narration that is not an event, so that its
    // Quantifier report fires the Trigger again.
    click_and_settle(&page, "#story-log .delete-btn", "#story-log").await;
    wait_for("the Narration of the Action ends the story log", || async {
        last_entry(&page).await.text == ACTION_NARRATION
    })
    .await;
    open_the_panel(&page).await;
    let narration = panel(&page).await.message;
    fake.answer(FakeCall::Draft, "The door swings open.");
    ask_for_a_draft(&page, "Shorter").await;
    let chat = panel(&page).await.chat();
    fake.answer(FakeCall::Narration, "The ranger steps out of the trees.");

    click_and_settle(&page, "#rewrite-panel .rewrite-use", ".rewrite-part").await;

    wait_for("the event Narration arrives in the story log", || async {
        last_entry(&page).await.text == "The ranger steps out of the trees."
    })
    .await;
    wait_for_status_ready(&page).await;
    let view = panel(&page).await;
    assert!(view.open, "the panel stays open");
    assert_eq!(view.message, narration);
    assert_eq!(view.chat(), chat, "the panel shows the same chat");
    let log = story_log(&page).await;
    let (last, earlier) = log.split_last().unwrap();
    assert!(
        last.rewrite_control,
        "the event Narration carries the Rewrite control"
    );
    assert!(
        earlier.iter().all(|entry| !entry.rewrite_control),
        "{log:?}"
    );

    send_request(&page, "Shorter").await;
    wait_for("the refusal of the request", || async {
        refusal_line(&page).await == NOT_STARTED
    })
    .await;
    assert_eq!(
        panel(&page).await.chat(),
        chat,
        "the panel shows the same chat"
    );

    open_the_panel(&page).await;
    let view = panel(&page).await;
    assert_eq!(view.message, last.id, "the panel shows the event Narration");
    assert!(view.turns.is_empty(), "its chat holds no request");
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
    assert_eq!(view.turns, before.turns, "the same request and Draft");
    assert!(
        view.last_turn().offers_use,
        "the Draft keeps its Use control"
    );

    send_request(&page, "Shorter").await;
    wait_for("the refusal of the request", || async {
        refusal_line(&page).await == NOT_STARTED
    })
    .await;
    assert_eq!(panel(&page).await.turns, before.turns, "the same chat");
}

async fn the_panel_says_the_message_is_gone(page: &playwright_rs::Page) {
    wait_for("the panel says that the Message is gone", || async {
        panel(page).await.gone.as_deref() == Some(GONE)
    })
    .await;
    let view = panel(page).await;
    assert!(view.open, "the panel stays open");
    assert_eq!(view.part_children, 1, "the part holds only the gone line");
    assert!(!view.form_shown, "the request field is hidden");
    assert!(!view.sidebar_shown, "the picture sidebar is still hidden");

    close_the_panel(page).await;
    wait_for("the picture sidebar shows again", || async {
        panel(page).await.sidebar_shown
    })
    .await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.32
async fn check_after_a_delete_a_reset_or_a_game_switch_the_panel_says_the_message_is_gone(
    page: playwright_rs::Page,
    port: u16,
) {
    let fake = wire_the_fake_model(port).await;
    accept_confirmations(&page).await;
    assert_a_delete_of_the_message_says_it_is_gone(&page, &fake).await;
    assert_a_reset_says_the_message_is_gone(&page, &fake).await;
    assert_a_game_switch_says_the_message_is_gone(&page, &fake).await;
}

async fn assert_a_delete_of_the_message_says_it_is_gone(
    page: &playwright_rs::Page,
    fake: &FakeModel,
) {
    play_an_action_with(page, fake).await;
    open_the_panel(page).await;
    ask_for_a_draft(page, "Shorter").await;

    click_and_settle(page, "#story-log .delete-btn", "#story-log").await;

    the_panel_says_the_message_is_gone(page).await;
}

async fn click_games_control_and_return(page: &playwright_rs::Page, selector: &str) {
    open_games_tab(page).await;
    page.locator(selector)
        .await
        .click(None) // settle-guard-exempt: the control swaps nothing; the caller waits for the panel it changes.
        .await
        .unwrap();
    wait_for("the Game tab shows again", || async {
        active_tab(page).await == "game"
    })
    .await;
}

async fn assert_a_reset_says_the_message_is_gone(page: &playwright_rs::Page, fake: &FakeModel) {
    play_an_action_with(page, fake).await;
    open_the_panel(page).await;
    ask_for_a_draft(page, "Shorter").await;

    click_games_control_and_return(page, ".game-item.active .btn-reset-small").await;
    the_panel_says_the_message_is_gone(page).await;
}

async fn assert_a_game_switch_says_the_message_is_gone(
    page: &playwright_rs::Page,
    fake: &FakeModel,
) {
    start_a_second_game(page).await;
    play_an_action_with(page, fake).await;
    open_the_panel(page).await;
    ask_for_a_draft(page, "Shorter").await;

    click_games_control_and_return(
        page,
        r#".games-list .game-item:not(.active) button[hx-post$="/switch"]"#,
    )
    .await;
    the_panel_says_the_message_is_gone(page).await;
}

// [docs/specs/browser_rewrite.md] SCENARIO: 48.33
async fn check_a_delete_of_another_game_leaves_the_panel_open(
    page: playwright_rs::Page,
    port: u16,
) {
    start_a_second_game(&page).await;
    let _fake = play_an_action(&page, port).await;
    open_the_panel(&page).await;
    ask_for_a_draft(&page, "Shorter").await;
    let before = panel(&page).await;
    accept_confirmations(&page).await;
    open_games_tab(&page).await;

    page.locator(r#".games-list .game-item:not(.active) button[hx-post$="/delete"]"#)
        .await
        .click(None) // settle-guard-exempt: the delete swaps nothing; the check waits for the list it changes.
        .await
        .unwrap();
    wait_for("the Games tab lists one Game", || async {
        page.locator(".games-list .game-item")
            .await
            .count()
            .await
            .unwrap()
            == 1
    })
    .await;
    show_tab(&page, "game").await;

    wait_for("the panel shows the same request", || async {
        let view = panel(&page).await;
        view.open && view.message == before.message && view.turns == before.turns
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
        panel(&page).await.turns == before.turns
    })
    .await;
}

pub(super) async fn run_panel_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_the_rewrite_control_shows_on_the_last_message_only)
        .await;
    runner
        .run(check_the_rewrite_control_opens_the_panel_in_the_place_of_the_picture_sidebar)
        .await;
    runner
        .run(check_the_close_control_brings_the_picture_sidebar_back_and_the_chat_stays)
        .await;
    runner
        .run(check_a_request_shows_at_once_with_a_pending_line_until_its_draft_arrives)
        .await;
    runner.run(check_a_blank_request_cannot_be_sent).await;
    runner.run(check_only_the_last_draft_has_the_arrows_and_the_right_arrow_of_the_newest_writes_another).await;
    runner
        .run(check_a_stop_during_a_draft_job_ends_it_and_the_panel_says_no_draft_was_written)
        .await;
}

pub(super) async fn run_draft_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_a_failed_draft_job_shows_its_failure_and_try_again_writes_a_draft)
        .await;
    runner
        .run(check_each_control_of_the_panel_shows_its_refusal_in_the_panel_and_the_chat_stays)
        .await;
    runner
        .run(check_each_draft_shows_plain_text_and_show_changes_highlights_what_changed)
        .await;
    runner
        .run(check_use_this_makes_the_draft_the_active_swipe_and_the_panel_marks_it)
        .await;
    runner
        .run(
            check_after_a_trigger_that_follows_a_use_the_panel_keeps_its_chat_and_refuses_a_request,
        )
        .await;
    runner.run(check_a_retry_a_swipe_switch_or_an_edit_keeps_the_panel_and_the_next_draft_starts_from_the_new_text).await;
}

pub(super) async fn run_message_gone_checks(runner: &mut FullStackRunner) {
    runner.run(check_an_action_leaves_the_panel_open_on_the_old_message_and_its_next_request_is_refused).await;
    runner
        .run(check_after_a_delete_a_reset_or_a_game_switch_the_panel_says_the_message_is_gone)
        .await;
    runner
        .run(check_a_delete_of_another_game_leaves_the_panel_open)
        .await;
    runner
        .run(check_a_reload_closes_the_panel_and_the_rewrite_control_shows_the_stored_chat)
        .await;
}
