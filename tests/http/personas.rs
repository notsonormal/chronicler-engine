use std::path::PathBuf;
use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::storage::DeletedSeedKey;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::character::{CharacterSheet, Persona, PersonaCard};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    empty_sqlite_storage, seed_game_row, test_new_game, ScriptedModel, TestAppBuilder,
    TestDataBuilder, TestMap,
};

use crate::support::html_select::options_of_select;
use crate::support::http_requests::{
    assert_answers_nothing, fetch_answer, fetch_body, post_action, post_form, response_body,
    wait_settled,
};

fn url_encode(raw: &str) -> String {
    serde_urlencoded::to_string([("v", raw)])
        .unwrap()
        .strip_prefix("v=")
        .unwrap()
        .to_string()
}

fn form_encode(fields: &[(&str, &str)]) -> String {
    fields
        .iter()
        .map(|(k, v)| format!("{}={}", url_encode(k), url_encode(v)))
        .collect::<Vec<_>>()
        .join("&")
}

fn personas_via_app(state: &chronicler_engine::adapters::driving::http::AppState) -> Vec<Persona> {
    state
        .persona_catalogue
        .list_personas()
        .expect("list personas via application")
}

fn persona_card(key: &str, name: &str) -> PersonaCard {
    PersonaCard {
        key: key.to_string(),
        sheet: CharacterSheet {
            name: name.to_string(),
            description: format!("{name} description."),
            personality: "Steady.".to_string(),
            scenario: "Arriving.".to_string(),
            ..Default::default()
        },
        inventory: vec![],
        ..Default::default()
    }
}

// [docs/specs/personas.md] SCENARIO: 53.1
#[tokio::test]
async fn test_creating_world_and_free_persona_saves_fields_trims_and_drops_blanks_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .world(WorldCard {
            key: "redmist_estate".to_string(),
            name: "Redmist Estate".to_string(),
            ..Default::default()
        })
        .map(TestMap::single_room("room_1"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data.clone())
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .seed_dirs(vec![PathBuf::from("tests/data")])
        .build_with_state();
    storage.seed_world(&data.world, &data.map).unwrap();

    let world_body = form_encode(&[
        ("key", "clara_redmist"),
        ("name", "  Clara Redmist  "),
        ("description", "Cousin from London."),
        ("personality", "Sharp and candid."),
        ("scenario", "Arriving at dusk."),
        ("example_dialogue", "Good evening, Julian."),
        ("secrets", "Holds a copy of the will."),
        ("headshot_image", "data/images/gabriella_headshot.png"),
        ("profile_image", "tests/data/images/test_headshot_1.png"),
        ("inventory", "\n  silver locket \n\n  brass key  \n"),
    ]);
    let world_resp = post_form(&app, "/worlds/redmist_estate/personas", &world_body).await;
    assert_answers_nothing(world_resp).await;

    let free_body = form_encode(&[("key", "nomad_kai"), ("name", "  Nomad Kai  ")]);
    let free_resp = post_form(&app, "/personas", &free_body).await;
    assert_answers_nothing(free_resp).await;

    let all = personas_via_app(&state);
    let clara = all
        .iter()
        .find(|p| p.card.key == "clara_redmist")
        .expect("World Persona must be stored");
    assert_eq!(clara.world_key.as_deref(), Some("redmist_estate"));
    assert_eq!(clara.card.sheet.name, "Clara Redmist");
    assert_eq!(clara.card.sheet.description, "Cousin from London.");
    assert_eq!(clara.card.sheet.personality, "Sharp and candid.");
    assert_eq!(clara.card.sheet.scenario, "Arriving at dusk.");
    assert_eq!(clara.card.sheet.example_dialogue, "Good evening, Julian.");
    assert_eq!(clara.card.sheet.secrets, "Holds a copy of the will.");
    assert_eq!(
        clara.card.sheet.headshot_image.as_deref(),
        Some("data/images/gabriella_headshot.png")
    );
    assert_eq!(
        clara.card.sheet.profile_image.as_deref(),
        Some("tests/data/images/test_headshot_1.png")
    );
    assert_eq!(clara.card.inventory, vec!["silver locket", "brass key"]);

    let kai = all
        .iter()
        .find(|p| p.card.key == "nomad_kai")
        .expect("Free Persona must be stored");
    assert_eq!(kai.world_key, None);
    assert_eq!(kai.card.sheet.name, "Nomad Kai");
    assert!(kai.card.sheet.description.is_empty());
    assert!(kai.card.inventory.is_empty());
    assert_eq!(kai.card.sheet.headshot_image, None);
    assert_eq!(kai.card.sheet.profile_image, None);
}

