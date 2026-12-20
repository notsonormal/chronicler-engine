use std::time::Duration;

use chronicler_engine::domain::model::settings::AppSettings;
use chronicler_engine::domain::model::state::generation_status::{
    GenerationFailure, GenerationFailureKind, Record, Step,
};
use chronicler_engine::error::EngineError;
use playwright_rs::{EmulateMediaOptions, ForcedColors, Page, Viewport};

use super::support::{
    eval_string, measure_action_area, open_settings, wait_for_viewport_width,
    wait_until_dialog_closed, StubRunner, NOTICE,
};
use super::*;

pub(super) async fn run_checks(runner: &mut StubRunner) {
    macro_rules! run_pending {
        ($($check:ident),+ $(,)?) => {
            $(runner.run(StubActionOutcome::Pending, $check).await;)+
        };
    }

    run_pending!(check_story_log_scrollable, check_no_horizontal_overflow,);
    runner
        // the check appends its own entry to the story log by script
        .run_without_convergence(
            StubActionOutcome::Pending,
            check_log_entry_text_wraps_within_bubble,
        )
        .await;
    run_pending!(
        check_command_input_width_is_stable,
        check_element_positioning,
        check_character_portraits_horizontal_layout,
        check_character_portraits_fixed_width,
        check_edit_textarea_matches_original_height,
        check_responsive_layout_under_768px,
        check_root_design_tokens,
        check_every_edit_button_sits_at_the_right_edge_of_its_entry,
        check_the_action_row_keeps_its_layout_while_the_button_parts_are_empty,
        check_the_room_image_box_holds_its_size_without_the_image,
        check_the_header_keeps_one_line_on_a_narrow_screen,
        check_a_changing_number_does_not_change_the_width_of_its_text,
        check_every_action_control_fits_a_tablet_width,
        check_forced_colors_focus_ring,
        check_action_area_makes_room_for_the_inline_error,
    );
    runner
        // the check writes its own markup into the status display by script
        .run_without_convergence(
            StubActionOutcome::Pending,
            check_a_long_status_sentence_clamps_with_a_visible_cut,
        )
        .await;
    run_pending!(
        check_a_disabled_save_looks_disabled,
        check_the_new_game_action_row_stays_inside_the_dialog_with_advanced_open,
        check_the_story_text_and_the_world_description_keep_one_reading_measure,
        check_the_display_name_placeholder_takes_the_placeholder_colour,
        check_generation_error_is_drawn_in_the_error_colour_and_reads_without_details,
        check_the_longest_failure_sentence_of_each_kind_reads_in_full,
        check_the_open_dialog_is_centred_in_the_viewport,
        check_a_long_sentence_without_details_reads_in_full,
        check_the_budget_field_carries_the_visible_label_cycles,
        check_author_images_fill_the_column_under_the_height_limit,
        check_the_story_log_and_the_panel_split_the_width_in_half,
        check_compact_action_bar_fits_desktop_tablet_and_phone,
    );
    runner
        .run(
            StubActionOutcome::Error,
            check_the_notice_toggle_stays_an_inline_control,
        )
        .await;
    run_pending!(
        check_the_save_of_an_edit_looks_disabled_while_the_game_is_busy,
        check_checkboxes_keep_their_checked_fill_in_dialogs_and_world_forms,
    );
}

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
        const sendControl = document.getElementById('send-control');
        const submit = document.getElementById('submit-btn');
        const stop = document.querySelector('#send-control #stop-btn');
        return [
            input.getBoundingClientRect().width,
            sendControl.getBoundingClientRect().width,
            !!submit,
            !!stop,
        ];
    }"#;
    wait_for_screen_current(&page).await;
    let idle: (f64, f64, bool, bool) = page.evaluate::<(), _>(MEASURE, None).await.unwrap();
    assert!(idle.2 && !idle.3, "idle shows #submit-btn and no #stop-btn");

    stub.status_handle().set(StubStatus::Step(Step::Narrating));
    ask_once(&page).await;
    let busy: (f64, f64, bool, bool) = page.evaluate::<(), _>(MEASURE, None).await.unwrap();
    assert!(
        !busy.2 && busy.3,
        "while narrating, #stop-btn replaces #submit-btn"
    );
    assert!(
        (idle.0 - busy.0).abs() < 0.5,
        "the command input keeps the same width when Stop replaces Send (idle {}, busy {})",
        idle.0,
        busy.0
    );
    assert!(
        (idle.1 - busy.1).abs() < 0.5,
        "#send-control keeps the same width when Stop replaces Send (idle {}, busy {})",
        idle.1,
        busy.1
    );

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
    let flex_direction =
        wait_for_condition_async(std::time::Duration::from_secs(2), POLL_INTERVAL, || async {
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
        })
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
                        'never narrated and nothing in this game has moved on from it. ' +
                        'Check the connection in Settings, confirm that the provider host ' +
                        'and API key are still valid, wait a short moment for any temporary ' +
                        'outage on the remote endpoint to clear, and then send the action ' +
                        'again or switch to another configured connection so play can resume ' +
                        'from the same Cycle without losing any story state or pending input.' +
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
                    // The clamp fragments the text it cuts, hiding its full height on the element.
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
        "the status strip must clamp a long sentence to two lines"
    );
    assert_eq!(
        text_align, "left",
        "the clamp draws its ellipsis only for left-aligned text"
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
        "the Details control must stay inside the status strip (off by {toggle_off_column}px)"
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

async fn check_the_action_row_keeps_its_layout_while_the_button_parts_are_empty(
    page: Page,
    _stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    let (filled, empty): (Vec<f64>, Vec<f64>) = page
        .evaluate::<(), (Vec<f64>, Vec<f64>)>(
            r#"() => {
                const ids = ['more-actions-control', 'command-input', 'send-control', 'autoplay-controls'];
                const measure = () => ids.map((id) => {
                    const rect = document.getElementById(id).getBoundingClientRect();
                    return [rect.x, rect.width];
                }).flat();
                const filled = measure();
                const parts = ['more-actions-control', 'send-control', 'autoplay-controls'].map((id) => document.getElementById(id));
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
    let narrow = wait_for_condition_async(Duration::from_secs(2), POLL_INTERVAL, || async {
        page.evaluate::<(), f64>("() => window.innerWidth", None)
            .await
            .unwrap_or_default()
            == 390.0
    })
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

async fn check_every_action_control_fits_a_tablet_width(page: Page, _stub: StubServer) {
    page.set_viewport_size(Viewport {
        width: 600,
        height: 900,
    })
    .await
    .unwrap();
    wait_for_screen_current(&page).await;
    let narrow = wait_for_condition_async(Duration::from_secs(2), POLL_INTERVAL, || async {
        page.evaluate::<(), f64>("() => window.innerWidth", None)
            .await
            .unwrap_or_default()
            == 600.0
    })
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
                stop.dataset.autoplay = '';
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

#[derive(serde::Deserialize)]
struct StatusState {
    #[serde(rename = "textColour")]
    text_colour: String,
    #[serde(rename = "paletteError")]
    palette_error: String,
    fits: bool,
}

/// Measures on the live element instead of an offscreen clone to keep its exact width and font.
const MEASURE_CLAMPED_TEXT: &str = r#"
            const clampedText = (display) => {
                const text = display.querySelector('.error-disclosure-text');
                if (!text) return null;
                const style = getComputedStyle(text);
                const box = text.getBoundingClientRect();
                const measured = {
                    text: text.textContent.trim(),
                    boxHeight: box.height,
                    lineHeight: parseFloat(style.lineHeight),
                    scrollWidth: text.scrollWidth,
                    clientWidth: text.clientWidth,
                    overhang: box.right - display.getBoundingClientRect().right,
                };
                text.setAttribute(
                    'style',
                    'display: block; overflow: visible; max-height: none; -webkit-line-clamp: none;',
                );
                measured.neededHeight = text.getBoundingClientRect().height;
                text.removeAttribute('style');
                return measured;
            };
"#;

async fn read_status_state(page: &Page) -> StatusState {
    let script = r#"() => {
            const display = document.getElementById('status-display');
            const text = display.querySelector('.error-disclosure-message, .status');
            const probe = document.createElement('span');
            probe.style.color = 'var(--color-accent-red)';
            document.body.appendChild(probe);
            const paletteError = getComputedStyle(probe).color;
            probe.remove();
            __MEASURE_CLAMPED_TEXT__
            const measured = clampedText(display);
            let readable = false;
            if (measured) {
                readable =
                    measured.overhang <= 1 &&
                    measured.scrollWidth <= measured.clientWidth + 1 &&
                    measured.neededHeight <= measured.boxHeight + 1;
            }
            return {
                textColour: text ? getComputedStyle(text).color : '',
                paletteError,
                fits: readable,
            };
        }"#
    .replace("__MEASURE_CLAMPED_TEXT__", MEASURE_CLAMPED_TEXT);
    page.evaluate::<(), StatusState>(script.as_str(), None)
        .await
        .unwrap()
}

async fn check_generation_error_is_drawn_in_the_error_colour_and_reads_without_details(
    page: Page,
    stub: StubServer,
) {
    let status = stub.status_handle();
    let ready = read_status_state(&page).await;
    assert_ne!(
        ready.text_colour, ready.palette_error,
        "Ready is not drawn in the error colour"
    );

    status.set(StubStatus::Error(
        GenerationFailureKind::PromptTooLong,
        "narration failed".to_string(),
    ));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            let state = read_status_state(&page).await;
            state.text_colour == state.palette_error
        },)
        .await,
        "a generation error must be drawn in the palette's error colour"
    );

    let error = read_status_state(&page).await;
    assert_ne!(
        error.text_colour, ready.text_colour,
        "the error must not be drawn in the Ready colour"
    );
    assert!(
        error.fits,
        "the longest clamped line must be drawn inside the status column, unclipped, without opening Details"
    );

    status.set(StubStatus::Idle);
    load_screen_now(&page).await;
    wait_for_status_ready(&page).await;
    let recovered = read_status_state(&page).await;
    assert_ne!(
        recovered.text_colour, error.palette_error,
        "Ready must not keep the error's colour"
    );
}

