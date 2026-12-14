use std::sync::Arc;

use axum::http::StatusCode;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::state::swipe_state::SwipeState;
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, ScriptedModel, TestAppBuilder,
    TestCharacter, TestDataBuilder, TestMap,
};
use serde_json::{json, Value};

use crate::answer_words::error_lines_of;
use crate::support::http_fixtures::{corrupt_start_state, room_header_of, story_of};
use crate::support::http_requests::{
    fetch_answer, fetch_part, post_action, post_empty, post_form, response_body, wait_settled,
};

fn two_rooms_with_trigger() -> chronicler_engine::test_support::TestData {
    TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![TestCharacter::with_room_scoped_trigger(
            "gabriella",
            "Gabriella",
            ComparisonOperator::Eq,
            0,
            "room2",
        )])
        .build()
}

fn current_state_of(storage: &Storage, game: GameId) -> SwipeState {
    storage
        .stories()
        .tail(game)
        .expect("story tail reads")
        .expect("story has messages")
        .current_state()
        .cloned()
        .expect("last message has active swipe state")
}

// [docs/specs/room.md] SCENARIO: 49.1
#[tokio::test]
async fn test_selecting_a_world_map_room_updates_state_without_firing_triggers() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around the second room.")
            .event_narration("Gabriella greets you.")
            .after_narration(analysis_report(&["gabriella"], None)),
    );
    let (app, state) = TestAppBuilder::with_data(two_rooms_with_trigger())
        .model(Arc::clone(&model))
        .build_with_state();
    let opening_id = story_of(&state)[0].id;

    let (status, dialog) =
        fetch_answer(&app, &format!("/fragment/message/{opening_id}/room")).await;
    assert_eq!(status, StatusCode::OK, "{dialog}");
    assert!(
        dialog.contains(r#"value="room_1""#)
            && dialog.contains(r#"value="room2""#)
            && dialog.contains("selected")
            && dialog.contains("A plain test room (room_1)."),
        "dialog lists both map Rooms with room_1 selected and its description: {dialog}"
    );

    let changed = post_form(
        &app,
        &format!("/message/{opening_id}/room"),
        "room_id=room2",
    )
    .await;
    assert_eq!(changed.status(), StatusCode::OK);
    assert!(response_body(changed).await.is_empty());
    assert_eq!(
        story_of(&state).len(),
        1,
        "manual Room change fires no Trigger and adds no event Narration"
    );
    assert_eq!(
        room_header_of(&state, opening_id).as_deref(),
        Some("Room room2")
    );

    let log = fetch_part(&app, "story-log").await;
    assert!(
        log.contains(r#"class="room-btn-label">Room room2</span>"#),
        "Room button shows the new Room name: {log}"
    );

    assert!(post_action(&app, "look around").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let narrator_call = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Narrator)
        .expect("narrator call");
    assert!(
        narrator_call
            .user_prompt()
            .contains("Current Room: Room room2"),
        "narrator prompt receives the chosen Room: {}",
        narrator_call.user_prompt()
    );
}

// [docs/specs/room.md] SCENARIO: 49.2
#[tokio::test]
async fn test_creating_a_new_added_room_stores_name_and_optional_description() {
    let model = Arc::new(ScriptedModel::new().turn("Rain taps the café window."));
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    let opening_id = story_of(&state)[0].id;

    let created = post_form(
        &app,
        &format!("/message/{opening_id}/room"),
        "room_id=__new__&name=Downtown+Caf%C3%A9&description=Warm+espresso+and+rain+on+the+glass.",
    )
    .await;
    assert_eq!(created.status(), StatusCode::OK);

    let log = fetch_part(&app, "story-log").await;
    assert!(
        log.contains(r#"class="location-header">Downtown Café</span>"#)
            && log.contains(r#"class="room-btn-label">Downtown Café</span>"#),
        "story log shows the new added Room: {log}"
    );

    let (status, dialog) =
        fetch_answer(&app, &format!("/fragment/message/{opening_id}/room")).await;
    assert_eq!(status, StatusCode::OK);
    assert!(
        dialog.contains(r#"<optgroup label="Added Rooms">"#)
            && dialog.contains("Downtown Café")
            && dialog.contains("Warm espresso and rain on the glass."),
        "dialog lists the added Room with its description: {dialog}"
    );

    assert!(post_action(&app, "sip coffee").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let narrator_call = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Narrator)
        .expect("narrator call");
    let prompt = narrator_call.user_prompt();
    assert!(
        prompt.contains("Current Room: Downtown Café")
            && prompt.contains("Warm espresso and rain on the glass."),
        "narrator prompt includes custom Room name and description: {prompt}"
    );

    // Blank description renders cleanly without filler description text.
    let blank_model = Arc::new(ScriptedModel::new().turn("Shadows stretch down the alley."));
    let (blank_app, blank_state) = TestAppBuilder::default_test()
        .model(Arc::clone(&blank_model))
        .build_with_state();
    let blank_opening = story_of(&blank_state)[0].id;
    let blank_created = post_form(
        &blank_app,
        &format!("/message/{blank_opening}/room"),
        "room_id=__new__&name=Side+Alley&description=",
    )
    .await;
    assert_eq!(blank_created.status(), StatusCode::OK);

    let (blank_status, blank_dialog) = fetch_answer(
        &blank_app,
        &format!("/fragment/message/{blank_opening}/room"),
    )
    .await;
    assert_eq!(blank_status, StatusCode::OK);
    assert!(
        blank_dialog.contains("No description."),
        "blank description previews cleanly: {blank_dialog}"
    );

    assert!(
        post_action(&blank_app, "look down")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&blank_state, 2000).await);
    let blank_call = blank_model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Narrator)
        .expect("narrator call");
    assert!(
        blank_call
            .user_prompt()
            .contains("<GameState>\nCurrent Room: Side Alley\n</GameState>"),
        "blank description omits filler text in GameState: {}",
        blank_call.user_prompt()
    );
}

// [docs/specs/room.md] SCENARIO: 49.3
#[tokio::test]
async fn test_player_chosen_room_carries_into_retries_and_rewrites_without_double_counting() {
    // Part 1: opening Narration with a custom added Room across Rewrite -> Use -> Rewrite -> Retry.
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Steam curls from a mug in the quiet café.")
            .after_narration(analysis_report(&[], None))
            .narration("Steam curls gently from a mug in the quiet café.")
            .narration("A bell chimes above the café door.")
            .after_narration(analysis_report(&[], None)),
    );
    let (app, state) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .map(TestMap::two_rooms("room_1", "room2"))
            .build(),
    )
    .model(Arc::clone(&model))
    .build_with_state();
    let opening_id = story_of(&state)[0].id;

    let created = post_form(
        &app,
        &format!("/message/{opening_id}/room"),
        "room_id=__new__&name=Downtown+Caf%C3%A9&description=Quiet+booths.",
    )
    .await;
    assert_eq!(created.status(), StatusCode::OK);

    assert!(
        post_form(
            &app,
            "/rewrite",
            &format!("message={opening_id}&request=Set+it+in+the+cafe"),
        )
        .await
        .status()
        .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    let draft_id = state
        .game_view_query
        .rewrite_panel(active_game_of(&state), opening_id)
        .expect("panel reads")
        .expect("panel exists")
        .chat
        .requests[0]
        .drafts[0]
        .id;
    assert!(
        post_form(
            &app,
            "/rewrite/use",
            &format!("message={opening_id}&draft={draft_id}"),
        )
        .await
        .status()
        .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    assert_eq!(
        room_header_of(&state, opening_id).as_deref(),
        Some("Downtown Café"),
        "used Draft stays in Downtown Café"
    );

    // Second Rewrite and then a Retry on the Narrator-written opening Swipe keep Downtown Café.
    assert!(
        post_form(
            &app,
            "/rewrite",
            &format!("message={opening_id}&request=Softer+opening"),
        )
        .await
        .status()
        .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    assert!(
        post_form(&app, "/swipe/new", &format!("message={opening_id}"))
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    assert_eq!(
        room_header_of(&state, opening_id).as_deref(),
        Some("Downtown Café"),
        "retried opening Swipe keeps Downtown Café"
    );

    let calls = model.calls();
    for call in calls.iter().filter(|c| c.role == Role::Narrator) {
        assert!(
            call.user_prompt().contains("Current Room: Downtown Café"),
            "every Draft and Retry narrator call sees Downtown Café: {}",
            call.user_prompt()
        );
    }
    for call in calls.iter().filter(|c| c.role == Role::Quantifier) {
        assert!(
            call.user_prompt().contains("<Name>Downtown Café</Name>"),
            "every Quantifier call sees Downtown Café: {}",
            call.user_prompt()
        );
    }

    // Part 2: later Message with a Character present — manual Room carries into Retry without
    // double-counting times_met.
    let storage = Arc::new(empty_sqlite_storage());
    let later_model = Arc::new(
        ScriptedModel::new()
            .narration("Carla stands beside the desk.")
            .after_narration(analysis_report(&["carla"], None))
            .narration("Carla watches the window from room2.")
            .after_narration(analysis_report(&["carla"], None)),
    );
    let (later_app, later_state) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .map(TestMap::two_rooms("room_1", "room2"))
            .characters(vec![TestCharacter::named("carla", "Carla")])
            .build(),
    )
    .storage(Arc::clone(&storage))
    .model(Arc::clone(&later_model))
    .build_with_state();

    assert!(
        post_action(&later_app, "greet Carla")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&later_state, 2000).await);
    let game = active_game_of(&later_state);
    let second_id = story_of(&later_state).last().expect("second message").id;
    let times_met_before = current_state_of(&storage, game)
        .encounters
        .characters
        .get("carla")
        .map(|entry| entry.times_met)
        .unwrap_or(0);
    assert_eq!(times_met_before, 1);

    assert_eq!(
        post_form(
            &later_app,
            &format!("/message/{second_id}/room"),
            "room_id=room2",
        )
        .await
        .status(),
        StatusCode::OK
    );
    assert!(
        post_form(&later_app, "/swipe/new", &format!("message={second_id}"))
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&later_state, 2000).await);

    let retry_call = later_model
        .calls()
        .into_iter()
        .rfind(|call| call.role == Role::Narrator)
        .expect("retry narrator call");
    assert!(
        retry_call
            .user_prompt()
            .contains("Current Room: Room room2"),
        "Retry on later Message sees chosen Room: {}",
        retry_call.user_prompt()
    );
    let after_retry = current_state_of(&storage, game);
    assert_eq!(after_retry.movement.current_room_id, "room2");
    assert_eq!(
        after_retry
            .encounters
            .characters
            .get("carla")
            .map(|entry| entry.times_met),
        Some(times_met_before),
        "Retry does not double-count Character encounters"
    );
}

// [docs/specs/room.md] SCENARIO: 49.4
#[tokio::test]
async fn test_switching_swipes_or_deleting_last_message_restores_earlier_room() {
    let storage = Arc::new(empty_sqlite_storage());
    let model = Arc::new(
        ScriptedModel::new()
            .turn("First narration.")
            .turn("Second swipe."),
    );
    let (app, state) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .map(TestMap::two_rooms("room_1", "room2"))
            .build(),
    )
    .storage(Arc::clone(&storage))
    .model(model)
    .build_with_state();

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let narration_id = story_of(&state).last().expect("narration").id;

    assert!(
        post_form(&app, "/swipe/new", &format!("message={narration_id}"))
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    assert_eq!(
        post_form(
            &app,
            &format!("/message/{narration_id}/room"),
            "room_id=room2",
        )
        .await
        .status(),
        StatusCode::OK
    );
    let game = active_game_of(&state);
    assert_eq!(
        current_state_of(&storage, game).movement.current_room_id,
        "room2"
    );

    assert_eq!(
        post_empty(&app, &format!("/message/{narration_id}/swipe/0"))
            .await
            .status(),
        StatusCode::OK
    );
    assert_eq!(
        current_state_of(&storage, game).movement.current_room_id,
        "room_1",
        "switching back to Swipe 0 restores room_1"
    );

    assert_eq!(
        post_form(
            &app,
            &format!("/message/{narration_id}/room"),
            "room_id=room2",
        )
        .await
        .status(),
        StatusCode::OK
    );
    assert_eq!(
        current_state_of(&storage, game).movement.current_room_id,
        "room2"
    );

    assert_eq!(
        post_form(&app, "/history/delete", &format!("message={narration_id}"))
            .await
            .status(),
        StatusCode::OK
    );
    assert_eq!(
        current_state_of(&storage, game).movement.current_room_id,
        "room_1",
        "deleting the last Message restores the previous Message's Room"
    );
}

// [docs/specs/room.md] SCENARIO: 49.5
#[tokio::test]
async fn test_invalid_room_choices_and_stale_message_ids_are_refused() {
    let model = Arc::new(ScriptedModel::new().turn("You step forward."));
    let (app, state) = TestAppBuilder::default_test()
        .model(model)
        .build_with_state();
    let opening_id = story_of(&state)[0].id;
    assert!(
        post_action(&app, "step forward")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    let last_id = story_of(&state).last().expect("last message").id;
    assert_ne!(opening_id, last_id);

    let unknown = post_form(
        &app,
        &format!("/message/{last_id}/room"),
        "room_id=no_such_room",
    )
    .await;
    assert_eq!(unknown.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("unknown room", &response_body(unknown).await),
        ["The Room was not changed: Room not found."]
    );

    let blank_name = post_form(
        &app,
        &format!("/message/{last_id}/room"),
        "room_id=__new__&name=+++&description=desc",
    )
    .await;
    assert_eq!(blank_name.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("blank room name", &response_body(blank_name).await),
        ["The Room was not changed: Room name cannot be empty."]
    );

    let stale_post = post_form(
        &app,
        &format!("/message/{opening_id}/room"),
        "room_id=room_1",
    )
    .await;
    assert_eq!(stale_post.status(), StatusCode::CONFLICT);
    assert_eq!(
        error_lines_of("stale POST room", &response_body(stale_post).await)[0],
        "The last Message changed, so the Room was not changed."
    );

    let (stale_get_status, stale_get_body) =
        fetch_answer(&app, &format!("/fragment/message/{opening_id}/room")).await;
    assert_eq!(stale_get_status, StatusCode::CONFLICT);
    assert_eq!(
        error_lines_of("stale GET room", &stale_get_body)[0],
        "The last Message changed, so the form was not opened."
    );
}

fn latest_state_json(storage: &Storage, game: GameId) -> Value {
    serde_json::to_value(current_state_of(storage, game)).expect("SwipeState serializes")
}

fn added_rooms_map(state: &Value) -> &serde_json::Map<String, Value> {
    state["movement"]["dynamic_rooms"]
        .as_object()
        .expect("dynamic_rooms is a map")
}

fn sorted_added_room_names(state: &Value) -> Vec<String> {
    let mut names: Vec<String> = added_rooms_map(state)
        .values()
        .map(|room| room["name"].as_str().expect("Room name").to_string())
        .collect();
    names.sort();
    names
}

fn seeded_legacy_room(id: &str, name: &str) -> Value {
    json!({"id": id, "name": name, "description": "A seeded place.", "exits": {}, "items": []})
}

fn seed_legacy_rooms(start: &mut SwipeState, rooms: &[(&str, &str)], stand_in: Option<&str>) {
    let mut stored = serde_json::to_value(&*start).expect("SwipeState serializes");
    for (id, name) in rooms {
        stored["movement"]["dynamic_rooms"][*id] = seeded_legacy_room(id, name);
    }
    if let Some(id) = stand_in {
        stored["movement"]["current_room_id"] = json!(id);
    }
    *start = serde_json::from_value(stored).expect("legacy SwipeState deserializes");
}

// [docs/specs/room.md] SCENARIO: 49.6
#[tokio::test]
async fn test_added_rooms_get_unique_ids_and_legacy_ids_still_read() {
    let places = ["Far Hill", "Old Well", "Dark Wood", "Stone Bridge"];
    let walking_model = places.iter().fold(ScriptedModel::new(), |model, place| {
        model
            .narration(format!("You walk to {place}."))
            .after_narration(analysis_report(&[], Some(place)))
    });
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .model(Arc::new(walking_model))
        .build_with_state();
    for step in 0..places.len() {
        assert!(
            post_action(&app, &format!("walk {step}"))
                .await
                .status()
                .is_success()
        );
        assert!(wait_settled(&state, 3000).await);
    }
    let swipe = latest_state_json(&storage, active_game_of(&state));
    let mut expected: Vec<String> = places.iter().map(|p| (*p).to_string()).collect();
    expected.sort();
    assert_eq!(sorted_added_room_names(&swipe), expected);
    for (key, room) in added_rooms_map(&swipe) {
        assert_eq!(Some(key.as_str()), room["id"].as_str());
    }

    // Legacy id + collision-prone seeded ids survive a new added Room and remain walkable.
    let legacy_id = "dynamic_1700000000";
    let seeded_ids = [
        legacy_id,
        "dynamic_7",
        "dynamic_8",
        "dynamic_9",
        "dynamic_far_hill",
        "far_hill",
    ];
    let storage2 = Arc::new(empty_sqlite_storage());
    let (app2, state2) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage2))
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk to the far hill.")
                .after_narration(analysis_report(&[], Some("Far Hill")))
                .narration("You return to the glade.")
                .after_narration(analysis_report(&[], Some(legacy_id))),
        ))
        .build_with_state();
    let game2 = active_game_of(&state2);
    let seed_pairs: Vec<(&str, &str)> = seeded_ids
        .iter()
        .enumerate()
        .map(|(i, id)| (*id, if i == 0 { "Misty Glade" } else { "Seed Room" }))
        .collect();
    corrupt_start_state(&storage2, game2, |start| {
        seed_legacy_rooms(start, &seed_pairs, Some(legacy_id));
    });

    assert!(post_action(&app2, "go out").await.status().is_success());
    assert!(wait_settled(&state2, 3000).await);
    let after_first = latest_state_json(&storage2, game2);
    assert_eq!(added_rooms_map(&after_first).len(), seeded_ids.len() + 1);
    assert_eq!(
        added_rooms_map(&after_first)
            .get(legacy_id)
            .and_then(|r| r["name"].as_str()),
        Some("Misty Glade")
    );

    assert!(post_action(&app2, "go back").await.status().is_success());
    assert!(wait_settled(&state2, 3000).await);
    let after_second = latest_state_json(&storage2, game2);
    assert_eq!(
        after_second["movement"]["current_room_id"].as_str(),
        Some(legacy_id)
    );
}
