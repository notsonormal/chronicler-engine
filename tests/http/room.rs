use std::sync::Arc;

use axum::http::StatusCode;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::state::swipe_state::SwipeState;
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, ScriptedModel, TestAppBuilder,
    TestCharacter, TestDataBuilder, TestMap,
};
use serde_json::{json, Value};

use crate::answer_words::error_lines_of;
use crate::support::http_fixtures::{corrupt_start_state, room_header_of, seed_offered_set, story_of};
use crate::support::http_requests::{
    fetch_answer, fetch_part, post_action, post_empty, post_form, response_body, wait_settled,
};

fn two_rooms_with_trigger() -> chronicler_engine::test_support::TestData {
    TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![
            TestCharacter::named("carla", "Carla"),
            TestCharacter::with_room_scoped_trigger(
                "gabriella",
                "Gabriella",
                ComparisonOperator::Eq,
                0,
                "room2",
            ),
        ])
        .build()
}

async fn debug_state(app: &axum::Router) -> Value {
    let (status, body) = fetch_answer(app, "/debug/state").await;
    assert_eq!(status, StatusCode::OK, "GET /debug/state: {body}");
    serde_json::from_str(&body).expect("debug state JSON parses")
}

async fn set_room_ok(app: &axum::Router, message_id: u64, body: &str) {
    let response = post_form(app, &format!("/message/{message_id}/room"), body).await;
    assert_eq!(
        response.status(),
        StatusCode::OK,
        "POST /message/{message_id}/room ({body})"
    );
    assert!(response_body(response).await.is_empty());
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

// [docs/specs/room.md] SCENARIO: 49.1
#[tokio::test]
async fn test_selecting_a_world_map_room_updates_state_without_firing_triggers() {
    let storage = Arc::new(empty_sqlite_storage());
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around the second room.")
            .event_narration("Gabriella greets you.")
            .after_narration(analysis_report(&["gabriella"], None)),
    );
    let (app, state) = TestAppBuilder::with_data(two_rooms_with_trigger())
        .storage(Arc::clone(&storage))
        .model(Arc::clone(&model))
        .build_with_state();
    let game = active_game_of(&state);
    let opening_id = story_of(&state)[0].id;
    corrupt_start_state(&storage, game, |start| {
        start
            .scene
            .characters_present
            .push(TestCharacter::named("carla", "Carla"));
    });
    seed_offered_set(&state, &["Inspect the gate", "Call Carla"]);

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

    set_room_ok(&app, opening_id, "room_id=room2").await;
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

    let state_json = debug_state(&app).await;
    assert_eq!(state_json["current_room_id"].as_str(), Some("room2"));
    assert_eq!(
        state_json["characters_present"],
        json!(["carla"]),
        "Characters present stay unchanged after a manual Room change"
    );
    let dock = fetch_part(&app, "options-dock").await;
    assert!(
        dock.contains("Inspect the gate") && dock.contains("Call Carla"),
        "dock keeps offered Options: {dock}"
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
async fn test_creating_a_new_added_room_with_description_stores_both_and_selects_it() {
    let model = Arc::new(ScriptedModel::new().turn("Rain taps the café window."));
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    let opening_id = story_of(&state)[0].id;

    set_room_ok(
        &app,
        opening_id,
        "room_id=__new__&name=Downtown+Caf%C3%A9&description=Warm+espresso+and+rain+on+the+glass.",
    )
    .await;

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
            && dialog.contains(r#"data-description="Warm espresso and rain on the glass." selected>Downtown Café</option>"#)
            && dialog.contains(r#"id="room-select-description">Warm espresso and rain on the glass.</p>"#),
        "dialog lists the added Room selected with its description: {dialog}"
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
}

// [docs/specs/room.md] SCENARIO: 49.3
#[tokio::test]
async fn test_player_chosen_room_on_opening_carries_into_retries_and_rewrites() {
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

    set_room_ok(
        &app,
        opening_id,
        "room_id=__new__&name=Downtown+Caf%C3%A9&description=Quiet+booths.",
    )
    .await;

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
        Some("Downtown Café")
    );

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
        Some("Downtown Café")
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
}

// [docs/specs/room.md] SCENARIO: 49.4
#[tokio::test]
async fn test_switching_swipes_restores_the_earlier_swipes_room() {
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

    set_room_ok(&app, narration_id, "room_id=room2").await;
    assert_eq!(debug_state(&app).await["current_room_id"], json!("room2"));

    assert_eq!(
        post_empty(&app, &format!("/message/{narration_id}/swipe/0"))
            .await
            .status(),
        StatusCode::OK
    );
    let log = fetch_part(&app, "story-log").await;
    assert!(
        log.contains(r#"class="room-btn-label">Room room_1</span>"#),
        "story log Room button restores Room room_1: {log}"
    );
    assert_eq!(debug_state(&app).await["current_room_id"], json!("room_1"));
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

// [docs/specs/room.md] SCENARIO: 49.6
#[tokio::test]
async fn test_quick_walks_to_unknown_places_keep_every_added_room_under_distinct_ids() {
    let places = ["Far Hill", "Old Well", "Dark Wood", "Stone Bridge"];
    let walking_model = places.iter().fold(ScriptedModel::new(), |model, place| {
        model
            .narration(format!("You walk to {place}."))
            .after_narration(analysis_report(&[], Some(place)))
    });
    let (app, state) = TestAppBuilder::default_test()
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

    let last_id = story_of(&state).last().expect("last message").id;
    let state_json = debug_state(&app).await;
    assert_eq!(state_json["dynamic_room_count"].as_u64(), Some(4));
    let current_id = state_json["current_room_id"]
        .as_str()
        .expect("current_room_id string");
    let dynamic_ids: Vec<&str> = state_json["dynamic_rooms"]
        .as_array()
        .expect("dynamic_rooms array")
        .iter()
        .map(|v| v.as_str().expect("room id"))
        .collect();
    assert_eq!(dynamic_ids.len(), 4);
    assert!(
        dynamic_ids.contains(&current_id),
        "player stands in one of the added Rooms: {current_id} in {dynamic_ids:?}"
    );

    let (status, dialog) = fetch_answer(&app, &format!("/fragment/message/{last_id}/room")).await;
    assert_eq!(status, StatusCode::OK);
    for place in places {
        assert!(
            dialog.contains(&format!(">{place}</option>")),
            "Room dialog lists added Room {place}: {dialog}"
        );
    }
    assert!(
        dialog.contains(&format!(r#"value="{current_id}""#))
            && dialog.contains("selected>Stone Bridge</option>"),
        "player stands in the fourth added Room (Stone Bridge): {dialog}"
    );

    let log = fetch_part(&app, "story-log").await;
    assert!(
        log.contains(r#"class="room-btn-label">Stone Bridge</span>"#),
        "Room button shows Stone Bridge: {log}"
    );
}

// [docs/specs/room.md] SCENARIO: 49.7
#[tokio::test]
async fn test_creating_an_added_room_with_blank_description_omits_filler_text() {
    let model = Arc::new(ScriptedModel::new().turn("Shadows stretch down the alley."));
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();
    let opening_id = story_of(&state)[0].id;

    set_room_ok(
        &app,
        opening_id,
        "room_id=__new__&name=Side+Alley&description=",
    )
    .await;

    let (status, dialog) =
        fetch_answer(&app, &format!("/fragment/message/{opening_id}/room")).await;
    assert_eq!(status, StatusCode::OK);
    assert!(
        dialog.contains("No description."),
        "blank description previews cleanly: {dialog}"
    );

    assert!(post_action(&app, "look down").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let call = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Narrator)
        .expect("narrator call");
    assert!(
        call.user_prompt()
            .contains("<GameState>\nCurrent Room: Side Alley\n</GameState>"),
        "blank description omits filler text in GameState: {}",
        call.user_prompt()
    );
}

// [docs/specs/room.md] SCENARIO: 49.8
#[tokio::test]
async fn test_player_chosen_room_on_later_message_carries_into_retry_without_double_counting() {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Carla stands beside the desk.")
            .after_narration(analysis_report(&["carla"], None))
            .narration("Carla watches the window from room2.")
            .after_narration(analysis_report(&["carla"], None)),
    );
    let (app, state) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .map(TestMap::two_rooms("room_1", "room2"))
            .characters(vec![TestCharacter::named("carla", "Carla")])
            .build(),
    )
    .model(Arc::clone(&model))
    .build_with_state();

    assert!(post_action(&app, "greet Carla").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let second_id = story_of(&state).last().expect("second message").id;
    let times_met_before = debug_state(&app).await["encounters"]["carla"]["times_met"]
        .as_u64()
        .expect("carla times_met");
    assert_eq!(times_met_before, 1);

    set_room_ok(&app, second_id, "room_id=room2").await;
    assert!(
        post_form(&app, "/swipe/new", &format!("message={second_id}"))
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    let retry_call = model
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
    let after_retry = debug_state(&app).await;
    assert_eq!(after_retry["current_room_id"], json!("room2"));
    assert_eq!(
        after_retry["encounters"]["carla"]["times_met"].as_u64(),
        Some(times_met_before),
        "Retry does not double-count Character encounters"
    );
}

// [docs/specs/room.md] SCENARIO: 49.9
#[tokio::test]
async fn test_deleting_the_last_message_restores_the_previous_messages_room() {
    let model = Arc::new(ScriptedModel::new().turn("First narration."));
    let (app, state) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .map(TestMap::two_rooms("room_1", "room2"))
            .build(),
    )
    .model(model)
    .build_with_state();

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let narration_id = story_of(&state).last().expect("narration").id;

    set_room_ok(&app, narration_id, "room_id=room2").await;
    assert_eq!(debug_state(&app).await["current_room_id"], json!("room2"));

    assert_eq!(
        post_form(&app, "/history/delete", &format!("message={narration_id}"))
            .await
            .status(),
        StatusCode::OK
    );
    let log = fetch_part(&app, "story-log").await;
    assert!(
        log.contains(r#"class="room-btn-label">Room room_1</span>"#),
        "story log Room button restores Room room_1: {log}"
    );
    assert_eq!(debug_state(&app).await["current_room_id"], json!("room_1"));
}

// [docs/specs/room.md] SCENARIO: 49.10
#[tokio::test]
async fn test_stored_legacy_added_room_ids_survive_new_rooms_and_remain_walkable() {
    let legacy_id = "dynamic_1700000000";
    let seeded_ids = [
        legacy_id,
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
        .model(Arc::new(
            ScriptedModel::new()
                .narration("You walk to the cairn.")
                .after_narration(analysis_report(&[], Some("Hilltop Cairn")))
                .narration("You return to the glade.")
                .after_narration(analysis_report(&[], Some(legacy_id))),
        ))
        .build_with_state();
    let game = active_game_of(&state);
    let seed_pairs: Vec<(&str, &str)> = seeded_ids
        .iter()
        .enumerate()
        .map(|(i, id)| (*id, if i == 0 { "Misty Glade" } else { "Seed Room" }))
        .collect();
    corrupt_start_state(&storage, game, |start| {
        seed_legacy_rooms(start, &seed_pairs, Some(legacy_id));
    });

    assert!(post_action(&app, "go out").await.status().is_success());
    assert!(wait_settled(&state, 3000).await);
    let after_first = debug_state(&app).await;
    assert_eq!(
        after_first["dynamic_room_count"].as_u64(),
        Some((seeded_ids.len() + 1) as u64)
    );
    let last_id = story_of(&state).last().expect("last message").id;
    let (status, dialog) = fetch_answer(&app, &format!("/fragment/message/{last_id}/room")).await;
    assert_eq!(status, StatusCode::OK);
    assert!(
        dialog.contains(&format!(r#"value="{legacy_id}""#))
            && dialog.contains(">Misty Glade</option>")
            && dialog.contains("selected>Hilltop Cairn</option>"),
        "legacy and new added Rooms coexist in the Room dialog: {dialog}"
    );

    assert!(post_action(&app, "go back").await.status().is_success());
    assert!(wait_settled(&state, 3000).await);
    let after_second = debug_state(&app).await;
    assert_eq!(after_second["current_room_id"].as_str(), Some(legacy_id));
}
