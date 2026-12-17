use std::time::Duration;

use super::*;

async fn expand_world_node(page: &playwright_rs::Page, world_key: &str) {
    let is_open: bool = page
        .evaluate::<(), bool>(
            &format!(
                r#"() => {{
                    const node = document.querySelector('details[data-tree-node="world:{world_key}"]');
                    return Boolean(node && node.open);
                }}"#
            ),
            None,
        )
        .await
        .unwrap_or(false);
    if !is_open {
        page.locator(&format!(
            r#"details[data-tree-node="world:{world_key}"] > summary"#
        ))
        .await
        .click(None) // settle-guard-exempt: local details toggle reveals group buttons with no request.
        .await
        .unwrap();
    }
}

// [docs/specs/browser_characters.md] SCENARIO: 52.5
async fn check_create_edit_and_delete_character_from_the_worlds_tree(
    page: playwright_rs::Page,
    _port: u16,
) {
    open_worlds_tab(&page).await;
    expand_world_node(&page, "test").await;

    page.locator(r#".worlds-rail [data-worlds-sel="world:test:characters"]"#)
        .await
        .click(None) // settle-guard-exempt: selecting tree group triggers screen poll load.
        .await
        .unwrap();
    wait_until_visible(&page, "#character-new-open-test", Duration::from_secs(5)).await;
    click_and_settle(&page, "#character-new-open-test", "#edit-dialog-body").await;

    page.locator("#character-name")
        .await
        .fill("Elara Vance", None)
        .await
        .unwrap();
    page.locator("#character-description")
        .await
        .fill("Keeper of the old cellar.", None)
        .await
        .unwrap();
    page.locator("#character-secrets")
        .await
        .fill("Hides the silver key.", None)
        .await
        .unwrap();

    page.locator("#char-tab-btn-rel")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch.
        .await
        .unwrap();
    page.locator("[data-rel-add]")
        .await
        .click(None) // settle-guard-exempt: local relationship row add.
        .await
        .unwrap();
    page.locator(r#"[data-rel-rows] [data-rel-row]:nth-child(1) [data-rel-with]"#)
        .await
        .select_option("bartender", None) // settle-guard-exempt: local select change.
        .await
        .unwrap();
    page.locator(r#"[data-rel-rows] [data-rel-row]:nth-child(1) [data-rel-text]"#)
        .await
        .fill("Old tavern regular.", None)
        .await
        .unwrap();
    page.locator("#character-inventory")
        .await
        .fill("brass lantern\nledger", None)
        .await
        .unwrap();

    page.locator("#char-tab-btn-portrait")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch.
        .await
        .unwrap();
    page.locator(r#"[data-slot="headshot_image"] [data-slot-pick]"#)
        .await
        .click(None) // settle-guard-exempt: toggles seed image picker locally.
        .await
        .unwrap();
    page.locator(r#"[data-slot="headshot_image"] [data-slot-choose][data-path="tests/data/images/test_headshot_1.png"]"#)
        .await
        .click(None) // settle-guard-exempt: selects portrait path locally in form.
        .await
        .unwrap();

    click_and_close_dialog(
        &page,
        r#"#edit-dialog form[data-card-editor-form] button[type="submit"]"#,
    )
    .await;

    let tree_leaf = r#".worlds-rail [data-worlds-sel="world:test:character:elara_vance"]"#;
    wait_until_visible(&page, tree_leaf, Duration::from_secs(5)).await;
    page.locator(tree_leaf)
        .await
        .click(None) // settle-guard-exempt: selecting tree leaf triggers screen poll load.
        .await
        .unwrap();
    wait_until_visible(
        &page,
        "#character-edit-open-test-elara_vance",
        Duration::from_secs(5),
    )
    .await;
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            let text = page
                .locator(".world-pane")
                .await
                .inner_text()
                .await
                .unwrap_or_default();
            let has_portrait = page
                .locator(r#".world-pane img[src="/tests/data/images/test_headshot_1.png"]"#)
                .await
                .count()
                .await
                .unwrap_or(0)
                >= 1;
            text.contains("Keeper of the old cellar.")
                && text.contains("brass lantern")
                && has_portrait
        })
        .await,
        "preview pane must show created Character fields and chosen portrait"
    );

    click_and_settle(
        &page,
        "#character-edit-open-test-elara_vance",
        "#edit-dialog-body",
    )
    .await;
    page.locator("#character-description")
        .await
        .fill("Updated keeper of the vaulted cellar.", None)
        .await
        .unwrap();
    click_and_close_dialog(
        &page,
        r#"#edit-dialog form[data-card-editor-form] button[type="submit"]"#,
    )
    .await;
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator(".world-pane-body")
                .await
                .inner_text()
                .await
                .unwrap_or_default()
                .contains("Updated keeper of the vaulted cellar.")
        })
        .await,
        "editing Character must update the preview pane"
    );

    click_and_settle(
        &page,
        "#character-delete-open-test-elara_vance",
        "#edit-dialog-body",
    )
    .await;
    assert!(
        page.locator("#edit-dialog")
            .await
            .inner_text()
            .await
            .unwrap_or_default()
            .contains("Nothing else names this Character.")
    );
    click_and_close_dialog(&page, r#"#edit-dialog button[type="submit"]"#).await;

    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator(tree_leaf).await.count().await.unwrap_or(1) == 0
                && page
                    .locator(".world-pane-head h2")
                    .await
                    .inner_text()
                    .await
                    .unwrap_or_default()
                    == "Test Realm"
        })
        .await,
        "deleting the selected Character removes her from the tree and falls back to Test Realm"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_create_edit_and_delete_character_from_the_worlds_tree)
        .await;
}
