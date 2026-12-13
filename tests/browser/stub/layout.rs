use std::time::Duration;

use chronicler_engine::domain::model::state::generation_status::Step;
use playwright_rs::{EmulateMediaOptions, ForcedColors, Page, Viewport};

use super::support::StubRunner;
use super::*;

#[tokio::test]
async fn run_layout() {
    let mut runner = StubRunner::launch().await;
    runner
        .run(StubActionOutcome::Pending, check_story_log_scrollable)
        .await;
    runner
        .run(StubActionOutcome::Pending, check_no_horizontal_overflow)
        .await;
    runner
        .run_without_convergence(
            "the check appends its own entry to the story log by script",
            StubActionOutcome::Pending,
            check_log_entry_text_wraps_within_bubble,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_command_input_width_is_stable,
        )
        .await;
    runner
        .run(StubActionOutcome::Pending, check_element_positioning)
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_character_portraits_horizontal_layout,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_character_portraits_fixed_width,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_edit_textarea_matches_original_height,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_responsive_layout_under_768px,
        )
        .await;
    runner
        .run(StubActionOutcome::Pending, check_root_design_tokens)
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_every_edit_button_sits_at_the_right_edge_of_its_entry,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_action_row_keeps_its_layout_while_the_button_parts_are_empty,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_room_image_box_holds_its_size_without_the_image,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_header_keeps_one_line_on_a_narrow_screen,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_changing_number_does_not_change_the_width_of_its_text,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_every_action_control_fits_a_tablet_width,
        )
        .await;
    runner
        .run(StubActionOutcome::Pending, check_forced_colors_focus_ring)
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_action_area_makes_room_for_the_inline_error,
        )
        .await;
    runner
        .run_without_convergence(
            "the check writes its own markup into the status display by script",
            StubActionOutcome::Pending,
            check_a_long_status_sentence_clamps_with_a_visible_cut,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_disabled_save_looks_disabled,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_new_game_action_row_stays_inside_the_dialog_with_advanced_open,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_story_text_and_the_world_description_keep_one_reading_measure,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_display_name_placeholder_takes_the_placeholder_colour,
        )
        .await;
    runner.finish().await;
}

/// A line of a Narration and of the World description stays short at a desktop
/// width, so the eye follows it back to the left of the column.
async fn check_the_story_text_and_the_world_description_keep_one_reading_measure(
    page: Page,
    stub: StubServer,
) {
    page.set_viewport_size(Viewport {
        width: 1280,
        height: 800,
    })
    .await
    .unwrap();
    stub.story_log_handle().set_author_images(true);
    load_screen_now(&page).await;

    let (narration, description): (f64, f64) = page
        .evaluate::<(), (f64, f64)>(
            r#"() => {
                    const widthInCharacters = (element) => {
                        const style = getComputedStyle(element);
                        // The width of "0" is `ch`, which `max-width` counts in.
                        const probe = document.createElement('span');
                        probe.style.fontFamily = style.fontFamily;
                        probe.style.fontSize = style.fontSize;
                        probe.style.fontWeight = style.fontWeight;
                        probe.style.position = 'absolute';
                        probe.style.visibility = 'hidden';
                        probe.textContent = '0'.repeat(100);
                        document.body.appendChild(probe);
                        const character = probe.getBoundingClientRect().width / 100;
                        probe.remove();
                        const padding = parseFloat(style.paddingLeft)
                            + parseFloat(style.paddingRight);
                        return (element.getBoundingClientRect().width - padding) / character;
                    };
                    return [
                        widthInCharacters(document.querySelector('.log-entry.narration')),
                        widthInCharacters(document.querySelector('.world-description')),
                    ];
                }"#,
            None,
        )
        .await
        .unwrap();

    assert!(
        narration <= 75.0,
        "a Narration holds at most about 75 characters at 1280 px, it holds {narration}"
    );
    assert!(
        description <= 75.0,
        "the World description holds at most about 75 characters at 1280 px, it holds \
         {description}"
    );
}

