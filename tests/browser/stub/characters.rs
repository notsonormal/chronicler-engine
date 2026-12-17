use std::collections::HashMap;

use super::support::{eval_string, StubRunner};
use super::*;

async fn open_gabriella_edit(page: &playwright_rs::Page) {
    open_worlds_tab(page).await;
    page.locator(r#".worlds-rail [data-worlds-sel="world:redmist_estate:character:gabriella"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(
        page,
        "#character-edit-open-redmist_estate-gabriella",
        std::time::Duration::from_secs(5),
    )
    .await;
    click_and_settle(
        page,
        "#character-edit-open-redmist_estate-gabriella",
        "#edit-dialog-body",
    )
    .await;
}

async fn open_redmist_new_character(page: &playwright_rs::Page) {
    open_worlds_tab(page).await;
    page.locator(r#".worlds-rail [data-worlds-sel="world:redmist_estate:characters"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(
        page,
        "#character-new-open-redmist_estate",
        std::time::Duration::from_secs(5),
    )
    .await;
    click_and_settle(
        page,
        "#character-new-open-redmist_estate",
        "#edit-dialog-body",
    )
    .await;
}

// [docs/specs/browser_characters.md] SCENARIO: 52.1
async fn check_character_editor_switches_aria_tabs_and_cancel_discards(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_gabriella_edit(&page).await;

    assert_eq!(
        eval_string(
            &page,
            r#"() => [
                document.getElementById('char-tab-btn-card').getAttribute('aria-selected'),
                String(document.getElementById('char-tab-card').hidden),
                String(document.getElementById('char-tab-rel').hidden),
                String(document.getElementById('char-tab-portrait').hidden),
                String(document.getElementById('char-tab-triggers').hidden),
            ].join(',')"#,
        )
        .await,
        "true,false,true,true,true"
    );

    page.locator("#char-tab-btn-triggers")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch, zero requests.
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => {
                const panel = document.getElementById('char-tab-triggers');
                return [
                    document.getElementById('char-tab-btn-triggers').getAttribute('aria-selected'),
                    String(panel.hidden),
                    String(panel.textContent.includes('Gabriella Introduction')),
                    String(panel.querySelectorAll('[data-worlds-sel]').length),
                ].join(',');
            }"#,
        )
        .await,
        "true,false,true,0"
    );

    page.locator("#char-tab-btn-card")
        .await
        .focus()
        .await
        .unwrap();
    page.keyboard().press("ArrowRight", None).await.unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('char-tab-btn-rel').getAttribute('aria-selected') + ':' + String(document.getElementById('char-tab-rel').hidden)"#,
        )
        .await,
        "true:false"
    );

    page.locator("#char-tab-btn-card")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch, zero requests.
        .await
        .unwrap();
    assert_ne!(
        eval_string(
            &page,
            r#"() => { const dialog = document.getElementById('edit-dialog'); dialog.scrollTop = 60; return String(dialog.scrollTop); }"#,
        )
        .await,
        "0",
        "the editor scrolls down before Cancel"
    );
    start_counting_requests(&page).await;
    click_and_close_dialog(&page, r#"#edit-dialog button:has-text("Cancel")"#).await;
    assert_eq!(requests_counted(&page).await, 0);

    open_redmist_new_character(&page).await;
    assert_eq!(
        eval_string(
            &page,
            r#"() => {
                const dialog = document.getElementById('edit-dialog');
                return [String(dialog.scrollHeight > dialog.clientHeight), String(dialog.scrollTop)].join(',');
            }"#,
        )
        .await,
        "true,0",
        "the next editor opens at its top, not where the last one closed"
    );
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.querySelector('#edit-dialog form[data-card-editor-form]').hasAttribute('novalidate'))"#,
        )
        .await,
        "true"
    );
    page.locator("#char-tab-btn-triggers")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch, zero requests.
        .await
        .unwrap();
    page.locator(r#"#edit-dialog form[data-card-editor-form] button[type="submit"]"#)
        .await
        .click(None) // settle-guard-exempt: posts 400 error into inline-error-slot keeping dialog open.
        .await
        .unwrap();
    assert!(
        wait_for_condition_async(std::time::Duration::from_secs(5), POLL_INTERVAL, || async {
            eval_string(
                &page,
                r#"() => document.querySelector('#edit-dialog [data-error-slot]').innerText || ''"#,
            )
            .await
            .contains("Name cannot be empty")
        })
        .await,
        "novalidate must submit hidden-tab blank Name to show server 400 in error slot"
    );
    click_and_close_dialog(&page, r#"#edit-dialog button:has-text("Cancel")"#).await;
}

// [docs/specs/browser_characters.md] SCENARIO: 52.2
async fn check_key_autofills_from_name_until_edited_and_is_readonly_on_edit(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_redmist_new_character(&page).await;

    page.locator("#character-name")
        .await
        .fill("1st Meeting", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('character-key').value"#
        )
        .await,
        "st_meeting"
    );

    page.locator("#character-name")
        .await
        .fill("123", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('character-key').value"#
        )
        .await,
        ""
    );

    page.locator("#character-name")
        .await
        .fill("Elara Vance!", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('character-key').value"#
        )
        .await,
        "elara_vance"
    );

    page.locator("#character-key")
        .await
        .fill("custom_elara", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.getElementById('character-key').hasAttribute('data-touched'))"#,
        )
        .await,
        "true"
    );

    page.locator("#character-name")
        .await
        .fill("Different Display Name", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('character-key').value"#
        )
        .await,
        "custom_elara"
    );

    click_and_close_dialog(&page, r#"#edit-dialog button:has-text("Cancel")"#).await;

    open_gabriella_edit(&page).await;
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.getElementById('character-key').readOnly) + ':' + document.getElementById('character-key').value"#,
        )
        .await,
        "true:gabriella"
    );
}

