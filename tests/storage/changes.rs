use chronicler_engine::adapters::driven::storage::{Storage, Tx, TxWrite};
use chronicler_engine::domain::model::change::{ChangeKind, ChangeVersions};
use chronicler_engine::domain::model::dock::{DockRecord, OptionsFailure};
use chronicler_engine::domain::model::game::{
    DisplayName, GameId, GameSettings, GameSettingsSave, NewGame,
};
use chronicler_engine::domain::model::message::SwipeAt;
use chronicler_engine::domain::model::memory_entry::MemoryEntry;
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense};
use chronicler_engine::test_support::{
    test_new_game, dummy_message, dummy_swipe, empty_sqlite_storage, seed_game_row, tx_token,
};

fn new_game(name: &str) -> NewGame {
    test_new_game(
        "Seam World",
        "seam_world",
        "seam_persona",
        "Seam Persona",
        name,
    )
}

fn gate_memory_entry() -> MemoryEntry {
    MemoryEntry {
        from: 1,
        to: 2,
        time: "Evening".to_string(),
        place: "The gate".to_string(),
        took_part: vec!["Mara".to_string()],
        others: Vec::new(),
        what_happened: "Mara waited.".to_string(),
    }
}

/// Every kind of write, each once. `write_case` has no wildcard arm, so a new `TxWrite` does
/// not compile until it has a case there, and the slots keep this list whole.
const ALL_WRITES: [TxWrite; 19] = [
    TxWrite::InsertGame,
    TxWrite::DeleteGame,
    TxWrite::InsertMessage,
    TxWrite::SetActiveSwipe,
    TxWrite::DeleteMessage,
    TxWrite::InsertSwipe,
    TxWrite::SetSwipeText,
    TxWrite::SetSwipeState,
    TxWrite::SetGameFailure,
    TxWrite::SetGameSettings,
    TxWrite::PutDock,
    TxWrite::PutOptionsFailure,
    TxWrite::InsertMemoryEntries,
    TxWrite::GiveLlmMessagesTo,
    TxWrite::CopyMemoryEntries,
    TxWrite::AddRewriteRequest,
    TxWrite::AddDraft,
    TxWrite::ShowDraft,
    TxWrite::MarkDraftUsed,
];

/// `slot` is the position of the write in `ALL_WRITES`.
struct WriteCase {
    slot: usize,
    raises: &'static [ChangeKind],
}

fn write_case(write: TxWrite) -> WriteCase {
    let (slot, raises): (usize, &'static [ChangeKind]) = match write {
        TxWrite::InsertGame => (0, &[ChangeKind::GAMES]),
        TxWrite::DeleteGame => (1, &[ChangeKind::GAMES, ChangeKind::LLM_MESSAGES]),
        TxWrite::InsertMessage => (2, &[ChangeKind::STORY, ChangeKind::GAMES]),
        TxWrite::SetActiveSwipe => (3, &[ChangeKind::STORY]),
        TxWrite::DeleteMessage => (4, &[ChangeKind::STORY, ChangeKind::GAMES]),
        TxWrite::InsertSwipe => (5, &[ChangeKind::STORY]),
        TxWrite::SetSwipeText => (6, &[ChangeKind::STORY]),
        TxWrite::SetSwipeState => (7, &[ChangeKind::STORY]),
        TxWrite::SetGameFailure => (8, &[ChangeKind::BUSY_STATE]),
        TxWrite::SetGameSettings => (9, &[ChangeKind::GAMES]),
        TxWrite::PutDock => (10, &[ChangeKind::OPTIONS]),
        TxWrite::PutOptionsFailure => (11, &[ChangeKind::OPTIONS]),
        TxWrite::InsertMemoryEntries => (12, &[ChangeKind::STORY]),
        TxWrite::GiveLlmMessagesTo => (13, &[]),
        TxWrite::CopyMemoryEntries => (14, &[ChangeKind::STORY]),
        TxWrite::AddRewriteRequest => (15, &[ChangeKind::REWRITE]),
        TxWrite::AddDraft => (16, &[ChangeKind::REWRITE]),
        TxWrite::ShowDraft => (17, &[ChangeKind::REWRITE]),
        TxWrite::MarkDraftUsed => (18, &[ChangeKind::REWRITE]),
    };
    WriteCase { slot, raises }
}

