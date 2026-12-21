use std::sync::Arc;

use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::map::Room;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, analysis_report_of_new_place, empty_sqlite_storage,
    prompt_block, ScriptedModel, TestAppBuilder, TestCharacter, TestDataBuilder, TestMap,
    TestTrigger,
};

use crate::support::http_fixtures::{corrupt_start_state, room_header_of, story_of};
use crate::support::http_requests::{post_action, wait_settled};

// [docs/specs/actions.md] SCENARIO: 12
#[tokio::test]
async fn test_moving_narration_shows_the_room_it_arrives_in_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk north into the next room.")
                .after_narration(analysis_report(&[], Some("room2")))
                .narration("You look around the new room.")
                .after_narration(analysis_report(&[], None)),
        ))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action that moves the player should complete"
    );

    let messages = story_of(&state);
    let narration = messages
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the Action appends a Narration");
    assert_eq!(
        room_header_of(&state, narration.id).as_deref(),
        Some("Room room2"),
        "the Narration that moved the player shows the room it arrived in"
    );
    let input = messages
        .iter()
        .find(|m| m.message_type == MessageType::Input)
        .expect("the Action appends a player input");
    assert_eq!(
        room_header_of(&state, input.id),
        None,
        "the player input that leaves a room shows no room"
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the later, stationary Action should complete"
    );

    let messages = story_of(&state);
    let later: Vec<_> = messages.iter().skip(3).collect();
    assert_eq!(
        later.len(),
        2,
        "the second Action adds a player input and a Narration"
    );
    let later_headers: Vec<_> = later.iter().map(|m| room_header_of(&state, m.id)).collect();
    assert!(
        later_headers.iter().all(Option::is_none),
        "the room name must not repeat on the Action after the movement: {later_headers:?}"
    );
}

fn last_narration_id(state: &AppState) -> u64 {
    story_of(state)
        .iter()
        .rfind(|m| m.message_type == MessageType::Narration)
        .expect("the Action appends a Narration")
        .id
}

fn current_room_id(state: &AppState) -> String {
    state
        .game_view_query
        .get_debug_state(active_game_of(state))
        .expect("get_debug_state should succeed")
        .current_room_id
}

// [docs/specs/actions.md] SCENARIO: 13
#[tokio::test]
async fn test_narration_that_names_the_current_room_shows_no_room_http() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You look around.")
                .after_narration(analysis_report(&[], Some("room_1"))),
        ))
        .build_with_state();

    assert!(post_action(&app, "look around").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(current_room_id(&state), "room_1", "the player did not move");
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)),
        None,
        "naming the room the player is in changes no room name"
    );
}

// [docs/specs/actions.md] SCENARIO: 16
#[tokio::test]
async fn test_a_destination_that_spells_an_added_room_moves_the_player_into_it_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk back.")
                .after_narration(analysis_report(&[], Some("the misty glade!"))),
        ))
        .build_with_state();
    let seeded_room = Room::added(
        "added_misty_glade".to_string(),
        "Misty Glade",
        "A glade the player visited before.",
        None,
    );
    corrupt_start_state(&storage, active_game_of(&state), |start| {
        start
            .movement
            .added_rooms
            .insert(seeded_room.id.clone(), seeded_room.clone());
    });

    assert!(post_action(&app, "walk back").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(
        current_room_id(&state),
        seeded_room.id,
        "the player returned to the added room"
    );
    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(&state))
        .expect("get_debug_state should succeed");
    assert_eq!(debug.added_rooms, vec![seeded_room.id.clone()]);
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)).as_deref(),
        Some("Misty Glade"),
        "the Narration that returned the player shows the room it arrived in"
    );
}

// [docs/specs/actions.md] SCENARIO: 15
#[tokio::test]
async fn test_a_destination_that_no_room_has_adds_a_room_with_its_own_description_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You step into the chandlery.")
                .after_narration(analysis_report_of_new_place(
                    "Salt Lane Chandlery",
                    "A cramped shop that smells of tar and rope.",
                )),
        ))
        .build_with_state();

    assert!(
        post_action(&app, "go to the chandlery")
            .await
            .status()
            .is_success()
    );
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(current_room_id(&state), "added_salt_lane_chandlery");
    let tail = storage
        .stories()
        .tail(active_game_of(&state))
        .expect("the story reads back")
        .expect("a Game holds its story");
    let added = &tail
        .current_state()
        .expect("the story holds a current state")
        .movement
        .added_rooms["added_salt_lane_chandlery"];
    assert_eq!(added.name, "Salt Lane Chandlery");
    assert_eq!(
        added.description,
        "A cramped shop that smells of tar and rope."
    );
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)).as_deref(),
        Some("Salt Lane Chandlery"),
        "the Narration that moved the player shows the new room"
    );
}

