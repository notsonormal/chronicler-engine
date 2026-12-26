use std::time::Duration;

use playwright_rs::{Page, Viewport};

use super::support::{open_settings, wait_for_viewport_width, wait_until_dialog_closed, StubRunner};
use super::*;

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_disabled_save_looks_disabled,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_action_row_of_a_dialog_form_stays_inside_the_dialog_and_covers_no_field,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_the_open_dialog_is_centred_in_the_viewport,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_checkboxes_keep_their_checked_fill_in_dialogs_and_world_forms,
        )
        .await;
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

/// Each form opens in the dialog at the width it fails at: the New Game form with its Advanced
/// section open, and the Connection form at a desktop and a phone width.
const DIALOG_FORMS: [(&str, u32, u32); 3] = [
    ("New Game", 1280, 800),
    ("Connection", 1280, 800),
    ("Connection", 375, 812),
];

async fn open_the_dialog_form(page: &Page, form: &str) {
    if form == "New Game" {
        open_games_tab(page).await;
        click_and_settle(page, "#game-new-open", "#edit-dialog-body").await;
        page.locator("#edit-dialog details.game-settings-advanced summary")
            .await
            .click(None)
            .await
            .unwrap();
    } else {
        open_settings(page).await;
        click_and_settle(page, ".connection-add button", "#edit-dialog-body").await;
        wait_until_visible(
            page,
            "#edit-dialog .connection-form",
            Duration::from_secs(5),
        )
        .await;
    }
}

async fn check_the_action_row_of_a_dialog_form_stays_inside_the_dialog_and_covers_no_field(
    page: Page,
    _stub: StubServer,
) {
    for (form, width, height) in DIALOG_FORMS {
        page.set_viewport_size(Viewport { width, height })
            .await
            .unwrap();
        wait_for_viewport_width(&page, width).await;
        wait_for_screen_current(&page).await;
        open_the_dialog_form(&page, form).await;
        let report = page
            .evaluate::<(), serde_json::Value>(
                r#"() => {
                    const dialog = document.getElementById('edit-dialog');
                    const row = dialog.querySelector('.form-actions');
                    const save = row.querySelector('button[type=submit]');
                    const fields = dialog.querySelectorAll('.form-group');
                    const lastField = fields[fields.length - 1];
                    const overflowsBy = dialog.scrollHeight - dialog.clientHeight;
                    // The probe starts inside the row, so it still runs when the row sits
                    // flush with the dialog and nothing lies below it.
                    const sticking = (scrollTop) => {
                        dialog.scrollTop = scrollTop;
                        const box = dialog.getBoundingClientRect();
                        const stuck = row.getBoundingClientRect();
                        const button = save.getBoundingClientRect();
                        const shows = [];
                        let probes = 0;
                        for (let y = stuck.top + 2; y < box.bottom - 1; y += 3) {
                            for (const x of [stuck.left + 4, (stuck.left + stuck.right) / 2, stuck.right - 4]) {
                                probes += 1;
                                const at = document.elementFromPoint(x, y);
                                if (!at || !row.contains(at)) {
                                    shows.push([Math.round(x), Math.round(y), at ? at.tagName + '.' + (at.className || '') : 'none']);
                                }
                            }
                        }
                        return {
                            scrollTop: dialog.scrollTop,
                            insideTop: button.top >= box.top - 0.5,
                            insideBottom: button.bottom <= box.bottom + 0.5,
                            gapBelowRow: box.bottom - stuck.bottom,
                            probes: probes,
                            shows: shows,
                        };
                    };
                    const atTop = sticking(0);
                    const inTheMiddle = sticking(Math.round(overflowsBy / 2));
                    dialog.scrollTop = dialog.scrollHeight;
                    return {
                        viewport: [window.innerWidth, window.innerHeight],
                        label: save.textContent.trim(),
                        advancedOpen: !!dialog.querySelector('details.game-settings-advanced[open]'),
                        overflowsBy: overflowsBy,
                        rowHeight: row.getBoundingClientRect().height,
                        background: getComputedStyle(row).backgroundColor,
                        atTop: atTop,
                        inTheMiddle: inTheMiddle,
                        lastFieldClearOfRow: lastField.getBoundingClientRect().bottom <= row.getBoundingClientRect().top + 0.5,
                    };
                }"#,
                None,
            )
            .await
            .unwrap();
        let context = format!("{form} form at {width} px: {report}");
        assert_eq!(report["viewport"], serde_json::json!([width, height]));
        assert!(
            report["overflowsBy"].as_f64().unwrap_or(0.0)
                > report["rowHeight"].as_f64().unwrap_or(f64::MAX),
            "the form scrolls past the action row, so the row sticks in the middle of the scroll, {context}"
        );
        if form == "New Game" {
            assert_eq!(report["label"], "Start New Game", "{context}");
            assert_eq!(report["advancedOpen"], serde_json::json!(true), "{context}");
        }
        let background = report["background"].as_str().unwrap_or_default();
        assert!(
            background.starts_with("rgb(") && !background.starts_with("rgba("),
            "the action row has an opaque background, {context}"
        );
        for position in ["atTop", "inTheMiddle"] {
            let at = &report[position];
            assert!(
                position == "atTop" || at["scrollTop"].as_f64().unwrap_or(0.0) > 0.0,
                "the check scrolls the dialog to its middle, {position}, {context}"
            );
            assert_eq!(
                at["insideTop"],
                serde_json::json!(true),
                "the Save is below the top of the dialog, {position}, {context}"
            );
            assert_eq!(
                at["insideBottom"],
                serde_json::json!(true),
                "the Save is above the bottom of the dialog, {position}, {context}"
            );
            assert!(
                at["gapBelowRow"].as_f64().unwrap_or(f64::MAX) <= 1.5,
                "the stuck row sits flush with the bottom of the dialog, {position}, {context}"
            );
            assert!(
                at["probes"].as_u64().unwrap_or(0) > 0,
                "the probe under the row ran, {position}, {context}"
            );
            assert_eq!(
                at["shows"],
                serde_json::json!([]),
                "only the row shows at its place, so no field shows through or below it, {position}, {context}"
            );
        }
        if form == "Connection" {
            assert_eq!(
                report["lastFieldClearOfRow"],
                serde_json::json!(true),
                "the last field scrolls clear of the action row, {context}"
            );
        }
        page.keyboard().press("Escape", None).await.unwrap();
        wait_until_dialog_closed(&page, "Escape closes the dialog form").await;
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
