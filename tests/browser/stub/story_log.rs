use std::time::Duration;

use chronicler_engine::domain::model::state::generation_status::Step;

use super::*;
use super::support::{StubRunner, install_story_load_counter, open_section, story_load_count};

/// A state that survives one morph by chance must also survive the next, so
/// the preservation tests load the story log twice.
async fn load_story_log_twice(page: &playwright_rs::Page) {
    load_screen_now(page).await;
    load_screen_now(page).await;
}

// An innerHTML swap would replace the node and lose the selection, so the load
// must morph.
// [docs/specs/browser_story_log.md] SCENARIO: 30.11
async fn check_text_selection_survives_the_load(page: playwright_rs::Page, _stub: StubServer) {
    install_story_load_counter(&page).await;

    let selected = page
        .evaluate::<(), String>(
            r#"(() => {
                    const text = document.querySelector('.log-entry.narration .text');
                    const range = document.createRange();
                    range.selectNodeContents(text);
                    const selection = window.getSelection();
                    selection.removeAllRanges();
                    selection.addRange(range);
                    window.__selectedNode = text;
                    return selection.toString();
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(!selected.is_empty(), "the test must create a selection");

    load_story_log_twice(&page).await;
    assert!(
        story_load_count(&page).await >= 2.0,
        "the story log must load at least twice"
    );

    let (still_selected, same_node) = page
        .evaluate::<(), (bool, bool)>(
            r#"(() => {
                    const selection = window.getSelection();
                    const text = document.querySelector('.log-entry.narration .text');
                    return [
                        !!selection && selection.toString().length > 0,
                        text === window.__selectedNode,
                    ];
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        still_selected,
        "a text selection in the log must survive the load"
    );
    assert!(
        same_node,
        "an idle load must not replace the entry the selection is in"
    );
}

// An innerHTML swap would drop focus to the body, so the load must morph.
// [docs/specs/browser_story_log.md] SCENARIO: 30.12
async fn check_entry_focus_survives_the_load(page: playwright_rs::Page, _stub: StubServer) {
    install_story_load_counter(&page).await;

    page.locator(".log-entry.narration .retrigger-btn")
        .await
        .focus()
        .await
        .unwrap();
    page.evaluate::<(), ()>(
        "(() => { window.__focused = document.activeElement; })()",
        None,
    )
    .await
    .unwrap();

    load_story_log_twice(&page).await;
    assert!(
        story_load_count(&page).await >= 2.0,
        "the story log must load at least twice"
    );

    let (focused, same_node) = page
        .evaluate::<(), (bool, bool)>(
            r#"(() => {
                    const btn = document.querySelector('.log-entry.narration .retrigger-btn');
                    return [document.activeElement === btn, btn === window.__focused];
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(focused, "focus inside a log entry must survive the load");
    assert!(
        same_node,
        "an idle load must not replace the focused control"
    );
}

// A scroll container needs focus before a keyboard user can arrow-scroll it.
// [docs/specs/browser_story_log.md] SCENARIO: 30.13
async fn check_story_log_is_keyboard_scrollable(page: playwright_rs::Page, _stub: StubServer) {
    let (focusable, label, overflows) = page
        .evaluate::<(), (bool, String, bool)>(
            r#"(() => {
                    const log = document.getElementById('story-log');
                    return [
                        log.getAttribute('tabindex') === '0',
                        log.getAttribute('aria-label') || '',
                        log.scrollHeight > log.clientHeight,
                    ];
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(focusable, "#story-log must be focusable");
    assert!(!label.is_empty(), "#story-log must have an accessible name");
    assert!(
        overflows,
        "the canned log must overflow its container for the scroll check"
    );

    page.locator("#story-log").await.focus().await.unwrap();
    let focused = page
        .evaluate::<(), bool>("(() => document.activeElement.id === 'story-log')()", None)
        .await
        .unwrap();
    assert!(focused, "focusing #story-log must put the keyboard on it");

    // The load swap leaves the log at its bottom (30.23), where ArrowDown
    // cannot scroll further, so the start position is explicit here.
    scroll_story_log_to_top(&page).await;
    let before = page
        .evaluate::<(), f64>(
            "(() => document.getElementById('story-log').scrollTop)()",
            None,
        )
        .await
        .unwrap();
    // A single synthetic key can be consumed while focus settles, so press
    // until the native scroll moves the log.
    let scrolled = wait_for_condition_async(
        Duration::from_secs(3),
        Duration::from_millis(50),
        || async {
            page.keyboard().press("ArrowDown", None).await.unwrap();
            page.evaluate::<(), f64>(
                "(() => document.getElementById('story-log').scrollTop)()",
                None,
            )
            .await
            .unwrap_or(0.0)
                > before
        },
    )
    .await;
    assert!(scrolled, "ArrowDown must scroll the focused log");
}

// The 50-entry cap drops the oldest entry, so the morph's removal matching must
// keep every surviving entry's nodes.
// [docs/specs/browser_story_log.md] SCENARIO: 30.14
async fn check_load_removal_keeps_the_surviving_entries(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let story = stub.story_log_handle();
    story.set_extra_oldest(true);
    load_screen_now(&page).await;
    let grew = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(50),
        || async {
            page.evaluate::<(), f64>(
                "(() => document.querySelectorAll('#story-log .log-entry').length)()",
                None,
            )
            .await
            .unwrap_or(0.0)
                >= 3.0
        },
    )
    .await;
    assert!(grew, "the load must render the extra oldest entry");

    page.evaluate::<(), ()>(
        r#"(() => {
                    window.__survivors = Array.from(
                        document.querySelectorAll('#story-log .log-entry'),
                    ).slice(1);
                })()"#,
        None,
    )
    .await
    .unwrap();

    story.set_extra_oldest(false);
    load_screen_now(&page).await;
    let shrank = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(50),
        || async {
            page.evaluate::<(), f64>(
                "(() => document.querySelectorAll('#story-log .log-entry').length)()",
                None,
            )
            .await
            .unwrap_or(0.0)
                <= 2.0
        },
    )
    .await;
    assert!(shrank, "the load must drop the extra oldest entry");

    let kept = page
        .evaluate::<(), bool>(
            r#"(() => {
                        const now = Array.from(
                            document.querySelectorAll('#story-log .log-entry'),
                        );
                        const before = window.__survivors || [];
                        return now.length === before.length
                            && now.every((el, i) => el === before[i]);
                    })()"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        kept,
        "a morph must keep the surviving entries' nodes when one is dropped"
    );
}

