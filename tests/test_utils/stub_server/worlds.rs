use std::collections::HashMap;
use std::sync::Arc;

use axum::body::Body;
use axum::extract::{Form, State};
use axum::http::StatusCode;
use axum::response::{Html, IntoResponse, Response};

use chronicler_engine::adapters::driving::http::triggers::templates::triggers::TriggerFormTemplate;
use chronicler_engine::adapters::driving::http::utils::answer_words::{
    answer_response, item_named, ErrorAnswer,
};
use chronicler_engine::adapters::driving::http::utils::error::not_found_answer;
use chronicler_engine::adapters::driving::http::worlds::selection::WorldsSelection;
use chronicler_engine::adapters::driving::http::worlds::templates::worlds::{
    WorldFormTemplate, WorldsPanelTemplate,
};
use chronicler_engine::application::errors::MissingRecord;
use chronicler_engine::domain::model::character::{CharacterCard, CharacterSheet, Persona, PersonaCard};
use chronicler_engine::domain::model::map::{MapDef, Overworld, Region, Room};
use chronicler_engine::domain::model::trigger::{
    ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement,
};
use chronicler_engine::domain::model::world::{WorldCard, WorldDetails};

use super::game_views::{STUB_PERSONA_NAME, STUB_WORLD_NAME};
use super::StubState;

pub(super) struct StubWorlds {
    pub(super) worlds: Vec<WorldDetails>,
    pub(super) personas: Vec<Persona>,
}

impl StubWorlds {
    pub(super) fn new() -> Self {
        let gabriella = CharacterCard {
            id: "gabriella".to_string(),
            sheet: CharacterSheet {
                name: "Gabriella".to_string(),
                description: "Widow of Bernard Redmist.".to_string(),
                personality: "Poised, sharp-eyed.".to_string(),
                scenario: "Awaits the heir in the entrance hall.".to_string(),
                example_dialogue: "Welcome home.".to_string(),
                secrets: "Knows about the ledger.".to_string(),
                profile_image: None,
                headshot_image: None,
            },
            inventory: vec!["pearl brooch".to_string()],
            relationships: vec![],
        };
        let bartender = CharacterCard {
            id: "bartender".to_string(),
            sheet: CharacterSheet {
                name: "Bartender Bob".to_string(),
                description: "A friendly tavern keeper.".to_string(),
                personality: "Helpful and cheerful.".to_string(),
                scenario: "Runs the Test Tavern.".to_string(),
                example_dialogue: "Welcome, traveler!".to_string(),
                secrets: String::new(),
                profile_image: None,
                headshot_image: None,
            },
            inventory: vec![],
            relationships: vec![],
        };
        let redmist_map = MapDef {
            overworld: Overworld {
                id: "redmist".to_string(),
                name: "Redmist Estate".to_string(),
                regions: vec![Region {
                    id: "manor".to_string(),
                    name: "Manor".to_string(),
                    rooms: vec![Room::added(
                        "entrance_hall",
                        "Entrance Hall",
                        "A grand foyer.",
                    )],
                }],
            },
        };
        let test_map = MapDef {
            overworld: Overworld {
                id: "test".to_string(),
                name: "Test Realm".to_string(),
                regions: vec![Region {
                    id: "village".to_string(),
                    name: "Village".to_string(),
                    rooms: vec![Room::added("tavern", "Test Tavern", "A warm tavern.")],
                }],
            },
        };
        let redmist_trigger = Trigger {
            key: "gabriella_introduction".to_string(),
            character_id: "gabriella".to_string(),
            requirement: TriggerRequirement {
                operator: ComparisonOperator::Eq,
                threshold: 0,
            },
            narration: TriggerNarration {
                name: "Gabriella Introduction".to_string(),
                narration_prompt: "Gabriella greets the player.".to_string(),
            },
            repeat: false,
            room_id: Some("entrance_hall".to_string()),
        };

        Self {
            worlds: vec![
                WorldDetails {
                    world: WorldCard {
                        key: "redmist_estate".to_string(),
                        name: "Redmist Estate".to_string(),
                        description: "The Redmist Estate stands in Islaport, a large coastal city on the eastern seaboard.".to_string(),
                        triggers: vec![redmist_trigger],
                        ..Default::default()
                    },
                    map: redmist_map,
                    characters: vec![gabriella],
                },
                WorldDetails {
                    world: WorldCard {
                        key: "test".to_string(),
                        name: STUB_WORLD_NAME.to_string(),
                        description: "A small testing kingdom for UI tests".to_string(),
                        ..Default::default()
                    },
                    map: test_map,
                    characters: vec![bartender],
                },
            ],
            personas: vec![
                Persona {
                    card: PersonaCard {
                        key: "julian".to_string(),
                        sheet: CharacterSheet {
                            name: "Julian".to_string(),
                            description: "The reluctant heir.".to_string(),
                            ..Default::default()
                        },
                        inventory: vec![],
                    },
                    world_key: Some("redmist_estate".to_string()),
                },
                Persona {
                    card: PersonaCard {
                        key: "test_player".to_string(),
                        sheet: CharacterSheet {
                            name: STUB_PERSONA_NAME.to_string(),
                            description: "A wandering traveler.".to_string(),
                            ..Default::default()
                        },
                        inventory: vec![],
                    },
                    world_key: None,
                },
            ],
        }
    }
}

