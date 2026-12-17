use std::time::Duration;

use super::*;

// [docs/specs/browser_triggers.md] SCENARIO: 56.1
async fn check_create_edit_reorder_and_delete_trigger_in_worlds_tab(
    page: playwright_rs::Page,
    _port: u16,
) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();

    open_worlds_tab(&page).await;
    page.locator(r#"[data-worlds-sel="world:test"]"#)
        .await
        .click(None) // settle-guard-exempt: selecting a tree node loads via screen polling.
        .await
        .unwrap();
    wait_until_visible(
        &page,
        r#".world-pane [data-worlds-sel="world:test:triggers"]"#,
        Duration::from_secs(5),
    )
    .await;
    page.locator(r#".world-pane [data-worlds-sel="world:test:triggers"]"#)
        .await
        .click(None) // settle-guard-exempt: selecting the Triggers group loads via screen polling.
        .await
        .unwrap();
    wait_until_visible(&page, "#trigger-new-open-test", Duration::from_secs(5)).await;

    click_and_settle(&page, "#trigger-new-open-test", "#edit-dialog-body").await;
    page.locator(r#"#edit-dialog input[name="name"]"#)
        .await
        .fill("Merchant Warning", None)
        .await
        .unwrap();
    let autokey = page
        .locator(r#"#edit-dialog input[name="key"]"#)
        .await
        .input_value(None)
        .await
        .unwrap();
    assert_eq!(
        autokey, "merchant_warning",
        "typing the name on create must auto-fill the key"
    );

    page.locator(r#"#edit-dialog select[name="operator"]"#)
        .await
        .select_option("Gte", None) // settle-guard-exempt: form select submits only on Create Trigger.
        .await
        .unwrap();
    page.locator(r#"#edit-dialog input[name="threshold"]"#)
        .await
        .fill("2", None)
        .await
        .unwrap();
    page.locator(r#"#edit-dialog textarea[name="narration_prompt"]"#)
        .await
        .fill("The merchant warns you about the forest.", None)
        .await
        .unwrap();
    click_and_close_dialog(
        &page,
        r#"#edit-dialog [data-trigger-form] button[type="submit"]"#,
    )
    .await;

    wait_until_visible(
        &page,
        r#".world-tree-leaf[data-worlds-sel="world:test:trigger:merchant_warning"]"#,
        Duration::from_secs(5),
    )
    .await;
    wait_until_visible(
        &page,
        "#trigger-row-edit-open-test-merchant_warning",
        Duration::from_secs(5),
    )
    .await;

    click_and_settle(
        &page,
        "#trigger-row-edit-open-test-merchant_warning",
        "#edit-dialog-body",
    )
    .await;
    let key_readonly = page
        .evaluate::<(), bool>(
            r#"() => document.querySelector('#edit-dialog input[name="key"]').readOnly"#,
            None,
        )
        .await
        .unwrap();
    assert!(key_readonly, "key must be read-only on edit");

    page.locator(r#"#edit-dialog select[name="operator"]"#)
        .await
        .select_option("Lt", None) // settle-guard-exempt: form select submits only on Save.
        .await
        .unwrap();
    page.locator(r#"#edit-dialog input[name="threshold"]"#)
        .await
        .fill("0", None)
        .await
        .unwrap();
    page.locator(r#"#edit-dialog [data-trigger-form] button[type="submit"]"#)
        .await
        .click(None) // settle-guard-exempt: invalid save stays open with inline error, no swap.
        .await
        .unwrap();
    wait_until_visible(
        &page,
        r#"#edit-dialog [data-error-slot="trigger-form"]:not([hidden])"#,
        Duration::from_secs(5),
    )
    .await;
    let err_text = page
        .locator(r#"#edit-dialog [data-error-slot="trigger-form"]"#)
        .await
        .inner_text()
        .await
        .unwrap();
    assert!(
        err_text.contains("fewer than 0 times"),
        "inline error must explain the refusal: {err_text}"
    );
    assert!(
        page.evaluate::<(), bool>("() => document.getElementById('edit-dialog').open", None)
            .await
            .unwrap(),
        "dialog must stay open on 400 refusal"
    );
    let kept_name = page
        .locator(r#"#edit-dialog input[name="name"]"#)
        .await
        .input_value(None)
        .await
        .unwrap();
    let kept_prompt = page
        .locator(r#"#edit-dialog textarea[name="narration_prompt"]"#)
        .await
        .input_value(None)
        .await
        .unwrap();
    assert_eq!(kept_name, "Merchant Warning");
    assert_eq!(kept_prompt, "The merchant warns you about the forest.");

    page.locator(r#"#edit-dialog select[name="operator"]"#)
        .await
        .select_option("Gte", None) // settle-guard-exempt: form select submits only on Save.
        .await
        .unwrap();
    page.locator(r#"#edit-dialog input[name="threshold"]"#)
        .await
        .fill("1", None)
        .await
        .unwrap();
    click_and_close_dialog(
        &page,
        r#"#edit-dialog [data-trigger-form] button[type="submit"]"#,
    )
    .await;

    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator("#world-trigger-row-test-merchant_warning")
                .await
                .inner_text()
                .await
                .unwrap_or_default()
                .contains("at least 1 time")
        })
        .await,
        "Triggers group preview must reflect the edited condition"
    );

    // Move up twice (from position 3 to 2, then 2 to 1).
    for expected_index in [1usize, 0usize] {
        page.locator(r#"#world-trigger-row-test-merchant_warning button[aria-label="Move up"]"#)
            .await
            .click(None) // settle-guard-exempt: Move uses hx-swap="none" and waits for screen polling.
            .await
            .unwrap();
        assert!(
            wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
                page.evaluate::<(), Option<usize>>(
                    r#"() => {
                        const rows = Array.from(document.querySelectorAll('.world-triggers-list > li'));
                        return rows.findIndex(r => r.id === 'world-trigger-row-test-merchant_warning');
                    }"#,
                    None,
                )
                .await
                .unwrap_or(None)
                    == Some(expected_index)
            })
            .await,
            "moving up must reach index {expected_index}"
        );
    }
    let up_disabled = page
        .evaluate::<(), bool>(
            r#"() => document.querySelector('#world-trigger-row-test-merchant_warning button[aria-label="Move up"]').disabled"#,
            None,
        )
        .await
        .unwrap();
    assert!(up_disabled, "Move up must be disabled at position 1");

    page.locator(r#".world-tree-leaf[data-worlds-sel="world:test:trigger:merchant_warning"]"#)
        .await
        .click(None) // settle-guard-exempt: selecting a tree node loads via screen polling.
        .await
        .unwrap();
    wait_until_visible(
        &page,
        "#trigger-delete-test-merchant_warning",
        Duration::from_secs(5),
    )
    .await;

    page.locator("#trigger-delete-test-merchant_warning")
        .await
        .click(None) // settle-guard-exempt: Delete uses hx-swap="none" and waits for screen polling.
        .await
        .unwrap();
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator(
                r#".world-tree-leaf[data-worlds-sel="world:test:trigger:merchant_warning"]"#,
            )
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
                    == "Test Realm"
        })
        .await,
        "deleting the selected Trigger removes it from the tree and falls back to the World"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_create_edit_reorder_and_delete_trigger_in_worlds_tab)
        .await;
}