#[derive(serde::Deserialize)]
struct ClampedLine {
    text: String,
    #[serde(rename = "boxHeight")]
    box_height: f64,
    #[serde(rename = "neededHeight")]
    needed_height: f64,
    #[serde(rename = "lineHeight")]
    line_height: f64,
    #[serde(rename = "scrollWidth")]
    scroll_width: f64,
    #[serde(rename = "clientWidth")]
    client_width: f64,
    overhang: f64,
}

async fn read_clamped_line(page: &Page) -> ClampedLine {
    let script = r#"() => {
            const display = document.getElementById('status-display');
            __MEASURE_CLAMPED_TEXT__
            const measured = clampedText(display);
            if (!measured) {
                return {
                    text: '',
                    boxHeight: 0,
                    neededHeight: 0,
                    lineHeight: 0,
                    scrollWidth: 0,
                    clientWidth: 0,
                    overhang: 0,
                };
            }
            return {
                text: measured.text,
                boxHeight: measured.boxHeight,
                neededHeight: measured.neededHeight,
                lineHeight: measured.lineHeight,
                scrollWidth: measured.scrollWidth,
                clientWidth: measured.clientWidth,
                overhang: measured.overhang,
            };
        }"#
    .replace("__MEASURE_CLAMPED_TEXT__", MEASURE_CLAMPED_TEXT);
    page.evaluate::<(), ClampedLine>(script.as_str(), None)
        .await
        .unwrap()
}

