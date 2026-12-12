use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::llm_message::LlmMessage;
use chronicler_engine::test_support::fixtures::llm_message;
use chronicler_engine::test_support::{empty_sqlite_storage, seed_game_row, test_new_game, tx_token};

#[test]
fn storage_keeps_the_1000_newest_llm_messages() {
    let storage = empty_sqlite_storage();
    for offset in 0..1_001 {
        storage
            .save_llm_message(&llm_message(
                "narrator",
                &format!("m{offset}"),
                None,
                offset - 2_000,
            ))
            .expect("the save lands");
    }

    let kept = storage
        .list_latest_llm_messages(2_000)
        .expect("the list reads");

    assert_eq!(kept.len(), 1_000);
    assert_eq!(kept[0].model_name, "m1", "the oldest message is dropped");
}

#[test]
fn a_call_that_ends_after_its_game_was_deleted_is_kept_without_a_game() {
    let storage = empty_sqlite_storage();
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "P", "Gone"));
    storage
        .transaction(game, tx_token(), |tx| tx.delete_game())
        .expect("the delete commits");

    storage
        .save_llm_message(&LlmMessage {
            game: Some(game),
            ..llm_message("narrator", "late", None, 0)
        })
        .expect("a call of a deleted Game still saves");

    let saved = storage.list_latest_llm_messages(1).expect("the list reads");
    assert_eq!(saved.len(), 1);
    assert_eq!(saved[0].game, None);
}

#[test]
fn a_reset_gives_the_llm_messages_of_the_old_game_to_the_new_game() {
    let storage = empty_sqlite_storage();
    let old = seed_game_row(&storage, &test_new_game("W", "w", "p", "P", "Old"));
    let other = seed_game_row(&storage, &test_new_game("W", "w", "p", "P", "Other"));
    let new = seed_game_row(&storage, &test_new_game("W", "w", "p", "P", "New"));
    for (game, model, offset) in [(old, "old", 0), (other, "other", 1)] {
        storage
            .save_llm_message(&LlmMessage {
                game: Some(game),
                ..llm_message("narrator", model, None, offset)
            })
            .expect("the save lands");
    }

    storage
        .transaction(old, tx_token(), |tx| {
            tx.give_llm_messages_to(new)?;
            tx.delete_game()
        })
        .expect("the unit of the reset commits");

    let kept = storage
        .list_latest_llm_messages(10)
        .expect("the list reads");
    let games: Vec<Option<GameId>> = kept.iter().map(|message| message.game).collect();
    assert_eq!(
        games,
        vec![Some(new), Some(other)],
        "the reset gives the rows of the old Game to the new Game and leaves the rows of other Games"
    );
}
