use std::sync::Arc;

use crate::application::errors::ApplicationError;
use crate::application::games::active::ActiveGame;
use crate::domain::model::game::GameId;
use crate::application::games::catalogue::GameCatalogue;
use crate::adapters::driven::storage::{Storage, TestOverride, TxWrite};
use crate::domain::model::game::PresetSelection;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{NarratorMode, NarrativePerspective, NarrativeTense};
use crate::domain::model::state::message_types::MessageType;
use crate::domain::model::utils::settings_defaults;
use crate::test_support::TestDataBuilder;

fn new_catalogue(storage: &Arc<Storage>, initial_game: Option<GameId>) -> GameCatalogue {
    GameCatalogue::new(
        Arc::clone(storage),
        crate::application::generation::gate::GameWriter::new(Arc::clone(storage)),
        Arc::new(ActiveGame::new(Arc::clone(storage))),
        initial_game,
    )
    .expect("the catalogue should point at its initial Game")
}

fn seeded_catalogue() -> (GameCatalogue, Arc<Storage>, String, String) {
    let data = TestDataBuilder::default_test().build();
    let storage = Arc::new(crate::test_support::empty_sqlite_storage());
    let game_id = data.seed_into(&storage);
    let world_key = data.world_key();
    let persona_key = data.persona.key.clone();
    let catalogue = new_catalogue(&storage, Some(game_id));
    (catalogue, storage, world_key, persona_key)
}

#[test]
fn test_create_game_returns_positive_id() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();

    let id = catalogue
        .create_game(&world_key, &persona_key)
        .expect("create_game should succeed");

    assert!(id > 0, "Game ID should be positive");
    let game = storage
        .get_game(id)
        .unwrap()
        .expect("game should be persisted");
    assert_eq!(game.world_key, world_key);
    assert_eq!(game.persona_key, persona_key);
    assert_eq!(
        catalogue.active_game_id(),
        Some(GameId(id)),
        "new game should become current"
    );
}

#[test]
fn test_create_game_inherits_world_posture_and_mode_matched_bundle() {
    let if_world = {
        let mut world = TestDataBuilder::default_test()
            .build()
            .world
            .as_ref()
            .clone();
        world.key = "test_if".to_string();
        world.narrator_mode = NarratorMode::InteractiveFiction;
        world
    };
    let data = TestDataBuilder::default_test()
        .world(if_world.clone())
        .build();
    let storage = Arc::new(crate::test_support::empty_sqlite_storage());
    data.seed_into(&storage);
    let world_key = data.world_key();
    let persona_key = data.persona.key.clone();
    let catalogue = new_catalogue(&storage, None);

    let id = catalogue
        .create_game(&world_key, &persona_key)
        .expect("create_game should succeed");
    let game = storage
        .get_game(id)
        .unwrap()
        .expect("game should be persisted");

    assert_eq!(game.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(game.active_system_prompt_preset_id, "system_if_default");
    assert_eq!(
        game.active_quantifier_prompt_preset_id,
        "quantifier_default"
    );
    assert_eq!(
        game.active_impersonate_prompt_preset_id,
        "impersonate_default"
    );
}

#[test]
fn test_create_game_errors_when_world_missing() {
    let (catalogue, _storage, _world_key, persona_key) = seeded_catalogue();

    let result = catalogue.create_game("no_such_world", &persona_key);

    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("World not found")),
        "Expected world-not-found validation error, got {result:?}"
    );
}

#[test]
fn test_create_game_errors_when_persona_missing() {
    let (catalogue, _storage, world_key, _persona_key) = seeded_catalogue();

    let result = catalogue.create_game(&world_key, "no_such_persona");

    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Persona not found")),
        "Expected persona-not-found validation error, got {result:?}"
    );
}

#[test]
fn test_create_game_generates_unique_names() {
    let (catalogue, _storage, world_key, persona_key) = seeded_catalogue();

    let id1 = catalogue.create_game(&world_key, &persona_key).unwrap();
    let id2 = catalogue.create_game(&world_key, &persona_key).unwrap();
    let id3 = catalogue.create_game(&world_key, &persona_key).unwrap();

    let g1 = catalogue
        .list_games()
        .unwrap()
        .into_iter()
        .find(|g| g.id == id1)
        .unwrap();
    let g2 = catalogue
        .list_games()
        .unwrap()
        .into_iter()
        .find(|g| g.id == id2)
        .unwrap();
    let g3 = catalogue
        .list_games()
        .unwrap()
        .into_iter()
        .find(|g| g.id == id3)
        .unwrap();

    assert_ne!(g1.name, g2.name, "game names should be unique");
    assert_ne!(g2.name, g3.name, "game names should be unique");
    assert_ne!(g1.name, g3.name, "game names should be unique");
}