fn shipped_missing_api_key_payloads() -> Vec<String> {
    let path = concat!(env!("CARGO_MANIFEST_DIR"), "/data/settings.json");
    let settings: AppSettings =
        serde_json::from_str(&std::fs::read_to_string(path).unwrap()).unwrap();
    let mut payloads = Vec::new();
    for conn in &settings.connections {
        let Some(env_var) = conn.provider.api_key_env_var() else {
            continue;
        };
        let label = if conn.name.trim().is_empty() {
            &conn.id
        } else {
            &conn.name
        };
        let env_var_at_default =
            (conn.resolve_base_url() == conn.provider.default_base_url()).then_some(env_var);
        let failure = GenerationFailure::from_engine_error(&EngineError::MissingApiKey {
            connection: label.to_string(),
            env_var: env_var_at_default.map(str::to_string),
            detail: String::new(),
        });
        if !payloads.contains(&failure.named) {
            payloads.push(failure.named);
        }
    }
    assert!(
        !payloads.is_empty(),
        "data/settings.json should ship at least one key-requiring connection"
    );
    payloads
}

async fn check_the_longest_failure_sentence_of_each_kind_reads_in_full(
    page: Page,
    stub: StubServer,
) {
    let status = stub.status_handle();
    let missing_api_key_payloads = shipped_missing_api_key_payloads();
    let cases: Vec<(GenerationFailureKind, String)> = GenerationFailureKind::ALL
        .iter()
        .map(|&kind| {
            let candidates = match kind {
                GenerationFailureKind::MissingData => Record::ALL
                    .iter()
                    .map(|record| record.name().to_string())
                    .collect(),
                GenerationFailureKind::MissingApiKey => missing_api_key_payloads.clone(),
                _ => vec![format!("stub raw failure for {kind:?}")],
            };
            let longest = candidates
                .into_iter()
                .max_by_key(|raw| kind.line(raw).chars().count())
                .expect("each kind has at least one sentence");
            (kind, longest)
        })
        .collect();
    for (width, height) in [(1280u32, 800u32), (1024, 700)] {
        page.set_viewport_size(Viewport { width, height })
            .await
            .unwrap();
        wait_for_viewport_width(&page, width).await;

        let (baseline_input, baseline_area) = measure_action_area(&page).await;
        for (kind, raw) in &cases {
            let sentence = kind.line(raw);
            status.set(StubStatus::Error(*kind, raw.clone()));
            load_screen_now(&page).await;
            assert!(
                wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
                    read_clamped_line(&page).await.text == sentence
                },)
                .await,
                "the {kind:?} line should reach the status display at {width}px"
            );

            let line = read_clamped_line(&page).await;
            assert_eq!(
                line.text, sentence,
                "the status display must draw the {kind:?} sentence at {width}px"
            );
            assert!(
                line.needed_height <= line.box_height + 1.0,
                "the {kind:?} sentence is clipped at {width}px: it needs {}px in {}px",
                line.needed_height,
                line.box_height
            );
            assert!(
                line.box_height <= 2.0 * line.line_height + 1.0,
                "the {kind:?} sentence must be drawn inside the clamp's two lines at {width}px: \
                 {}px against {}px a line",
                line.box_height,
                line.line_height
            );
            assert!(
                line.scroll_width <= line.client_width + 1.0,
                "the {kind:?} sentence overflows its column at {width}px: {}px in {}px",
                line.scroll_width,
                line.client_width
            );
            assert!(
                line.overhang <= 1.0,
                "the {kind:?} sentence is drawn {}px past the status column at {width}px",
                line.overhang
            );

            let (input_after, area_after) = measure_action_area(&page).await;
            assert_eq!(
                input_after, baseline_input,
                "the command input must not resize for the {kind:?} sentence at {width}px"
            );
            assert_eq!(
                area_after, baseline_area,
                "the action area must not resize for the {kind:?} sentence at {width}px"
            );
        }
    }
}

