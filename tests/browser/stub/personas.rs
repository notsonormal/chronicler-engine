use super::support::{eval_string, StubRunner};
use super::*;

async fn open_julian_edit(page: &playwright_rs::Page) {
    open_worlds_tab(page).await;
    page.locator(r#".worlds-rail [data-worlds-sel="world:redmist_estate:persona:julian"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(
        page,
        "#world-persona-edit-open-redmist_estate-julian",
        std::time::Duration::from_secs(5),
    )
    .await;
    click_and_settle(
        page,
        "#world-persona-edit-open-redmist_estate-julian",
        "#edit-dialog-body",
    )
    .await;
}

async fn open_new_free_persona(page: &playwright_rs::Page) {
    open_worlds_tab(page).await;
    page.locator(r#".worlds-rail [data-worlds-sel="free"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(
        page,
        "#free-persona-new-open",
        std::time::Duration::from_secs(5),
    )
    .await;
    click_and_settle(page, "#free-persona-new-open", "#edit-dialog-body").await;
}

// [docs/specs/browser_personas.md] SCENARIO: 54.1
async fn check_persona_editor_switches_aria_tabs_and_submits_hidden_invalid_input(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_julian_edit(&page).await;

    assert_eq!(
        eval_string(
            &page,
            r#"() => [
                document.getElementById('persona-tab-btn-card').getAttribute('aria-selected'),
                String(document.getElementById('persona-tab-card').hidden),
                String(document.getElementById('persona-tab-inventory').hidden),
                String(document.getElementById('persona-tab-portrait').hidden),
                String(Boolean(document.getElementById('persona-tab-btn-rel'))),
                String(Boolean(document.getElementById('persona-tab-btn-triggers'))),
            ].join(',')"#,
        )
        .await,
        "true,false,true,true,false,false"
    );

    page.locator("#persona-tab-btn-portrait")
        .await
        .click(None) // settle-guard-exempt: local dialog tab switch, zero requests.
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('persona-tab-btn-portrait').getAttribute('aria-selected') + ':' + String(document.getElementById('persona-tab-portrait').hidden)"#,
        )
        .await,
        "true:false"
    );

    page.locator("#persona-tab-btn-card")
        .await
        .focus()
        .await
        .unwrap();
    page.keyboard().press("ArrowRight", None).await.unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('persona-tab-btn-inventory').getAttribute('aria-selected') + ':' + String(document.getElementById('persona-tab-inventory').hidden)"#,
        )
        .await,
        "true:false"
    );

    start_counting_requests(&page).await;
    click_and_close_dialog(&page, r#"#edit-dialog button:has-text("Cancel")"#).await;
    assert_eq!(requests_counted(&page).await, 0);

    open_new_free_persona(&page).await;
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.querySelector('#edit-dialog form[data-card-editor-form]').hasAttribute('novalidate'))"#,
        )
        .await,
        "true"
    );
    page.locator("#persona-tab-btn-inventory")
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

// [docs/specs/browser_personas.md] SCENARIO: 54.2
async fn check_persona_key_autofills_until_edited_and_is_readonly_on_edit(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    open_new_free_persona(&page).await;

    page.locator("#persona-name")
        .await
        .fill("Lady Evelyn!", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('persona-key').value"#
        )
        .await,
        "lady_evelyn"
    );

    page.locator("#persona-key")
        .await
        .fill("custom_evelyn", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.getElementById('persona-key').hasAttribute('data-touched'))"#,
        )
        .await,
        "true"
    );

    page.locator("#persona-name")
        .await
        .fill("Changed Name", None)
        .await
        .unwrap();
    assert_eq!(
        eval_string(
            &page,
            r#"() => document.getElementById('persona-key').value"#
        )
        .await,
        "custom_evelyn"
    );

    click_and_close_dialog(&page, r#"#edit-dialog button:has-text("Cancel")"#).await;

    open_julian_edit(&page).await;
    assert_eq!(
        eval_string(
            &page,
            r#"() => String(document.getElementById('persona-key').readOnly) + ':' + document.getElementById('persona-key').value"#,
        )
        .await,
        "true:julian"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_persona_editor_switches_aria_tabs_and_submits_hidden_invalid_input,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_persona_key_autofills_until_edited_and_is_readonly_on_edit,
        )
        .await;
}
