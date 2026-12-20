use std::collections::BTreeSet;

use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;
use chronicler_engine::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoreEntry, Lorebook,
};
use chronicler_engine::domain::model::map::{MapDef, Overworld};
use chronicler_engine::domain::model::objective::Objective;
use chronicler_engine::domain::model::scenario::StartingScenario;
use chronicler_engine::domain::model::settings::{
    AppSettings, NarrativePerspective, NarrativeTense, NarratorMode,
};
use chronicler_engine::domain::model::state::movement::MovementState;
use chronicler_engine::domain::model::state::scene_state::SceneState;
use chronicler_engine::domain::model::state::swipe_state::SwipeState;
use chronicler_engine::domain::model::trigger::{
    ComparisonOperator, Encounters, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::{DeletedSeedKey, Storage};
use chronicler_engine::error::EngineError;
use chronicler_engine::test_support::{
    capture_warn_logs, empty_sqlite_storage, seed_game_row, test_new_game, TestCharacter,
    TestPersona,
};

fn make_test_world(key: &str, name: &str) -> WorldCard {
    WorldCard {
        key: key.to_string(),
        name: name.to_string(),
        description: "Test world for integration testing".to_string(),
        global_rules: vec!["Rule 1".to_string(), "Rule 2".to_string()],
        scenarios: vec![],
        default_scenario_id: None,
        default_room_image: Some("/images/test.png".to_string()),
        ..Default::default()
    }
}

fn make_test_map(id: &str, name: &str) -> MapDef {
    MapDef {
        overworld: Overworld {
            id: id.to_string(),
            name: name.to_string(),
            regions: vec![],
        },
    }
}

/// A world whose every persisted column carries `tag`, so a re-seed that misses
/// a column leaves the previous tag visible. `variant` flips the enum and bool
/// columns so those are covered too.
fn make_tagged_world(key: &str, tag: &str, variant: bool) -> WorldCard {
    WorldCard {
        key: key.to_string(),
        name: format!("{tag} name"),
        description: format!("{tag} description"),
        global_rules: vec![format!("{tag} rule")],
        story_frame: format!("{tag} story frame"),
        writing_style: format!("{tag} writing style"),
        scenarios: vec![StartingScenario {
            id: format!("{tag}_scenario"),
            name: format!("{tag} scenario"),
            description: format!("{tag} scenario description"),
            starting_room_id: "start".to_string(),
            text: format!("{tag} opening"),
            characters_present: vec![],
            fired_triggers: vec![format!("{tag}_trigger")],
            objectives: vec![],
        }],
        default_scenario_id: Some(format!("{tag}_scenario")),
        default_room_image: Some(format!("/images/{tag}.png")),
        narrator_mode: if variant {
            NarratorMode::InteractiveFiction
        } else {
            NarratorMode::Novel
        },
        narrative_perspective: if variant {
            NarrativePerspective::Second
        } else {
            NarrativePerspective::Third
        },
        narrative_tense: if variant {
            NarrativeTense::Present
        } else {
            NarrativeTense::Past
        },
        options_always_on: variant,
        triggers: vec![Trigger {
            key: format!("{tag}_trigger"),
            character_id: Some(format!("{tag}_char")),
            requirement: Some(TriggerRequirement {
                operator: ComparisonOperator::Eq,
                threshold: 0,
            }),
            narration: Some(TriggerNarration {
                name: format!("{tag} Trigger"),
                narration_prompt: format!("{tag} prompt"),
            }),
            repeat: variant,
            room_id: None,
            region_id: Some(format!("{tag}_region")),
            loads: TriggerLoads {
                characters: vec![format!("{tag}_char")],
                lore: vec![format!("{tag}_lore")],
            },
            objective: None,
            after: None,
            nudge: None,
            every: None,
        }],
        lorebook: Lorebook {
            character_modes: vec![CharacterMode {
                character_id: format!("{tag}_char"),
                mode: if variant {
                    EntryMode::Keyed
                } else {
                    EntryMode::AlwaysOn
                },
                keys: vec![format!("{tag} Key")],
            }],
            entries: vec![LoreEntry {
                key: format!("{tag}_lore"),
                name: format!("{tag} Lore"),
                text: format!("{tag} lore text"),
                mode: if variant {
                    EntryMode::Keyed
                } else {
                    EntryMode::AlwaysOn
                },
                keys: vec![format!("{tag} Lore Key")],
            }],
        },
        objectives: vec![Objective {
            key: format!("{tag}_objective"),
            direction: format!("{tag} direction"),
            done_when: variant.then(|| format!("{tag} done when")),
            done_by: (!variant).then(|| format!("{tag}_trigger")),
            needs: vec![],
            material: vec![],
        }],
    }
}

fn assert_tagged_card(card: &WorldCard, key: &str, tag: &str, variant: bool) {
    assert_eq!(card.key, key, "re-seeding must keep the world key");
    assert_eq!(card.name, format!("{tag} name"));
    assert_eq!(card.description, format!("{tag} description"));
    assert_eq!(card.global_rules, vec![format!("{tag} rule")]);
    assert_eq!(card.story_frame, format!("{tag} story frame"));
    assert_eq!(card.writing_style, format!("{tag} writing style"));
    assert_eq!(
        card.scenarios.len(),
        1,
        "scenarios must survive the re-seed"
    );
    assert_eq!(card.scenarios[0].id, format!("{tag}_scenario"));
    assert_eq!(
        card.scenarios[0].fired_triggers,
        vec![format!("{tag}_trigger")]
    );
    assert_eq!(
        card.default_scenario_id.as_deref(),
        Some(format!("{tag}_scenario").as_str())
    );
    assert_eq!(
        card.default_room_image.as_deref(),
        Some(format!("/images/{tag}.png").as_str())
    );
    assert_eq!(
        card.narrator_mode,
        if variant {
            NarratorMode::InteractiveFiction
        } else {
            NarratorMode::Novel
        }
    );
    assert_eq!(
        card.narrative_perspective,
        if variant {
            NarrativePerspective::Second
        } else {
            NarrativePerspective::Third
        }
    );
    assert_eq!(
        card.narrative_tense,
        if variant {
            NarrativeTense::Present
        } else {
            NarrativeTense::Past
        }
    );
    assert_eq!(card.options_always_on, variant);
    assert_eq!(card.triggers.len(), 1);
    assert_eq!(card.triggers[0].key, format!("{tag}_trigger"));
    assert_eq!(
        card.triggers[0].character_id.as_deref(),
        Some(format!("{tag}_char").as_str())
    );
    assert_eq!(
        card.triggers[0].region_id.as_deref(),
        Some(format!("{tag}_region").as_str())
    );
    assert_eq!(card.triggers[0].loads.lore, vec![format!("{tag}_lore")]);
    assert_eq!(card.triggers[0].repeat, variant);
    assert_eq!(card.lorebook.character_modes.len(), 1);
    assert_eq!(
        card.lorebook.character_modes[0].character_id,
        format!("{tag}_char")
    );
    assert_eq!(card.lorebook.entries.len(), 1);
    assert_eq!(card.lorebook.entries[0].key, format!("{tag}_lore"));
    assert_eq!(
        card.objectives,
        vec![Objective {
            key: format!("{tag}_objective"),
            direction: format!("{tag} direction"),
            done_when: variant.then(|| format!("{tag} done when")),
            done_by: (!variant).then(|| format!("{tag}_trigger")),
            needs: vec![],
            material: vec![],
        }],
        "the Objectives must survive the re-seed, in order"
    );
}

#[test]
fn test_create_world_failing_for_another_reason_is_a_database_error_not_a_duplicate() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    pool.conn()
        .execute(
            "CREATE TRIGGER refuse_worlds BEFORE INSERT ON worlds \
             BEGIN SELECT RAISE(ABORT, 'insert refused'); END",
            [],
        )
        .expect("the trigger should be created");

    let result = storage.create_world(
        &make_test_world("fresh", "Fresh"),
        &make_test_map("fresh_map", "Fresh Map"),
    );

    assert!(
        matches!(
            &result,
            Err(EngineError::Database {
                context: "Failed to write the world row",
                ..
            })
        ),
        "a failure that is not a duplicate key stays a database error, got: {result:?}"
    );
}