// [docs/specs/personas.md] SCENARIO: 53.2
#[tokio::test]
async fn test_creating_persona_enforces_key_name_and_place_uniqueness_rules_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage
        .seed_world(
            &WorldCard {
                key: "second_world".to_string(),
                name: "Second World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("start"),
        )
        .unwrap();
    let test_world_id = storage.require_world("test").unwrap().world_id;
    storage
        .seed_persona(
            "test_resident",
            Some(test_world_id),
            &persona_card("test_resident", "Test Resident"),
        )
        .unwrap();
    storage
        .record_deleted_seed(DeletedSeedKey::Persona("removed_persona"))
        .unwrap();

    let count_before = personas_via_app(&state).len();

    for endpoint in ["/worlds/test/personas", "/personas"] {
        for bad_name in ["", "   \n\t  "] {
            let body = form_encode(&[("key", "valid_persona"), ("name", bad_name)]);
            let resp = post_form(&app, endpoint, &body).await;
            assert_eq!(resp.status(), StatusCode::BAD_REQUEST, "{endpoint}");
        }

        let long_key = "a".repeat(65);
        for bad_key in [
            "",
            "BadKey",
            "9lives",
            "_lead",
            "bad-key",
            "has space",
            long_key.as_str(),
        ] {
            let body = form_encode(&[("key", bad_key), ("name", "Unique Persona")]);
            let resp = post_form(&app, endpoint, &body).await;
            assert_eq!(
                resp.status(),
                StatusCode::BAD_REQUEST,
                "{endpoint}: bad key {bad_key:?}"
            );
        }
    }

    let dup_free_key = post_form(
        &app,
        "/worlds/test/personas",
        &form_encode(&[("key", "test_player"), ("name", "Fresh World Persona")]),
    )
    .await;
    assert_eq!(dup_free_key.status(), StatusCode::BAD_REQUEST);

    let dup_world_key = post_form(
        &app,
        "/personas",
        &form_encode(&[("key", "test_resident"), ("name", "Fresh Free Persona")]),
    )
    .await;
    assert_eq!(dup_world_key.status(), StatusCode::BAD_REQUEST);

    let deleted_key_resp = post_form(
        &app,
        "/personas",
        &form_encode(&[("key", "removed_persona"), ("name", "Reborn Persona")]),
    )
    .await;
    assert_eq!(deleted_key_resp.status(), StatusCode::BAD_REQUEST);
    assert!(
        response_body(deleted_key_resp)
            .await
            .contains("Persona key &#x27;removed_persona&#x27; was deleted and cannot be reused")
    );

    let dup_world_name = post_form(
        &app,
        "/worlds/test/personas",
        &form_encode(&[("key", "other_key"), ("name", "  test resident  ")]),
    )
    .await;
    assert_eq!(dup_world_name.status(), StatusCode::BAD_REQUEST);

    let dup_free_name = post_form(
        &app,
        "/personas",
        &form_encode(&[("key", "other_free_key"), ("name", "  TEST PLAYER  ")]),
    )
    .await;
    assert_eq!(dup_free_name.status(), StatusCode::BAD_REQUEST);

    assert_eq!(personas_via_app(&state).len(), count_before);

    let shared_in_other_world = post_form(
        &app,
        "/worlds/second_world/personas",
        &form_encode(&[("key", "other_resident"), ("name", "Test Resident")]),
    )
    .await;
    assert_answers_nothing(shared_in_other_world).await;

    let shared_in_free = post_form(
        &app,
        "/personas",
        &form_encode(&[("key", "free_resident"), ("name", "Test Resident")]),
    )
    .await;
    assert_answers_nothing(shared_in_free).await;

    assert_eq!(personas_via_app(&state).len(), count_before + 2);
}

