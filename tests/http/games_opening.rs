use std::sync::Arc;

use chronicler_engine::test_support::ScriptedModel;

use crate::support::app_wiring::app_with_data_and_script;
use crate::support::http_fixtures::{create_game_in, story_of, two_scenario_data};
use crate::support::http_requests::fetch_part;

// [docs/specs/games.md] SCENARIO: 20.76
#[tokio::test]
async fn test_a_world_with_several_scenarios_opens_on_one_swipe_for_each_http() {
    let (app, state, _storage) = app_with_data_and_script(
        two_scenario_data(Some("hall")),
        Arc::new(ScriptedModel::new()),
    );

    create_game_in(&app, &state).await;

    let opening = story_of(&state).into_iter().next().expect("the opening");
    assert_eq!(opening.swipe_count(), 2, "one Swipe for each Scenario");
    assert_eq!(
        opening.active_swipe_index, 1,
        "the default Scenario is the Swipe the opening shows"
    );
    assert_eq!(
        opening.text(),
        "Giles leads Test Player into the hall.",
        "the shown text is the opening text of the default Scenario"
    );

    let log = fetch_part(&app, "story-log").await;
    assert!(
        log.contains("2 / 2"),
        "the swipe counter shows the default Scenario's Swipe: {log}"
    );
}

// [docs/specs/games.md] SCENARIO: 20.77
#[tokio::test]
async fn test_a_world_whose_scenarios_name_no_default_opens_on_the_first_scenario_http() {
    let (app, state, _storage) =
        app_with_data_and_script(two_scenario_data(None), Arc::new(ScriptedModel::new()));

    create_game_in(&app, &state).await;

    let opening = story_of(&state).into_iter().next().expect("the opening");
    assert_eq!(opening.swipe_count(), 2);
    assert_eq!(opening.active_swipe_index, 0);
    assert_eq!(opening.text(), "Carla greets Test Player at the gates.");
}