#[test]
fn test_sqlite_seed_world_replaces_existing_key() {
    let storage = Storage::new_in_memory();

    storage
        .seed_world(
            &make_tagged_world("reseed", "first", false),
            &make_test_map("first_map", "First Map"),
        )
        .unwrap();
    storage
        .seed_world(
            &make_tagged_world("reseed", "second", true),
            &make_test_map("second_map", "Second Map"),
        )
        .unwrap();

    let worlds = storage.list_worlds().unwrap();
    assert_eq!(worlds.len(), 1, "re-seeding must keep one world");
    assert_tagged_card(&worlds[0], "reseed", "second", true);
    let stored = storage.get_world("reseed").unwrap().unwrap();
    assert_tagged_card(&stored.world_card, "reseed", "second", true);
    assert_eq!(
        stored.map.overworld.id, "second_map",
        "re-seeding must replace the existing map"
    );
}

#[test]
fn test_delete_world_cascades_world_personas_and_keeps_free_personas() {
    use chronicler_engine::test_support::TestPersona;

    let storage = Storage::new_in_memory();
    let world_id = storage
        .seed_world(
            &make_test_world("cascade_world", "Cascade World"),
            &make_test_map("m", "M"),
        )
        .unwrap();
    let world_persona = TestPersona::named("World Resident");
    let free_persona = TestPersona::named("Free Wanderer");
    storage
        .seed_persona("world_resident", Some(world_id), &world_persona)
        .unwrap();
    storage
        .seed_persona("free_wanderer", None, &free_persona)
        .unwrap();

    storage.delete_world("cascade_world").unwrap();

    assert!(
        storage.get_persona("world_resident").unwrap().is_none(),
        "deleting a World must cascade-delete its World Personas"
    );
    let surviving = storage
        .get_persona("free_wanderer")
        .unwrap()
        .expect("deleting a World must keep free Personas");
    assert_eq!(surviving.world_key, None);
}

