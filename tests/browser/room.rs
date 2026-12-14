use std::time::Duration;

use super::*;

async fn wait_for<Fut>(description: &str, condition: impl Fn() -> Fut)
where
    Fut: std::future::Future<Output = bool>,
{
    assert!(
        wait_for_condition_async(Duration::from_secs(10), POLL_INTERVAL, condition).await,
        "timed out waiting for: {description}"
    );
}

// [docs/specs/browser_room.md] SCENARIO: 50.2
async fn check_creating_an_added_room_works_with_rewrite_open_and_persists(
    page: playwright_rs::Page,
    _port: u16,
) {
    page.locator("#story-log .rewrite-btn")
        .await
        .click(None) // settle-guard-exempt: onclick opens the Rewrite panel via JS askNow, not htmx
        .await
        .unwrap();
    wait_for("Rewrite panel opens", || async {
        page.evaluate::<(), bool>(
            r#"() => {
                const panel = document.getElementById('rewrite-panel');
                return !!panel && !panel.hidden && !!panel.querySelector('.rewrite-body');
            }"#,
            None,
        )
        .await
        .unwrap_or(false)
    })
    .await;

    let room_btn = page.locator("#story-log .room-btn").await;
    assert!(
        room_btn.is_visible().await.unwrap(),
        "Room button stays visible while Rewrite panel is open"
    );
    let initial_label = page
        .evaluate::<(), String>(
            r#"() => document.querySelector('#story-log .room-btn .room-btn-label')?.textContent.trim() || ''"#,
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        initial_label, "Test Tavern",
        "Room button shows the opening Room name"
    );
    click_and_settle(&page, "#story-log .room-btn", "#edit-dialog-body").await;

    wait_for("Room dialog opens", || async {
        page.evaluate::<(), bool>(
            r#"() => {
                const dialog = document.getElementById('edit-dialog');
                return !!dialog && dialog.open && !!document.getElementById('room-select');
            }"#,
            None,
        )
        .await
        .unwrap_or(false)
    })
    .await;

    page.evaluate::<(), ()>(
        r#"() => {
            const select = document.getElementById('room-select');
            select.value = '__new__';
            select.dispatchEvent(new Event('change', { bubbles: true })); // settle-guard-exempt: #room-select is client-side only with no hx attribute
        }"#,
        None,
    )
    .await
    .unwrap();
    page.locator("#room-new-name")
        .await
        .fill("Downtown Café", None)
        .await
        .unwrap();
    page.locator("#room-new-description")
        .await
        .fill("Warm espresso.", None)
        .await
        .unwrap();
    page.locator("#edit-dialog button[type=submit]")
        .await
        .click(None) // settle-guard-exempt: form uses hx-swap="none" and wait_for checks dialog close
        .await
        .unwrap();

    wait_for(
        "dialog closes and story log shows Downtown Café",
        || async {
            page.evaluate::<(), bool>(
                r#"() => {
                const dialog = document.getElementById('edit-dialog');
                const heading = document.querySelector('#story-log .location-header');
                const btn = document.querySelector('#story-log .room-btn .room-btn-label');
                return !!dialog && !dialog.open
                    && !!heading && heading.textContent.trim() === 'Downtown Café'
                    && !!btn && btn.textContent.trim() === 'Downtown Café';
            }"#,
                None,
            )
            .await
            .unwrap_or(false)
        },
    )
    .await;

    page.reload(None).await.unwrap();
    wait_for("Downtown Café persists after reload", || async {
        page.evaluate::<(), bool>(
            r#"() => {
                const heading = document.querySelector('#story-log .location-header');
                const btn = document.querySelector('#story-log .room-btn .room-btn-label');
                return !!heading && heading.textContent.trim() === 'Downtown Café'
                    && !!btn && btn.textContent.trim() === 'Downtown Café';
            }"#,
            None,
        )
        .await
        .unwrap_or(false)
    })
    .await;
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_creating_an_added_room_works_with_rewrite_open_and_persists)
        .await;
}
