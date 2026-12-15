use std::time::Duration;

use super::*;

async fn delete_control_state(
    page: &playwright_rs::Page,
    connection_id: &str,
) -> (bool, bool, String) {
    let script = format!(
        r#"() => {{
            const row = document.getElementById('connection-{connection_id}');
            const button = row ? row.querySelector('.connection-actions .btn-danger') : null;
            return [
                !!button && button.disabled,
                !!button && button.hasAttribute('title'),
                button ? (button.getAttribute('title') || '') : '',
            ];
        }}"#
    );
    page.evaluate::<(), (bool, bool, String)>(&script, None)
        .await
        .unwrap()
}

// [docs/specs/browser_settings.md] SCENARIO: 40.9
async fn check_moving_a_role_updates_the_delete_controls_of_the_connections_it_leaves_and_joins(
    page: playwright_rs::Page,
    _port: u16,
) {
    const A: &str = "conn-test-mock";
    const B: &str = "openrouter-euryale";
    open_settings_tab(&page).await;

    let (a_disabled, _, a_title) = delete_control_state(&page, A).await;
    let (b_disabled, b_has_title, _) = delete_control_state(&page, B).await;
    assert!(
        a_disabled && a_title.contains("Narrator") && a_title.contains("Quantifier"),
        "Connection A's Delete must be disabled naming Narrator and Quantifier while both Roles use it, got title {a_title:?}"
    );
    assert!(
        !b_disabled && !b_has_title,
        "unused Connection B's Delete must be enabled with no title attribute"
    );

    select_option_and_await_saved(&page, "#role-select-quantifier", B, "role-saved-quantifier")
        .await;
    let moved_quantifier =
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            let (b_disabled, _, b_title) = delete_control_state(&page, B).await;
            let (a_disabled, _, a_title) = delete_control_state(&page, A).await;
            b_disabled
                && b_title.contains("Quantifier")
                && !b_title.contains("Narrator")
                && a_disabled
                && a_title.contains("Narrator")
                && !a_title.contains("Quantifier")
        })
        .await;
    assert!(
        moved_quantifier,
        "after Quantifier moves to B, B's Delete is disabled naming Quantifier and A's title names Narrator only"
    );

    select_option_and_await_saved(&page, "#role-select-narrator", B, "role-saved-narrator").await;
    let moved_narrator =
        wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
            let (a_disabled, a_has_title, _) = delete_control_state(&page, A).await;
            let (b_disabled, _, b_title) = delete_control_state(&page, B).await;
            !a_disabled
                && !a_has_title
                && b_disabled
                && b_title.contains("Narrator")
                && b_title.contains("Quantifier")
        })
        .await;
    assert!(
        moved_narrator,
        "after Narrator moves to B, A's Delete is enabled with no title attribute and B's names both Roles"
    );
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_moving_a_role_updates_the_delete_controls_of_the_connections_it_leaves_and_joins)
        .await;
}
