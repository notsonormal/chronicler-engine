use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::llm_message::{CallKind, LlmMessage, LlmMessagesFilter};
use chronicler_engine::domain::model::lorebook::{UnpromptedEntry, UnpromptedEntryKind};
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
        .list_latest_llm_messages(LlmMessagesFilter::All, 2_000)
        .expect("the list reads");

    assert_eq!(kept.len(), 1_000);
    assert_eq!(kept[0].model_name, "m1", "the oldest message is dropped");
}

#[test]
fn a_call_that_ends_after_its_game_was_deleted_is_kept_without_a_game() {
    let storage = empty_sqlite_storage();
    let game = seed_game_row(&storage, &test_new_game("W", "w", "p", "Gone"));
    storage
        .transaction(game, tx_token(), |tx| tx.delete_game())
        .expect("the delete commits");

    storage
        .save_llm_message(&LlmMessage {
            game: Some(game),
            ..llm_message("narrator", "late", None, 0)
        })
        .expect("a call of a deleted Game still saves");

    let saved = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 1)
        .expect("the list reads");
    assert_eq!(saved.len(), 1);
    assert_eq!(saved[0].game, None);
}

#[test]
fn a_reset_gives_the_llm_messages_of_the_old_game_to_the_new_game() {
    let storage = empty_sqlite_storage();
    let old = seed_game_row(&storage, &test_new_game("W", "w", "p", "Old"));
    let other = seed_game_row(&storage, &test_new_game("W", "w", "p", "Other"));
    let new = seed_game_row(&storage, &test_new_game("W", "w", "p", "New"));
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
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the list reads");
    let games: Vec<Option<GameId>> = kept.iter().map(|message| message.game).collect();
    assert_eq!(
        games,
        vec![Some(new), Some(other)],
        "the reset gives the rows of the old Game to the new Game and leaves the rows of other Games"
    );
}

#[test]
fn filtered_listing_returns_only_one_game_or_all_including_deleted_game_rows() {
    let storage = empty_sqlite_storage();
    let first = seed_game_row(&storage, &test_new_game("W", "w", "p", "First"));
    let second = seed_game_row(&storage, &test_new_game("W", "w", "p", "Second"));
    for (game, model, call_kind, offset) in [
        (Some(first), "m-first", Some(CallKind::Narration), -30),
        (Some(second), "m-second", Some(CallKind::Options), -20),
        (None, "m-deleted", Some(CallKind::Quantifier), -10),
    ] {
        storage
            .save_llm_message(&LlmMessage {
                game,
                call_kind,
                ..llm_message("narrator", model, None, offset)
            })
            .expect("the save lands");
    }

    let only_first = storage
        .list_latest_llm_messages(LlmMessagesFilter::Game(first), 50)
        .expect("filtered read succeeds");
    assert_eq!(only_first.len(), 1);
    assert_eq!(only_first[0].model_name, "m-first");
    assert_eq!(only_first[0].call_kind, Some(CallKind::Narration));

    let all = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("all read succeeds");
    let models: Vec<&str> = all.iter().map(|m| m.model_name.as_str()).collect();
    assert_eq!(models, vec!["m-first", "m-second", "m-deleted"]);
}

#[test]
fn unprompted_entries_roundtrip_through_storage() {
    let storage = empty_sqlite_storage();
    let entries = vec![
        UnpromptedEntry {
            kind: UnpromptedEntryKind::Character,
            key: "katryn".to_string(),
            name: "Katryn Vance".to_string(),
        },
        UnpromptedEntry {
            kind: UnpromptedEntryKind::Lore,
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
        },
    ];
    storage
        .save_llm_message(&LlmMessage {
            call_kind: Some(CallKind::Narration),
            unprompted_entries: entries.clone(),
            ..llm_message("narrator", "m-unprompted", None, 0)
        })
        .expect("save with unprompted entries succeeds");

    let latest = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 1)
        .expect("list reads");
    assert_eq!(latest.len(), 1);
    assert_eq!(latest[0].unprompted_entries, entries);

    let single = storage
        .get_llm_message(latest[0].id)
        .expect("get reads")
        .expect("row exists");
    assert_eq!(single.unprompted_entries, entries);
}
