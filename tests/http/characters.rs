use std::path::PathBuf;
use std::sync::Arc;

use axum::http::StatusCode;
use sha2::{Digest, Sha256};

use chronicler_engine::adapters::driven::storage::DeletedSeedKey;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::character::{CharacterCard, Relationship};
use chronicler_engine::domain::model::trigger::{
    ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement,
};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    empty_sqlite_storage, seed_game_row, test_new_game, ScriptedModel, TestAppBuilder,
    TestCharacter, TestDataBuilder, TestMap, TestPersona,
};

use crate::support::html_select::options_of_select;
use crate::support::http_fixtures::story_of_game;
use crate::support::http_requests::{
    assert_answers_nothing, fetch_answer, fetch_body, post_action, post_card_form, post_form,
    post_multipart, post_on_last_message, response_body, wait_settled, Part,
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

fn world_characters(
    storage: &chronicler_engine::adapters::driven::storage::Storage,
    world_key: &str,
) -> Vec<CharacterCard> {
    let world = storage
        .get_world(world_key)
        .unwrap()
        .expect("world should exist");
    storage.list_characters(world.world_id).unwrap()
}

fn redmist_app_with_games(
    game_count: usize,
) -> (
    axum::Router,
    Arc<chronicler_engine::adapters::driven::storage::Storage>,
) {
    let storage = Arc::new(empty_sqlite_storage());
    let mut gabriella = TestCharacter::named("gabriella", "Gabriella");
    gabriella.relationships = vec![Relationship {
        with: "ghost_char".to_string(),
        static_text: "Old acquaintance.".to_string(),
    }];
    let mut carla = TestCharacter::named("carla", "Carla");
    carla.relationships = vec![Relationship {
        with: "gabriella".to_string(),
        static_text: "Older sister.".to_string(),
    }];
    let louise = TestCharacter::named("louise", "Louise");

    let trigger = Trigger {
        key: "gabriella_introduction".to_string(),
        character_id: Some("gabriella".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Gabriella Introduction".to_string(),
            narration_prompt: "Gabriella greets you.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: Default::default(),
    };

    let data = TestDataBuilder::default_test()
        .world(WorldCard {
            key: "redmist_estate".to_string(),
            name: "Redmist Estate".to_string(),
            triggers: vec![trigger],
            ..Default::default()
        })
        .map(TestMap::single_room("room_1"))
        .characters(vec![gabriella, carla, louise])
        .build();

    let (app, state) = TestAppBuilder::default_test()
        .data(data.clone())
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .seed_dirs(vec![PathBuf::from("tests/data")])
        .build_with_state();

    let world_id = storage.seed_world(&data.world, &data.map).unwrap();
    for ch in &data.characters {
        storage.seed_character(world_id, ch).unwrap();
    }
    storage
        .seed_persona(&data.persona.key, None, &data.persona)
        .unwrap();
    for i in 0..game_count {
        seed_game_row(
            &storage,
            &test_new_game(
                "Redmist Estate",
                "redmist_estate",
                &data.persona.key,
                &format!("Game {}", i + 1),
            ),
        );
    }
    drop(state);
    (app, storage)
}

// [docs/specs/characters.md] SCENARIO: 51.1
#[tokio::test]
async fn test_creating_character_saves_fields_trims_name_and_drops_blanks_http() {
    let (app, storage) = redmist_app_with_games(0);

    let body = form_encode(&[
        ("id", "elara_vance"),
        ("name", "  Elara Vance  "),
        ("description", "Archivist of the cellar."),
        ("personality", "Curious and cautious."),
        ("scenario", "Studying ledgers by candlelight."),
        ("example_dialogue", "Look closely at the ink."),
        ("secrets", "Knows where the key is."),
        ("headshot_image", "data/images/gabriella_headshot.png"),
        ("profile_image", "tests/data/images/test_headshot_1.png"),
        ("inventory", "\n  silver ring \n\n  lantern  \n"),
        (
            "relationships_json",
            r#"[{"with":"","static":""},{"with":"gabriella","static":"  Confidante.  "}]"#,
        ),
    ]);
    let resp = post_card_form(&app, "/worlds/redmist_estate/characters", &body).await;
    assert_answers_nothing(resp).await;

    let chars = world_characters(&storage, "redmist_estate");
    let created = chars
        .iter()
        .find(|c| c.id == "elara_vance")
        .expect("created Character must be stored");
    assert_eq!(created.sheet.name, "Elara Vance");
    assert_eq!(created.sheet.description, "Archivist of the cellar.");
    assert_eq!(created.sheet.personality, "Curious and cautious.");
    assert_eq!(created.sheet.scenario, "Studying ledgers by candlelight.");
    assert_eq!(created.sheet.example_dialogue, "Look closely at the ink.");
    assert_eq!(created.sheet.secrets, "Knows where the key is.");
    assert_eq!(
        created.sheet.headshot_image.as_deref(),
        Some("data/images/gabriella_headshot.png")
    );
    assert_eq!(
        created.sheet.profile_image.as_deref(),
        Some("tests/data/images/test_headshot_1.png")
    );
    assert_eq!(created.inventory, vec!["silver ring", "lantern"]);
    assert_eq!(
        created.relationships,
        vec![Relationship {
            with: "gabriella".to_string(),
            static_text: "Confidante.".to_string(),
        }]
    );
}

// [docs/specs/characters.md] SCENARIO: 51.2
#[tokio::test]
async fn test_creating_character_refuses_blank_names_bad_keys_duplicates_and_deleted_keys_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage
        .record_deleted_seed(DeletedSeedKey::Character {
            world_key: "test",
            character_key: "removed_seed",
        })
        .unwrap();

    for bad_name in ["", "   \n\t  "] {
        let body = form_encode(&[("id", "valid_key"), ("name", bad_name)]);
        let resp = post_card_form(&app, "/worlds/test/characters", &body).await;
        assert_eq!(resp.status(), StatusCode::BAD_REQUEST);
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
        let body = form_encode(&[("id", bad_key), ("name", "Unique Name")]);
        let resp = post_card_form(&app, "/worlds/test/characters", &body).await;
        assert_eq!(
            resp.status(),
            StatusCode::BAD_REQUEST,
            "key {bad_key:?} must be refused"
        );
    }

    for dup_name in ["Test Character", "  test character  ", "TEST CHARACTER"] {
        let body = form_encode(&[("id", "another_key"), ("name", dup_name)]);
        let resp = post_card_form(&app, "/worlds/test/characters", &body).await;
        assert_eq!(
            resp.status(),
            StatusCode::BAD_REQUEST,
            "duplicate name {dup_name:?} must be refused"
        );
    }

    for taken_key in ["character_1", "removed_seed"] {
        let body = form_encode(&[("id", taken_key), ("name", "Fresh Name")]);
        let resp = post_card_form(&app, "/worlds/test/characters", &body).await;
        assert_eq!(
            resp.status(),
            StatusCode::BAD_REQUEST,
            "taken or deleted key {taken_key:?} must be refused"
        );
        if taken_key == "removed_seed" {
            let body = response_body(resp).await;
            assert!(
                body.contains(
                    "Character key &#x27;removed_seed&#x27; was deleted and cannot be reused"
                ),
                "unexpected body: {body}"
            );
        }
    }

    assert_eq!(world_characters(&storage, "test").len(), 1);
}

// [docs/specs/characters.md] SCENARIO: 51.3
#[tokio::test]
async fn test_editing_character_saves_updates_keeps_key_and_preserves_missing_relationship_http() {
    let (app, storage) = redmist_app_with_games(0);

    let body = form_encode(&[
        ("id", "hijack_key"),
        ("name", "  Gabriella Updated  "),
        ("description", "New description."),
        ("personality", "New personality."),
        ("scenario", "New scenario."),
        ("example_dialogue", "New line."),
        ("secrets", "New secret."),
        ("inventory", "compass\n\nskeleton key"),
        (
            "relationships_json",
            r#"[{"with":"ghost_char","static":"Old acquaintance."}]"#,
        ),
    ]);
    let resp = post_card_form(&app, "/worlds/redmist_estate/characters/gabriella", &body).await;
    assert_answers_nothing(resp).await;

    let chars = world_characters(&storage, "redmist_estate");
    assert!(chars.iter().all(|c| c.id != "hijack_key"));
    let updated = chars
        .iter()
        .find(|c| c.id == "gabriella")
        .expect("gabriella keeps original key");
    assert_eq!(updated.sheet.name, "Gabriella Updated");
    assert_eq!(updated.sheet.secrets, "New secret.");
    assert_eq!(updated.inventory, vec!["compass", "skeleton key"]);
    assert_eq!(
        updated.relationships,
        vec![Relationship {
            with: "ghost_char".to_string(),
            static_text: "Old acquaintance.".to_string(),
        }]
    );

    let dup_body = form_encode(&[("name", " carla ")]);
    let dup_resp = post_card_form(
        &app,
        "/worlds/redmist_estate/characters/gabriella",
        &dup_body,
    )
    .await;
    assert_eq!(dup_resp.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        world_characters(&storage, "redmist_estate")
            .iter()
            .find(|c| c.id == "gabriella")
            .unwrap()
            .sheet
            .name,
        "Gabriella Updated"
    );
}

// [docs/specs/characters.md] SCENARIO: 51.4
#[tokio::test]
async fn test_relationship_rules_and_malformed_json_refuse_with_400_http() {
    let (app, storage) = redmist_app_with_games(0);
    let before = world_characters(&storage, "redmist_estate");

    let cases = [
        (
            "self relationship",
            r#"[{"with":"gabriella","static":"Knows herself"}]"#,
        ),
        (
            "duplicate target",
            r#"[{"with":"carla","static":"Sister"},{"with":"carla","static":"Second row"}]"#,
        ),
        (
            "blank static text",
            r#"[{"with":"carla","static":"   \t "}]"#,
        ),
        (
            "blank target with text",
            r#"[{"with":"","static":"Unnamed acquaintance"}]"#,
        ),
        ("malformed json", "{not-json"),
        ("wrong json shape", r#"[{"with":123,"static":"bad"}]"#),
    ];

    for (label, rel_json) in cases {
        let body = form_encode(&[("name", "Gabriella"), ("relationships_json", rel_json)]);
        let resp = post_card_form(&app, "/worlds/redmist_estate/characters/gabriella", &body).await;
        assert_eq!(
            resp.status(),
            StatusCode::BAD_REQUEST,
            "{label} must answer 400"
        );
    }

    assert_eq!(world_characters(&storage, "redmist_estate"), before);
}

// [docs/specs/characters.md] SCENARIO: 51.5
#[tokio::test]
async fn test_character_forms_show_plain_text_triggers_and_seed_images_http() {
    let (app, _storage) = redmist_app_with_games(0);

    let edit_html = fetch_body(
        &app,
        "/fragment/worlds/redmist_estate/characters/gabriella/edit",
    )
    .await;
    assert!(edit_html.contains("readonly"), "key is read-only on edit");
    assert!(
        edit_html.contains("ghost_char") && edit_html.contains("is not in this World"),
        "missing-Character relationship is flagged in the form"
    );
    assert!(edit_html.contains("Gabriella Introduction"));
    assert!(edit_html.contains("Edit them in the World's Triggers group."));
    assert!(
        !edit_html.contains(r#"data-worlds-sel="world:redmist_estate:trigger"#),
        "editor Triggers tab shows plain text without links"
    );
    assert!(
        edit_html.contains("data/images/death_flag/"),
        "seed image picker includes subfolders under data/images/: {edit_html}"
    );
    assert!(
        edit_html.contains("tests/data/images/test_headshot_1.png"),
        "seed image picker includes --seed-dir images/: {edit_html}"
    );

    let new_html = fetch_body(&app, "/fragment/worlds/redmist_estate/characters/new").await;
    assert!(new_html.contains("data-autokey"));
    assert!(new_html.contains("Save this Character first."));
}

// [docs/specs/characters.md] SCENARIO: 51.6
#[tokio::test]
async fn test_delete_confirmation_states_games_triggers_and_relationships_http() {
    let (app, _storage) = redmist_app_with_games(2);

    let gabriella_confirm = fetch_body(
        &app,
        "/fragment/worlds/redmist_estate/characters/gabriella/delete",
    )
    .await;
    assert!(gabriella_confirm.contains("2 Games"));
    assert!(gabriella_confirm.contains("Gabriella Introduction"));
    assert!(gabriella_confirm.contains("Carla"));

    let louise_confirm = fetch_body(
        &app,
        "/fragment/worlds/redmist_estate/characters/louise/delete",
    )
    .await;
    assert!(louise_confirm.contains("2 Games"));
    assert!(louise_confirm.contains("Nothing else names this Character."));
}

// [docs/specs/characters.md] SCENARIO: 51.7
#[tokio::test]
async fn test_deleting_character_keeps_games_triggers_relationships_and_blocks_reuse_http() {
    let (app, storage) = redmist_app_with_games(1);

    let delete_body = form_encode(&[("name", "Gabriella")]);
    let resp = post_form(
        &app,
        "/worlds/redmist_estate/characters/gabriella/delete",
        &delete_body,
    )
    .await;
    assert_answers_nothing(resp).await;

    let chars = world_characters(&storage, "redmist_estate");
    assert!(chars.iter().all(|c| c.id != "gabriella"));
    let carla = chars.iter().find(|c| c.id == "carla").unwrap();
    assert_eq!(carla.relationships.len(), 1);
    assert_eq!(carla.relationships[0].with, "gabriella");

    assert_eq!(storage.list_games().unwrap().len(), 1);
    let world = storage.get_world("redmist_estate").unwrap().unwrap();
    assert_eq!(world.world_card.triggers.len(), 1);
    assert_eq!(
        world.world_card.triggers[0].character_id.as_deref(),
        Some("gabriella")
    );

    let reuse_body = form_encode(&[("id", "gabriella"), ("name", "Gabriella Reborn")]);
    let reuse_resp = post_card_form(&app, "/worlds/redmist_estate/characters", &reuse_body).await;
    assert_eq!(reuse_resp.status(), StatusCode::BAD_REQUEST);
    let reuse_body = response_body(reuse_resp).await;
    assert!(
        reuse_body.contains("Character key &#x27;gabriella&#x27; was deleted and cannot be reused"),
        "unexpected body: {reuse_body}"
    );
}

// [docs/specs/characters.md] SCENARIO: 51.8
#[tokio::test]
async fn test_missing_character_or_world_answers_404_with_name_http() {
    let (app, _storage) = redmist_app_with_games(0);

    let del_resp = post_form(
        &app,
        "/worlds/redmist_estate/characters/gabriella/delete",
        &form_encode(&[("name", "Gabriella")]),
    )
    .await;
    assert_answers_nothing(del_resp).await;

    let (edit_get_status, edit_get_body) = fetch_answer(
        &app,
        "/fragment/worlds/redmist_estate/characters/gabriella/edit",
    )
    .await;
    assert_eq!(edit_get_status, StatusCode::NOT_FOUND);
    assert!(edit_get_body.contains("gabriella"));

    let (del_get_status, del_get_body) = fetch_answer(
        &app,
        "/fragment/worlds/redmist_estate/characters/gabriella/delete",
    )
    .await;
    assert_eq!(del_get_status, StatusCode::NOT_FOUND);
    assert!(del_get_body.contains("gabriella"));

    let edit_post_resp = post_card_form(
        &app,
        "/worlds/redmist_estate/characters/gabriella",
        &form_encode(&[("name", "Gabriella")]),
    )
    .await;
    assert_eq!(edit_post_resp.status(), StatusCode::NOT_FOUND);
    assert!(response_body(edit_post_resp).await.contains("Gabriella"));

    let del_post_resp = post_form(
        &app,
        "/worlds/redmist_estate/characters/gabriella/delete",
        &form_encode(&[("name", "Gabriella")]),
    )
    .await;
    assert_eq!(del_post_resp.status(), StatusCode::NOT_FOUND);
    assert!(response_body(del_post_resp).await.contains("Gabriella"));

    for get_uri in [
        "/fragment/worlds/no_such_world/characters/new",
        "/fragment/worlds/no_such_world/characters/carla/edit",
        "/fragment/worlds/no_such_world/characters/carla/delete",
    ] {
        let (status, body) = fetch_answer(&app, get_uri).await;
        assert_eq!(status, StatusCode::NOT_FOUND);
        assert!(body.contains("no_such_world"));
    }

    let create_missing_world = post_card_form(
        &app,
        "/worlds/no_such_world/characters",
        &form_encode(&[("id", "a"), ("name", "Alpha")]),
    )
    .await;
    assert_eq!(create_missing_world.status(), StatusCode::NOT_FOUND);
    let create_missing_body = response_body(create_missing_world).await;
    assert!(create_missing_body.contains("no_such_world") && create_missing_body.contains("Alpha"));

    let update_missing_world = post_card_form(
        &app,
        "/worlds/no_such_world/characters/carla",
        &form_encode(&[("name", "Carla")]),
    )
    .await;
    assert_eq!(update_missing_world.status(), StatusCode::NOT_FOUND);
    let update_missing_body = response_body(update_missing_world).await;
    assert!(update_missing_body.contains("no_such_world") && update_missing_body.contains("Carla"));

    let delete_missing_world = post_form(
        &app,
        "/worlds/no_such_world/characters/carla/delete",
        &form_encode(&[("name", "Carla")]),
    )
    .await;
    assert_eq!(delete_missing_world.status(), StatusCode::NOT_FOUND);
    let delete_missing_body = response_body(delete_missing_world).await;
    assert!(delete_missing_body.contains("no_such_world") && delete_missing_body.contains("Carla"));
}

// [docs/specs/characters.md] SCENARIO: 51.9
#[tokio::test]
async fn test_character_edit_reaches_next_narrator_and_retry_prompts_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("She adjusts her spectacles.")
            .turn("She checks the cipher again."),
    );
    let (app, state) = TestAppBuilder::default_test()
        .model(Arc::clone(&model))
        .build_with_state();

    let first_edit_body = form_encode(&[
        ("name", "Test Character Edited"),
        ("description", "FIRST_EDIT_DESC_MARKER"),
        ("personality", "razor_witted_archivist"),
        ("scenario", "Waiting beside the hearth."),
        ("example_dialogue", "Inspect the astrolabe."),
        ("secrets", "guards_the_vault_cipher"),
    ]);
    let first_edit_resp = post_card_form(
        &app,
        "/worlds/test/characters/character_1",
        &first_edit_body,
    )
    .await;
    assert_answers_nothing(first_edit_resp).await;

    let action_resp = post_action(&app, "talk to her").await;
    assert!(action_resp.status().is_success());
    assert!(wait_settled(&state, 2000).await, "action turn settles");

    let retry_edit_body = form_encode(&[
        ("name", "Test Character Edited"),
        ("description", "RETRY_EDIT_DESC_MARKER"),
        ("personality", "patient_scholar_retry"),
        ("scenario", "Waiting beside the hearth."),
        ("example_dialogue", "Inspect the astrolabe."),
        ("secrets", "guards_the_vault_cipher"),
        (
            "relationships_json",
            r#"[{"with":"missing_ally","static":"RETRY_RELATIONSHIP_MARKER"}]"#,
        ),
    ]);
    let retry_edit_resp = post_card_form(
        &app,
        "/worlds/test/characters/character_1",
        &retry_edit_body,
    )
    .await;
    assert_answers_nothing(retry_edit_resp).await;

    let retry_resp = post_on_last_message(&app, "/swipe/new").await;
    assert_eq!(retry_resp.status(), StatusCode::OK);
    assert!(wait_settled(&state, 2000).await, "retry turn settles");

    let narrator_calls: Vec<_> = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Narrator)
        .collect();
    assert_eq!(
        narrator_calls.len(),
        2,
        "expected one Action narrator call and one Retry narrator call"
    );

    let action_prompt = format!(
        "{}\n{}",
        narrator_calls[0].system_prompt(),
        narrator_calls[0].user_prompt()
    );
    for expected in [
        "Test Character Edited",
        "FIRST_EDIT_DESC_MARKER",
        "razor_witted_archivist",
        "Waiting beside the hearth.",
        "Inspect the astrolabe.",
        "guards_the_vault_cipher",
    ] {
        assert!(
            action_prompt.contains(expected),
            "action narrator prompt must contain {expected:?}: {action_prompt}"
        );
    }

    let retry_prompt = format!(
        "{}\n{}",
        narrator_calls[1].system_prompt(),
        narrator_calls[1].user_prompt()
    );
    for expected in [
        "Test Character Edited",
        "RETRY_EDIT_DESC_MARKER",
        "patient_scholar_retry",
        "RETRY_RELATIONSHIP_MARKER",
    ] {
        assert!(
            retry_prompt.contains(expected),
            "retry narrator prompt must contain {expected:?}: {retry_prompt}"
        );
    }
    for stale in ["FIRST_EDIT_DESC_MARKER", "razor_witted_archivist"] {
        assert!(
            !retry_prompt.contains(stale),
            "retry narrator prompt must drop pre-retry text {stale:?}: {retry_prompt}"
        );
    }
}

