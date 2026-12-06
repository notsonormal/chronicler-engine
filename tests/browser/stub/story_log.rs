use std::time::Duration;

use chronicler_engine::domain::model::state::generation_status::Step;

use super::*;
use super::support::{StubRunner, install_story_load_counter, story_load_count};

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

const STORY_MEMORY_LINE_PROBE: &str = r#"(() => {
    const log = document.getElementById('story-log');
    const line = log.querySelector('.story-memory-line');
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
})()"#;

#[derive(serde::Deserialize)]
struct StoryMemoryLine {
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

async fn read_story_memory_line(page: &playwright_rs::Page) -> StoryMemoryLine {
    page.evaluate::<(), StoryMemoryLine>(STORY_MEMORY_LINE_PROBE, None)
        .await
        .unwrap()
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
            check_author_images_fill_the_column_under_the_height_limit,
        )
        .await;
    runner.finish().await;
}