const STORY_LOG_SCROLL_PROBE: &str = r#"(() => {
    const log = document.getElementById('story-log');
    const entries = log.querySelectorAll('.log-entry');
    const newest = entries[entries.length - 1];
    const view = log.getBoundingClientRect();
    const entry = newest ? newest.getBoundingClientRect() : null;
    return {
        overflows: log.scrollHeight > log.clientHeight,
        bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
        scrollTop: log.scrollTop,
        entries: entries.length,
        newestInView: !!entry && entry.top < view.bottom && entry.bottom > view.top,
        newestTailBelowView: !!entry && entry.bottom > view.bottom,
    };
})()"#;

#[derive(serde::Deserialize)]
struct StoryLogScroll {
    overflows: bool,
    #[serde(rename = "bottomGap")]
    bottom_gap: f64,
    #[serde(rename = "scrollTop")]
    scroll_top: f64,
    entries: f64,
    #[serde(rename = "newestInView")]
    newest_in_view: bool,
    #[serde(rename = "newestTailBelowView")]
    newest_tail_below_view: bool,
}

async fn read_story_log_scroll(page: &playwright_rs::Page) -> StoryLogScroll {
    page.evaluate::<(), StoryLogScroll>(STORY_LOG_SCROLL_PROBE, None)
        .await
        .unwrap()
}

async fn scroll_story_log_to_bottom(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        "(() => { const log = document.getElementById('story-log'); log.scrollTop = log.scrollHeight; })()",
        None,
    )
    .await
    .unwrap();
}

async fn scroll_story_log_to_top(page: &playwright_rs::Page) {
    page.evaluate::<(), ()>(
        "(() => { const log = document.getElementById('story-log'); log.scrollTop = 0; })()",
        None,
    )
    .await
    .unwrap();
}

async fn wait_for_story_log_entries(page: &playwright_rs::Page, expected: f64) {
    let rendered = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(50),
        || async {
            page.evaluate::<(), f64>(
                "(() => document.querySelectorAll('#story-log .log-entry').length)()",
                None,
            )
            .await
            .unwrap_or(0.0)
                >= expected
        },
    )
    .await;
    assert!(rendered, "the load must render {expected} entries");
}

// [docs/specs/browser_story_log.md] SCENARIO: 30.20
async fn check_load_that_appends_an_entry_follows_the_bottom(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let story = stub.story_log_handle();
    scroll_story_log_to_bottom(&page).await;
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the follow check"
    );
    assert!(
        before.bottom_gap <= 8.0,
        "the test must start with the log at its bottom, gap {} px",
        before.bottom_gap
    );

    story.append_narration("A new dawn breaks over the courtyard.");
    load_screen_now(&page).await;
    wait_for_story_log_entries(&page, before.entries + 1.0).await;

    let after = read_story_log_scroll(&page).await;
    assert!(
        after.bottom_gap <= 8.0,
        "a load that appends an entry must scroll the log to its bottom, gap {} px",
        after.bottom_gap
    );
    assert!(
        after.newest_in_view,
        "the appended entry must be in view after the load"
    );
}

