#![allow(clippy::expect_used)]
#![allow(clippy::unwrap_used)]

use std::collections::HashMap;
use std::sync::Arc;

use crate::domain::model::character::{CharacterSheet, CharacterCard, PersonaCard};
use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::map::{Direction, MapDef, Overworld, Region, Room};
use crate::domain::model::game::GameId;
use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{
    LlmConnection, NarrativePerspective, NarrativeTense, NarratorMode,
};
use crate::domain::model::utils::settings_defaults;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::state::message_types::{MessageKind, MessageType, StoryRow};
use crate::domain::model::story_window::StoryWindowEntry;
use crate::domain::model::tail::{LastMessageControls, Tail};
use crate::adapters::driven::storage::TxToken;
use crate::domain::model::trigger::{ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement};
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::world::{WorldCard, WorldManifest};
use crate::adapters::driven::storage::Storage;
use crate::application::llm_recorder::SaveLlmMessageFn;
use crate::adapters::driven::llm::model_workarounds::ProviderWithWorkarounds;
use crate::application::ports::llm_provider::ProviderFactory;
use crate::domain::model::llm_message::LlmMessage;
use crate::test_support::scripted_model::joined_text_of_parts;
use crate::domain::model::prompt_part::PromptRole;
use crate::application::generation::gate::GameWriter;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::LlmProvider;

pub fn test_connection(id: &str, provider: LlmBackendType) -> LlmConnection {
    LlmConnection::new(id, id, provider)
}

pub struct TestWorld;

impl TestWorld {
    pub fn minimal() -> WorldCard {
        WorldCard {
            key: "test".to_string(),
            name: "Test World".to_string(),
            description: "A test world.".to_string(),
            ..Default::default()
        }
    }

    pub fn with_rule(rule: &str) -> WorldCard {
        WorldCard {
            global_rules: vec![rule.to_string()],
            ..Self::minimal()
        }
    }
}

pub struct TestPersona;

impl TestPersona {
    pub fn named(name: &str) -> PersonaCard {
        PersonaCard {
            key: name.to_lowercase().replace(' ', "-"),
            sheet: CharacterSheet {
                name: name.to_string(),
                description: format!("The protagonist named {name}."),
                personality: "Determined".to_string(),
                scenario: "Test scenario.".to_string(),
                example_dialogue: String::new(),
                secrets: String::new(),
                profile_image: None,
                headshot_image: None,
            },
            inventory: vec![],
            relationships: vec![],
        }
    }

    pub fn standard() -> PersonaCard {
        Self::named("Hero")
    }
}

pub struct TestCharacter;

impl TestCharacter {
    fn sheet(name: &str) -> CharacterSheet {
        CharacterSheet {
            name: name.to_string(),
            description: format!("A character named {name}."),
            personality: "Neutral".to_string(),
            scenario: "Test scenario.".to_string(),
            example_dialogue: String::new(),
            secrets: String::new(),
            profile_image: None,
            headshot_image: None,
        }
    }

    pub fn named(id: &str, name: &str) -> CharacterCard {
        CharacterCard {
            id: id.to_string(),
            sheet: Self::sheet(name),
            inventory: vec![],
            relationships: vec![],
        }
    }
}

pub struct TestTrigger;

impl TestTrigger {
    pub fn with_key(
        key: &str,
        character_id: &str,
        name: &str,
        op: ComparisonOperator,
        n: u32,
    ) -> Trigger {
        Self::build(
            key.to_string(),
            character_id,
            op,
            n,
            format!("{name} Introduction"),
            format!("{name} introduces themselves."),
            None,
        )
    }

    pub fn times_met(character_id: &str, name: &str, op: ComparisonOperator, n: u32) -> Trigger {
        Self::with_key(
            &format!("{character_id}_trigger"),
            character_id,
            name,
            op,
            n,
        )
    }

    pub fn room_scoped(
        character_id: &str,
        name: &str,
        op: ComparisonOperator,
        n: u32,
        room_id: &str,
    ) -> Trigger {
        Self::build(
            format!("{character_id}_trigger_{room_id}"),
            character_id,
            op,
            n,
            format!("{name} Encounter in {room_id}"),
            format!("{name} acknowledges you in this specific room."),
            Some(room_id.to_string()),
        )
    }