// [docs/specs/browser_characters.md] SCENARIO: 52.3
async fn check_adding_and_removing_relationship_rows_posts_remaining_rows(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_redmist_new_character(&page).await;

    page.locator("#character-name")
        .await
        .fill("Julian Friend", None)
        .await
        .unwrap();
    page.locator("#char-tab-btn-rel")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch, zero requests.
        .await
        .unwrap();

    page.locator("[data-rel-add]")
        .await
        .click(None) // settle-guard-exempt: local DOM row add, zero requests.
        .await
        .unwrap();
    page.locator(r#"[data-rel-rows] [data-rel-row]:nth-child(1) [data-rel-with]"#)
        .await
        .select_option("gabriella", None) // settle-guard-exempt: local select change, zero requests.
        .await
        .unwrap();
    page.locator(r#"[data-rel-rows] [data-rel-row]:nth-child(1) [data-rel-text]"#)
        .await
        .fill("Trusted confidante.", None)
        .await
        .unwrap();

    page.locator("[data-rel-add]")
        .await
        .click(None) // settle-guard-exempt: local DOM row add, zero requests.
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.querySelectorAll('[data-rel-rows] [data-rel-row]').length)"#
        )
        .await,
        "2"
    );
    page.locator(r#"[data-rel-rows] [data-rel-row]:nth-child(2) [data-rel-remove]"#)
        .await
        .click(None) // settle-guard-exempt: local DOM row remove, zero requests.
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.querySelectorAll('[data-rel-rows] [data-rel-row]').length)"#
        )
        .await,
        "1"
    );

    start_counting_requests(&page).await;
    click_and_close_dialog(
        &page,
        r#"#edit-dialog form[data-card-editor-form] button[type="submit"]"#,
    )
    .await;

    let sent = recorded_requests(&page).await;
    let post = sent
        .iter()
        .find(|req| req.method == "POST" && req.path == "/worlds/redmist_estate/characters")
        .expect("Save posts POST /worlds/redmist_estate/characters");
    let params: HashMap<String, String> =
        serde_urlencoded::from_str::<Vec<(String, String)>>(&post.body)
            .unwrap()
            .into_iter()
            .collect();
    assert_eq!(
        params.get("relationships_json").map(String::as_str),
        Some(r#"[{"with":"gabriella","static":"Trusted confidante."}]"#)
    );
}