#[test]
fn test_create_game_sets_readable_display_name() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();
    let id = catalogue.create_game(&world_key, &persona_key).unwrap();

    let game = storage.get_game(id).unwrap().unwrap();
    let today = chrono::Utc::now().format("%d %b %Y").to_string();
    assert_eq!(game.display_name, format!("Test World — {today} (1)"));
    assert!(
        !game.display_name.contains('_'),
        "the display name must not show the raw key: {}",
        game.display_name
    );
}

#[test]
fn test_rename_game_updates_display_name_and_keeps_stable_name() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();
    let id = catalogue.create_game(&world_key, &persona_key).unwrap();
    let stable_name = storage.get_game(id).unwrap().unwrap().name;

    let renamed = catalogue.rename_game(id, "  The Long Road  ").unwrap();

    assert_eq!(renamed.display_name, "The Long Road", "rename must trim");
    let stored = storage.get_game(id).unwrap().unwrap();
    assert_eq!(
        stored.name, stable_name,
        "rename must not touch the stable generated name"
    );
    assert_eq!(stored.display_name, "The Long Road");
}

#[test]
fn test_rename_game_allows_colliding_display_names() {
    let (catalogue, _storage, world_key, persona_key) = seeded_catalogue();
    let id1 = catalogue.create_game(&world_key, &persona_key).unwrap();
    let id2 = catalogue.create_game(&world_key, &persona_key).unwrap();

    catalogue.rename_game(id1, "Same Name").unwrap();
    catalogue
        .rename_game(id2, "Same Name")
        .expect("display names may collide");
}

#[test]
fn test_rename_game_rejects_blank_display_name() {
    let (catalogue, _storage, world_key, persona_key) = seeded_catalogue();
    let id = catalogue.create_game(&world_key, &persona_key).unwrap();

    let result = catalogue.rename_game(id, "   ");

    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Display name cannot be empty")),
        "Expected blank-display-name validation error, got {result:?}"
    );
}

#[test]
fn test_rename_game_errors_when_game_missing() {
    let (catalogue, _storage, _world_key, _persona_key) = seeded_catalogue();

    let result = catalogue.rename_game(9999, "New Name");

    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Game not found")),
        "Expected game-not-found validation error, got {result:?}"
    );
}

#[test]
fn test_create_game_restores_current_game_on_persist_failure() {
    let data = TestDataBuilder::default_test().build();
    let raw_storage = crate::test_support::empty_sqlite_storage();
    data.seed_into(&raw_storage);
    let (storage, handle) = raw_storage.with_test_failures();
    handle.set_write(
        TxWrite::InsertMessage,
        TestOverride::internal("simulated opening message failure"),
    );
    let storage = Arc::new(storage);
    let catalogue = new_catalogue(&storage, None);
    let original_current = catalogue.active_game_id();

    let result = catalogue.create_game(&data.world_key(), &data.persona.key);

    assert!(
        result.is_err(),
        "create_game should fail when initial state cannot be persisted"
    );
    assert_eq!(
        catalogue.active_game_id(),
        original_current,
        "the pointer must not move when the create unit fails"
    );
}

#[test]
fn test_switch_game_changes_current_game() {
    let (catalogue, _storage, world_key, persona_key) = seeded_catalogue();
    let id1 = catalogue.create_game(&world_key, &persona_key).unwrap();
    let id2 = catalogue.create_game(&world_key, &persona_key).unwrap();

    catalogue
        .switch_game(id1)
        .expect("switch to first game should succeed");
    assert_eq!(catalogue.active_game_id(), Some(GameId(id1)));

    catalogue
        .switch_game(id2)
        .expect("switch to second game should succeed");
    assert_eq!(catalogue.active_game_id(), Some(GameId(id2)));
}

#[test]
fn test_switch_game_errors_when_game_missing() {
    let (catalogue, _storage, _world_key, _persona_key) = seeded_catalogue();

    let result = catalogue.switch_game(9999);

    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Game not found")),
        "Expected game-not-found validation error, got {result:?}"
    );
}

#[test]
fn test_delete_game_removes_non_active_game() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();
    let id1 = catalogue.create_game(&world_key, &persona_key).unwrap();
    let id2 = catalogue.create_game(&world_key, &persona_key).unwrap();
    catalogue.switch_game(id1).unwrap();

    catalogue
        .delete_game(id2)
        .expect("delete non-active game should succeed");

    assert!(
        storage.get_game(id2).unwrap().is_none(),
        "deleted game should not exist"
    );
}

