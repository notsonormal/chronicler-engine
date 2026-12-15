use std::time::Duration;

use super::*;

/// The request chain is covered at HTTP (`docs/specs/prompt_presets.md` Scenario 21.27);
/// only a browser shows the same chain through real clicks.
///
/// The layout seeds no non-default preset, and a default card renders View with no
/// `Set Active` buttons, so the seed goes in through `seed_system_preset`.
// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.1
async fn check_preset_duplicate_edit_save_click_chain(page: playwright_rs::Page, port: u16) {
    let seed_name = "Wiring Guard Preset";
    seed_system_preset(port, seed_name, "Seed instructions for the preset guard.").await;

    // Reload so the first load of the tab shows the new card;
    // `open_prompt_presets_tab` awaits that load.
    page.reload(None)
        .await
        .expect("reload after seeding a preset");
    open_prompt_presets_tab(&page).await;

    let seed_card = preset_card_selector(seed_name);
    wait_until_visible(&page, &seed_card, Duration::from_millis(5000)).await;

    // Duplicate answers nothing: the presets number moves, and the
    // panel loads the copy.
    let duplicate_selector = format!("{seed_card} button:has-text('Duplicate')");
    click_and_settle(&page, &duplicate_selector, ".prompt-presets-panel").await;

    // The copy is named "<source> (Copy)" and is non-default, so it
    // renders Edit.
    let copy_name = format!("{seed_name} (Copy)");
    let copy_card = preset_card_selector(&copy_name);
    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;

    // A copy that already held both modes would pass the post-save check for the wrong
    // reason.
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

    // The copy carries Novel only, so ticking IF proves the save added a mode rather
    // than re-rendered one.
    let edit_form = "#edit-dialog .edit-form";
    page.locator(&format!(r#"{edit_form} input[name="allowed_mode_if"]"#))
        .await
        .set_checked(true, None) // settle-guard-exempt: the mode checkboxes carry no hx attribute — the form posts only via the settle-gated Save click.
        .await
        .expect("tick the IF mode flag");

    let save_selector = format!("{edit_form} button:has-text('Save')");
    // Save answers nothing: the dialog closes, and the panel loads the card.
    click_and_settle(&page, &save_selector, ".prompt-presets-panel").await;

    // Reload before asserting: a fragment edit that only re-rendered
    // client-side would pass an assertion made in the same document.
    page.reload(None)
        .await
        .expect("reload after saving the preset");
    open_prompt_presets_tab(&page).await;

    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;
    // `inner_html()` honours the Playwright `:has()`/`:text-is()` selector, which
    // native `querySelector` cannot parse.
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
}

// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.2
async fn check_preset_edit_moves_focus_into_the_form(page: playwright_rs::Page, port: u16) {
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

    let kept = wait_for_condition_async(Duration::from_millis(2000), POLL_INTERVAL, || async {
        page.evaluate::<(), bool>(
            r#"() => {
                            const active = document.activeElement;
                            return !!active && active !== document.body && active.name === 'name';
                        }"#,
            None,
        )
        .await
        .unwrap_or(false)
    })
    .await;
    assert!(
        kept,
        "opening the preset editor must move focus into the form's Name field"
    );
}

// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.7
async fn check_preset_duplicate_edit_response_length_persists(
    page: playwright_rs::Page,
    _port: u16,
) {
    open_prompt_presets_tab(&page).await;

    let default_card = "#preset-card-system_default";
    wait_until_visible(&page, default_card, Duration::from_millis(5000)).await;

    let duplicate_selector = format!("{default_card} button:has-text('Duplicate')");
    click_and_settle(&page, &duplicate_selector, ".prompt-presets-panel").await;

    let copy_card = preset_card_selector("Default (Copy)");
    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;

    open_preset_editor(&page, &copy_card).await;

    let edit_form = "#edit-dialog .edit-form";
    page.locator(&format!(r#"{edit_form} select[name="response_length"]"#))
        .await
        .select_option("short", None) // settle-guard-exempt: the response_length select carries no hx attribute — the form posts only via the settle-gated Save click.
        .await
        .expect("select short response length");

    let save_selector = format!("{edit_form} button:has-text('Save')");
    click_and_settle(&page, &save_selector, ".prompt-presets-panel").await;

    page.reload(None)
        .await
        .expect("reload after saving response length");
    open_prompt_presets_tab(&page).await;
    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;

    open_preset_editor(&page, &copy_card).await;
    let selected = page
        .evaluate::<(), String>(
            r#"() => document.querySelector('#edit-dialog .edit-form select[name="response_length"]').value"#,
            None,
        )
        .await
        .expect("read selected response_length");
    assert_eq!(
        selected, "short",
        "the saved response_length must persist across a page reload"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_preset_duplicate_edit_save_click_chain)
        .await;
    runner
        .run(check_preset_edit_moves_focus_into_the_form)
        .await;
    runner
        .run(check_preset_duplicate_edit_response_length_persists)
        .await;
}
