use std::time::Duration;

use super::*;

/// The layout seeds no non-default preset, and a default card renders View
/// rather than Edit, so the test seeds its own preset.
// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.1
#[tokio::test]
async fn test_preset_duplicate_edit_save_click_chain() {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, port| async move {
            let seed_name = "Wiring Guard Preset";
            seed_system_preset(port, seed_name, "Seed instructions for the preset guard.").await;

            page.reload(None).await.expect("reload after seeding a preset");
            open_prompt_presets_tab(&page).await;

            let seed_card = preset_card_selector(seed_name);
            wait_until_visible(&page, &seed_card, Duration::from_millis(5000)).await;

            let duplicate_selector = format!("{seed_card} button:has-text('Duplicate')");
            click_and_settle(&page, &duplicate_selector, ".prompt-presets-panel").await;

            let copy_name = format!("{seed_name} (Copy)");
            let copy_card = preset_card_selector(&copy_name);
            wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;

            let copy_html_before: String = page
                .locator(&copy_card)
                .await
                .inner_html()
                .await
                .unwrap_or_default();
            assert!(
                copy_html_before.contains("Set Active (Novel)")
                    && !copy_html_before.contains("Set Active (Interactive Fiction)"),
                "the duplicated copy must start with only the Novel mode enabled, got: {copy_html_before}"
            );

            open_preset_editor(&page, &copy_card).await;

            // Tick the mode the copy lacks, so the post-reload assertion proves
            // the save added it.
            let edit_form = "#edit-dialog .edit-form";
            page.locator(&format!(r#"{edit_form} input[name="allowed_mode_if"]"#))
                .await
                .set_checked(true, None) // settle-guard-exempt: the mode checkboxes carry no hx attribute — the form posts only via the settle-gated Save click.
                .await
                .expect("tick the IF mode flag");

            let save_selector = format!("{edit_form} button:has-text('Save')");
            click_and_settle(&page, &save_selector, ".prompt-presets-panel").await;

            // Reload before asserting: a client-side-only re-render would satisfy
            // an assertion made in the same document.
            page.reload(None).await.expect("reload after saving the preset");
            open_prompt_presets_tab(&page).await;

            wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;
            // `inner_html()` cannot parse `:has()` or `:text-is()`; the locator
            // resolves the selector before handing the element over.
            let saved_card_html: String = page
                .locator(&copy_card)
                .await
                .inner_html()
                .await
                .unwrap_or_default();
            assert!(
                saved_card_html.contains("Set Active (Novel)")
                    && saved_card_html.contains("Set Active (Interactive Fiction)"),
                "the saved copy must offer both activation buttons after a reload \
                 (both mode flags persisted), got: {saved_card_html}"
            );
        },
    )
    .await;
}

// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.2
#[tokio::test]
async fn test_preset_edit_moves_focus_into_the_form() {
    with_test_page(
        CONFIG_PATH,
        TEST_WORLD,
        TEST_PERSONA,
        |page, port| async move {
            let seed_name = "Focus Guard Preset";
            seed_system_preset(
                port,
                seed_name,
                "Seed instructions for the preset focus guard.",
            )
            .await;

            page.reload(None)
                .await
                .expect("reload after seeding a preset");
            open_prompt_presets_tab(&page).await;

            let card = preset_card_selector(seed_name);
            wait_until_visible(&page, &card, Duration::from_millis(5000)).await;

            open_preset_editor(&page, &card).await;

            let kept = wait_for_condition_async(
                Duration::from_millis(2000),
                Duration::from_millis(20),
                || async {
                    page.evaluate::<(), bool>(
                        r#"() => {
                            const active = document.activeElement;
                            return !!active && active !== document.body && active.name === 'name';
                        }"#,
                        None,
                    )
                    .await
                    .unwrap_or(false)
                },
            )
            .await;
            assert!(
                kept,
                "opening the preset editor must move focus into the form's Name field"
            );
        },
    )
    .await;
}