async fn check_the_open_dialog_is_centred_in_the_viewport(page: Page, _stub: StubServer) {
    open_settings(&page).await;
    click_and_settle(&page, ".connection-add button", "#edit-dialog-body").await;

    let (left_gap, right_gap, top_gap, bottom_gap): (f64, f64, f64, f64) = page
        .evaluate::<(), (f64, f64, f64, f64)>(
            r#"() => {
                const rect = document.getElementById('edit-dialog').getBoundingClientRect();
                return [rect.left, window.innerWidth - rect.right, rect.top, window.innerHeight - rect.bottom];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        (left_gap - right_gap).abs() <= 1.0,
        "the dialog is horizontally centred: left gap {left_gap}, right gap {right_gap}"
    );
    assert!(
        (top_gap - bottom_gap).abs() <= 1.0 && top_gap > 0.0,
        "the dialog is vertically centred, off the top edge: top gap {top_gap}, bottom gap {bottom_gap}"
    );
}

const LONG_SENTENCE: &str = "The World \"Typed Name\" was not created: Invalid scenarios JSON: invalid type: map, expected a sequence at line 1 column 0, so the Scenarios field holds text that no World can read and the player must see all of this sentence to fix it.";

async fn sentence_reads_in_full(page: &Page, place: &str) -> String {
    eval_string(
        page,
        &format!(
            r#"() => {{
                const message = document.querySelector('{place} .error-disclosure-message');
                const text = document.querySelector('{place} .error-disclosure-text');
                if (!message || !text) return 'no report in {place}';
                const style = getComputedStyle(message);
                const lineHeight = parseFloat(getComputedStyle(text).lineHeight) || 16;
                const cut = message.scrollWidth > message.clientWidth
                    || text.scrollWidth > text.clientWidth
                    || message.scrollHeight > message.clientHeight + 1;
                if (cut) return 'cut: scrollWidth ' + message.scrollWidth + ' clientWidth ' + message.clientWidth;
                if (style.textOverflow === 'ellipsis') return 'ellipsis';
                if (text.getBoundingClientRect().height < lineHeight * 1.5) return 'one line: ' + text.getBoundingClientRect().height;
                return 'ok';
            }}"#
        ),
    )
    .await
}

async fn check_a_long_sentence_without_details_reads_in_full(page: Page, _stub: StubServer) {
    open_settings(&page).await;
    click_and_settle(&page, ".connection-add button", "#edit-dialog-body").await;
    wait_until_visible(
        &page,
        "#edit-dialog .connection-form",
        Duration::from_secs(5),
    )
    .await;

    eval_string(
        &page,
        &format!(
            r#"() => {{
                const slot = document.querySelector('#edit-dialog .connection-form [data-error-slot="connection-form"]');
                renderInlineError(slot, {LONG_SENTENCE:?}, '');
                showNotice({LONG_SENTENCE:?}, '', 'request');
                return '';
            }}"#
        ),
    )
    .await;

    for width in [1280, 1024] {
        page.set_viewport_size(Viewport { width, height: 800 })
            .await
            .unwrap();
        wait_for_viewport_width(&page, width).await;
        for place in [
            r#"#edit-dialog .connection-form [data-error-slot="connection-form"]"#,
            NOTICE,
        ] {
            let outcome =
                wait_for_condition_async(Duration::from_secs(2), POLL_INTERVAL, || async {
                    sentence_reads_in_full(&page, place).await == "ok"
                })
                .await;
            assert!(
                outcome,
                "at {width} px the sentence in {place} reads in full, got {}",
                sentence_reads_in_full(&page, place).await
            );
        }
    }
}

async fn check_the_budget_field_carries_the_visible_label_cycles(page: Page, _stub: StubServer) {
    page.set_viewport_size(Viewport {
        width: 1280,
        height: 800,
    })
    .await
    .unwrap();
    wait_for_screen_current(&page).await;
    super::support::open_autoplay_menu(&page).await;

    let report: serde_json::Value = page
        .evaluate::<(), serde_json::Value>(
            r#"() => {
                const area = document.getElementById('action-area');
                const menu = document.getElementById('more-actions-menu');
                const label = document.querySelector('label[for="autoplay-cycles"]');
                const field = document.getElementById('autoplay-cycles');
                const autoplay = document.getElementById('autoplay-btn');
                const labelBox = label.getBoundingClientRect();
                const fieldBox = field.getBoundingClientRect();
                return {
                    viewport: [window.innerWidth, window.innerHeight],
                    text: label.textContent.trim(),
                    clip: getComputedStyle(label).clip,
                    drawn: labelBox.width > 1 && labelBox.height > 1,
                    labelVisible: label.checkVisibility({ opacityProperty: true, visibilityProperty: true }),
                    autoplayVisible: autoplay.checkVisibility({ opacityProperty: true, visibilityProperty: true }),
                    leftOfField: labelBox.right <= fieldBox.left,
                    areaOverflow: area.scrollWidth - area.clientWidth,
                    menuOverflow: menu.scrollWidth - menu.clientWidth,
                };
            }"#,
            None,
        )
        .await
        .unwrap();

    assert_eq!(
        report["viewport"],
        serde_json::json!([1280, 800]),
        "the check measures the desktop viewport"
    );
    assert_eq!(report["text"], serde_json::json!("Cycles"));
    assert_eq!(
        report["drawn"],
        serde_json::json!(true),
        "the label is text that a sighted player reads, not one for screen readers alone: {report}"
    );
    assert_eq!(
        report["labelVisible"],
        serde_json::json!(true),
        "the label is visible, at a size a sighted player can read: {report}"
    );
    assert_eq!(
        report["autoplayVisible"],
        serde_json::json!(true),
        "#autoplay-btn is visible: {report}"
    );
    assert_eq!(
        report["clip"],
        serde_json::json!("auto"),
        "a clipped label shows no word of the budget beside Autoplay: {report}"
    );
    assert_eq!(
        report["leftOfField"],
        serde_json::json!(true),
        "the label sits before the field that it names: {report}"
    );
    assert_eq!(
        report["areaOverflow"].as_f64(),
        Some(0.0),
        "the action bar has no horizontal overflow: {report}"
    );
    assert_eq!(
        report["menuOverflow"].as_f64(),
        Some(0.0),
        "the More actions menu has no horizontal overflow: {report}"
    );
}