#[test]
fn test_delete_game_errors_when_deleting_active_game() {
    let (catalogue, _storage, world_key, persona_key) = seeded_catalogue();
    let id = catalogue.create_game(&world_key, &persona_key).unwrap();

    let result = catalogue.delete_game(id);

    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Cannot delete the active game")),
        "Expected active-game deletion error, got {result:?}"
    );
}

#[test]
fn test_list_games_returns_all_games() {
    let (catalogue, _storage, world_key, persona_key) = seeded_catalogue();
    let id1 = catalogue.create_game(&world_key, &persona_key).unwrap();
    let id2 = catalogue.create_game(&world_key, &persona_key).unwrap();

    let games = catalogue.list_games().expect("list_games should succeed");
    let ids: Vec<_> = games.iter().map(|g| g.id).collect();

    assert!(ids.contains(&id1), "list should contain first game");
    assert!(ids.contains(&id2), "list should contain second game");
}

#[test]
fn test_reset_replaces_current_game() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();
    catalogue.create_game(&world_key, &persona_key).unwrap();
    let pre_reset_current = catalogue
        .active_game_id()
        .expect("create_game should leave an active game")
        .0;
    let pre_reset_name = storage
        .get_game(pre_reset_current)
        .unwrap()
        .expect("the created game should be persisted")
        .name;

    catalogue
        .reset(GameId(pre_reset_current))
        .expect("reset should succeed");

    let post_reset_current = catalogue
        .active_game_id()
        .expect("reset should leave an active game");
    assert_ne!(
        Some(post_reset_current),
        Some(GameId(pre_reset_current)),
        "reset should create a new current game"
    );
    assert!(
        storage.get_game(pre_reset_current).unwrap().is_none(),
        "pre-reset game should be deleted"
    );
    let post_reset_name = storage
        .get_game(post_reset_current.0)
        .unwrap()
        .expect("the fresh game should be persisted")
        .name;
    assert_eq!(
        post_reset_name, pre_reset_name,
        "the fresh Game takes the name of the Game it replaced: the replaced Game \
         is not counted as taken"
    );
}

#[test]
fn test_reset_names_the_fresh_game_after_the_sibling_games_of_its_world() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();
    let first = catalogue.create_game(&world_key, &persona_key).unwrap();
    let sibling = catalogue.create_game(&world_key, &persona_key).unwrap();
    let sibling_name = storage.get_game(sibling).unwrap().unwrap().name;
    catalogue.switch_game(first).unwrap();

    catalogue
        .reset(GameId(first))
        .expect("reset should succeed");

    let fresh = catalogue
        .active_game_id()
        .expect("reset leaves an active Game");
    let fresh_name = storage.get_game(fresh.0).unwrap().unwrap().name;
    assert_ne!(
        fresh_name, sibling_name,
        "the fresh Game must not take the name of a sibling Game of its World"
    );
    assert!(
        sibling_name.ends_with("_2") && fresh_name.ends_with("_3"),
        "the fresh Game takes the next number after its siblings: {sibling_name}, {fresh_name}"
    );
}

#[test]
fn test_reset_propagates_persist_failure() {
    let data = TestDataBuilder::default_test().build();
    let raw_storage = crate::test_support::empty_sqlite_storage();
    data.seed_into(&raw_storage);
    let (storage, handle) = raw_storage.with_test_failures();
    let storage = Arc::new(storage);
    let catalogue = new_catalogue(&storage, None);

    catalogue
        .create_game(&data.world_key(), &data.persona.key)
        .expect("test setup: create_game should succeed");

    handle.set_write(
        TxWrite::InsertMessage,
        TestOverride::internal("simulated opening message failure"),
    );

    let active = catalogue
        .active_game_id()
        .expect("test setup: the created Game is active");
    let result = catalogue.reset(active);

    assert!(
        result.is_err(),
        "reset should surface a failure to persist the fresh game's initial state"
    );
    // The create unit runs first, so a failed reset leaves the old Game and the
    // pointer as they were: the pointer never names a deleted Game.
    let still_active = catalogue
        .active_game_id()
        .expect("a failed reset should leave the old Game active");
    assert!(
        storage.get_game(still_active.0).unwrap().is_some(),
        "the Game the pointer names must still exist after a failed reset"
    );
}

#[test]
fn test_create_game_persists_scenario_message_and_swipe() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();

    let id = catalogue
        .create_game(&world_key, &persona_key)
        .expect("create_game should succeed");

    assert!(id > 0, "Game ID should be positive");
    let tail = storage
        .stories()
        .tail(catalogue.active_game_id().expect("an active game"))
        .unwrap()
        .expect("the Game holds its opening");
    assert_eq!(
        tail.count, 1,
        "exactly one scenario Narration should be persisted"
    );
    assert_eq!(tail.last.message_type, MessageType::Narration);
    assert!(
        !tail.last.swipes.is_empty(),
        "scenario message should have at least one swipe"
    );
}