// [docs/specs/actions.md] SCENARIO: 17
#[tokio::test]
async fn test_the_next_narration_request_shows_the_added_room_the_player_stands_in_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You step into the chandlery.")
            .after_narration(analysis_report_of_new_place(
                "Salt Lane Chandlery",
                "A cramped shop that smells of tar and rope.",
            ))
            .turn("You look around the shop."),
    );
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model) as Arc<_>)
        .build_with_state();

    for command in ["go to the chandlery", "look around"] {
        assert!(post_action(&app, command).await.status().is_success());
        assert!(
            wait_settled(&state, 2000).await,
            "the Action should complete"
        );
    }

    let narrator_calls: Vec<_> = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Narrator)
        .collect();
    assert_eq!(narrator_calls.len(), 2);
    let second = narrator_calls[1].user_prompt();
    let game_state = prompt_block(&second, "<GameState>", "</GameState>");
    assert!(
        game_state.contains("Current Room: Salt Lane Chandlery"),
        "{game_state}"
    );
    assert!(
        game_state.contains("A cramped shop that smells of tar and rope."),
        "{game_state}"
    );
}

// [docs/specs/actions.md] SCENARIO: 14
#[tokio::test]
async fn test_a_move_between_two_map_rooms_with_the_same_name_shows_no_room_http() {
    let mut map = TestMap::two_rooms("room_1", "room2");
    let shared_name = map.overworld.regions[0].rooms[0].name.clone();
    map.overworld.regions[0].rooms[1].name = shared_name;
    let data = TestDataBuilder::default_test().map(map).build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk north.")
                .after_narration(analysis_report(&[], Some("room2"))),
        ))
        .build_with_state();

    assert!(post_action(&app, "walk north").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(current_room_id(&state), "room2", "the player moved");
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)),
        None,
        "the two rooms share a name, so the move shows no room"
    );
}

// [docs/specs/actions.md] SCENARIO: 44
#[tokio::test]
async fn test_an_event_narration_that_moves_the_player_records_the_move_on_itself_http() {
    let shopkeeper = TestCharacter::named("shopkeeper", "Shopkeeper Sarah");
    let trigger =
        TestTrigger::times_met("shopkeeper", "Shopkeeper Sarah", ComparisonOperator::Eq, 0);
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![shopkeeper])
        .trigger(trigger)
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You wait by the door.")
                .after_narration(analysis_report(&[], None))
                .event_narration("Sarah leads you through to the back room.")
                .after_narration(analysis_report(&["shopkeeper"], Some("room2")))
                .narration("You look around.")
                .after_narration(analysis_report(&["shopkeeper"], None)),
        ))
        .build_with_state();

    assert!(post_action(&app, "wait").await.status().is_success());
    assert!(
        wait_settled(&state, 2000).await,
        "the Action should complete"
    );

    assert_eq!(current_room_id(&state), "room2");
    let messages = story_of(&state);
    let all_narrations: Vec<_> = messages
        .iter()
        .filter(|m| m.message_type == MessageType::Narration)
        .collect();
    let narrations = &all_narrations[all_narrations.len() - 2..];
    assert!(narrations[0].event_header().is_none());
    assert!(narrations[1].event_header().is_some());
    assert_eq!(room_header_of(&state, narrations[0].id), None);
    assert_eq!(
        room_header_of(&state, narrations[1].id).as_deref(),
        Some("Room room2"),
        "the event Narration shows the room it moved the player to"
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert_eq!(
        room_header_of(&state, last_narration_id(&state)),
        None,
        "the next Narration starts in the room the event Narration reached"
    );
}

// [docs/specs/actions.md] SCENARIO: 45
#[tokio::test]
async fn test_an_added_room_takes_the_region_the_quantifier_names_http() {
    fn answer(destination: &str, region: &str) -> String {
        format!(
            r#"{{"characters_present": [], "movement": {{"type": "entering", "destination": "{destination}", "new_room_description": "A place."{region}}}}}"#
        )
    }

    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_regions())
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You ride out to the guard shack.")
                .after_narration(answer("Guard Shack", r#", "new_room_region": "valley""#))
                .narration("You reach the quay.")
                .after_narration(answer("Harbour Quay", r#", "new_room_region": null"#))
                .narration("You walk on to the market.")
                .after_narration(answer("Fish Market", "")),
        ))
        .build_with_state();

    for command in ["ride to the shack", "go to the quay", "walk to the market"] {
        assert!(post_action(&app, command).await.status().is_success());
        assert!(wait_settled(&state, 2000).await);
    }

    let tail = storage
        .stories()
        .tail(active_game_of(&state))
        .expect("the story reads back")
        .expect("a Game holds its story");
    let added = &tail
        .current_state()
        .expect("the story holds a current state")
        .movement
        .added_rooms;
    assert_eq!(
        added["added_guard_shack"].region_id.as_deref(),
        Some("valley"),
        "the Quantifier named the Region, which the Persona did not leave"
    );
    assert_eq!(
        added["added_harbour_quay"].region_id, None,
        "null puts the place outside every Region"
    );
    assert_eq!(
        added["added_fish_market"].region_id, None,
        "an answer that names none joins the Region of the Room the Persona left, which has none"
    );
}
