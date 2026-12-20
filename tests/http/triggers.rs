use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::character::CharacterCard;
use chronicler_engine::domain::model::map::{MapDef, Overworld, Region, Room};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::trigger::{
    ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement,
};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, empty_sqlite_storage, ScriptedModel, TestAppBuilder,
    TestDataBuilder, TestMap, TestPersona,
};

use crate::support::http_fixtures::{create_game_from, story_of_game};
use crate::support::http_requests::{
    assert_answers_nothing, fetch_answer, post_action, post_form, response_body, wait_settled,
};

struct TriggerBody<'a> {
    key: &'a str,
    name: &'a str,
    character_id: &'a str,
    operator: &'a str,
    threshold: &'a str,
    room_id: &'a str,
    repeat: bool,
    narration_prompt: &'a str,
}

fn trigger_form_body(input: TriggerBody<'_>) -> String {
    let mut pairs = vec![
        ("key", input.key.to_string()),
        ("name", input.name.to_string()),
        ("character_id", input.character_id.to_string()),
        ("operator", input.operator.to_string()),
        ("threshold", input.threshold.to_string()),
        ("room_id", input.room_id.to_string()),
        ("narration_prompt", input.narration_prompt.to_string()),
    ];
    if input.repeat {
        pairs.push(("repeat", "true".to_string()));
    }
    serde_urlencoded::to_string(&pairs).expect("encode trigger form")
}

fn world_triggers(state: &AppState, world_key: &str) -> Vec<Trigger> {
    state
        .world_catalogue
        .get_world(world_key)
        .expect("read world")
        .expect("world exists")
        .1
        .triggers
}

async fn fetch_worlds_selection(app: &axum::Router, selection: &str) -> (StatusCode, String) {
    fetch_answer(
        app,
        &format!(
            "/screen?parts=worlds&worlds_selection={}",
            urlencoding::encode(selection)
        ),
    )
    .await
}

fn two_trigger_world_app() -> (axum::Router, AppState) {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let map = MapDef {
        overworld: Overworld {
            id: "manor".to_string(),
            name: "Manor".to_string(),
            regions: vec![Region {
                id: "wing".to_string(),
                name: "East Wing".to_string(),
                rooms: vec![
                    Room::added("foyer", "Foyer", "A marble hall.", None),
                    Room::added("library", "Library", "Tall shelves.", None),
                ],
            }],
        },
    };
    let world = WorldCard {
        key: "manor".to_string(),
        name: "Manor & <Co>".to_string(),
        triggers: vec![
            Trigger {
                key: "first_trigger".to_string(),
                character_id: Some("elena".to_string()),
                requirement: Some(TriggerRequirement {
                    operator: ComparisonOperator::Eq,
                    threshold: 0,
                }),
                narration: Some(TriggerNarration {
                    name: "First Trigger".to_string(),
                    narration_prompt: "Elena greets you at the door.".to_string(),
                }),
                repeat: false,
                room_id: Some("foyer".to_string()),
                region_id: None,
                loads: Default::default(),
                objective: None,
                after: None,
                nudge: None,
                every: None,
            },
            Trigger {
                key: "second_trigger".to_string(),
                character_id: Some("marcus".to_string()),
                requirement: Some(TriggerRequirement {
                    operator: ComparisonOperator::Gte,
                    threshold: 2,
                }),
                narration: Some(TriggerNarration {
                    name: "Second Trigger".to_string(),
                    narration_prompt: "Marcus steps from the shelves.".to_string(),
                }),
                repeat: true,
                room_id: None,
                region_id: None,
                loads: Default::default(),
                objective: None,
                after: None,
                nudge: None,
                every: None,
            },
        ],
        ..Default::default()
    };
    let world_id = storage.seed_world(&world, &map).expect("seed manor");
    for (id, name) in [("elena", "Elena"), ("marcus", "Marcus & <Son>")] {
        let mut sheet = TestPersona::standard().sheet;
        sheet.name = name.to_string();
        storage
            .seed_character(
                world_id,
                &CharacterCard {
                    id: id.to_string(),
                    sheet,
                    inventory: vec![],
                    relationships: vec![],
                },
            )
            .expect("seed character");
    }
    (app, state)
}

