use axum::http::StatusCode;
use chronicler_engine::test_support::TestAppBuilder;

use super::{
    assert_accepted, assert_turn, current_text_block, panel_of, turns, Rewrite, DRAFT_ONE,
    DRAFT_TWO, NARRATION,
};
use crate::answer_words::error_lines_of;
use crate::support::http_fixtures::{active_game, post_create_game};
use crate::support::http_requests::{post_empty, post_form, response_body};

const GONE: &str = "<div class=\"rewrite-gone\">This Message is no longer in the story.</div>";

async fn assert_gone(rewrite: &Rewrite, message: u64) {
    assert_eq!(rewrite.panel(message).await, GONE, "the panel of {message}");
}

async fn second_game(rewrite: &Rewrite) -> u64 {
    let first = rewrite.game().0;
    let game = active_game(&rewrite.state);
    let created = post_create_game(
        &rewrite.app,
        &rewrite.state,
        &game.world_key,
        &game.persona_key,
    )
    .await;
    assert!(created.status().is_success(), "the second Game is created");
    rewrite.settle().await;
    let second = rewrite.game().0;
    assert_ne!(second, first, "the new Game is active");
    switch_to(rewrite, first).await;
    second
}

async fn switch_to(rewrite: &Rewrite, game: u64) {
    let switched = post_empty(&rewrite.app, &format!("/games/{game}/switch")).await;
    assert!(
        switched.status().is_success(),
        "the switch to {game} is accepted"
    );
    rewrite.settle().await;
}

// [docs/specs/rewrite.md] SCENARIO: 47.50
#[tokio::test]
async fn test_the_chat_is_stored_so_a_new_server_shows_it_again() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .narration(DRAFT_TWO)
            .narration("Draft three.")
    })
    .await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Make it longer").await;
    rewrite.ask_again(narration).await;
    rewrite.ask(narration, "Shorter").await;
    let before = rewrite.panel(narration).await;

    let restarted = TestAppBuilder::default_test()
        .storage(std::sync::Arc::clone(&rewrite.state.job_deps.storage))
        .skip_seeding(true)
        .active_game(rewrite.game())
        .build();

    let after = panel_of(&restarted, narration).await;
    assert_eq!(after, before, "the new server shows the same chat");
    assert_turn(&after, 0, "Make it longer", Some(DRAFT_TWO));
    assert_turn(&after, 1, "Shorter", Some("Draft three."));
}

// [docs/specs/rewrite.md] SCENARIO: 47.51
#[tokio::test]
async fn test_a_delete_of_the_message_deletes_its_chat_and_the_one_before_gives_its_chat_back() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .turn("You wait.")
            .narration(DRAFT_TWO)
            .narration("Draft three.")
    })
    .await;
    let first = rewrite.last().id;
    rewrite.ask(first, "Shorter").await;
    rewrite.act("wait").await;
    let second = rewrite.last().id;
    rewrite.ask(second, "Longer").await;
    let input = rewrite.story()[rewrite.story().len() - 2].id;

    for message in [second, input] {
        let deleted = post_form(
            &rewrite.app,
            "/history/delete",
            &format!("message={message}"),
        )
        .await;
        assert_eq!(deleted.status(), StatusCode::OK, "the delete of {message}");
    }

    assert_gone(&rewrite, second).await;
    assert_eq!(rewrite.last().id, first, "N1 is the last Message");
    assert_turn(&rewrite.panel(first).await, 0, "Shorter", Some(DRAFT_ONE));
    assert_accepted(rewrite.rewrite(first, "Darker").await, "POST /rewrite").await;
    rewrite.settle().await;
    let gone = rewrite
        .state
        .game_view_query
        .rewrite_panel(rewrite.game(), second)
        .expect("the panel reads");
    assert!(gone.is_none(), "the chat of N2 went with it");
}