/// The create unit serves a new Game, so `InsertGame` raises no Game kind.
fn commit_alone(storage: &Storage, game: GameId, message: u64, draft: u64, write: TxWrite) {
    let at = SwipeAt { message, swipe: 0 };
    let unit = |body: &dyn Fn(&mut Tx<'_>) -> Result<(), chronicler_engine::error::EngineError>| {
        storage
            .transaction(game, tx_token(), |tx| body(tx))
            .unwrap_or_else(|error| panic!("the unit of {write:?} commits: {error}"));
    };
    match write {
        TxWrite::InsertGame => storage
            .transaction_new_game(&new_game("Created"), tx_token(), |_, _| Ok(()))
            .expect("the create unit commits"),
        TxWrite::DeleteGame => unit(&|tx| tx.delete_game()),
        TxWrite::InsertMessage => {
            unit(&|tx| tx.insert_message(&dummy_message("another")).map(|_| ()))
        }
        TxWrite::SetActiveSwipe => unit(&|tx| tx.set_active_swipe(at)),
        TxWrite::DeleteMessage => unit(&|tx| tx.delete_message(message)),
        TxWrite::InsertSwipe => {
            unit(&|tx| tx.insert_swipe(SwipeAt { message, swipe: 1 }, &dummy_swipe("second")))
        }
        TxWrite::SetSwipeText => unit(&|tx| tx.set_swipe_text(at, "edited")),
        TxWrite::SetSwipeState => unit(&|tx| tx.set_swipe_state(at, &dummy_swipe("x").state)),
        TxWrite::SetGameFailure => unit(&|tx| tx.set_game_failure(None)),
        TxWrite::SetGameSettings => unit(&|tx| {
            let settings = GameSettings {
                narrative_perspective: NarrativePerspective::Second,
                narrative_tense: NarrativeTense::Present,
                ..new_game("Settings").settings
            };
            tx.set_game_settings(&GameSettingsSave {
                display_name: DisplayName::parse("Renamed").expect("a Display name"),
                settings,
            })
        }),
        TxWrite::PutDock => unit(&|tx| tx.put_dock(&DockRecord::default())),
        TxWrite::PutOptionsFailure => unit(&|tx| {
            tx.put_options_failure(&OptionsFailure {
                reason: "no set".to_string(),
                raw: "raw".to_string(),
            })
        }),
        TxWrite::InsertMemoryEntries => {
            unit(&|tx| tx.insert_memory_entries(at, &[gate_memory_entry()]))
        }
        TxWrite::GiveLlmMessagesTo => unit(&|tx| tx.give_llm_messages_to(GameId(game.0 + 1))),
        TxWrite::CopyMemoryEntries => unit(&|tx| {
            tx.insert_swipe(SwipeAt { message, swipe: 1 }, &dummy_swipe("second"))
                .and_then(|()| tx.copy_memory_entries(at, SwipeAt { message, swipe: 1 }, message))
        }),
        TxWrite::AddRewriteRequest => {
            unit(&|tx| tx.add_rewrite_request(message, "Shorter").map(|_| ()))
        }
        TxWrite::AddDraft => unit(&|tx| tx.add_draft(message, "Draft two.").map(|_| ())),
        TxWrite::ShowDraft => unit(&|tx| tx.show_draft(draft)),
        TxWrite::MarkDraftUsed => unit(&|tx| tx.mark_draft_used(draft)),
    }
}

fn moved_kinds(before: &ChangeVersions, after: &ChangeVersions) -> Vec<ChangeKind> {
    ChangeKind::ALL
        .into_iter()
        .filter(|&kind| before.number(kind) != after.number(kind))
        .collect()
}

#[test]
fn each_kind_of_write_raises_exactly_its_kinds() {
    let slots: Vec<usize> = ALL_WRITES
        .iter()
        .map(|&write| write_case(write).slot)
        .collect();
    assert_eq!(
        slots,
        (0..ALL_WRITES.len()).collect::<Vec<_>>(),
        "ALL_WRITES lists every write once, in the order of its slot"
    );

    for write in ALL_WRITES {
        let storage = empty_sqlite_storage();
        let game = seed_game_row(&storage, &new_game("Alone"));
        let (message, draft) = storage
            .transaction(game, tx_token(), |tx| {
                let message = tx.insert_message(&dummy_message("hello"))?;
                tx.insert_swipe(SwipeAt { message, swipe: 0 }, &dummy_swipe("hello"))?;
                tx.add_rewrite_request(message, "Longer")?;
                let draft = tx.add_draft(message, "Draft one.")?;
                Ok((message, draft))
            })
            .expect("the setup unit commits");
        let before = storage.changes().versions(Some(game));

        commit_alone(&storage, game, message, draft, write);

        let after = storage.changes().versions(Some(game));
        let expected: Vec<ChangeKind> = ChangeKind::ALL
            .into_iter()
            .filter(|kind| write_case(write).raises.contains(kind))
            .collect();
        assert_eq!(
            moved_kinds(&before, &after),
            expected,
            "the kinds that {write:?} moved"
        );
    }
}
