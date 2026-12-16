use std::time::Duration;

use chrono::DateTime;
use chronicler_engine::application::games::view_query::RoleHealth;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::state::generation_status::GenerationFailureKind;

use super::*;
use super::support::{
    StubRunner, accept_delete_confirmation, active_element_is, ask_once_without_waiting,
    eval_string, measure_action_area, open_section, open_settings, read_banner, read_command_input,
    start_current, wait_for_viewport_width,
};

/// Keeps failure checks independent of the Send control.
async fn submit_command(page: &playwright_rs::Page, command: &str) {
    fill_command_input(page, command).await;
    page.evaluate::<(), ()>(
        r#"() => {
            const form = document.getElementById('command-form');
            form.requestSubmit();
        }"#,
        None,
    )
    .await
    .unwrap();
}

async fn error_detail_popover_open(page: &playwright_rs::Page, popover_id: &str) -> bool {
    page.evaluate::<String, bool>(
        r#"(id) => {
            const popover = document.getElementById(id);
            return !!popover && !popover.hidden;
        }"#,
        Some(&popover_id.to_string()),
    )
    .await
    .unwrap_or(false)
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.22
async fn check_degraded_role_raises_status_banner(page: playwright_rs::Page, stub: StubServer) {
    let failures = stub.failure_handle();
    failures.set_header_degraded(true);
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            read_banner(&page).await.0
        },)
        .await,
        "the server-rendered degraded banner should become visible"
    );
    let (visible, role, text) = read_banner(&page).await;
    assert!(visible, "the degraded banner should be up");
    assert_eq!(
        role, "status",
        "a degraded-role banner reports role status, not alert"
    );
    assert!(
        text.contains("Quantifier failed"),
        "the banner should name the degraded role, got {text:?}"
    );
    assert!(
        text.contains("(engine-wide role health)"),
        "the banner should state the scope of role health, got {text:?}"
    );

    page.locator("#failure-banner-degraded .error-details-toggle")
        .await
        .click(None)
        .await
        .unwrap();
    let (open, detail) = page
        .evaluate::<(), (bool, String)>(
            r#"() => {
                        const popover = document.getElementById('failure-banner-popover');
                        return [!!popover && !popover.hidden, popover ? popover.textContent : ''];
                    }"#,
            None,
        )
        .await
        .unwrap();
    assert!(open, "Details should open the banner's anchored disclosure");
    assert!(
        detail.contains("Mock mock"),
        "the disclosure should name each role's backend/model, got {detail:?}"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.18
async fn check_failed_screen_load_leaves_the_parts_unchanged_and_shows_the_screen_error(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let changes = stub.changes_handle();
    start_current(&page).await;
    let before: String = page
        .evaluate::<(), String>("() => document.getElementById('story-log').innerHTML", None)
        .await
        .unwrap();

    changes.set_loads_failing(true);
    stub.story_log_handle()
        .append_narration("A line that arrives late.");
    changes.bump();
    ask_once_without_waiting(&page).await;
    let shown = || async { read_error_disclosure(&page, "#notice").await };
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            shown().await.0
        })
        .await,
        "a failed screen load should show the screen error"
    );
    let (_, line, raw) = shown().await;
    assert!(line.contains("GET /screen answered 500"), "got {line:?}");
    assert!(
        raw.contains("read failed"),
        "the detail names the failure, got {raw:?}"
    );
    let (banner_visible, _, _) = read_banner(&page).await;
    assert!(
        !banner_visible,
        "the engine answered, so the banner must not report it unreachable"
    );
    let after: String = page
        .evaluate::<(), String>("() => document.getElementById('story-log').innerHTML", None)
        .await
        .unwrap();
    assert_eq!(
        after, before,
        "a failed load must leave the story log's last good content in place"
    );

    changes.set_loads_failing(false);
    ask_once(&page).await;
    assert!(
        !read_error_disclosure(&page, "#notice").await.0,
        "a later successful load should clear the screen error"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.26
async fn check_status_details_popover_survives_a_load(page: playwright_rs::Page, stub: StubServer) {
    let status = stub.status_handle();
    status.set(StubStatus::Error(
        GenerationFailureKind::Other,
        "narration failed".to_string(),
    ));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            page.evaluate::<(), bool>(
                "() => !!document.querySelector('#status-display .error-disclosure')",
                None,
            )
            .await
            .unwrap_or(false)
        },)
        .await,
        "the status load should swap in the clamped error disclosure"
    );

    page.locator("#status-display .error-details-toggle")
        .await
        .click(None)
        .await
        .unwrap();
    assert!(
        error_detail_popover_open(&page, "status-error-popover").await,
        "Details should open the status display's disclosure"
    );
    assert!(
        active_element_is(&page, "#status-display .error-details-toggle").await,
        "the toggle should hold focus while the disclosure is open"
    );
    page.evaluate::<(), ()>(
                "() => { window.__statusToggleBefore = document.querySelector('#status-display .error-details-toggle'); }",
                None,
            )
            .await
            .unwrap();

    load_screen_now(&page).await;

    assert!(
                wait_for_condition_async(
                    Duration::from_secs(3),
                    POLL_INTERVAL,
                    || async {
                        page.evaluate::<(), bool>(
                            r#"() => {
                                const now = document.querySelector('#status-display .error-details-toggle');
                                const popover = document.getElementById('status-error-popover');
                                return !!now
                                    && now === window.__statusToggleBefore
                                    && !!popover
                                    && !popover.hidden;
                            }"#,
                            None,
                        )
                        .await
                        .unwrap_or(false)
                    },
                )
                .await,
                "a load must keep the disclosure and not collapse it"
            );
    assert!(
        active_element_is(&page, "#status-display .error-details-toggle").await,
        "focus should return to the disclosure's toggle after the load"
    );

    page.keyboard().press("Escape", None).await.unwrap();
    assert!(
        wait_for_condition_async(Duration::from_secs(3), POLL_INTERVAL, || async {
            !error_detail_popover_open(&page, "status-error-popover").await
        },)
        .await,
        "Escape should dismiss the disclosure"
    );
}