// [docs/specs/rewrite.md] SCENARIO: 47.52
#[tokio::test]
async fn test_a_retry_a_switch_or_an_edit_keeps_the_message_last_and_the_next_draft_starts_from_it()
{
    for row in ["retry", "switch", "edit"] {
        let rewrite = Rewrite::after_a_narration(|model| {
            let model = model.turn("Second text.").narration(DRAFT_ONE);
            let model = if row == "retry" {
                model.turn("Retry text.")
            } else {
                model
            };
            model.narration(DRAFT_TWO)
        })
        .await;
        let narration = rewrite.last().id;
        let retried = post_form(&rewrite.app, "/swipe/new", &format!("message={narration}")).await;
        assert_eq!(retried.status(), StatusCode::OK, "{row}: the second Swipe");
        rewrite.settle().await;
        assert_eq!(rewrite.message(narration).swipes.len(), 2, "{row}");
        rewrite.ask(narration, "Shorter").await;

        let (response, expected) = match row {
            "retry" => (
                post_form(&rewrite.app, "/swipe/new", &format!("message={narration}")).await,
                "Retry text.",
            ),
            "switch" => (
                post_empty(&rewrite.app, &format!("/message/{narration}/swipe/0")).await,
                NARRATION,
            ),
            _ => (
                post_form(
                    &rewrite.app,
                    &format!("/history/{narration}"),
                    "text=Edited+text.",
                )
                .await,
                "Edited text.",
            ),
        };
        assert_eq!(response.status(), StatusCode::OK, "{row}");
        rewrite.settle().await;

        assert_accepted(rewrite.rewrite(narration, "Darker").await, row).await;
        rewrite.settle().await;

        assert_turn(
            &rewrite.panel(narration).await,
            0,
            "Shorter",
            Some(DRAFT_ONE),
        );
        assert_eq!(
            current_text_block(&rewrite.last_draft_call()),
            expected,
            "{row}"
        );
    }
}

// [docs/specs/rewrite.md] SCENARIO: 47.53
#[tokio::test]
async fn test_after_an_action_the_panel_still_shows_the_old_chat_and_its_routes_are_refused() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).turn("You look around."))
            .await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;
    let before = rewrite.panel(narration).await;

    rewrite.act("look").await;

    assert_eq!(rewrite.panel(narration).await, before);
    let refused = rewrite.use_draft(narration, draft).await;
    assert_eq!(refused.status(), StatusCode::CONFLICT);
    let lines = error_lines_of("POST /rewrite/use", &response_body(refused).await);
    assert_eq!(
        lines[0],
        "The last Message changed, so the Draft was not used."
    );
    assert_eq!(rewrite.message(narration).swipes.len(), 1);
    assert_turn(
        &rewrite.panel(narration).await,
        0,
        "Shorter",
        Some(DRAFT_ONE),
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.54
#[tokio::test]
async fn test_a_reset_deletes_the_chats_of_the_old_game() {
    let rewrite = Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE)).await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Shorter").await;

    let reset = post_empty(&rewrite.app, "/reset").await;
    assert!(reset.status().is_success(), "the reset is accepted");
    rewrite.settle().await;

    assert_gone(&rewrite, narration).await;
    let opening = rewrite.last();
    assert_eq!(rewrite.story().len(), 1, "the new Game holds its opening");
    assert!(turns(&rewrite.panel(opening.id).await).is_empty());
}

// [docs/specs/rewrite.md] SCENARIO: 47.55
#[tokio::test]
async fn test_a_game_switch_shows_the_chat_of_each_game_only_while_it_is_active() {
    let rewrite = Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE)).await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Shorter").await;
    let a = rewrite.game().0;
    let b = second_game(&rewrite).await;

    switch_to(&rewrite, b).await;
    assert_gone(&rewrite, narration).await;

    switch_to(&rewrite, a).await;
    assert_turn(
        &rewrite.panel(narration).await,
        0,
        "Shorter",
        Some(DRAFT_ONE),
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.56
#[tokio::test]
async fn test_a_delete_of_a_saved_game_leaves_the_chat_of_the_active_game() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).narration(DRAFT_TWO)).await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Shorter").await;
    let a = rewrite.game().0;
    let b = second_game(&rewrite).await;
    switch_to(&rewrite, b).await;
    let b_opening = rewrite.last().id;
    rewrite.ask(b_opening, "Darker").await;
    switch_to(&rewrite, a).await;

    let deleted = post_empty(&rewrite.app, &format!("/games/{b}/delete")).await;

    assert_eq!(deleted.status(), StatusCode::OK);
    assert_turn(
        &rewrite.panel(narration).await,
        0,
        "Shorter",
        Some(DRAFT_ONE),
    );
}