async fn assert_more_actions_menu_fits_phone_viewport(page: &Page, state: &str) {
    let menu_fit: serde_json::Value = page
        .evaluate::<(), serde_json::Value>(
            r#"() => {
                const menu = document.getElementById('more-actions-menu');
                const rect = menu.getBoundingClientRect();
                return {
                    left: rect.left,
                    right: rect.right,
                    viewport: window.innerWidth,
                    overflow: menu.scrollWidth - menu.clientWidth,
                };
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        menu_fit["left"].as_f64().unwrap() >= -0.5
            && menu_fit["right"].as_f64().unwrap() <= 375.5
            && menu_fit["overflow"].as_f64() == Some(0.0),
        "{state} More actions menu fits inside 375px phone viewport without overflow: {menu_fit}"
    );
}

async fn measure_action_bar_row_and_footer(page: &Page, require_stop: bool) -> serde_json::Value {
    page.evaluate::<bool, serde_json::Value>(
        r#"(requireStop) => {
            const area = document.getElementById('action-area');
            const areaRect = area.getBoundingClientRect();
            const areaStyle = getComputedStyle(area);
            const innerWidth = area.clientWidth
                - parseFloat(areaStyle.paddingLeft)
                - parseFloat(areaStyle.paddingRight);
            const innerRight = areaRect.left
                + area.clientLeft
                + area.clientWidth
                - parseFloat(areaStyle.paddingRight);
            const more = document.getElementById('more-actions-btn').getBoundingClientRect();
            const form = document.getElementById('command-form').getBoundingClientRect();
            const input = document.getElementById('command-input').getBoundingClientRect();
            const submit = document.getElementById('submit-btn').getBoundingClientRect();
            const stopEl = document.querySelector('#send-control #stop-btn');
            const stop = stopEl ? stopEl.getBoundingClientRect() : null;
            const status = document.getElementById('status-display');
            const statusRect = status.getBoundingClientRect();
            const statusLabel = status.querySelector('.status');
            const statusAlign = getComputedStyle(status).textAlign;
            const rightMost = requireStop && stop ? stop : submit;
            const rowTops = requireStop && stop
                ? [more.top, input.top, submit.top, stop.top]
                : [more.top, input.top, submit.top];
            const rowSpread = Math.max(...rowTops) - Math.min(...rowTops);
            return {
                docOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
                areaOverflow: area.scrollWidth - area.clientWidth,
                areaHeight: areaRect.height,
                hasStop: !!stop,
                rowSpread,
                leftToRight: more.right <= input.left
                    && input.right <= submit.left
                    && (!requireStop || (!!stop && submit.right <= stop.left)),
                insideArea: more.left >= areaRect.left - 0.5
                    && rightMost.right <= areaRect.right + 0.5,
                rightGap: Math.abs(innerRight - rightMost.right),
                hasStatusLabel: !!statusLabel,
                statusBelowForm: statusRect.top >= form.bottom - 0.5,
                statusWidthGap: Math.abs(statusRect.width - innerWidth),
                statusLeftAligned: !!statusLabel
                    && statusAlign === 'left'
                    && Math.abs(statusLabel.getBoundingClientRect().left - statusRect.left) <= 2.0,
            };
        }"#,
        Some(&require_stop),
    )
    .await
    .unwrap()
}

fn assert_action_bar_row_and_footer(
    metrics: &serde_json::Value,
    state: &str,
    width: u32,
    require_stop: bool,
) {
    assert_eq!(
        metrics["docOverflow"].as_f64(),
        Some(0.0),
        "no document horizontal overflow in {state} at {width}px: {metrics}"
    );
    assert_eq!(
        metrics["areaOverflow"].as_f64(),
        Some(0.0),
        "no action-area horizontal overflow in {state} at {width}px: {metrics}"
    );
    if require_stop {
        assert_eq!(
            metrics["hasStop"],
            serde_json::json!(true),
            "#stop-btn is present beside #submit-btn in {state} at {width}px: {metrics}"
        );
    }
    for (key, description) in [
        ("leftToRight", "controls keep left-to-right order"),
        ("insideArea", "controls stay inside action area"),
        (
            "hasStatusLabel",
            "#status-display renders a .status element",
        ),
        (
            "statusBelowForm",
            "#status-display sits below #command-form",
        ),
        ("statusLeftAligned", "#status-display is left-aligned"),
    ] {
        assert_eq!(
            metrics[key],
            serde_json::json!(true),
            "{description} in {state} at {width}px: {metrics}"
        );
    }
    assert!(
        metrics["rowSpread"].as_f64().unwrap() <= 2.0,
        "row 1 controls stay on one row in {state} at {width}px: {metrics}"
    );
    assert!(
        metrics["rightGap"].as_f64().unwrap() <= 2.0,
        "rightmost row 1 button sits near the right edge of #action-area in {state} at {width}px: {metrics}"
    );
    assert!(
        metrics["statusWidthGap"].as_f64().unwrap() <= 2.0,
        "#status-display spans the action area width in {state} at {width}px: {metrics}"
    );
}