/// The browser draws its own placeholder in a colour under 4.5:1, so every
/// placeholder takes the token that clears it.
async fn check_the_display_name_placeholder_takes_the_placeholder_colour(
    page: Page,
    _stub: StubServer,
) {
    open_games_tab(&page).await;
    click_and_settle(&page, "#game-new-open", "#edit-dialog-body").await;

    let (shown, token): (String, String) = page
        .evaluate::<(), (String, String)>(
            r#"() => {
                    const input = document.getElementById('game-settings-name');
                    const probe = document.createElement('span');
                    probe.style.color = getComputedStyle(document.documentElement)
                        .getPropertyValue('--color-text-placeholder');
                    document.body.appendChild(probe);
                    const expected = getComputedStyle(probe).color;
                    probe.remove();
                    return [getComputedStyle(input, '::placeholder').color, expected];
                }"#,
            None,
        )
        .await
        .unwrap();

    assert_eq!(
        shown, token,
        "the Display name placeholder takes --color-text-placeholder"
    );
}

async fn check_story_log_scrollable(page: Page, _stub: StubServer) {
    let overflow_y: String = page
        .evaluate::<(), String>(
            "(() => {
                    const el = document.querySelector('#story-log');
                    return window.getComputedStyle(el).overflowY;
                })()",
            None,
        )
        .await
        .unwrap();

    assert!(
        overflow_y == "auto" || overflow_y == "scroll",
        "Story log should be scrollable"
    );
}

async fn check_no_horizontal_overflow(page: Page, _stub: StubServer) {
    let has_overflow = page
        .evaluate::<(), bool>(
            r#"() => {
                    const body = document.body;
                    const html = document.documentElement;
                    return body.scrollWidth > html.clientWidth || body.clientWidth > html.clientWidth;
                }"#,
            None,
        )
        .await
        .unwrap();

    assert!(!has_overflow, "Page should not have horizontal overflow");
}

async fn check_log_entry_text_wraps_within_bubble(page: Page, _stub: StubServer) {
    let overflows: bool = page
        .evaluate::<(), bool>(
            r#"() => {
                    const storyLog = document.querySelector('#story-log');
                    if (!storyLog) return false;

                    const entry = document.createElement('div');
                    entry.className = 'log-entry narration';
                    entry.innerHTML = '<span class="timestamp">10:43</span>' +
                        '<span class="text"><pre><code>The air at the gates was thick with scent. ' +
                        'The heavy,-ironic scent of history pressed against stone walls. ' +
                        'AVeryLongUnbrokenWordThatWouldNormallyOverflowTheContainerBoundsIfWrappingIsBroken ' +
                        'He ignored the distance in her eyes and the shadows that clung to the threshold.</code></pre></span>';
                    storyLog.appendChild(entry);

                    void entry.offsetHeight;

                    return entry.scrollWidth > entry.clientWidth;
                }"#,
            None,
        )
        .await
        .unwrap();

    assert!(
        !overflows,
        "Log entry with <pre><code> content should not overflow horizontally"
    );
}

async fn check_command_input_width_is_stable(page: Page, stub: StubServer) {
    const MEASURE: &str = r#"() => {
        const input = document.querySelector('#command-form input[name="command"]');
        const button = document.getElementById('submit-btn');
        // A button clips its content and reports no scroll overflow, so the label's
        // own box is measured against the button's content box.
        const style = getComputedStyle(button);
        const contentWidth = button.clientWidth
            - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
        const label = document.createRange();
        label.selectNodeContents(button);
        // A wrapped label keeps every line inside the content box, so the lines are
        // counted by the distinct tops of the text's line boxes. The icon sits at its
        // own top, so only text nodes count.
        const tops = new Set();
        const walker = document.createTreeWalker(button, NodeFilter.SHOW_TEXT);
        for (let node = walker.nextNode(); node; node = walker.nextNode()) {
            if (!node.textContent.trim()) continue;
            const text = document.createRange();
            text.selectNodeContents(node);
            for (const rect of text.getClientRects()) tops.add(Math.round(rect.top));
        }
        const lines = tops.size;
        // The Stop of a single Job takes its own width beside Send, with the gap of the part.
        const stop = document.querySelector('#send-control #stop-btn');
        const stopWidth = stop
            ? stop.getBoundingClientRect().width
                + parseFloat(getComputedStyle(document.getElementById('send-control')).columnGap)
            : 0;
        return [
            input.getBoundingClientRect().width + stopWidth,
            label.getBoundingClientRect().width - contentWidth,
            button.getBoundingClientRect().width,
            button.innerText.trim(),
            lines,
        ];
    }"#;
    wait_for_screen_current(&page).await;
    let idle: (f64, f64, f64, String, u32) = page
        .evaluate::<(), (f64, f64, f64, String, u32)>(MEASURE, None)
        .await
        .unwrap();
    assert_eq!(
        idle.3, "Continue",
        "an idle Game with an empty Action input labels the button Continue"
    );

    for (step, label) in [(Step::Narrating, "Generating…")] {
        stub.status_handle().set(StubStatus::Step(step));
        ask_once(&page).await;
        let busy: (f64, f64, f64, String, u32) = page
            .evaluate::<(), (f64, f64, f64, String, u32)>(MEASURE, None)
            .await
            .unwrap();
        assert_eq!(
            busy.3, label,
            "a Job at this step makes the server render its busy label"
        );
        assert!(
            (idle.0 - busy.0).abs() < 0.5,
            "the command input gives up only the width of Stop while the button reads {label} \
             (idle {} against busy {} with the width of Stop)",
            idle.0,
            busy.0
        );
        assert!(
            busy.1 <= 0.5,
            "the {label} label must fit the width of the button (overflows by {}px, button {}px)",
            busy.1,
            busy.2
        );
        assert_eq!(
            busy.4, 1,
            "the {label} label must stay on one line (button {}px)",
            busy.2
        );
    }

    stub.status_handle().set(StubStatus::Idle);
    ask_once(&page).await;
}