#[test]
fn test_delete_game_succeeds_silently_for_nonexistent_game() {
    let (catalogue, _storage, _world_key, _persona_key) = seeded_catalogue();

    catalogue
        .delete_game(99999)
        .expect("delete_game should succeed silently for nonexistent game");
}

fn seed_library(storage: &Storage) {
    let presets = [
        (
            "system_default",
            "System Default",
            PresetType::System,
            vec![NarratorMode::Novel],
        ),
        (
            "system_if_default",
            "System IF",
            PresetType::System,
            vec![NarratorMode::InteractiveFiction],
        ),
        (
            "quantifier_default",
            "Quantifier Default",
            PresetType::Quantifier,
            settings_defaults::default_allowed_modes(),
        ),
        (
            "impersonate_default",
            "Impersonate Default",
            PresetType::Impersonate,
            settings_defaults::default_allowed_modes(),
        ),
        (
            "system_custom",
            "System Custom",
            PresetType::System,
            settings_defaults::default_allowed_modes(),
        ),
    ];
    for (id, name, preset_type, allowed_modes) in presets {
        storage
            .save_preset(&PromptPreset {
                id: id.to_string(),
                name: name.to_string(),
                role: None,
                instructions: None,
                writing_style: None,
                output_format: None,
                allowed_modes,
                is_default: true,
                preset_type,
                ..PromptPreset::default()
            })
            .expect("test setup: save_preset must succeed");
    }
}

#[test]
fn test_current_game_returns_the_seeded_game() {
    let (catalogue, _storage, _world_key, _persona_key) = seeded_catalogue();

    let current = catalogue.active_game().expect("current_game should load");
    assert!(current.is_some(), "seeded catalogue has an active game");
}

#[test]
fn test_set_posture_updates_perspective_and_tense() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;

    let game = catalogue
        .set_posture(id, NarrativePerspective::Second, NarrativeTense::Present)
        .expect("set_posture should succeed");
    assert_eq!(game.narrative_perspective, NarrativePerspective::Second);
    assert_eq!(game.narrative_tense, NarrativeTense::Present);

    let stored = storage.get_game(id).unwrap().expect("game persisted");
    assert_eq!(stored.narrative_perspective, NarrativePerspective::Second);
    assert_eq!(stored.narrative_tense, NarrativeTense::Present);
    assert_eq!(stored.narrator_mode, NarratorMode::Novel);
}

#[test]
fn test_set_posture_errors_on_missing_game() {
    let (catalogue, _storage, _world_key, _persona_key) = seeded_catalogue();

    let result = catalogue.set_posture(9999, NarrativePerspective::Second, NarrativeTense::Past);
    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Game not found")),
        "Expected game-not-found validation error, got {result:?}"
    );
}

#[test]
fn test_switch_mode_retargets_presets_and_nudges_perspective() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;

    let game = catalogue
        .switch_mode(id, NarratorMode::InteractiveFiction)
        .expect("switch_mode should succeed");
    assert_eq!(game.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(game.narrative_perspective, NarrativePerspective::Second);
    assert_eq!(game.active_system_prompt_preset_id, "system_if_default");

    let stored = storage.get_game(id).unwrap().expect("game persisted");
    assert_eq!(stored.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(stored.active_system_prompt_preset_id, "system_if_default");
}

#[test]
fn test_switch_mode_keeps_a_deliberate_perspective() {
    let (catalogue, _storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;

    catalogue
        .switch_mode(id, NarratorMode::InteractiveFiction)
        .unwrap();
    catalogue
        .set_posture(id, NarrativePerspective::Third, NarrativeTense::Past)
        .unwrap();

    let game = catalogue
        .switch_mode(id, NarratorMode::Novel)
        .expect("switch_mode should succeed");
    assert_eq!(game.narrator_mode, NarratorMode::Novel);
    assert_eq!(
        game.narrative_perspective,
        NarrativePerspective::Third,
        "a deliberately-set perspective is never clobbered"
    );
}

#[test]
fn test_switch_mode_same_mode_is_a_noop() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;
    seed_library(storage.as_ref());

    catalogue
        .switch_mode(id, NarratorMode::InteractiveFiction)
        .unwrap();
    catalogue
        .set_preset_selection(
            id,
            PresetSelection::new(
                "system_custom",
                "quantifier_default",
                "impersonate_default",
                "options_default",
            ),
        )
        .unwrap();

    let game = catalogue
        .switch_mode(id, NarratorMode::InteractiveFiction)
        .expect("switch_mode should succeed");
    assert_eq!(
        game.active_system_prompt_preset_id, "system_custom",
        "same-mode switch must not retarget presets"
    );
}

#[test]
fn test_set_preset_selection_updates_ids() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;
    seed_library(storage.as_ref());

    // IF mode first, so selecting the IF-only system_if_default is a real change
    // from the Novel default, not the unchanged no-op slot.
    catalogue
        .switch_mode(id, NarratorMode::InteractiveFiction)
        .unwrap();

    let game = catalogue
        .set_preset_selection(
            id,
            PresetSelection::new(
                "system_if_default",
                "quantifier_default",
                "impersonate_default",
                "options_default",
            ),
        )
        .expect("set_preset_selection should succeed");
    assert_eq!(game.active_system_prompt_preset_id, "system_if_default");

    let stored = storage.get_game(id).unwrap().expect("game persisted");
    assert_eq!(stored.active_system_prompt_preset_id, "system_if_default");
}

