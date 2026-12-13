use crate::adapters::driven::storage::{Backend, Storage, StorageCall, Tx};
use crate::domain::model::game::GameId;
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::message::{Maker, Swipe, SwipeAt};
use crate::domain::model::rewrite::RewriteChat;
use crate::error::EngineError;
use crate::test_support::{
    dummy_message, empty_sqlite_storage, seed_game_row, test_new_game, tx_token, TestSwipeState,
};

fn swipe(text: &str) -> Swipe {
    Swipe::new(text, Maker::Narrator, TestSwipeState::in_room("room1"))
}

fn game_of(storage: &Storage, name: &str) -> GameId {
    seed_game_row(
        storage,
        &test_new_game("World", "world", "persona", "Persona", name),
    )
}

/// The ids of the Game's Messages, one Swipe each, oldest first.
fn story_of(storage: &Storage, game: GameId, count: usize) -> Vec<u64> {
    storage
        .transaction(game, tx_token(), |tx| {
            (0..count)
                .map(|n| {
                    let message = tx.insert_message(&dummy_message(&format!("m{n}")))?;
                    tx.insert_swipe(SwipeAt { message, swipe: 0 }, &swipe(&format!("m{n}")))?;
                    Ok(message)
                })
                .collect()
        })
        .expect("the story lands")
}

fn entry(from: u64, to: u64) -> MemoryEntry {
    MemoryEntry {
        from,
        to,
        time: "dusk".to_string(),
        place: "the gate".to_string(),
        took_part: vec!["Ann".to_string()],
        others: Vec::new(),
        what_happened: format!("{from}..{to}"),
    }
}

fn chat_of(storage: &Storage, game: GameId, message: u64) -> Option<RewriteChat> {
    storage
        .rewrite()
        .chat(game, message)
        .expect("the chat reads")
}

