use std::time::Duration;

use super::*;

/// The layout seeds no non-default preset, and a default card renders View with no
/// `Make Novel default` button, so the seed goes in through `seed_system_preset`.
// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.1
async fn check_preset_duplicate_edit_save_click_chain(page: playwright_rs::Page, port: u16) {
    let seed_name = "Wiring Guard Preset";
    seed_system_preset(port, seed_name, "Seed instructions for the preset guard.").await;

    page.reload(None)
        .await
        .expect("reload after seeding a preset");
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
        copy_html_before.contains("Make Novel default")
            && !copy_html_before.contains("Make Interactive Fiction default"),
        "the duplicated copy must start with only the Novel mode enabled, got: {copy_html_before}"
    );

    open_preset_editor(&page, &copy_card).await;

    let edit_form = "#edit-dialog .edit-form";
    page.locator(&format!(r#"{edit_form} input[name="allowed_mode_if"]"#))
        .await
        .set_checked(true, None) // settle-guard-exempt: the mode checkboxes carry no hx attribute — the form posts only via the settle-gated Save click.
        .await
        .expect("tick the IF mode flag");

    let save_selector = format!("{edit_form} button:has-text('Save')");
    click_and_settle(&page, &save_selector, ".prompt-presets-panel").await;

    page.reload(None)
        .await
        .expect("reload after saving the preset");
    open_prompt_presets_tab(&page).await;

    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;
    let saved_card_html: String = page
        .locator(&copy_card)
        .await
        .inner_html()
        .await
        .unwrap_or_default();
    assert!(
        saved_card_html.contains("Make Novel default")
            && saved_card_html.contains("Make Interactive Fiction default"),
        "the saved copy must offer both Mode default buttons after a reload \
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

async fn card_html(page: &playwright_rs::Page, selector: &str) -> String {
    page.locator(selector)
        .await
        .inner_html()
        .await
        .unwrap_or_default()
}

async fn submit_game_settings_and_await_dialog_close(page: &playwright_rs::Page, label: &str) {
    page.locator("#edit-dialog .game-settings-form button[type=submit]")
        .await
        .click(None) // settle-guard-exempt: Save swaps nothing; wait closes the dialog.
        .await
        .unwrap();
    let closed = wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
        page.evaluate::<(), bool>("() => !document.getElementById('edit-dialog').open", None)
            .await
            .unwrap_or(false)
    })
    .await;
    assert!(closed, "{label} must close the dialog");
}

// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.7
async fn check_used_by_this_game_badges_and_reload_on_game_changes(
    page: playwright_rs::Page,
    _port: u16,
) {
    open_prompt_presets_tab(&page).await;
    wait_until_visible(
        &page,
        "#preset-card-system_default",
        Duration::from_millis(5000),
    )
    .await;
    click_and_settle(
        &page,
        "#preset-card-system_default button:has-text('Duplicate')",
        ".prompt-presets-panel",
    )
    .await;

    let copy_card = preset_card_selector("Default (Copy)");
    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;

    let default_initial = card_html(&page, "#preset-card-system_default").await;
    assert!(
        default_initial.contains(r#"<span class="badge">Built-in</span>"#)
            && default_initial.contains(
                r#"title="New Novel Games, and Games switched to Novel, start with this preset.">Novel default</span>"#
            )
            && default_initial.contains("Used by this Game"),
        "initial Novel default must carry Built-in, Novel default with tooltip, and Used by this Game: {default_initial}"
    );
    let copy_initial = card_html(&page, &copy_card).await;
    assert!(
        copy_initial.contains("Make Novel default") && !copy_initial.contains("Used by this Game"),
        "initial copy must carry Make Novel default and no Used by this Game: {copy_initial}"
    );

    open_games_tab(&page).await;
    click_and_settle(&page, "#game-new-open", "#edit-dialog-body").await;
    submit_game_settings_and_await_dialog_close(&page, "Start New Game").await;

    open_games_tab(&page).await;
    let first_game_id = page
        .evaluate::<(), String>(
            "() => document.querySelector('.game-item:not(.active) form[action*=\"/switch\"], .game-item:not(.active) button[hx-post*=\"/switch\"]')?.getAttribute('hx-post')?.match(/\\/games\\/(\\d+)\\/switch/)?.[1] || ''",
            None,
        )
        .await
        .unwrap();
    assert!(
        !first_game_id.is_empty(),
        "a saved Game switch route exists"
    );

    click_and_settle(
        &page,
        r#".game-item.active [id^="game-settings-open-"]"#,
        "#edit-dialog-body",
    )
    .await;
    page.evaluate::<(), ()>(
        r#"() => {
            const form = document.querySelector('#edit-dialog .game-settings-form form');
            const advanced = form.querySelector('details.game-settings-advanced');
            if (!advanced.open) advanced.querySelector('summary').click(); // settle-guard-exempt: summary carries no hx attribute.
            const select = form.elements.system_preset_id;
            const option = Array.from(select.options).find((o) => o.textContent.trim() === 'Default (Copy)');
            select.value = option.value;
        }"#,
        None,
    )
    .await
    .unwrap();
    submit_game_settings_and_await_dialog_close(&page, "Game settings Save").await;

    open_prompt_presets_tab(&page).await;
    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;
    let copy_used = card_html(&page, &copy_card).await;
    assert!(
        copy_used.contains("Used by this Game") && copy_used.contains("Make Novel default"),
        "copy used by active Game must carry Used by this Game and Make Novel default: {copy_used}"
    );
    let default_unused = card_html(&page, "#preset-card-system_default").await;
    assert!(
        default_unused.contains("Novel default") && !default_unused.contains("Used by this Game"),
        "Mode default not used by active Game must drop Used by this Game: {default_unused}"
    );

    page.reload(None)
        .await
        .expect("reload after saving Game settings");
    await_panel_ready(&page, ".prompt-presets-panel")
        .await
        .expect_settled("prompt-presets");
    wait_until_visible(&page, &copy_card, Duration::from_millis(5000)).await;
    let copy_reloaded = card_html(&page, &copy_card).await;
    let default_reloaded = card_html(&page, "#preset-card-system_default").await;
    assert!(
        copy_reloaded.contains("Used by this Game")
            && !default_reloaded.contains("Used by this Game"),
        "Used by this Game badges must persist across reload: copy={copy_reloaded} default={default_reloaded}"
    );

    page.evaluate::<String, ()>(
        "(id) => { fetch(`/games/${id}/switch`, { method: 'POST' }); }",
        Some(&first_game_id),
    )
    .await
    .unwrap();
    let switched = wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
        let default_now = card_html(&page, "#preset-card-system_default").await;
        let copy_now = card_html(&page, &copy_card).await;
        default_now.contains("Used by this Game") && !copy_now.contains("Used by this Game")
    })
    .await;
    assert!(
        switched,
        "switching active Game while Prompt Presets tab is open must reload and update Used by this Game badges"
    );
}

// [docs/specs/browser_prompt_presets.md] SCENARIO: 28.8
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
        .run(check_used_by_this_game_badges_and_reload_on_game_changes)
        .await;
    runner
        .run(check_preset_duplicate_edit_response_length_persists)
        .await;
}