#[test]
fn test_set_preset_selection_rejects_unknown_preset() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;
    seed_library(storage.as_ref());

    let result = catalogue.set_preset_selection(
        id,
        PresetSelection::new(
            "no_such",
            "quantifier_default",
            "impersonate_default",
            "options_default",
        ),
    );
    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Preset not found")),
        "Expected preset-not-found validation error, got {result:?}"
    );
}

#[test]
fn test_set_preset_selection_rejects_mode_disallowed_preset() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;
    seed_library(storage.as_ref());

    let result = catalogue.set_preset_selection(
        id,
        PresetSelection::new(
            "system_if_default",
            "quantifier_default",
            "impersonate_default",
            "options_default",
        ),
    );
    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("not allowed")),
        "Expected mode-allow validation error, got {result:?}"
    );

    let stored = storage.get_game(id).unwrap().expect("game persisted");
    assert_eq!(stored.active_system_prompt_preset_id, "system_default");
}

#[test]
fn test_set_preset_selection_rejects_unknown_options_preset() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;
    seed_library(storage.as_ref());

    let result = catalogue.set_preset_selection(
        id,
        PresetSelection::new(
            "system_default",
            "quantifier_default",
            "impersonate_default",
            "no_such_options",
        ),
    );
    assert!(
        matches!(result, Err(ApplicationError::Validation(ref msg)) if msg.contains("Preset not found: no_such_options")),
        "Expected preset-not-found validation error, got {result:?}"
    );

    let stored = storage.get_game(id).unwrap().expect("game persisted");
    assert_eq!(stored.active_options_prompt_preset_id, "options_default");
}

#[test]
fn test_set_preset_selection_ignores_an_options_presets_allowed_modes() {
    let (catalogue, storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;
    seed_library(storage.as_ref());
    storage
        .save_preset(&PromptPreset {
            id: "options_novel_only".to_string(),
            name: "Options Novel Only".to_string(),
            role: None,
            instructions: None,
            writing_style: None,
            output_format: None,
            allowed_modes: vec![NarratorMode::Novel],
            is_default: false,
            preset_type: PresetType::Options,
            ..PromptPreset::default()
        })
        .expect("test setup: save_preset must succeed");

    // One settings-level slot serves both modes, so an IF game may hold an
    // options preset whose allowed_modes name only Novel.
    catalogue
        .switch_mode(id, NarratorMode::InteractiveFiction)
        .unwrap();
    let game = catalogue
        .set_preset_selection(
            id,
            PresetSelection::new(
                "system_if_default",
                "quantifier_default",
                "impersonate_default",
                "options_novel_only",
            ),
        )
        .expect("an options preset's allowed_modes must not gate the selection");
    assert_eq!(game.active_options_prompt_preset_id, "options_novel_only");
}

#[test]
fn test_set_preset_selection_accepts_unchanged_stored_ids() {
    let (catalogue, _storage, _world_key, _persona_key) = seeded_catalogue();
    let id = catalogue.active_game_id().expect("an active game").0;

    // No library seeds: the game's default bundle ids are not stored presets.
    // Saving the form unchanged must still succeed (no-op slots).
    let game = catalogue
        .set_preset_selection(
            id,
            PresetSelection::new(
                "system_default",
                "quantifier_default",
                "impersonate_default",
                "options_default",
            ),
        )
        .expect("unchanged stored ids must pass without a library");
    assert_eq!(game.active_system_prompt_preset_id, "system_default");
}