fn in_tx<T>(
    storage: &Storage,
    game: GameId,
    f: impl FnOnce(&mut Tx<'_>) -> Result<T, EngineError>,
) -> T {
    storage
        .transaction(game, tx_token(), f)
        .expect("the unit commits")
}

#[test]
fn a_new_draft_answers_the_last_request_and_becomes_its_shown_draft() {
    let storage = empty_sqlite_storage();
    let game = game_of(&storage, "Chat");
    let [message] = story_of(&storage, game, 1)[..] else {
        unreachable!()
    };

    let (first, second, third) = in_tx(&storage, game, |tx| {
        tx.add_rewrite_request(message, "Make it longer")?;
        let first = tx.add_draft(message, "Draft one.")?;
        let second = tx.add_draft(message, "Draft two.")?;
        tx.add_rewrite_request(message, "Less dialogue")?;
        let third = tx.add_draft(message, "Draft three.")?;
        Ok((first, second, third))
    });

    let chat = chat_of(&storage, game, message).expect("the Message is in the story");
    let shown: Vec<_> = chat
        .requests
        .iter()
        .map(|request| (request.text.as_str(), request.shown_draft().map(|d| d.id)))
        .collect();
    assert_eq!(
        shown,
        [
            ("Make it longer", Some(second)),
            ("Less dialogue", Some(third))
        ]
    );
    assert_eq!(chat.requests[0].drafts.len(), 2);
    assert_eq!(chat.requests[0].drafts[0].id, first);
}

#[test]
fn show_and_use_mark_only_the_named_draft() {
    let storage = empty_sqlite_storage();
    let game = game_of(&storage, "Show");
    let [message] = story_of(&storage, game, 1)[..] else {
        unreachable!()
    };
    let (first, second) = in_tx(&storage, game, |tx| {
        tx.add_rewrite_request(message, "Shorter")?;
        Ok((
            tx.add_draft(message, "One.")?,
            tx.add_draft(message, "Two.")?,
        ))
    });

    in_tx(&storage, game, |tx| {
        tx.show_draft(first)?;
        tx.mark_draft_used(second)
    });

    let chat = chat_of(&storage, game, message).expect("the Message is in the story");
    let request = &chat.requests[0];
    assert_eq!(request.shown_draft().map(|d| d.id), Some(first));
    let used: Vec<_> = request.drafts.iter().map(|d| (d.id, d.used)).collect();
    assert_eq!(used, [(first, false), (second, true)]);
}

#[test]
fn a_message_with_no_chat_reads_an_empty_chat_and_a_gone_message_reads_none() {
    let storage = empty_sqlite_storage();
    let game = game_of(&storage, "Mine");
    let other = game_of(&storage, "Other");
    let [message] = story_of(&storage, game, 1)[..] else {
        unreachable!()
    };

    assert_eq!(
        chat_of(&storage, game, message),
        Some(RewriteChat::default())
    );
    assert_eq!(
        chat_of(&storage, other, message),
        None,
        "a Message of another Game"
    );
    assert_eq!(chat_of(&storage, game, message + 100), None);
}

#[test]
fn a_deleted_message_takes_its_chat_with_it() {
    let storage = empty_sqlite_storage();
    let game = game_of(&storage, "Delete");
    let [kept, deleted] = story_of(&storage, game, 2)[..] else {
        unreachable!()
    };
    in_tx(&storage, game, |tx| {
        tx.add_rewrite_request(deleted, "Shorter")?;
        tx.add_draft(deleted, "Short.")?;
        tx.add_rewrite_request(kept, "Longer")
    });

    in_tx(&storage, game, |tx| tx.delete_message(deleted));

    let rows: i64 = storage
        .with_backend_mut(StorageCall::RewriteChat, |backend| match backend {
            Backend::Sqlite { pool } => Ok(pool
                .conn()
                .query_row("SELECT COUNT(*) FROM rewrite_rows", [], |row| row.get(0))
                .expect("the rows count")),
        })
        .expect("the count reads");
    assert_eq!(rows, 1, "only the request of the kept Message stays");
    assert_eq!(
        chat_of(&storage, game, kept).map(|chat| chat.requests.len()),
        Some(1)
    );
}

#[test]
fn a_draft_of_another_game_is_not_found() {
    let storage = empty_sqlite_storage();
    let game = game_of(&storage, "Mine");
    let other = game_of(&storage, "Other");
    let [message] = story_of(&storage, game, 1)[..] else {
        unreachable!()
    };
    story_of(&storage, other, 1);
    let draft = in_tx(&storage, game, |tx| {
        tx.add_rewrite_request(message, "Shorter")?;
        tx.add_draft(message, "Short.")
    });

    let refused = storage.transaction(other, tx_token(), |tx| tx.show_draft(draft));

    assert!(
        matches!(refused, Err(EngineError::DraftNotFound(id)) if id == draft),
        "{refused:?}"
    );
}

#[test]
fn the_copy_keeps_only_the_entries_before_the_message_in_their_order() {
    let storage = empty_sqlite_storage();
    let game = game_of(&storage, "Copy");
    let [_, _, _, last] = story_of(&storage, game, 4)[..] else {
        unreachable!()
    };
    let from = SwipeAt {
        message: last,
        swipe: 0,
    };
    let to = SwipeAt {
        message: last,
        swipe: 1,
    };
    in_tx(&storage, game, |tx| {
        tx.insert_memory_entries(
            from,
            &[entry(1, 1), entry(2, 3), entry(3, last), entry(last, last)],
        )
    });

    in_tx(&storage, game, |tx| {
        tx.insert_swipe(to, &swipe("used Draft"))?;
        tx.copy_memory_entries(from, to, last)
    });

    let copied = storage
        .stories()
        .memory_entries_of_swipe(game, to, last + 1)
        .expect("the entries read");
    assert_eq!(copied, [entry(1, 1), entry(2, 3)]);
    let kept = storage
        .stories()
        .memory_entries_of_swipe(game, from, last + 1)
        .expect("the entries read");
    assert_eq!(kept.len(), 4, "the copy leaves the source Swipe as it was");
}