// [docs/specs/browser_story_log.md] SCENARIO: 30.21
async fn check_load_that_appends_an_entry_leaves_a_scrolled_up_log_alone(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let story = stub.story_log_handle();
    scroll_story_log_to_top(&page).await;
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the scroll check"
    );
    assert!(
        before.bottom_gap > 8.0,
        "the test must start with the log scrolled away from its bottom"
    );

    story.append_narration("A new dawn breaks over the courtyard.");
    load_screen_now(&page).await;
    wait_for_story_log_entries(&page, before.entries + 1.0).await;

    let after = read_story_log_scroll(&page).await;
    assert_eq!(
        after.scroll_top, before.scroll_top,
        "a load must not move a log the player scrolled away from its bottom"
    );
    assert!(
        after.newest_tail_below_view,
        "the newest entry must stay below the fold for a scrolled-up log \
                 (scrollTop {} bottomGap {})",
        after.scroll_top, after.bottom_gap
    );
}

// [docs/specs/browser_story_log.md] SCENARIO: 30.23
async fn check_first_load_swap_lands_at_the_logs_bottom(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    let loaded = read_story_log_scroll(&page).await;
    assert!(
        loaded.overflows,
        "the canned log must overflow its container for the follow check"
    );

    let followed = wait_for_condition_async(
        Duration::from_secs(2),
        Duration::from_millis(25),
        || async { read_story_log_scroll(&page).await.bottom_gap <= 8.0 },
    )
    .await;
    let after = read_story_log_scroll(&page).await;
    assert!(
        followed,
        "the first load swap must leave the log at its bottom, gap {} px",
        after.bottom_gap
    );
    assert!(
        after.newest_in_view,
        "the newest entry must be in view after the first load swap"
    );
}

/// A row at the end of the story log that is no `.log-entry`: the story memory line or
/// the pending row.
const END_ROW_PROBE: &str = r#"((selector) => {
    const log = document.getElementById('story-log');
    const line = log.querySelector(selector);
    const entries = log.querySelectorAll('.log-entry');
    const newest = entries[entries.length - 1];
    const view = log.getBoundingClientRect();
    const box = line ? line.getBoundingClientRect() : null;
    return {
        present: !!line,
        last: !!line && log.lastElementChild === line,
        belowNewest: !!box && !!newest && box.top >= newest.getBoundingClientRect().bottom,
        inView: !!box && box.top >= view.top && box.bottom <= view.bottom,
        bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
        entries: entries.length,
    };
})"#;

#[derive(serde::Deserialize)]
struct EndRow {
    present: bool,
    last: bool,
    #[serde(rename = "belowNewest")]
    below_newest: bool,
    #[serde(rename = "inView")]
    in_view: bool,
    #[serde(rename = "bottomGap")]
    bottom_gap: f64,
    entries: f64,
}

async fn read_end_row(page: &playwright_rs::Page, selector: &str) -> EndRow {
    page.evaluate::<String, EndRow>(END_ROW_PROBE, Some(&selector.to_string()))
        .await
        .unwrap()
}

async fn read_story_memory_line(page: &playwright_rs::Page) -> EndRow {
    read_end_row(page, ".story-memory-line").await
}

// The line arrives in a load that adds no entry, after the Narration it stands under,
// so the follow of a new entry alone would leave it below the fold.
// [docs/specs/browser_story_log.md] SCENARIO: 30.27
async fn check_load_that_adds_the_story_memory_line_follows_the_bottom(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    scroll_story_log_to_bottom(&page).await;
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the follow check"
    );
    assert!(
        before.bottom_gap <= 8.0,
        "the test must start with the log at its bottom, gap {} px",
        before.bottom_gap
    );

    stub.status_handle()
        .set(StubStatus::Step(Step::WritingStoryMemory));
    load_screen_now(&page).await;
    let followed = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(25),
        || async {
            let line = read_story_memory_line(&page).await;
            line.present && line.bottom_gap <= 8.0
        },
    )
    .await;
    let shown = read_story_memory_line(&page).await;
    assert!(
        followed,
        "the load must show the line with the log at its bottom, present {} gap {} px",
        shown.present, shown.bottom_gap
    );
    assert!(shown.last, "the line is the last element of the story log");
    assert!(shown.below_newest, "the line stands below the newest entry");
    assert!(shown.in_view, "the line is in view");
    assert_eq!(
        shown.entries, before.entries,
        "the line adds no entry to the log"
    );

    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;
    let left = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(25),
        || async { !read_story_memory_line(&page).await.present },
    )
    .await;
    assert!(left, "an idle Game shows no story memory line");
    assert_eq!(
        read_story_memory_line(&page).await.entries,
        before.entries,
        "the log keeps the entries it showed before"
    );
}