async fn check_element_positioning(page: Page, _stub: StubServer) {
    let header_top = page
        .evaluate::<(), f64>(
            "document.querySelector('.header')?.getBoundingClientRect().top || -1",
            None,
        )
        .await
        .unwrap();
    let story_log_top = page
        .evaluate::<(), f64>(
            "document.querySelector('#story-log')?.getBoundingClientRect().top || -1",
            None,
        )
        .await
        .unwrap();
    let action_area_top = page
        .evaluate::<(), f64>(
            "document.querySelector('.action-area')?.getBoundingClientRect().top || -1",
            None,
        )
        .await
        .unwrap();

    assert!(
        story_log_top > header_top,
        "Story log should be below header"
    );
    assert!(
        action_area_top > story_log_top,
        "Action area should be below story log"
    );
}

async fn check_character_portraits_horizontal_layout(page: Page, _stub: StubServer) {
    let flex_wrap: String = page
        .evaluate::<(), String>(
            r#"(() => {
                    const el = document.querySelector('.character-portraits');
                    if (!el) return 'no-element';
                    return window.getComputedStyle(el).flexWrap;
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        flex_wrap, "nowrap",
        "Character portraits should have flex-wrap: nowrap"
    );

    let overflow_x: String = page
        .evaluate::<(), String>(
            r#"(() => {
                    const el = document.querySelector('.character-portraits');
                    if (!el) return 'no-element';
                    return window.getComputedStyle(el).overflowX;
                })()"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        overflow_x, "auto",
        "Character portraits should have overflow-x: auto"
    );
}

async fn check_character_portraits_fixed_width(page: Page, _stub: StubServer) {
    let width: f64 = page
        .evaluate::<(), f64>(
            r#"(() => {
                    const el = document.querySelector('.image-container.character-portrait img');
                    if (!el) return 0;
                    const rect = el.getBoundingClientRect();
                    return rect.width;
                })()"#,
            None,
        )
        .await
        .unwrap();

    assert!(
        width > 50.0 && width < 120.0,
        "Character portrait should have fixed width around 80px, got {width}"
    );
}

#[derive(serde::Deserialize)]
struct EditTextareaBox {
    height: f64,
    #[serde(rename = "maxHeight")]
    max_height: String,
}

async fn read_edit_textarea_box(page: &Page) -> EditTextareaBox {
    page.evaluate::<(), EditTextareaBox>(
        r#"(() => {
                const textarea = document.querySelector('#edit-textarea');
                if (!textarea) return { height: -1, maxHeight: '' };
                void textarea.offsetHeight;
                return {
                    height: textarea.getBoundingClientRect().height,
                    maxHeight: getComputedStyle(textarea).maxHeight,
                };
            })()"#,
        None,
    )
    .await
    .unwrap()
}