#[test]
fn test_deleted_seed_keys_round_trip_for_world_character_and_persona() {
    let storage = Storage::new_in_memory();
    let world_key = DeletedSeedKey::World("redmist_estate");
    let char_key = DeletedSeedKey::Character {
        world_key: "redmist_estate",
        character_key: "carla",
    };
    let other_world_char = DeletedSeedKey::Character {
        world_key: "death_flag",
        character_key: "carla",
    };
    let persona_key = DeletedSeedKey::Persona("julian");

    assert!(!storage.is_seed_deleted(world_key).unwrap());
    assert!(!storage.is_seed_deleted(char_key).unwrap());
    assert!(!storage.is_seed_deleted(persona_key).unwrap());

    storage.record_deleted_seed(world_key).unwrap();
    storage.record_deleted_seed(world_key).unwrap();
    storage.record_deleted_seed(char_key).unwrap();
    storage.record_deleted_seed(persona_key).unwrap();

    assert!(storage.is_seed_deleted(world_key).unwrap());
    assert!(storage.is_seed_deleted(char_key).unwrap());
    assert!(
        !storage.is_seed_deleted(other_world_char).unwrap(),
        "deleted Character key must be scoped by World key"
    );
    assert!(storage.is_seed_deleted(persona_key).unwrap());
    assert!(
        !storage
            .is_seed_deleted(DeletedSeedKey::World("death_flag"))
            .unwrap()
    );
    assert!(
        !storage
            .is_seed_deleted(DeletedSeedKey::Persona("wanderer"))
            .unwrap()
    );
}