// [docs/specs/triggers.md] SCENARIO: 1
#[tokio::test]
async fn test_trigger_forms_render_world_options_and_stored_values_http() {
    let (app, _state) = two_trigger_world_app();

    let (status, new_html) = fetch_answer(&app, "/fragment/worlds/manor/triggers/new").await;
    assert_eq!(status, StatusCode::OK);
    assert!(new_html.contains(r#"hx-post="/worlds/manor/triggers""#));
    assert!(new_html.contains(r#"name="key""#) && new_html.contains("data-autokey"));
    assert!(!new_html.contains(r#"name="key" value="" readonly"#));
    assert!(!new_html.contains("Marcus & <Son>"));
    assert!(
        new_html.contains("Elena")
            && (new_html.contains("Marcus &amp; &lt;Son&gt;")
                || new_html.contains("Marcus &#38; &#60;Son&#62;")),
        "new_html must escape character name: {new_html}"
    );
    assert!(new_html.contains(r#"<optgroup label="East Wing">"#));
    assert!(
        new_html.contains("Any Room") && new_html.contains("Foyer") && new_html.contains("Library")
    );
    assert!(
        new_html.contains(r#"name="repeat""#) && new_html.contains(r#"name="narration_prompt""#)
    );
    assert!(new_html.contains(r#"data-error-slot="trigger-form""#));

    let (status, edit_html) =
        fetch_answer(&app, "/fragment/worlds/manor/triggers/second_trigger/edit").await;
    assert_eq!(status, StatusCode::OK);
    assert!(edit_html.contains(r#"hx-post="/worlds/manor/triggers/second_trigger""#));
    assert!(edit_html.contains(r#"value="second_trigger" readonly"#));
    assert!(edit_html.contains(r#"value="Second Trigger""#));
    assert!(
        edit_html.contains(r#"<option value="marcus" selected>Marcus &amp; &lt;Son&gt;</option>"#)
            || edit_html
                .contains(r#"<option value="marcus" selected>Marcus &#38; &#60;Son&#62;</option>"#),
        "edit_html must select and escape marcus: {edit_html}"
    );
    assert!(edit_html.contains(r#"<option value="Gte" selected>at least</option>"#));
    assert!(edit_html.contains(r#"value="2""#));
    assert!(edit_html.contains("Marcus steps from the shelves."));
    assert!(edit_html.contains(r#"name="repeat" value="true" checked"#));
    assert!(edit_html.contains(r#"data-error-slot="trigger-form""#));

    for missing in [
        "/fragment/worlds/no_such_world/triggers/new",
        "/fragment/worlds/no_such_world/triggers/first_trigger/edit",
        "/fragment/worlds/manor/triggers/no_such_trigger/edit",
    ] {
        let resp = app
            .clone()
            .oneshot(Request::builder().uri(missing).body(Body::empty()).unwrap())
            .await
            .unwrap();
        assert_eq!(resp.status(), StatusCode::NOT_FOUND, "{missing}");
        let body = response_body(resp).await;
        assert!(!body.contains("<form"), "{missing}: {body}");
    }
}

// [docs/specs/triggers.md] SCENARIO: 2
#[tokio::test]
async fn test_create_edit_and_delete_trigger_updates_world_and_preview_http() {
    let (app, state) = two_trigger_world_app();

    let create_body = trigger_form_body(TriggerBody {
        key: "hall_welcome",
        name: "Hall Welcome",
        character_id: "elena",
        operator: "Gte",
        threshold: "1",
        room_id: "foyer",
        repeat: true,
        narration_prompt: "Elena raises a lantern.",
    });
    let created = post_form(&app, "/worlds/manor/triggers", &create_body).await;
    assert_answers_nothing(created).await;

    let (_, triggers_html) = fetch_worlds_selection(&app, "world:manor:triggers").await;
    assert!(triggers_html.contains("Hall Welcome"));

    let (_, detail_html) = fetch_worlds_selection(&app, "world:manor:trigger:hall_welcome").await;
    assert!(
        detail_html.contains("Hall Welcome")
            && detail_html.contains("at least 1 time")
            && detail_html.contains("Foyer")
            && detail_html.contains("every time")
            && detail_html.contains("Elena raises a lantern.")
            && detail_html.contains("<code>hall_welcome</code>"),
        "detail preview must show created Trigger: {detail_html}"
    );

    let edit_body = trigger_form_body(TriggerBody {
        key: "attempted_rename_key",
        name: "Hall Warning",
        character_id: "marcus",
        operator: "Eq",
        threshold: "3",
        room_id: "",
        repeat: false,
        narration_prompt: "Marcus bars the door.",
    });
    let updated = post_form(&app, "/worlds/manor/triggers/hall_welcome", &edit_body).await;
    assert_answers_nothing(updated).await;

    let list = world_triggers(&state, "manor");
    assert_eq!(list.len(), 3);
    assert_eq!(
        list[2].key, "hall_welcome",
        "key stays fixed and position stays"
    );
    assert_eq!(list[2].display_name(), "Hall Warning");
    assert_eq!(list[2].character_id.as_deref(), Some("marcus"));
    assert_eq!(
        list[2].requirement.as_ref().unwrap().operator,
        ComparisonOperator::Eq
    );
    assert_eq!(list[2].requirement.as_ref().unwrap().threshold, 3);
    assert_eq!(list[2].room_id, None);
    assert!(!list[2].repeat);

    let (_, detail_after_edit) =
        fetch_worlds_selection(&app, "world:manor:trigger:hall_welcome").await;
    assert!(
        detail_after_edit.contains("Hall Warning")
            && detail_after_edit.contains("Marcus bars the door.")
            && detail_after_edit.contains("once"),
        "preview must reflect edit: {detail_after_edit}"
    );

    let deleted = post_form(&app, "/worlds/manor/triggers/hall_welcome/delete", "").await;
    assert_answers_nothing(deleted).await;

    let list = world_triggers(&state, "manor");
    assert_eq!(list.len(), 2);
    assert!(!list.iter().any(|t| t.key == "hall_welcome"));
    let (_, triggers_after_delete) = fetch_worlds_selection(&app, "world:manor:triggers").await;
    assert!(!triggers_after_delete.contains("Hall Warning"));
}

// [docs/specs/triggers.md] SCENARIO: 3
#[tokio::test]
async fn test_move_trigger_reorders_list_and_updates_preview_http() {
    let (app, _state) = two_trigger_world_app();

    let (_, initial_html) = fetch_worlds_selection(&app, "world:manor:triggers").await;
    let first_pos = initial_html.find("First Trigger").expect("first shown");
    let second_pos = initial_html.find("Second Trigger").expect("second shown");
    assert!(first_pos < second_pos);
    assert!(initial_html.contains(
        r#"hx-post="/worlds/manor/triggers/first_trigger/move" hx-vals='{"direction":"up"}' hx-swap="none" aria-label="Move up" title="Move up" disabled"#
    ));
    assert!(initial_html.contains(
        r#"hx-post="/worlds/manor/triggers/second_trigger/move" hx-vals='{"direction":"down"}' hx-swap="none" aria-label="Move down" title="Move down" disabled"#
    ));

    let moved_up = post_form(
        &app,
        "/worlds/manor/triggers/second_trigger/move",
        "direction=up",
    )
    .await;
    assert_answers_nothing(moved_up).await;

    let (_, reordered_html) = fetch_worlds_selection(&app, "world:manor:triggers").await;
    let first_pos = reordered_html.find("First Trigger").expect("first shown");
    let second_pos = reordered_html.find("Second Trigger").expect("second shown");
    assert!(second_pos < first_pos, "second moved ahead of first");

    let moved_down = post_form(
        &app,
        "/worlds/manor/triggers/second_trigger/move",
        "direction=down",
    )
    .await;
    assert_answers_nothing(moved_down).await;

    let (_, restored_html) = fetch_worlds_selection(&app, "world:manor:triggers").await;
    let first_pos = restored_html.find("First Trigger").expect("first shown");
    let second_pos = restored_html.find("Second Trigger").expect("second shown");
    assert!(first_pos < second_pos, "first restored ahead of second");
}

// [docs/specs/triggers.md] SCENARIO: 4
#[tokio::test]
async fn test_trigger_validation_refuses_bad_keys_blanks_duplicates_and_lt_zero_http() {
    let (app, state) = two_trigger_world_app();
    let long_key = "a".repeat(65);

    for bad_key in ["", "BadKey", "1st_key", "bad-key", long_key.as_str()] {
        let body = trigger_form_body(TriggerBody {
            key: bad_key,
            name: "Valid Name",
            character_id: "elena",
            operator: "Eq",
            threshold: "0",
            room_id: "",
            repeat: false,
            narration_prompt: "Valid direction.",
        });
        let resp = post_form(&app, "/worlds/manor/triggers", &body).await;
        assert_eq!(resp.status(), StatusCode::BAD_REQUEST, "key {bad_key:?}");
        let text = response_body(resp).await;
        assert!(
            text.contains("key"),
            "error names key for {bad_key:?}: {text}"
        );
    }

    let duplicate = trigger_form_body(TriggerBody {
        key: "first_trigger",
        name: "Duplicate Key",
        character_id: "elena",
        operator: "Eq",
        threshold: "0",
        room_id: "",
        repeat: false,
        narration_prompt: "Valid direction.",
    });
    let resp = post_form(&app, "/worlds/manor/triggers", &duplicate).await;
    assert_eq!(resp.status(), StatusCode::BAD_REQUEST);
    let text = response_body(resp).await;
    assert!(
        text.contains("already exists"),
        "duplicate key error: {text}"
    );

    for (name, char_id, op, threshold, prompt, expected_word) in [
        ("   ", "elena", "Eq", "0", "Direction.", "name"),
        ("Valid", "elena", "Eq", "0", "   \n ", "direction"),
        ("Valid", "", "Eq", "0", "Direction.", "Character"),
        (
            "Valid",
            "elena",
            "Lt",
            "0",
            "Direction.",
            "fewer than 0 times",
        ),
        ("Valid", "elena", "", "0", "Direction.", "operator"),
        ("Valid", "elena", "Gt", "0", "Direction.", "operator"),
        ("Valid", "elena", "Eq", "", "Direction.", "meeting count"),
        ("Valid", "elena", "Eq", "two", "Direction.", "meeting count"),
        ("Valid", "elena", "Eq", "-1", "Direction.", "meeting count"),
    ] {
        let create_body = trigger_form_body(TriggerBody {
            key: "fresh_key",
            name,
            character_id: char_id,
            operator: op,
            threshold,
            room_id: "",
            repeat: false,
            narration_prompt: prompt,
        });
        let create_resp = post_form(&app, "/worlds/manor/triggers", &create_body).await;
        assert_eq!(
            create_resp.status(),
            StatusCode::BAD_REQUEST,
            "create {expected_word}"
        );
        let text = response_body(create_resp).await;
        assert!(
            text.contains(expected_word),
            "create error must name {expected_word}: {text}"
        );

        let update_body = trigger_form_body(TriggerBody {
            key: "first_trigger",
            name,
            character_id: char_id,
            operator: op,
            threshold,
            room_id: "",
            repeat: false,
            narration_prompt: prompt,
        });
        let update_resp =
            post_form(&app, "/worlds/manor/triggers/first_trigger", &update_body).await;
        assert_eq!(
            update_resp.status(),
            StatusCode::BAD_REQUEST,
            "update {expected_word}"
        );
        let text = response_body(update_resp).await;
        assert!(
            text.contains(expected_word),
            "update error must name {expected_word}: {text}"
        );
    }

    assert_eq!(world_triggers(&state, "manor").len(), 2);
    assert_eq!(
        world_triggers(&state, "manor")[0].display_name(),
        "First Trigger"
    );

    let eq_zero = trigger_form_body(TriggerBody {
        key: "eq_zero_ok",
        name: "Eq Zero",
        character_id: "elena",
        operator: "Eq",
        threshold: "0",
        room_id: "",
        repeat: false,
        narration_prompt: "Allowed eq zero.",
    });
    assert_answers_nothing(post_form(&app, "/worlds/manor/triggers", &eq_zero).await).await;

    let gte_zero = trigger_form_body(TriggerBody {
        key: "gte_zero_ok",
        name: "Gte Zero",
        character_id: "elena",
        operator: "Gte",
        threshold: "0",
        room_id: "",
        repeat: true,
        narration_prompt: "Allowed gte zero.",
    });
    assert_answers_nothing(post_form(&app, "/worlds/manor/triggers", &gte_zero).await).await;
}

// [docs/specs/triggers.md] SCENARIO: 5
#[tokio::test]
async fn test_missing_trigger_returns_404_and_invalid_move_returns_400_http() {
    let (app, state) = two_trigger_world_app();
    let valid_edit = trigger_form_body(TriggerBody {
        key: "gone",
        name: "Gone",
        character_id: "elena",
        operator: "Eq",
        threshold: "0",
        room_id: "",
        repeat: false,
        narration_prompt: "Still valid.",
    });

    for (uri, body) in [
        ("/worlds/manor/triggers/gone", valid_edit.as_str()),
        ("/worlds/manor/triggers/gone/delete", ""),
        ("/worlds/manor/triggers/gone/move", "direction=up"),
        (
            "/worlds/no_such_world/triggers/first_trigger",
            valid_edit.as_str(),
        ),
        ("/worlds/no_such_world/triggers/first_trigger/delete", ""),
        (
            "/worlds/no_such_world/triggers/first_trigger/move",
            "direction=up",
        ),
    ] {
        let resp = post_form(&app, uri, body).await;
        assert_eq!(resp.status(), StatusCode::NOT_FOUND, "POST {uri}");
    }

    for (uri, body) in [
        ("/worlds/manor/triggers/first_trigger/move", "direction=up"),
        (
            "/worlds/manor/triggers/second_trigger/move",
            "direction=down",
        ),
        (
            "/worlds/manor/triggers/first_trigger/move",
            "direction=sideways",
        ),
    ] {
        let resp = post_form(&app, uri, body).await;
        assert_eq!(resp.status(), StatusCode::BAD_REQUEST, "POST {uri} {body}");
    }

    let list = world_triggers(&state, "manor");
    assert_eq!(list[0].key, "first_trigger");
    assert_eq!(list[1].key, "second_trigger");
}

// [docs/specs/triggers.md] SCENARIO: 6
#[tokio::test]
async fn test_saving_trigger_with_missing_character_or_room_keeps_and_flags_it_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let world = WorldCard {
        key: "haunted".to_string(),
        name: "Haunted".to_string(),
        triggers: vec![Trigger {
            key: "ghost_watch".to_string(),
            character_id: Some("ghost_char".to_string()),
            requirement: Some(TriggerRequirement {
                operator: ComparisonOperator::Eq,
                threshold: 0,
            }),
            narration: Some(TriggerNarration {
                name: "Ghost Watch".to_string(),
                narration_prompt: "Old direction.".to_string(),
            }),
            repeat: false,
            room_id: Some("vanished_room".to_string()),
            region_id: None,
            loads: Default::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        }],
        ..Default::default()
    };
    storage
        .seed_world(&world, &TestMap::single_room("hall"))
        .expect("seed world");

    let (status, form_html) =
        fetch_answer(&app, "/fragment/worlds/haunted/triggers/ghost_watch/edit").await;
    assert_eq!(status, StatusCode::OK);
    assert!(form_html.contains("ghost_char — not in this World"));
    assert!(form_html.contains("vanished_room — not on the map"));
    assert!(form_html.contains("never fires"));

    let keep_missing = trigger_form_body(TriggerBody {
        key: "ghost_watch",
        name: "Ghost Watch",
        character_id: "ghost_char",
        operator: "Eq",
        threshold: "0",
        room_id: "vanished_room",
        repeat: false,
        narration_prompt: "Updated direction.",
    });
    assert_answers_nothing(
        post_form(&app, "/worlds/haunted/triggers/ghost_watch", &keep_missing).await,
    )
    .await;

    let saved = &world_triggers(&state, "haunted")[0];
    assert_eq!(saved.character_id.as_deref(), Some("ghost_char"));
    assert_eq!(saved.room_id.as_deref(), Some("vanished_room"));
    assert_eq!(
        saved.narration.as_ref().unwrap().narration_prompt,
        "Updated direction."
    );

    let (_, preview_html) = fetch_worlds_selection(&app, "world:haunted:trigger:ghost_watch").await;
    assert!(
        preview_html.contains("never fires")
            && preview_html.contains("ghost_char")
            && preview_html.contains("vanished_room"),
        "preview must flag missing refs: {preview_html}"
    );
}

// [docs/specs/triggers.md] SCENARIO: 7
#[tokio::test]
async fn test_edited_one_time_trigger_that_already_fired_does_not_fire_again_http() {
    let character = CharacterCard {
        id: "character_1".to_string(),
        sheet: TestPersona::standard().sheet,
        inventory: vec![],
        relationships: vec![],
    };
    let trigger = Trigger {
        key: "one_shot".to_string(),
        character_id: Some("character_1".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Initial Event".to_string(),
            narration_prompt: "Initial trigger prompt.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: None,
        after: None,
        nudge: None,
        every: None,
    };
    let data = TestDataBuilder::default_test()
        .characters(vec![character])
        .trigger(trigger)
        .build();

    let model = Arc::new(
        ScriptedModel::new()
            .narration("First main narration.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("Initial event narration.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("Second main narration.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("Fresh game main narration.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("Edited event narration.")
            .after_narration(analysis_report(&["character_1"], None)),
    );
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    let first_game = active_game_of(&state);
    assert_answers_nothing(post_action(&app, "look").await).await;
    assert!(wait_settled(&state, 2000).await);

    let events_before_edit: Vec<_> = story_of_game(&state, first_game)
        .into_iter()
        .filter(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .collect();
    assert_eq!(events_before_edit.len(), 1);

    let edited_body = trigger_form_body(TriggerBody {
        key: "one_shot",
        name: "Edited Event",
        character_id: "character_1",
        operator: "Gte",
        threshold: "0",
        room_id: "",
        repeat: false,
        narration_prompt: "Edited trigger prompt.",
    });
    assert_answers_nothing(post_form(&app, "/worlds/test/triggers/one_shot", &edited_body).await)
        .await;

    assert_answers_nothing(post_action(&app, "wait").await).await;
    assert!(wait_settled(&state, 2000).await);

    let events_after_edit: Vec<_> = story_of_game(&state, first_game)
        .into_iter()
        .filter(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .collect();
    assert_eq!(
        events_after_edit.len(),
        1,
        "edited one-time trigger must not refire in the Game that already fired it"
    );

    let second_game = create_game_from(&app, &state, &storage, first_game, "test").await;
    assert_answers_nothing(post_action(&app, "look").await).await;
    assert!(wait_settled(&state, 2000).await);

    let second_game_events: Vec<_> = story_of_game(&state, second_game)
        .into_iter()
        .filter(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .collect();
    assert_eq!(second_game_events.len(), 1);
    assert_eq!(second_game_events[0].event_header(), Some("Edited Event"));
}

// [docs/specs/triggers.md] SCENARIO: 8
#[tokio::test]
async fn test_moving_trigger_changes_which_trigger_fires_http() {
    let character = CharacterCard {
        id: "character_1".to_string(),
        sheet: TestPersona::standard().sheet,
        inventory: vec![],
        relationships: vec![],
    };
    let first_match = Trigger {
        key: "first_match".to_string(),
        character_id: Some("character_1".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Gte,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "First Match".to_string(),
            narration_prompt: "FIRST_MATCH_DIRECTION".to_string(),
        }),
        repeat: true,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: None,
        after: None,
        nudge: None,
        every: None,
    };
    let second_match = Trigger {
        key: "second_match".to_string(),
        character_id: Some("character_1".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Gte,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Second Match".to_string(),
            narration_prompt: "SECOND_MATCH_DIRECTION".to_string(),
        }),
        repeat: true,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: None,
        after: None,
        nudge: None,
        every: None,
    };
    let data = TestDataBuilder::default_test()
        .characters(vec![character])
        .trigger(first_match)
        .trigger(second_match)
        .build();

    let model = Arc::new(
        ScriptedModel::new()
            .narration("Main one.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("Event one.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("Main two.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("Event two.")
            .after_narration(analysis_report(&["character_1"], None)),
    );
    let (app, state) = TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    let game = active_game_of(&state);
    assert_answers_nothing(post_action(&app, "look").await).await;
    assert!(wait_settled(&state, 2000).await);

    let events: Vec<_> = story_of_game(&state, game)
        .into_iter()
        .filter(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .collect();
    assert_eq!(events.len(), 1);
    assert_eq!(events[0].event_header(), Some("First Match"));

    assert_answers_nothing(
        post_form(
            &app,
            "/worlds/test/triggers/second_match/move",
            "direction=up",
        )
        .await,
    )
    .await;

    assert_answers_nothing(post_action(&app, "look again").await).await;
    assert!(wait_settled(&state, 2000).await);

    let events: Vec<_> = story_of_game(&state, game)
        .into_iter()
        .filter(|m| m.message_type == MessageType::Narration && m.event_header().is_some())
        .collect();
    assert_eq!(events.len(), 2);
    assert_eq!(events[1].event_header(), Some("Second Match"));
}

// [docs/specs/triggers.md] SCENARIO: 9
#[tokio::test]
async fn test_editing_a_trigger_keeps_its_objective_and_after_count_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();
    let trigger = Trigger {
        key: "late_knock".to_string(),
        character_id: Some("elena".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Gte,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Late knock".to_string(),
            narration_prompt: "A knock sounds.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: Some("arrive".to_string()),
        after: Some(2),
        nudge: None,
        every: None,
    };
    let world = WorldCard {
        key: "manor".to_string(),
        name: "Manor".to_string(),
        triggers: vec![trigger.clone()],
        objectives: vec![chronicler_engine::domain::model::objective::Objective {
            key: "arrive".to_string(),
            direction: "The storm presses.".to_string(),
            done_when: None,
            done_by: None,
            needs: vec![],
            material: vec![],
        }],
        ..Default::default()
    };
    storage
        .seed_world(&world, &TestMap::single_room("foyer"))
        .expect("seed manor");

    let body = trigger_form_body(TriggerBody {
        key: "late_knock",
        name: "Edited knock",
        character_id: "elena",
        operator: "Gte",
        threshold: "0",
        room_id: "",
        repeat: false,
        narration_prompt: "A louder knock sounds.",
    });
    assert_answers_nothing(post_form(&app, "/worlds/manor/triggers/late_knock", &body).await).await;

    let stored = world_triggers(&state, "manor");
    assert_eq!(stored.len(), 1);
    assert_eq!(stored[0].objective.as_deref(), Some("arrive"));
    assert_eq!(stored[0].after, Some(2));
    assert_eq!(
        stored[0].narration.as_ref().map(|n| n.name.as_str()),
        Some("Edited knock"),
        "test setup: the edit landed"
    );
}

// [docs/specs/triggers.md] SCENARIO: 10
#[tokio::test]
async fn test_editing_a_nudge_trigger_keeps_its_nudge_and_every_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();
    let trigger = Trigger {
        key: "laurie_tired".to_string(),
        character_id: Some("laurie".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Gte,
            threshold: 0,
        }),
        narration: None,
        repeat: false,
        room_id: Some("living_room".to_string()),
        region_id: None,
        loads: Default::default(),
        objective: Some("first_night".to_string()),
        after: Some(1),
        nudge: Some("Laurie yawns and asks about bed.".to_string()),
        every: Some(3),
    };
    let world = WorldCard {
        key: "house".to_string(),
        name: "House".to_string(),
        triggers: vec![trigger],
        objectives: vec![chronicler_engine::domain::model::objective::Objective {
            key: "first_night".to_string(),
            direction: "Evening settles over the house.".to_string(),
            done_when: None,
            done_by: None,
            needs: vec![],
            material: vec![],
        }],
        ..Default::default()
    };
    storage
        .seed_world(&world, &TestMap::single_room("living_room"))
        .expect("seed house");

    let body = trigger_form_body(TriggerBody {
        key: "laurie_tired",
        name: "Ignored Name",
        character_id: "laurie",
        operator: "Gte",
        threshold: "1",
        room_id: "living_room",
        repeat: false,
        narration_prompt: "Ignored prompt.",
    });
    assert_answers_nothing(post_form(&app, "/worlds/house/triggers/laurie_tired", &body).await)
        .await;

    let stored = world_triggers(&state, "house");
    assert_eq!(stored.len(), 1);
    assert_eq!(stored[0].narration, None);
    assert_eq!(
        stored[0].nudge.as_deref(),
        Some("Laurie yawns and asks about bed.")
    );
    assert_eq!(stored[0].every, Some(3));
    assert_eq!(stored[0].objective.as_deref(), Some("first_night"));
    assert_eq!(stored[0].after, Some(1));
    assert_eq!(
        stored[0].requirement.as_ref().map(|req| req.threshold),
        Some(1),
        "test setup: the edit landed"
    );
}

// [docs/specs/triggers.md] SCENARIO: 11
#[tokio::test]
async fn test_nudge_shows_once_repeats_every_three_retries_and_skips_impersonate_http() {
    use chronicler_engine::domain::model::agent::Role;
    use chronicler_engine::domain::model::objective::Objective;
    use crate::support::http_requests::post_on_last_message;

    let objective = Objective {
        key: "first_night".to_string(),
        direction: "The women linger in the living room as night deepens.".to_string(),
        done_when: None,
        done_by: None,
        needs: vec![],
        material: vec![],
    };
    let one_shot_nudge = Trigger {
        key: "pour_tea".to_string(),
        character_id: None,
        requirement: None,
        narration: None,
        repeat: true,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: Some("first_night".to_string()),
        after: None,
        nudge: Some("Laurie offers {{user}} a mug of tea.".to_string()),
        every: None,
    };
    let repeating_nudge = Trigger {
        key: "tired_beat".to_string(),
        character_id: None,
        requirement: None,
        narration: None,
        repeat: false,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: Some("first_night".to_string()),
        after: None,
        nudge: Some("Laurie grows tired and wonders aloud about going to bed.".to_string()),
        every: Some(3),
    };
    let world = WorldCard {
        key: "house".to_string(),
        name: "House".to_string(),
        objectives: vec![objective],
        triggers: vec![one_shot_nudge, repeating_nudge],
        ..Default::default()
    };
    let data = TestDataBuilder::default_test().world(world).build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("First narration.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("First narration retry.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("Second narration.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("Third narration.")
            .after_narration(analysis_report(&["character_1"], None))
            .options(
                "<Suggestion>Keep talking</Suggestion>\
                 <Suggestion>Offer to clean up</Suggestion>\
                 <Suggestion>Head to bed</Suggestion>",
            )
            .narration("Impersonated reply.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("Fourth narration.")
            .after_narration(analysis_report(&["character_1"], None)),
    );
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .data(data)
        .model(Arc::clone(&model))
        .build_with_state();

    let narrator_calls = || {
        model
            .calls()
            .into_iter()
            .filter(|call| call.role == Role::Narrator)
            .collect::<Vec<_>>()
    };
    let options_calls = || {
        model
            .calls()
            .into_iter()
            .filter(|call| call.role == Role::Options)
            .collect::<Vec<_>>()
    };
    let lead_in = "The narrator may let the Characters or the world bring this up, and the player may decline it.";
    let expected_first_nudge_block = format!(
        "<Nudge>\n{lead_in}\nLaurie offers Test Player a mug of tea.\n\n\
         Laurie grows tired and wonders aloud about going to bed.\n</Nudge>"
    );
    let expected_repeat_block = format!(
        "<Nudge>\n{lead_in}\nLaurie grows tired and wonders aloud about going to bed.\n</Nudge>"
    );

    assert_answers_nothing(post_action(&app, "sit down").await).await;
    assert!(wait_settled(&state, 2000).await);

    let first_prompt = narrator_calls()[0].user_prompt();
    let obj_pos = first_prompt
        .find("</Objective>")
        .unwrap_or_else(|| panic!("objective present: {first_prompt}"));
    let nudge_pos = first_prompt
        .find(&expected_first_nudge_block)
        .unwrap_or_else(|| panic!("both nudges present on narration 1: {first_prompt}"));
    let style_pos = first_prompt
        .find("<WritingStyle>")
        .unwrap_or_else(|| panic!("writing style present: {first_prompt}"));
    assert!(
        obj_pos < nudge_pos && nudge_pos < style_pos,
        "nudge block stands after Objective and before WritingStyle: {first_prompt}"
    );
    let after_history = first_prompt
        .split("</LatestMessage>")
        .nth(1)
        .unwrap_or(&first_prompt);
    assert!(
        after_history.contains(&expected_first_nudge_block),
        "nudge block stands after history: {after_history}"
    );

    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    let retry_prompt = narrator_calls()[1].user_prompt();
    assert!(
        retry_prompt.contains(&expected_first_nudge_block),
        "retry shows the same nudges: {retry_prompt}"
    );

    assert_answers_nothing(post_action(&app, "chat about work").await).await;
    assert!(wait_settled(&state, 2000).await);
    let second_prompt = narrator_calls()[2].user_prompt();
    assert!(
        !second_prompt.contains("<Nudge>"),
        "narration 2 omits one-shot and non-due repeating nudges: {second_prompt}"
    );

    assert_answers_nothing(post_action(&app, "listen to the rain").await).await;
    assert!(wait_settled(&state, 2000).await);
    let third_prompt = narrator_calls()[3].user_prompt();
    assert!(
        !third_prompt.contains("<Nudge>"),
        "narration 3 omits repeating nudge: {third_prompt}"
    );

    // After narration 3 settles, count is 3 so the repeating nudge is due for the next Narration and Options.
    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    let opt_prompt = options_calls()[0].user_prompt();
    assert!(
        opt_prompt.contains(&expected_repeat_block),
        "options receives due repeating nudge: {opt_prompt}"
    );

    assert_answers_nothing(post_action(&app, "/impersonate").await).await;
    assert!(wait_settled(&state, 2000).await);
    let impersonate_prompt = narrator_calls()[4].user_prompt();
    assert!(
        !impersonate_prompt.contains("<Nudge>") && !impersonate_prompt.contains("<Objective>"),
        "impersonate omits Objective and Nudge: {impersonate_prompt}"
    );

    assert_answers_nothing(post_action(&app, "smile quietly").await).await;
    assert!(wait_settled(&state, 2000).await);
    let fourth_prompt = narrator_calls()[5].user_prompt();
    assert!(
        fourth_prompt.contains(&expected_repeat_block),
        "narration 4 shows repeating nudge again: {fourth_prompt}"
    );
    assert!(
        !fourth_prompt.contains("pour_tea") && !fourth_prompt.contains("mug of tea"),
        "one-shot nudge never returns: {fourth_prompt}"
    );
}