async fn check_edit_textarea_matches_original_height(page: Page, _stub: StubServer) {
    let original_height: f64 = page
        .evaluate::<(), f64>(
            r#"(() => {
                    const text = document.querySelector('.log-entry .text');
                    if (!text) return -1;
                    const rect = text.getBoundingClientRect();
                    return rect.height;
                })()"#,
            None,
        )
        .await
        .unwrap();

    assert!(
        original_height > 0.0,
        "Original text should have a valid height"
    );

    page.evaluate::<(), bool>(
        r#"(() => {
                const entry = document.querySelector('.log-entry');
                const btn = entry?.querySelector('.edit-btn');
                if (btn) { btn.click(); return true; }
                return false;
            })()"#,
        None,
    )
    .await
    .unwrap();

    wait_until_visible(&page, "#edit-textarea", Duration::from_millis(500)).await;

    let textarea = read_edit_textarea_box(&page).await;
    assert!(textarea.height > 0.0, "Textarea should have a valid height");

    let cap = textarea
        .max_height
        .strip_suffix("px")
        .and_then(|value| value.parse::<f64>().ok())
        .expect("`#edit-textarea` must cap its height in px");
    let expected_height = original_height.min(cap);

    assert!(
        textarea.height >= expected_height,
        "Textarea height ({}) should not be smaller than the entry text height ({expected_height})",
        textarea.height
    );
    assert!(
        textarea.height <= expected_height * 2.0 + 20.0,
        "Textarea height ({}) should not be drastically larger than the entry text height ({expected_height})",
        textarea.height
    );
}

async fn check_responsive_layout_under_768px(page: Page, _stub: StubServer) {
    page.set_viewport_size(Viewport {
        width: 500,
        height: 800,
    })
    .await
    .unwrap();

    // Reflow is async at the new viewport.
    let flex_direction = wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(50),
        || async {
            page.evaluate::<(), String>(
                r#"(() => {
                        const el = document.querySelector('.main-container');
                        if (!el) return '';
                        return window.getComputedStyle(el).flexDirection;
                    })()"#,
                None,
            )
            .await
            .unwrap_or_default()
                == "column"
        },
    )
    .await;

    assert!(
        flex_direction,
        "At <768px viewport, .main-container should switch to flex-direction: column (responsive @media rule)"
    );
}

async fn check_root_design_tokens(page: Page, _stub: StubServer) {
    let covered: usize = page
        .evaluate::<(), usize>(
            r#"(() => {
                    const root = window.getComputedStyle(document.documentElement);
                    const prefixes = [
                        '--color-bg-',
                        '--color-text-',
                        '--color-accent-',
                        '--color-button-',
                        '--color-log-',
                        '--font-',
                    ];
                    return prefixes.filter(p => {
                        const vars = Array.from(document.styleSheets)
                            .flatMap(s => {
                                try {
                                    return Array.from(s.cssRules);
                                } catch (_) {
                                    return [];
                                }
                            })
                            .filter(r => r.type === CSSRule.STYLE_RULE && r.selectorText === ':root')
                            .flatMap(r => Array.from(r.style))
                            .filter(name => name.startsWith(p));
                        return vars.length > 0 || root.getPropertyValue(p + '-primary') !== '';
                    }).length;
                })()"#,
            None,
        )
        .await
        .unwrap();

    assert!(
        covered >= 5,
        "CSS :root should define variables in at least 5 of 6 core areas, only {covered}/6 found"
    );
}

/// The forced-colors rule in `assets/styles.css` restores the focus ring that
/// the field's `outline: none` reset removes.
async fn check_forced_colors_focus_ring(page: Page, _stub: StubServer) {
    page.emulate_media(Some(
        EmulateMediaOptions::builder()
            .forced_colors(ForcedColors::Active)
            .build(),
    ))
    .await
    .expect("Failed to emulate forced colors");

    // `:focus-visible` matches a keyboard focus, not a programmatic one, so the
    // input has to be reached with real key input. The tab bound is loose: a
    // control added to the shipped story-log template shifts `#command-input`.
    let mut reached = false;
    for _ in 0..30 {
        page.keyboard().press("Tab", None).await.unwrap();
        let active: String = page
            .evaluate::<(), String>("() => document.activeElement.id", None)
            .await
            .unwrap_or_default();
        if active == "command-input" {
            reached = true;
            break;
        }
    }
    assert!(reached, "Tab must reach #command-input");

    let ring: bool = page
        .evaluate::<(), bool>(
            r#"() => {
                    const input = document.getElementById('command-input');
                    const s = window.getComputedStyle(input);
                    return s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0;
                }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        ring,
        "forced colors must restore a visible focus ring on the command input"
    );
}

