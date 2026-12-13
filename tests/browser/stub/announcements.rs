use std::time::Duration;

use playwright_rs::AriaRole;

use chronicler_engine::domain::model::state::generation_status::{GenerationFailureKind, Step};

use super::*;
use super::support::StubRunner;

async fn watch_live_region(page: &playwright_rs::Page, region_id: &str) {
    page.evaluate::<String, ()>(
        r#"(id) => {
            const region = document.getElementById(id);
            window.__liveCounts = window.__liveCounts || {};
            window.__liveCounts[id] = 0;
            new MutationObserver(() => {
                window.__liveCounts[id] += 1;
            }).observe(region, { childList: true, characterData: true, subtree: true });
        }"#,
        Some(&region_id.to_string()),
    )
    .await
    .unwrap();
}

async fn live_region_changes(page: &playwright_rs::Page, region_id: &str) -> i64 {
    page.evaluate::<String, i64>(
        r#"(id) => (window.__liveCounts && window.__liveCounts[id]) || 0"#,
        Some(&region_id.to_string()),
    )
    .await
    .unwrap()
}

async fn read_live_region(page: &playwright_rs::Page, region_id: &str) -> (String, String) {
    page.evaluate::<String, (String, String)>(
        r#"(id) => {
            const region = document.getElementById(id);
            if (!region) return ['', ''];
            return [region.getAttribute('role') || '', region.textContent.trim()];
        }"#,
        Some(&region_id.to_string()),
    )
    .await
    .unwrap()
}

async fn assert_live_region_role(page: &playwright_rs::Page, region_id: &str, role: AriaRole) {
    let by_role = page.get_by_role(role, None).await;
    let by_id = page.locator(&format!("#{region_id}")).await;
    let matches = by_role.and_(&by_id).count().await.unwrap_or(0);
    assert_eq!(
        matches, 1,
        "#{region_id} must compute to the {role:?} accessibility role"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.23
async fn check_status_changes_are_announced_once(page: playwright_rs::Page, stub: StubServer) {
    let status = stub.status_handle();
    assert_live_region_role(&page, "status-announcer", AriaRole::Status).await;
    assert_live_region_role(&page, "status-error-announcer", AriaRole::Alert).await;
    let (_, phase_text) = read_live_region(&page, "status-announcer").await;
    assert_eq!(phase_text, "", "the phase announcer starts empty");

    watch_live_region(&page, "status-announcer").await;
    watch_live_region(&page, "status-error-announcer").await;

    status.set(StubStatus::Step(Step::Narrating));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(8),
            Duration::from_millis(100),
            || async {
                read_live_region(&page, "status-announcer")
                    .await
                    .1
                    .contains("Generating narration")
            }
        )
        .await,
        "the phase transition should be announced"
    );
    assert_eq!(
        live_region_changes(&page, "status-announcer").await,
        1,
        "the phase change should be announced exactly once"
    );

    load_screen_now(&page).await;
    assert_eq!(
        live_region_changes(&page, "status-announcer").await,
        1,
        "an unchanged phase must not be re-announced on a later load"
    );

    status.set(StubStatus::Error(
        GenerationFailureKind::Other,
        "narration failed".to_string(),
    ));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(8),
            Duration::from_millis(100),
            || async {
                !read_live_region(&page, "status-error-announcer")
                    .await
                    .1
                    .is_empty()
            }
        )
        .await,
        "the generation error should be announced"
    );
    let (_, error_text) = read_live_region(&page, "status-error-announcer").await;
    assert_eq!(
        error_text, "The engine failed with an internal error.",
        "the error announcer must carry the short user-facing line, not the raw text"
    );

    status.set(StubStatus::Idle);
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(8),
            Duration::from_millis(100),
            || async { read_live_region(&page, "status-announcer").await.1 == "Ready" }
        )
        .await,
        "the return to Ready should be announced"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.24
