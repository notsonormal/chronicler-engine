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
use crate::support::http_fixtures::story_of_game;
use crate::support::http_requests::{
    assert_answers_nothing, fetch_answer, fetch_body, post_action, post_card_form, form_encode,
    post_form, response_body, wait_settled,
};

/// The copy request of the dialog: an empty `source_world_key` names a Free Persona.
async fn post_persona_copy(
    app: &axum::Router,
    source_world_key: &str,
    source_key: &str,
    target_value: &str,
) -> axum::response::Response<axum::body::Body> {
    let uri = if source_world_key.is_empty() {
        format!("/personas/{source_key}/copy")
    } else {
        format!("/worlds/{source_world_key}/personas/{source_key}/copy")
    };
    post_form(app, &uri, &form_encode(&[("target", target_value)])).await
}

/// The dialog value of a target: a World key, or `free` for the Free Personas.
fn copy_target_value(target_world_key: &str) -> String {
    match target_world_key {
        "free" => "free".to_string(),
        world_key => format!("world:{world_key}"),
    }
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
    let world_resp = post_card_form(&app, "/worlds/redmist_estate/personas", &world_body).await;
    assert_answers_nothing(world_resp).await;

    let free_body = form_encode(&[("key", "nomad_kai"), ("name", "  Nomad Kai  ")]);
    let free_resp = post_card_form(&app, "/personas", &free_body).await;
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
            let resp = post_card_form(&app, endpoint, &body).await;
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
            let resp = post_card_form(&app, endpoint, &body).await;
            assert_eq!(
                resp.status(),
                StatusCode::BAD_REQUEST,
                "{endpoint}: bad key {bad_key:?}"
            );
        }
    }

    let dup_free_key = post_card_form(
        &app,
        "/worlds/test/personas",
        &form_encode(&[("key", "test_player"), ("name", "Fresh World Persona")]),
    )
    .await;
    assert_eq!(dup_free_key.status(), StatusCode::BAD_REQUEST);

    let dup_world_key = post_card_form(
        &app,
        "/personas",
        &form_encode(&[("key", "test_resident"), ("name", "Fresh Free Persona")]),
    )
    .await;
    assert_eq!(dup_world_key.status(), StatusCode::BAD_REQUEST);

    let deleted_key_resp = post_card_form(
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

    let dup_world_name = post_card_form(
        &app,
        "/worlds/test/personas",
        &form_encode(&[("key", "other_key"), ("name", "  test resident  ")]),
    )
    .await;
    assert_eq!(dup_world_name.status(), StatusCode::BAD_REQUEST);

    let dup_free_name = post_card_form(
        &app,
        "/personas",
        &form_encode(&[("key", "other_free_key"), ("name", "  TEST PLAYER  ")]),
    )
    .await;
    assert_eq!(dup_free_name.status(), StatusCode::BAD_REQUEST);

    assert_eq!(personas_via_app(&state).len(), count_before);

    let shared_in_other_world = post_card_form(
        &app,
        "/worlds/second_world/personas",
        &form_encode(&[("key", "other_resident"), ("name", "Test Resident")]),
    )
    .await;
    assert_answers_nothing(shared_in_other_world).await;

    let shared_in_free = post_card_form(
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
    let edit_resp = post_card_form(&app, "/personas/test_player", &edit_body).await;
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

    let dup_resp = post_card_form(
        &app,
        "/personas/test_player",
        &form_encode(&[("name", "  wanderer  ")]),
    )
    .await;
    assert_eq!(dup_resp.status(), StatusCode::BAD_REQUEST);
    let dup_body = response_body(dup_resp).await;
    assert!(
        dup_body.contains("already exists among Free Personas"),
        "the clash names the place: {dup_body}"
    );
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
        post_card_form(&app, "/worlds/test/personas/local_guide", &world_edit_body).await;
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

    let world_dup_resp = post_card_form(
        &app,
        "/worlds/test/personas/local_guide",
        &form_encode(&[("name", "  gate warden  ")]),
    )
    .await;
    assert_eq!(world_dup_resp.status(), StatusCode::BAD_REQUEST);
    let world_dup_body = response_body(world_dup_resp).await;
    assert!(
        world_dup_body.contains("already exists in Test World"),
        "the clash names the World: {world_dup_body}"
    );
    let world_after_dup = personas_via_app(&state)
        .into_iter()
        .find(|p| p.card.key == "local_guide")
        .unwrap();
    assert_eq!(world_after_dup.card.sheet.name, "Senior Guide");

    // A Free Persona keyed `copy` is edited at /personas/copy, beside the copy routes
    // /personas/:key/copy.
    storage
        .seed_persona("copy", None, &persona_card("copy", "Copycat"))
        .unwrap();
    let copy_key_resp = post_card_form(
        &app,
        "/personas/copy",
        &form_encode(&[("name", "  Copycat Prime  ")]),
    )
    .await;
    assert_answers_nothing(copy_key_resp).await;
    let copy_keyed = personas_via_app(&state)
        .into_iter()
        .find(|p| p.card.key == "copy")
        .unwrap();
    assert_eq!(copy_keyed.card.sheet.name, "Copycat Prime");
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

    assert_answers_nothing(
        post_form(&app, "/worlds/redmist_estate/personas/julian/delete", "").await,
    )
    .await;
    assert_answers_nothing(post_form(&app, "/personas/wanderer/delete", "").await).await;
    assert!(personas_via_app(&state).is_empty());

    let reuse_world = post_card_form(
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

    let reuse_free = post_card_form(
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
        let resp = if uri.ends_with("/delete") {
            post_form(&app, uri, &body_str).await
        } else {
            post_card_form(&app, uri, &body_str).await
        };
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
        post_card_form(
            &app,
            "/worlds/second_world/personas",
            &form_encode(&[("key", "lady_evelyn_world"), ("name", "Lady Evelyn")]),
        )
        .await,
    )
    .await;
    assert_answers_nothing(
        post_card_form(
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

// [docs/specs/personas.md] SCENARIO: 53.12
#[tokio::test]
async fn test_persona_copy_allowed_targets_key_rules_and_running_game_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let source_id = storage
        .seed_world(
            &WorldCard {
                key: "source_world".to_string(),
                name: "Source World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();
    storage
        .seed_world(
            &WorldCard {
                key: "target_world".to_string(),
                name: "Target World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();
    storage
        .seed_world(
            &WorldCard {
                key: "third_world".to_string(),
                name: "Third World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();

    let mut julian = persona_card("julian", "Julian");
    julian.sheet.description = "The reluctant heir.".to_string();
    julian.sheet.personality = "Reserved and observant.".to_string();
    julian.sheet.scenario = "Arriving at the estate.".to_string();
    julian.sheet.example_dialogue = "I did not expect you.".to_string();
    julian.sheet.secrets = "Knows the will was changed.".to_string();
    julian.sheet.profile_image = Some("tests/data/images/test_headshot_1.png".to_string());
    julian.sheet.headshot_image = Some("tests/data/images/test_headshot_2.png".to_string());
    julian.inventory = vec!["brass key".to_string(), "folded letter".to_string()];
    storage
        .seed_persona("julian", Some(source_id), &julian)
        .unwrap();

    let mut wanderer = persona_card("wanderer", "Wanderer");
    wanderer.sheet.description = "A traveler between towns.".to_string();
    wanderer.sheet.personality = "Easygoing.".to_string();
    wanderer.sheet.scenario = "Resting at a crossroads.".to_string();
    wanderer.sheet.example_dialogue = "Which road leads north?".to_string();
    wanderer.sheet.secrets = "Carries a map.".to_string();
    wanderer.sheet.profile_image = Some("tests/data/images/test_headshot_2.png".to_string());
    wanderer.sheet.headshot_image = Some("tests/data/images/test_headshot_2.png".to_string());
    wanderer.inventory = vec!["compass".to_string()];
    storage.seed_persona("wanderer", None, &wanderer).unwrap();
    storage
        .seed_persona("julian_2", None, &persona_card("julian_2", "Julian Two"))
        .unwrap();
    storage
        .record_deleted_seed(DeletedSeedKey::Persona("julian_3"))
        .unwrap();

    let game_id = seed_game_row(
        &storage,
        &test_new_game("Source World", "source_world", "julian", "Heir Play"),
    );
    let game_before = storage.get_game(game_id.0).unwrap().unwrap();
    let story_before = story_of_game(&state, game_id);

    let (world_dialog_status, world_dialog) =
        fetch_answer(&app, "/fragment/worlds/source_world/personas/julian/copy").await;
    assert_eq!(world_dialog_status, StatusCode::OK);
    assert!(world_dialog.contains(r#"hx-post="/worlds/source_world/personas/julian/copy""#));
    let world_targets = options_of_select(&world_dialog, "copy-target");
    let world_values: Vec<&str> = world_targets
        .iter()
        .map(|option| option.value.as_str())
        .collect();
    assert_eq!(
        world_values,
        vec!["world:target_world", "world:third_world", "free"]
    );
    let world_labels: Vec<&str> = world_targets
        .iter()
        .map(|option| option.label.as_str())
        .collect();
    assert_eq!(
        world_labels,
        vec!["Target World", "Third World", "Free Personas"]
    );

    let (free_dialog_status, free_dialog) =
        fetch_answer(&app, "/fragment/personas/wanderer/copy").await;
    assert!(free_dialog.contains(r#"hx-post="/personas/wanderer/copy""#));
    assert_eq!(free_dialog_status, StatusCode::OK);
    let free_targets = options_of_select(&free_dialog, "copy-target");
    let free_values: Vec<&str> = free_targets
        .iter()
        .map(|option| option.value.as_str())
        .collect();
    assert_eq!(
        free_values,
        vec![
            "world:source_world",
            "world:target_world",
            "world:third_world"
        ]
    );
    assert!(
        free_targets
            .iter()
            .all(|option| option.label != "Free Personas"),
        "Free Persona copy must not offer Free Personas as target: {free_dialog}"
    );

    let cases = [
        (
            "source_world",
            "julian",
            "target_world",
            "julian_4",
            Some("target_world"),
            "world:target_world:persona:julian_4",
            "/fragment/worlds/target_world/personas/julian_4/edit",
            &julian,
        ),
        (
            "source_world",
            "julian",
            "free",
            "julian_5",
            None,
            "free:persona:julian_5",
            "/fragment/personas/julian_5/edit",
            &julian,
        ),
        (
            "",
            "wanderer",
            "target_world",
            "wanderer_2",
            Some("target_world"),
            "world:target_world:persona:wanderer_2",
            "/fragment/worlds/target_world/personas/wanderer_2/edit",
            &wanderer,
        ),
        (
            "",
            "wanderer",
            "third_world",
            "wanderer_3",
            Some("third_world"),
            "world:third_world:persona:wanderer_3",
            "/fragment/worlds/third_world/personas/wanderer_3/edit",
            &wanderer,
        ),
    ];

    for (
        source_world_key,
        source_key,
        target_world_key,
        expected_key,
        expected_world,
        expected_selection,
        expected_edit,
        source_card,
    ) in cases
    {
        let resp = post_persona_copy(
            &app,
            source_world_key,
            source_key,
            &copy_target_value(target_world_key),
        )
        .await;
        assert_eq!(
            resp.status(),
            StatusCode::OK,
            "{source_world_key}/{source_key} -> {target_world_key}"
        );
        assert_eq!(
            resp.headers()
                .get("x-chronicler-copy-selection")
                .and_then(|value| value.to_str().ok()),
            Some(expected_selection)
        );
        assert_eq!(
            resp.headers()
                .get("x-chronicler-copy-edit")
                .and_then(|value| value.to_str().ok()),
            Some(expected_edit)
        );
        assert_answers_nothing(resp).await;

        let copy = storage
            .get_persona(expected_key)
            .unwrap()
            .expect("the copied Persona must be stored");
        assert_eq!(copy.world_key.as_deref(), expected_world);
        let mut expected_card = source_card.clone();
        expected_card.key = expected_key.to_string();
        assert_eq!(copy.card, expected_card);
        let edit_html = fetch_body(&app, expected_edit).await;
        assert!(edit_html.contains("readonly"));
        assert!(edit_html.contains(expected_key));
        assert!(edit_html.contains(&source_card.sheet.name));
    }

    assert_eq!(
        storage.get_persona("julian").unwrap().unwrap(),
        Persona {
            card: julian,
            world_key: Some("source_world".to_string()),
        },
        "source World Persona stays"
    );
    assert_eq!(
        storage.get_persona("wanderer").unwrap().unwrap(),
        Persona {
            card: wanderer,
            world_key: None,
        },
        "source Free Persona stays"
    );
    assert_eq!(
        storage.get_game(game_id.0).unwrap().unwrap(),
        game_before,
        "a copy changes nothing for a running Game row"
    );
    assert_eq!(
        story_of_game(&state, game_id),
        story_before,
        "a copy writes nothing to a running Game story"
    );
}

// [docs/specs/personas.md] SCENARIO: 53.13
#[tokio::test]
async fn test_persona_copy_refuses_own_place_clashes_missing_records_and_invalid_source_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let source_id = storage
        .seed_world(
            &WorldCard {
                key: "source_world".to_string(),
                name: "Source World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();
    let clash_id = storage
        .seed_world(
            &WorldCard {
                key: "clash_world".to_string(),
                name: "Target Clash World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();
    storage
        .seed_world(
            &WorldCard {
                key: "other_world".to_string(),
                name: "Other World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();
    storage
        .seed_world(
            &WorldCard {
                key: "gone_world".to_string(),
                name: "Gone World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();

    for (key, name, world_id) in [
        ("julian", "Julian", Some(source_id)),
        ("local", "Free Name", Some(source_id)),
        ("broken", "   ", Some(source_id)),
        ("gone_persona", "Gone Persona", Some(source_id)),
        ("resident", "Julian", Some(clash_id)),
        ("free_existing", "Free Name", None),
        ("wanderer", "Wanderer", None),
        ("broken_free", "", None),
        ("gone_free", "Gone Free", None),
    ] {
        storage
            .seed_persona(key, world_id, &persona_card(key, name))
            .unwrap();
    }
    assert!(
        storage
            .delete_persona(Some(source_id), "gone_persona")
            .unwrap()
    );
    assert!(storage.delete_persona(None, "gone_free").unwrap());
    storage.delete_world("gone_world").unwrap();

    let before = personas_via_app(&state);

    for (uri, expected) in [
        (
            "/fragment/worlds/source_world/personas/missing/copy",
            "missing",
        ),
        (
            "/fragment/worlds/source_world/personas/gone_persona/copy",
            "gone_persona",
        ),
        ("/fragment/personas/gone_free/copy", "gone_free"),
        (
            "/fragment/worlds/no_such_world/personas/julian/copy",
            "no_such_world",
        ),
    ] {
        let (status, body) = fetch_answer(&app, uri).await;
        assert_eq!(status, StatusCode::NOT_FOUND, "{uri}");
        assert!(body.contains(expected), "{uri}: {body}");
    }

    for (source_world_key, source_key, target_world_key, expected_status, expected_text) in [
        (
            "source_world",
            "julian",
            "source_world",
            StatusCode::BAD_REQUEST,
            "own place",
        ),
        ("", "wanderer", "free", StatusCode::BAD_REQUEST, "own place"),
        (
            "source_world",
            "julian",
            "clash_world",
            StatusCode::BAD_REQUEST,
            "Target Clash World",
        ),
        (
            "source_world",
            "local",
            "free",
            StatusCode::BAD_REQUEST,
            "Free Personas",
        ),
        (
            "source_world",
            "broken",
            "other_world",
            StatusCode::BAD_REQUEST,
            "Name cannot be empty",
        ),
        (
            "",
            "broken_free",
            "other_world",
            StatusCode::BAD_REQUEST,
            "Name cannot be empty",
        ),
        (
            "no_such_world",
            "julian",
            "other_world",
            StatusCode::NOT_FOUND,
            "no_such_world",
        ),
        (
            "source_world",
            "missing",
            "other_world",
            StatusCode::NOT_FOUND,
            "missing",
        ),
        (
            "source_world",
            "gone_persona",
            "other_world",
            StatusCode::NOT_FOUND,
            "gone_persona",
        ),
        (
            "",
            "no_such_free",
            "other_world",
            StatusCode::NOT_FOUND,
            "no_such_free",
        ),
        (
            "",
            "gone_free",
            "other_world",
            StatusCode::NOT_FOUND,
            "gone_free",
        ),
        (
            "",
            "wanderer",
            "no_such_target",
            StatusCode::NOT_FOUND,
            "no_such_target",
        ),
        (
            "",
            "wanderer",
            "gone_world",
            StatusCode::NOT_FOUND,
            "gone_world",
        ),
    ] {
        let resp = post_persona_copy(
            &app,
            source_world_key,
            source_key,
            &copy_target_value(target_world_key),
        )
        .await;
        assert_eq!(
            resp.status(),
            expected_status,
            "{source_world_key}/{source_key} -> {target_world_key}"
        );
        let body = response_body(resp).await;
        assert!(
            body.contains(expected_text),
            "{source_world_key}/{source_key} -> {target_world_key} should contain {expected_text:?}: {body}"
        );
        if source_key == "julian" && target_world_key == "clash_world" {
            assert!(
                body.contains("Julian"),
                "clash should name the Persona: {body}"
            );
        }
        if source_key == "local" && target_world_key == "free" {
            assert!(
                body.contains("Free Name"),
                "clash should name the Persona: {body}"
            );
        }
    }

    assert_eq!(
        personas_via_app(&state),
        before,
        "refused copies must write nothing"
    );
    assert!(
        storage
            .list_personas()
            .unwrap()
            .iter()
            .all(|persona| persona.world_key.as_deref() != Some("other_world"))
    );
}

// [docs/specs/personas.md] SCENARIO: 53.14
#[tokio::test]
async fn test_persona_copy_dialog_in_one_world_offers_non_empty_free_target_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let world_id = storage
        .seed_world(
            &WorldCard {
                key: "lone_world".to_string(),
                name: "Lone World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();
    storage
        .seed_persona("julian", Some(world_id), &persona_card("julian", "Julian"))
        .unwrap();

    let (status, dialog) =
        fetch_answer(&app, "/fragment/worlds/lone_world/personas/julian/copy").await;
    assert_eq!(status, StatusCode::OK);
    let targets = options_of_select(&dialog, "copy-target");
    assert_eq!(
        targets.len(),
        1,
        "one World offers only Free Personas: {dialog}"
    );
    assert_eq!(targets[0].label, "Free Personas");
    assert!(
        !targets[0].value.is_empty(),
        "the only option of the required select must be submittable: {dialog}"
    );

    let resp = post_persona_copy(&app, "lone_world", "julian", &targets[0].value).await;
    assert_eq!(resp.status(), StatusCode::OK);
    assert_eq!(
        resp.headers()
            .get("x-chronicler-copy-selection")
            .and_then(|value| value.to_str().ok()),
        Some("free:persona:julian_2")
    );
    assert_eq!(
        resp.headers()
            .get("x-chronicler-copy-edit")
            .and_then(|value| value.to_str().ok()),
        Some("/fragment/personas/julian_2/edit")
    );
    assert_answers_nothing(resp).await;
    let copy = storage
        .get_persona("julian_2")
        .unwrap()
        .expect("the copied Persona must be stored");
    assert_eq!(copy.world_key, None);
}