/// A silently hidden tail reads as the end of the sentence.
async fn check_a_long_status_sentence_clamps_with_a_visible_cut(page: Page, _stub: StubServer) {
    let (
        line_clamp,
        text_align,
        box_height,
        lines_needed,
        line_height,
        toggle_width,
        toggle_height,
        toggle_off_column,
        toggle_focused,
    ): (String, String, f64, f64, f64, f64, f64, f64, bool) = page
        .evaluate::<(), (String, String, f64, f64, f64, f64, f64, f64, bool)>(
            r#"() => {
                    const display = document.getElementById('status-display');
                    if (!display) return ['', '', 0, 0, 0, 0, 0, 0, false];
                    display.innerHTML =
                        '<div class="error-disclosure">' +
                        '<span class="error-disclosure-message">' +
                        '<span class="error-disclosure-text">' +
                        'The language model could not be reached, and the retry after the ' +
                        'connection came back did not answer either, so the turn you sent was ' +
                        'never narrated and nothing in this game has moved on from it.' +
                        '</span></span>' +
                        '<button type="button" class="error-details-toggle" ' +
                        'aria-expanded="false" aria-controls="layout-status-popover">' +
                        'Details</button>' +
                        '<div class="error-detail-popover" id="layout-status-popover" hidden>' +
                        '</div></div>';
                    const text = display.querySelector('.error-disclosure-text');
                    const toggle = display.querySelector('.error-details-toggle');
                    if (!text || !toggle) return ['', '', 0, 0, 0, 0, 0, 0, false];
                    const style = getComputedStyle(text);
                    // The clamp fragments the text it cuts, so the height the
                    // sentence really needs is measured off a clone of it.
                    const unclamped = document.createElement('div');
                    unclamped.style.cssText =
                        'position:absolute;left:-9999px;top:0;white-space:normal;' +
                        'font-size:' + style.fontSize + ';font-family:' + style.fontFamily +
                        ';line-height:' + style.lineHeight + ';width:' + text.clientWidth +
                        'px;';
                    unclamped.textContent = text.textContent;
                    document.body.appendChild(unclamped);
                    const needed = unclamped.getBoundingClientRect().height;
                    unclamped.remove();
                    toggle.focus();
                    return [
                        style.webkitLineClamp || style.getPropertyValue('-webkit-line-clamp'),
                        style.textAlign,
                        text.getBoundingClientRect().height,
                        needed,
                        parseFloat(style.lineHeight),
                        toggle.getBoundingClientRect().width,
                        toggle.getBoundingClientRect().height,
                        toggle.getBoundingClientRect().right -
                            display.getBoundingClientRect().right,
                        document.activeElement === toggle,
                    ];
                }"#,
            None,
        )
        .await
        .unwrap();

    assert_eq!(
        line_clamp, "2",
        "the status column must clamp a long sentence to two lines"
    );
    assert_eq!(
        text_align, "left",
        "the clamp draws its ellipsis only for left-aligned text, so the failure line \
         must not inherit the column's own right alignment"
    );
    assert!(
        box_height <= 2.0 * line_height + 1.0,
        "the clamp must draw two lines and no more ({box_height}px against {line_height}px a line)"
    );
    assert!(
        lines_needed > box_height + 1.0,
        "the sentence must need more lines than the clamp draws for this check to mean \
         anything ({lines_needed}px of text in {box_height}px)"
    );
    assert!(
        toggle_width > 0.0 && toggle_height > 0.0,
        "the clamp must not collapse the Details control ({toggle_width}x{toggle_height})"
    );
    assert!(
        toggle_off_column <= 2.0,
        "the Details control must stay inside the status column (off by {toggle_off_column}px)"
    );
    assert!(
        toggle_focused,
        "the Details control must stay focusable beside the clamped sentence"
    );
}

async fn check_action_area_makes_room_for_the_inline_error(page: Page, _stub: StubServer) {
    let (resting_height, grown_height, command_row_overlap, slot_below_viewport): (
        f64,
        f64,
        f64,
        f64,
    ) = page
        .evaluate::<(), (f64, f64, f64, f64)>(
            r#"() => {
                    const area = document.getElementById('action-area');
                    const input = document.getElementById('command-input');
                    const log = document.getElementById('story-log');
                    const slot = document.querySelector('#command-form [data-error-slot]');
                    if (!area || !input || !log || !slot) return [0, 0, 0, 0];
                    const resting = area.getBoundingClientRect().height;
                    renderInlineError(
                        slot,
                        'The engine is unreachable.',
                        'No response from the server.',
                    );
                    void slot.offsetHeight;
                    return [
                        resting,
                        area.getBoundingClientRect().height,
                        log.getBoundingClientRect().bottom - input.getBoundingClientRect().top,
                        slot.getBoundingClientRect().bottom - window.innerHeight,
                    ];
                }"#,
            None,
        )
        .await
        .unwrap();

    assert!(
        grown_height > resting_height,
        "the action area must grow to hold the inline error, got {grown_height} \
         against a resting {resting_height}"
    );
    assert!(
        command_row_overlap <= 0.0,
        "the command row must stay below the story log (overlap {command_row_overlap}px)"
    );
    assert!(
        slot_below_viewport <= 0.0,
        "the inline error must be fully visible (slot bottom {slot_below_viewport}px past the viewport)"
    );
}