async fn check_new_narration_and_options_are_announced_once(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    let log = stub.story_log_handle();
    let options = stub.options_handle();
    assert_live_region_role(&page, "narration-announcer", AriaRole::Status).await;
    assert_live_region_role(&page, "options-announcer", AriaRole::Status).await;

    watch_live_region(&page, "narration-announcer").await;
    watch_live_region(&page, "options-announcer").await;

    assert_eq!(
        read_live_region(&page, "narration-announcer").await.1,
        "",
        "loading the page must not announce the whole log"
    );

    log.append_narration("A new dawn breaks over the courtyard.");
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(8),
            Duration::from_millis(100),
            || async {
                read_live_region(&page, "narration-announcer")
                    .await
                    .1
                    .contains("A new dawn breaks over the courtyard.")
            }
        )
        .await,
        "the new narration should be announced"
    );
    let narration = read_live_region(&page, "narration-announcer").await.1;
    assert!(
        !narration.contains("Welcome to the Test World"),
        "the announcement must be scoped to the changed entry, got {narration:?}"
    );
    assert_eq!(
        live_region_changes(&page, "narration-announcer").await,
        1,
        "the new narration should be announced exactly once"
    );

    wait_for_element_children(&page, "#options-dock .option-item", 3).await;
    options.serve_alternate_set(true);
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(8),
            Duration::from_millis(100),
            || async {
                read_live_region(&page, "options-announcer")
                    .await
                    .1
                    .contains("Search the cellar")
            }
        )
        .await,
        "the changed option set should be announced"
    );
    assert_eq!(
        live_region_changes(&page, "options-announcer").await,
        1,
        "the changed option set should be announced exactly once"
    );

    load_screen_now(&page).await;
    load_screen_now(&page).await;
    assert_eq!(
        live_region_changes(&page, "narration-announcer").await,
        1,
        "a later load must not re-announce the narration"
    );
    assert_eq!(
        live_region_changes(&page, "options-announcer").await,
        1,
        "a later load must not re-announce the options"
    );
}

// [docs/specs/browser_dashboard.md] SCENARIO: 16.97
async fn check_game_switch_resets_announcement_memories_and_cleared_failure_announces_ready(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    wait_for_screen_current(&page).await;
    wait_for_element_children(&page, "#options-dock .option-item", 3).await;

    stub.story_log_handle().set_extra_oldest(true);
    stub.options_handle().serve_alternate_set(true);
    stub.changes_handle().set_game(Some(2));
    load_screen_now(&page).await;

    let switched = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(25),
        || async {
            page.evaluate::<(), bool>(
                "() => document.documentElement.dataset.game === '2' && document.getElementById('story-log').textContent.includes('An older turn')",
                None,
            )
            .await
            .unwrap_or(false)
        },
    )
    .await;
    assert!(switched, "the screen shows Game 2");
    assert_eq!(
        read_live_region(&page, "narration-announcer").await.1,
        "",
        "switching Games must not announce the other Game's story"
    );
    assert_eq!(
        read_live_region(&page, "options-announcer").await.1,
        "",
        "switching Games must not announce the other Game's options"
    );

    stub.story_log_handle()
        .append_narration("A ship bell rings across the quay.");
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async {
                read_live_region(&page, "narration-announcer")
                    .await
                    .1
                    .contains("A ship bell rings across the quay.")
            }
        )
        .await,
        "a later narration in Game 2 is announced"
    );
    assert!(
        !read_live_region(&page, "narration-announcer")
            .await
            .1
            .contains("An older turn"),
        "only the new narration in Game 2 is announced"
    );

    stub.status_handle().set(StubStatus::Step(Step::Narrating));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async {
                read_live_region(&page, "status-announcer")
                    .await
                    .1
                    .contains("Generating narration")
            }
        )
        .await
    );
    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async { read_live_region(&page, "status-announcer").await.1 == "Ready" }
        )
        .await
    );

    stub.status_handle().set(StubStatus::Error(
        GenerationFailureKind::Other,
        "narration failed".to_string(),
    ));
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async {
                !read_live_region(&page, "status-error-announcer")
                    .await
                    .1
                    .is_empty()
            }
        )
        .await
    );
    watch_live_region(&page, "status-announcer").await;

    stub.status_handle().set(StubStatus::Idle);
    load_screen_now(&page).await;
    assert!(
        wait_for_condition_async(
            Duration::from_secs(5),
            Duration::from_millis(25),
            || async {
                read_live_region(&page, "status-announcer").await.1 == "Ready"
                    && live_region_changes(&page, "status-announcer").await >= 1
            }
        )
        .await,
        "clearing a failure line announces Ready even when Ready had been shown before"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_status_changes_are_announced_once,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_new_narration_and_options_are_announced_once,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_game_switch_resets_announcement_memories_and_cleared_failure_announces_ready,
        )
        .await;
}
