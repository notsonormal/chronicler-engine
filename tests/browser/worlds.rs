use std::collections::HashMap;

use super::*;

async fn select_world_mode_perspective_tense(
    page: &playwright_rs::Page,
    mode: &str,
    perspective: &str,
    tense: &str,
) {
    for (name, value) in [
        ("narrator_mode", mode),
        ("narrative_perspective", perspective),
        ("narrative_tense", tense),
    ] {
        let selector = format!(r#"#edit-dialog select[name="{name}"]"#);
        page.locator(&selector)
            .await
            .select_option(value, None) // settle-guard-exempt: the form selects carry no hx attribute; Update World submits the form.
            .await
            .unwrap_or_else(|e| panic!("select_option('{selector}' -> '{value}') failed: {e}"));
    }
}

async fn read_world_mode_perspective_tense(page: &playwright_rs::Page) -> (String, String, String) {
    page.evaluate::<(), (String, String, String)>(
        r#"() => {
            const form = document.querySelector('#edit-dialog .world-form-container form');
            return [
                form.elements.narrator_mode.value,
                form.elements.narrative_perspective.value,
                form.elements.narrative_tense.value,
            ];
        }"#,
        None,
    )
    .await
    .unwrap()
}

// [docs/specs/browser_worlds.md] SCENARIO: 29.7
async fn check_world_update_saves_mode_perspective_and_tense_and_cancel_discards(
    page: playwright_rs::Page,
    _port: u16,
) {
    open_world_edit(&page).await;
    assert_eq!(
        read_world_mode_perspective_tense(&page).await,
        ("novel".to_string(), "third".to_string(), "past".to_string()),
        "test setup: test World starts in Novel, Third person, Past"
    );

    start_counting_requests(&page).await;
    select_world_mode_perspective_tense(&page, "interactive_fiction", "second", "present").await;
    click_and_close_dialog(&page, r#"#edit-dialog button:has-text("Cancel")"#).await;
    assert_eq!(
        requests_counted(&page).await,
        0,
        "changing the selects and pressing Cancel must send no request"
    );

    open_world_edit(&page).await;
    assert_eq!(
        read_world_mode_perspective_tense(&page).await,
        ("novel".to_string(), "third".to_string(), "past".to_string()),
        "Cancel must discard the changed selects"
    );

    start_counting_requests(&page).await;
    select_world_mode_perspective_tense(&page, "interactive_fiction", "second", "present").await;
    assert_eq!(
        requests_counted(&page).await,
        0,
        "changing the selects alone must not auto-save"
    );

    click_and_close_dialog(
        &page,
        r#"#edit-dialog .world-form-container button[type="submit"]"#,
    )
    .await;

    let sent = recorded_requests(&page).await;
    let posts: Vec<_> = sent.iter().filter(|req| req.method == "POST").collect();
    assert_eq!(
        posts.len(),
        1,
        "Update World must send one POST request, got: {sent:?}"
    );
    assert_eq!(posts[0].path, "/worlds/test");
    let params: HashMap<String, String> =
        serde_urlencoded::from_str::<Vec<(String, String)>>(&posts[0].body)
            .expect("the POST body parses as urlencoded form fields")
            .into_iter()
            .collect();
    assert_eq!(
        params.get("narrator_mode").map(String::as_str),
        Some("interactive_fiction"),
        "POST /worlds/test must send narrator_mode: {:?}",
        posts[0].body
    );
    assert_eq!(
        params.get("narrative_perspective").map(String::as_str),
        Some("second"),
        "POST /worlds/test must send narrative_perspective: {:?}",
        posts[0].body
    );
    assert_eq!(
        params.get("narrative_tense").map(String::as_str),
        Some("present"),
        "POST /worlds/test must send narrative_tense: {:?}",
        posts[0].body
    );

    page.reload(None)
        .await
        .expect("reload after updating the World");
    open_world_edit(&page).await;
    assert_eq!(
        read_world_mode_perspective_tense(&page).await,
        (
            "interactive_fiction".to_string(),
            "second".to_string(),
            "present".to_string()
        ),
        "re-opening the World edit form after reload must show the saved values"
    );
}

// [docs/specs/browser_worlds.md] SCENARIO: 29.3
async fn check_world_edit_cancel_keeps_focus_in_the_panel(page: playwright_rs::Page, _port: u16) {
    open_world_edit(&page).await;

    let cancel = r#"#edit-dialog button:has-text("Cancel")"#;
    page.locator(cancel).await.focus().await.unwrap();
    start_counting_requests(&page).await;
    click_and_close_dialog(&page, cancel).await;
    assert_eq!(requests_counted(&page).await, 0, "Cancel sends no request");

    let kept =
        wait_for_condition_async(std::time::Duration::from_secs(2), POLL_INTERVAL, || async {
            page.evaluate::<(), bool>(
                r#"() => {
                            const active = document.activeElement;
                            const panel = document.querySelector('.worlds-panel');
                            return !!active
                                && active !== document.body
                                && !!panel
                                && panel.contains(active);
                        }"#,
                None,
            )
            .await
            .unwrap_or(false)
        })
        .await;
    assert!(
        kept,
        "cancelling the world edit must leave focus inside the worlds panel"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_world_update_saves_mode_perspective_and_tense_and_cancel_discards)
        .await;
    runner
        .run(check_world_edit_cancel_keeps_focus_in_the_panel)
        .await;
}
