use std::sync::Arc;

use crate::application::games::active::ActiveGame;
use crate::domain::model::game::GameId;
use crate::application::games::catalogue::GameCatalogue;
use crate::adapters::driven::storage::Storage;
use crate::domain::model::game::{GameSettings, PresetSelection};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::NarratorMode;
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
fn test_reset_replaces_current_game() {
    let (catalogue, storage, world_key, persona_key) = seeded_catalogue();
    catalogue
        .create_game(&world_key, &persona_key, None, None)
        .unwrap();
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
    let first = catalogue
        .create_game(&world_key, &persona_key, None, None)
        .unwrap();
    let sibling = catalogue
        .create_game(&world_key, &persona_key, None, None)
        .unwrap();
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
            "objective_check_default",
            "Objective Check Default",
            PresetType::ObjectiveCheck,
            settings_defaults::default_allowed_modes(),
        ),
        (
            "impersonate_default",
            "Impersonate Default",
            PresetType::Impersonate,
            vec![NarratorMode::Novel],
        ),
        (
            "impersonate_if_default",
            "Impersonate IF",
            PresetType::Impersonate,
            vec![NarratorMode::InteractiveFiction],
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
fn test_save_game_settings_refuses_an_options_preset_that_the_mode_does_not_allow() {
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

    let stored = catalogue
        .game(GameId(id))
        .unwrap()
        .expect("the Game exists");
    let error = catalogue
        .save_game_settings(
            id,
            &stored.display_name,
            GameSettings {
                narrator_mode: NarratorMode::InteractiveFiction,
                presets: PresetSelection::new(
                    "system_if_default",
                    "quantifier_default",
                    "objective_check_default",
                    "impersonate_if_default",
                    "options_novel_only",
                ),
                ..stored.settings.clone()
            },
        )
        .expect_err("an Options preset that Interactive Fiction does not allow must be refused");
    assert!(
        error.to_string().contains("Options Novel Only"),
        "the refusal names the preset: {error}"
    );
    let saved = catalogue
        .game(GameId(id))
        .unwrap()
        .expect("the Game exists");
    assert_eq!(
        saved.settings, stored.settings,
        "a refused Save changes nothing"
    );
}
