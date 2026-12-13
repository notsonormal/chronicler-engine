use crate::adapters::driven::storage::changes::ChangeCounters;
use crate::domain::model::change::{GameKind, GameVersions};
use crate::domain::model::game::GameId;

fn numbers_of(counters: &ChangeCounters, game: GameId) -> GameVersions {
    counters
        .versions(Some(game))
        .game
        .expect("a snapshot of an active Game holds its numbers")
        .numbers
}

#[test]
fn a_forgotten_game_reads_as_zeros_and_another_game_keeps_its_numbers() {
    let counters = ChangeCounters::new();
    let deleted = GameId(1);
    let kept = GameId(2);
    counters.raise_game(deleted, &GameKind::ALL);
    counters.raise_game(kept, &[GameKind::Story, GameKind::Story]);

    counters.forget_game(deleted);

    assert_eq!(numbers_of(&counters, deleted), GameVersions::default());
    assert_eq!(
        numbers_of(&counters, kept),
        GameVersions {
            story: 2,
            options: 0,
            busy_state: 0,
            rewrite: 0
        },
        "forgetting one Game leaves the numbers of the others"
    );
}