    fn build(
        key: String,
        character_id: &str,
        op: ComparisonOperator,
        n: u32,
        header_name: String,
        narration_prompt: String,
        room_id: Option<String>,
    ) -> Trigger {
        Trigger::event(
            key,
            Some(character_id.to_string()),
            Some(TriggerRequirement {
                operator: op,
                threshold: n,
            }),
            TriggerNarration {
                name: header_name,
                narration_prompt,
            },
            false,
            room_id,
        )
    }
}

pub struct TestMap;

impl TestMap {
    pub fn room(id: &str) -> Room {
        Room {
            id: id.to_string(),
            name: format!("Room {id}"),
            description: format!("A plain test room ({id})."),
            exits: HashMap::new(),
            items: vec![],
            image_path: None,
            navigation_description: None,
            region_id: None,
        }
    }

    pub fn single_room(room_id: &str) -> MapDef {
        MapDef {
            overworld: Overworld {
                id: "test_overworld".to_string(),
                name: "Test Overworld".to_string(),
                regions: vec![Region {
                    id: "test_region".to_string(),
                    name: "Test Region".to_string(),
                    rooms: vec![Self::room(room_id)],
                }],
            },
        }
    }

    /// Two Regions of two Rooms each: "mall" holds `fountain` and `bookstore`, "valley" holds
    /// `valley_road` and `rosa_gate`. No Room has exits.
    pub fn two_regions() -> MapDef {
        MapDef {
            overworld: Overworld {
                id: "ow".to_string(),
                name: "World".to_string(),
                regions: vec![
                    Region {
                        id: "mall".to_string(),
                        name: "Mall".to_string(),
                        rooms: vec![Self::room("fountain"), Self::room("bookstore")],
                    },
                    Region {
                        id: "valley".to_string(),
                        name: "Valley".to_string(),
                        rooms: vec![Self::room("valley_road"), Self::room("rosa_gate")],
                    },
                ],
            },
        }
    }

    pub fn two_rooms(room_a_id: &str, room_b_id: &str) -> MapDef {
        use crate::domain::model::map::Direction;
        let mut room_a = Self::room(room_a_id);
        let mut room_b = Self::room(room_b_id);
        room_a.exits.insert(Direction::North, room_b_id.to_string());
        room_b.exits.insert(Direction::South, room_a_id.to_string());
        MapDef {
            overworld: Overworld {
                id: "test_overworld".to_string(),
                name: "Test Overworld".to_string(),
                regions: vec![Region {
                    id: "test_region".to_string(),
                    name: "Test Region".to_string(),
                    rooms: vec![room_a, room_b],
                }],
            },
        }
    }
}

pub struct TestSwipeState;

impl TestSwipeState {
    pub fn in_room(room_id: &str) -> SwipeState {
        SwipeState::starting(
            None,
            &std::collections::HashSet::new(),
            &std::collections::HashSet::new(),
            &Lorebook::default(),
            &[],
            room_id,
        )
    }
}

pub struct TestPromptPreset;

impl TestPromptPreset {
    pub fn system(id: &str, name: &str) -> PromptPreset {
        PromptPreset {
            id: id.to_string(),
            name: name.to_string(),
            role: None,
            instructions: Some(format!("{name}.")),
            writing_style: None,
            output_format: None,
            allowed_modes: settings_defaults::default_allowed_modes(),
            is_default: false,
            preset_type: PresetType::System,
            ..PromptPreset::default()
        }
    }

    pub fn system_default(id: &str, name: &str) -> PromptPreset {
        PromptPreset {
            id: id.to_string(),
            name: name.to_string(),
            role: None,
            instructions: Some(format!("{name}.")),
            writing_style: None,
            output_format: None,
            allowed_modes: vec![NarratorMode::Novel],
            is_default: true,
            preset_type: PresetType::System,
            ..PromptPreset::default()
        }
    }

    pub fn quantifier(id: &str, name: &str) -> PromptPreset {
        PromptPreset {
            preset_type: PresetType::Quantifier,
            ..Self::system(id, name)
        }
    }

    pub fn objective_check(id: &str, name: &str) -> PromptPreset {
        PromptPreset {
            preset_type: PresetType::ObjectiveCheck,
            ..Self::system(id, name)
        }
    }

    pub fn impersonate(id: &str, name: &str) -> PromptPreset {
        PromptPreset {
            preset_type: PresetType::Impersonate,
            ..Self::system(id, name)
        }
    }

