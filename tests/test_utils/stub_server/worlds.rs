use std::collections::HashMap;
use std::sync::Arc;

use axum::body::Body;
use axum::extract::{Form, Multipart, State};
use axum::http::StatusCode;
use axum::response::{Html, IntoResponse, Response};

use chronicler_engine::adapters::driving::http::builders::card_submission::read_card_submission;
use chronicler_engine::adapters::driving::http::builders::forms::CardSheetForm;
use chronicler_engine::adapters::driving::http::characters::handlers::{
    CharacterForm, DeleteCharacterForm,
};
use chronicler_engine::adapters::driving::http::characters::templates::characters::{
    CharacterDeleteConfirmTemplate, CharacterFormTemplate,
};
use chronicler_engine::adapters::driving::http::personas::handlers::PersonaForm;
use chronicler_engine::adapters::driving::http::personas::templates::personas::PersonaFormTemplate;
use chronicler_engine::adapters::driving::http::triggers::templates::triggers::TriggerFormTemplate;
use chronicler_engine::adapters::driving::http::utils::answer_words::{
    answer_response, item_named, ErrorAnswer,
};
use chronicler_engine::adapters::driving::http::utils::data_files::list_seed_images;
use chronicler_engine::adapters::driving::http::utils::error::not_found_answer;
use chronicler_engine::adapters::driving::http::worlds::selection::WorldsSelection;
use chronicler_engine::adapters::driving::http::worlds::templates::worlds::{
    WorldFormTemplate, WorldsPanelTemplate,
};
use chronicler_engine::application::character_catalogue::{CharacterDeleteImpact, CharacterFormContext};
use chronicler_engine::application::errors::MissingRecord;
use chronicler_engine::application::persona_catalogue::PersonaFormContext;
use chronicler_engine::application::utils::world_ref::WorldRef;
use chronicler_engine::domain::model::utils::card_validation::{
    clean_inventory, parse_relationships_json,
};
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
                        None,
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
                    rooms: vec![Room::added("tavern", "Test Tavern", "A warm tavern.", None)],
                }],
            },
        };
        let redmist_trigger = Trigger {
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
            room_id: Some("entrance_hall".to_string()),
            region_id: None,
            loads: Default::default(),
            objective: None,
            after: None,
            nudge: None,
            every: None,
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
                        ..Default::default()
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
                        ..Default::default()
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
                .and_then(|template| template.render())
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

fn stub_other_characters(entry: &WorldDetails, except: Option<&str>) -> Vec<(String, String)> {
    let mut others: Vec<(String, String)> = entry
        .characters
        .iter()
        .filter(|c| except != Some(c.id.as_str()))
        .map(|c| (c.id.clone(), c.sheet.name.clone()))
        .collect();
    others.sort_by(|l, r| (l.1.to_lowercase(), &l.0).cmp(&(r.1.to_lowercase(), &r.0)));
    others
}

fn stub_seed_images()
-> Vec<chronicler_engine::adapters::driving::http::utils::data_files::PickableImage> {
    list_seed_images(&[std::path::PathBuf::from("tests/data")])
}

pub(super) async fn new_character_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(world_key): axum::extract::Path<String>,
) -> Response<Body> {
    use askama::Template;
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    let Some(entry) = worlds.worlds.iter().find(|w| w.world.key == world_key) else {
        return not_found_answer(MissingRecord::World(Some(world_key)));
    };
    let ctx = CharacterFormContext {
        world_key: entry.world.key.clone(),
        world_name: entry.world.name.clone(),
        other_characters: stub_other_characters(entry, None),
        triggers: Vec::new(),
        character: None,
    };
    Html(
        CharacterFormTemplate::from_context(ctx, stub_seed_images())
            .and_then(|template| template.render())
            .expect("render new character form"),
    )
    .into_response()
}

pub(super) async fn edit_character_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path((world_key, key)): axum::extract::Path<(String, String)>,
) -> Response<Body> {
    use askama::Template;
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    let Some(entry) = worlds.worlds.iter().find(|w| w.world.key == world_key) else {
        return not_found_answer(MissingRecord::World(Some(world_key)));
    };
    let Some(character) = entry.characters.iter().find(|c| c.id == key).cloned() else {
        return not_found_answer(MissingRecord::Character(Some(key)));
    };
    let triggers = entry
        .world
        .triggers
        .iter()
        .filter(|t| t.character_id.as_deref() == Some(key.as_str()))
        .map(|t| t.display_name().to_string())
        .collect();
    let ctx = CharacterFormContext {
        world_key: entry.world.key.clone(),
        world_name: entry.world.name.clone(),
        other_characters: stub_other_characters(entry, Some(&key)),
        triggers,
        character: Some(character),
    };
    Html(
        CharacterFormTemplate::from_context(ctx, stub_seed_images())
            .and_then(|template| template.render())
            .expect("render edit character form"),
    )
    .into_response()
}

