use std::sync::Arc;

use axum::http;

use chronicler_engine::adapters::driving::http::builders::router::build_router;
use chronicler_engine::domain::model::character::{
    CharacterCard, CharacterSheet, PersonaCard, Relationship,
};
use chronicler_engine::domain::model::map::{MapDef, Overworld, Region, Room};
use chronicler_engine::domain::model::scenario::StartingScenario;
use chronicler_engine::domain::model::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use chronicler_engine::domain::model::trigger::{
    ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement,
};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{TestAppBuilder, TestMap, empty_sqlite_storage, seed_game_data};

use crate::support::http_fixtures::{world_form_body, world_with_key};
use crate::support::http_requests::{
    assert_answers_nothing, fetch_answer, fetch_body, fetch_part, post_form, response_body,
};
use crate::support::http_assertions::assert_option_selected;

fn if_world() -> WorldCard {
    WorldCard {
        key: "if_world".to_string(),
        name: "IF World".to_string(),
        description: "A world for the update contract tests.".to_string(),
        narrator_mode: NarratorMode::InteractiveFiction,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Past,
        ..Default::default()
    }
}

fn if_world_app() -> (
    axum::Router,
    chronicler_engine::adapters::driving::http::AppState,
) {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage
        .seed_world(&if_world(), &TestMap::single_room("start"))
        .expect("seed IF world");
    (app, state)
}

async fn updated_world(
    state: &chronicler_engine::adapters::driving::http::AppState,
) -> (WorldCard, chronicler_engine::domain::model::map::MapDef) {
    let (_world_id, card, map) = state
        .world_catalogue
        .get_world("if_world")
        .expect("get_world should succeed")
        .expect("the world should exist");
    (card, map)
}

// [docs/specs/worlds.md] SCENARIO: 1
#[tokio::test]
async fn test_world_save_writes_narrator_mode_perspective_and_tense_http() {
    let (app, state) = if_world_app();
    let updated = WorldCard {
        narrator_mode: NarratorMode::Novel,
        narrative_perspective: NarrativePerspective::Third,
        narrative_tense: NarrativeTense::Present,
        ..if_world()
    };

    let resp = post_form(
        &app,
        "/worlds/if_world",
        &world_form_body(&updated, &TestMap::single_room("start")),
    )
    .await;
    assert_answers_nothing(resp).await;

    let (stored, _) = updated_world(&state).await;
    assert_eq!(stored.narrator_mode, NarratorMode::Novel);
    assert_eq!(stored.narrative_perspective, NarrativePerspective::Third);
    assert_eq!(stored.narrative_tense, NarrativeTense::Present);

    let created = WorldCard {
        key: "created_if_world".to_string(),
        name: "Created IF World".to_string(),
        narrator_mode: NarratorMode::InteractiveFiction,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Present,
        ..Default::default()
    };
    let create_resp = post_form(
        &app,
        "/worlds",
        &world_form_body(&created, &TestMap::single_room("start")),
    )
    .await;
    assert_answers_nothing(create_resp).await;

    let stored_created = world_read(&state, "created_if_world");
    assert_eq!(
        stored_created.narrator_mode,
        NarratorMode::InteractiveFiction
    );
    assert_eq!(
        stored_created.narrative_perspective,
        NarrativePerspective::Second
    );
    assert_eq!(stored_created.narrative_tense, NarrativeTense::Present);
}

// [docs/specs/worlds.md] SCENARIO: 2
#[tokio::test]
async fn test_world_save_rejects_missing_or_unknown_mode_perspective_or_tense_http() {
    let (app, state) = if_world_app();
    let base_world = WorldCard {
        name: "Typed Name".to_string(),
        ..if_world()
    };
    let valid_update = world_form_body(&base_world, &TestMap::single_room("start"));

    let missing_tense = valid_update.replace("&narrative_tense=past", "");
    assert!(
        !missing_tense.contains("narrative_tense"),
        "test setup: narrative_tense must be omitted: {missing_tense}"
    );
    let resp = post_form(&app, "/worlds/if_world", &missing_tense).await;
    assert_eq!(resp.status(), http::StatusCode::BAD_REQUEST);
    let body = response_body(resp).await;
    assert!(
        body.contains("The World &quot;Typed Name&quot; was not saved:"),
        "missing field error must name Typed Name: {body}"
    );

    let invalid_mode = valid_update.replace(
        "narrator_mode=interactive_fiction",
        "narrator_mode=warp_drive",
    );
    let resp = post_form(&app, "/worlds/if_world", &invalid_mode).await;
    assert_eq!(resp.status(), http::StatusCode::BAD_REQUEST);
    let body = response_body(resp).await;
    assert!(
        body.contains("The World &quot;Typed Name&quot; was not saved:")
            && body.contains("warp_drive"),
        "unknown mode error must name Typed Name and warp_drive: {body}"
    );

    let (stored, _) = updated_world(&state).await;
    assert_eq!(stored.narrator_mode, NarratorMode::InteractiveFiction);
    assert_eq!(stored.narrative_perspective, NarrativePerspective::Second);
    assert_eq!(stored.narrative_tense, NarrativeTense::Past);

    let create_world = WorldCard {
        key: "rejected_world".to_string(),
        name: "Typed Name".to_string(),
        ..if_world()
    };
    let valid_create = world_form_body(&create_world, &TestMap::single_room("start"));

    let resp = post_form(
        &app,
        "/worlds",
        &valid_create.replace("&narrative_tense=past", ""),
    )
    .await;
    assert_eq!(resp.status(), http::StatusCode::BAD_REQUEST);
    let body = response_body(resp).await;
    assert!(
        body.contains("The World &quot;Typed Name&quot; was not created:"),
        "missing field error on create must name Typed Name: {body}"
    );

    let resp = post_form(
        &app,
        "/worlds",
        &valid_create.replace(
            "narrator_mode=interactive_fiction",
            "narrator_mode=warp_drive",
        ),
    )
    .await;
    assert_eq!(resp.status(), http::StatusCode::BAD_REQUEST);
    let body = response_body(resp).await;
    assert!(
        body.contains("The World &quot;Typed Name&quot; was not created:")
            && body.contains("warp_drive"),
        "unknown mode error on create must name Typed Name and warp_drive: {body}"
    );
    assert!(
        state
            .world_catalogue
            .get_world("rejected_world")
            .expect("get_world should succeed")
            .is_none(),
        "a rejected create must store no World"
    );
}