    pub fn options(id: &str, name: &str) -> PromptPreset {
        PromptPreset {
            id: id.to_string(),
            name: name.to_string(),
            role: None,
            instructions: Some(format!("{name}.")),
            writing_style: None,
            output_format: None,
            allowed_modes: settings_defaults::default_allowed_modes(),
            is_default: false,
            preset_type: PresetType::Options,
            ..PromptPreset::default()
        }
    }
}

pub struct TestWorldManifest;

impl TestWorldManifest {
    pub fn minimal() -> WorldManifest {
        WorldManifest {
            id: "test".to_string(),
            name: "Test".to_string(),
            description: "A test world".to_string(),
            global_rules: vec![],
            story_frame: String::new(),
            writing_style: String::new(),
            map_file: "map.json".to_string(),
            characters_dir: "".to_string(),
            scenarios: vec![],
            default_scenario_id: None,
            default_room_image: None,
            narrator_mode: crate::domain::model::settings::NarratorMode::Novel,
            narrative_perspective: crate::domain::model::settings::NarrativePerspective::Third,
            narrative_tense: crate::domain::model::settings::NarrativeTense::Past,
            options_always_on: false,
        }
    }
}

pub struct TestCharacterSheet;

impl TestCharacterSheet {
    pub fn hero() -> CharacterSheet {
        CharacterSheet {
            name: "Hero".to_string(),
            description: "A hero".to_string(),
            personality: "Brave".to_string(),
            scenario: "Default".to_string(),
            example_dialogue: "".to_string(),
            secrets: String::new(),
            profile_image: None,
            headshot_image: None,
        }
    }
}

pub fn create_test_world() -> WorldCard {
    WorldCard {
        key: "test".to_string(),
        name: "Test Realm".to_string(),
        description: "A small testing kingdom".to_string(),
        ..Default::default()
    }
}

pub fn create_test_map() -> MapDef {
    let mut room1_exits = HashMap::new();
    room1_exits.insert(Direction::North, "room2".to_string());

    let mut room2_exits = HashMap::new();
    room2_exits.insert(Direction::South, "room1".to_string());
    room2_exits.insert(Direction::East, "room3".to_string());

    let room3_exits = HashMap::new();

    let room1 = Room {
        id: "room1".to_string(),
        name: "Test Tavern".to_string(),
        description: "A cozy tavern with wooden beams and warm fire.".to_string(),
        exits: room1_exits,
        items: vec![],
        image_path: None,
        navigation_description: None,
        region_id: None,
    };

    let room2 = Room {
        id: "room2".to_string(),
        name: "Village Square".to_string(),
        description: "A bustling village square with a fountain.".to_string(),
        exits: room2_exits,
        items: vec![],
        image_path: None,
        navigation_description: None,
        region_id: None,
    };

    let room3 = Room {
        id: "room3".to_string(),
        name: "Forest Path".to_string(),
        description: "A quiet path through the woods.".to_string(),
        exits: room3_exits,
        items: vec![],
        image_path: None,
        navigation_description: None,
        region_id: None,
    };

    let region = Region {
        id: "test_region".to_string(),
        name: "Test Region".to_string(),
        rooms: vec![room1, room2, room3],
    };

    let overworld = Overworld {
        id: "test_overworld".to_string(),
        name: "Test World".to_string(),
        regions: vec![region],
    };

    MapDef { overworld }
}

pub fn create_test_world_with_scenario() -> WorldCard {
    WorldCard {
        key: "test".to_string(),
        name: "Test Realm".to_string(),
        description: "A small testing kingdom".to_string(),
        scenarios: vec![StartingScenario {
            id: "test_scenario".to_string(),
            name: "Test Scenario".to_string(),
            description: "A test".to_string(),
            starting_room_id: "room1".to_string(),
            text: "You wake up in a cozy room.".to_string(),
            characters_present: vec![],
            fired_triggers: vec![],
            objectives: vec![],
        }],
        ..Default::default()
    }
}

pub fn shopkeeper_character() -> CharacterCard {
    CharacterCard {
        id: "shopkeeper".into(),
        sheet: CharacterSheet {
            name: "Shopkeeper Sarah".into(),
            description: "A shrewd shopkeeper".into(),
            personality: "Business-minded".into(),
            scenario: "Runs the shop".into(),
            example_dialogue: "Welcome!".into(),
            secrets: String::new(),
            profile_image: None,
            headshot_image: None,
        },
        inventory: vec![],
        relationships: vec![],
    }
}