/// Delete and Retrigger come and go with the last entry, so Edit stays at the
/// edge, where a new entry cannot move it.
async fn check_every_edit_button_sits_at_the_right_edge_of_its_entry(
    page: Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    let (gaps, entries_with_delete): (Vec<f64>, usize) = page
        .evaluate::<(), (Vec<f64>, usize)>(
            r#"() => {
                const entries = Array.from(document.querySelectorAll('#story-log .log-entry'))
                    .filter((entry) => entry.querySelector('.edit-btn'));
                const gaps = entries.map((entry) =>
                    entry.querySelector('.message-header').getBoundingClientRect().right
                        - entry.querySelector('.edit-btn').getBoundingClientRect().right);
                const withDelete = entries.filter((entry) => entry.querySelector('.delete-btn')).length;
                return [gaps, withDelete];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        entries_with_delete > 0,
        "the stub story log must hold an entry with a Delete button"
    );
    assert!(
        gaps.iter().all(|gap| gap.abs() < 0.5),
        "every Edit button must end at the right edge of its entry header, got gaps {gaps:?}"
    );
}

/// The button parts are empty before the first load and after a tab change.
async fn check_the_action_row_keeps_its_layout_while_the_button_parts_are_empty(
    page: Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    let (filled, empty): (Vec<f64>, Vec<f64>) = page
        .evaluate::<(), (Vec<f64>, Vec<f64>)>(
            r#"() => {
                const ids = ['command-input', 'send-control', 'autoplay-controls', 'autoplay-form'];
                const measure = () => ids.map((id) => {
                    const rect = document.getElementById(id).getBoundingClientRect();
                    return [rect.x, rect.width];
                }).flat();
                const filled = measure();
                const parts = ['send-control', 'autoplay-controls'].map((id) => document.getElementById(id));
                const children = parts.map((part) => Array.from(part.childNodes));
                parts.forEach((part) => part.replaceChildren());
                const empty = measure();
                parts.forEach((part, i) => part.replaceChildren(...children[i]));
                return [filled, empty];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        filled.iter().zip(&empty).all(|(a, b)| (a - b).abs() < 0.5),
        "the action row must keep each box's place and width while the button parts are empty \
         (x and width of the input, the two parts and the Autoplay form: filled {filled:?}, empty {empty:?})"
    );
}

async fn check_the_room_image_box_holds_its_size_without_the_image(page: Page, _stub: StubServer) {
    wait_for_screen_current(&page).await;
    let (with_image, without_image): (f64, f64) = page
        .evaluate::<(), (f64, f64)>(
            r#"() => {
                const box = document.querySelector('.location-header-bar > .image-container');
                const empty = box.cloneNode(false);
                box.after(empty);
                const sizes = [box.getBoundingClientRect().height, empty.getBoundingClientRect().height];
                empty.remove();
                return sizes;
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        without_image > 0.0,
        "the Room image box must hold its height before the image arrives"
    );
    assert!(
        (with_image - without_image).abs() < 0.5,
        "the Room image must not resize its box (with {with_image}px, without {without_image}px)"
    );
}

