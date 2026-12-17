use std::time::Duration;

use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::llm_message::CallKind;

use super::support::{wait_until_dialog_closed, StubRunner};
use super::*;

const OPEN_CONTROL: &str = ".llm-message-open";
const GAME_FILTER: &str = "#llm-messages-game-filter";
const RECORD: &str = "#edit-dialog .llm-message-record";

async fn open_llm_messages_tab(page: &playwright_rs::Page) {
    page.locator(r#"[data-tab="llm-messages"]"#)
        .await
        .click(None)
        .await
        .unwrap();
    wait_until_visible(page, ".llm-message-card", Duration::from_millis(2000)).await;
}

async fn text_of(page: &playwright_rs::Page, selector: &str) -> String {
    page.evaluate::<String, String>(
        "(selector) => { const el = document.querySelector(selector); return el ? el.textContent : ''; }",
        Some(&selector.to_string()),
    )
    .await
    .unwrap()
}

async fn card_count(page: &playwright_rs::Page) -> usize {
    page.query_selector_all(".llm-message-card")
        .await
        .map(|cards| cards.len())
        .unwrap_or(0)
}

async fn press_open_and_wait_for_the_record(page: &playwright_rs::Page) {
    page.locator(OPEN_CONTROL)
        .await
        .press("Enter", None)
        .await
        .unwrap();
    wait_until_visible(page, RECORD, Duration::from_secs(5)).await;
}

// [docs/specs/browser_llm_messages.md] SCENARIO: 35.4
async fn check_a_new_llm_message_appears_after_a_record_was_opened_and_closed(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    open_llm_messages_tab(&page).await;
    for _ in 0..2 {
        press_open_and_wait_for_the_record(&page).await;
        page.locator("#edit-dialog [data-close-dialog]")
            .await
            .click(None)
            .await
            .unwrap();
        wait_until_dialog_closed(&page, "Close must close the dialog").await;
    }

    stub.llm_handle().record_message();
    let appeared = wait_for_condition_async(Duration::from_secs(5), POLL_INTERVAL, || async {
        card_count(&page).await == 2
    })
    .await;
    assert!(
        appeared,
        "a new LLM message must appear in the panel with no reload of the page"
    );
}

// [docs/specs/browser_llm_messages.md] SCENARIO: 35.7
async fn check_game_filter_switches_between_games_and_all_games_and_shows_call_kind(
    page: playwright_rs::Page,
    stub: StubServer,
) {
    stub.llm_handle().add_message(
        Some(GameId(2)),
        Some(CallKind::Options),
        "options",
        "second-model",
    );
    stub.llm_handle().add_message(
        None,
        Some(CallKind::Quantifier),
        "quantifier",
        "deleted-model",
    );

    open_llm_messages_tab(&page).await;

    let selected = page
        .evaluate::<(), String>(
            "() => document.querySelector('#llm-messages-game-filter').value",
            None,
        )
        .await
        .unwrap();
    assert_eq!(
        selected, "1",
        "Game dropdown must default to the active Game"
    );
    let active_text = text_of(&page, ".llm-message-list").await;
    assert!(
        active_text.contains("Narration"),
        "row shows its call kind: {active_text:?}"
    );
    assert!(!active_text.contains("second-model"), "{active_text:?}");
    assert!(!active_text.contains("deleted-model"), "{active_text:?}");

    page.locator(GAME_FILTER)
        .await
        .select_option("2", None)
        .await
        .unwrap();
    let switched_to_second = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(50),
        || async {
            let text = text_of(&page, ".llm-message-list").await;
            text.contains("second-model")
                && !text.contains("canned")
                && !text.contains("deleted-model")
        },
    )
    .await;
    assert!(
        switched_to_second,
        "selecting Game 2 must show only Game 2's messages"
    );
    let second_text = text_of(&page, ".llm-message-list").await;
    assert!(
        second_text.contains("Options"),
        "Game 2 row shows Options kind: {second_text:?}"
    );

    page.locator(GAME_FILTER)
        .await
        .select_option("all", None)
        .await
        .unwrap();
    let switched_to_all = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(50),
        || async {
            let text = text_of(&page, ".llm-message-list").await;
            text.contains("second-model")
                && text.contains("deleted-model")
                && text.contains("Narration")
        },
    )
    .await;
    assert!(
        switched_to_all,
        "selecting All Games must show all messages including deleted Game"
    );
    let all_text = text_of(&page, ".llm-message-list").await;
    assert!(
        all_text.contains("Quantifier"),
        "deleted-Game row shows Quantifier kind: {all_text:?}"
    );

    stub.changes_handle().set_game(Some(2));
    let reset_to_new_active = wait_for_condition_async(
        Duration::from_secs(5),
        Duration::from_millis(50),
        || async {
            let value = page
                .evaluate::<(), String>(
                    "() => document.querySelector('#llm-messages-game-filter')?.value ?? ''",
                    None,
                )
                .await
                .unwrap_or_default();
            let text = text_of(&page, ".llm-message-list").await;
            value == "2" && text.contains("second-model") && !text.contains("deleted-model")
        },
    )
    .await;
    assert!(
        reset_to_new_active,
        "switching the active Game must reset the Game filter to the newly active Game"
    );
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_a_new_llm_message_appears_after_a_record_was_opened_and_closed,
        )
        .await;
    runner
        .run(
            StubActionOutcome::Pending,
            check_game_filter_switches_between_games_and_all_games_and_shows_call_kind,
        )
        .await;
}
