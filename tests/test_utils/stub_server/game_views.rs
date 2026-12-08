use chronicler_engine::adapters::driving::http::games::templates::game_menu::{
    GameMenuView, HeaderView, GAME_MENU_SAVED_GAMES,
};
use chronicler_engine::adapters::driving::http::games::templates::game_settings::{
    GameSettingsFormKind, GameSettingsFormTemplate, PersonaChoiceView, PresetLibraries,
    WorldChoiceView,
};
use chronicler_engine::adapters::driving::http::games::templates::games::{
    GameRowView, GamesPagerView, GamesPanelTemplate,
};
use chronicler_engine::domain::model::game::{
    Game, GameSettings, GameSettingsDefaults, PresetSelection,
};
use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};
use chronicler_engine::domain::model::saved_games_page::{SavedGamesPage, SAVED_GAMES_PAGE_SIZE};
use chronicler_engine::domain::model::settings::{
    ModePresetBundle, ModePresetRegistry, NarrativePerspective, NarrativeTense, NarratorMode,
};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::TestPromptPreset;

use super::*;

pub(super) fn header_html(games: &StubGames) -> String {
    let settings = stub_game_settings();
    let stub_game = |id: u64, display_name: &str| Game {
        id,
        display_name: display_name.to_string(),
        world_name: STUB_WORLD_NAME.to_string(),
        persona_name: STUB_PERSONA_NAME.to_string(),
        narrator_mode: settings.narrator_mode,
        narrative_perspective: settings.narrative_perspective,
        narrative_tense: settings.narrative_tense,
        ..Game::default()
    };
    let saved: Vec<Game> = games
        .saved
        .iter()
        .take(GAME_MENU_SAVED_GAMES as usize)
        .map(|(id, name)| stub_game(*id, name))
        .collect();
    let menu = GameMenuView::new(&stub_game(1, &games.active_name), &saved);
    HeaderView::Game(menu).render_html().expect("render header")
}

pub(super) fn games_html(games: &StubGames, requested_page: u64) -> String {
    use askama::Template;

    let row = |id: u64, display_name: &str| GameRowView {
        id,
        display_name: display_name.to_string(),
        world_name: STUB_WORLD_NAME.to_string(),
        persona_name: STUB_PERSONA_NAME.to_string(),
        run_held: false,
    };
    let total = games.saved.len() as u64;
    let page = SavedGamesPage::clamp_page(requested_page, total);
    GamesPanelTemplate {
        active_game: Some(row(1, &games.active_name)),
        saved_games: games
            .saved
            .iter()
            .skip(((page - 1) * SAVED_GAMES_PAGE_SIZE) as usize)
            .take(SAVED_GAMES_PAGE_SIZE as usize)
            .map(|(id, name)| row(*id, name))
            .collect(),
        pager: GamesPagerView::new(page, SavedGamesPage::page_count_of(total)),
        has_worlds: true,
    }
    .render()
    .expect("render the Games panel")
}

fn new_game_worlds() -> Vec<WorldCard> {
    let world = |key: &str, name: &str, description: &str| WorldCard {
        key: key.to_string(),
        name: name.to_string(),
        description: description.to_string(),
        ..WorldCard::default()
    };
    // The two Worlds differ in every Game setting that a World sets. Each Perspective is
    // the default Perspective of the other World's Narrator Mode, so a World change shows
    // the World's Perspective and not the Mode's.
    vec![
        WorldCard {
            narrator_mode: NarratorMode::Novel,
            narrative_perspective: NarrativePerspective::Second,
            narrative_tense: NarrativeTense::Past,
            options_always_on: false,
            ..world("redmist_estate", "Redmist Estate", "A coastal estate.")
        },
        WorldCard {
            narrator_mode: NarratorMode::InteractiveFiction,
            narrative_perspective: NarrativePerspective::Third,
            narrative_tense: NarrativeTense::Present,
            options_always_on: true,
            ..world(
                "test",
                STUB_WORLD_NAME,
                "A small testing kingdom for UI tests",
            )
        },
    ]
}

fn new_game_personas() -> Vec<PersonaChoiceView> {
    let persona = |key: &str, name: &str| PersonaChoiceView {
        key: key.to_string(),
        name: name.to_string(),
        description: String::new(),
    };
    vec![
        persona("julian", "Julian"),
        persona("test_player", STUB_PERSONA_NAME),
    ]
}