// [docs/specs/worlds.md] SCENARIO: 6
#[tokio::test]
async fn test_a_world_update_keeps_the_default_scenario_only_while_the_form_holds_it_http() {
    let intro = StartingScenario {
        id: "test_intro".to_string(),
        name: "Intro".to_string(),
        description: "The opening of the World.".to_string(),
        starting_room_id: "start".to_string(),
        text: "You arrive.".to_string(),
        characters_present: vec![],
        fired_triggers: vec![],
        objectives: vec![],
    };
    let world = WorldCard {
        key: "scenario_world".to_string(),
        name: "Scenario World".to_string(),
        scenarios: vec![intro],
        default_scenario_id: Some("test_intro".to_string()),
        ..Default::default()
    };
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let map = TestMap::single_room("start");
    storage
        .seed_world(&world, &map)
        .expect("seed the World with its default Scenario");

    let kept = post_form(
        &app,
        "/worlds/scenario_world",
        &world_form_body(&world, &map),
    )
    .await;
    assert_answers_nothing(kept).await;
    assert_eq!(
        world_read(&state, "scenario_world")
            .default_scenario_id
            .as_deref(),
        Some("test_intro"),
        "the default Scenario pointer survives a form edit that still holds it"
    );

    let without_it = WorldCard {
        scenarios: vec![],
        ..world.clone()
    };
    let removed = post_form(
        &app,
        "/worlds/scenario_world",
        &world_form_body(&without_it, &map),
    )
    .await;
    assert_answers_nothing(removed).await;
    assert_eq!(
        world_read(&state, "scenario_world").default_scenario_id,
        None,
        "a default Scenario that the form no longer holds is cleared"
    );
}

// [docs/specs/worlds.md] SCENARIO: 3
#[tokio::test]
async fn test_world_update_options_toggle_checkbox_grammar_http() {
    let (app, state) = if_world_app();
    let world = if_world();

    let checked = format!(
        "{}&options_always_on=true",
        world_form_body(&world, &TestMap::single_room("start"))
    );
    let resp = post_form(&app, "/worlds/if_world", &checked).await;
    assert!(resp.status().is_success());
    let (stored, _) = updated_world(&state).await;
    assert!(
        stored.options_always_on,
        "a checked box must set the toggle"
    );

    let resp = post_form(
        &app,
        "/worlds/if_world",
        &world_form_body(&world, &TestMap::single_room("start")),
    )
    .await;
    assert!(resp.status().is_success());
    let (reset_stored, _) = updated_world(&state).await;
    assert!(
        !reset_stored.options_always_on,
        "an absent field must reset the toggle to false"
    );
}