// [docs/specs/characters.md] SCENARIO: 51.15
#[tokio::test]
async fn test_character_copy_allowed_targets_key_rules_and_running_game_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let source_trigger = Trigger {
        key: "gabriella_introduction".to_string(),
        character_id: Some("gabriella".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Gabriella Introduction".to_string(),
            narration_prompt: "Gabriella greets the player.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: Default::default(),
    };
    let source_world = WorldCard {
        key: "source_keep".to_string(),
        name: "Source Keep".to_string(),
        triggers: vec![source_trigger],
        ..Default::default()
    };
    let empty_world = WorldCard {
        key: "empty_world".to_string(),
        name: "Empty World".to_string(),
        ..Default::default()
    };
    let tombstone_world = WorldCard {
        key: "tombstone_world".to_string(),
        name: "Tombstone World".to_string(),
        ..Default::default()
    };
    let crowded_world = WorldCard {
        key: "crowded_world".to_string(),
        name: "Crowded World".to_string(),
        ..Default::default()
    };
    let source_id = storage
        .seed_world(&source_world, &TestMap::single_room("room_1"))
        .unwrap();
    storage
        .seed_world(&empty_world, &TestMap::single_room("room_1"))
        .unwrap();
    storage
        .seed_world(&tombstone_world, &TestMap::single_room("room_1"))
        .unwrap();
    let crowded_id = storage
        .seed_world(&crowded_world, &TestMap::single_room("room_1"))
        .unwrap();

    let mut gabriella = TestCharacter::named("gabriella", "Gabriella");
    gabriella.sheet.description = "Widow of Bernard Redmist.".to_string();
    gabriella.sheet.personality = "Poised and sharp-eyed.".to_string();
    gabriella.sheet.scenario = "Awaits the heir in the entrance hall.".to_string();
    gabriella.sheet.example_dialogue = "Welcome home.".to_string();
    gabriella.sheet.secrets = "Knows about the ledger.".to_string();
    gabriella.sheet.profile_image = Some("tests/data/images/test_headshot_1.png".to_string());
    gabriella.sheet.headshot_image = Some("tests/data/images/test_headshot_2.png".to_string());
    gabriella.inventory = vec!["pearl brooch".to_string(), "silver key".to_string()];
    gabriella.relationships = vec![Relationship {
        with: "ghost_ally".to_string(),
        static_text: "Old friend from London.".to_string(),
    }];
    storage.seed_character(source_id, &gabriella).unwrap();
    let source_before = gabriella.clone();

    for (key, name) in [
        ("gabriella", "Resident One"),
        ("gabriella_2", "Resident Two"),
    ] {
        storage
            .seed_character(crowded_id, &TestCharacter::named(key, name))
            .unwrap();
    }
    storage
        .record_deleted_seed(DeletedSeedKey::Character {
            world_key: "tombstone_world",
            character_key: "gabriella",
        })
        .unwrap();

    let persona = TestPersona::named("Hero");
    storage.seed_persona(&persona.key, None, &persona).unwrap();
    let game_id = seed_game_row(
        &storage,
        &test_new_game("Source Keep", "source_keep", "hero", "Source Play"),
    );
    let game_before = storage.get_game(game_id.0).unwrap().unwrap();
    let story_before = story_of_game(&state, game_id);

    let (dialog_status, dialog) = fetch_answer(
        &app,
        "/fragment/worlds/source_keep/characters/gabriella/copy",
    )
    .await;
    assert_eq!(dialog_status, StatusCode::OK);
    assert!(dialog.contains(r#"hx-post="/characters/copy""#));
    let target_options = options_of_select(&dialog, "copy-target");
    let target_values: Vec<&str> = target_options
        .iter()
        .map(|option| option.value.as_str())
        .collect();
    assert_eq!(
        target_values,
        vec!["crowded_world", "empty_world", "tombstone_world"]
    );
    assert!(
        target_options
            .iter()
            .all(|option| option.label != "Source Keep"),
        "source World must not be offered as a copy target: {dialog}"
    );

    for (target_world_key, expected_key) in [
        ("empty_world", "gabriella"),
        ("tombstone_world", "gabriella_2"),
        ("crowded_world", "gabriella_3"),
    ] {
        let resp = post_form(
            &app,
            "/characters/copy",
            &form_encode(&[
                ("source_world_key", "source_keep"),
                ("source_key", "gabriella"),
                ("target_world_key", target_world_key),
            ]),
        )
        .await;
        assert_eq!(resp.status(), StatusCode::OK, "{target_world_key}");
        let expected_selection = format!("world:{target_world_key}:character:{expected_key}");
        assert_eq!(
            resp.headers()
                .get("x-chronicler-copy-selection")
                .and_then(|value| value.to_str().ok()),
            Some(expected_selection.as_str())
        );
        let expected_edit =
            format!("/fragment/worlds/{target_world_key}/characters/{expected_key}/edit");
        assert_eq!(
            resp.headers()
                .get("x-chronicler-copy-edit")
                .and_then(|value| value.to_str().ok()),
            Some(expected_edit.as_str())
        );
        assert_answers_nothing(resp).await;

        let target_id = storage.require_world(target_world_key).unwrap().world_id;
        let copy = storage
            .get_character(target_id, expected_key)
            .unwrap()
            .expect("the copied Character must be stored");
        assert_eq!(copy.id, expected_key);
        assert_eq!(copy.sheet, source_before.sheet);
        assert_eq!(copy.inventory, source_before.inventory);
        assert_eq!(copy.relationships, source_before.relationships);
        let edit_html = fetch_body(&app, &expected_edit).await;
        assert!(edit_html.contains("readonly"));
        assert!(edit_html.contains(expected_key));
        assert!(edit_html.contains("Gabriella"));
        assert!(
            edit_html.contains("is-flagged")
                && edit_html.contains("<code>ghost_ally</code> is not in this World"),
            "copy keeps a missing-Character relationship flagged in its editor: {edit_html}"
        );
    }

    let source_after = storage
        .get_character(source_id, "gabriella")
        .unwrap()
        .unwrap();
    assert_eq!(source_after, source_before);
    for target_world_key in ["empty_world", "tombstone_world", "crowded_world"] {
        let target = storage.get_world(target_world_key).unwrap().unwrap();
        assert!(
            target.world_card.triggers.is_empty(),
            "copy must carry no Triggers into {target_world_key}"
        );
    }
    assert_eq!(
        storage
            .require_world("source_keep")
            .unwrap()
            .world_card
            .triggers
            .len(),
        1,
        "the source World keeps its Trigger"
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

// [docs/specs/characters.md] SCENARIO: 51.16
#[tokio::test]
async fn test_character_copy_refuses_own_world_content_clashes_missing_records_and_invalid_source_http()
 {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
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

    storage
        .seed_character(source_id, &TestCharacter::named("gabriella", "Gabriella"))
        .unwrap();
    storage
        .seed_character(source_id, &TestCharacter::named("gone_char", "Gone Char"))
        .unwrap();
    let mut broken = TestCharacter::named("broken_char", "Broken Char");
    broken.relationships = vec![Relationship {
        with: "broken_char".to_string(),
        static_text: "A self relationship.".to_string(),
    }];
    storage.seed_character(source_id, &broken).unwrap();
    let clash_id = storage.require_world("clash_world").unwrap().world_id;
    storage
        .seed_character(clash_id, &TestCharacter::named("resident", "Gabriella"))
        .unwrap();
    storage
        .delete_character(source_id, "source_world", "gone_char")
        .unwrap();
    storage.delete_world("gone_world").unwrap();

    let world_keys = ["source_world", "clash_world", "other_world"];
    let before: Vec<Vec<CharacterCard>> = world_keys
        .iter()
        .map(|key| world_characters(&storage, key))
        .collect();

    let own = post_form(
        &app,
        "/characters/copy",
        &form_encode(&[
            ("source_world_key", "source_world"),
            ("source_key", "gabriella"),
            ("target_world_key", "source_world"),
        ]),
    )
    .await;
    assert_eq!(own.status(), StatusCode::BAD_REQUEST);
    assert!(
        response_body(own)
            .await
            .contains("A Character cannot be copied into her own World")
    );

    let clash = post_form(
        &app,
        "/characters/copy",
        &form_encode(&[
            ("source_world_key", "source_world"),
            ("source_key", "gabriella"),
            ("target_world_key", "clash_world"),
        ]),
    )
    .await;
    assert_eq!(clash.status(), StatusCode::BAD_REQUEST);
    let clash_body = response_body(clash).await;
    assert!(
        clash_body.contains("Gabriella") && clash_body.contains("Target Clash World"),
        "name clash must name the target World: {clash_body}"
    );

    let invalid = post_form(
        &app,
        "/characters/copy",
        &form_encode(&[
            ("source_world_key", "source_world"),
            ("source_key", "broken_char"),
            ("target_world_key", "other_world"),
        ]),
    )
    .await;
    assert_eq!(invalid.status(), StatusCode::BAD_REQUEST);
    let invalid_body = response_body(invalid).await;
    assert!(
        invalid_body.contains("cannot have a relationship with herself"),
        "copy must run the create's relationship check: {invalid_body}"
    );

    for (source_world, source_key, target_world, expected_text) in [
        (
            "no_such_source",
            "gabriella",
            "other_world",
            "no_such_source",
        ),
        (
            "source_world",
            "missing_char",
            "other_world",
            "missing_char",
        ),
        ("source_world", "gone_char", "other_world", "gone_char"),
        (
            "source_world",
            "gabriella",
            "no_such_target",
            "no_such_target",
        ),
        ("source_world", "gabriella", "gone_world", "gone_world"),
    ] {
        let resp = post_form(
            &app,
            "/characters/copy",
            &form_encode(&[
                ("source_world_key", source_world),
                ("source_key", source_key),
                ("target_world_key", target_world),
            ]),
        )
        .await;
        assert_eq!(
            resp.status(),
            StatusCode::NOT_FOUND,
            "{source_world}/{source_key} -> {target_world}"
        );
        let body = response_body(resp).await;
        assert!(
            body.contains(expected_text),
            "404 should name {expected_text}: {body}"
        );
    }

    for uri in [
        "/fragment/worlds/source_world/characters/missing_char/copy",
        "/fragment/worlds/source_world/characters/gone_char/copy",
        "/fragment/worlds/no_such_source/characters/gabriella/copy",
    ] {
        let (status, body) = fetch_answer(&app, uri).await;
        assert_eq!(status, StatusCode::NOT_FOUND, "{uri}");
        assert!(
            body.contains("missing_char")
                || body.contains("gone_char")
                || body.contains("no_such_source"),
            "{uri}: {body}"
        );
    }

    let after: Vec<Vec<CharacterCard>> = world_keys
        .iter()
        .map(|key| world_characters(&storage, key))
        .collect();
    assert_eq!(after, before, "refused copies must write nothing");
    assert_eq!(world_characters(&storage, "other_world").len(), 0);
    assert_eq!(world_characters(&storage, "clash_world").len(), 1);
}

// [docs/specs/characters.md] SCENARIO: 51.17
#[tokio::test]
async fn test_character_copy_suffix_fits_key_limit_and_skips_relationship_target_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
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
    let target_id = storage
        .seed_world(
            &WorldCard {
                key: "target_world".to_string(),
                name: "Target World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("room_1"),
        )
        .unwrap();

    let ending_underscore_key = format!("{}__b", "a".repeat(61));
    let plain_long_key = "c".repeat(64);
    assert_eq!(ending_underscore_key.len(), 64);
    assert_eq!(plain_long_key.len(), 64);
    for (key, name) in [
        (ending_underscore_key.as_str(), "Long Underscore"),
        (plain_long_key.as_str(), "Long Plain"),
    ] {
        storage
            .seed_character(source_id, &TestCharacter::named(key, name))
            .unwrap();
        storage
            .seed_character(target_id, &TestCharacter::named(key, "Resident"))
            .unwrap();
    }

    let mut related = TestCharacter::named("gabriella", "Gabriella");
    related.relationships = vec![Relationship {
        with: "gabriella_2".to_string(),
        static_text: "Knows her sister.".to_string(),
    }];
    storage.seed_character(source_id, &related).unwrap();
    storage
        .seed_character(
            target_id,
            &TestCharacter::named("gabriella", "Resident One"),
        )
        .unwrap();

    let expectations = [
        (
            ending_underscore_key.as_str(),
            format!("{}_2", "a".repeat(61)),
        ),
        (plain_long_key.as_str(), format!("{}_2", "c".repeat(62))),
        ("gabriella", "gabriella_3".to_string()),
    ];
    for (source_key, expected_key) in expectations {
        let resp = post_form(
            &app,
            "/characters/copy",
            &form_encode(&[
                ("source_world_key", "source_world"),
                ("source_key", source_key),
                ("target_world_key", "target_world"),
            ]),
        )
        .await;
        assert_eq!(resp.status(), StatusCode::OK, "{source_key}");
        assert!(
            chronicler_engine::domain::model::utils::card_validation::is_valid_card_key(
                &expected_key
            ),
            "expected key must fit the key rule: {expected_key}"
        );
        let copy = storage
            .get_character(target_id, &expected_key)
            .unwrap()
            .unwrap_or_else(|| panic!("copy of {source_key} stored as {expected_key}"));
        if source_key == "gabriella" {
            assert_eq!(copy.relationships, related.relationships);
        }
        assert!(
            !expected_key.contains("__2"),
            "a suffixed key has no trailing underscore before its suffix: {expected_key}"
        );
    }
}

// [docs/specs/characters.md] SCENARIO: 51.18
#[tokio::test]
async fn test_copying_a_character_shares_its_uploaded_portrait_until_both_are_deleted_http() {
    const PNG: &[u8] = include_bytes!("../data/images/test_headshot_1.png");

    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();
    storage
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

    let hash: String = Sha256::digest(PNG)
        .iter()
        .map(|byte| format!("{byte:02x}"))
        .collect();
    let image_path = format!("/images/{hash}");

    let create = post_multipart(
        &app,
        "/worlds/source_world/characters",
        &[
            Part::Text("id", "uploader"),
            Part::Text("name", "Uploader"),
            Part::File {
                field: "headshot_upload",
                file_name: "face.png",
                bytes: PNG,
            },
        ],
    )
    .await;
    assert_eq!(create.status(), StatusCode::OK);
    assert_answers_nothing(create).await;
    let (status, _) = fetch_answer(&app, &image_path).await;
    assert_eq!(status, StatusCode::OK);

    let copy = post_form(
        &app,
        "/characters/copy",
        &form_encode(&[
            ("source_world_key", "source_world"),
            ("source_key", "uploader"),
            ("target_world_key", "target_world"),
        ]),
    )
    .await;
    assert_eq!(copy.status(), StatusCode::OK);
    assert_eq!(
        copy.headers()
            .get("x-chronicler-copy-selection")
            .and_then(|value| value.to_str().ok()),
        Some("world:target_world:character:uploader")
    );
    assert_eq!(
        copy.headers()
            .get("x-chronicler-copy-edit")
            .and_then(|value| value.to_str().ok()),
        Some("/fragment/worlds/target_world/characters/uploader/edit")
    );
    assert_answers_nothing(copy).await;
    let target_id = storage.require_world("target_world").unwrap().world_id;
    assert_eq!(
        storage
            .get_character(target_id, "uploader")
            .unwrap()
            .unwrap()
            .sheet
            .headshot_image,
        Some(image_path.clone())
    );
    let (status, _) = fetch_answer(&app, &image_path).await;
    assert_eq!(status, StatusCode::OK);

    let delete_source = post_form(
        &app,
        "/worlds/source_world/characters/uploader/delete",
        &form_encode(&[("name", "Uploader")]),
    )
    .await;
    assert_eq!(delete_source.status(), StatusCode::OK);
    assert_answers_nothing(delete_source).await;
    let (status, _) = fetch_answer(&app, &image_path).await;
    assert_eq!(
        status,
        StatusCode::OK,
        "the copy still names the uploaded portrait"
    );

    let delete_copy = post_form(
        &app,
        "/worlds/target_world/characters/uploader/delete",
        &form_encode(&[("name", "Uploader")]),
    )
    .await;
    assert_eq!(delete_copy.status(), StatusCode::OK);
    assert_answers_nothing(delete_copy).await;
    let (status, _) = fetch_answer(&app, &image_path).await;
    assert_eq!(status, StatusCode::NOT_FOUND);
}
