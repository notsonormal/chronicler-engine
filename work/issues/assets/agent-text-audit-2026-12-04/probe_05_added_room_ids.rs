//! Added Rooms: each walk to an unknown place keeps its own Room, and stored ids still read.

use std::sync::Arc;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::state::swipe_state::SwipeState;
use serde_json::{json, Value};
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, ScriptedModel, TestAppBuilder,
};

use crate::support::http_fixtures::corrupt_start_state;
use crate::support::http_requests::{post_action, wait_settled};

/// The probes read and seed the stored form, which old saves pin, so a change of the
/// Rust types does not break them.
fn latest_state(storage: &Storage, game: GameId) -> Value {
    serde_json::to_value(latest_swipe(storage, game)).expect("the Swipe state serializes")
}

fn latest_swipe(storage: &Storage, game: GameId) -> SwipeState {
    storage
        .stories()
        .tail(game)
        .expect("the story reads back")
        .expect("a Game holds its story")
        .current_state()
        .cloned()
        .expect("the last Message holds a state")
}

fn added_rooms(state: &Value) -> &serde_json::Map<String, Value> {
    state["movement"]["dynamic_rooms"]
        .as_object()
        .expect("the added Rooms are stored as a map")
}

fn sorted_room_names(state: &Value) -> Vec<String> {
    let mut names: Vec<String> = added_rooms(state)
        .values()
        .map(|room| room["name"].as_str().expect("a Room has a name").to_string())
        .collect();
    names.sort();
    names
}

fn current_room_id(state: &Value) -> String {
    state["movement"]["current_room_id"]
        .as_str()
        .expect("the current room id is a string")
        .to_string()
}

fn current_added_room_name(state: &Value) -> String {
    added_rooms(state)
        .get(&current_room_id(state))
        .expect("the player stands in an added Room")["name"]
        .as_str()
        .expect("a Room has a name")
        .to_string()
}

/// A Room as an old save stores it.
fn seeded_room(id: &str, name: &str) -> Value {
    json!({"id": id, "name": name, "description": "A seeded place.", "exits": {}, "items": []})
}

fn seed(start: &mut SwipeState, rooms: &[(&str, &str)], stand_in: Option<&str>) {
    let mut stored = serde_json::to_value(&*start).expect("the Swipe state serializes");
    for (id, name) in rooms {
        stored["movement"]["dynamic_rooms"][*id] = seeded_room(id, name);
    }
    if let Some(id) = stand_in {
        stored["movement"]["current_room_id"] = json!(id);
    }
    *start = serde_json::from_value(stored).expect("an old stored Swipe state still reads");
}

fn walking_model(places: &[&str]) -> ScriptedModel {
    places.iter().fold(ScriptedModel::new(), |model, place| {
        model
            .narration(&format!("You walk to {place}."))
            .after_narration(analysis_report(&[], Some(place)))
    })
}

async fn walk_all(app: &axum::Router, state: &chronicler_engine::adapters::driving::http::AppState, count: usize) {
    for step in 0..count {
        assert!(
            post_action(app, &format!("walk on {step}")).await.status().is_success(),
            "walk {step} should be accepted"
        );
        assert!(wait_settled(state, 3000).await, "walk {step} should complete");
    }
}

#[tokio::test]
async fn test_quick_walks_to_unknown_places_keep_every_room() {
    let places = ["Far Hill", "Old Well", "Dark Wood", "Stone Bridge"];
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(walking_model(&places)))
        .build_with_state();

    walk_all(&app, &state, places.len()).await;

    let swipe = latest_state(&storage, active_game_of(&state));
    let mut expected: Vec<String> = places.iter().map(|p| p.to_string()).collect();
    expected.sort();
    assert_eq!(sorted_room_names(&swipe), expected, "every walk keeps its own added Room");
    for (key, room) in added_rooms(&swipe) {
        assert_eq!(Some(key.as_str()), room["id"].as_str(), "each Room is stored under its own id");
    }
    assert_eq!(current_added_room_name(&swipe), "Stone Bridge", "the player stands in the last place");
}

#[tokio::test]
async fn test_a_stored_old_id_still_reads_and_survives_a_new_room() {
    let old_id = "dynamic_1700000000";
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk to the far hill.")
                .after_narration(analysis_report(&[], Some("Far Hill")))
                .narration("You walk back to the glade.")
                .after_narration(analysis_report(&[], Some(old_id))),
        ))
        .build_with_state();
    let game = active_game_of(&state);
    corrupt_start_state(&storage, game, |start| {
        seed(start, &[(old_id, "Misty Glade")], Some(old_id));
    });

    walk_all(&app, &state, 1).await;
    let after_first = latest_state(&storage, game);
    assert_eq!(
        sorted_room_names(&after_first),
        vec!["Far Hill".to_string(), "Misty Glade".to_string()],
        "the new Room does not replace the stored one"
    );

    walk_all(&app, &state, 1).await;
    let after_second = latest_state(&storage, game);
    assert_eq!(
        current_room_id(&after_second), old_id,
        "a walk to the stored old id finds its Room"
    );
}

#[tokio::test]
async fn test_a_new_id_never_overwrites_an_existing_room() {
    // Eight Rooms: a next id from the count (7, 8 or 9) or from a slug of the name
    // lands on one of them.
    let seeded_ids = [
        "dynamic_7",
        "dynamic_8",
        "dynamic_9",
        "dynamic_far_hill",
        "dynamic_Far Hill",
        "dynamic_far-hill",
        "far_hill",
        "far-hill",
    ];
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(walking_model(&["Far Hill"])))
        .build_with_state();
    let game = active_game_of(&state);
    let names: Vec<String> = (0..seeded_ids.len()).map(|index| format!("Seed {index}")).collect();
    let rooms: Vec<(&str, &str)> = seeded_ids
        .iter()
        .zip(&names)
        .map(|(id, name)| (*id, name.as_str()))
        .collect();
    corrupt_start_state(&storage, game, |start| seed(start, &rooms, None));

    walk_all(&app, &state, 1).await;

    let swipe = latest_state(&storage, game);
    assert_eq!(
        added_rooms(&swipe).len(),
        seeded_ids.len() + 1,
        "the new Room is added beside every seeded Room"
    );
    for (index, id) in seeded_ids.iter().enumerate() {
        assert_eq!(
            added_rooms(&swipe).get(*id).and_then(|room| room["name"].as_str()),
            Some(names[index].as_str()),
            "the seeded Room {id} is kept unchanged"
        );
    }
    assert_eq!(current_added_room_name(&swipe), "Far Hill");
}