#[test]
fn test_delete_world_records_deleted_key_only_when_deletion_succeeds() {
    let storage = empty_sqlite_storage();
    seed_game_row(
        &storage,
        &test_new_game("Test World", "test", "test_player", "Test Game"),
    );
    storage
        .seed_world(
            &make_test_world("test", "Test World"),
            &make_test_map("m", "M"),
        )
        .unwrap();

    let refused = storage.delete_world("test").unwrap_err();
    assert!(matches!(
        refused,
        EngineError::WorldHasGames { game_count: 1 }
    ));
    assert!(storage.get_world("test").unwrap().is_some());
    assert!(
        !storage
            .is_seed_deleted(DeletedSeedKey::World("test"))
            .unwrap(),
        "refused delete must not record a deleted seed key"
    );

    storage.delete_world("unknown_world").unwrap();
    assert!(
        !storage
            .is_seed_deleted(DeletedSeedKey::World("unknown_world"))
            .unwrap(),
        "deleting a nonexistent key must not record a deleted seed key"
    );

    storage
        .seed_world(
            &make_test_world("empty_world", "Empty World"),
            &make_test_map("em", "EM"),
        )
        .unwrap();
    storage.delete_world("empty_world").unwrap();
    assert!(storage.get_world("empty_world").unwrap().is_none());
    assert!(
        storage
            .is_seed_deleted(DeletedSeedKey::World("empty_world"))
            .unwrap(),
        "deleting an existing World with no games must record its deleted seed key"
    );

    storage
        .create_world(
            &make_test_world("empty_world", "Recreated Empty World"),
            &make_test_map("em2", "EM2"),
        )
        .unwrap();
    assert!(storage.get_world("empty_world").unwrap().is_some());
    assert!(
        storage
            .is_seed_deleted(DeletedSeedKey::World("empty_world"))
            .unwrap(),
        "create_world must keep the deleted seed key suppressed for future boots"
    );
}

#[test]
fn test_delete_world_rolls_back_if_recording_deleted_seed_fails() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    storage
        .seed_world(
            &make_test_world("atomic_world", "Atomic World"),
            &make_test_map("am", "AM"),
        )
        .unwrap();
    pool.conn()
        .execute(
            "CREATE TRIGGER refuse_deleted_seeds BEFORE INSERT ON deleted_seeds \
             BEGIN SELECT RAISE(ABORT, 'tombstone insert refused'); END",
            [],
        )
        .expect("trigger should be created");

    let err = storage.delete_world("atomic_world").unwrap_err();
    assert!(matches!(
        err,
        EngineError::Database {
            context: "Failed to record the deleted seed key",
            ..
        }
    ));
    assert!(
        storage.get_world("atomic_world").unwrap().is_some(),
        "World delete must roll back when recording the deleted seed key fails"
    );
}

