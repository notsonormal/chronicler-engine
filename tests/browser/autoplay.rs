use std::time::Duration;

use super::*;

const RUN_STATUS: &str = "Autoplay: cycle 1/10";

async fn wait_for<Fut>(description: &str, condition: impl Fn() -> Fut)
where
    Fut: std::future::Future<Output = bool>,
{
    wait_for_within(Duration::from_secs(10), description, condition).await;
}

async fn wait_for_within<Fut>(timeout: Duration, description: &str, condition: impl Fn() -> Fut)
where
    Fut: std::future::Future<Output = bool>,
{
    assert!(
        wait_for_condition_async(timeout, POLL_INTERVAL, condition).await,
        "timed out waiting for: {description}"
    );
}

async fn story_controls_all(page: &playwright_rs::Page, disabled: bool) -> bool {
    page.evaluate::<bool, bool>(
        r#"(disabled) => ['.edit-btn', '.delete-btn', '.swipe-btn[aria-label="Retry"]'].every((selector) => {
            const controls = Array.from(document.querySelectorAll('#story-log ' + selector));
            return controls.length > 0 && controls.every((control) => control.disabled === disabled);
        })"#,
        Some(&disabled),
    )
    .await
    .unwrap()
}

const ACTIVE_GAME_SETTINGS: &str = ".game-item.active [id^=\"game-settings-open-\"]";

async fn open_settings_and_read_save_state(page: &playwright_rs::Page) -> (bool, String) {
    click_and_settle(page, ACTIVE_GAME_SETTINGS, "#edit-dialog-body").await;
    let state = game_settings_save_state(page).await;
    page.locator("#edit-dialog [data-close-dialog]")
        .await
        .click(None) // settle-guard-exempt: Cancel carries no hx attribute.
        .await
        .unwrap();
    wait_for("Cancel closes the dialog", || async {
        page.evaluate::<(), bool>("() => !document.getElementById('edit-dialog').open", None)
            .await
            .unwrap()
    })
    .await;
    state
}

async fn show_tab(page: &playwright_rs::Page, tab: &str) {
    page.evaluate::<String, ()>(
        "(tab) => document.querySelector(`.tab[data-tab=\"${tab}\"]`).click()", // settle-guard-exempt: a tab switch makes no htmx request.
        Some(&tab.to_string()),
    )
    .await
    .unwrap();
}

async fn control_is_usable(page: &playwright_rs::Page, selector: &str) -> bool {
    let locator = page.locator(selector).await;
    locator.is_visible().await.unwrap() && locator.is_enabled().await.unwrap()
}

async fn open_autoplay_menu(page: &playwright_rs::Page) {
    let more = page.locator("#more-actions-btn").await;
    more.click(None) // settle-guard-exempt: opening More actions makes no htmx request.
        .await
        .unwrap();
    wait_for("More actions menu opens", || async {
        page.locator("#menu-action-autoplay")
            .await
            .is_visible()
            .await
            .unwrap()
    })
    .await;
    let autoplay_item = page.locator("#menu-action-autoplay").await;
    autoplay_item
        .click(None) // settle-guard-exempt: expanding Autoplay makes no htmx request.
        .await
        .unwrap();
    wait_for("Autoplay panel opens", || async {
        page.locator("#autoplay-btn")
            .await
            .is_visible()
            .await
            .unwrap()
    })
    .await;
}

