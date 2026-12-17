use std::time::Duration;

use super::*;

async fn expand_node(page: &playwright_rs::Page, tree_node: &str) {
    let is_open: bool = page
        .evaluate::<(), bool>(
            &format!(
                r#"() => {{
                    const node = document.querySelector('details[data-tree-node="{tree_node}"]');
                    return Boolean(node && node.open);
                }}"#
            ),
            None,
        )
        .await
        .unwrap_or(false);
    if !is_open {
        page.locator(&format!(
            r#"details[data-tree-node="{tree_node}"] > summary"#
        ))
        .await
        .click(None) // settle-guard-exempt: local details toggle reveals children with no request.
        .await
        .unwrap();
    }
}

struct PersonaLifecycle<'a> {
    group_sel: &'a str,
    new_btn: &'a str,
    name: &'a str,
    desc: &'a str,
    updated_desc: &'a str,
    leaf_sel: &'a str,
    edit_btn: &'a str,
    delete_btn: &'a str,
    fallback_title: &'a str,
}

async fn exercise_persona_lifecycle(page: &playwright_rs::Page, target: PersonaLifecycle<'_>) {
    page.locator(&format!(
        r#".worlds-rail [data-worlds-sel="{}"]"#,
        target.group_sel
    ))
    .await
    .click(None) // settle-guard-exempt: selecting tree group triggers screen poll load.
    .await
    .unwrap();
    wait_until_visible(page, target.new_btn, Duration::from_secs(5)).await;
    click_and_settle(page, target.new_btn, "#edit-dialog-body").await;

    page.locator("#persona-name")
        .await
        .fill(target.name, None)
        .await
        .unwrap();
    page.locator("#persona-description")
        .await
        .fill(target.desc, None)
        .await
        .unwrap();
    page.locator("#persona-tab-btn-inventory")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch.
        .await
        .unwrap();
    page.locator("#persona-inventory")
        .await
        .fill("silver compass\ntravel journal", None)
        .await
        .unwrap();
    page.locator("#persona-tab-btn-portrait")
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
        .click(None) // settle-guard-exempt: chooses seed image locally in form.
        .await
        .unwrap();
    click_and_close_dialog(
        page,
        r#"#edit-dialog form[data-card-editor-form] button[type="submit"]"#,
    )
    .await;

    let tree_leaf = format!(r#".worlds-rail [data-worlds-sel="{}"]"#, target.leaf_sel);
    wait_until_visible(page, &tree_leaf, Duration::from_secs(5)).await;
    page.locator(&tree_leaf)
        .await
        .click(None) // settle-guard-exempt: selecting tree leaf triggers screen poll load.
        .await
        .unwrap();
    wait_until_visible(page, target.edit_btn, Duration::from_secs(5)).await;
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
            text.contains(target.desc) && text.contains("silver compass") && has_portrait
        })
        .await,
        "preview pane must show created Persona fields and chosen portrait"
    );

    click_and_settle(page, target.edit_btn, "#edit-dialog-body").await;
    page.locator("#persona-description")
        .await
        .fill(target.updated_desc, None)
        .await
        .unwrap();
    click_and_close_dialog(
        page,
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
                .contains(target.updated_desc)
        })
        .await,
        "editing Persona must update the preview pane"
    );

    page.locator(target.delete_btn)
        .await
        .click(None) // settle-guard-exempt: Delete uses hx-swap="none" and waits for screen polling.
        .await
        .unwrap();
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator(&tree_leaf).await.count().await.unwrap_or(1) == 0
                && page
                    .locator(".world-pane-head h2")
                    .await
                    .inner_text()
                    .await
                    .unwrap_or_default()
                    == target.fallback_title
        })
        .await,
        "deleting the selected Persona removes it from the tree and falls back to {}",
        target.fallback_title
    );
}

// [docs/specs/browser_personas.md] SCENARIO: 54.3
async fn check_create_edit_and_delete_world_and_free_personas(
    page: playwright_rs::Page,
    _port: u16,
) {
    page.on_dialog(|dialog| async move { dialog.accept(None).await })
        .await
        .unwrap();

    open_worlds_tab(&page).await;
    expand_node(&page, "free").await;
    page.locator(r#".worlds-rail [data-worlds-sel="free:persona:test_player"]"#)
        .await
        .click(None) // settle-guard-exempt: selecting tree leaf triggers screen poll load.
        .await
        .unwrap();
    wait_until_visible(
        &page,
        "#free-persona-delete-test_player",
        Duration::from_secs(5),
    )
    .await;
    page.locator("#free-persona-delete-test_player")
        .await
        .click(None) // settle-guard-exempt: refused delete shows notice without closing or morphing away.
        .await
        .unwrap();
    assert!(
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            page.locator("#notice")
                .await
                .inner_text()
                .await
                .unwrap_or_default()
                .contains("Cannot delete Persona used by 1 Game")
        })
        .await,
        "deleting an in-use Persona must report the refusal in #notice"
    );

    exercise_persona_lifecycle(
        &page,
        PersonaLifecycle {
            group_sel: "free",
            new_btn: "#free-persona-new-open",
            name: "Nomad Kai",
            desc: "Traveler between realms.",
            updated_desc: "Seasoned traveler between realms.",
            leaf_sel: "free:persona:nomad_kai",
            edit_btn: "#free-persona-edit-open-nomad_kai",
            delete_btn: "#free-persona-delete-nomad_kai",
            fallback_title: "Free Personas",
        },
    )
    .await;

    expand_node(&page, "world:test").await;
    exercise_persona_lifecycle(
        &page,
        PersonaLifecycle {
            group_sel: "world:test:personas",
            new_btn: "#world-persona-new-open-test",
            name: "Lady Evelyn",
            desc: "Guest at the Test Tavern.",
            updated_desc: "Returning guest at the Test Tavern.",
            leaf_sel: "world:test:persona:lady_evelyn",
            edit_btn: "#world-persona-edit-open-test-lady_evelyn",
            delete_btn: "#world-persona-delete-test-lady_evelyn",
            fallback_title: "Test Realm",
        },
    )
    .await;
}