fn assert_popover_inside_window(bounds: (f64, f64, f64, f64), viewport: (f64, f64), label: &str) {
    let (left, right, top, bottom) = bounds;
    let (width, height) = viewport;
    assert!(
        left >= 0.0 && right <= width,
        "{label} must lie inside the window horizontally ({left}px to \
         {right}px in a {width}px window)"
    );
    assert!(
        top >= 0.0 && bottom <= height,
        "{label} must lie inside the window vertically ({top}px to \
         {bottom}px in a {height}px window)"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.40
async fn check_a_confirm_with_no_answer_error_or_refusal_keeps_the_preview(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let lifecycle = stub.lifecycle_handle();
    let addr = stub.addr();
    stop_page_timer(&page).await;
    submit_command(&page, "look at the casle").await;
    wait_until_visible(&page, ".text-check-preview", Duration::from_secs(5)).await;

    lifecycle.stop();
    wait_until_port_closed(addr).await;

    page.locator(".text-check-preview form .btn-cyan")
        .await
        .click(None)
        .await
        .unwrap();

    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            read_banner(&page).await.0
        },)
        .await,
        "a confirm that cannot reach the engine raises the banner"
    );
    assert!(
        read_banner(&page).await.2.contains("unreachable"),
        "the banner says the engine is unreachable"
    );
    assert!(
        !read_error_disclosure(&page, "#notice").await.0
            && !read_error_disclosure(&page, "#command-form [data-error-slot]")
                .await
                .0,
        "no notice and no slot holds a report"
    );
    assert_eq!(
        page.locator("#corrected-textarea")
            .await
            .input_value(None)
            .await
            .unwrap(),
        "look at the castle",
        "the preview stays open with the corrected text"
    );
    assert_eq!(
        read_command_input(&page).await,
        "look at the casle",
        "a confirm the engine never took must keep the typed command"
    );

    lifecycle.restart().await;
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            !read_banner(&page).await.0
        })
        .await,
        "restarting clears the unreachable banner"
    );

    for (outcome, expected_line, expected_raw) in [
        (
            StubActionOutcome::Error,
            "The Action was not sent.",
            "Failed to process action",
        ),
        (
            StubActionOutcome::Refused,
            "The Game is busy, so the Action was not sent.",
            "Still thinking...",
        ),
    ] {
        stub.action_handle().set_outcome(outcome);
        page.locator(".text-check-preview form .btn-cyan")
            .await
            .click(None)
            .await
            .unwrap();
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            read_error_disclosure(&page, "#notice").await.1 == expected_line
        })
        .await;
        let (visible, message, raw) = read_error_disclosure(&page, "#notice").await;
        assert!(visible);
        assert_eq!(message, expected_line);
        assert!(raw.contains(expected_raw), "got {raw:?}");
        assert!(
            !read_error_disclosure(&page, "#command-form [data-error-slot]")
                .await
                .0
        );
        assert_eq!(
            page.locator("#corrected-textarea")
                .await
                .input_value(None)
                .await
                .unwrap(),
            "look at the castle"
        );
        assert_eq!(read_command_input(&page).await, "look at the casle");
    }
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.21
async fn check_generation_error_clamps_to_one_line_with_popover(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let status = stub.status_handle();
    let (input_width, area_height) = measure_action_area(&page).await;

    status.set(StubStatus::Error(
        GenerationFailureKind::Other,
        "narration failed".to_string(),
    ));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            page.evaluate::<(), bool>(
                "() => !!document.querySelector('#status-display .error-disclosure')",
                None,
            )
            .await
            .unwrap_or(false)
        },)
        .await,
        "the status load should swap in the clamped error disclosure"
    );

    let (message, raw) = page
                .evaluate::<(), (String, String)>(
                    r#"() => {
                        const message = document.querySelector('#status-display .error-disclosure-message');
                        const raw = document.querySelector('#status-display .error-detail-raw');
                        return [
                            message ? message.textContent.trim() : '',
                            raw ? raw.textContent.trim() : '',
                        ];
                    }"#,
                    None,
                )
                .await
                .unwrap();
    assert!(
        !message.contains("narration failed") && !message.is_empty(),
        "the visible line must be a short user-facing message, got {message:?}"
    );
    let raw_hidden: bool = page
                .evaluate::<(), bool>(
                    "() => { const p = document.querySelector('#status-error-popover'); return !!p && p.hidden; }",
                    None,
                )
                .await
                .unwrap();
    assert!(
        raw_hidden,
        "the raw text must not be visible until Details opens"
    );

    let (input_after, area_after) = measure_action_area(&page).await;
    assert_eq!(
        input_after, input_width,
        "the command input's width must not change when the error appears"
    );
    assert_eq!(
        area_after, area_height,
        "the action area's height must not change when the error appears"
    );

    page.locator("#status-display .error-details-toggle")
        .await
        .click(None)
        .await
        .unwrap();
    let (open, raw_shown) = page
        .evaluate::<(), (bool, String)>(
            r#"() => {
                        const popover = document.getElementById('status-error-popover');
                        const raw = popover ? popover.querySelector('.error-detail-raw') : null;
                        return [!!popover && !popover.hidden, raw ? raw.textContent.trim() : ''];
                    }"#,
            None,
        )
        .await
        .unwrap();
    assert!(open, "Details should open the anchored disclosure");
    assert_eq!(raw, raw_shown, "the disclosure shows the raw text");
    let (popover_left, popover_right, popover_top, popover_bottom, width, height) = page
        .evaluate::<(), (f64, f64, f64, f64, f64, f64)>(
            r#"() => {
                const popover = document.getElementById('status-error-popover');
                const p = popover.getBoundingClientRect();
                return [p.left, p.right, p.top, p.bottom,
                        window.innerWidth, window.innerHeight];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert_popover_inside_window(
        (popover_left, popover_right, popover_top, popover_bottom),
        (width, height),
        "the disclosure",
    );

    page.keyboard().press("Escape", None).await.unwrap();
    let closed: bool = page
                .evaluate::<(), bool>(
                    "() => { const p = document.getElementById('status-error-popover'); return !!p && p.hidden; }",
                    None,
                )
                .await
                .unwrap();
    assert!(closed, "Escape should close the disclosure");

    page.set_viewport_size(playwright_rs::Viewport {
        width: 375,
        height: 812,
    })
    .await
    .unwrap();
    wait_for_viewport_width(&page, 375).await;
    page.locator("#status-display .error-details-toggle")
        .await
        .click(None)
        .await
        .unwrap();
    let (
        toggle_left,
        narrow_left,
        narrow_right,
        narrow_top,
        narrow_bottom,
        narrow_width,
        narrow_height,
    ) = page
        .evaluate::<(), (f64, f64, f64, f64, f64, f64, f64)>(
            r#"() => {
                const toggle = document.querySelector('#status-display .error-details-toggle');
                const popover = document.getElementById('status-error-popover');
                const t = toggle.getBoundingClientRect();
                const p = popover.getBoundingClientRect();
                return [t.left, p.left, p.right, p.top, p.bottom,
                        window.innerWidth, window.innerHeight];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        toggle_left + (narrow_right - narrow_left) > narrow_width,
        "the toggle must sit closer to the right edge than the disclosure is wide for this \
         check to mean anything (toggle at {toggle_left}px, disclosure {}px wide, window \
         {narrow_width}px)",
        narrow_right - narrow_left
    );
    assert_popover_inside_window(
        (narrow_left, narrow_right, narrow_top, narrow_bottom),
        (narrow_width, narrow_height),
        "the clamped disclosure",
    );
    page.keyboard().press("Escape", None).await.unwrap();

    status.set(StubStatus::Idle);
    load_screen_now(&page).await;
    wait_for_status_ready(&page).await;
    let gone: bool = page
        .evaluate::<(), bool>(
            "() => !document.querySelector('#status-display .error-disclosure')",
            None,
        )
        .await
        .unwrap();
    assert!(
        gone,
        "the error must clear when the status returns to Ready"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.33
async fn check_failed_panel_load_reports_in_the_screen_error(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let url = stub.url();
    stub.failure_handle().set_panel_loads_failing(true);
    page.goto(&url, None).await.unwrap();
    wait_for_screen_current(&page).await;

    for (tab, panel) in [
        ("worlds", ".worlds-panel"),
        ("games", ".games-panel"),
        ("settings", ".settings-panel"),
        ("prompt-presets", ".prompt-presets-panel"),
    ] {
        page.locator(&format!(r#"[data-tab="{tab}"]"#))
            .await
            .click(None)
            .await
            .unwrap_or_else(|e| panic!("click tab '{tab}' failed: {e}"));

        wait_for_error_disclosure(
            &page,
            "#notice",
            "a failed {tab} panel load must report in the screen error",
        )
        .await;
        let (_, message, raw) = read_error_disclosure(&page, "#notice").await;
        assert!(
            message.contains("GET /screen answered 500") && !message.contains("panel load failed"),
            "the slot shows a short line, got {message:?}"
        );
        assert!(
            raw.contains("panel load failed"),
            "the server's own text belongs in the disclosure, got {raw:?}"
        );
        assert!(
            page.evaluate::<String, bool>(
                "(selector) => document.querySelector(selector).childNodes.length === 0",
                Some(&panel.to_string()),
            )
            .await
            .unwrap(),
            "the {tab} part never loaded, so it holds nothing"
        );
    }

    let (banner_visible, _, _) = read_banner(&page).await;
    assert!(
        !banner_visible,
        "a panel load failure on a reachable engine must not raise the banner"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.34
async fn check_failed_row_button_reports_in_the_notice(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();

    let rows_delete = stub.row_delete_handle();
    rows_delete.set_world_delete_refused(true);
    page.locator(r#"[data-tab="worlds"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    let world_control = "#world-redmist_estate .btn-danger";
    wait_until_visible(&page, world_control, Duration::from_secs(5)).await;
    page.evaluate::<(), ()>(
        "() => { window.__rowBefore = document.getElementById('world-redmist_estate'); }",
        None,
    )
    .await
    .unwrap();
    page.locator(world_control).await.focus().await.unwrap();
    page.locator(world_control).await.click(None).await.unwrap();
    wait_for_error_disclosure(&page, "#notice", "an invalid delete reports in the notice").await;
    let (_, msg, raw) = read_error_disclosure(&page, "#notice").await;
    assert_eq!(
        msg,
        "The World \"Redmist Estate\" was not deleted: World still has games."
    );
    assert_eq!(raw, "", "1-line 400 has no raw Details");
    assert_eq!(
        eval_string(
            &page,
            "() => String(document.getElementById('world-redmist_estate') === window.__rowBefore)"
        )
        .await,
        "true"
    );
    assert!(active_element_is(&page, world_control).await);

    rows_delete.set_world_delete_refused(false);
    for (tab, row, row_id_expr, control, failure, sentence) in [
        (
            "worlds",
            ".world-item",
            "document.getElementById('world-redmist_estate')",
            world_control,
            "Stub world delete failure",
            "The World \"Redmist Estate\" was not deleted.",
        ),
        (
            "games",
            ".game-item",
            "document.querySelector('.game-item.active')",
            ".game-item.active .btn-reset-small",
            "Stub reset failure",
            "The Game was not reset.",
        ),
    ] {
        page.locator(&format!(r#"[data-tab="{tab}"]"#))
            .await
            .click(None)
            .await
            .unwrap_or_else(|e| panic!("click tab '{tab}' failed: {e}"));

        wait_until_visible(&page, control, Duration::from_secs(5)).await;
        eval_string(
            &page,
            &format!("() => {{ window.__rowBefore = {row_id_expr}; return ''; }}"),
        )
        .await;
        let rows_before = page.query_selector_all(row).await.unwrap_or_default().len();
        page.locator(control).await.focus().await.unwrap();
        page.locator(control)
            .await
            .click(None)
            .await
            .unwrap_or_else(|e| panic!("click '{control}' failed: {e}"));

        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            read_error_disclosure(&page, "#notice").await.1 == sentence
        })
        .await;
        let (_, message, raw) = read_error_disclosure(&page, "#notice").await;
        assert_eq!(message, sentence);
        assert!(
            !read_error_disclosure(&page, &format!("{row} > [data-error-slot]"))
                .await
                .0,
            "the row holds no report"
        );
        assert!(
            raw.contains(failure),
            "the server's own text belongs in the disclosure, got {raw:?}"
        );
        assert_eq!(
            page.query_selector_all(row).await.unwrap_or_default().len(),
            rows_before,
            "a failed row action must leave the row in place"
        );
        assert_eq!(
            eval_string(
                &page,
                &format!("() => String({row_id_expr} === window.__rowBefore)")
            )
            .await,
            "true",
            "a failed row action leaves the exact DOM row untouched"
        );
        assert!(
            active_element_is(&page, control).await,
            "a failed {tab} action must leave focus on the control that asked for it"
        );
    }

    assert!(
        !read_banner(&page).await.0,
        "a failed row action on a reachable engine must not raise the banner"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.38
async fn check_engine_recovery_clears_the_banner(page: playwright_rs::Page, stub: StubServer) {
    let lifecycle = stub.lifecycle_handle();
    lifecycle.stop();
    wait_until_port_closed(lifecycle.addr()).await;
    submit_command(&page, "look around").await;

    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            read_banner(&page).await.0
        },)
        .await,
        "a dead engine raises the banner before the recovery"
    );

    lifecycle.restart().await;
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            !read_banner(&page).await.0
        },)
        .await,
        "the engine's recovery must clear the banner"
    );
    assert_eq!(
        read_command_input(&page).await,
        "look around",
        "the recovery must not drop the typed command"
    );
}

fn role_health_row(role: Role, id: i64, error: &str) -> RoleHealth {
    RoleHealth {
        role,
        id: Some(id),
        created_at: DateTime::from_timestamp(1_765_000_000, 0),
        backend_model: Some("Mock mock".to_string()),
        last_error: Some(error.to_string()),
    }
}

async fn wait_for_banner_visible(page: &playwright_rs::Page, expected: bool) -> bool {
    wait_for_condition_async(
        Duration::from_secs(10),
        Duration::from_millis(50),
        || async { read_banner(page).await.0 == expected },
    )
    .await
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.101
async fn check_dismissing_role_failure_survives_reloads_tabs_and_deletes_until_newer_id(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    accept_delete_confirmation(&page).await;
    eval_string(&page, "() => { localStorage.clear(); return ''; }").await;

    let failures = stub.failure_handle();
    stub.games_handle().set_reset_succeeds(true);
    failures.set_degraded_roles(vec![role_health_row(Role::Quantifier, 10, "first failure")]);
    load_screen_now(&page).await;
    assert!(
        wait_for_banner_visible(&page, true).await,
        "banner rises for id 10"
    );

    page.locator("#failure-banner-role-quantifier .failure-banner-dismiss")
        .await
        .click(None)
        .await
        .unwrap();
    assert!(
        wait_for_banner_visible(&page, false).await,
        "dismissing the only degraded Role hides the banner"
    );

    open_settings(&page).await;
    open_section(&page, "games", ".games-panel").await;
    page.locator(".games-list .game-item:first-child .btn-danger")
        .await
        .click(None)
        .await
        .unwrap();
    assert!(
        wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async {
                page.query_selector_all(".games-list .game-item")
                    .await
                    .unwrap_or_default()
                    .len()
                    == 1
            },
        )
        .await,
        "deleted saved game row should disappear"
    );
    page.locator(".games-list .game-item .btn-primary")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_screen_current(&page).await;
    assert!(
        !read_banner(&page).await.0,
        "dismissed watermark stays hidden across tab switches, Game deletes, and Game switches"
    );

    open_section(&page, "games", ".games-panel").await;
    page.locator(".game-item.active .btn-reset-small")
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_screen_current(&page).await;
    assert!(
        !read_banner(&page).await.0,
        "dismissed watermark stays hidden after a Game reset"
    );

    page.reload(None).await.unwrap();
    wait_for_screen_current(&page).await;
    assert!(
        !read_banner(&page).await.0,
        "dismissed watermark survives page reload"
    );

    failures.set_degraded_roles(vec![role_health_row(Role::Quantifier, 11, "newer failure")]);
    load_screen_now(&page).await;
    assert!(
        wait_for_banner_visible(&page, true).await,
        "a newer failed call id (11 > 10) must raise the banner again"
    );

    failures.set_degraded_roles(vec![
        role_health_row(Role::Quantifier, 11, "quantifier failure"),
        role_health_row(Role::Narrator, 12, "narrator failure"),
    ]);
    load_screen_now(&page).await;
    page.locator("#failure-banner-role-quantifier .failure-banner-dismiss")
        .await
        .click(None)
        .await
        .unwrap();

    let (quantifier_hidden, narrator_visible, banner_visible) = page
        .evaluate::<(), (bool, bool, bool)>(
            r#"() => {
                const q = document.getElementById('failure-banner-role-quantifier');
                const n = document.getElementById('failure-banner-role-narrator');
                const b = document.getElementById('failure-banner');
                return [!!q && q.hidden, !!n && !n.hidden, !!b && !b.hidden];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(
        quantifier_hidden && narrator_visible && banner_visible,
        "dismissing one Role leaves the second Role visible"
    );

    failures.set_degraded_roles(vec![role_health_row(
        Role::Quantifier,
        11,
        "quantifier failure",
    )]);
    load_screen_now(&page).await;
    assert!(
        wait_for_banner_visible(&page, false).await,
        "recovering the second Role hides the banner while the dismissed Role remains hidden"
    );

    failures.set_degraded_roles(vec![
        role_health_row(Role::Quantifier, 11, "quantifier failure"),
        role_health_row(Role::Narrator, 13, "narrator failure again"),
    ]);
    load_screen_now(&page).await;
    assert!(
        wait_for_banner_visible(&page, true).await,
        "a new failure for the second Role raises the banner while the first stays dismissed"
    );
    page.locator("#failure-banner-role-narrator .failure-banner-dismiss")
        .await
        .click(None)
        .await
        .unwrap();
    assert!(
        wait_for_banner_visible(&page, false).await,
        "dismissing the remaining Role hides the banner"
    );
    eval_string(&page, "() => { localStorage.clear(); return ''; }").await;
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.102
async fn check_unreachable_banner_stays_visible_without_dismiss_when_role_failures_dismissed(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    eval_string(&page, "() => { localStorage.clear(); return ''; }").await;
    let failures = stub.failure_handle();
    stub.games_handle().set_reset_succeeds(true);
    failures.set_degraded_roles(vec![role_health_row(Role::Quantifier, 10, "first failure")]);
    load_screen_now(&page).await;
    assert!(wait_for_banner_visible(&page, true).await);

    page.locator("#failure-banner-role-quantifier .failure-banner-dismiss")
        .await
        .click(None)
        .await
        .unwrap();
    assert!(wait_for_banner_visible(&page, false).await);

    let lifecycle = stub.lifecycle_handle();
    lifecycle.stop();
    wait_until_port_closed(lifecycle.addr()).await;
    submit_command(&page, "look").await;
    assert!(
        wait_for_banner_visible(&page, true).await,
        "unreachable banner must show even when Role failures are dismissed"
    );

    let (role, unreachable_has_text, unreachable_has_dismiss, degraded_hidden) = page
        .evaluate::<(), (String, bool, bool, bool)>(
            r#"() => {
                const banner = document.getElementById('failure-banner');
                const unreach = document.getElementById('failure-banner-unreachable');
                const disc = document.querySelector('#failure-banner-degraded .error-disclosure');
                return [
                    banner ? banner.getAttribute('role') || '' : '',
                    !!unreach && unreach.textContent.trim() !== '',
                    !!unreach && !!unreach.querySelector('[data-dismiss-role], .failure-banner-dismiss'),
                    !!disc && disc.hidden,
                ];
            }"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(role, "alert");
    assert!(unreachable_has_text, "unreachable block shows text");
    assert!(
        !unreachable_has_dismiss,
        "#failure-banner-unreachable must carry no dismiss control"
    );
    assert!(
        degraded_hidden,
        "dismissed Role failure block stays hidden beneath unreachable"
    );

    lifecycle.restart().await;
    load_screen_now(&page).await;
    assert!(
        wait_for_banner_visible(&page, false).await,
        "recovery hides unreachable while dismissed Role stays hidden"
    );
    eval_string(&page, "() => { localStorage.clear(); return ''; }").await;
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_degraded_role_raises_status_banner,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_failed_screen_load_leaves_the_parts_unchanged_and_shows_the_screen_error,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_status_details_popover_survives_a_load,
        )
        .await;
    runner
        .run_without_convergence(
            StubActionOutcome::Pending,
            check_a_confirm_with_no_answer_error_or_refusal_keeps_the_preview,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_generation_error_clamps_to_one_line_with_popover,
        )
        .await;
    runner
        .run_without_convergence(
            StubActionOutcome::Pending,
            check_failed_panel_load_reports_in_the_screen_error,
        )
        .await;
    runner
        .run_accepting_delete_confirmation(
            StubActionOutcome::Pending,
            check_failed_row_button_reports_in_the_notice,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_engine_recovery_clears_the_banner,
        )
        .await;
    runner
        .run_accepting_delete_confirmation(
            StubActionOutcome::Pending,
            check_dismissing_role_failure_survives_reloads_tabs_and_deletes_until_newer_id,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_unreachable_banner_stays_visible_without_dismiss_when_role_failures_dismissed,
        )
        .await;
}