async fn check_the_header_keeps_one_line_on_a_narrow_screen(page: Page, _stub: StubServer) {
    page.set_viewport_size(Viewport {
        width: 390,
        height: 844,
    })
    .await
    .unwrap();
    wait_for_screen_current(&page).await;
    let narrow = wait_for_condition_async(
        Duration::from_secs(2),
        Duration::from_millis(50),
        || async {
            page.evaluate::<(), f64>("() => window.innerWidth", None)
                .await
                .unwrap_or_default()
                == 390.0
        },
    )
    .await;
    assert!(narrow, "the viewport must narrow to 390px");
    let (bar_height, header_height, header_width): (f64, f64, f64) = page
        .evaluate::<(), (f64, f64, f64)>(
            r#"() => {
                const name = document.querySelector('.game-name');
                const shown = name.textContent;
                name.textContent = 'A Game name far longer than the width of a phone screen';
                const bar = document.querySelector('.header-bar').getBoundingClientRect();
                const header = document.querySelector('.header').getBoundingClientRect();
                name.textContent = shown;
                return [bar.height, header.height, header.width];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        header_height <= bar_height + 0.5,
        "the header must keep one line inside its bar ({header_height}px in a {bar_height}px bar)"
    );
    assert!(
        header_width <= 390.5,
        "a long Game name must not widen the header past the screen ({header_width}px)"
    );
}

async fn check_a_changing_number_does_not_change_the_width_of_its_text(
    page: Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    let (status_numerals, pager_widths): (String, Vec<f64>) = page
        .evaluate::<(), (String, Vec<f64>)>(
            r#"() => {
                const numerals = getComputedStyle(document.querySelector('.status')).fontVariantNumeric;
                const pager = document.createElement('nav');
                pager.className = 'games-pager';
                const position = document.createElement('span');
                position.className = 'games-page-position';
                pager.append(position);
                document.body.append(pager);
                const widths = ['Page 1 of 2', 'Page 8 of 12', 'Page 10 of 12'].map((text) => {
                    position.textContent = text;
                    return position.getBoundingClientRect().width;
                });
                pager.remove();
                return [numerals, widths];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        status_numerals, "tabular-nums",
        "the status line must draw its digits at one width"
    );
    assert!(
        pager_widths
            .iter()
            .all(|width| (width - pager_widths[0]).abs() < 0.5),
        "the Games page position must keep its width as the page number changes, got {pager_widths:?}"
    );
}

/// At this width the action area does not fit on one row. Autoplay running
/// swaps the Send and Autoplay buttons for one wider Stop button.
async fn check_every_action_control_fits_a_tablet_width(page: Page, _stub: StubServer) {
    page.set_viewport_size(Viewport {
        width: 600,
        height: 900,
    })
    .await
    .unwrap();
    wait_for_screen_current(&page).await;
    let narrow = wait_for_condition_async(
        Duration::from_secs(2),
        Duration::from_millis(50),
        || async {
            page.evaluate::<(), f64>("() => window.innerWidth", None)
                .await
                .unwrap_or_default()
                == 600.0
        },
    )
    .await;
    assert!(narrow, "the viewport must narrow to 600px");
    let cut: Vec<String> = page
        .evaluate::<(), Vec<String>>(
            r#"() => {
                const area = document.querySelector('.action-area').getBoundingClientRect();
                const cutControls = (state) => Array.from(
                    document.querySelectorAll('.action-area :is(input, button, .status)'),
                ).filter((control) => control.getClientRects().length > 0)
                    .filter((control) => {
                        const rect = control.getBoundingClientRect();
                        return rect.left < area.left - 0.5 || rect.right > area.right + 0.5;
                    })
                    .map((control) => state + ': ' + (control.id ? '#' + control.id : control.className));
                const idle = cutControls('idle');
                const controls = document.getElementById('autoplay-controls');
                const shown = Array.from(controls.childNodes);
                const stop = document.createElement('button');
                stop.id = 'stop-btn';
                stop.textContent = 'Stop';
                controls.replaceChildren(stop);
                const running = cutControls('Autoplay running');
                controls.replaceChildren(...shown);
                return idle.concat(running);
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        cut.is_empty(),
        "every action control must lie inside the action area at 600px, cut off: {cut:?}"
    );
}