// The pending row arrives in the load that shows the accepted send, and it adds no
// entry, so the follow of a new entry alone would leave it below the fold.
// [docs/specs/browser_story_log.md] SCENARIO: 30.35
async fn check_load_that_adds_the_pending_row_follows_the_bottom(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    scroll_story_log_to_bottom(&page).await;
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the follow check"
    );
    assert!(
        before.bottom_gap <= 8.0,
        "the test must start with the log at its bottom, gap {} px",
        before.bottom_gap
    );

    fill_command_input(&page, "look at the door").await;
    page.locator("#submit-btn").await.click(None).await.unwrap();
    let followed = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(25),
        || async {
            let row = read_end_row(&page, "#pending-turn").await;
            row.present && row.bottom_gap <= 8.0
        },
    )
    .await;
    let shown = read_end_row(&page, "#pending-turn").await;
    assert!(
        followed,
        "the load must show the pending row with the log at its bottom, present {} gap {} px",
        shown.present, shown.bottom_gap
    );
    assert!(
        shown.last,
        "the pending row is the last element of the story log"
    );
    assert!(
        shown.below_newest,
        "the pending row stands below the newest entry"
    );
    assert!(shown.in_view, "the pending row is in view");
    assert_eq!(
        shown.entries, before.entries,
        "the pending row adds no entry to the log"
    );

    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;
}

const AUTHOR_IMAGES_PROBE: &str = r#"(() => {
    const block = document.querySelector('#story-log .world-description');
    const blockText = block && block.querySelector('.world-description-text');
    const blockImage = blockText && blockText.querySelector('img');
    const text = document.querySelector('#entry-1 .text');
    const image = text && text.querySelector('img');
    const rootFont = parseFloat(getComputedStyle(document.documentElement).fontSize);
    const ready = !!(blockImage && blockImage.complete && blockImage.naturalWidth
        && image && image.complete && image.naturalWidth);
    if (!ready) return { ready: false, block_open: false, block_width_gap: -1,
        width_gap: -1, height: 0, limit: 0, shape_kept: false };
    const box = image.getBoundingClientRect();
    const ratio = image.naturalWidth / image.naturalHeight;
    return {
        ready,
        block_open: block.open,
        block_width_gap: Math.abs(blockText.clientWidth - blockImage.getBoundingClientRect().width),
        width_gap: Math.abs(text.getBoundingClientRect().width - box.width),
        height: box.height,
        limit: 28 * rootFont,
        shape_kept: ['contain', 'scale-down'].includes(getComputedStyle(image).objectFit)
            || Math.abs(box.width / box.height - ratio) < 0.01,
    };
})()"#;

#[derive(serde::Deserialize)]
struct AuthorImages {
    ready: bool,
    block_open: bool,
    block_width_gap: f64,
    width_gap: f64,
    height: f64,
    limit: f64,
    shape_kept: bool,
}

async fn read_author_images(page: &playwright_rs::Page) -> AuthorImages {
    page.evaluate::<(), AuthorImages>(AUTHOR_IMAGES_PROBE, None)
        .await
        .unwrap()
}

// The size is DOM layout, which no HTTP test sees.
// [docs/specs/browser_story_log.md] SCENARIO: 30.28
async fn check_author_images_fill_the_column_under_the_height_limit(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.story_log_handle().set_author_images(true);
    load_screen_now(&page).await;
    let loaded = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(50),
        || async { read_author_images(&page).await.ready },
    )
    .await;
    assert!(loaded, "the load must show both images");

    let images = read_author_images(&page).await;
    assert!(images.block_open, "the World description block is open");
    assert!(
        images.block_width_gap <= 1.0,
        "the description image is as wide as its text, gap {} px",
        images.block_width_gap
    );
    assert!(
        images.width_gap <= 1.0,
        "the opening image is as wide as its text, gap {} px",
        images.width_gap
    );
    assert!(
        images.height <= images.limit + 0.5,
        "the opening image stays under the height limit: {} px over {} px",
        images.height,
        images.limit
    );
    assert!(
        images.shape_kept,
        "the opening image keeps the shape of the picture"
    );
}

const SLOW_IMAGE_PROBE: &str = r#"(() => {
    const log = document.getElementById('story-log');
    const picture = log.querySelector('img[src="/slow-image.png"]');
    const entry = picture ? picture.closest('.log-entry') : null;
    return {
        rendered: !!picture,
        loaded: !!picture && picture.complete && picture.naturalWidth > 0,
        height: picture ? picture.getBoundingClientRect().height : 0,
        entryId: entry ? Number(entry.dataset.id) : 0,
        overflows: log.scrollHeight > log.clientHeight,
        scrollTop: log.scrollTop,
        bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
    };
})()"#;