async fn start_a_held_run(page: &playwright_rs::Page, port: u16) -> SilentModel {
    send_action(page, "look").await;
    wait_for_status_ready(page).await;
    wait_for_element_children(page, "#story-log .log-entry", 3).await;
    assert!(
        story_controls_all(page, false).await,
        "before the run, the controls are enabled"
    );

    let silent_model = inject_silent_narrator(port).await;
    open_autoplay_menu(page).await;
    click_and_settle(page, "#autoplay-btn", "#status-display")
        .await
        .expect_settled("start the run");
    wait_for("the status display shows the run", || async {
        status_display_text(page).await.starts_with(RUN_STATUS)
    })
    .await;
    silent_model
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.1
async fn check_the_autoplay_control_starts_a_run_with_the_default_budget(
    page: playwright_rs::Page,
    port: u16,
) {
    let budget: String = page
        .evaluate::<(), String>(
            "(() => document.getElementById('autoplay-cycles').value)()",
            None,
        )
        .await
        .unwrap();
    assert_eq!(budget, "10", "the budget field defaults to 10");
    wait_for_status_ready(&page).await;
    assert_eq!(
        status_display_text(&page).await,
        "Ready",
        "a fresh Game starts from Ready"
    );

    let _silent_model = inject_silent_narrator(port).await;
    open_autoplay_menu(&page).await;
    click_and_settle(&page, "#autoplay-btn", "#status-display")
        .await
        .expect_settled("start the run");

    // Screen revision bumps on start, so polling shows it well within 3 s.
    wait_for_within(
        Duration::from_secs(3),
        "the status display shows the run with its budget",
        || async {
            status_display_text(&page).await == "Autoplay: cycle 1/10 Writing an Impersonate Input…"
        },
    )
    .await;
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.3
async fn check_while_a_run_holds_the_game_the_story_changing_controls_and_the_settings_save_are_disabled_until_stop(
    page: playwright_rs::Page,
    port: u16,
) {
    let _silent_model = start_a_held_run(&page, port).await;

    wait_for("the story log renders its controls disabled", || async {
        story_controls_all(&page, true).await
    })
    .await;
    open_games_tab(&page).await;
    assert_eq!(
        open_settings_and_read_save_state(&page).await,
        (
            true,
            "A generation or an Autoplay run holds this Game. Stop it to save.".to_string()
        ),
        "the Save of the Game settings is disabled, and the dialog says why"
    );
    show_tab(&page, "game").await;

    click_and_settle(&page, "#stop-btn", "#status-display")
        .await
        .expect_settled("stop the run");

    wait_for_status_ready(&page).await;
    assert!(control_is_usable(&page, "#command-input").await);
    assert!(control_is_usable(&page, "#submit-btn").await);
    wait_for("the story log renders its controls enabled", || async {
        story_controls_all(&page, false).await
    })
    .await;
    show_tab(&page, "games").await;
    assert_eq!(
        open_settings_and_read_save_state(&page).await,
        (false, String::new()),
        "after Stop the Save of the Game settings is enabled, with no reason line"
    );
}

// [docs/specs/browser_autoplay.md] SCENARIO: 42.4
async fn check_the_games_list_marks_a_game_that_a_run_holds(page: playwright_rs::Page, port: u16) {
    open_games_tab(&page).await;
    assert_eq!(
        page.locator("#games-tab .run-badge")
            .await
            .count()
            .await
            .unwrap(),
        0,
        "no run holds a Game yet"
    );
    show_tab(&page, "game").await;

    let _silent_model = inject_silent_narrator(port).await;
    open_autoplay_menu(&page).await;
    click_and_settle(&page, "#autoplay-btn", "#status-display")
        .await
        .expect_settled("start the run");
    show_tab(&page, "games").await;
    wait_for("the loaded Games panel marks the Game", || async {
        page.locator("#games-tab .game-item.active .run-badge")
            .await
            .count()
            .await
            .unwrap()
            == 1
    })
    .await;

    show_tab(&page, "game").await;
    click_and_settle(&page, "#stop-btn", "#status-display")
        .await
        .expect_settled("stop the run");
    show_tab(&page, "games").await;
    wait_for("the Games panel drops the mark", || async {
        page.locator("#games-tab .run-badge")
            .await
            .count()
            .await
            .unwrap()
            == 0
    })
    .await;
}

pub(super) async fn run_checks(runner: &mut FullStackRunner) {
    runner
        .run(check_the_autoplay_control_starts_a_run_with_the_default_budget)
        .await;
    runner.run(check_while_a_run_holds_the_game_the_story_changing_controls_and_the_settings_save_are_disabled_until_stop).await;
    runner
        .run(check_the_games_list_marks_a_game_that_a_run_holds)
        .await;
}