fn stub_sheet_and_inventory(card: CardSheetForm) -> (CharacterSheet, Vec<String>) {
    let inventory = clean_inventory(&card.inventory);
    let sheet = CharacterSheet {
        name: card.name.trim().to_string(),
        description: card.description,
        personality: card.personality,
        scenario: card.scenario,
        example_dialogue: card.example_dialogue,
        secrets: card.secrets,
        profile_image: (!card.profile_image.is_empty()).then_some(card.profile_image),
        headshot_image: (!card.headshot_image.is_empty()).then_some(card.headshot_image),
    };
    (sheet, inventory)
}

pub(super) async fn create_character(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(world_key): axum::extract::Path<String>,
    multipart: Multipart,
) -> Response<Body> {
    let form = match read_card_submission::<CharacterForm>(multipart).await {
        Ok(submission) => submission.form,
        Err(answer) => return answer,
    };
    if form.card.name.trim().is_empty() {
        return answer_response(ErrorAnswer::invalid("Name cannot be empty"));
    }
    let relationships = match parse_relationships_json(&form.relationships_json) {
        Ok(r) => r,
        Err(msg) => {
            return answer_response(
                ErrorAnswer::invalid(msg).with_item(item_named(&form.card.name)),
            );
        }
    };
    let (sheet, inventory) = stub_sheet_and_inventory(form.card);
    {
        let mut worlds = state.worlds.lock().expect("stub worlds lock poisoned");
        let Some(entry) = worlds.worlds.iter_mut().find(|w| w.world.key == world_key) else {
            return not_found_answer(MissingRecord::World(Some(world_key)));
        };
        entry.characters.push(CharacterCard {
            id: form.id,
            sheet,
            inventory,
            relationships,
        });
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn update_character(
    State(state): State<Arc<StubState>>,
    axum::extract::Path((world_key, key)): axum::extract::Path<(String, String)>,
    multipart: Multipart,
) -> Response<Body> {
    let form = match read_card_submission::<CharacterForm>(multipart).await {
        Ok(submission) => submission.form,
        Err(answer) => return answer,
    };
    if form.card.name.trim().is_empty() {
        return answer_response(ErrorAnswer::invalid("Name cannot be empty"));
    }
    let relationships = match parse_relationships_json(&form.relationships_json) {
        Ok(r) => r,
        Err(msg) => {
            return answer_response(
                ErrorAnswer::invalid(msg).with_item(item_named(&form.card.name)),
            );
        }
    };
    let name_for_item = item_named(&form.card.name);
    let (sheet, inventory) = stub_sheet_and_inventory(form.card);
    {
        let mut worlds = state.worlds.lock().expect("stub worlds lock poisoned");
        let Some(entry) = worlds.worlds.iter_mut().find(|w| w.world.key == world_key) else {
            return not_found_answer(MissingRecord::World(Some(world_key)));
        };
        let Some(card) = entry.characters.iter_mut().find(|c| c.id == key) else {
            return answer_response(
                ErrorAnswer::not_found(MissingRecord::Character(Some(key)))
                    .with_item(name_for_item),
            );
        };
        card.sheet = sheet;
        card.inventory = inventory;
        card.relationships = relationships;
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn delete_character_confirm_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path((world_key, key)): axum::extract::Path<(String, String)>,
) -> Response<Body> {
    use askama::Template;
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    let Some(entry) = worlds.worlds.iter().find(|w| w.world.key == world_key) else {
        return not_found_answer(MissingRecord::World(Some(world_key)));
    };
    let Some(card) = entry.characters.iter().find(|c| c.id == key) else {
        return not_found_answer(MissingRecord::Character(Some(key)));
    };
    let impact = CharacterDeleteImpact {
        world_key: entry.world.key.clone(),
        world_name: entry.world.name.clone(),
        character_key: card.id.clone(),
        character_name: card.sheet.name.clone(),
        game_count: 0,
        trigger_names: entry
            .world
            .triggers
            .iter()
            .filter(|t| t.character_id.as_deref() == Some(key.as_str()))
            .map(|t| t.display_name().to_string())
            .collect(),
        relationship_owners: entry
            .characters
            .iter()
            .filter(|c| c.id != key && c.relationships.iter().any(|r| r.with == key))
            .map(|c| c.sheet.name.clone())
            .collect(),
    };
    Html(
        CharacterDeleteConfirmTemplate::from_impact(impact)
            .render()
            .expect("render delete character confirm"),
    )
    .into_response()
}

pub(super) async fn delete_character(
    State(state): State<Arc<StubState>>,
    axum::extract::Path((world_key, key)): axum::extract::Path<(String, String)>,
    Form(form): Form<DeleteCharacterForm>,
) -> Response<Body> {
    {
        let mut worlds = state.worlds.lock().expect("stub worlds lock poisoned");
        let Some(entry) = worlds.worlds.iter_mut().find(|w| w.world.key == world_key) else {
            return not_found_answer(MissingRecord::World(Some(world_key)));
        };
        let before = entry.characters.len();
        entry.characters.retain(|c| c.id != key);
        if entry.characters.len() == before {
            return answer_response(
                ErrorAnswer::not_found(MissingRecord::Character(Some(key)))
                    .with_item(item_named(&form.name)),
            );
        }
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn new_world_persona_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(world_key): axum::extract::Path<String>,
) -> Response<Body> {
    use askama::Template;
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    let Some(entry) = worlds.worlds.iter().find(|w| w.world.key == world_key) else {
        return not_found_answer(MissingRecord::World(Some(world_key)));
    };
    let ctx = PersonaFormContext {
        world: Some(WorldRef {
            key: entry.world.key.clone(),
            name: entry.world.name.clone(),
        }),
        persona: None,
    };
    Html(
        PersonaFormTemplate::from_context(ctx, stub_seed_images())
            .and_then(|template| template.render())
            .expect("render new world persona form"),
    )
    .into_response()
}

pub(super) async fn new_free_persona_form_fragment() -> Response<Body> {
    use askama::Template;
    let ctx = PersonaFormContext {
        world: None,
        persona: None,
    };
    Html(
        PersonaFormTemplate::from_context(ctx, stub_seed_images())
            .and_then(|template| template.render())
            .expect("render new free persona form"),
    )
    .into_response()
}

pub(super) async fn edit_world_persona_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path((world_key, key)): axum::extract::Path<(String, String)>,
) -> Response<Body> {
    use askama::Template;
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    let Some(entry) = worlds.worlds.iter().find(|w| w.world.key == world_key) else {
        return not_found_answer(MissingRecord::World(Some(world_key)));
    };
    let Some(persona) = worlds
        .personas
        .iter()
        .find(|p| p.card.key == key && p.belongs_to_world(&world_key))
        .cloned()
    else {
        return not_found_answer(MissingRecord::Persona(Some(key)));
    };
    let ctx = PersonaFormContext {
        world: Some(WorldRef {
            key: entry.world.key.clone(),
            name: entry.world.name.clone(),
        }),
        persona: Some(persona.card),
    };
    Html(
        PersonaFormTemplate::from_context(ctx, stub_seed_images())
            .and_then(|template| template.render())
            .expect("render edit world persona form"),
    )
    .into_response()
}

pub(super) async fn edit_free_persona_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(key): axum::extract::Path<String>,
) -> Response<Body> {
    use askama::Template;
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    let Some(persona) = worlds
        .personas
        .iter()
        .find(|p| p.card.key == key && p.is_free())
        .cloned()
    else {
        return not_found_answer(MissingRecord::Persona(Some(key)));
    };
    let ctx = PersonaFormContext {
        world: None,
        persona: Some(persona.card),
    };
    Html(
        PersonaFormTemplate::from_context(ctx, stub_seed_images())
            .and_then(|template| template.render())
            .expect("render edit free persona form"),
    )
    .into_response()
}

fn stub_create_persona(
    state: &StubState,
    world_key: Option<String>,
    form: PersonaForm,
) -> Response<Body> {
    if form.card.name.trim().is_empty() {
        return answer_response(ErrorAnswer::invalid("Name cannot be empty"));
    }
    let (sheet, inventory) = stub_sheet_and_inventory(form.card);
    {
        let mut worlds = state.worlds.lock().expect("stub worlds lock poisoned");
        if let Some(ref wk) = world_key
            && !worlds.worlds.iter().any(|w| &w.world.key == wk)
        {
            return not_found_answer(MissingRecord::World(Some(wk.clone())));
        }
        worlds.personas.push(Persona {
            card: PersonaCard {
                key: form.key,
                sheet,
                inventory,
                ..Default::default()
            },
            world_key,
        });
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn create_world_persona(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(world_key): axum::extract::Path<String>,
    multipart: Multipart,
) -> Response<Body> {
    let form = match read_card_submission::<PersonaForm>(multipart).await {
        Ok(submission) => submission.form,
        Err(answer) => return answer,
    };
    stub_create_persona(&state, Some(world_key), form)
}

pub(super) async fn create_free_persona(
    State(state): State<Arc<StubState>>,
    multipart: Multipart,
) -> Response<Body> {
    let form = match read_card_submission::<PersonaForm>(multipart).await {
        Ok(submission) => submission.form,
        Err(answer) => return answer,
    };
    stub_create_persona(&state, None, form)
}