#[derive(serde::Deserialize)]
struct SlowImage {
    rendered: bool,
    loaded: bool,
    height: f64,
    #[serde(rename = "entryId")]
    entry_id: f64,
    overflows: bool,
    #[serde(rename = "scrollTop")]
    scroll_top: f64,
    #[serde(rename = "bottomGap")]
    bottom_gap: f64,
}

async fn read_slow_image(page: &playwright_rs::Page) -> SlowImage {
    page.evaluate::<(), SlowImage>(SLOW_IMAGE_PROBE, None)
        .await
        .unwrap()
}

/// Every check starts on a Game whose log the page already loaded, so it leaves the Game
/// tab and comes back: the cleared screen makes the next load the first view of the Game.
async fn load_the_first_screen_of_the_game(page: &playwright_rs::Page) {
    open_section(page, "games", ".games-panel").await;
    open_section(page, "game", "#story-log").await;
}

/// A follow that a retry or a later frame makes comes after the picture's own event, so a
/// check that reads the position again waits past those frames.
async fn wait_two_frames(page: &playwright_rs::Page) {
    page.evaluate::<(), bool>(
        "() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve(true))))",
        None,
    )
    .await
    .unwrap();
}

/// The first load's follow writes the bottom and retries each frame until the log can
/// scroll, so a check that scrolls the log itself waits for that write to have happened:
/// an overflowing log at its bottom has no retry left.
async fn wait_for_the_logs_bottom(page: &playwright_rs::Page, why: &str) {
    let at_bottom = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(25),
        || async {
            let shown = read_slow_image(page).await;
            shown.overflows && shown.bottom_gap <= 8.0
        },
    )
    .await;
    let shown = read_slow_image(page).await;
    assert!(
        at_bottom,
        "{why}, overflowing {} with gap {} px",
        shown.overflows, shown.bottom_gap
    );
}

/// The stub holds the picture back, so this waits for the state a check acts in: the
/// Message that holds the picture is rendered and the picture has not grown the log.
async fn wait_for_pending_slow_image(page: &playwright_rs::Page) -> SlowImage {
    let pending = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(25),
        || async {
            let shown = read_slow_image(page).await;
            shown.rendered && !shown.loaded
        },
    )
    .await;
    let shown = read_slow_image(page).await;
    assert!(
        pending,
        "the load must render the Message holding the slow picture, rendered {} loaded {}",
        shown.rendered, shown.loaded
    );
    assert!(
        shown.height < 30.0,
        "a picture that the browser still fetches has no height yet, height {} px",
        shown.height
    );
    shown
}

const SLOW_IMAGE_LOAD_RECORDER: &str = r#"(() => {
    window.__slowImageLoadReadings = [];
    document.addEventListener('load', (evt) => {
        const log = document.getElementById('story-log');
        if (!(evt.target instanceof HTMLImageElement)) return;
        if (!log || !log.contains(evt.target)) return;
        const view = log.getBoundingClientRect();
        const box = evt.target.getBoundingClientRect();
        window.__slowImageLoadReadings.push({
            scrollTop: log.scrollTop,
            bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
            pictureInView: box.top < view.bottom && box.bottom > view.top,
        });
    }, true);
    return true;
})()"#;

#[derive(serde::Deserialize)]
struct SlowImageLoadReading {
    #[serde(rename = "scrollTop")]
    scroll_top: f64,
    #[serde(rename = "bottomGap")]
    bottom_gap: f64,
    #[serde(rename = "pictureInView")]
    picture_in_view: bool,
}

async fn install_slow_image_load_recorder(page: &playwright_rs::Page) {
    page.evaluate::<(), bool>(SLOW_IMAGE_LOAD_RECORDER, None)
        .await
        .unwrap();
}

/// The recorder is registered on the page after the story-log script, so it reads the
/// position in the picture's own load event once the page's follow has run. A reading
/// taken after the event could miss a follow that it made.
async fn wait_for_slow_image_load_reading(page: &playwright_rs::Page) -> SlowImageLoadReading {
    let recorded = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(25),
        || async {
            !page
                .evaluate::<(), Vec<SlowImageLoadReading>>(
                    "(() => window.__slowImageLoadReadings)()",
                    None,
                )
                .await
                .unwrap_or_default()
                .is_empty()
        },
    )
    .await;
    assert!(recorded, "the picture's load event must reach the page");
    let mut readings = page
        .evaluate::<(), Vec<SlowImageLoadReading>>("(() => window.__slowImageLoadReadings)()", None)
        .await
        .unwrap();
    readings.remove(0)
}