pub fn test_new_game(
    world_name: &str,
    world_key: &str,
    persona_key: &str,
    name: &str,
) -> crate::domain::model::game::NewGame {
    crate::domain::model::game::NewGame {
        world_name: world_name.to_string(),
        world_key: world_key.to_string(),
        persona_key: persona_key.to_string(),
        name: name.to_string(),
        chosen_display_name: None,
        settings: crate::domain::model::game::GameSettings {
            narrator_mode: NarratorMode::Novel,
            narrative_perspective: NarrativePerspective::Third,
            narrative_tense: NarrativeTense::Past,
            presets: crate::domain::model::game::PresetSelection::new(
                "system_default",
                "quantifier_default",
                "objective_check_default",
                "impersonate_default",
                "options_default",
            ),
            options_always_on: false,
            authors_note: String::new(),
        },
    }
}

pub fn seed_game_row(storage: &Storage, request: &crate::domain::model::game::NewGame) -> GameId {
    storage
        .transaction_new_game(request, tx_token(), |game, _tx| Ok(game))
        .expect("test setup: the Game row must land")
}

pub fn set_game_settings_row(storage: &Storage, game: &crate::domain::model::game::Game) {
    use crate::domain::model::game::{DisplayName, GameSettingsSave};
    let save = GameSettingsSave {
        display_name: DisplayName::parse(&game.display_name)
            .expect("test setup: the Game has a Display name"),
        settings: game.settings.clone(),
    };
    storage
        .transaction(GameId(game.id), tx_token(), |tx| {
            tx.set_game_settings(&save)
        })
        .expect("test setup: the Game settings must land");
}

pub fn empty_sqlite_storage() -> Storage {
    Storage::new_in_memory()
}

pub fn seed_game_data(storage: &Storage, data_dir: &std::path::Path) -> crate::error::Result<()> {
    crate::bootstrap::load::seed_game_data(storage, data_dir)
}

pub fn tx_token() -> TxToken {
    TxToken::new()
}

pub fn dummy_message(text: &str) -> Message {
    Message::new(
        MessageType::Input,
        MessageKind::TypedInput,
        Swipe::new(text, Maker::Player, TestSwipeState::in_room("room1")),
    )
}

/// No generation writes a System Message, so that type takes the Narration kind.
pub fn default_story_row(message_type: MessageType) -> StoryRow {
    let (kind, maker) = match message_type {
        MessageType::Input => (MessageKind::TypedInput, Maker::Player),
        MessageType::Narration | MessageType::System => (MessageKind::Narration, Maker::Narrator),
    };
    StoryRow {
        id: 0,
        kind,
        message_type,
        timestamp: chrono::Utc::now(),
        text: String::new(),
        maker,
        event_header: None,
        swipe_count: 1,
        active_swipe_index: 0,
    }
}

pub fn window_entries(rows: &[StoryRow]) -> Vec<StoryWindowEntry> {
    rows.iter()
        .map(|row| StoryWindowEntry {
            row: row.clone(),
            room_header: None,
        })
        .collect()
}

pub fn last_controls_of(rows: &[StoryRow]) -> Option<LastMessageControls> {
    let last = rows.last()?;
    let tail = Tail {
        last: Message {
            id: last.id,
            message_type: last.message_type.clone(),
            kind: last.kind.clone(),
            timestamp: last.timestamp,
            active_swipe_index: last.active_swipe_index,
            swipes: (0..last.swipe_count).map(|_| dummy_swipe("")).collect(),
        },
        state_before_last: None,
        count: rows.len(),
    };
    Some(LastMessageControls {
        can_retrigger: true,
        ..tail.controls()
    })
}

pub fn llm_message(
    agent: &str,
    model: &str,
    error: Option<&str>,
    created_offset_secs: i64,
) -> LlmMessage {
    LlmMessage {
        id: 0,
        agent_name: agent.to_string(),
        backend_name: "Mock".to_string(),
        model_name: model.to_string(),
        raw_request_json: String::new(),
        raw_response_json: String::new(),
        parsed_response: String::new(),
        error_message: error.map(str::to_string),
        created_at: chrono::Utc::now() + chrono::Duration::seconds(created_offset_secs),
        game: None,
        call_kind: None,
        unprompted_entries: Vec::new(),
    }
}

pub fn dummy_swipe(text: &str) -> Swipe {
    Swipe::new(text, Maker::Narrator, TestSwipeState::in_room("room1"))
}

pub fn make_noop_save_fn() -> SaveLlmMessageFn {
    Arc::new(|_message: &LlmMessage| Ok(()))
}