pub(super) fn worlds_html(worlds: &StubWorlds, selection: Option<&WorldsSelection>) -> String {
    use askama::Template;

    let games_per_world = HashMap::from([("test".to_string(), 1usize)]);
    WorldsPanelTemplate::from_details(
        &worlds.worlds,
        &worlds.personas,
        &games_per_world,
        selection,
    )
    .render()
    .expect("render the Worlds panel")
}

pub(super) fn world_form_html(world: Option<&WorldCard>) -> String {
    use askama::Template;

    WorldFormTemplate::from_world_data(world, world.map(|_| MapDef::default()).as_ref(), &[])
        .render()
        .expect("render the World form")
}

pub(super) async fn worlds_fragment(
    State(state): State<Arc<StubState>>,
    selection: Option<&WorldsSelection>,
) -> Html<String> {
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    Html(worlds_html(&worlds, selection))
}

pub(super) async fn edit_world_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(key): axum::extract::Path<String>,
) -> Response<Body> {
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    match worlds.worlds.iter().find(|entry| entry.world.key == key) {
        Some(entry) => Html(world_form_html(Some(&entry.world))).into_response(),
        None => not_found_answer(MissingRecord::World(None)),
    }
}

pub(super) async fn new_trigger_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(key): axum::extract::Path<String>,
) -> Response<Body> {
    use askama::Template;

    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    match worlds.worlds.iter().find(|entry| entry.world.key == key) {
        Some(entry) => Html(
            TriggerFormTemplate::from_world_details(entry, None)
                .render()
                .expect("render the Trigger form"),
        )
        .into_response(),
        None => not_found_answer(MissingRecord::World(Some(key))),
    }
}

pub(super) async fn save_world(
    State(state): State<Arc<StubState>>,
    Form(form): Form<HashMap<String, String>>,
) -> Response<Body> {
    {
        let mut worlds = state.worlds.lock().expect("stub worlds lock poisoned");
        let key = form.get("key").cloned().unwrap_or_default();
        let name = form.get("name").cloned().unwrap_or_default();
        match worlds
            .worlds
            .iter_mut()
            .find(|entry| entry.world.key == key)
        {
            Some(entry) => entry.world.name = name,
            None => worlds.worlds.push(WorldDetails {
                world: WorldCard {
                    key,
                    name,
                    ..Default::default()
                },
                map: MapDef::default(),
                characters: Vec::new(),
            }),
        }
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn delete_world(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(key): axum::extract::Path<String>,
) -> Response<Body> {
    use std::sync::atomic::Ordering::SeqCst;
    let name = state
        .worlds
        .lock()
        .expect("stub worlds lock poisoned")
        .worlds
        .iter()
        .find(|entry| entry.world.key == key)
        .and_then(|entry| item_named(&entry.world.name));
    if state.world_delete_refused.load(SeqCst) {
        return answer_response(ErrorAnswer::invalid("World still has games").with_item(name));
    }
    if state.row_deletes_succeed.load(SeqCst) {
        state
            .worlds
            .lock()
            .expect("stub worlds lock poisoned")
            .worlds
            .retain(|entry| entry.world.key != key);
        state.bump();
        (StatusCode::OK, "").into_response()
    } else {
        answer_response(ErrorAnswer::failed("Stub world delete failure").with_item(name))
    }
}