/// A follow of an arriving picture is a write of `scrollTop` from the picture's load
/// event; scrolling sets its own event in the same frame.
async fn scroll_story_log_and_settle(page: &playwright_rs::Page, to_bottom: bool) {
    page.evaluate::<bool, bool>(
        r#"(toBottom) => new Promise((resolve) => {
            const log = document.getElementById('story-log');
            log.scrollTop = toBottom ? log.scrollHeight : 0;
            requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
        })"#,
        Some(&to_bottom),
    )
    .await
    .unwrap();
}

// A stored picture has no size of its own, so the first load that shows it leaves the log
// short until it arrives.
// [docs/specs/browser_story_log.md] SCENARIO: 30.29
async fn check_the_first_load_picture_arrives_with_the_log_at_its_bottom(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let story = stub.story_log_handle();
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the follow check"
    );

    story.show_a_slow_picture_in_the_opening();
    load_the_first_screen_of_the_game(&page).await;

    let pending = wait_for_pending_slow_image(&page).await;
    assert_eq!(
        pending.entry_id, 1.0,
        "the first load must show the picture in the opening Narration"
    );
    wait_for_the_logs_bottom(
        &page,
        "the first load must leave the log at its bottom before the picture arrives",
    )
    .await;

    story.release_slow_image();
    let followed = wait_for_condition_async(
        Duration::from_secs(8),
        Duration::from_millis(25),
        || async {
            let shown = read_slow_image(&page).await;
            shown.loaded && shown.height > 100.0 && shown.bottom_gap <= 8.0
        },
    )
    .await;
    let after = read_slow_image(&page).await;
    assert!(
        after.height > 100.0,
        "the picture must grow the log, height {} px",
        after.height
    );
    assert!(
        followed,
        "the log must end at its bottom once the opening Narration's picture loaded, gap {} px",
        after.bottom_gap
    );
    assert!(
        read_story_log_scroll(&page).await.newest_in_view,
        "the Message that holds the picture must be in view"
    );
}

// [docs/specs/browser_story_log.md] SCENARIO: 30.30
async fn check_the_first_load_picture_leaves_a_scrolled_up_log_alone(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let story = stub.story_log_handle();
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the scroll check"
    );

    story.show_a_slow_picture_in_the_opening();
    load_the_first_screen_of_the_game(&page).await;
    wait_for_pending_slow_image(&page).await;
    wait_for_the_logs_bottom(&page, "the first load must end at the log's bottom").await;

    install_slow_image_load_recorder(&page).await;
    scroll_story_log_and_settle(&page, false).await;
    let scrolled = read_story_log_scroll(&page).await;
    assert!(
        scrolled.bottom_gap > 8.0,
        "the test must start with the log scrolled away from its bottom"
    );

    story.release_slow_image();
    let reading = wait_for_slow_image_load_reading(&page).await;
    assert_eq!(
        reading.scroll_top, scrolled.scroll_top,
        "an arriving picture must not move a log the player scrolled away from its bottom"
    );
    assert!(
        reading.bottom_gap > 8.0,
        "the grown picture stays below the fold, gap {} px",
        reading.bottom_gap
    );
    assert!(
        !reading.picture_in_view,
        "the picture that grew the log is below the fold"
    );

    wait_two_frames(&page).await;
    let after = read_slow_image(&page).await;
    assert!(
        after.height > 100.0,
        "the picture must grow the log, height {} px",
        after.height
    );
    assert_eq!(
        after.scroll_top, scrolled.scroll_top,
        "the log keeps its position after the picture's own event"
    );
    assert!(
        after.bottom_gap > 8.0,
        "the grown picture stays below the fold after the next frames, gap {} px",
        after.bottom_gap
    );
}

// [docs/specs/browser_story_log.md] SCENARIO: 30.31
async fn check_the_first_load_picture_keeps_the_position_of_an_open_edit(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let story = stub.story_log_handle();
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the scroll check"
    );

    story.show_a_slow_picture_in_the_opening();
    load_the_first_screen_of_the_game(&page).await;
    wait_for_pending_slow_image(&page).await;

    // The stub shows the opening as the newest Message, so the entry above it is the one
    // the player can put in edit, and an edit that opened before the load could not exist.
    page.locator("#entry-2 .edit-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#edit-textarea", Duration::from_millis(500)).await;

    // The draft grows its entry, so the player reads the end of the log again and the
    // draft owns that position.
    install_slow_image_load_recorder(&page).await;
    scroll_story_log_and_settle(&page, true).await;
    let scrolled = read_story_log_scroll(&page).await;
    assert!(
        scrolled.bottom_gap <= 8.0,
        "the test must start with the log at its bottom, gap {} px",
        scrolled.bottom_gap
    );

    story.release_slow_image();
    let reading = wait_for_slow_image_load_reading(&page).await;
    assert_eq!(
        reading.scroll_top, scrolled.scroll_top,
        "an arriving picture must not move a log that an entry in edit owns"
    );
    assert!(
        reading.bottom_gap > 8.0,
        "the picture grew the log below the log's position, gap {} px",
        reading.bottom_gap
    );

    wait_two_frames(&page).await;
    let after = read_slow_image(&page).await;
    assert!(
        after.height > 100.0,
        "the picture must grow the log, height {} px",
        after.height
    );
    assert_eq!(
        after.scroll_top, scrolled.scroll_top,
        "the log keeps the position of an entry in edit after the picture's own event"
    );
    assert!(
        after.bottom_gap > 8.0,
        "the grown picture stays below the log's position after the next frames, gap {} px",
        after.bottom_gap
    );

    let still_editing = page
        .evaluate::<(), bool>(
            "(() => document.getElementById('edit-textarea') !== null)()",
            None,
        )
        .await
        .unwrap();
    assert!(
        still_editing,
        "the entry stays in edit while the picture arrives"
    );
}

