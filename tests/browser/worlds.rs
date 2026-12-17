use std::collections::HashMap;
use std::time::Duration;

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

// [docs/specs/browser_worlds.md] SCENARIO: 29.10
async fn check_create_edit_and_delete_world_from_the_tree(page: playwright_rs::Page, _port: u16) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();

    open_worlds_tab(&page).await;
    let initial_world = page
        .locator(".world-pane-head h2")
        .await
        .inner_text()
        .await
        .unwrap();
    click_and_settle(&page, "#world-new-open", "#edit-dialog-body").await;
    page.locator(r#"#edit-dialog input[name="key"]"#)
        .await
        .fill("alder_keep", None)
        .await
        .unwrap();
    page.locator(r#"#edit-dialog input[name="name"]"#)
        .await
        .fill("Alder Keep", None)
        .await
        .unwrap();
    page.locator(r#"#edit-dialog textarea[name="description"]"#)
        .await
        .fill("A stone keep on the ridge.", None)
        .await
        .unwrap();
    page.locator(r#"#edit-dialog textarea[name="map_json"]"#)
        .await
        .fill(
            r#"{"overworld":{"id":"overworld","name":"Overworld","regions":[]}}"#,
            None,
        )
        .await
        .unwrap();
    page.locator(r#"#edit-dialog textarea[name="scenarios_json"]"#)
        .await
        .fill(
            r#"[{"id":"intro","name":"Intro","description":"Keep gate","starting_room_id":"start","text":"Welcome."}]"#,
            None,
        )
        .await
        .unwrap();
    click_and_close_dialog(
        &page,
        r#"#edit-dialog .world-form-container button[type="submit"]"#,
    )
    .await;

    wait_until_visible(&page, "#world-alder_keep", Duration::from_secs(5)).await;
    page.locator(r#"[data-worlds-sel="world:alder_keep"]"#)
        .await
        .click(None) // settle-guard-exempt: selecting a tree node loads via screen polling.
        .await
        .unwrap();
    wait_until_visible(&page, "#world-edit-open-alder_keep", Duration::from_secs(5)).await;
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator(".world-pane-body")
                .await
                .inner_text()
                .await
                .unwrap_or_default()
                .contains("A stone keep on the ridge.")
        })
        .await,
        "selecting the created World must preview its description"
    );

    click_and_settle(&page, "#world-edit-open-alder_keep", "#edit-dialog-body").await;
    page.locator(r#"#edit-dialog textarea[name="description"]"#)
        .await
        .fill("Updated description of Alder Keep.", None)
        .await
        .unwrap();
    click_and_close_dialog(
        &page,
        r#"#edit-dialog .world-form-container button[type="submit"]"#,
    )
    .await;
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator(".world-pane-body")
                .await
                .inner_text()
                .await
                .unwrap_or_default()
                .contains("Updated description of Alder Keep.")
        })
        .await,
        "editing the World must update the preview pane"
    );

    page.locator("#world-delete-alder_keep")
        .await
        .click(None) // settle-guard-exempt: Delete uses hx-swap="none" and waits for screen polling.
        .await
        .unwrap();
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator("#world-alder_keep")
                .await
                .count()
                .await
                .unwrap_or(1)
                == 0
                && page
                    .locator(".world-pane-head h2")
                    .await
                    .inner_text()
                    .await
                    .unwrap_or_default()
                    == initial_world
        })
        .await,
        "deleting the selected World removes it from the tree and falls back to the remaining World"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_world_update_saves_mode_perspective_and_tense_and_cancel_discards)
        .await;
    runner
        .run(check_create_edit_and_delete_world_from_the_tree)
        .await;
}