async fn check_compact_action_bar_fits_desktop_tablet_and_phone(page: Page, stub: StubServer) {
    wait_for_screen_current(&page).await;
    let status = stub.status_handle();
    for (width, height) in [(1280, 800), (768, 900), (375, 812)] {
        page.set_viewport_size(Viewport { width, height })
            .await
            .unwrap();
        wait_for_viewport_width(&page, width).await;

        let idle_metrics = measure_action_bar_row_and_footer(&page, false).await;
        assert_action_bar_row_and_footer(&idle_metrics, "Idle", width, false);
        let idle_height = idle_metrics["areaHeight"].as_f64().unwrap();

        status.set(StubStatus::Step(Step::WritingAhead));
        load_screen_now(&page).await;
        let tail_metrics = measure_action_bar_row_and_footer(&page, true).await;
        assert_action_bar_row_and_footer(&tail_metrics, "WritingAhead", width, true);
        let tail_height = tail_metrics["areaHeight"].as_f64().unwrap();
        assert!(
            (tail_height - idle_height).abs() <= 0.5,
            "#action-area height stays unchanged between Idle ({idle_height}px) and \
             WritingAhead ({tail_height}px) at {width}px: {tail_metrics}"
        );

        status.set(StubStatus::Autoplay {
            done: 0,
            budget: 10,
            step: Some(Step::Narrating),
        });
        load_screen_now(&page).await;
        let autoplay_metrics: serde_json::Value = page
            .evaluate::<(), serde_json::Value>(
                r#"() => {
                    const area = document.getElementById('action-area');
                    const areaRect = area.getBoundingClientRect();
                    const stop = document.querySelector(
                        '#autoplay-controls #stop-btn.icon-btn.stop.autoplay-stop'
                    );
                    const stopIcon = stop && stop.querySelector('svg.icon');
                    const status = document.getElementById('status-display');
                    const statusLabel = status && status.querySelector('.status.autoplay');
                    if (!stop || !stopIcon || !statusLabel) {
                        return {
                            areaState: area.dataset.state || '',
                            hasProductionStop: !!(stop && stopIcon),
                            hasAutoplayStatus: !!statusLabel,
                        };
                    }
                    const stopRect = stop.getBoundingClientRect();
                    const statusRect = status.getBoundingClientRect();
                    const statusAlign = getComputedStyle(status).textAlign;
                    return {
                        areaState: area.dataset.state || '',
                        hasProductionStop: true,
                        hasAutoplayStatus: true,
                        docOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
                        areaOverflow: area.scrollWidth - area.clientWidth,
                        autoplaySameRow: stopRect.right <= statusRect.left + 0.5
                            && Math.abs(
                                (stopRect.top + stopRect.bottom) / 2
                                - (statusRect.top + statusRect.bottom) / 2
                            ) <= 2.0,
                        autoplayInside: stopRect.left >= areaRect.left - 0.5
                            && statusRect.right <= areaRect.right + 0.5,
                        autoplayLeftAligned: statusAlign === 'left'
                            && Math.abs(statusLabel.getBoundingClientRect().left - statusRect.left) <= 2.0,
                    };
                }"#,
                None,
            )
            .await
            .unwrap();
        assert_eq!(
            autoplay_metrics["areaState"],
            serde_json::json!("autoplay"),
            "#action-area enters autoplay state at {width}px: {autoplay_metrics}"
        );
        assert_eq!(
            autoplay_metrics["docOverflow"].as_f64(),
            Some(0.0),
            "no document horizontal overflow in Autoplay at {width}px: {autoplay_metrics}"
        );
        assert_eq!(
            autoplay_metrics["areaOverflow"].as_f64(),
            Some(0.0),
            "no action-area horizontal overflow in Autoplay at {width}px: {autoplay_metrics}"
        );
        for (key, description) in [
            (
                "hasProductionStop",
                "production #stop-btn.icon-btn.stop.autoplay-stop with SVG icon is rendered",
            ),
            (
                "hasAutoplayStatus",
                "Autoplay .status.autoplay label is rendered",
            ),
            (
                "autoplaySameRow",
                "Autoplay keeps Stop and status side-by-side on one row",
            ),
            (
                "autoplayInside",
                "Autoplay controls stay inside #action-area",
            ),
            ("autoplayLeftAligned", "Autoplay status is left-aligned"),
        ] {
            assert_eq!(
                autoplay_metrics[key],
                serde_json::json!(true),
                "{description} at {width}px: {autoplay_metrics}"
            );
        }

        status.set(StubStatus::Idle);
        load_screen_now(&page).await;
    }

    page.locator("#more-actions-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#more-actions-menu", Duration::from_secs(2)).await;
    assert_more_actions_menu_fits_phone_viewport(&page, "collapsed").await;

    page.locator("#menu-action-autoplay")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#autoplay-btn", Duration::from_secs(2)).await;
    assert_more_actions_menu_fits_phone_viewport(&page, "expanded").await;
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

