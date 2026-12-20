use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driven::storage::{Storage, StorageCall, TestOverride};
use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};
use chronicler_engine::domain::model::settings::{
    AppSettings, ModePresetBundle, NarrativePerspective, NarrativeTense, NarratorMode,
};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, empty_sqlite_storage, set_game_settings_row, TestAppBuilder, TestDataBuilder,
    TestMap, TestWorld,
};

use crate::support::html_select::{chosen_value, options_of_select, selected_value, OptionTag};
use crate::support::http_assertions::{attribute_value, opening_tag_of_id};
use crate::support::http_fixtures::{active_game, if_world, persona_with_key, world_with_key};
use crate::support::http_requests::{fetch_answer, fetch_body, fetch_part};
use crate::test_utils::panel_section_html_slice;

// [docs/specs/games.md] SCENARIO: 30
#[tokio::test]
async fn test_games_fragment_lists_only_other_saved_games_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();
    let active_name = active_game(&state).name;

    let html = fetch_part(&app, "games").await;

    assert!(
        html.contains("No other saved games."),
        "the empty Saved Games list must say there are no *other* saved games: {html}"
    );
    let active_section = panel_section_html_slice(&html, "Active Game")
        .expect("the fragment must render the Active Game section");
    assert!(
        active_section.contains(&format!(r#"<span class="game-name">{active_name}</span>"#)),
        "the active game card must render the active game: {active_section}"
    );
    assert!(
        !active_section.contains(">Current<"),
        "the active game card must not repeat the section heading with a badge: {active_section}"
    );
}

// [docs/specs/games.md] SCENARIO: 31
#[tokio::test]
async fn test_games_fragment_lists_other_saved_games_http() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let active = active_game(&state);
    chronicler_engine::test_support::seed_game_row(
        &storage,
        &chronicler_engine::test_support::test_new_game(
            &active.world_name,
            &active.world_key,
            &active.persona_key,
            "Second Game",
        ),
    );

    let app = build_router(state);
    let html = fetch_part(&app, "games").await;

    let saved_section = panel_section_html_slice(&html, "Saved Games")
        .expect("the fragment must render the Saved Games section");
    assert!(
        saved_section.contains(r#"<span class="game-name">Second Game</span>"#),
        "the Saved Games section must list the other game: {saved_section}"
    );
    assert!(
        !saved_section.contains(&format!(
            r#"<span class="game-name">{}</span>"#,
            active.name
        )),
        "the Saved Games section must not list the active game: {saved_section}"
    );
}

// [docs/specs/games.md] SCENARIO: 32
#[tokio::test]
async fn test_games_fragment_is_the_panel_content_with_stable_row_ids_http() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let active = active_game(&state);
    let second = chronicler_engine::test_support::seed_game_row(
        &storage,
        &chronicler_engine::test_support::test_new_game(
            &active.world_name,
            &active.world_key,
            &active.persona_key,
            "Second Game",
        ),
    )
    .0;

    let app = build_router(state);
    let html = fetch_part(&app, "games").await;

    assert!(
        !html.contains("games-panel"),
        "the fragment is the content of the panel, and repeats no games-panel element: {html}"
    );
    for id in [active.id, second] {
        assert!(
            html.contains(&format!(r#"id="game-row-{id}""#)),
            "the row of game {id} must carry its stable id: {html}"
        );
        for opener in [
            format!("game-rename-open-{id}"),
            format!("game-settings-open-{id}"),
        ] {
            let tag = opening_tag_of_id(&html, &opener)
                .unwrap_or_else(|| panic!("the row of game {id} has #{opener}: {html}"));
            assert!(
                tag.contains(&format!(
                    r##"hx-get="/fragment/games/{id}/settings" hx-target="#edit-dialog-body""##
                )),
                "#{opener} opens the Game settings form of game {id} in the dialog: {tag}"
            );
        }
    }
    assert!(
        html.contains(r##"hx-get="/fragment/games/new" hx-target="#edit-dialog-body""##),
        "the fragment must have a New Game control that opens the dialog: {html}"
    );
    assert!(
        html.contains(&format!(
            r##"hx-post="/games/{second}/delete" hx-swap="none" hx-confirm="Delete this Game? This cannot be undone.""##
        )),
        "the Delete control of game {second} asks for the confirmation that names a Game: {html}"
    );
    assert!(
        !html.contains("<details") && !html.contains("<form") && !html.contains("<select"),
        "the fragment must hold no disclosure, no form and no Game settings select: {html}"
    );
}

// [docs/specs/games.md] SCENARIO: 33
#[tokio::test]
async fn test_a_game_display_name_with_html_characters_renders_as_escaped_text_http() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let active = active_game(&state);
    chronicler_engine::test_support::seed_game_row(
        &storage,
        &chronicler_engine::test_support::test_new_game(
            &active.world_name,
            &active.world_key,
            &active.persona_key,
            "<script>alert('xss')</script>",
        ),
    );

    let app = build_router(state);
    let html = fetch_part(&app, "games").await;

    assert!(
        !html.contains("<script>"),
        "the Display name of a Game must not render as markup: {html}"
    );
    assert!(
        html.contains("&#60;script&#62;") || html.contains("&lt;script&gt;"),
        "the Display name of a Game renders as escaped text: {html}"
    );
}

// [docs/specs/games.md] SCENARIO: 34
#[tokio::test]
async fn test_each_game_row_shows_the_name_of_its_world_http() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let active = active_game(&state);
    let other_world = world_with_key("world_b_test", "World B Test");
    storage
        .seed_world(&other_world, &TestMap::single_room("start"))
        .expect("test setup: the World of the second Game seeds");
    chronicler_engine::test_support::seed_game_row(
        &storage,
        &chronicler_engine::test_support::test_new_game(
            &other_world.name,
            &other_world.key,
            &active.persona_key,
            "Game B",
        ),
    );

    let app = build_router(state);
    let html = fetch_part(&app, "games").await;

    let mut badges = texts_of_class(&html, "world-badge");
    badges.sort();
    assert_eq!(
        badges,
        [active.world_name, other_world.name],
        "the row of each Game holds the name of its World: {html}"
    );
}

fn picker_preset(
    preset_type: PresetType,
    id: &str,
    allowed_modes: Vec<NarratorMode>,
) -> PromptPreset {
    PromptPreset {
        id: id.to_string(),
        name: format!("Name of {id}"),
        instructions: Some("Instructions.".to_string()),
        allowed_modes,
        preset_type,
        ..PromptPreset::default()
    }
}

const BOTH_MODES: [NarratorMode; 2] = [NarratorMode::Novel, NarratorMode::InteractiveFiction];

fn option_of(options: &[OptionTag], id: &str) -> Option<OptionTag> {
    options.iter().find(|option| option.value == id).cloned()
}

fn texts_of_class(html: &str, class: &str) -> Vec<String> {
    let marker = format!(r#"class="{class}""#);
    html.match_indices(&marker)
        .map(|(at, _)| {
            let after_tag = &html[at + marker.len()..];
            let text = &after_tag[after_tag.find('>').expect("the tag closes") + 1..];
            text[..text.find('<').expect("the element closes")]
                .trim()
                .to_string()
        })
        .collect()
}

fn select_in_stored_game(
    state: &chronicler_engine::adapters::driving::http::AppState,
    storage: &Storage,
    preset_type: PresetType,
    id: &str,
) {
    let mut game = storage
        .get_game(active_game_of(state).0)
        .expect("the Game row reads back")
        .expect("the Game exists");
    game.settings
        .presets
        .set_preset_id(preset_type, id.to_string());
    set_game_settings_row(storage, &game);
}

fn save_presets(
    state: &chronicler_engine::adapters::driving::http::AppState,
    presets: &[(PresetType, &str, &[NarratorMode])],
) {
    for (preset_type, id, modes) in presets {
        state
            .prompt_preset_service
            .save_preset(&picker_preset(*preset_type, id, modes.to_vec()))
            .expect("save the preset");
    }
}

// [docs/specs/games.md] SCENARIO: 35
#[tokio::test]
async fn test_the_game_settings_form_shows_the_display_name_world_persona_and_game_settings_http() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let stored_world = active_game(&state).world_key;
    storage
        .seed_world(
            &WorldCard {
                key: stored_world,
                narrator_mode: NarratorMode::Novel,
                narrative_perspective: NarrativePerspective::Second,
                narrative_tense: NarrativeTense::Past,
                options_always_on: false,
                ..TestWorld::minimal()
            },
            &TestMap::single_room("start"),
        )
        .expect("test setup: the World of the Game seeds");
    save_presets(
        &state,
        &[
            (PresetType::System, "own_system", &BOTH_MODES),
            (PresetType::Quantifier, "own_quantifier", &BOTH_MODES),
            (
                PresetType::ObjectiveCheck,
                "own_objective_check",
                &BOTH_MODES,
            ),
            (PresetType::Impersonate, "own_impersonate", &BOTH_MODES),
            (PresetType::Options, "own_options", &[]),
        ],
    );
    let mut game = active_game(&state);
    game.display_name = "The Long Road".to_string();
    game.settings.narrator_mode = NarratorMode::InteractiveFiction;
    game.settings.narrative_perspective = NarrativePerspective::Third;
    game.settings.narrative_tense = NarrativeTense::Present;
    game.settings.options_always_on = true;
    game.settings.authors_note = "Nobody in this world can lie.".to_string();
    for (preset_type, id) in [
        (PresetType::System, "own_system"),
        (PresetType::Quantifier, "own_quantifier"),
        (PresetType::ObjectiveCheck, "own_objective_check"),
        (PresetType::Impersonate, "own_impersonate"),
        (PresetType::Options, "own_options"),
    ] {
        game.settings
            .presets
            .set_preset_id(preset_type, id.to_string());
    }
    set_game_settings_row(&storage, &game);
    let app = build_router(state);

    let html = fetch_body(&app, &format!("/fragment/games/{}/settings", game.id)).await;

    assert!(
        html.contains("data-dialog-form")
            && html.contains(r#"<h2 id="edit-dialog-title">Game settings</h2>"#),
        "the form is a dialog form titled Game settings: {html}"
    );
    assert!(
        html.contains(&format!(r#"hx-post="/games/{}/settings""#, game.id)),
        "the form posts to the Save of the Game settings: {html}"
    );
    let name = opening_tag_of_id(&html, "game-settings-name").expect("the name field renders");
    assert!(
        name.contains(r#"name="display_name""#)
            && name.contains(r#"value="The Long Road""#)
            && name.contains(" required"),
        "the name field holds the Display name and is required: {name}"
    );
    assert_eq!(
        texts_of_class(&html, "game-settings-fixed"),
        [game.world_name.clone(), game.persona_name.clone()],
        "the form shows the World and the Persona of the Game: {html}"
    );
    assert!(
        !html.contains(r#"name="world_key""#) && !html.contains(r#"name="persona_key""#),
        "the World and the Persona are text, not fields: {html}"
    );
    for (select_id, value) in [
        ("game-settings-mode", "interactive_fiction"),
        ("game-settings-perspective", "third"),
        ("game-settings-tense", "present"),
        ("game-settings-system", "own_system"),
        ("game-settings-quantifier", "own_quantifier"),
        ("game-settings-objective-check", "own_objective_check"),
        ("game-settings-impersonate", "own_impersonate"),
        ("game-settings-options", "own_options"),
    ] {
        assert_eq!(selected_value(&html, select_id), value, "{select_id}");
    }
    let options_always_on =
        opening_tag_of_id(&html, "game-settings-options-always-on").expect("the checkbox renders");
    assert!(
        options_always_on.contains(r#"name="options_always_on""#)
            && options_always_on.contains(r#"value="true""#)
            && options_always_on.contains(" checked"),
        "the checkbox shows the Game's setting: {options_always_on}"
    );
    let note_tag = opening_tag_of_id(&html, "game-settings-authors-note")
        .expect("the Author's Note field renders");
    assert!(
        note_tag.starts_with("<textarea") && note_tag.contains(r#"name="authors_note""#),
        "the Author's Note is a text area: {note_tag}"
    );
    let note_start = html.find(&note_tag).unwrap() + note_tag.len();
    let note_end = note_start + html[note_start..].find("</textarea>").unwrap();
    assert_eq!(
        &html[note_start..note_end],
        "\nNobody in this world can lie.",
        "the text area holds the Game's Author's Note after the line break that a browser drops"
    );
    let advanced_start = html
        .find(r#"<details class="game-settings-advanced""#)
        .unwrap_or_else(|| panic!("the presets sit in the Advanced details: {html}"));
    let advanced = &html[advanced_start..];
    let advanced_tag = &advanced[..advanced.find('>').unwrap()];
    assert!(
        !advanced_tag.contains(" open"),
        "Advanced is closed: {advanced_tag}"
    );
    let advanced = &advanced[..advanced.find("</details>").unwrap()];
    for name in [
        "system_preset_id",
        "quantifier_preset_id",
        "objective_check_preset_id",
        "impersonate_preset_id",
        "options_preset_id",
    ] {
        assert!(
            advanced.contains(&format!(r#"name="{name}""#)),
            "Advanced holds {name}: {advanced}"
        );
    }
    assert!(
        html.contains("data-error-slot=")
            && html.contains(r#"<button type="submit" class="btn-primary">Save</button>"#)
            && html.contains("data-close-dialog"),
        "the form has an error slot, a Save control and a Cancel control: {html}"
    );
    let mode_select =
        opening_tag_of_id(&html, "game-settings-mode").expect("the Narrator Mode select renders");
    assert_eq!(
        attribute_value(&mode_select, "aria-describedby").as_deref(),
        Some("game-settings-mode-description game-settings-mode-hint"),
        "the Narrator Mode select names its sentence and its hint: {mode_select}"
    );
    assert!(
        html.contains(r#"<p class="game-settings-description" id="game-settings-mode-description">You type short Actions. The narrator turns them into what your Persona does and says.</p>"#),
        "the form says what the narrator does in the chosen Mode: {html}"
    );
    assert!(
        html.contains(r#"<p class="game-settings-hint" id="game-settings-mode-hint">Changing the Mode also sets the Perspective and the prompt presets to that Mode's defaults.</p>"#),
        "a Mode change says that it sets the Perspective and the prompt presets: {html}"
    );
}

fn world_with_its_own_settings() -> WorldCard {
    let base = TestDataBuilder::default_test().build();
    WorldCard {
        narrator_mode: NarratorMode::Novel,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Present,
        options_always_on: true,
        ..(*base.world).clone()
    }
}

fn settings_with_novel_mode_presets() -> AppSettings {
    let mut settings = AppSettings::default();
    settings.mode_preset_registry.set_bundle(ModePresetBundle {
        mode: NarratorMode::Novel,
        system_prompt_preset_id: "system_novel_choice".to_string(),
        quantifier_prompt_preset_id: "quantifier_novel_choice".to_string(),
        objective_check_prompt_preset_id: "objective_check_novel_choice".to_string(),
        impersonate_prompt_preset_id: "impersonate_novel_choice".to_string(),
        options_prompt_preset_id: "options_novel_choice".to_string(),
    });
    settings
}

fn save_novel_mode_presets(state: &chronicler_engine::adapters::driving::http::AppState) {
    save_presets(
        state,
        &[
            (
                PresetType::System,
                "system_novel_choice",
                &[NarratorMode::Novel],
            ),
            (
                PresetType::Quantifier,
                "quantifier_novel_choice",
                &BOTH_MODES,
            ),
            (
                PresetType::ObjectiveCheck,
                "objective_check_novel_choice",
                &BOTH_MODES,
            ),
            (
                PresetType::Impersonate,
                "impersonate_novel_choice",
                &BOTH_MODES,
            ),
            (PresetType::Options, "options_novel_choice", &BOTH_MODES),
        ],
    );
}

// [docs/specs/games.md] SCENARIO: 36
#[tokio::test]
async fn test_the_new_game_form_lists_the_worlds_and_personas_and_starts_from_the_first_world_http()
{
    let (state, storage) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .world(world_with_its_own_settings())
            .build(),
    )
    .settings(settings_with_novel_mode_presets())
    .build_service_with_storage();
    let app = build_router(state.clone());
    save_novel_mode_presets(&state);
    let mut stored_game = active_game(&state);
    stored_game.settings.narrator_mode = NarratorMode::InteractiveFiction;
    stored_game.settings.narrative_perspective = NarrativePerspective::Third;
    stored_game.settings.narrative_tense = NarrativeTense::Past;
    stored_game.settings.options_always_on = false;
    set_game_settings_row(&storage, &stored_game);
    let settings = state.settings().expect("read the settings");
    let novel = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::Novel);
    let game_presets = active_game(&state).settings.presets;
    for (new_game_preset, game_preset) in [
        (&novel.system_prompt_preset_id, &game_presets.system_id),
        (
            &novel.quantifier_prompt_preset_id,
            &game_presets.quantifier_id,
        ),
        (
            &novel.objective_check_prompt_preset_id,
            &game_presets.objective_check_id,
        ),
        (
            &novel.impersonate_prompt_preset_id,
            &game_presets.impersonate_id,
        ),
        (&novel.options_prompt_preset_id, &game_presets.options_id),
    ] {
        assert_ne!(
            new_game_preset, game_preset,
            "test setup: the active Game has other presets"
        );
    }

    let html = fetch_body(&app, "/fragment/games/new").await;

    assert!(
        html.contains("data-dialog-form")
            && html.contains(r#"<h2 id="edit-dialog-title">New Game</h2>"#),
        "the form is a dialog form titled New Game: {html}"
    );
    assert!(
        html.contains(r#"hx-post="/games""#),
        "the form posts to the create route: {html}"
    );
    let name = opening_tag_of_id(&html, "game-settings-name").expect("the name field renders");
    assert!(
        name.contains(r#"name="display_name""#)
            && !name.contains("value=")
            && !name.contains(" required"),
        "the name field is empty and not required: {name}"
    );
    assert!(
        option_of(&options_of_select(&html, "game-settings-world"), "test").is_some(),
        "the World select lists the seeded World: {html}"
    );
    assert!(
        option_of(
            &options_of_select(&html, "game-settings-persona"),
            "test_player"
        )
        .is_some(),
        "the Persona select lists the seeded Persona: {html}"
    );
    for (select_id, value) in [
        ("game-settings-mode", "novel".to_string()),
        ("game-settings-perspective", "second".to_string()),
        ("game-settings-tense", "present".to_string()),
        (
            "game-settings-system",
            novel.system_prompt_preset_id.clone(),
        ),
        (
            "game-settings-quantifier",
            novel.quantifier_prompt_preset_id.clone(),
        ),
        (
            "game-settings-objective-check",
            novel.objective_check_prompt_preset_id.clone(),
        ),
        (
            "game-settings-impersonate",
            novel.impersonate_prompt_preset_id.clone(),
        ),
        (
            "game-settings-options",
            novel.options_prompt_preset_id.clone(),
        ),
    ] {
        assert_eq!(selected_value(&html, select_id), value, "{select_id}");
    }
    assert!(
        opening_tag_of_id(&html, "game-settings-options-always-on")
            .expect("the checkbox renders")
            .contains(" checked"),
        "the checkbox shows the World's setting: {html}"
    );
    assert!(
        html.contains("data-error-slot=")
            && html
                .contains(r#"<button type="submit" class="btn-primary">Start New Game</button>"#)
            && html.contains("data-close-dialog"),
        "the form has an error slot, a Start New Game control and a Cancel control: {html}"
    );
}

// [docs/specs/games.md] SCENARIO: 37
#[tokio::test]
async fn test_new_game_form_has_no_form_when_no_world_exists() {
    let app = TestAppBuilder::default_test().skip_seeding(true).build();

    let html = fetch_body(&app, "/fragment/games/new").await;

    assert!(
        html.contains("No worlds available"),
        "the body says that no World is available: {html}"
    );
    assert!(!html.contains("<form"), "the body has no form: {html}");
}

// [docs/specs/games.md] SCENARIO: 38
#[tokio::test]
async fn test_the_preset_selects_name_the_modes_hide_the_others_and_keep_the_games_preset_http() {
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    let app = build_router(state.clone());
    let game_id = active_game_of(&state).0;
    let form_uri = format!("/fragment/games/{game_id}/settings");
    let selects = [
        (PresetType::System, "game-settings-system"),
        (PresetType::Quantifier, "game-settings-quantifier"),
        (PresetType::ObjectiveCheck, "game-settings-objective-check"),
        (PresetType::Impersonate, "game-settings-impersonate"),
        (PresetType::Options, "game-settings-options"),
    ];
    for (preset_type, select_id) in selects {
        let id = |kind: &str| format!("{select_id}_{kind}");
        let (novel_only, if_only, both_modes) = (id("novel_only"), id("if_only"), id("both_modes"));
        save_presets(
            &state,
            &[
                (preset_type, &novel_only, &[NarratorMode::Novel]),
                (preset_type, &if_only, &[NarratorMode::InteractiveFiction]),
                (preset_type, &both_modes, &BOTH_MODES),
            ],
        );

        select_in_stored_game(&state, &storage, preset_type, &both_modes);
        let options = options_of_select(&fetch_body(&app, &form_uri).await, select_id);
        let novel_option =
            option_of(&options, &novel_only).expect("the Novel-only preset is listed");
        let if_option = option_of(&options, &if_only).expect("the IF-only preset is listed");
        let both_option =
            option_of(&options, &both_modes).expect("the preset of both modes is listed");
        assert_eq!(novel_option.modes(), ["novel"], "{select_id}: {options:?}");
        assert_eq!(
            if_option.modes(),
            ["interactive_fiction"],
            "{select_id}: {options:?}"
        );
        assert_eq!(
            both_option.modes(),
            ["novel", "interactive_fiction"],
            "{select_id}: {options:?}"
        );
        assert!(
            if_option.hidden(),
            "{select_id} hides the IF-only preset: {options:?}"
        );
        assert!(
            !novel_option.hidden() && !both_option.hidden(),
            "{select_id} shows the presets that Novel allows: {options:?}"
        );
        assert!(both_option.selected(), "{select_id}: {options:?}");
        assert_eq!(
            options.iter().filter(|option| option.selected()).count(),
            1,
            "{select_id} selects one option: {options:?}"
        );
        assert!(
            options
                .iter()
                .all(|option| !option.label.contains("(missing)")),
            "{select_id} shows no missing entry for a stored selection: {options:?}"
        );

        select_in_stored_game(&state, &storage, preset_type, &if_only);
        let options = options_of_select(&fetch_body(&app, &form_uri).await, select_id);
        let if_option = option_of(&options, &if_only).expect("the IF-only preset is listed");
        assert!(
            if_option.selected() && !if_option.hidden(),
            "{select_id} keeps a selected preset that the mode does not allow: {options:?}"
        );
        assert_eq!(
            if_option.modes(),
            ["interactive_fiction"],
            "{select_id}: the Game's own preset names only the modes it allows: {options:?}"
        );

        select_in_stored_game(&state, &storage, preset_type, "gone");
        let options = options_of_select(&fetch_body(&app, &form_uri).await, select_id);
        let first = options.first().expect("the select has options");
        assert_eq!(
            (first.value.as_str(), first.label.as_str(), first.selected()),
            ("gone", "(missing) gone", true),
            "{select_id} puts the missing selection first, selected: {options:?}"
        );
        assert_eq!(first.modes(), ["novel"], "{select_id}: {options:?}");
    }
}

fn json_attribute(tag: &str, name: &str) -> serde_json::Value {
    let text = attribute_value(tag, name).unwrap_or_else(|| panic!("{tag} carries {name}"));
    serde_json::from_str(&text).unwrap_or_else(|e| panic!("{name} is JSON ({e}): {text}"))
}

fn form_tag(html: &str) -> String {
    let start = html
        .find("<form")
        .unwrap_or_else(|| panic!("a form renders: {html}"));
    html[start..start + html[start..].find('>').unwrap() + 1].to_string()
}

// [docs/specs/games.md] SCENARIO: 39
#[tokio::test]
async fn test_the_game_settings_form_carries_the_world_and_mode_defaults_http() {
    let mut settings = AppSettings::default();
    settings.mode_preset_registry.set_bundle(ModePresetBundle {
        mode: NarratorMode::InteractiveFiction,
        system_prompt_preset_id: "system_if_default".to_string(),
        quantifier_prompt_preset_id: "quantifier_if_choice".to_string(),
        objective_check_prompt_preset_id: "objective_check_default".to_string(),
        impersonate_prompt_preset_id: "impersonate_if_choice".to_string(),
        options_prompt_preset_id: "options_if_choice".to_string(),
    });
    settings.mode_preset_registry.set_bundle(ModePresetBundle {
        mode: NarratorMode::Novel,
        system_prompt_preset_id: "system_novel_choice".to_string(),
        quantifier_prompt_preset_id: "quantifier_novel_choice".to_string(),
        objective_check_prompt_preset_id: "objective_check_default".to_string(),
        impersonate_prompt_preset_id: "impersonate_novel_choice".to_string(),
        options_prompt_preset_id: "options_novel_choice".to_string(),
    });
    let (state, storage) = TestAppBuilder::default_test()
        .settings(settings.clone())
        .build_service_with_storage();
    storage
        .seed_world(
            &WorldCard {
                narrative_perspective: NarrativePerspective::Third,
                options_always_on: true,
                ..if_world()
            },
            &TestMap::single_room("start"),
        )
        .expect("seed the IF world");
    storage
        .seed_world(
            &WorldCard {
                narrator_mode: NarratorMode::Novel,
                narrative_perspective: NarrativePerspective::Second,
                narrative_tense: NarrativeTense::Past,
                options_always_on: false,
                ..TestWorld::minimal()
            },
            &TestMap::single_room("start"),
        )
        .expect("seed the Novel world");
    let app = build_router(state.clone());
    let novel = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::Novel);
    let interactive = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::InteractiveFiction);
    let game_presets = active_game(&state).settings.presets;
    for (preset_id, game_preset_id) in [
        (&novel.system_prompt_preset_id, &game_presets.system_id),
        (
            &novel.quantifier_prompt_preset_id,
            &game_presets.quantifier_id,
        ),
        (
            &novel.impersonate_prompt_preset_id,
            &game_presets.impersonate_id,
        ),
        (
            &interactive.quantifier_prompt_preset_id,
            &game_presets.quantifier_id,
        ),
        (
            &interactive.impersonate_prompt_preset_id,
            &game_presets.impersonate_id,
        ),
        (&novel.options_prompt_preset_id, &game_presets.options_id),
        (
            &interactive.options_prompt_preset_id,
            &game_presets.options_id,
        ),
    ] {
        assert_ne!(
            preset_id, game_preset_id,
            "test setup: no preset is the Game's"
        );
    }
    assert_ne!(
        novel.quantifier_prompt_preset_id,
        interactive.quantifier_prompt_preset_id
    );

    let html = fetch_body(&app, "/fragment/games/new").await;

    let worlds = options_of_select(&html, "game-settings-world");
    let if_option = option_of(&worlds, "if_world").expect("the IF World is listed");
    assert_eq!(
        json_attribute(&if_option.tag, "data-settings"),
        serde_json::json!({
            "narrator_mode": "interactive_fiction",
            "narrative_perspective": "third",
            "narrative_tense": "present",
            "options_always_on": "true",
            "system_preset_id": interactive.system_prompt_preset_id,
            "quantifier_preset_id": interactive.quantifier_prompt_preset_id,
            "objective_check_preset_id": interactive.objective_check_prompt_preset_id,
            "impersonate_preset_id": interactive.impersonate_prompt_preset_id,
            "options_preset_id": interactive.options_prompt_preset_id,
        }),
        "the IF World carries its Game settings, and no Author's Note"
    );
    let test_option = option_of(&worlds, "test").expect("the test World is listed");
    assert_eq!(
        json_attribute(&test_option.tag, "data-settings"),
        serde_json::json!({
            "narrator_mode": "novel",
            "narrative_perspective": "second",
            "narrative_tense": "past",
            "options_always_on": null,
            "system_preset_id": novel.system_prompt_preset_id,
            "quantifier_preset_id": novel.quantifier_prompt_preset_id,
            "objective_check_preset_id": novel.objective_check_prompt_preset_id,
            "impersonate_preset_id": novel.impersonate_prompt_preset_id,
            "options_preset_id": novel.options_prompt_preset_id,
        }),
        "the Novel World carries its Game settings, and no Author's Note"
    );
    let mode_defaults = serde_json::json!({
        "novel": {
            "narrative_perspective": "third",
            "system_preset_id": novel.system_prompt_preset_id,
            "quantifier_preset_id": novel.quantifier_prompt_preset_id,
            "objective_check_preset_id": novel.objective_check_prompt_preset_id,
            "impersonate_preset_id": novel.impersonate_prompt_preset_id,
            "options_preset_id": novel.options_prompt_preset_id,
        },
        "interactive_fiction": {
            "narrative_perspective": "second",
            "system_preset_id": interactive.system_prompt_preset_id,
            "quantifier_preset_id": interactive.quantifier_prompt_preset_id,
            "objective_check_preset_id": interactive.objective_check_prompt_preset_id,
            "impersonate_preset_id": interactive.impersonate_prompt_preset_id,
            "options_preset_id": interactive.options_prompt_preset_id,
        },
    });
    assert_eq!(
        json_attribute(&form_tag(&html), "data-mode-defaults"),
        mode_defaults,
        "the New Game form carries the defaults of each mode"
    );

    let game_id = active_game_of(&state).0;
    let edit = fetch_body(&app, &format!("/fragment/games/{game_id}/settings")).await;
    assert_eq!(
        json_attribute(&form_tag(&edit), "data-mode-defaults"),
        mode_defaults,
        "the Game settings form carries the defaults of each mode"
    );
}

fn labels_of(html: &str, select_id: &str) -> Vec<String> {
    options_of_select(html, select_id)
        .into_iter()
        .map(|option| option.label)
        .collect()
}

// [docs/specs/games.md] SCENARIO: 40
#[tokio::test]
async fn test_the_new_game_form_lists_the_active_games_world_first_then_the_others_by_name_http() {
    let storage = std::sync::Arc::new(empty_sqlite_storage());
    for (key, name) in [("a_zulu", "Zulu World"), ("z_alpha", "alpha World")] {
        storage
            .seed_world(&world_with_key(key, name), &TestMap::single_room("start"))
            .expect("seed a World");
    }
    let (state, _storage) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .world(WorldCard {
                narrator_mode: NarratorMode::InteractiveFiction,
                ..world_with_key("mid", "Mid World")
            })
            .build(),
    )
    .storage(storage)
    .build_service_with_storage();
    let app = build_router(state);

    let html = fetch_body(&app, "/fragment/games/new").await;

    assert_eq!(
        labels_of(&html, "game-settings-world"),
        ["Mid World", "alpha World", "Zulu World"]
    );
    assert_eq!(
        chosen_value(&html, "game-settings-world"),
        "mid",
        "the client shows the World of the active Game as chosen"
    );
    assert_eq!(
        selected_value(&html, "game-settings-mode"),
        "interactive_fiction",
        "the form starts from the Game settings of the active Game's World"
    );
}

// [docs/specs/games.md] SCENARIO: 41
#[tokio::test]
async fn test_the_new_game_form_lists_the_worlds_by_name_when_no_game_is_active_http() {
    let (state, storage) = TestAppBuilder::default_test()
        .skip_seeding(true)
        .build_service_with_storage();
    for (key, name) in [
        ("a_zulu", "Zulu World"),
        ("mid", "Mid World"),
        ("z_alpha", "alpha World"),
    ] {
        storage
            .seed_world(&world_with_key(key, name), &TestMap::single_room("start"))
            .expect("seed a World");
    }
    let app = build_router(state);

    let html = fetch_body(&app, "/fragment/games/new").await;

    assert_eq!(
        labels_of(&html, "game-settings-world"),
        ["alpha World", "Mid World", "Zulu World"]
    );
}

// [docs/specs/games.md] SCENARIO: 42
#[tokio::test]
async fn test_the_new_game_form_lists_the_personas_by_name_http() {
    let (state, storage) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .persona(persona_with_key("mid", "Mid Persona"))
            .build(),
    )
    .build_service_with_storage();
    for (key, name) in [("a_zulu", "Zulu Persona"), ("z_alpha", "alpha Persona")] {
        storage
            .seed_persona(key, None, &persona_with_key(key, name))
            .expect("seed a Persona");
    }
    let app = build_router(state);

    let html = fetch_body(&app, "/fragment/games/new").await;

    assert_eq!(
        labels_of(&html, "game-settings-persona"),
        ["alpha Persona", "Mid Persona", "Zulu Persona"]
    );
}

// [docs/specs/games.md] SCENARIO: 43
#[tokio::test]
async fn test_a_world_option_of_the_new_game_form_shows_the_worlds_name_alone_http() {
    let description = "The house stands three hundred years above the tide, and every window \
                     keeps a different promise about the sea below it. The kitchen door \
                     opens on the cliff path, and the path ends nowhere.";
    let (state, storage) = TestAppBuilder::default_test()
        .skip_seeding(true)
        .build_service_with_storage();
    storage
        .seed_world(
            &WorldCard {
                description: description.to_string(),
                ..world_with_key("long_world", "Long World")
            },
            &TestMap::single_room("start"),
        )
        .expect("seed the World");
    let app = build_router(state);

    let html = fetch_body(&app, "/fragment/games/new").await;

    let worlds = options_of_select(&html, "game-settings-world");
    let option = option_of(&worlds, "long_world").expect("the World is listed");
    assert_eq!(
        option.label, "Long World",
        "the option shows the name of the World and nothing of its description"
    );
    assert_eq!(
        attribute_value(&option.tag, "title"),
        None,
        "a title attribute would show the description as a tooltip over the dialog"
    );
    assert_eq!(
        attribute_value(&option.tag, "data-description"),
        Some(description.to_string()),
        "the dialog script reads the description from the option, and shows it under the select"
    );
}

// [docs/specs/games.md] SCENARIO: 51
#[tokio::test]
async fn test_the_new_game_form_groups_chosen_world_personas_first_and_hides_other_worlds_http() {
    let (state, storage) = TestAppBuilder::with_data(
        TestDataBuilder::default_test()
            .world(world_with_key("world_a", "World A"))
            .persona(persona_with_key("quinn", "Quinn"))
            .build(),
    )
    .build_service_with_storage();
    let world_a_id = storage.require_world("world_a").unwrap().world_id;
    let world_b_id = storage
        .seed_world(
            &world_with_key("world_b", "World B"),
            &TestMap::single_room("start"),
        )
        .unwrap();
    storage
        .seed_persona("zara", Some(world_a_id), &persona_with_key("zara", "Zara"))
        .unwrap();
    storage
        .seed_persona("ada", Some(world_a_id), &persona_with_key("ada", "Ada"))
        .unwrap();
    storage
        .seed_persona(
            "beatrice",
            Some(world_b_id),
            &persona_with_key("beatrice", "Beatrice"),
        )
        .unwrap();
    storage
        .seed_persona("adam", None, &persona_with_key("adam", "Adam"))
        .unwrap();

    let app = build_router(state);
    let html = fetch_body(&app, "/fragment/games/new").await;

    let world_group_pos = html
        .find(r#"<optgroup label="World Personas""#)
        .expect("World Personas optgroup must render");
    let free_group_pos = html
        .find(r#"<optgroup label="Free Personas""#)
        .expect("Free Personas optgroup must render");
    assert!(
        world_group_pos < free_group_pos,
        "World Personas must appear before Free Personas: {html}"
    );

    let options = options_of_select(&html, "game-settings-persona");
    let labels: Vec<&str> = options.iter().map(|opt| opt.label.as_str()).collect();
    assert_eq!(labels, ["Ada", "Zara", "Beatrice", "Adam", "Quinn"]);

    let ada = option_of(&options, "ada").unwrap();
    let zara = option_of(&options, "zara").unwrap();
    let beatrice = option_of(&options, "beatrice").unwrap();
    let adam = option_of(&options, "adam").unwrap();
    let quinn = option_of(&options, "quinn").unwrap();

    assert_eq!(
        attribute_value(&ada.tag, "data-world").as_deref(),
        Some("world_a")
    );
    assert_eq!(
        attribute_value(&zara.tag, "data-world").as_deref(),
        Some("world_a")
    );
    assert_eq!(
        attribute_value(&beatrice.tag, "data-world").as_deref(),
        Some("world_b")
    );
    assert_eq!(
        attribute_value(&adam.tag, "data-world").as_deref(),
        Some("")
    );
    assert_eq!(
        attribute_value(&quinn.tag, "data-world").as_deref(),
        Some("")
    );

    assert!(!ada.hidden() && !zara.hidden());
    assert!(beatrice.hidden(), "other World's Persona must start hidden");
    assert!(!adam.hidden() && !quinn.hidden());
    assert_eq!(selected_value(&html, "game-settings-persona"), "ada");
}

// [docs/specs/games.md] SCENARIO: 52
#[tokio::test]
async fn test_new_game_form_shows_empty_state_when_chosen_world_has_no_personas_http() {
    let (state, storage) = TestAppBuilder::default_test()
        .skip_seeding(true)
        .build_service_with_storage();
    storage
        .seed_world(
            &world_with_key("world_empty", "Empty World"),
            &TestMap::single_room("start"),
        )
        .unwrap();
    let other_id = storage
        .seed_world(
            &world_with_key("world_b", "World B"),
            &TestMap::single_room("start"),
        )
        .unwrap();
    storage
        .seed_persona(
            "hero_b",
            Some(other_id),
            &persona_with_key("hero_b", "Hero B"),
        )
        .unwrap();
    let game_id = chronicler_engine::test_support::seed_game_row(
        &storage,
        &chronicler_engine::test_support::test_new_game(
            "Empty World",
            "world_empty",
            "hero_b",
            "Empty Start",
        ),
    );
    state.game_catalogue.switch_game(game_id.0).unwrap();
    let app = build_router(state);

    let html = fetch_body(&app, "/fragment/games/new").await;

    assert!(
        html.contains("No personas available. Create a persona first."),
        "empty state must show when chosen World has no Persona: {html}"
    );
    let empty_div = html
        .find(r#"class="game-settings-persona-empty games-empty""#)
        .expect("empty state element renders");
    let empty_tag = &html[empty_div..empty_div + html[empty_div..].find('>').unwrap() + 1];
    assert!(
        !empty_tag.contains(" hidden"),
        "empty state must be visible: {empty_tag}"
    );
    let picker_div = html
        .find(r#"class="game-settings-persona-picker""#)
        .expect("persona picker wrapper renders");
    let picker_tag = &html[picker_div..picker_div + html[picker_div..].find('>').unwrap() + 1];
    assert!(
        picker_tag.contains(" hidden"),
        "persona picker must start hidden when chosen World has no Persona: {picker_tag}"
    );
    let select_pos = html
        .find(r#"<select id="game-settings-persona""#)
        .expect("select stays in the form so switching to World B can offer Hero B");
    let select_tag = &html[select_pos..select_pos + html[select_pos..].find('>').unwrap() + 1];
    assert!(
        select_tag.contains(" disabled"),
        "persona select must start disabled when chosen World has no Persona: {select_tag}"
    );
    assert!(
        html.contains(
            r#"<button type="submit" class="btn-primary" disabled>Start New Game</button>"#
        ),
        "Start New Game must be disabled when chosen World has no Persona: {html}"
    );
}

// [docs/specs/games.md] SCENARIO: 53
#[tokio::test]
async fn test_new_game_form_does_not_open_when_the_personas_cannot_be_read_http() {
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let app = TestAppBuilder::default_test()
        .storage(Arc::new(storage))
        .build();
    failures.set(
        StorageCall::ListPersonas,
        TestOverride::internal("the personas are unreadable"),
    );

    let (status, body) = fetch_answer(&app, "/fragment/games/new").await;

    assert_eq!(status, StatusCode::INTERNAL_SERVER_ERROR, "{body}");
    assert!(
        body.contains("The form was not opened.") && body.contains("the personas are unreadable"),
        "the body names the failed opener and the failure: {body}"
    );
    assert!(
        !body.contains("No personas available") && !body.contains("data-dialog-form"),
        "a failed read is not the empty Persona state and opens no form: {body}"
    );
}