// [docs/specs/personas.md] SCENARIO: 53.3
#[tokio::test]
async fn test_editing_persona_keeps_key_enforces_uniqueness_and_reaches_game_call_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("Captain Rowan surveys the room.")
            .turn("Captain Rowan steps forward."),
    );
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage
        .seed_persona("wanderer", None, &persona_card("wanderer", "Wanderer"))
        .unwrap();
    let test_world_id = storage.require_world("test").unwrap().world_id;
    storage
        .seed_persona(
            "local_guide",
            Some(test_world_id),
            &persona_card("local_guide", "Local Guide"),
        )
        .unwrap();
    storage
        .seed_persona(
            "gate_warden",
            Some(test_world_id),
            &persona_card("gate_warden", "Gate Warden"),
        )
        .unwrap();

    let edit_body = form_encode(&[
        ("key", "hijack_key"),
        ("name", "  Captain Rowan  "),
        ("description", "PERSONA_DESC_MARKER"),
        ("personality", "persona_bold_trait"),
        ("scenario", "PERSONA_SCENARIO_MARKER"),
        ("example_dialogue", "PERSONA_DIALOGUE_MARKER"),
        ("secrets", "persona_secret_marker"),
        ("inventory", "compass\n\nsignal flare"),
        ("headshot_image", "tests/data/images/test_headshot_1.png"),
    ]);
    let edit_resp = post_form(&app, "/personas/test_player", &edit_body).await;
    assert_answers_nothing(edit_resp).await;

    let all = personas_via_app(&state);
    assert!(all.iter().all(|p| p.card.key != "hijack_key"));
    let updated = all
        .iter()
        .find(|p| p.card.key == "test_player")
        .expect("updated persona keeps original key");
    assert_eq!(updated.card.sheet.name, "Captain Rowan");
    assert_eq!(updated.card.inventory, vec!["compass", "signal flare"]);

    let action_resp = post_action(&app, "look").await;
    assert!(action_resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "action settles");

    let impersonate_resp = post_action(&app, "/impersonate").await;
    assert!(impersonate_resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "impersonate settles");

    let narrator_calls: Vec<_> = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Narrator)
        .collect();
    assert_eq!(
        narrator_calls.len(),
        2,
        "expected Action and Impersonate narrator calls"
    );

    let action_prompt = format!(
        "{}\n{}",
        narrator_calls[0].system_prompt(),
        narrator_calls[0].user_prompt()
    );
    for expected in [
        "Captain Rowan",
        "PERSONA_DESC_MARKER",
        "persona_bold_trait",
        "PERSONA_SCENARIO_MARKER",
    ] {
        assert!(
            action_prompt.contains(expected),
            "Action prompt must carry updated Persona marker {expected:?}: {action_prompt}"
        );
    }

    let impersonate_prompt = format!(
        "{}\n{}",
        narrator_calls[1].system_prompt(),
        narrator_calls[1].user_prompt()
    );
    for expected in [
        "Captain Rowan",
        "PERSONA_DESC_MARKER",
        "PERSONA_DIALOGUE_MARKER",
        "persona_secret_marker",
    ] {
        assert!(
            impersonate_prompt.contains(expected),
            "Impersonate prompt must carry updated Persona marker {expected:?}: {impersonate_prompt}"
        );
    }

    let dup_resp = post_form(
        &app,
        "/personas/test_player",
        &form_encode(&[("name", "  wanderer  ")]),
    )
    .await;
    assert_eq!(dup_resp.status(), StatusCode::BAD_REQUEST);
    let after_dup = personas_via_app(&state)
        .into_iter()
        .find(|p| p.card.key == "test_player")
        .unwrap();
    assert_eq!(after_dup.card.sheet.name, "Captain Rowan");

    let world_edit_body = form_encode(&[
        ("key", "hijack_world_key"),
        ("name", "  Senior Guide  "),
        ("description", "WORLD_PERSONA_DESC"),
        ("inventory", "lantern\n\npasskey"),
        ("headshot_image", "tests/data/images/test_headshot_1.png"),
    ]);
    let world_edit_resp =
        post_form(&app, "/worlds/test/personas/local_guide", &world_edit_body).await;
    assert_answers_nothing(world_edit_resp).await;

    let all_after_world = personas_via_app(&state);
    assert!(
        all_after_world
            .iter()
            .all(|p| p.card.key != "hijack_world_key")
    );
    let updated_world = all_after_world
        .iter()
        .find(|p| p.card.key == "local_guide")
        .expect("updated world persona keeps original key");
    assert_eq!(updated_world.world_key.as_deref(), Some("test"));
    assert_eq!(updated_world.card.sheet.name, "Senior Guide");
    assert_eq!(updated_world.card.sheet.description, "WORLD_PERSONA_DESC");
    assert_eq!(updated_world.card.inventory, vec!["lantern", "passkey"]);
    assert_eq!(
        updated_world.card.sheet.headshot_image.as_deref(),
        Some("tests/data/images/test_headshot_1.png")
    );

    let world_dup_resp = post_form(
        &app,
        "/worlds/test/personas/local_guide",
        &form_encode(&[("name", "  gate warden  ")]),
    )
    .await;
    assert_eq!(world_dup_resp.status(), StatusCode::BAD_REQUEST);
    let world_after_dup = personas_via_app(&state)
        .into_iter()
        .find(|p| p.card.key == "local_guide")
        .unwrap();
    assert_eq!(world_after_dup.card.sheet.name, "Senior Guide");
}