// [docs/specs/browser_characters.md] SCENARIO: 52.4
async fn check_portrait_slot_picks_seed_image_and_remove_clears(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_redmist_new_character(&page).await;
    page.locator("#char-tab-btn-portrait")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch, zero requests.
        .await
        .unwrap();

    assert_eq!(
        eval_string(
            &page,
            r#"() => document.querySelector('[data-slot="headshot_image"] [data-slot-clear]').getAttribute('aria-disabled')"#,
        )
        .await,
        "true"
    );

    let grid = page
        .locator(r#"[data-slot="headshot_image"] [data-slot-grid]"#)
        .await;
    assert!(
        !grid.is_visible().await.unwrap(),
        "the picker grid is hidden until Pick existing…"
    );
    page.locator(r#"[data-slot="headshot_image"] [data-slot-pick]"#)
        .await
        .click(None) // settle-guard-exempt: toggles seed picker grid inside dialog.
        .await
        .unwrap();
    assert!(
        grid.is_visible().await.unwrap(),
        "Pick existing… shows the picker grid"
    );

    page.locator(r#"[data-slot="headshot_image"] [data-slot-choose][data-path="tests/data/images/test_headshot_1.png"]"#)
        .await
        .click(None) // settle-guard-exempt: chooses seed image locally in form.
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => [
                document.querySelector('[data-slot="headshot_image"] [data-slot-input]').value,
                document.querySelector('[data-slot="headshot_image"] [data-slot-img]').getAttribute('src'),
                String(document.querySelector('[data-slot="headshot_image"] [data-slot-img]').hidden),
                document.querySelector('[data-slot="headshot_image"] [data-slot-clear]').getAttribute('aria-disabled'),
            ].join('|')"#,
        )
        .await,
        "tests/data/images/test_headshot_1.png|/tests/data/images/test_headshot_1.png|false|false"
    );

    page.locator(r#"[data-slot="headshot_image"] [data-slot-clear]"#)
        .await
        .click(None) // settle-guard-exempt: clears portrait slot locally in form.
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => [
                document.querySelector('[data-slot="headshot_image"] [data-slot-input]').value,
                String(document.querySelector('[data-slot="headshot_image"] [data-slot-img]').hidden),
                document.querySelector('[data-slot="headshot_image"] [data-slot-clear]').getAttribute('aria-disabled'),
            ].join('|')"#,
        )
        .await,
        "|true|true"
    );
}

// [docs/specs/browser_characters.md] SCENARIO: 52.6
async fn check_portrait_slot_previews_a_chosen_file_and_discards_it_on_pick_or_remove(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    const SLOT: &str = r#"[data-slot="headshot_image"]"#;
    const STATE: &str = r#"() => {
        const slot = document.querySelector('[data-slot="headshot_image"]');
        return [
            String(slot.querySelector('[data-slot-file]').files.length),
            slot.querySelector('[data-slot-input]').value,
            String(slot.querySelector('[data-slot-img]').hidden),
            slot.querySelector('[data-slot-img]').getAttribute('src').slice(0, 5),
            slot.querySelector('[data-slot-path]').textContent,
            slot.querySelector('[data-slot-clear]').getAttribute('aria-disabled'),
        ].join('|');
    }"#;
    let choose_file = |name: &str| playwright_rs::protocol::FilePayload {
        name: name.to_string(),
        mime_type: "image/png".to_string(),
        buffer: include_bytes!("../../data/images/test_headshot_1.png").to_vec(),
    };

    open_redmist_new_character(&page).await;
    page.locator("#char-tab-btn-portrait")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch, zero requests.
        .await
        .unwrap();

    page.locator(&format!("{SLOT} [data-slot-file]"))
        .await
        .set_input_files_payload(choose_file("face.png"), None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(&page, STATE).await,
        "1||false|blob:|face.png|false"
    );

    page.locator(&format!("{SLOT} [data-slot-pick]"))
        .await
        .click(None) // settle-guard-exempt: toggles seed picker grid inside dialog.
        .await
        .unwrap();
    page.locator(&format!(
        r#"{SLOT} [data-slot-choose][data-path="tests/data/images/test_headshot_1.png"]"#
    ))
    .await
    .click(None) // settle-guard-exempt: chooses seed image locally in form.
    .await
    .unwrap();
    assert_eq!(
        eval_string(&page, STATE).await,
        "0|tests/data/images/test_headshot_1.png|false|/test|tests/data/images/test_headshot_1.png|false"
    );

    page.locator(&format!("{SLOT} [data-slot-file]"))
        .await
        .set_input_files_payload(choose_file("again.png"), None)
        .await
        .unwrap();
    page.locator(&format!("{SLOT} [data-slot-clear]"))
        .await
        .click(None) // settle-guard-exempt: clears portrait slot locally in form.
        .await
        .unwrap();
    assert_eq!(eval_string(&page, STATE).await, "0||true|||true");
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_character_editor_switches_aria_tabs_and_cancel_discards,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_key_autofills_from_name_until_edited_and_is_readonly_on_edit,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_adding_and_removing_relationship_rows_posts_remaining_rows,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_portrait_slot_picks_seed_image_and_remove_clears,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_portrait_slot_previews_a_chosen_file_and_discards_it_on_pick_or_remove,
        )
        .await;
}