/// The presets that the Game settings form lists. Beside the defaults of each Narrator
/// Mode, each select has presets that allow both Narrator Modes, and the System,
/// Quantifier and Impersonate selects have one preset that only one Narrator Mode allows.
/// Interactive Fiction has its own System, Quantifier and Impersonate presets.
fn game_settings_libraries() -> PresetLibraries {
    use NarratorMode::{InteractiveFiction, Novel};
    let preset =
        |id: &str, name: &str, preset_type: PresetType, modes: &[NarratorMode]| PromptPreset {
            allowed_modes: modes.to_vec(),
            ..default_preset(id, name, preset_type, Novel)
        };
    PresetLibraries {
        system: vec![
            preset(
                "system_default",
                "Novel System",
                PresetType::System,
                &[Novel],
            ),
            preset(
                "system_if_default",
                "IF System",
                PresetType::System,
                &[InteractiveFiction],
            ),
            preset(
                "system_both",
                "Shared System",
                PresetType::System,
                &[Novel, InteractiveFiction],
            ),
        ],
        quantifier: vec![
            preset(
                "quantifier_default",
                "Default Quantifier",
                PresetType::Quantifier,
                &[Novel, InteractiveFiction],
            ),
            preset(
                "quantifier_both",
                "Shared Quantifier",
                PresetType::Quantifier,
                &[Novel, InteractiveFiction],
            ),
            preset(
                "quantifier_novel_only",
                "Novel Quantifier",
                PresetType::Quantifier,
                &[Novel],
            ),
            preset(
                "quantifier_if_default",
                "IF Quantifier",
                PresetType::Quantifier,
                &[InteractiveFiction],
            ),
        ],
        impersonate: vec![
            preset(
                "impersonate_default",
                "Default Impersonate",
                PresetType::Impersonate,
                &[Novel, InteractiveFiction],
            ),
            preset(
                "impersonate_both",
                "Shared Impersonate",
                PresetType::Impersonate,
                &[Novel, InteractiveFiction],
            ),
            preset(
                "impersonate_if_default",
                "IF Impersonate",
                PresetType::Impersonate,
                &[InteractiveFiction],
            ),
        ],
        options: vec![
            TestPromptPreset::options("options_default", "Default"),
            TestPromptPreset::options("options_two", "Second Options"),
        ],
    }
}

fn game_settings_defaults() -> GameSettingsDefaults {
    let mut registry = ModePresetRegistry::default();
    registry.set_bundle(ModePresetBundle {
        mode: NarratorMode::InteractiveFiction,
        system_prompt_preset_id: "system_if_default".to_string(),
        quantifier_prompt_preset_id: "quantifier_if_default".to_string(),
        impersonate_prompt_preset_id: "impersonate_if_default".to_string(),
    });
    GameSettingsDefaults::new(registry, "options_default".to_string())
}

pub(super) const STUB_WORLD_NAME: &str = "Test Realm";
pub(super) const STUB_PERSONA_NAME: &str = "Test Player";

pub(super) fn stub_game_settings() -> GameSettings {
    GameSettings {
        narrator_mode: NarratorMode::Novel,
        narrative_perspective: NarrativePerspective::Third,
        narrative_tense: NarrativeTense::Present,
        presets: PresetSelection::new(
            "system_both".to_string(),
            "quantifier_both".to_string(),
            "impersonate_both".to_string(),
            "options_two".to_string(),
        ),
        options_always_on: true,
    }
}

pub(super) fn game_settings_form_html(
    kind: GameSettingsFormKind,
    settings: &GameSettings,
) -> String {
    use askama::Template;

    GameSettingsFormTemplate::new(
        kind,
        settings,
        &game_settings_libraries(),
        &game_settings_defaults(),
    )
    .render()
    .expect("render the Game settings form")
}

pub(super) fn new_game_form_html() -> String {
    let defaults = game_settings_defaults();
    let worlds = new_game_worlds();
    let choices = worlds
        .iter()
        .map(|world| WorldChoiceView::new(world, &defaults))
        .collect();
    game_settings_form_html(
        GameSettingsFormKind::New {
            worlds: choices,
            first_world_description: worlds[0].description.clone(),
            personas: new_game_personas(),
        },
        &defaults.of_world(&worlds[0]),
    )
}