async fn read_author_images(page: &Page) -> AuthorImages {
    page.evaluate::<(), AuthorImages>(AUTHOR_IMAGES_PROBE, None)
        .await
        .unwrap()
}

async fn check_author_images_fill_the_column_under_the_height_limit(page: Page, stub: StubServer) {
    stub.story_log_handle().set_author_images(true);
    load_screen_now(&page).await;
    let loaded = wait_for_condition_async(Duration::from_secs(8), POLL_INTERVAL, || async {
        read_author_images(&page).await.ready
    })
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

async fn check_the_story_log_and_the_panel_split_the_width_in_half(page: Page, _stub: StubServer) {
    page.set_viewport_size(Viewport {
        width: 1280,
        height: 800,
    })
    .await
    .unwrap();
    wait_for_viewport_width(&page, 1280).await;
    wait_for_screen_current(&page).await;

    let (desktop, log_left, log_width, panel_right, panel_width, inner_left, inner_right) = page
        .evaluate::<(), (bool, f64, f64, f64, f64, f64, f64)>(
            r#"() => {
                const container = document.querySelector('.main-container');
                const panel = document.getElementById('rewrite-panel');
                const part = panel.querySelector('[data-part="rewrite-panel"]');
                panel.hidden = false;
                part.hidden = false;
                part.innerHTML =
                    '<div class="rewrite-body"><div class="rewrite-current">' +
                    'A long narration sentence that exceeds a single line width and tests the panel column width without widening past half of the container. ' +
                    'AWideUnbrokenIdentifierOrCodeTokenLongEnoughToPushAnUnconstrainedFlexColumnPastHalfOfTheContainerWidth' +
                    '</div><ol class="rewrite-chat"><li class="rewrite-turn">' +
                    '<div class="rewrite-request">Make it longer and keep the rhythm steady across every paragraph in the scene.</div>' +
                    '<div class="rewrite-draft"><div class="rewrite-draft-text">' +
                    'The rain rattled against the leaded panes while the lantern swung above the threshold, casting long amber shadows across the flagstones.' +
                    '</div></div></li></ol></div>';
                void panel.offsetWidth;
                const style = getComputedStyle(container);
                const box = container.getBoundingClientRect();
                const log = document.getElementById('story-log').getBoundingClientRect();
                const panelBox = panel.getBoundingClientRect();
                part.replaceChildren();
                part.hidden = true;
                panel.hidden = true;
                return [
                    window.innerWidth > 768,
                    log.left, log.width, panelBox.right, panelBox.width,
                    box.left + container.clientLeft + parseFloat(style.paddingLeft),
                    box.left + container.clientLeft + container.clientWidth - parseFloat(style.paddingRight),
                ];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(desktop, "the window is a desktop window");
    assert!(
        (log_width - panel_width).abs() <= 2.0,
        "each takes half: the story log is {log_width}px, the panel {panel_width}px"
    );
    assert!(
        (log_left - inner_left).abs() <= 1.0 && (panel_right - inner_right).abs() <= 1.0,
        "together they fill .main-container: {log_left}..{panel_right} in {inner_left}..{inner_right}"
    );
}

#[derive(serde::Deserialize)]
struct InlineErrorSizes {
    #[serde(rename = "sendHeight")]
    send_height: f64,
    #[serde(rename = "toggleHeight")]
    toggle_height: f64,
    #[serde(rename = "sendFontSize")]
    send_font_size: f64,
    #[serde(rename = "toggleFontSize")]
    toggle_font_size: f64,
    #[serde(rename = "messageFontSize")]
    message_font_size: f64,
}

async fn read_inline_error_sizes(page: &Page) -> InlineErrorSizes {
    page.evaluate::<(), InlineErrorSizes>(
        r#"() => {
            const submit = document.getElementById('submit-btn');
            const toggle = document.querySelector('#notice .error-details-toggle');
            const message = document.querySelector('#notice .error-disclosure-message');
            const size = (el) => (el ? parseFloat(getComputedStyle(el).fontSize) : 0);
            return {
                sendHeight: submit ? submit.getBoundingClientRect().height : 0,
                toggleHeight: toggle ? toggle.getBoundingClientRect().height : 0,
                sendFontSize: size(submit),
                toggleFontSize: size(toggle),
                messageFontSize: size(message),
            };
        }"#,
        None,
    )
    .await
    .unwrap()
}

async fn check_the_notice_toggle_stays_an_inline_control(page: Page, _stub: StubServer) {
    fill_command_input(&page, "Internal server error").await;
    page.evaluate::<(), ()>(
        "() => { document.getElementById('command-form').requestSubmit(); }",
        None,
    )
    .await
    .unwrap();
    wait_for_error_disclosure(&page, NOTICE, "a failed Action shows in the notice").await;

    let sizes = read_inline_error_sizes(&page).await;
    assert!(
        sizes.toggle_height > 0.0 && sizes.toggle_height < sizes.send_height,
        "the inline error's Details control must stay a small inline button ({}px against Send's {}px)",
        sizes.toggle_height,
        sizes.send_height
    );
    assert!(
        sizes.message_font_size > 0.0
            && sizes.message_font_size < sizes.send_font_size
            && (sizes.message_font_size - sizes.toggle_font_size).abs() < 0.01,
        "the inline error's message and its Details control share the failure size ({}px and {}px), below the form's own {}px",
        sizes.message_font_size,
        sizes.toggle_font_size,
        sizes.send_font_size
    );
}

async fn save_control_look(page: &Page) -> (bool, String) {
    page.locator("[data-editing] .save-btn")
        .await
        .hover(None)
        .await
        .unwrap();
    page.evaluate::<(), (bool, String)>(
        r#"(() => {
            const save = document.querySelector('[data-editing] .save-btn');
            const style = getComputedStyle(save);
            const hover = getComputedStyle(save, '::after').content;
            return [
                Number(style.opacity) < 1 && style.cursor === 'not-allowed',
                hover === 'none' || hover === 'normal' ? '' : hover.replace(/^"|"$/g, ''),
            ];
        })()"#,
        None,
    )
    .await
    .unwrap()
}