// [docs/specs/personas.md] SCENARIO: 53.4
#[tokio::test]
async fn test_persona_forms_render_three_tabs_and_seed_images_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .world(WorldCard {
            key: "redmist_estate".to_string(),
            name: "Redmist Estate".to_string(),
            ..Default::default()
        })
        .map(TestMap::single_room("room_1"))
        .build();
    let (app, _state) = TestAppBuilder::default_test()
        .data(data.clone())
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .seed_dirs(vec![PathBuf::from("tests/data")])
        .build_with_state();
    let world_id = storage.seed_world(&data.world, &data.map).unwrap();
    storage
        .seed_persona("julian", Some(world_id), &persona_card("julian", "Julian"))
        .unwrap();
    storage
        .seed_persona(
            "test_player",
            None,
            &persona_card("test_player", "Test Player"),
        )
        .unwrap();

    for uri in [
        "/fragment/worlds/redmist_estate/personas/julian/edit",
        "/fragment/personas/test_player/edit",
    ] {
        let html = fetch_body(&app, uri).await;
        assert!(html.contains(r#"data-dialog-tab="card""#), "{uri}");
        assert!(html.contains(r#"data-dialog-tab="inventory""#), "{uri}");
        assert!(html.contains(r#"data-dialog-tab="portrait""#), "{uri}");
        assert!(!html.contains(r#"data-dialog-tab="rel""#), "{uri}");
        assert!(!html.contains(r#"data-dialog-tab="triggers""#), "{uri}");
        assert!(html.contains("readonly"), "{uri}");
        assert!(html.contains("data/images/death_flag/"), "{uri}");
        assert!(
            html.contains("tests/data/images/test_headshot_1.png"),
            "{uri}"
        );
    }

    for uri in [
        "/fragment/worlds/redmist_estate/personas/new",
        "/fragment/personas/new",
    ] {
        let html = fetch_body(&app, uri).await;
        assert!(html.contains("data-autokey"), "{uri}");
        assert!(!html.contains(r#"data-dialog-tab="triggers""#), "{uri}");
    }
}

// [docs/specs/personas.md] SCENARIO: 53.5
#[tokio::test]
async fn test_deleting_unused_persona_removes_it_and_blocks_key_reuse_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .world(WorldCard {
            key: "redmist_estate".to_string(),
            name: "Redmist Estate".to_string(),
            ..Default::default()
        })
        .map(TestMap::single_room("room_1"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data.clone())
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();
    let world_id = storage.seed_world(&data.world, &data.map).unwrap();
    storage
        .seed_persona("julian", Some(world_id), &persona_card("julian", "Julian"))
        .unwrap();
    storage
        .seed_persona("wanderer", None, &persona_card("wanderer", "Wanderer"))
        .unwrap();
    let test_world_id = storage.require_world("test").unwrap().world_id;
    storage
        .seed_persona(
            "local_guide",
            Some(test_world_id),
            &persona_card("local_guide", "Local Guide"),
        )
        .unwrap();
    storage
        .seed_persona(
            "gate_warden",
            Some(test_world_id),
            &persona_card("gate_warden", "Gate Warden"),
        )
        .unwrap();

    assert_answers_nothing(
        post_form(&app, "/worlds/redmist_estate/personas/julian/delete", "").await,
    )
    .await;
    assert_answers_nothing(post_form(&app, "/personas/wanderer/delete", "").await).await;
    assert!(personas_via_app(&state).is_empty());

    let reuse_world = post_form(
        &app,
        "/worlds/redmist_estate/personas",
        &form_encode(&[("key", "julian"), ("name", "Julian Again")]),
    )
    .await;
    assert_eq!(reuse_world.status(), StatusCode::BAD_REQUEST);
    assert!(
        response_body(reuse_world)
            .await
            .contains("Persona key &#x27;julian&#x27; was deleted and cannot be reused")
    );

    let reuse_free = post_form(
        &app,
        "/personas",
        &form_encode(&[("key", "wanderer"), ("name", "Wanderer Again")]),
    )
    .await;
    assert_eq!(reuse_free.status(), StatusCode::BAD_REQUEST);
}

// [docs/specs/personas.md] SCENARIO: 53.6
#[tokio::test]
async fn test_deleting_persona_used_by_games_refuses_with_game_names_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .world(WorldCard {
            key: "redmist_estate".to_string(),
            name: "Redmist Estate".to_string(),
            ..Default::default()
        })
        .map(TestMap::single_room("room_1"))
        .build();
    let (app, state) = TestAppBuilder::default_test()
        .data(data.clone())
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();
    let world_id = storage.seed_world(&data.world, &data.map).unwrap();
    storage
        .seed_persona("julian", Some(world_id), &persona_card("julian", "Julian"))
        .unwrap();
    storage
        .seed_persona(
            "test_player",
            None,
            &persona_card("test_player", "Test Player"),
        )
        .unwrap();
    seed_game_row(
        &storage,
        &test_new_game(
            "Redmist Estate",
            "redmist_estate",
            "julian",
            "Redmist First",
        ),
    );
    seed_game_row(
        &storage,
        &test_new_game(
            "Redmist Estate",
            "redmist_estate",
            "julian",
            "Redmist Second",
        ),
    );
    seed_game_row(
        &storage,
        &test_new_game(
            "Redmist Estate",
            "redmist_estate",
            "test_player",
            "Free Play",
        ),
    );

    let world_resp = post_form(&app, "/worlds/redmist_estate/personas/julian/delete", "").await;
    assert_eq!(world_resp.status(), StatusCode::BAD_REQUEST);
    let world_body = response_body(world_resp).await;
    assert!(
        world_body.contains("Redmist First") && world_body.contains("Redmist Second"),
        "refusal must name both Games: {world_body}"
    );

    let free_resp = post_form(&app, "/personas/test_player/delete", "").await;
    assert_eq!(free_resp.status(), StatusCode::BAD_REQUEST);
    let free_body = response_body(free_resp).await;
    assert!(
        free_body.contains("Free Play"),
        "refusal must name Free Play: {free_body}"
    );

    assert_eq!(personas_via_app(&state).len(), 2);
}

// [docs/specs/personas.md] SCENARIO: 53.7
#[tokio::test]
async fn test_gone_persona_or_deleted_world_answers_404_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let data = TestDataBuilder::default_test()
        .world(WorldCard {
            key: "redmist_estate".to_string(),
            name: "Redmist Estate".to_string(),
            ..Default::default()
        })
        .map(TestMap::single_room("room_1"))
        .build();
    let (app, _state) = TestAppBuilder::default_test()
        .data(data.clone())
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();
    let world_id = storage.seed_world(&data.world, &data.map).unwrap();
    storage
        .seed_persona("julian", Some(world_id), &persona_card("julian", "Julian"))
        .unwrap();
    storage
        .seed_persona("wanderer", None, &persona_card("wanderer", "Wanderer"))
        .unwrap();
    let test_world_id = storage.require_world("test").unwrap().world_id;
    storage
        .seed_persona(
            "local_guide",
            Some(test_world_id),
            &persona_card("local_guide", "Local Guide"),
        )
        .unwrap();
    storage
        .seed_persona(
            "gate_warden",
            Some(test_world_id),
            &persona_card("gate_warden", "Gate Warden"),
        )
        .unwrap();
    storage
        .seed_world(
            &WorldCard {
                key: "ephemeral".to_string(),
                name: "Ephemeral".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();
    let eph_id = storage.require_world("ephemeral").unwrap().world_id;
    storage
        .seed_persona("guest", Some(eph_id), &persona_card("guest", "Guest"))
        .unwrap();

    assert_answers_nothing(
        post_form(&app, "/worlds/redmist_estate/personas/julian/delete", "").await,
    )
    .await;
    assert_answers_nothing(post_form(&app, "/personas/wanderer/delete", "").await).await;
    storage.delete_world("ephemeral").unwrap();

    for (uri, expected) in [
        (
            "/fragment/worlds/redmist_estate/personas/julian/edit",
            "julian",
        ),
        ("/fragment/personas/wanderer/edit", "wanderer"),
        ("/fragment/worlds/ephemeral/personas/new", "ephemeral"),
        (
            "/fragment/worlds/ephemeral/personas/guest/edit",
            "ephemeral",
        ),
    ] {
        let (status, body) = fetch_answer(&app, uri).await;
        assert_eq!(status, StatusCode::NOT_FOUND, "{uri}");
        assert!(body.contains(expected), "{uri}: {body}");
    }

    for (uri, body_str, expected) in [
        (
            "/worlds/redmist_estate/personas/julian",
            form_encode(&[("name", "Julian")]),
            "julian",
        ),
        (
            "/worlds/redmist_estate/personas/julian/delete",
            String::new(),
            "julian",
        ),
        (
            "/personas/wanderer",
            form_encode(&[("name", "Wanderer")]),
            "wanderer",
        ),
        ("/personas/wanderer/delete", String::new(), "wanderer"),
        (
            "/worlds/ephemeral/personas",
            form_encode(&[("key", "new_guest"), ("name", "New Guest")]),
            "ephemeral",
        ),
        (
            "/worlds/ephemeral/personas/guest",
            form_encode(&[("name", "Guest")]),
            "ephemeral",
        ),
        (
            "/worlds/ephemeral/personas/guest/delete",
            String::new(),
            "ephemeral",
        ),
    ] {
        let resp = post_form(&app, uri, &body_str).await;
        assert_eq!(resp.status(), StatusCode::NOT_FOUND, "{uri}");
        let text = response_body(resp).await;
        assert!(text.contains(expected), "{uri}: {text}");
    }
}

// [docs/specs/personas.md] SCENARIO: 53.8
#[tokio::test]
async fn test_created_world_persona_appears_in_new_game_form_of_its_world_only_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage
        .seed_world(
            &WorldCard {
                key: "second_world".to_string(),
                name: "Second World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("start"),
        )
        .unwrap();

    assert_answers_nothing(
        post_form(
            &app,
            "/worlds/second_world/personas",
            &form_encode(&[("key", "lady_evelyn_world"), ("name", "Lady Evelyn")]),
        )
        .await,
    )
    .await;
    assert_answers_nothing(
        post_form(
            &app,
            "/personas",
            &form_encode(&[("key", "lady_evelyn_free"), ("name", "Lady Evelyn")]),
        )
        .await,
    )
    .await;

    let html_first = fetch_body(&app, "/fragment/games/new").await;
    let world_group_pos = html_first
        .find(r#"<optgroup label="World Personas""#)
        .unwrap();
    let free_group_pos = html_first
        .find(r#"<optgroup label="Free Personas""#)
        .unwrap();
    assert!(world_group_pos < free_group_pos);

    let opts_first = options_of_select(&html_first, "game-settings-persona");
    let world_evelyn = opts_first
        .iter()
        .find(|o| o.value == "lady_evelyn_world")
        .unwrap();
    let free_evelyn = opts_first
        .iter()
        .find(|o| o.value == "lady_evelyn_free")
        .unwrap();
    assert!(
        world_evelyn.hidden(),
        "second_world Persona must be hidden while test is active"
    );
    assert!(!free_evelyn.hidden(), "free Persona must be visible");

    let new_game_id = seed_game_row(
        &storage,
        &test_new_game(
            "Second World",
            "second_world",
            "lady_evelyn_world",
            "Second Play",
        ),
    );
    assert_answers_nothing(post_form(&app, &format!("/games/{new_game_id}/switch"), "").await)
        .await;

    let html_second = fetch_body(&app, "/fragment/games/new").await;
    let opts_second = options_of_select(&html_second, "game-settings-persona");
    let world_evelyn_2 = opts_second
        .iter()
        .find(|o| o.value == "lady_evelyn_world")
        .unwrap();
    let free_evelyn_2 = opts_second
        .iter()
        .find(|o| o.value == "lady_evelyn_free")
        .unwrap();
    assert!(
        !world_evelyn_2.hidden(),
        "second_world Persona must be visible when second_world is first"
    );
    assert!(!free_evelyn_2.hidden());

    let pos_world_opt = html_second.find("lady_evelyn_world").unwrap();
    let pos_free_group = html_second
        .find(r#"<optgroup label="Free Personas""#)
        .unwrap();
    let pos_free_opt = html_second.find("lady_evelyn_free").unwrap();
    assert!(pos_world_opt < pos_free_group && pos_free_group < pos_free_opt);
}
