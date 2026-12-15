use std::time::Duration;

use super::support::{
    NOTICE, StubRunner, accept_delete_confirmation, active_element_is, wait_for_count,
    wait_until_focus_within, wait_until_focused,
};
use super::*;

// [docs/specs/browser_worlds.md] SCENARIO: 29.4
async fn check_deleting_a_world_keeps_keyboard_focus_in_the_panel(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.row_delete_handle().set_row_deletes_succeed(true);
    accept_delete_confirmation(&page).await;
    open_worlds_tab(&page).await;

    let rows = ".worlds-list .world-item";
    let rows_before = page
        .query_selector_all(rows)
        .await
        .expect("count the worlds the fixture shows")
        .len();
    assert_eq!(
        rows_before, 2,
        "the fixture must show the two worlds the scenario names"
    );

    let first_delete = ".worlds-list .world-item:first-child .btn-danger";
    page.locator(first_delete).await.focus().await.unwrap();
    page.locator(first_delete).await.click(None).await.unwrap();

    assert!(
        wait_for_count(&page, rows, rows_before - 1).await,
        "the delete must remove the world's row"
    );
    assert!(
        wait_until_focused(
            &page,
            ".worlds-list .world-item .btn-cyan",
            Duration::from_secs(5)
        )
        .await,
        "deleting a world must move focus to the surviving world's Edit control"
    );

    let last_delete = ".worlds-list .world-item .btn-danger";
    page.locator(last_delete).await.focus().await.unwrap();
    page.locator(last_delete).await.click(None).await.unwrap();

    // The clicked control sits inside the panel, so a focus wait is satisfied
    // before the load lands. Wait for the removal itself first.
    assert!(
        wait_for_count(&page, rows, 0).await,
        "the last delete must remove the final world"
    );
    assert!(
        wait_until_focus_within(&page, ".worlds-panel", Duration::from_secs(5)).await,
        "deleting the last world must leave focus inside the Worlds panel"
    );
}

// [docs/specs/browser_worlds.md] SCENARIO: 29.5
async fn check_an_invalid_world_delete_reports_in_the_notice_and_keeps_focus(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.row_delete_handle().set_world_delete_refused(true);
    accept_delete_confirmation(&page).await;
    open_worlds_tab(&page).await;

    let rows = ".worlds-list .world-item";
    let first_delete = "#world-redmist_estate .btn-danger";
    let row_before = page
        .evaluate::<(), bool>(
            "() => { window.__worldRow = document.getElementById('world-redmist_estate'); return !!window.__worldRow; }",
            None,
        )
        .await
        .unwrap();
    assert!(row_before, "the first world's row must carry its stable id");
    page.locator(first_delete).await.focus().await.unwrap();
    page.locator(first_delete).await.click(None).await.unwrap();

    wait_for_error_disclosure(&page, NOTICE, "the refusal shows in the notice").await;
    let (_, message, _) = read_error_disclosure(&page, NOTICE).await;
    assert_eq!(
        message, "The World \"Redmist Estate\" was not deleted: World still has games.",
        "the notice must carry the refusal"
    );
    assert_eq!(
        page.query_selector_all(rows)
            .await
            .unwrap_or_default()
            .len(),
        2,
        "the refusal must leave both rows in place"
    );
    assert!(
        page.evaluate::<(), bool>(
            "() => document.getElementById('world-redmist_estate') === window.__worldRow",
            None,
        )
        .await
        .unwrap(),
        "the refused row must be the same element"
    );
    assert!(
        active_element_is(&page, first_delete).await,
        "a refused delete must leave focus on its Delete control"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run_accepting_delete_confirmation(
            StubActionOutcome::Pending,
            check_deleting_a_world_keeps_keyboard_focus_in_the_panel,
        )
        .await;
    runner
        .run_accepting_delete_confirmation(
            StubActionOutcome::Pending,
            check_an_invalid_world_delete_reports_in_the_notice_and_keeps_focus,
        )
        .await;
}