async fn wait_for_status_selector(page: &Page, selector: &str, message: &str) {
    let matched = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        page.evaluate::<String, bool>(
            "(sel) => !!document.querySelector(sel)",
            Some(&selector.to_string()),
        )
        .await
        .unwrap_or(false)
    })
    .await;
    assert!(matched, "{message}");
}

async fn check_the_save_of_an_edit_looks_disabled_while_the_game_is_busy(
    page: Page,
    stub: StubServer,
) {
    page.locator(".log-entry.narration .edit-btn")
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(&page, "#edit-textarea", Duration::from_millis(500)).await;
    let status = stub.status_handle();

    for busy in [
        StubStatus::Step(Step::Narrating),
        StubStatus::Autoplay {
            done: 1,
            budget: 3,
            step: None,
        },
    ] {
        status.set(busy);
        wait_for_status_selector(
            &page,
            r#"#status-display [data-status="thinking"], #status-display [data-status="autoplay"]"#,
            "the status display shows the busy Game",
        )
        .await;
        let (disabled, hover) = save_control_look(&page).await;
        assert!(
            disabled,
            "the Save control looks disabled while the Game is busy"
        );
        assert_eq!(hover, "Wait for the narration to finish");

        status.set(StubStatus::Idle);
        wait_for_status_selector(
            &page,
            r#"#status-display [data-status="idle"]"#,
            "the status display shows Ready again",
        )
        .await;
        let (disabled, hover) = save_control_look(&page).await;
        assert!(
            !disabled,
            "the Save control looks enabled while the Game is idle"
        );
        assert_eq!(hover, "", "an enabled Save has no waiting text");
    }

    status.set(StubStatus::Error(
        GenerationFailureKind::Other,
        "narration failed".to_string(),
    ));
    wait_for_status_selector(
        &page,
        r#"#status-display [data-status="failed"]"#,
        "the status display shows the failure",
    )
    .await;
    let (disabled, hover) = save_control_look(&page).await;
    assert!(
        !disabled,
        "the Save control does not look disabled when the status display shows a failure"
    );
    assert_eq!(hover, "", "an enabled Save has no waiting text");
}

async fn check_checkboxes_keep_their_checked_fill_in_dialogs_and_world_forms(
    page: Page,
    _stub: StubServer,
) {
    const CHECK_JS: &str = r#"(sel) => {
        const probe = document.createElement('span');
        const box = document.querySelector(sel);
        probe.style.backgroundColor = getComputedStyle(document.documentElement)
            .getPropertyValue(box.checked ? '--color-accent-ok' : '--color-bg-primary');
        document.body.appendChild(probe);
        const expected = getComputedStyle(probe).backgroundColor;
        probe.remove();
        const s = getComputedStyle(box);
        return [box.checked, s.backgroundColor === expected && s.paddingTop === '0px' && s.paddingLeft === '0px'];
    }"#;
    let game_box = "#edit-dialog #game-settings-options-always-on".to_string();
    open_games_tab(&page).await;
    click_and_settle(&page, "#game-new-open", "#edit-dialog-body").await;
    let look: (bool, bool) = page.evaluate(CHECK_JS, Some(&game_box)).await.unwrap();
    assert_eq!(look, (false, true), "unchecked #edit-dialog checkbox");
    page.keyboard().press("Escape", None).await.unwrap();
    wait_until_dialog_closed(&page, "Escape closes New Game").await;

    click_and_settle(&page, "#game-settings-open-1", "#edit-dialog-body").await;
    let look: (bool, bool) = page.evaluate(CHECK_JS, Some(&game_box)).await.unwrap();
    assert_eq!(look, (true, true), "checked #edit-dialog checkbox");
    page.keyboard().press("Escape", None).await.unwrap();
    wait_until_dialog_closed(&page, "Escape closes Game settings").await;

    let world_box = r#".world-form-container input[name="options_always_on"]"#.to_string();
    open_worlds_tab(&page).await;
    click_and_settle(
        &page,
        "#world-edit-open-redmist_estate",
        "#edit-dialog-body",
    )
    .await;
    let look: (bool, bool) = page.evaluate(CHECK_JS, Some(&world_box)).await.unwrap();
    assert_eq!(look, (false, true), "unchecked World checkbox");
    page.locator(&world_box).await.click(None).await.unwrap();
    let filled = wait_for_condition_async(Duration::from_secs(2), POLL_INTERVAL, || async {
        page.evaluate::<String, (bool, bool)>(CHECK_JS, Some(&world_box))
            .await
            .is_ok_and(|s| s == (true, true))
    })
    .await;
    assert!(filled, "clicked World checkbox takes --color-accent-ok");
}
