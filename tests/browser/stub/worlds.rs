use std::time::Duration;

use super::support::{
    ask_once_without_waiting, eval_string, hold_screen_loads, release_screen_loads, start_current,
    wait_for_held_screen_load, StubRunner,
};
use super::*;

async fn pane_heading(page: &playwright_rs::Page) -> String {
    page.locator(".world-pane-head h2")
        .await
        .inner_text()
        .await
        .unwrap_or_default()
}

async fn wait_for_pane_heading(page: &playwright_rs::Page, expected: &str) {
    let shown = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        pane_heading(page).await == expected
    })
    .await;
    assert!(
        shown,
        "the preview pane heading must become {expected:?}, got {:?}",
        pane_heading(page).await
    );
}

async fn tree_node_is_open(page: &playwright_rs::Page, node_key: &str) -> bool {
    eval_string(
        page,
        &format!(
            r#"() => {{
                const d = document.querySelector('details[data-tree-node="{node_key}"]');
                return d ? String(d.open) : 'missing';
            }}"#
        ),
    )
    .await
        == "true"
}

// [docs/specs/browser_worlds.md] SCENARIO: 29.8
async fn check_tree_selection_and_open_nodes_survive_load_tab_change_and_reload(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    open_worlds_tab(&page).await;
    wait_for_pane_heading(&page, "Redmist Estate").await;
    assert!(tree_node_is_open(&page, "world:redmist_estate").await);
    assert!(!tree_node_is_open(&page, "world:test").await);

    page.locator(r#"details[data-tree-node="world:redmist_estate"] > summary"#)
        .await
        .click(None)
        .await
        .unwrap();
    page.locator(r#"details[data-tree-node="world:test"] > summary"#)
        .await
        .click(None)
        .await
        .unwrap();
    assert!(!tree_node_is_open(&page, "world:redmist_estate").await);
    assert!(tree_node_is_open(&page, "world:test").await);

    page.locator(r#"[data-worlds-sel="world:test:character:bartender"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_pane_heading(&page, "Bartender Bob").await;

    page.locator(r#"details[data-tree-node="world:redmist_estate"] > summary"#)
        .await
        .click(None)
        .await
        .unwrap();
    page.locator(r#"[data-worlds-sel="world:redmist_estate:character:gabriella"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_pane_heading(&page, "Gabriella").await;

    page.locator(
        r#".world-pane [data-worlds-sel="world:redmist_estate:trigger:gabriella_introduction"]"#,
    )
    .await
    .click(None)
    .await
    .unwrap();
    wait_for_pane_heading(&page, "Gabriella Introduction").await;

    page.locator(r#"details[data-tree-node="world:redmist_estate"] > summary"#)
        .await
        .click(None)
        .await
        .unwrap();
    assert!(!tree_node_is_open(&page, "world:redmist_estate").await);
    assert!(tree_node_is_open(&page, "world:test").await);

    stub.changes_handle().bump();
    load_screen_now(&page).await;
    wait_for_pane_heading(&page, "Gabriella Introduction").await;
    assert!(
        !tree_node_is_open(&page, "world:redmist_estate").await
            && tree_node_is_open(&page, "world:test").await,
        "a screen load must keep open and collapsed tree nodes"
    );

    open_games_tab(&page).await;
    open_worlds_tab(&page).await;
    wait_for_pane_heading(&page, "Gabriella Introduction").await;
    assert!(
        !tree_node_is_open(&page, "world:redmist_estate").await
            && tree_node_is_open(&page, "world:test").await,
        "a tab change must keep the selection and open nodes"
    );

    page.reload(None).await.unwrap();
    wait_for_screen_current(&page).await;
    wait_for_pane_heading(&page, "Gabriella Introduction").await;
    assert!(
        !tree_node_is_open(&page, "world:redmist_estate").await
            && tree_node_is_open(&page, "world:test").await,
        "a reload must keep the selection and open nodes"
    );
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.querySelector('[data-worlds-sel="world:redmist_estate:trigger:gabriella_introduction"]').getAttribute('aria-current') || ''"#,
        )
        .await,
        "true"
    );
}

// [docs/specs/browser_worlds.md] SCENARIO: 29.9
async fn check_a_selection_click_during_a_load_drops_the_stale_answer(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    start_current(&page).await;
    open_worlds_tab(&page).await;
    wait_for_pane_heading(&page, "Redmist Estate").await;

    hold_screen_loads(&page).await;
    stub.changes_handle().bump();
    ask_once_without_waiting(&page).await;
    wait_for_held_screen_load(&page).await;

    page.locator(r#"[data-worlds-sel="free"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    release_screen_loads(&page).await;

    wait_for_pane_heading(&page, "Free Personas").await;
}

// [docs/specs/browser_triggers.md] SCENARIO: 56.2
async fn check_trigger_autokey_normalizes_and_stops_after_manual_edit(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_worlds_tab(&page).await;
    page.locator(r#".world-tree-group-label[data-worlds-sel="world:redmist_estate:triggers"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_for_pane_heading(&page, "Triggers of Redmist Estate").await;

    page.locator(r#"button[hx-get="/fragment/worlds/redmist_estate/triggers/new"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(
        &page,
        r#"#edit-dialog [data-trigger-form]"#,
        Duration::from_secs(5),
    )
    .await;

    let name_input = page.locator(r#"#edit-dialog input[name="name"]"#).await;
    let key_input = page.locator(r#"#edit-dialog input[name="key"]"#).await;

    name_input.fill("Café Brûlée", None).await.unwrap();
    assert_eq!(key_input.input_value(None).await.unwrap(), "cafe_brulee");

    name_input.fill("123", None).await.unwrap();
    assert_eq!(key_input.input_value(None).await.unwrap(), "");

    name_input.fill("1st Meeting", None).await.unwrap();
    assert_eq!(key_input.input_value(None).await.unwrap(), "st_meeting");

    let cap_edge_name = format!("{} beta", "a".repeat(63));
    name_input.fill(&cap_edge_name, None).await.unwrap();
    assert_eq!(key_input.input_value(None).await.unwrap(), "a".repeat(63));

    let long_name = "x".repeat(70);
    name_input.fill(&long_name, None).await.unwrap();
    assert_eq!(key_input.input_value(None).await.unwrap(), "x".repeat(64));

    key_input.fill("custom_trigger_key", None).await.unwrap();
    name_input
        .fill("Completely Different Name", None)
        .await
        .unwrap();
    assert_eq!(
        key_input.input_value(None).await.unwrap(),
        "custom_trigger_key"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_tree_selection_and_open_nodes_survive_load_tab_change_and_reload,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_selection_click_during_a_load_drops_the_stale_answer,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_trigger_autokey_normalizes_and_stops_after_manual_edit,
        )
        .await;
}