#[test]
fn test_v48_database_migrates_to_v49_discarding_games_and_moving_triggers_with_clash_suffixes() {
    let db_file = tempfile::NamedTempFile::new().unwrap();
    let db_path = db_file.path().to_str().unwrap().to_string();
    {
        let pool = DbPool::new(&db_path).unwrap();
        Storage::new_sqlite(pool.clone())
            .save_settings(&AppSettings {
                narration_connection_id: "custom-conn".to_string(),
                ..AppSettings::default()
            })
            .unwrap();
        let conn = pool.conn();
        conn.pragma_update(None, "foreign_keys", false).unwrap();
        conn.execute_batch(
            "PRAGMA user_version = 48;
             ALTER TABLE games ADD COLUMN persona_name TEXT NOT NULL DEFAULT '';
             ALTER TABLE worlds DROP COLUMN triggers;
             ALTER TABLE characters ADD COLUMN triggers TEXT NOT NULL DEFAULT '[]';",
        )
        .unwrap();

        conn.execute(
            "INSERT INTO worlds (id, key, name, description, created_at, updated_at)
             VALUES (1, 'redmist_estate', 'Redmist Estate', 'A mansion.', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO maps (world_id, map_data, created_at, updated_at)
             VALUES (1, '{\"overworld\":{\"id\":\"m\",\"name\":\"M\",\"regions\":[]}}',
                     '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO personas (key, name, created_at, updated_at)
             VALUES ('julian', 'Julian', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        let gabriella_triggers = r#"[
            {"requirement":{"operator":"Eq","threshold":0},"narration":{"name":"Gabriella Introduction","narration_prompt":"First greeting."},"repeat":false,"room_id":"entrance_hall"},
            {"requirement":{"operator":"Gte","threshold":1},"narration":{"name":"Arrival","narration_prompt":"Gabriella returns."},"repeat":true}
        ]"#;
        let carla_triggers = r#"[
            {"requirement":{"operator":"Eq","threshold":0},"narration":{"name":"Arrival","narration_prompt":"Carla checks the gate."},"repeat":false}
        ]"#;
        conn.execute(
            "INSERT INTO characters (key, world_id, name, triggers, created_at, updated_at)
             VALUES ('gabriella', 1, 'Gabriella', ?1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [gabriella_triggers],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO characters (key, world_id, name, triggers, created_at, updated_at)
             VALUES ('carla', 1, 'Carla', ?1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [carla_triggers],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO deleted_seeds (kind, world_key, record_key, deleted_at)
             VALUES ('character', 'redmist_estate', 'removed_maid', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO prompt_presets (id, name, preset_type, created_at, updated_at)
             VALUES ('custom_sys', 'Custom System', 'system', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();

        conn.execute(
            "INSERT INTO games (id, world_name, world_key, persona_key, persona_name, name, display_name, created_at, updated_at)
             VALUES (7, 'Redmist Estate', 'redmist_estate', 'julian', 'Julian', 'Old Game', 'Old Game', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO game_docks (game_id, offered) VALUES (7, '[\"Look\"]')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO messages (id, game_id, message_type, kind, timestamp, active_swipe_index)
             VALUES (10, 7, 'narration', 'narration', '2026-01-01T00:00:00Z', 0)",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO message_swipes (id, message_id, swipe_index, text, state, maker)
             VALUES (20, 10, 0, 'Old text', '{}', 'narrator')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO rewrite_rows (message_id, text) VALUES (10, 'Old rewrite')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO memory_entries (swipe_id, position, from_message, to_message, story_time, place, took_part, others, what_happened)
             VALUES (20, 0, 1, 1, 'Night', 'Hall', '[]', '[]', 'Nothing.')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO llm_messages (agent_name, backend_name, model_name, raw_request_json, raw_response_json, parsed_response, created_at, game_id)
             VALUES ('narrator', 'Mock', 'm1', '{}', '{}', 'ok', '2026-01-01T00:00:00Z', 7),
                    ('narrator', 'Mock', 'global-m', '{}', '{}', 'ok', '2026-01-02T00:00:00Z', NULL)",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(&db_path).unwrap();
    {
        let conn = pool.conn();
        let version: i32 = conn
            .query_row("PRAGMA user_version", [], |row| row.get(0))
            .unwrap();
        assert!(version >= 49);
        for table in [
            "games",
            "game_docks",
            "messages",
            "message_swipes",
            "rewrite_rows",
            "memory_entries",
        ] {
            let count: i64 = conn
                .query_row(&format!("SELECT COUNT(*) FROM {table}"), [], |row| {
                    row.get(0)
                })
                .unwrap();
            assert_eq!(count, 0, "migration 49 must clear {table}");
        }
    }

    let storage = Storage::new_sqlite(pool);
    assert!(storage.list_games().unwrap().is_empty());

    let world = storage.require_world("redmist_estate").unwrap();
    assert_eq!(world.world_card.triggers.len(), 3);
    // Characters ordered by key (`carla` then `gabriella`), then list order within each Character.
    assert_eq!(world.world_card.triggers[0].key, "arrival");
    assert_eq!(
        world.world_card.triggers[0].character_id.as_deref(),
        Some("carla")
    );
    assert_eq!(world.world_card.triggers[1].key, "gabriella_introduction");
    assert_eq!(
        world.world_card.triggers[1].character_id.as_deref(),
        Some("gabriella")
    );
    assert_eq!(
        world.world_card.triggers[1].room_id.as_deref(),
        Some("entrance_hall")
    );
    assert_eq!(world.world_card.triggers[2].key, "arrival_2");
    assert_eq!(
        world.world_card.triggers[2].character_id.as_deref(),
        Some("gabriella")
    );
    assert!(world.world_card.triggers[2].repeat);

    let characters = storage.list_characters(world.world_id).unwrap();
    assert_eq!(characters.len(), 2);
    assert_eq!(
        storage
            .get_persona("julian")
            .unwrap()
            .unwrap()
            .card
            .sheet
            .name,
        "Julian"
    );
    assert!(
        storage
            .is_seed_deleted(DeletedSeedKey::Character {
                world_key: "redmist_estate",
                character_key: "removed_maid",
            })
            .unwrap()
    );
    assert!(storage.get_preset("custom_sys").unwrap().is_some());
    assert_eq!(
        storage.get_settings().unwrap().narration_connection_id,
        "custom-conn"
    );
    let llm_rows = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .unwrap();
    assert_eq!(llm_rows.len(), 1);
    assert_eq!(llm_rows[0].model_name, "global-m");
    assert_eq!(llm_rows[0].game, None);
}

#[test]
fn test_world_bundle_view_resolves_present_ids_in_order_and_skips_missing_with_warning() {
    let storage = Storage::new_in_memory();
    let world_id = storage
        .seed_world(&make_test_world("w", "World"), &make_test_map("m", "Map"))
        .unwrap();
    storage
        .seed_character(world_id, &TestCharacter::named("zora", "Zora"))
        .unwrap();
    storage
        .seed_character(world_id, &TestCharacter::named("alma", "Alma"))
        .unwrap();
    let persona = TestPersona::named("Julian");
    storage.seed_persona(&persona.key, None, &persona).unwrap();
    let game_id = seed_game_row(&storage, &test_new_game("World", "w", &persona.key, "Game"));

    let bundle = storage.world_bundle_for(game_id.0).unwrap();
    let state = SwipeState {
        movement: MovementState::at("start"),
        scene: SceneState {
            characters_present: vec![
                "zora".to_string(),
                "missing_character".to_string(),
                "alma".to_string(),
                "zora".to_string(),
            ],
        },
        encounters: Encounters::default(),
        fired_triggers: BTreeSet::new(),
        event_record: None,
        loaded_entries: LoadedEntries::new(),
        held_by_repeating_triggers: BTreeSet::new(),
        objectives: Default::default(),
        narration_count: 0,
        nudge_first_shown: Default::default(),
    };

    let mut present_ids = Vec::new();
    let logs = capture_warn_logs(|| {
        let view = bundle.view(&state);
        present_ids = view.present.iter().map(|c| c.id.clone()).collect();
    });

    assert_eq!(
        present_ids,
        vec!["alma".to_string(), "zora".to_string()],
        "present cards are returned in id order, deduplicated, without missing characters"
    );
    assert!(
        logs.contains("missing_character"),
        "expected warning naming skipped character id, got: {logs}"
    );
}

#[test]
fn test_game_reads_renamed_persona_name_from_personas() {
    let pool = DbPool::new(":memory:").unwrap();
    let storage = Storage::new_sqlite(pool.clone());
    storage
        .seed_world(&make_test_world("w", "World"), &make_test_map("m", "Map"))
        .unwrap();
    let persona = TestPersona::named("Julian");
    storage.seed_persona(&persona.key, None, &persona).unwrap();
    let first = seed_game_row(
        &storage,
        &test_new_game("World", "w", &persona.key, "Game 1"),
    );
    let second = seed_game_row(
        &storage,
        &test_new_game("World", "w", &persona.key, "Game 2"),
    );

    pool.conn()
        .execute(
            "UPDATE personas SET name = 'Lord Julian' WHERE key = ?1",
            [&persona.key],
        )
        .unwrap();

    assert_eq!(
        storage.require_game(first.0).unwrap().persona_name,
        "Lord Julian"
    );
    let listed = storage.list_games().unwrap();
    assert!(listed.iter().all(|g| g.persona_name == "Lord Julian"));
    let saved = storage
        .list_saved_games_page(Some(GameId(first.0)), 10, 0)
        .unwrap();
    assert_eq!(saved.len(), 1);
    assert_eq!(saved[0].id, second.0);
    assert_eq!(saved[0].persona_name, "Lord Julian");
}