// [docs/specs/browser_personas.md] SCENARIO: 54.4
async fn check_copying_a_persona_selects_the_copy_and_opens_its_editor(
    page: playwright_rs::Page,
    _port: u16,
) {
    open_worlds_tab(&page).await;
    let details = r#"details[data-tree-node="world:test"] > summary"#;
    page.locator(details)
        .await
        .click(None) // settle-guard-exempt: local details toggle reveals tree leaves.
        .await
        .unwrap();
    let leaf = r#".worlds-rail [data-worlds-sel="world:test:persona:test_resident"]"#;
    wait_until_visible(&page, leaf, Duration::from_secs(5)).await;
    page.locator(leaf)
        .await
        .click(None) // settle-guard-exempt: selecting a tree leaf triggers a screen poll load.
        .await
        .unwrap();
    wait_until_visible(
        &page,
        "#world-persona-copy-open-test-test_resident",
        Duration::from_secs(5),
    )
    .await;
    // A short viewport makes the preview pane scroll, so its reset to the top shows.
    page.set_viewport_size(playwright_rs::Viewport {
        width: 1280,
        height: 420,
    })
    .await
    .unwrap();
    let scrolled: bool = page
        .evaluate::<(), bool>(
            r#"() => {
                document.querySelector('details[data-tree-node="free"]').open = false;
                const pane = document.querySelector('.world-pane');
                pane.scrollTop = pane.scrollHeight;
                return pane.scrollTop > 0;
            }"#,
            None,
        )
        .await
        .unwrap();
    assert!(scrolled, "the preview pane scrolls down before the copy");
    click_and_settle(
        &page,
        "#world-persona-copy-open-test-test_resident",
        "#edit-dialog-body",
    )
    .await;

    let targets: Vec<Vec<String>> = page
        .evaluate::<(), Vec<Vec<String>>>(
            r#"() => Array.from(document.querySelectorAll('#copy-target option')).map(
                (option) => [option.value, option.textContent.trim()],
            )"#,
            None,
        )
        .await
        .unwrap();
    let free_target = targets
        .iter()
        .find(|target| target[1] == "Free Personas")
        .unwrap_or_else(|| panic!("Free Personas is a copy target: {targets:?}"))
        .clone();
    assert!(
        !free_target[0].is_empty(),
        "the Free Personas option of the required select has a submittable value: {targets:?}"
    );
    assert!(
        targets.iter().all(|target| target[0] != "test"),
        "the source World is never a copy target: {targets:?}"
    );

    page.locator("#copy-target")
        .await
        .select_option(free_target[0].as_str(), None) // settle-guard-exempt: local select change in the copy dialog.
        .await
        .unwrap();
    page.locator(r#"#edit-dialog form[data-copy-form] button[type="submit"]"#)
        .await
        .click(None) // settle-guard-exempt: empty copy answer triggers screen poll and editor open.
        .await
        .unwrap();

    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, || async {
            page.evaluate::<(), bool>(
                r#"() => {
                    const dialog = document.getElementById('edit-dialog');
                    const key = document.getElementById('persona-key');
                    const desc = document.getElementById('persona-description');
                    const title = document.getElementById('edit-dialog-title');
                    const leaf = document.querySelector(
                        '.worlds-rail [data-worlds-sel="free:persona:test_resident_2"]',
                    );
                    const pane = document.querySelector('.world-pane');
                    return Boolean(
                        leaf && leaf.checkVisibility() && pane && pane.scrollTop === 0
                        && dialog && dialog.open && key && key.value === 'test_resident_2'
                        && key.readOnly && desc
                        && desc.value === 'A resident of the Test Realm testing World Personas'
                        && title && title.textContent.includes('Edit Test Resident')
                        && leaf && leaf.getAttribute('aria-current') === 'true'
                        && document.documentElement.dataset.worldsSelection
                            === 'free:persona:test_resident_2'
                    );
                }"#,
                None,
            )
            .await
            .unwrap_or(false)
        })
        .await,
        "copying the Persona must select the copy, reveal it in the tree, start its preview at the top and open its editor"
    );
    click_and_close_dialog(&page, r#"#edit-dialog button:has-text("Cancel")"#).await;
    page.set_viewport_size(playwright_rs::Viewport {
        width: 1280,
        height: 720,
    })
    .await
    .unwrap();
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_create_edit_and_delete_world_and_free_personas)
        .await;
    runner
        .run(check_copying_a_persona_selects_the_copy_and_opens_its_editor)
        .await;
}