/// The Save of the Game settings, as the engine renders it while a run holds the Game.
async fn check_a_disabled_save_looks_disabled(page: Page, stub: StubServer) {
    stub.games_handle().set_run_held(Some(1));
    open_games_tab(&page).await;
    click_and_settle(&page, "#game-settings-open-1", "#edit-dialog-body").await;
    let look: (bool, String, String) = page
        .evaluate::<(), (bool, String, String)>(
            r#"() => {
                const save = document.querySelector('#edit-dialog .game-settings-form button[type=submit]');
                const style = getComputedStyle(save);
                return [save.disabled, style.opacity, style.cursor];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(look.0, "the Save is disabled while a run holds the Game");
    assert!(
        look.1.parse::<f64>().unwrap_or(1.0) < 1.0,
        "a disabled control is dimmed, and its opacity is {}",
        look.1
    );
    assert_eq!(
        look.2, "not-allowed",
        "a disabled control shows that it takes no click"
    );
}

/// At 1280×800 the Advanced section pushes the New Game form past the bottom of the
/// dialog, so the action row must stay in view while the form scrolls.
async fn check_the_new_game_action_row_stays_inside_the_dialog_with_advanced_open(
    page: Page,
    _stub: StubServer,
) {
    page.set_viewport_size(Viewport {
        width: 1280,
        height: 800,
    })
    .await
    .unwrap();
    wait_for_screen_current(&page).await;
    open_games_tab(&page).await;
    click_and_settle(&page, "#game-new-open", "#edit-dialog-body").await;
    page.locator("#edit-dialog details.game-settings-advanced summary")
        .await
        .click(None)
        .await
        .unwrap();
    let report = page
        .evaluate::<(), serde_json::Value>(
            r#"() => {
                const dialog = document.getElementById('edit-dialog');
                const row = dialog.querySelector('.form-actions');
                const save = row.querySelector('button[type=submit]');
                const padding = parseFloat(getComputedStyle(dialog).paddingBottom);
                dialog.scrollTop = 0;
                const box = dialog.getBoundingClientRect();
                const button = save.getBoundingClientRect();
                const overflowsBy = dialog.scrollHeight - dialog.clientHeight;
                const rowHeight = row.getBoundingClientRect().height;
                dialog.scrollTop = Math.round((dialog.scrollHeight - dialog.clientHeight) / 2);
                const stuck = row.getBoundingClientRect();
                const stuckSave = save.getBoundingClientRect();
                // The row must hide everything that scrolls under it, the padding of the dialog
                // included: a form control that showed there would read as one of the actions.
                const shows = [];
                for (let y = stuckSave.bottom + 2; y < box.bottom - 1; y += 3) {
                    for (const x of [stuck.left + 4, (stuck.left + stuck.right) / 2, stuck.right - 4]) {
                        const at = document.elementFromPoint(x, y);
                        if (!at || !row.contains(at)) {
                            shows.push([Math.round(x), Math.round(y), at ? at.tagName + '.' + (at.className || '') : 'none']);
                        }
                    }
                }
                return {
                    viewport: [window.innerWidth, window.innerHeight],
                    advancedOpen: dialog.querySelector('details.game-settings-advanced').open,
                    label: save.textContent.trim(),
                    insideTop: button.top >= box.top - 0.5,
                    insideBottom: button.bottom <= box.bottom + 0.5,
                    overflowsBy: overflowsBy,
                    rowHeight: rowHeight,
                    padding: padding,
                    midScrollTop: dialog.scrollTop,
                    rowBottom: stuck.bottom,
                    dialogBottom: box.bottom,
                    shows: shows,
                };
            }"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        report["viewport"],
        serde_json::json!([1280, 800]),
        "the check measures the desktop viewport of the ticket"
    );
    assert_eq!(report["label"], "Start New Game");
    assert_eq!(report["advancedOpen"], serde_json::json!(true));
    assert_eq!(
        report["insideTop"],
        serde_json::json!(true),
        "Start New Game is below the top of the dialog: {report}"
    );
    assert_eq!(
        report["insideBottom"],
        serde_json::json!(true),
        "Start New Game is above the bottom of the dialog: {report}"
    );
    let overflows_by = report["overflowsBy"].as_f64().unwrap_or(0.0);
    let row_height = report["rowHeight"].as_f64().unwrap_or(0.0);
    let padding = report["padding"].as_f64().unwrap_or(0.0);
    assert!(
        overflows_by > row_height + padding,
        "the form scrolls past the action row and past the padding of the dialog, so the row \
         sticks at the middle of the scroll: {report}"
    );
    assert!(
        report["midScrollTop"].as_f64().unwrap_or(0.0) > 0.0,
        "the check scrolls the dialog to its middle: {report}"
    );
    let row_bottom = report["rowBottom"].as_f64().unwrap_or(0.0);
    let dialog_bottom = report["dialogBottom"].as_f64().unwrap_or(0.0);
    assert!(
        dialog_bottom - row_bottom <= padding + 1.5,
        "the stuck row ends at the content of the dialog, so nothing but the row and the \
         padding of the dialog is under it: {report}"
    );
    assert_eq!(
        report["shows"],
        serde_json::json!([]),
        "no form content shows below the action row: {report}"
    );
}