// A player who scrolls up and comes back to the end pins the log there, so the picture that
// arrives next keeps it at its end.
// [docs/specs/browser_story_log.md] SCENARIO: 30.32
async fn check_the_first_load_picture_after_a_return_to_the_bottom_ends_at_the_logs_bottom(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let story = stub.story_log_handle();
    let before = read_story_log_scroll(&page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the follow check"
    );

    story.show_a_slow_picture_in_the_opening();
    load_the_first_screen_of_the_game(&page).await;
    wait_for_pending_slow_image(&page).await;
    wait_for_the_logs_bottom(&page, "the first load must end at the log's bottom").await;

    scroll_story_log_and_settle(&page, false).await;
    let scrolled_up = read_story_log_scroll(&page).await;
    assert!(
        scrolled_up.bottom_gap > 8.0,
        "the test must start with the log scrolled away from its bottom"
    );
    scroll_story_log_and_settle(&page, true).await;
    let back_at_the_bottom = read_story_log_scroll(&page).await;
    assert!(
        back_at_the_bottom.bottom_gap <= 8.0,
        "the test must return the log to its bottom, gap {} px",
        back_at_the_bottom.bottom_gap
    );

    install_slow_image_load_recorder(&page).await;
    story.release_slow_image();
    wait_for_slow_image_load_reading(&page).await;

    wait_two_frames(&page).await;
    let after = read_slow_image(&page).await;
    assert!(
        after.height > 100.0,
        "the picture must grow the log, height {} px",
        after.height
    );
    assert!(
        after.bottom_gap <= 8.0,
        "an arriving picture leaves a log that the player returned to its bottom at its \
         bottom, gap {} px",
        after.bottom_gap
    );
    assert!(
        read_story_log_scroll(&page).await.newest_in_view,
        "the Message that holds the picture is in view"
    );
}

/// The log after a load grew the newest Message in the entry it holds. `followed` is the
/// position that the follow of the first load wrote, which is no longer the end of the log.
struct GrownLog {
    followed_scroll_top: f64,
    grown: StoryLogScroll,
}

/// Loads the first screen of a Game whose opening holds a picture that the browser still
/// fetches, and then grows the newest Message's text with a load that adds no entry, so no
/// follow moves the log.
async fn load_a_log_that_grows_under_its_follow(
    page: &playwright_rs::Page,
    stub: &StubServer,
) -> GrownLog {
    let story = stub.story_log_handle();
    let before = read_story_log_scroll(page).await;
    assert!(
        before.overflows,
        "the canned log must overflow its container for the picture check"
    );

    story.show_a_slow_picture_in_the_opening();
    load_the_first_screen_of_the_game(page).await;
    wait_for_pending_slow_image(page).await;
    wait_for_the_logs_bottom(page, "the first load must end at the log's bottom").await;
    let followed = read_story_log_scroll(page).await;

    story.append_to_newest(LONGER_LAST_ENTRY_TEXT);
    load_screen_now(page).await;
    let grown = read_story_log_scroll(page).await;
    assert_eq!(
        grown.entries, followed.entries,
        "the load must add no entry, so no follow moves the log"
    );
    assert!(
        grown.bottom_gap > 8.0,
        "the load must grow the log past the position the player reads, gap {} px",
        grown.bottom_gap
    );
    assert_eq!(
        grown.scroll_top, followed.scroll_top,
        "the load must leave the log where the player reads it"
    );
    GrownLog {
        followed_scroll_top: followed.scroll_top,
        grown,
    }
}

/// Scrolls #story-log to a scroll position, past the frames that its scroll event needs.
async fn scroll_story_log_to_position(page: &playwright_rs::Page, position: f64) {
    page.evaluate::<f64, bool>(
        r#"(position) => new Promise((resolve) => {
            const log = document.getElementById('story-log');
            log.scrollTop = position;
            requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
        })"#,
        Some(&position),
    )
    .await
    .unwrap();
}