/// Matches production layering so Connection workarounds strip line-break tags from scripted answers.
pub fn fixed_provider(provider: Arc<dyn LlmProvider>) -> ProviderFactory {
    Arc::new(move |connection: &LlmConnection| {
        Ok(Arc::new(ProviderWithWorkarounds::new(
            Arc::clone(&provider),
            connection,
        )))
    })
}

pub fn make_test_recorder(provider: Arc<dyn LlmProvider>) -> Arc<LlmCallRecorder> {
    Arc::new(LlmCallRecorder::new(
        fixed_provider(provider),
        make_noop_save_fn(),
    ))
}

pub fn make_test_recorder_with_storage(
    provider: Arc<dyn LlmProvider>,
    storage: Arc<Storage>,
) -> Arc<LlmCallRecorder> {
    let save_fn: SaveLlmMessageFn =
        Arc::new(move |message: &LlmMessage| storage.save_llm_message(message));
    Arc::new(LlmCallRecorder::new(fixed_provider(provider), save_fn))
}

pub fn test_row_count(storage: &Storage, table: &str, column: &str, id: u64) -> i64 {
    storage
        .with_connection(|conn| {
            conn.query_row(
                &format!("SELECT COUNT(*) FROM {table} WHERE {column} = ?1"),
                rusqlite::params![id as i64],
                |row| row.get(0),
            )
            .map_err(|error| crate::error::EngineError::Config(format!("test row count: {error}")))
        })
        .expect("test support: the row count reads")
}

pub fn make_test_recorder_with_writer(
    provider: Arc<dyn LlmProvider>,
    storage: Arc<Storage>,
    game_writer: GameWriter,
) -> Arc<LlmCallRecorder> {
    let save_fn: SaveLlmMessageFn =
        Arc::new(move |message: &LlmMessage| storage.save_llm_message(message));
    Arc::new(LlmCallRecorder::new(fixed_provider(provider), save_fn).with_game_writer(game_writer))
}

pub fn prompt_block(prompt: &str, open: &str, close: &str) -> String {
    let start = prompt.find(open);
    assert!(start.is_some(), "the {open} block renders: {prompt}");
    let rest = &prompt[start.expect("the assert checked it")..];
    let end = rest.find(close);
    assert!(
        end.is_some(),
        "the {close} tag closes the {open} block: {prompt}"
    );
    rest[..end.expect("the assert checked it") + close.len()].to_string()
}

pub fn active_game_of(state: &crate::adapters::driving::http::AppState) -> GameId {
    state
        .game_catalogue
        .active_game_id()
        .expect("test fixture: an active game")
}

pub fn sent_system_text(message: &LlmMessage) -> String {
    joined_text_of_parts(&message.sent_parts(), |role| role == PromptRole::System)
}

pub fn sent_user_text(message: &LlmMessage) -> String {
    joined_text_of_parts(&message.sent_parts(), |role| role != PromptRole::System)
}

#[derive(Clone)]
struct WarnLogBuffer(Arc<std::sync::Mutex<Vec<u8>>>);

impl std::io::Write for WarnLogBuffer {
    fn write(&mut self, buf: &[u8]) -> std::io::Result<usize> {
        self.0.lock().unwrap().extend_from_slice(buf);
        Ok(buf.len())
    }

    fn flush(&mut self) -> std::io::Result<()> {
        Ok(())
    }
}

impl<'a> tracing_subscriber::fmt::MakeWriter<'a> for WarnLogBuffer {
    type Writer = WarnLogBuffer;

    fn make_writer(&'a self) -> Self::Writer {
        self.clone()
    }
}

pub fn capture_warn_logs(run_fn: impl FnOnce()) -> String {
    capture_logs_at(tracing::Level::WARN, run_fn)
}

pub fn capture_info_logs(run_fn: impl FnOnce()) -> String {
    capture_logs_at(tracing::Level::INFO, run_fn)
}

fn capture_logs_at(level: tracing::Level, run_fn: impl FnOnce()) -> String {
    let bytes = Arc::new(std::sync::Mutex::new(Vec::new()));
    let subscriber = tracing_subscriber::fmt()
        .with_max_level(level)
        .with_writer(WarnLogBuffer(Arc::clone(&bytes)))
        .with_ansi(false)
        .finish();
    tracing::subscriber::with_default(subscriber, run_fn);
    String::from_utf8(bytes.lock().unwrap().clone()).unwrap()
}