// [docs/specs/worlds.md] SCENARIO: 4
#[tokio::test]
async fn test_world_edit_form_renders_mode_perspective_and_tense_selects_http() {
    let (app, _state) = if_world_app();

    let html = fetch_body(&app, "/worlds/if_world/edit").await;
    assert!(
        html.contains("Edit World"),
        "the edit form must render, not the create form: {html}"
    );
    assert!(
        html.contains(r#"hx-post="/worlds/if_world""#),
        "the edit form must post to the World update route: {html}"
    );
    assert!(
        !html.contains("<fieldset") && !html.contains("<legend"),
        "the edit form renders plain fields with no fieldset or legend: {html}"
    );
    assert!(
        !html.contains("Cancel applies to") && !html.contains("saved-flag"),
        "the edit form carries no split-save copy or auto-save flag: {html}"
    );
    assert!(
        html.contains(
            "New Games in this World start with this Narrator Mode, Perspective and Tense."
        ),
        "the edit form must show the hint under the three selects: {html}"
    );

    let form_end = html.find("</form>").expect("edit form must close");
    for name in ["narrator_mode", "narrative_perspective", "narrative_tense"] {
        let needle = format!(r#"<select name="{name}""#);
        let pos = html
            .find(&needle)
            .unwrap_or_else(|| panic!("the {name} select must be rendered: {html}"));
        assert!(
            pos < form_end,
            "the {name} select must sit inside the form: {html}"
        );
    }

    assert_option_selected(
        &html,
        "interactive_fiction",
        "the stored Interactive Fiction mode must render selected",
    );
    assert_option_selected(
        &html,
        "second",
        "the stored Second-person perspective must render selected",
    );
    assert_option_selected(&html, "past", "the stored Past tense must render selected");

    assert!(
        html.contains("data-dialog-form") && html.contains(r#"<h2 id="edit-dialog-title">"#),
        "the editor is a dialog form with the title that names the dialog: {html}"
    );
    assert!(
        html.contains(r#"data-error-slot="world-form""#),
        "the world form must carry its own error slot: {html}"
    );
    assert!(
        !html.contains("hx-target"),
        "the editor targets no element: its saves swap nothing: {html}"
    );
}

// [docs/specs/worlds.md] SCENARIO: 5
#[tokio::test]
async fn test_the_new_world_form_holds_the_inputs_that_a_world_create_posts_http() {
    let (app, _state) = TestAppBuilder::default_test().build_with_state();

    let html = fetch_body(&app, "/fragment/worlds/new").await;

    assert!(
        html.contains(r#"hx-post="/worlds""#),
        "the New World form posts to the create route: {html}"
    );
    for field in [
        "key",
        "name",
        "description",
        "global_rules",
        "story_frame",
        "writing_style",
        "default_room_image",
        "map_json",
        "scenarios_json",
        "options_always_on",
    ] {
        assert!(
            html.contains(&format!(r#"name="{field}""#)),
            "the New World form holds the {field} input: {html}"
        );
    }
    for name in ["narrator_mode", "narrative_perspective", "narrative_tense"] {
        assert!(
            html.contains(&format!(r#"<select name="{name}""#)),
            "the New World form renders the {name} select: {html}"
        );
    }
    assert!(
        html.contains(
            "New Games in this World start with this Narrator Mode, Perspective and Tense."
        ),
        "the New World form must show the hint under the three selects: {html}"
    );
    assert!(
        !html.contains("<fieldset") && !html.contains("<legend"),
        "the New World form renders plain fields with no fieldset or legend: {html}"
    );
}

// [docs/specs/worlds.md] SCENARIO: 12
#[tokio::test]
async fn test_the_world_list_shows_the_worlds_by_name_http() {
    // Lowercase "apple Orchard" catches case-sensitive sorting, where it would sort last.
    let (state, storage) = TestAppBuilder::default_test().build_service_with_storage();
    for (key, name) in [("z_mist", "Mist Harbour"), ("a_apple", "apple Orchard")] {
        storage
            .seed_world(&world_with_key(key, name), &TestMap::single_room("start"))
            .expect("seed a World");
    }
    let app = build_router(state);

    let html = fetch_part(&app, "worlds").await;

    let position_of = |key: &str| {
        html.find(&format!(r#"id="world-{key}""#))
            .unwrap_or_else(|| panic!("the list has a row for {key}: {html}"))
    };
    assert!(
        position_of("a_apple") < position_of("z_mist")
            && position_of("z_mist") < position_of("test"),
        "the World rows are in name order: {html}"
    );
}

// [docs/specs/worlds.md] SCENARIO: 10
#[tokio::test]
async fn test_worlds_fragment_pluralises_game_count_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();

    let html = fetch_part(&app, "worlds").await;

    assert!(
        html.contains(r#"<li class="world-tree-world" id="world-test">"#),
        "a World node carries a stable id, so a load keeps the node: {html}"
    );
    assert!(
        html.contains(r##"hx-get="/fragment/worlds/new" hx-target="#edit-dialog-body""##)
            && html.contains(r##"hx-get="/worlds/test/edit" hx-target="#edit-dialog-body""##),
        "the Create New World and Edit World controls open the dialog: {html}"
    );
    assert!(
        !html.contains("world-editor") && !html.contains("editor-slot"),
        "the panel renders no editor slot: {html}"
    );
    assert!(
        !html.contains("worlds-panel"),
        "the shell's .worlds-panel is the part: the fragment repeats no root: {html}"
    );
    assert!(
        html.contains("1 Game"),
        "a World with one game must show a singular count: {html}"
    );
    assert!(
        !html.contains("1 Games"),
        "the count must not pluralise a single game: {html}"
    );

    state
        .game_catalogue
        .create_game("test", "test_player", None, None)
        .expect("create a second game");

    let html = fetch_part(&app, "worlds").await;
    assert!(
        html.contains("2 Games"),
        "a World with two games must use the plural count: {html}"
    );
}

// [docs/specs/worlds.md] SCENARIO: 9
#[tokio::test]
async fn test_world_create_existing_key_is_refused_http() {
    let (app, state) = if_world_app();

    let second = WorldCard {
        key: "if_world".to_string(),
        name: "Second World".to_string(),
        description: "A second world that must never be stored.".to_string(),
        ..Default::default()
    };
    let resp = post_form(
        &app,
        "/worlds",
        &world_form_body(&second, &TestMap::single_room("second_room")),
    )
    .await;

    assert_eq!(
        resp.status(),
        http::StatusCode::BAD_REQUEST,
        "a duplicate-key create must be refused"
    );
    let body = response_body(resp).await;
    assert!(
        body.contains("if_world") && body.contains("already exists"),
        "the refusal must name the key and say it exists: {body:?}"
    );

    let (stored, stored_map) = updated_world(&state).await;
    assert_eq!(
        stored.name, "IF World",
        "the existing world must not be overwritten"
    );
    assert_eq!(stored.key, "if_world");
    assert_eq!(
        stored.description, "A world for the update contract tests.",
        "the existing description must not be overwritten"
    );
    assert_eq!(
        stored_map.overworld.regions[0].rooms[0].id, "start",
        "the existing map must not be overwritten"
    );
}

// [docs/specs/worlds.md] SCENARIO: 18
#[tokio::test]
async fn test_world_delete_refusal_pluralises_the_game_count_http() {
    let (app, state) = TestAppBuilder::default_test().build_with_state();

    let resp = post_form(&app, "/worlds/test/delete", "").await;
    assert_eq!(
        resp.status(),
        http::StatusCode::BAD_REQUEST,
        "a refusal is non-2xx, so the row stays and its slot shows the refusal"
    );
    let html = response_body(resp).await;
    assert!(
        html.contains("Cannot delete world with 1 game"),
        "the refusal must count one game in the singular: {html}"
    );
    assert!(
        !html.contains("1 games"),
        "the refusal must not pluralise a single game: {html}"
    );

    state
        .game_catalogue
        .create_game("test", "test_player", None, None)
        .expect("create a second game");

    let html = response_body(post_form(&app, "/worlds/test/delete", "").await).await;
    assert!(
        html.contains("Cannot delete world with 2 games"),
        "the refusal must count two games in the plural: {html}"
    );
    assert!(
        state
            .world_catalogue
            .list_worlds()
            .expect("list worlds")
            .iter()
            .any(|world| world.key == "test"),
        "a refused delete keeps the World"
    );
}

// [docs/specs/worlds.md] SCENARIO: 19
#[tokio::test]
async fn test_world_delete_removes_a_world_with_no_games_http() {
    let (app, state) = if_world_app();

    let resp = post_form(&app, "/worlds/if_world/delete", "").await;
    assert_eq!(resp.status(), http::StatusCode::OK);
    assert_eq!(
        response_body(resp).await,
        "",
        "a delete answers an empty body"
    );
    assert!(
        state
            .world_catalogue
            .get_world("if_world")
            .expect("read the world")
            .is_none(),
        "the deleted World is no longer stored"
    );
    let list = fetch_part(&app, "worlds").await;
    assert!(
        !list.contains(r#"id="world-if_world""#),
        "a following list does not hold the deleted World: {list}"
    );

    let resp = post_form(&app, "/worlds/nonexistent/delete", "").await;
    assert_eq!(resp.status(), http::StatusCode::OK);
    assert_eq!(
        response_body(resp).await,
        "",
        "a delete of an unknown key answers an empty body"
    );
}

enum BrokenField {
    Map,
    Scenarios,
}

fn world_form_with_broken(field: BrokenField) -> String {
    let broken = "{broken".to_string();
    let valid_map = serde_json::to_string(&TestMap::single_room("start")).expect("map serializes");
    let (map, scenarios) = match field {
        BrokenField::Map => (broken, "[]".to_string()),
        BrokenField::Scenarios => (valid_map, broken),
    };
    serde_urlencoded::to_string([
        ("key", "if_world"),
        ("name", "Typed Name"),
        ("description", "d"),
        ("global_rules", ""),
        ("map_json", map.as_str()),
        ("scenarios_json", scenarios.as_str()),
        ("narrator_mode", "novel"),
        ("narrative_perspective", "third"),
        ("narrative_tense", "past"),
    ])
    .expect("form serializes")
}

// [docs/specs/worlds.md] SCENARIO: 7
#[tokio::test]
async fn test_world_update_with_invalid_json_names_the_typed_name_http() {
    let (app, _state) = if_world_app();

    for (field, expected) in [
        (BrokenField::Map, "Invalid map JSON"),
        (BrokenField::Scenarios, "Invalid scenarios JSON"),
    ] {
        let resp = post_form(&app, "/worlds/if_world", &world_form_with_broken(field)).await;

        assert_eq!(resp.status(), http::StatusCode::BAD_REQUEST);
        let body = response_body(resp).await;
        assert!(
            body.contains(&format!(
                "The World &quot;Typed Name&quot; was not saved: {expected}"
            )),
            "the sentence names the typed name and {expected}: {body}"
        );
    }
}

// [docs/specs/worlds.md] SCENARIO: 8
#[tokio::test]
async fn test_world_create_with_invalid_json_names_the_typed_name_http() {
    let (app, _state) = if_world_app();

    for (field, expected) in [
        (BrokenField::Map, "Invalid map JSON"),
        (BrokenField::Scenarios, "Invalid scenarios JSON"),
    ] {
        let resp = post_form(&app, "/worlds", &world_form_with_broken(field)).await;

        assert_eq!(resp.status(), http::StatusCode::BAD_REQUEST);
        let body = response_body(resp).await;
        assert!(
            body.contains(&format!(
                "The World &quot;Typed Name&quot; was not created: {expected}"
            )),
            "the sentence names the typed name and {expected}: {body}"
        );
    }
}

// [docs/specs/worlds.md] SCENARIO: 11
#[tokio::test]
async fn test_world_row_shows_a_shortened_description_http() {
    let storage_world = WorldCard {
        key: "long_world".to_string(),
        name: "Long World".to_string(),
        description: format!("Opening {} WORLD-FINAL-WORD", "lantern ".repeat(60)),
        ..if_world()
    };
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let world_id = storage
        .seed_world(&storage_world, &TestMap::single_room("start"))
        .expect("seed the long World");
    storage
        .seed_character(
            world_id,
            &CharacterCard {
                id: "long_char".to_string(),
                sheet: CharacterSheet {
                    name: "Long Character".to_string(),
                    description: format!("Intro {} CHAR-FINAL-WORD", "velvet ".repeat(60)),
                    ..Default::default()
                },
                inventory: vec![],
                relationships: vec![],
            },
        )
        .expect("seed long Character");

    let world_html = fetch_part(&app, "worlds").await;
    let rail_end = world_html
        .find("</nav>")
        .expect("tree rail closes before preview pane");
    let tree_rail = &world_html[..rail_end];
    assert!(
        !tree_rail.contains("Opening lantern"),
        "the tree shows World names without descriptions: {tree_rail}"
    );
    assert!(
        world_html.contains("WORLD-FINAL-WORD"),
        "the selected World preview shows the full description: {world_html}"
    );

    let (status, group_html) = fetch_answer(
        &app,
        "/screen?parts=worlds&worlds_selection=world:long_world:characters",
    )
    .await;
    assert_eq!(status, http::StatusCode::OK);
    assert!(
        group_html.contains("Intro velvet") && group_html.contains('…'),
        "the group preview row shows the start of the description and a cut mark: {group_html}"
    );
    assert!(
        !group_html.contains("CHAR-FINAL-WORD"),
        "the group preview row does not show the end of a long description: {group_html}"
    );
}

fn world_form_with(key: &str, rules: &str, image: Option<&str>) -> String {
    let mut pairs = vec![
        ("key", key.to_string()),
        ("name", "Form World".to_string()),
        (
            "description",
            "A world for the form field tests.".to_string(),
        ),
        ("global_rules", rules.to_string()),
        (
            "map_json",
            serde_json::to_string(&TestMap::single_room("start")).expect("map serializes"),
        ),
        ("scenarios_json", "[]".to_string()),
        ("narrator_mode", "novel".to_string()),
        ("narrative_perspective", "third".to_string()),
        ("narrative_tense", "past".to_string()),
    ];
    if let Some(image) = image {
        pairs.push(("default_room_image", image.to_string()));
    }
    serde_urlencoded::to_string(pairs).expect("world form body serializes")
}

fn world_read(
    state: &chronicler_engine::adapters::driving::http::AppState,
    key: &str,
) -> WorldCard {
    let (_world_id, card, _map) = state
        .world_catalogue
        .get_world(key)
        .expect("get_world should succeed")
        .expect("the world should exist");
    card
}

// [docs/specs/worlds.md] SCENARIO: 22
#[tokio::test]
async fn test_world_rules_field_saves_one_rule_per_non_blank_line_http() {
    let (app, state) = if_world_app();
    let rules = "a\n\n  b  \n";

    let updated = post_form(
        &app,
        "/worlds/if_world",
        &world_form_with("if_world", rules, None),
    )
    .await;
    assert_answers_nothing(updated).await;
    assert_eq!(
        world_read(&state, "if_world").global_rules,
        vec!["a".to_string(), "b".to_string()],
        "an update keeps the trimmed non-blank lines, in order"
    );

    let created = post_form(
        &app,
        "/worlds",
        &world_form_with("created_world", rules, None),
    )
    .await;
    assert_answers_nothing(created).await;
    assert_eq!(
        world_read(&state, "created_world").global_rules,
        vec!["a".to_string(), "b".to_string()],
        "a create keeps the trimmed non-blank lines, in order"
    );
}

// [docs/specs/worlds.md] SCENARIO: 23
#[tokio::test]
async fn test_world_default_room_image_field_saves_a_path_and_drops_an_empty_value_http() {
    let (app, state) = if_world_app();

    let with_path = post_form(
        &app,
        "/worlds/if_world",
        &world_form_with("if_world", "", Some("/x.png")),
    )
    .await;
    assert_answers_nothing(with_path).await;
    assert_eq!(
        world_read(&state, "if_world").default_room_image,
        Some("/x.png".to_string()),
        "an update stores the path"
    );

    let with_empty = post_form(
        &app,
        "/worlds/if_world",
        &world_form_with("if_world", "", Some("")),
    )
    .await;
    assert_answers_nothing(with_empty).await;
    assert_eq!(
        world_read(&state, "if_world").default_room_image,
        None,
        "an update with an empty value stores no image"
    );

    let created_with_path = post_form(
        &app,
        "/worlds",
        &world_form_with("with_image", "", Some("/x.png")),
    )
    .await;
    assert_answers_nothing(created_with_path).await;
    assert_eq!(
        world_read(&state, "with_image").default_room_image,
        Some("/x.png".to_string()),
        "a create stores the path"
    );

    let created_with_empty =
        post_form(&app, "/worlds", &world_form_with("no_image", "", Some(""))).await;
    assert_answers_nothing(created_with_empty).await;
    assert_eq!(
        world_read(&state, "no_image").default_room_image,
        None,
        "a create with an empty value stores no image"
    );
}

// [docs/specs/worlds.md] SCENARIO: 20
#[tokio::test]
async fn test_world_delete_deletes_its_world_personas_and_keeps_free_personas_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    let if_world_id = storage
        .seed_world(&if_world(), &TestMap::single_room("start"))
        .expect("seed IF world");
    storage
        .seed_persona(
            "world_hero",
            Some(if_world_id),
            &crate::support::http_fixtures::persona_with_key("world_hero", "World Hero"),
        )
        .expect("seed World Persona");
    storage
        .seed_persona(
            "free_hero",
            None,
            &crate::support::http_fixtures::persona_with_key("free_hero", "Free Hero"),
        )
        .expect("seed free Persona");

    let before_html = fetch_body(&app, "/fragment/games/new").await;
    assert!(
        before_html.contains("World Hero") && before_html.contains("Free Hero"),
        "both Personas appear before delete: {before_html}"
    );

    let resp = post_form(&app, "/worlds/if_world/delete", "").await;
    assert_answers_nothing(resp).await;

    let remaining = state.persona_catalogue.list_personas().unwrap();
    assert!(
        !remaining.iter().any(|p| p.card.key == "world_hero"),
        "World Persona must be deleted with its World"
    );
    assert!(
        remaining.iter().any(|p| p.card.key == "free_hero"),
        "free Persona must survive World delete"
    );
    let after_html = fetch_body(&app, "/fragment/games/new").await;
    assert!(
        !after_html.contains("World Hero") && after_html.contains("Free Hero"),
        "New Game form drops deleted World Persona and keeps free Persona: {after_html}"
    );
}

fn write_seed_world_files(seed_dir: &std::path::Path, key: &str, name: &str) {
    let world_dir = seed_dir.join("worlds").join(key);
    std::fs::create_dir_all(&world_dir).expect("create seed world dir");
    std::fs::write(
        world_dir.join("world.json"),
        format!(
            r#"{{"id": "{key}", "name": "{name}", "description": "Seeded world", "global_rules": [], "map_file": "map.json"}}"#
        ),
    )
    .expect("write world.json");
    std::fs::write(
        world_dir.join("map.json"),
        serde_json::to_string(&TestMap::single_room("start")).expect("serialize map"),
    )
    .expect("write map.json");
}

fn write_seed_persona_file(dir: &std::path::Path, key: &str, name: &str) {
    std::fs::create_dir_all(dir).expect("create seed persona dir");
    std::fs::write(
        dir.join(format!("{key}.json")),
        format!(
            r#"{{"name": "{name}", "description": "d", "personality": "p", "scenario": "s", "example_dialogue": "e", "inventory": []}}"#
        ),
    )
    .expect("write persona json");
}

// [docs/specs/worlds.md] SCENARIO: 21
#[tokio::test]
async fn test_deleted_seeded_world_stays_deleted_across_restart_while_new_world_arrives_http() {
    let seed_dir = tempfile::TempDir::new().expect("seed temp dir");
    write_seed_world_files(seed_dir.path(), "seed_a", "Seed A");
    write_seed_world_files(seed_dir.path(), "other", "Other World");
    write_seed_persona_file(
        &seed_dir.path().join("personas").join("seed_a"),
        "native_a",
        "Native A",
    );
    write_seed_persona_file(&seed_dir.path().join("personas"), "free_hero", "Free Hero");

    let storage = Arc::new(empty_sqlite_storage());
    seed_game_data(&storage, seed_dir.path()).expect("initial boot seed");

    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let list_before_delete = fetch_part(&app, "worlds").await;
    assert!(
        list_before_delete.contains(r#"id="world-seed_a""#),
        "initial seed must populate seed_a: {list_before_delete}"
    );
    let new_game_before = fetch_body(&app, "/fragment/games/new").await;
    assert!(
        new_game_before.contains("Native A"),
        "World Persona of seed_a must appear before delete: {new_game_before}"
    );

    let resp = post_form(&app, "/worlds/seed_a/delete", "").await;
    assert_answers_nothing(resp).await;
    let list_after_delete = fetch_part(&app, "worlds").await;
    assert!(
        !list_after_delete.contains(r#"id="world-seed_a""#),
        "deleted World must leave the Worlds panel: {list_after_delete}"
    );

    write_seed_world_files(seed_dir.path(), "seed_b", "Seed B");
    seed_game_data(&storage, seed_dir.path()).expect("restart boot seed");

    let (restarted_app, _restarted_state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let list_after_restart = fetch_part(&restarted_app, "worlds").await;
    assert!(
        !list_after_restart.contains(r#"id="world-seed_a""#),
        "deleted seeded World must stay absent after restart: {list_after_restart}"
    );
    assert!(
        list_after_restart.contains(r#"id="world-seed_b""#),
        "new seed World must arrive after restart: {list_after_restart}"
    );
    let new_game_html = fetch_body(&restarted_app, "/fragment/games/new").await;
    assert!(
        !new_game_html.contains("Native A") && new_game_html.contains("Free Hero"),
        "World Persona of deleted World must stay absent while free Persona stays: {new_game_html}"
    );
}

async fn fetch_worlds_with_selection(
    app: &axum::Router,
    selection: &str,
) -> (http::StatusCode, String) {
    fetch_answer(
        app,
        &format!(
            "/screen?parts=worlds&worlds_selection={}",
            urlencoding::encode(selection)
        ),
    )
    .await
}

// [docs/specs/worlds.md] SCENARIO: 17
#[tokio::test]
async fn test_worlds_preview_renders_each_tree_item_kind_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let alpha_map = MapDef {
        overworld: Overworld {
            id: "alpha_overworld".to_string(),
            name: "Alpha".to_string(),
            regions: vec![Region {
                id: "manor".to_string(),
                name: "Manor".to_string(),
                rooms: vec![
                    Room::added("entrance_hall", "Entrance Hall", "A grand hall.", None),
                    Room::added("study", "Study", "A quiet study.", None),
                ],
            }],
        },
    };
    let alpha_world = WorldCard {
        key: "alpha".to_string(),
        name: "Alpha World".to_string(),
        description: "Full description of Alpha World.".to_string(),
        global_rules: vec!["Keep the mood tense.".to_string()],
        triggers: vec![
            Trigger {
                key: "gabriella_introduction".to_string(),
                character_id: Some("gabriella".to_string()),
                requirement: Some(TriggerRequirement {
                    operator: ComparisonOperator::Eq,
                    threshold: 0,
                }),
                narration: Some(TriggerNarration {
                    name: "Gabriella Introduction".to_string(),
                    narration_prompt: "Gabriella greets the heir.".to_string(),
                }),
                repeat: false,
                room_id: Some("entrance_hall".to_string()),
                region_id: None,
                loads: Default::default(),
                objective: None,
                after: None,
                nudge: None,
                every: None,
            },
            Trigger {
                key: "carla_check".to_string(),
                character_id: Some("carla".to_string()),
                requirement: Some(TriggerRequirement {
                    operator: ComparisonOperator::Gte,
                    threshold: 2,
                }),
                narration: Some(TriggerNarration {
                    name: "Carla Checks In".to_string(),
                    narration_prompt: "Carla watches the hallway.".to_string(),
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
    let alpha_id = storage
        .seed_world(&alpha_world, &alpha_map)
        .expect("seed Alpha World");
    storage
        .seed_character(
            alpha_id,
            &CharacterCard {
                id: "gabriella".to_string(),
                sheet: CharacterSheet {
                    name: "Gabriella".to_string(),
                    description: "Widow of the estate.".to_string(),
                    personality: "Cunning and poised.".to_string(),
                    scenario: "Waiting in the foyer.".to_string(),
                    example_dialogue: "Welcome home.".to_string(),
                    secrets: "Plans to keep the estate.".to_string(),
                    profile_image: Some("data/images/gabriella.png".to_string()),
                    headshot_image: Some("data/images/gabriella_headshot.png".to_string()),
                },
                inventory: vec!["silver key".to_string()],
                relationships: vec![Relationship {
                    with: "carla".to_string(),
                    static_text: "Distrusts Carla.".to_string(),
                }],
            },
        )
        .expect("seed Gabriella");
    storage
        .seed_character(
            alpha_id,
            &CharacterCard {
                id: "carla".to_string(),
                sheet: CharacterSheet {
                    name: "Carla".to_string(),
                    description: "Bodyguard.".to_string(),
                    ..Default::default()
                },
                inventory: vec![],
                relationships: vec![],
            },
        )
        .expect("seed Carla");
    storage
        .seed_persona(
            "julian",
            Some(alpha_id),
            &PersonaCard {
                key: "julian".to_string(),
                sheet: CharacterSheet {
                    name: "Julian".to_string(),
                    description: "The heir of Alpha.".to_string(),
                    personality: "Observant.".to_string(),
                    scenario: "Just arrived.".to_string(),
                    example_dialogue: "Who is there?".to_string(),
                    secrets: "Carries a sealed letter.".to_string(),
                    profile_image: Some("data/images/julian.png".to_string()),
                    headshot_image: None,
                },
                inventory: vec!["brass key".to_string()],
                ..Default::default()
            },
        )
        .expect("seed Julian");
    storage
        .seed_persona(
            "wanderer",
            None,
            &PersonaCard {
                key: "wanderer".to_string(),
                sheet: CharacterSheet {
                    name: "Mara Vale".to_string(),
                    description: "A free traveler.".to_string(),
                    personality: "Curious.".to_string(),
                    scenario: "Arrives anywhere.".to_string(),
                    example_dialogue: "Good evening.".to_string(),
                    secrets: "Knows every road.".to_string(),
                    profile_image: None,
                    headshot_image: Some("data/images/mara_headshot.png".to_string()),
                },
                inventory: vec!["compass".to_string()],
                ..Default::default()
            },
        )
        .expect("seed Mara");

    let zeta_id = storage
        .seed_world(
            &world_with_key("zeta", "Zeta World"),
            &TestMap::single_room("z_room"),
        )
        .expect("seed Zeta World");
    storage
        .seed_character(
            zeta_id,
            &CharacterCard {
                id: "zeta_spy".to_string(),
                sheet: CharacterSheet {
                    name: "Zeta Spy".to_string(),
                    secrets: "ZETA_ONLY_SECRET".to_string(),
                    ..Default::default()
                },
                inventory: vec![],
                relationships: vec![],
            },
        )
        .expect("seed Zeta character");

    let (status, world_html) = fetch_worlds_with_selection(&app, "world:alpha").await;
    assert_eq!(status, http::StatusCode::OK);
    assert!(world_html.contains("Full description of Alpha World."));
    assert!(world_html.contains("<strong>2</strong><span>Characters</span>"));
    assert!(world_html.contains("<strong>1</strong><span>World Personas</span>"));
    assert!(world_html.contains("<strong>2</strong><span>Triggers</span>"));
    assert!(world_html.contains("<strong>2</strong><span>Rooms</span>"));
    assert!(world_html.contains("0 Games"));
    assert!(!world_html.contains("ZETA_ONLY_SECRET"));

    let (_, chars_html) = fetch_worlds_with_selection(&app, "world:alpha:characters").await;
    assert!(chars_html.contains("Characters of Alpha World"));
    assert!(chars_html.contains("Gabriella") && chars_html.contains("Carla"));

    let (_, personas_html) = fetch_worlds_with_selection(&app, "world:alpha:personas").await;
    assert!(
        personas_html.contains("World Personas of Alpha World") && personas_html.contains("Julian")
    );

    let (_, empty_personas) = fetch_worlds_with_selection(&app, "world:zeta:personas").await;
    assert!(empty_personas.contains("No World Personas yet."));

    let (_, empty_triggers) = fetch_worlds_with_selection(&app, "world:zeta:triggers").await;
    assert!(empty_triggers.contains("No Triggers yet."));

    let (_, triggers_html) = fetch_worlds_with_selection(&app, "world:alpha:triggers").await;
    assert!(triggers_html.contains("The first matching Trigger in this order fires."));
    assert!(triggers_html.contains("Entrance Hall") && triggers_html.contains("0 times"));
    assert!(triggers_html.contains("Gabriella Introduction") && triggers_html.contains("once"));
    assert!(triggers_html.contains("at least 2 times") && triggers_html.contains("every time"));

    let (_, free_html) = fetch_worlds_with_selection(&app, "free").await;
    assert!(free_html.contains("Free Personas") && free_html.contains("Mara Vale"));

    let (_, char_html) = fetch_worlds_with_selection(&app, "world:alpha:character:gabriella").await;
    assert!(char_html.contains("/data/images/gabriella_headshot.png"));
    assert!(char_html.contains("/data/images/gabriella.png"));
    assert!(char_html.contains("Widow of the estate."));
    assert!(char_html.contains("Cunning and poised."));
    assert!(char_html.contains("Waiting in the foyer."));
    assert!(char_html.contains("Welcome home."));
    assert!(char_html.contains("Plans to keep the estate."));
    assert!(char_html.contains("Distrusts Carla."));
    assert!(char_html.contains("silver key"));
    assert!(char_html.contains(r#"data-worlds-sel="world:alpha:trigger:gabriella_introduction""#));
    assert!(!char_html.contains("ZETA_ONLY_SECRET"));

    let (_, wp_html) = fetch_worlds_with_selection(&app, "world:alpha:persona:julian").await;
    assert!(wp_html.contains("World Persona of Alpha World"));
    assert!(wp_html.contains("/data/images/julian.png"));
    assert!(wp_html.contains("Carries a sealed letter."));
    assert!(wp_html.contains("brass key"));

    let (_, fp_html) = fetch_worlds_with_selection(&app, "free:persona:wanderer").await;
    assert!(fp_html.contains("Free Persona (no World)"));
    assert!(fp_html.contains("/data/images/mara_headshot.png"));
    assert!(fp_html.contains("Knows every road."));
    assert!(fp_html.contains("compass"));

    let (_, trig_html) =
        fetch_worlds_with_selection(&app, "world:alpha:trigger:gabriella_introduction").await;
    assert!(trig_html.contains("Trigger of Alpha World"));
    assert!(trig_html.contains("position 1 of 2"));
    assert!(trig_html.contains("Gabriella greets the heir."));
    assert!(trig_html.contains("<code>gabriella_introduction</code>"));
}

// [docs/specs/worlds.md] SCENARIO: 13
#[tokio::test]
async fn test_worlds_preview_flags_missing_character_and_room_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let world = WorldCard {
        key: "flag_world".to_string(),
        name: "Flag World".to_string(),
        triggers: vec![
            Trigger {
                key: "missing_char_trig".to_string(),
                character_id: Some("ghost_char".to_string()),
                requirement: Some(TriggerRequirement {
                    operator: ComparisonOperator::Eq,
                    threshold: 0,
                }),
                narration: Some(TriggerNarration {
                    name: "Missing Char Trigger".to_string(),
                    narration_prompt: "Never fires.".to_string(),
                }),
                repeat: false,
                room_id: None,
                region_id: None,
                loads: Default::default(),
                objective: None,
                after: None,
                nudge: None,
                every: None,
            },
            Trigger {
                key: "missing_room_trig".to_string(),
                character_id: Some("alice".to_string()),
                requirement: Some(TriggerRequirement {
                    operator: ComparisonOperator::Eq,
                    threshold: 0,
                }),
                narration: Some(TriggerNarration {
                    name: "Missing Room Trigger".to_string(),
                    narration_prompt: "Also never fires.".to_string(),
                }),
                repeat: false,
                room_id: Some("lost_room".to_string()),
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
    let world_id = storage
        .seed_world(&world, &TestMap::single_room("start"))
        .expect("seed Flag World");
    storage
        .seed_character(
            world_id,
            &CharacterCard {
                id: "alice".to_string(),
                sheet: CharacterSheet {
                    name: "Alice".to_string(),
                    ..Default::default()
                },
                inventory: vec![],
                relationships: vec![Relationship {
                    with: "ghost_rel".to_string(),
                    static_text: "Remembers someone gone.".to_string(),
                }],
            },
        )
        .expect("seed Alice");

    let (_, triggers_html) = fetch_worlds_with_selection(&app, "world:flag_world:triggers").await;
    assert_eq!(
        triggers_html.matches(r#"class="world-tree-flag""#).count(),
        2,
        "both broken Trigger leaves must be flagged in the tree: {triggers_html}"
    );
    assert!(
        triggers_html.contains("never fires:") && triggers_html.contains("ghost_char"),
        "missing Character Trigger must say never fires: {triggers_html}"
    );
    assert!(
        triggers_html.contains("lost_room"),
        "missing Room Trigger must name the missing Room: {triggers_html}"
    );

    let (_, missing_char_html) =
        fetch_worlds_with_selection(&app, "world:flag_world:trigger:missing_char_trig").await;
    assert!(
        missing_char_html.contains("Kept, but never fires:")
            && missing_char_html.contains("ghost_char")
    );

    let (_, missing_room_html) =
        fetch_worlds_with_selection(&app, "world:flag_world:trigger:missing_room_trig").await;
    assert!(
        missing_room_html.contains("Kept, but never fires:")
            && missing_room_html.contains("lost_room")
    );

    let (_, alice_html) =
        fetch_worlds_with_selection(&app, "world:flag_world:character:alice").await;
    assert!(
        alice_html.contains("names nobody") && alice_html.contains("ghost_rel"),
        "missing relationship target must be flagged: {alice_html}"
    );
}

// [docs/specs/worlds.md] SCENARIO: 14
#[tokio::test]
async fn test_worlds_stale_selection_falls_back_and_empty_worlds_shows_empty_state_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    storage
        .seed_world(
            &world_with_key("alpha", "Alpha World"),
            &TestMap::single_room("a_room"),
        )
        .expect("seed Alpha");
    storage
        .seed_world(
            &world_with_key("beta", "Beta World"),
            &TestMap::single_room("b_room"),
        )
        .expect("seed Beta");

    for stale in [
        "world:beta:character:gone",
        "world:beta:persona:gone",
        "world:beta:trigger:gone",
    ] {
        let (status, html) = fetch_worlds_with_selection(&app, stale).await;
        assert_eq!(status, http::StatusCode::OK, "stale {stale}");
        assert!(
            html.contains(r#"id="world-edit-open-beta""#),
            "stale item in Beta must fall back to Beta World preview: {html}"
        );
    }

    let (status, free_fallback) =
        fetch_worlds_with_selection(&app, "free:persona:deleted_free").await;
    assert_eq!(status, http::StatusCode::OK);
    assert!(free_fallback.contains("<h2>Free Personas</h2>"));

    let (status, world_fallback) = fetch_worlds_with_selection(&app, "world:deleted_world").await;
    assert_eq!(status, http::StatusCode::OK);
    assert!(
        world_fallback.contains(r#"id="world-edit-open-alpha""#),
        "stale World must fall back to the first World: {world_fallback}"
    );

    let empty_app = TestAppBuilder::default_test()
        .storage(Arc::new(empty_sqlite_storage()))
        .skip_seeding(true)
        .build();
    let empty_html = fetch_part(&empty_app, "worlds").await;
    assert!(empty_html.contains("Create New World"));
    assert!(empty_html.contains("Free Personas"));
    assert!(empty_html.contains("No worlds defined."));
}

// [docs/specs/worlds.md] SCENARIO: 15
#[tokio::test]
async fn test_malformed_worlds_selection_answers_400_http() {
    let app = TestAppBuilder::default_test().build();

    for value in ["", "bogus", "world:", "world:test:unknown", "free:other"] {
        let (status, body) = fetch_worlds_with_selection(&app, value).await;
        assert_eq!(
            status,
            http::StatusCode::BAD_REQUEST,
            "worlds_selection={value:?}"
        );
        assert!(
            body.contains("worlds_selection"),
            "worlds_selection={value:?}: body names it: {body}"
        );
        assert!(
            !body.contains("<template"),
            "worlds_selection={value:?}: no part: {body}"
        );
    }
}

// [docs/specs/worlds.md] SCENARIO: 16
#[tokio::test]
async fn test_world_whose_key_holds_colon_can_be_selected_http() {
    let storage = Arc::new(empty_sqlite_storage());
    let (app, _state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .skip_seeding(true)
        .build_with_state();

    let world = WorldCard {
        key: "ns:colon_world".to_string(),
        name: "Colon World".to_string(),
        description: "A World whose key contains a colon.".to_string(),
        triggers: vec![Trigger {
            key: "ns:colon_trig".to_string(),
            character_id: Some("ns:colon_char".to_string()),
            requirement: Some(TriggerRequirement {
                operator: ComparisonOperator::Eq,
                threshold: 0,
            }),
            narration: Some(TriggerNarration {
                name: "Colon Trigger".to_string(),
                narration_prompt: "Fires even with a colon key.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: None,
            loads: Default::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
        }],
        ..Default::default()
    };
    let world_id = storage
        .seed_world(&world, &TestMap::single_room("start"))
        .expect("seed World with colon key");
    storage
        .seed_character(
            world_id,
            &CharacterCard {
                id: "ns:colon_char".to_string(),
                sheet: CharacterSheet {
                    name: "Colon Character".to_string(),
                    description: "Character with a colon id.".to_string(),
                    ..Default::default()
                },
                inventory: vec![],
                relationships: vec![],
            },
        )
        .expect("seed Character with colon id");

    let initial_html = fetch_part(&app, "worlds").await;
    assert!(
        initial_html.contains(r#"data-worlds-sel="world:ns%3Acolon_world""#),
        "tree must percent-encode the colon in the World key: {initial_html}"
    );
    assert!(
        initial_html
            .contains(r#"data-worlds-sel="world:ns%3Acolon_world:character:ns%3Acolon_char""#),
        "tree must percent-encode colons in Character selection: {initial_html}"
    );
    assert!(
        initial_html
            .contains(r#"data-worlds-sel="world:ns%3Acolon_world:trigger:ns%3Acolon_trig""#),
        "tree must percent-encode colons in Trigger selection: {initial_html}"
    );

    let (status, world_html) = fetch_worlds_with_selection(&app, "world:ns%3Acolon_world").await;
    assert_eq!(status, http::StatusCode::OK);
    assert!(world_html.contains("<h2>Colon World</h2>"));

    let (status, char_html) =
        fetch_worlds_with_selection(&app, "world:ns%3Acolon_world:character:ns%3Acolon_char").await;
    assert_eq!(status, http::StatusCode::OK);
    assert!(char_html.contains("<h2>Colon Character</h2>"));

    let (status, trig_html) =
        fetch_worlds_with_selection(&app, "world:ns%3Acolon_world:trigger:ns%3Acolon_trig").await;
    assert_eq!(status, http::StatusCode::OK);
    assert!(trig_html.contains("<h2>Colon Trigger</h2>"));
}

// [docs/specs/worlds.md] SCENARIO: 24
#[tokio::test]
async fn test_world_update_preserves_lorebook_and_triggers_http() {
    use chronicler_engine::domain::model::lorebook::{CharacterMode, EntryMode, LoreEntry, Lorebook};
    use chronicler_engine::domain::model::trigger::{Trigger, TriggerLoads};

    let lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![LoreEntry {
            key: "rosa_complex".to_string(),
            name: "R.O.S.A. Complex".to_string(),
            text: "A hidden base.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["R.O.S.A. complex".to_string()],
        }],
    };
    let triggers = vec![Trigger {
        key: "enter_valley".to_string(),
        character_id: None,
        requirement: None,
        narration: None,
        repeat: false,
        room_id: None,
        region_id: Some("valley".to_string()),
        loads: TriggerLoads {
            characters: vec!["katryn".to_string()],
            lore: vec!["rosa_complex".to_string()],
        },
        objective: None,
        after: None,
        nudge: None,
        every: None,
    }];
    let world = WorldCard {
        key: "lore_world".to_string(),
        name: "Lore World".to_string(),
        description: "Before edit.".to_string(),
        triggers: triggers.clone(),
        lorebook: lorebook.clone(),
        ..Default::default()
    };
    let map = TestMap::single_room("start");
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage.seed_world(&world, &map).expect("seed lore world");

    let mut edited = world.clone();
    edited.name = "Edited Lore World".to_string();
    edited.description = "After edit.".to_string();
    let resp = post_form(&app, "/worlds/lore_world", &world_form_body(&edited, &map)).await;
    assert_answers_nothing(resp).await;

    let (_, stored, _) = state
        .world_catalogue
        .get_world("lore_world")
        .expect("get_world should succeed")
        .expect("lore_world exists");
    assert_eq!(stored.name, "Edited Lore World");
    assert_eq!(stored.triggers, triggers);
    assert_eq!(stored.lorebook, lorebook);
}

// [docs/specs/worlds.md] SCENARIO: 25
#[tokio::test]
async fn test_world_update_preserves_objectives_and_the_objective_of_a_scenario_http() {
    use chronicler_engine::domain::model::lorebook::{EntryMode, LoreEntry, Lorebook};
    use chronicler_engine::domain::model::objective::Objective;

    let lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![LoreEntry {
            key: "storm_clue".to_string(),
            name: "Storm Clue".to_string(),
            text: "Cold drafts rattle the bolted door.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["storm".to_string()],
        }],
    };
    let objectives = vec![
        Objective {
            key: "arrive".to_string(),
            direction: "The storm presses.".to_string(),
            done_when: Some("The Persona sat down.".to_string()),
            done_by: None,
            needs: vec![],
            material: vec!["storm_clue".to_string()],
        },
        Objective {
            key: "leave".to_string(),
            direction: "The door waits.".to_string(),
            done_when: None,
            done_by: None,
            needs: vec!["arrive".to_string()],
            material: vec!["storm_clue".to_string()],
        },
    ];
    let scenario = StartingScenario {
        id: "late".to_string(),
        name: "Late".to_string(),
        description: "Starts at the second Objective.".to_string(),
        starting_room_id: "start".to_string(),
        text: "The inn is quiet.".to_string(),
        characters_present: vec![],
        fired_triggers: vec![],
        objectives: vec!["leave".to_string()],
    };
    let world = WorldCard {
        key: "story_world".to_string(),
        name: "Story World".to_string(),
        description: "Before edit.".to_string(),
        lorebook: lorebook.clone(),
        scenarios: vec![scenario.clone()],
        objectives: objectives.clone(),
        ..Default::default()
    };
    let map = TestMap::single_room("start");
    let storage = Arc::new(empty_sqlite_storage());
    let (app, state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build_with_state();
    storage.seed_world(&world, &map).expect("seed story world");

    let mut edited = world.clone();
    edited.description = "After edit.".to_string();
    let resp = post_form(&app, "/worlds/story_world", &world_form_body(&edited, &map)).await;
    assert_answers_nothing(resp).await;

    let (_, stored, _) = state
        .world_catalogue
        .get_world("story_world")
        .expect("get_world should succeed")
        .expect("story_world exists");
    assert_eq!(stored.description, "After edit.");
    assert_eq!(stored.lorebook, lorebook);
    assert_eq!(stored.objectives, objectives);
    assert_eq!(stored.scenarios, vec![scenario]);
}

// [docs/specs/worlds.md] SCENARIO: 26
#[tokio::test]
async fn test_world_story_frame_and_writing_style_save_and_display_http() {
    let (app, state) = if_world_app();
    let updated = WorldCard {
        story_frame: "Keep the stakes rising.".to_string(),
        writing_style: "Plain, understated prose.".to_string(),
        ..if_world()
    };

    let resp = post_form(
        &app,
        "/worlds/if_world",
        &world_form_body(&updated, &TestMap::single_room("start")),
    )
    .await;
    assert_answers_nothing(resp).await;

    let (stored, _) = updated_world(&state).await;
    assert_eq!(stored.story_frame, "Keep the stakes rising.");
    assert_eq!(stored.writing_style, "Plain, understated prose.");

    let edit_html = fetch_body(&app, "/worlds/if_world/edit").await;
    assert!(
        edit_html.contains(r#"<textarea name="story_frame">Keep the stakes rising.</textarea>"#),
        "the edit form displays the stored story frame: {edit_html}"
    );
    assert!(
        edit_html
            .contains(r#"<textarea name="writing_style">Plain, understated prose.</textarea>"#),
        "the edit form displays the stored writing style: {edit_html}"
    );

    let created = WorldCard {
        key: "styled_world".to_string(),
        name: "Styled World".to_string(),
        story_frame: "Escalate tensions naturally.".to_string(),
        writing_style: "Dry wit with short sentences.".to_string(),
        ..Default::default()
    };
    let create_resp = post_form(
        &app,
        "/worlds",
        &world_form_body(&created, &TestMap::single_room("start")),
    )
    .await;
    assert_answers_nothing(create_resp).await;

    let stored_created = world_read(&state, "styled_world");
    assert_eq!(stored_created.story_frame, "Escalate tensions naturally.");
    assert_eq!(
        stored_created.writing_style,
        "Dry wit with short sentences."
    );
}