// A load that grows the log without adding an entry leaves no follow behind, so the pin of the
// follow before it does not hold the new end of the log. A picture that arrives next stays
// where the player reads.
// [docs/specs/browser_story_log.md] SCENARIO: 30.33
async fn check_the_picture_after_a_load_that_grows_the_last_entry_leaves_the_log_alone(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let GrownLog { grown, .. } = load_a_log_that_grows_under_its_follow(&page, &stub).await;

    install_slow_image_load_recorder(&page).await;
    stub.story_log_handle().release_slow_image();
    let reading = wait_for_slow_image_load_reading(&page).await;
    assert_eq!(
        reading.scroll_top, grown.scroll_top,
        "a picture must not move a log that a load grew past its end"
    );
    assert!(
        !reading.picture_in_view,
        "the picture that grew the log stays below the fold"
    );

    wait_two_frames(&page).await;
    let after = read_slow_image(&page).await;
    assert!(
        after.height > 100.0,
        "the picture must grow the log, height {} px",
        after.height
    );
    assert_eq!(
        after.scroll_top, grown.scroll_top,
        "the log keeps its position after the picture's own event"
    );
    assert!(
        after.bottom_gap > 8.0,
        "the grown picture stays below the fold after the next frames, gap {} px",
        after.bottom_gap
    );
}

// The equality that keeps the pin of a follow's own write holds for that write alone. A player
// who scrolls to the position of an old follow later does not pin the log there.
// [docs/specs/browser_story_log.md] SCENARIO: 30.34
async fn check_the_picture_after_a_scroll_to_the_position_of_an_old_follow_leaves_the_log_alone(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let GrownLog {
        followed_scroll_top,
        ..
    } = load_a_log_that_grows_under_its_follow(&page, &stub).await;

    scroll_story_log_to_position(&page, 0.0).await;
    let top = read_story_log_scroll(&page).await;
    assert_eq!(
        top.scroll_top, 0.0,
        "the test must scroll the log away from the position of the follow first"
    );

    scroll_story_log_to_position(&page, followed_scroll_top).await;
    let scrolled = read_story_log_scroll(&page).await;
    assert_eq!(
        scrolled.scroll_top, followed_scroll_top,
        "the test must scroll the log back to the position of the follow"
    );
    assert!(
        scrolled.bottom_gap > 8.0,
        "that position is no longer the end of the grown log, gap {} px",
        scrolled.bottom_gap
    );

    install_slow_image_load_recorder(&page).await;
    stub.story_log_handle().release_slow_image();
    let reading = wait_for_slow_image_load_reading(&page).await;
    assert_eq!(
        reading.scroll_top, scrolled.scroll_top,
        "a scroll to the position of an old follow must not pin the log there"
    );

    wait_two_frames(&page).await;
    let after = read_slow_image(&page).await;
    assert!(
        after.height > 100.0,
        "the picture must grow the log, height {} px",
        after.height
    );
    assert_eq!(
        after.scroll_top, scrolled.scroll_top,
        "the log keeps its position after the picture's own event"
    );
    assert!(
        after.bottom_gap > 8.0,
        "the grown picture stays below the fold after the next frames, gap {} px",
        after.bottom_gap
    );
}

/// Lines that a load adds to the newest Message, so the log grows without a new entry.
const LONGER_LAST_ENTRY_TEXT: &str = "The tavern door swings shut behind you, and the cold of \
    the pass comes with it. The innkeeper looks up from the same clean spot on the bar and \
    says nothing, and the card player folds his hand as though he had lost on purpose. Above \
    the village the bell rings once more, and this time every lamp in the room leans with it.";

#[tokio::test]
async fn run_story_log_checks() {
    let mut runner = StubRunner::launch().await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_text_selection_survives_the_load,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_entry_focus_survives_the_load,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_story_log_is_keyboard_scrollable,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_load_removal_keeps_the_surviving_entries,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_load_that_appends_an_entry_follows_the_bottom,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_load_that_appends_an_entry_leaves_a_scrolled_up_log_alone,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_first_load_swap_lands_at_the_logs_bottom,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_load_that_adds_the_story_memory_line_follows_the_bottom,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_load_that_adds_the_pending_row_follows_the_bottom,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_author_images_fill_the_column_under_the_height_limit,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_first_load_picture_arrives_with_the_log_at_its_bottom,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_first_load_picture_leaves_a_scrolled_up_log_alone,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_first_load_picture_keeps_the_position_of_an_open_edit,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_first_load_picture_after_a_return_to_the_bottom_ends_at_the_logs_bottom,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_picture_after_a_load_that_grows_the_last_entry_leaves_the_log_alone,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_picture_after_a_scroll_to_the_position_of_an_old_follow_leaves_the_log_alone,
        )
        .await;
    runner.finish().await;
}
