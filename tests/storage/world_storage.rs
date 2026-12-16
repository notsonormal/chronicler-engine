use chronicler_engine::domain::model::map::{MapDef, Overworld};
use chronicler_engine::domain::model::scenario::StartingScenario;
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::error::EngineError;

use crate::fixtures::create_test_storage;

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
        scenarios: vec![StartingScenario {
            id: format!("{tag}_scenario"),
            name: format!("{tag} scenario"),
            description: format!("{tag} scenario description"),
            starting_room_id: "start".to_string(),
            text: format!("{tag} opening"),
            characters_present: vec![],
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
    }
}

/// Assert every persisted world column carries `tag` and the `variant` flags.
fn assert_tagged_card(card: &WorldCard, key: &str, tag: &str, variant: bool) {
    assert_eq!(card.key, key, "re-seeding must keep the world key");
    assert_eq!(card.name, format!("{tag} name"));
    assert_eq!(card.description, format!("{tag} description"));
    assert_eq!(card.global_rules, vec![format!("{tag} rule")]);
    assert_eq!(
        card.scenarios.len(),
        1,
        "scenarios must survive the re-seed"
    );
    assert_eq!(card.scenarios[0].id, format!("{tag}_scenario"));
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
    let storage = create_test_storage(1);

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

    let storage = create_test_storage(1);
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
