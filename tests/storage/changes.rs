use chronicler_engine::adapters::driven::storage::{Storage, TestOverride, Tx, TxWrite};
use chronicler_engine::domain::model::card_change::{
    CardChange, CardChangeField, CardChangeOrigin, CardTarget,
};
use chronicler_engine::domain::model::dock::{DockRecord, OptionsFailure};
use chronicler_engine::domain::model::game::{
    DisplayName, GameId, GameSettings, GameSettingsSave, NewGame,
};
use chronicler_engine::domain::model::message::SwipeAt;
use chronicler_engine::domain::model::memory_entry::MemoryEntry;
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense};
use chronicler_engine::domain::model::state::generation_status::{GenerationFailure, Record};
use chronicler_engine::error::EngineError;
use chronicler_engine::test_support::{
    test_new_game, dummy_message, dummy_swipe, empty_sqlite_storage, seed_game_row, tx_token,
};

fn new_game(name: &str) -> NewGame {
    test_new_game("Seam World", "seam_world", "seam_persona", name)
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

fn gate_card_change() -> CardChange {
    CardChange {
        target: CardTarget::Character("mara".to_string()),
        field: CardChangeField::Scenario,
        replaces: "waits".to_string(),
        text: "keeps watch".to_string(),
        origin: CardChangeOrigin::Writer,
        source_message: Some(1),
    }
}

/// Every kind of write, each once. `write_case` has no wildcard arm, so a new `TxWrite`
/// does not compile until it has a case there, and the slots keep this list whole.
const ALL_WRITES: [TxWrite; 21] = [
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
    TxWrite::InsertCardChanges,
    TxWrite::CopyCardChanges,
];

fn slot(write: TxWrite) -> usize {
    match write {
        TxWrite::InsertGame => 0,
        TxWrite::DeleteGame => 1,
        TxWrite::InsertMessage => 2,
        TxWrite::SetActiveSwipe => 3,
        TxWrite::DeleteMessage => 4,
        TxWrite::InsertSwipe => 5,
        TxWrite::SetSwipeText => 6,
        TxWrite::SetSwipeState => 7,
        TxWrite::SetGameFailure => 8,
        TxWrite::SetGameSettings => 9,
        TxWrite::PutDock => 10,
        TxWrite::PutOptionsFailure => 11,
        TxWrite::InsertMemoryEntries => 12,
        TxWrite::GiveLlmMessagesTo => 13,
        TxWrite::CopyMemoryEntries => 14,
        TxWrite::AddRewriteRequest => 15,
        TxWrite::AddDraft => 16,
        TxWrite::ShowDraft => 17,
        TxWrite::MarkDraftUsed => 18,
        TxWrite::InsertCardChanges => 19,
        TxWrite::CopyCardChanges => 20,
    }
}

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
            let target = SwipeAt { message, swipe: 1 };
            tx.insert_swipe(target, &dummy_swipe("copied"))?;
            tx.copy_memory_entries(at, target, message)
        }),
        TxWrite::AddRewriteRequest => {
            unit(&|tx| tx.add_rewrite_request(message, "Shorter").map(|_| ()))
        }
        TxWrite::AddDraft => unit(&|tx| tx.add_draft(message, "Draft two.").map(|_| ())),
        TxWrite::ShowDraft => unit(&|tx| tx.show_draft(draft)),
        TxWrite::MarkDraftUsed => unit(&|tx| tx.mark_draft_used(draft)),
        TxWrite::InsertCardChanges => unit(&|tx| tx.insert_card_changes(at, &[gate_card_change()])),
        TxWrite::CopyCardChanges => unit(&|tx| {
            let target = SwipeAt { message, swipe: 1 };
            tx.insert_swipe(target, &dummy_swipe("copied"))?;
            tx.copy_card_changes(at, target, message)
        }),
    }
}

fn revision_of(storage: &Storage) -> u64 {
    storage.changes().snapshot().revision
}

fn storage_with_one_message() -> (Storage, GameId, u64, u64) {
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
    (storage, game, message, draft)
}

#[test]
fn each_kind_of_write_raises_the_revision_once_at_its_commit() {
    let slots: Vec<usize> = ALL_WRITES.iter().map(|&write| slot(write)).collect();
    assert_eq!(
        slots,
        (0..ALL_WRITES.len()).collect::<Vec<_>>(),
        "ALL_WRITES lists every write once, in the order of its slot"
    );

    for write in ALL_WRITES {
        let (storage, game, message, draft) = storage_with_one_message();
        let before = revision_of(&storage);

        commit_alone(&storage, game, message, draft, write);

        assert_eq!(
            revision_of(&storage),
            before + 1,
            "the commit of {write:?} raises the revision once"
        );
    }
}

#[test]
fn a_unit_that_writes_nothing_or_rolls_back_leaves_the_revision() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let game = seed_game_row(&storage, &new_game("Alone"));
    let before = revision_of(&storage);

    storage
        .transaction(game, tx_token(), |_| Ok(()))
        .expect("the empty unit commits");
    assert_eq!(revision_of(&storage), before, "a unit with no write");

    failures.set_write(
        TxWrite::PutDock,
        TestOverride::internal("the dock write fails"),
    );
    storage
        .transaction(game, tx_token(), |tx| {
            tx.insert_message(&dummy_message("rolled back"))?;
            tx.put_dock(&DockRecord::default())
        })
        .expect_err("the unit fails at its later write");
    assert_eq!(revision_of(&storage), before, "a rolled-back unit");
}

#[test]
fn a_write_of_the_failure_line_or_settings_on_a_removed_game_fails_and_leaves_the_revision() {
    let storage = empty_sqlite_storage();
    let game = seed_game_row(&storage, &new_game("Removed"));
    storage
        .transaction(game, tx_token(), |tx| tx.delete_game())
        .expect("the delete unit commits");
    let before = revision_of(&storage);

    let failure = GenerationFailure::missing(Record::Story);
    let failure_err = storage
        .transaction(game, tx_token(), |tx| tx.set_game_failure(Some(&failure)))
        .expect_err("setting the failure line on a removed Game must fail");
    assert!(
        matches!(failure_err, EngineError::GameNotFound(id) if id == game.0),
        "expected GameNotFound({}), got {failure_err:?}",
        game.0
    );
    assert_eq!(
        revision_of(&storage),
        before,
        "a failed failure-line write on a removed Game leaves the revision"
    );

    let settings_err = storage
        .transaction(game, tx_token(), |tx| {
            tx.set_game_settings(&GameSettingsSave {
                display_name: DisplayName::parse("Ghost").expect("a Display name"),
                settings: new_game("Ghost").settings,
            })
        })
        .expect_err("updating settings on a removed Game must fail");
    assert!(
        matches!(settings_err, EngineError::GameNotFound(id) if id == game.0),
        "expected GameNotFound({}), got {settings_err:?}",
        game.0
    );
    assert_eq!(
        revision_of(&storage),
        before,
        "a failed settings write on a removed Game leaves the revision"
    );
}
