use std::collections::HashMap;
use std::net::SocketAddr;
use std::sync::Arc;

use axum::body::Body;
use axum::extract::{Form, State};
use axum::http::{header, StatusCode};
use axum::response::{Html, IntoResponse, Response};
use axum::routing::{get, post};
use axum::Router;
use chrono::{TimeZone, Utc};

use chronicler_engine::domain::model::change::RevisionSnapshot;
use chronicler_engine::adapters::driving::http::builders::headers::failure_banner_html;
use chronicler_engine::adapters::driving::http::builders::presets::{
    preset_edit_form_html, preset_view_form_html,
};
use chronicler_engine::adapters::driving::http::prompt_presets::templates::{
    PresetAddFormTemplate, PromptPresetsTemplate,
};
use chronicler_engine::adapters::driving::http::view_models::PresetLibraries;
use chronicler_engine::adapters::driving::http::worlds::templates::worlds::{
    WorldFormTemplate, WorldsPanelTemplate,
};
use chronicler_engine::adapters::driving::http::games::templates::game_settings::{
    GameSettingsFormKind, PersonaChoiceView,
};
use chronicler_engine::adapters::driving::http::settings::handlers::connection_test_failure_html;
use chronicler_engine::adapters::driving::http::settings::templates::{
    ConnectionFormTemplate, ConnectionTestDialogTemplate, ConnectionTestResultTemplate,
    SettingsTemplate,
};
use chronicler_engine::adapters::driving::http::layout::handlers::{
    autoplay_controls_answer, autoplay_start_control_answer, busy_answer, failure_answer,
    idle_answer, more_actions_control_answer, send_control_answer,
};
use chronicler_engine::adapters::driving::http::utils::answer_words::{
    answer_response, describe_answers, item_named, ErrorAnswer, RefusalKind,
};
use chronicler_engine::adapters::driving::http::utils::error::{
    failed_answer, invalid_answer, not_found_answer,
};
use chronicler_engine::adapters::driving::http::utils::handler_helpers::{
    names_no_message, LastMessageForm,
};
use chronicler_engine::adapters::driving::http::utils::response::refused;
use chronicler_engine::application::errors::MissingRecord;
use chronicler_engine::application::generation::gate::{
    AutoplayProgress, Busy, JobProgress, PendingRow,
};
use chronicler_engine::application::games::view_query::RoleHealth;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::llm_message::{CallKind, LlmMessage, LlmMessagesFilter};
use chronicler_engine::domain::model::message::Maker;
use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};
use chronicler_engine::domain::model::settings::{AppSettings, LlmConnection, NarratorMode};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::domain::model::state::generation_status::{
    GenerationFailure, GenerationFailureKind, Step,
};
use chronicler_engine::domain::model::state::message_types::{StoryRow, MessageType};
use chronicler_engine::test_support::default_story_row;

use super::server::{get_config_port, release_port_lock};
use super::stub_request_layers::StubRequestLayers;
use super::wait::POLL_INTERVAL;
use super::CONFIG_PATH;

mod game_views;
mod handles;
mod rewrite;

use game_views::{
    default_new_game_personas, game_settings_form_html, games_html, header_html,
    new_game_form_html, stub_game_settings, STUB_PERSONA_NAME, STUB_WORLD_NAME,
};
use rewrite::{
    render_rewrite_panel_html, rewrite_new_draft, rewrite_request, rewrite_show, rewrite_use,
    StubRewrite,
};

pub use handles::*;
#[allow(unused_imports)]
pub use rewrite::{StubRewriteHandle, StubRewriteOutcome};

const DASHBOARD_SHELL: &str = include_str!("../../assets/index.html");

const FIXTURE_VISUAL_SIDEBAR: &str = include_str!("stub_fixtures/visual_sidebar.html");

fn stub_roles(degraded: bool) -> Vec<RoleHealth> {
    if degraded {
        vec![RoleHealth {
            role: Role::Quantifier,
            id: Some(1),
            created_at: chrono::DateTime::from_timestamp(1_765_000_000, 0),
            backend_model: Some("Mock mock".to_string()),
            last_error: Some("Characters present kept".to_string()),
        }]
    } else {
        Vec::new()
    }
}

fn failure_banner_html_for(roles: &[RoleHealth]) -> String {
    failure_banner_html(roles)
}

const NARRATIVE_TEXT: &str = "Welcome to the Test World, Test Player! This is a simple scenario for testing the starting scenarios feature. Feel free to explore and test the game engine.\n\nThe tavern around you is warm and inviting. Wooden beams stretch across the ceiling, and a crackling fire in the hearth casts dancing shadows on the walls. The smell of fresh bread and mulled cider fills the air.\n\nBehind the bar, the bartender wipes down a mug and glances your way. \"First time in the Test Realm?\" he asks with a knowing smile. \"Don't worry, everyone here is friendly. Mostly.\"\n\nA merchant in the corner adjusts her pack and catches your eye. \"If you're heading north to the village square, mind the cobblestones. They get slippery after dark,\" she advises.\n\nYou take a moment to gather your bearings. The road ahead promises adventure, but for now, the warmth of the tavern offers a brief respite.";

const TALL_IMAGE: &str = "data/images/carla.png";
const WIDE_IMAGE: &str = "data/images/death_flag/estate.png";
const SLOW_IMAGE_ROUTE: &str = "/slow-image.png";
const SLOW_IMAGE_FILE: &str = "tests/data/images/test_headshot_2.png";

fn story_log_html(
    entries: &[StoryRow],
    busy: Option<&Busy>,
    world_description: Option<String>,
) -> String {
    use askama::Template;
    use chronicler_engine::adapters::driving::http::templates::NarrationLogTemplate;
    use chronicler_engine::domain::model::game::GameId;
    use chronicler_engine::domain::model::story_window::StoryWindow;
    use chronicler_engine::test_support::fixtures::{last_controls_of, window_entries};

    let mut window = window_entries(entries);
    if let Some(opening) = window.iter_mut().find(|entry| entry.row.id == 1) {
        opening.room_header = Some("Test Tavern".to_string());
    }
    let window = StoryWindow {
        entries: window,
        last_controls: last_controls_of(entries),
        world_description,
        current_room_name: Some("Test Tavern".to_string()),
    };
    NarrationLogTemplate::new(&window, GameId(1), busy)
        .render()
        .expect("render story log")
}

/// Trailing entry gets swipe/retrigger controls from `NarrationLogTemplate`, so vec order is load-bearing.
fn default_story_log_entries() -> Vec<StoryRow> {
    vec![
        StoryRow {
            id: 2,
            text: "look at the casle".to_string(),
            message_type: MessageType::Input,
            timestamp: Utc.with_ymd_and_hms(2026, 1, 1, 19, 7, 0).unwrap(),
            ..default_story_row(MessageType::Input)
        },
        StoryRow {
            id: 1,
            text: NARRATIVE_TEXT.to_string(),
            message_type: MessageType::Narration,
            timestamp: Utc.with_ymd_and_hms(2026, 1, 1, 19, 8, 0).unwrap(),
            ..default_story_row(MessageType::Narration)
        },
    ]
}

fn canned_llm_messages(count: usize) -> Vec<LlmMessage> {
    (1..=count as u64)
        .rev()
        .map(|id| LlmMessage {
            id: id as i64,
            agent_name: "narrator".to_string(),
            backend_name: "Mock".to_string(),
            model_name: "mock".to_string(),
            raw_request_json: r#"{"request":true,"messages":[{"role":"system","content":"the system prompt"},{"role":"user","content":"the user prompt"}]}"#.to_string(),
            raw_response_json: "{\"response\":true}".to_string(),
            parsed_response: "canned narration".to_string(),
            error_message: None,
            created_at: Utc.with_ymd_and_hms(2026, 1, 1, 0, 0, id as u32).unwrap(),
            game: Some(GameId(1)),
            call_kind: Some(CallKind::Narration),
            unprompted_entries: Vec::new(),
        })
        .collect()
}

fn all_stub_llm_messages(state: &StubState) -> Vec<LlmMessage> {
    let count = state
        .llm_message_count
        .load(std::sync::atomic::Ordering::SeqCst);
    let mut messages = canned_llm_messages(count);
    let extra = state
        .llm_extra_messages
        .lock()
        .expect("stub llm extra messages lock poisoned");
    messages.extend(extra.iter().cloned());
    messages
}

fn llm_messages_html(state: &StubState, llm_messages_filter: Option<LlmMessagesFilter>) -> String {
    use askama::Template;
    use chronicler_engine::adapters::driving::http::templates::LlmMessagesTemplate;

    let active_game = state
        .changes
        .lock()
        .expect("stub changes lock poisoned")
        .game
        .map(GameId);
    let games = state.games.lock().expect("stub games lock poisoned");
    let mut game_choices: Vec<(GameId, &str)> = vec![(GameId(1), games.active_name.as_str())];
    for (id, name) in &games.saved {
        game_choices.push((GameId(*id), name.as_str()));
    }
    let filter = LlmMessagesFilter::resolve(llm_messages_filter, active_game, |id| {
        game_choices.iter().any(|(known_id, _)| *known_id == id)
    });
    let filtered: Vec<LlmMessage> = all_stub_llm_messages(state)
        .into_iter()
        .filter(|message| match filter {
            LlmMessagesFilter::All => true,
            LlmMessagesFilter::Game(id) => message.game == Some(id),
        })
        .collect();

    LlmMessagesTemplate::new(&filtered, &game_choices, active_game, filter)
        .render()
        .expect("render LLM messages")
}

fn settings_html(settings: &AppSettings, roles: &[RoleHealth]) -> String {
    use askama::Template;

    SettingsTemplate::from_settings(settings, roles)
        .and_then(|template| template.render())
        .expect("render settings")
}

fn connection_form_html(connection: Option<&LlmConnection>) -> String {
    use askama::Template;

    ConnectionFormTemplate::new(connection)
        .render()
        .expect("render connection form")
}

fn connection_test_result_html(model: &str) -> String {
    use askama::Template;

    ConnectionTestResultTemplate {
        backend_name: "Mock".to_string(),
        model_name: model.to_string(),
        elapsed_ms: 7,
    }
    .render()
    .expect("render connection test result")
}

fn custom_preset(id: &str, name: &str) -> PromptPreset {
    PromptPreset {
        id: id.to_string(),
        name: name.to_string(),
        role: None,
        instructions: Some(format!("{name}, a custom system prompt for the stub.")),
        writing_style: None,
        output_format: None,
        allowed_modes: vec![NarratorMode::Novel],
        is_default: false,
        preset_type: PresetType::System,
        ..PromptPreset::default()
    }
}

fn default_preset(
    id: &str,
    name: &str,
    preset_type: PresetType,
    mode: NarratorMode,
) -> PromptPreset {
    PromptPreset {
        id: id.to_string(),
        name: name.to_string(),
        role: None,
        instructions: Some(format!("The default {name} prompt of the stub.")),
        writing_style: None,
        output_format: None,
        allowed_modes: vec![mode],
        is_default: true,
        preset_type,
        ..PromptPreset::default()
    }
}

struct StubPresets {
    custom: Vec<PromptPreset>,
    novel_default_system: String,
    copies: u32,
}

impl StubPresets {
    fn new() -> Self {
        Self {
            custom: vec![
                custom_preset("custom_ref", "My Custom Prompt"),
                custom_preset("custom_two", "Second Custom Prompt"),
            ],
            novel_default_system: "system_default".to_string(),
            copies: 0,
        }
    }

    fn settings(&self) -> AppSettings {
        let mut settings = AppSettings::default();
        settings.set_mode_default(
            PresetType::System,
            NarratorMode::Novel,
            self.novel_default_system.clone(),
        );
        settings
    }

    fn system_presets(&self) -> Vec<PromptPreset> {
        let mut presets = vec![
            default_preset(
                "system_default",
                "Default",
                PresetType::System,
                NarratorMode::Novel,
            ),
            default_preset(
                "system_if_default",
                "Interactive Fiction",
                PresetType::System,
                NarratorMode::InteractiveFiction,
            ),
        ];
        presets.extend(self.custom.iter().cloned());
        presets
    }

    fn quantifier_presets(&self) -> Vec<PromptPreset> {
        vec![default_preset(
            "quantifier_default",
            "Default",
            PresetType::Quantifier,
            NarratorMode::Novel,
        )]
    }

    fn impersonate_presets(&self) -> Vec<PromptPreset> {
        vec![default_preset(
            "impersonate_default",
            "Default",
            PresetType::Impersonate,
            NarratorMode::Novel,
        )]
    }

    fn find(&self, id: &str) -> Option<PromptPreset> {
        self.system_presets()
            .into_iter()
            .chain(self.quantifier_presets())
            .chain(self.impersonate_presets())
            .find(|preset| preset.id == id)
    }
}

fn presets_html(presets: &StubPresets) -> String {
    use askama::Template;

    let libraries = PresetLibraries {
        system: presets.system_presets(),
        quantifier: presets.quantifier_presets(),
        impersonate: presets.impersonate_presets(),
        options: Vec::new(),
    };
    PromptPresetsTemplate::new(&libraries, &presets.settings(), None)
        .and_then(|template| template.render())
        .expect("render the Prompt Presets panel")
}

struct StubWorlds {
    worlds: Vec<WorldCard>,
}

impl StubWorlds {
    fn new() -> Self {
        Self {
            worlds: vec![
                WorldCard {
                    key: "redmist_estate".to_string(),
                    name: "Redmist Estate".to_string(),
                    description: "The Redmist Estate stands in Islaport, a large coastal city on the eastern seaboard.".to_string(),
                    ..Default::default()
                },
                WorldCard {
                    key: "test".to_string(),
                    name: STUB_WORLD_NAME.to_string(),
                    description: "A small testing kingdom for UI tests".to_string(),
                    ..Default::default()
                },
            ],
        }
    }
}

fn worlds_html(worlds: &StubWorlds) -> String {
    use askama::Template;

    let games_per_world = HashMap::from([("test".to_string(), 1usize)]);
    WorldsPanelTemplate::from_worlds(&worlds.worlds, &games_per_world)
        .render()
        .expect("render the Worlds panel")
}

fn world_form_html(world: Option<&WorldCard>) -> String {
    use askama::Template;
    use chronicler_engine::domain::model::map::MapDef;

    WorldFormTemplate::from_world_data(world, world.map(|_| MapDef::default()).as_ref(), &[])
        .render()
        .expect("render the World form")
}

const CANNED_OPTIONS: [&str; 3] = [
    "Ask the bartender about *Mrs. R.* of the Test Realm",
    "Examine the merchant's pack",
    "Step outside into the night air",
];

const CANNED_OPTIONS_ALT: [&str; 2] = ["Search the cellar", "Call for the innkeeper"];

fn options_dock_html(alternate: bool, failed: bool) -> String {
    use askama::Template;
    use chronicler_engine::adapters::driving::http::templates::OptionsDockTemplate;
    use chronicler_engine::adapters::driving::http::view_models::OptionsDockViewModel;
    use chronicler_engine::domain::model::dock::OptionsFailure;

    let options: Vec<String> = if alternate {
        CANNED_OPTIONS_ALT.iter().map(|o| o.to_string()).collect()
    } else {
        CANNED_OPTIONS.iter().map(|o| o.to_string()).collect()
    };
    let failure = failed.then(|| OptionsFailure {
        reason: "The model gave no usable Options.".to_string(),
        raw: "stub raw Options answer".to_string(),
    });
    let vm = OptionsDockViewModel::new(options, false, failure);
    OptionsDockTemplate::new(vm)
        .render()
        .expect("render options dock")
}

const TEXT_CHECK_TRIGGER: &str = "casle";

fn text_check_preview_html() -> String {
    use askama::Template;
    use chronicler_engine::adapters::driving::http::templates::TextCheckPreviewTemplate;

    TextCheckPreviewTemplate {
        original: "look at the casle".to_string(),
        corrected: "look at the castle".to_string(),
        issues: vec![],
    }
    .render()
    .expect("render text check preview")
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum StubActionOutcome {
    #[default]
    Pending,
    Error,
    Refused,
    Invalid,
}

#[derive(Debug, Clone, PartialEq, Default)]
pub enum StubStatus {
    #[default]
    Idle,
    Step(Step),
    Pending(PendingRow),
    Autoplay {
        done: u32,
        budget: u32,
        step: Option<Step>,
    },
    Error(GenerationFailureKind, String),
}

struct StubState {
    action_outcome: std::sync::Mutex<StubActionOutcome>,
    status: std::sync::Mutex<StubStatus>,
    retrigger_requests: std::sync::atomic::AtomicUsize,
    action_requests: std::sync::atomic::AtomicUsize,
    last_command: std::sync::Mutex<String>,
    two_swipes: std::sync::atomic::AtomicBool,
    switched: std::sync::atomic::AtomicBool,
    switch_fails: std::sync::atomic::AtomicBool,
    panel_loads_failing: std::sync::atomic::AtomicBool,
    dock_options_live: std::sync::atomic::AtomicBool,
    dock_options_alt: std::sync::atomic::AtomicBool,
    newest_narration: std::sync::Mutex<Option<String>>,
    newest_addition: std::sync::Mutex<Option<String>>,
    extra_oldest: std::sync::atomic::AtomicBool,
    author_images: std::sync::atomic::AtomicBool,
    slow_image_opening: std::sync::atomic::AtomicBool,
    slow_image_permits: tokio::sync::Semaphore,
    save_succeeds: std::sync::atomic::AtomicBool,
    save_invalid: std::sync::atomic::AtomicBool,
    save_invalid_422: std::sync::atomic::AtomicBool,
    saved_texts: std::sync::Mutex<Vec<String>>,
    connection_saves_succeed: std::sync::atomic::AtomicBool,
    role_saves_keep_stored_value: std::sync::atomic::AtomicBool,
    role_saves_failing: std::sync::atomic::AtomicBool,
    role_save_answers_held: std::sync::atomic::AtomicBool,
    role_save_answer_permits: tokio::sync::Semaphore,
    story_writes_refused_as_busy: std::sync::atomic::AtomicBool,
    generation_requests_accepted: std::sync::atomic::AtomicBool,
    request_layers: StubRequestLayers,
    delete_succeeds: std::sync::atomic::AtomicBool,
    reset_succeeds: std::sync::atomic::AtomicBool,
    deleted: std::sync::atomic::AtomicBool,
    degraded_roles: std::sync::Mutex<Vec<RoleHealth>>,
    asks_and_loads_failing: std::sync::atomic::AtomicBool,
    asks_held: std::sync::atomic::AtomicBool,
    screen_loads_held: std::sync::atomic::AtomicBool,
    screen_answer_pace: std::sync::Mutex<ScreenAnswerPace>,
    row_deletes_succeed: std::sync::atomic::AtomicBool,
    world_delete_refused: std::sync::atomic::AtomicBool,
    preset_card_refused: std::sync::atomic::AtomicBool,
    changes: std::sync::Mutex<StubChanges>,
    settings: std::sync::Mutex<AppSettings>,
    change_asks: std::sync::atomic::AtomicUsize,
    loads: std::sync::Mutex<HashMap<String, usize>>,
    screen_requests: std::sync::Mutex<Vec<Vec<String>>>,
    loads_failing: std::sync::atomic::AtomicBool,
    story_log_delay_ms: std::sync::atomic::AtomicU64,
    options_failed: std::sync::atomic::AtomicBool,
    games: std::sync::Mutex<StubGames>,
    presets: std::sync::Mutex<StubPresets>,
    worlds: std::sync::Mutex<StubWorlds>,
    llm_message_count: std::sync::atomic::AtomicUsize,
    llm_extra_messages: std::sync::Mutex<Vec<LlmMessage>>,
    llm_records_pruned: std::sync::atomic::AtomicBool,
    rewrite: std::sync::Mutex<StubRewrite>,
    rewrite_xhr_permits: tokio::sync::Semaphore,
}

struct StubGames {
    active_name: String,
    saved: Vec<(u64, String)>,
    new_game_personas: Vec<PersonaChoiceView>,
    settings_saves_failing: bool,
    settings_saves_refused: bool,
    switches_refused: bool,
    create_succeeds: bool,
    run_held: Option<u64>,
}

impl StubGames {
    fn new() -> Self {
        Self {
            active_name: "Test Realm_2026-09-17_1".to_string(),
            saved: vec![
                (2, "Test Realm — 17 Sep 2026 (2)".to_string()),
                (3, "Test Realm — 17 Sep 2026 (3)".to_string()),
            ],
            new_game_personas: default_new_game_personas(),
            settings_saves_failing: false,
            settings_saves_refused: false,
            switches_refused: false,
            create_succeeds: false,
            run_held: None,
        }
    }
}

#[derive(Debug, Clone)]
struct StubChanges {
    snapshot: RevisionSnapshot,
    game: Option<u64>,
}

impl StubChanges {
    fn new() -> Self {
        Self {
            snapshot: RevisionSnapshot {
                server: "stub-server-1".to_string(),
                revision: 1,
            },
            game: Some(1),
        }
    }

    fn answer(&self) -> serde_json::Value {
        serde_json::to_value(&self.snapshot).expect("the stub snapshot serializes")
    }
}

impl StubState {
    fn bump(&self) {
        self.changes
            .lock()
            .expect("stub changes lock poisoned")
            .snapshot
            .revision += 1;
    }
}

pub struct StubServer {
    addr: SocketAddr,
    shutdown: Arc<std::sync::Mutex<Option<tokio::sync::oneshot::Sender<()>>>>,
    state: Arc<StubState>,
    owns_server: bool,
}

impl StubServer {
    pub async fn start(action_outcome: StubActionOutcome) -> Self {
        let port = get_config_port(CONFIG_PATH).expect("allocate a stub port");
        Self::start_on_port(port, action_outcome).await
    }

    async fn start_on_port(port: u16, action_outcome: StubActionOutcome) -> Self {
        let state = Arc::new(StubState {
            action_outcome: std::sync::Mutex::new(action_outcome),
            status: std::sync::Mutex::new(StubStatus::default()),
            retrigger_requests: std::sync::atomic::AtomicUsize::new(0),
            action_requests: std::sync::atomic::AtomicUsize::new(0),
            last_command: std::sync::Mutex::new(String::new()),
            two_swipes: std::sync::atomic::AtomicBool::new(false),
            switched: std::sync::atomic::AtomicBool::new(false),
            switch_fails: std::sync::atomic::AtomicBool::new(false),
            panel_loads_failing: std::sync::atomic::AtomicBool::new(false),
            dock_options_live: std::sync::atomic::AtomicBool::new(true),
            dock_options_alt: std::sync::atomic::AtomicBool::new(false),
            newest_narration: std::sync::Mutex::new(None),
            newest_addition: std::sync::Mutex::new(None),
            extra_oldest: std::sync::atomic::AtomicBool::new(false),
            author_images: std::sync::atomic::AtomicBool::new(false),
            slow_image_opening: std::sync::atomic::AtomicBool::new(false),
            slow_image_permits: tokio::sync::Semaphore::new(0),
            save_succeeds: std::sync::atomic::AtomicBool::new(false),
            save_invalid: std::sync::atomic::AtomicBool::new(false),
            save_invalid_422: std::sync::atomic::AtomicBool::new(false),
            saved_texts: std::sync::Mutex::new(Vec::new()),
            connection_saves_succeed: std::sync::atomic::AtomicBool::new(false),
            role_saves_keep_stored_value: std::sync::atomic::AtomicBool::new(false),
            role_saves_failing: std::sync::atomic::AtomicBool::new(false),
            role_save_answers_held: std::sync::atomic::AtomicBool::new(false),
            role_save_answer_permits: tokio::sync::Semaphore::new(0),
            story_writes_refused_as_busy: std::sync::atomic::AtomicBool::new(false),
            generation_requests_accepted: std::sync::atomic::AtomicBool::new(false),
            request_layers: StubRequestLayers::default(),
            delete_succeeds: std::sync::atomic::AtomicBool::new(false),
            reset_succeeds: std::sync::atomic::AtomicBool::new(false),
            deleted: std::sync::atomic::AtomicBool::new(false),
            degraded_roles: std::sync::Mutex::new(Vec::new()),
            asks_and_loads_failing: std::sync::atomic::AtomicBool::new(false),
            asks_held: std::sync::atomic::AtomicBool::new(false),
            screen_loads_held: std::sync::atomic::AtomicBool::new(false),
            screen_answer_pace: std::sync::Mutex::new(ScreenAnswerPace::Whole),
            row_deletes_succeed: std::sync::atomic::AtomicBool::new(false),
            world_delete_refused: std::sync::atomic::AtomicBool::new(false),
            preset_card_refused: std::sync::atomic::AtomicBool::new(false),
            changes: std::sync::Mutex::new(StubChanges::new()),
            settings: std::sync::Mutex::new(AppSettings::default()),
            change_asks: std::sync::atomic::AtomicUsize::new(0),
            loads: std::sync::Mutex::new(HashMap::new()),
            screen_requests: std::sync::Mutex::new(Vec::new()),
            loads_failing: std::sync::atomic::AtomicBool::new(false),
            story_log_delay_ms: std::sync::atomic::AtomicU64::new(0),
            options_failed: std::sync::atomic::AtomicBool::new(false),
            games: std::sync::Mutex::new(StubGames::new()),
            presets: std::sync::Mutex::new(StubPresets::new()),
            worlds: std::sync::Mutex::new(StubWorlds::new()),
            llm_message_count: std::sync::atomic::AtomicUsize::new(1),
            llm_extra_messages: std::sync::Mutex::new(Vec::new()),
            llm_records_pruned: std::sync::atomic::AtomicBool::new(false),
            rewrite: std::sync::Mutex::new(StubRewrite::new()),
            rewrite_xhr_permits: tokio::sync::Semaphore::new(0),
        });
        let listener = tokio::net::TcpListener::bind(("127.0.0.1", port))
            .await
            .unwrap_or_else(|e| panic!("bind stub on port {port}: {e}"));
        let addr = listener.local_addr().expect("stub local addr");
        let tx = serve_stub(listener, Arc::clone(&state));
        Self {
            addr,
            shutdown: Arc::new(std::sync::Mutex::new(Some(tx))),
            state,
            owns_server: true,
        }
    }

    pub(crate) fn lent(&self) -> StubServer {
        Self {
            addr: self.addr,
            shutdown: Arc::clone(&self.shutdown),
            state: Arc::clone(&self.state),
            owns_server: false,
        }
    }

    pub fn stop(&self) {
        self.lifecycle_handle().stop();
    }

    pub fn lifecycle_handle(&self) -> StubLifecycleHandle {
        StubLifecycleHandle {
            addr: self.addr,
            shutdown: Arc::clone(&self.shutdown),
            state: Arc::clone(&self.state),
        }
    }

    pub fn addr(&self) -> SocketAddr {
        self.addr
    }

    pub fn url(&self) -> String {
        format!("http://{}", self.addr)
    }

    pub fn status_handle(&self) -> StubStatusHandle {
        StubStatusHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn retrigger_handle(&self) -> StubRetriggerHandle {
        StubRetriggerHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn action_handle(&self) -> StubActionHandle {
        StubActionHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn swipe_handle(&self) -> StubSwipeHandle {
        StubSwipeHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn story_log_handle(&self) -> StubStoryLogHandle {
        StubStoryLogHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn options_handle(&self) -> StubOptionsHandle {
        StubOptionsHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn save_handle(&self) -> StubSaveHandle {
        StubSaveHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn failure_handle(&self) -> StubFailureHandle {
        StubFailureHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn changes_handle(&self) -> StubChangesHandle {
        StubChangesHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn games_handle(&self) -> StubGamesHandle {
        StubGamesHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn llm_handle(&self) -> StubLlmHandle {
        StubLlmHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn row_delete_handle(&self) -> StubRowDeleteHandle {
        StubRowDeleteHandle {
            state: Arc::clone(&self.state),
        }
    }

    pub fn rewrite_handle(&self) -> StubRewriteHandle {
        StubRewriteHandle {
            state: Arc::clone(&self.state),
        }
    }
}

impl Drop for StubServer {
    fn drop(&mut self) {
        if !self.owns_server {
            return;
        }
        let sender = self
            .shutdown
            .lock()
            .unwrap_or_else(|poisoned| poisoned.into_inner())
            .take();
        if let Some(tx) = sender {
            let _ = tx.send(());
        }
        release_port_lock(self.addr.port());
    }
}

pub async fn wait_until_port_closed(addr: SocketAddr) {
    let deadline = std::time::Instant::now() + std::time::Duration::from_secs(5);
    while std::time::Instant::now() < deadline {
        if tokio::net::TcpStream::connect(addr).await.is_err() {
            return;
        }
        tokio::time::sleep(POLL_INTERVAL).await;
    }
    panic!("{addr} still accepts connections 5s after its stub stopped");
}

fn serve_stub(
    listener: tokio::net::TcpListener,
    state: Arc<StubState>,
) -> tokio::sync::oneshot::Sender<()> {
    let app = stub_router(state);
    let (tx, rx) = tokio::sync::oneshot::channel::<()>();
    tokio::spawn(async move {
        let _ = axum::serve(listener, app)
            .with_graceful_shutdown(async move {
                let _ = rx.await;
            })
            .await;
    });
    tx
}

fn stub_router(state: Arc<StubState>) -> Router {
    Router::new()
        .route("/", get(index))
        .route("/action/check", post(action_check))
        .route("/action", post(action_send))
        .route("/connections/add", post(save_connection))
        .route("/connections/:id/edit", post(save_connection))
        .route("/connections/set-narrator", post(set_narrator))
        .route("/connections/set-quantifier", post(set_quantifier))
        .route("/connections/test", post(test_connection_form))
        .route("/connections/:id/test", post(test_saved_connection))
        .route(
            "/prompt-presets",
            post(|| async { invalid_answer("Invalid preset type") }),
        )
        .route(
            "/prompt-presets/:id",
            post(|| async { failed_answer("preset save failure") }),
        )
        .route("/prompt-presets/:id/delete", post(delete_preset))
        .route("/prompt-presets/:id/mode-default", post(set_mode_default))
        .route("/prompt-presets/:id/duplicate", post(duplicate_preset))
        .route("/worlds", post(save_world))
        .route("/worlds/:key", post(save_world))
        .route("/settings/text-check", post(save_text_check))
        .route("/games/:id/delete", post(delete_game))
        .route("/games/:id/settings", post(save_game_settings))
        .route("/games", post(create_game))
        .route("/games/:id/switch", post(switch_game))
        .route("/rewrite", post(rewrite_request))
        .route("/rewrite/new-draft", post(rewrite_new_draft))
        .route("/rewrite/show", post(rewrite_show))
        .route("/rewrite/use", post(rewrite_use))
        .route("/history/:id", post(save_message))
        .route("/reset", post(reset_game))
        .route("/worlds/:key/delete", post(delete_world))
        .route("/history/delete", post(delete_message))
        .route("/swipe/new", post(retry_swipe))
        .route("/autoplay", post(start_autoplay))
        .route("/retrigger", post(record_retrigger))
        .route("/message/:id/swipe/:index", post(switch_swipe))
        .route("/status/reset-busy", post(reset_busy))
        .route("/changes", get(changes_answer))
        .route("/screen", get(screen_answer))
        .route("/stub/touch", get(touch_revision))
        .route("/probe/:name", post(|| async { StatusCode::OK }))
        .route(
            "/fragment/llm-messages/:id",
            get(llm_message_record_fragment),
        )
        .route(
            "/fragment/connections/new",
            get(|| async { Html(connection_form_html(None)) }),
        )
        .route(
            "/fragment/connections/:id/edit",
            get(|| async {
                let settings = AppSettings::default();
                Html(connection_form_html(Some(&settings.connections[0])))
            }),
        )
        .route(
            "/fragment/prompt-presets/new",
            get(preset_add_form_fragment),
        )
        .route(
            "/fragment/prompt-presets/:id/edit",
            get(preset_edit_form_fragment),
        )
        .route(
            "/fragment/prompt-presets/:id/view",
            get(preset_view_form_fragment),
        )
        .route(
            "/fragment/worlds/new",
            get(|| async { Html(world_form_html(None)) }),
        )
        .route("/worlds/:key/edit", get(edit_world_form_fragment))
        .route("/fragment/games/new", get(new_game_form_fragment))
        .route(
            "/fragment/games/:id/settings",
            get(game_settings_form_fragment),
        )
        .route("/fragment/message/:id/room", get(room_form_fragment))
        .route(SLOW_IMAGE_ROUTE, get(slow_image))
        .nest_service("/assets", tower_http::services::ServeDir::new("assets"))
        .nest_service("/data", tower_http::services::ServeDir::new("data"))
        .nest_service(
            "/tests/data/images",
            tower_http::services::ServeDir::new("tests/data/images"),
        )
        .layer(axum::middleware::from_fn_with_state(
            Arc::clone(&state),
            pace_screen_answers_middleware,
        ))
        .layer(axum::middleware::from_fn_with_state(
            Arc::clone(&state),
            count_and_fail_reads_middleware,
        ))
        .layer(axum::middleware::from_fn_with_state(
            Arc::clone(&state),
            request_answers_middleware,
        ))
        .layer(axum::middleware::from_fn(describe_answers))
        .with_state(state)
}

async fn create_game(State(state): State<Arc<StubState>>) -> Response<Body> {
    let succeeds = state
        .games
        .lock()
        .expect("stub games lock poisoned")
        .create_succeeds;
    if !succeeds {
        return invalid_answer("Unknown World 'stub'");
    }
    state
        .changes
        .lock()
        .expect("stub changes lock poisoned")
        .game = Some(10);
    state.bump();
    (StatusCode::OK, "").into_response()
}

async fn switch_game(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<u64>,
) -> Response<Body> {
    if state
        .games
        .lock()
        .expect("stub games lock poisoned")
        .switches_refused
    {
        return refused(RefusalKind::Busy);
    }
    state
        .changes
        .lock()
        .expect("stub changes lock poisoned")
        .game = Some(id);
    state.bump();
    (StatusCode::OK, "").into_response()
}

async fn reset_game(State(state): State<Arc<StubState>>) -> Response<Body> {
    if !state
        .reset_succeeds
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return failed_answer("Stub reset failure");
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

async fn new_game_form_fragment(State(state): State<Arc<StubState>>) -> Html<String> {
    let personas = state
        .games
        .lock()
        .expect("stub games lock poisoned")
        .new_game_personas
        .clone();
    Html(new_game_form_html(&personas))
}

async fn room_form_fragment(
    axum::extract::Path(message_id): axum::extract::Path<u64>,
) -> Html<String> {
    use askama::Template;
    use chronicler_engine::adapters::driving::http::chat_window::room_template::RoomDialogTemplate;
    use chronicler_engine::application::games::view_query::{RoomPicker, RoomPickerItem};

    let picker = RoomPicker {
        message_id,
        current_room_id: "tavern".to_string(),
        map_rooms: vec![
            RoomPickerItem {
                id: "tavern".to_string(),
                name: "Test Tavern".to_string(),
                description: "Warm hearth and oak benches.".to_string(),
            },
            RoomPickerItem {
                id: "library".to_string(),
                name: "Library & Study".to_string(),
                description: "Tall mahogany shelves and quiet lamplight.".to_string(),
            },
        ],
        added_rooms: Vec::new(),
    };
    Html(
        RoomDialogTemplate::from_picker(picker)
            .render()
            .expect("render room dialog"),
    )
}

async fn game_settings_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<u64>,
) -> Response<Body> {
    let games = state.games.lock().expect("stub games lock poisoned");
    let display_name = if id == 1 {
        Some(games.active_name.clone())
    } else {
        games
            .saved
            .iter()
            .find(|(saved, _)| *saved == id)
            .map(|(_, name)| name.clone())
    };
    match display_name {
        Some(display_name) => Html(game_settings_form_html(
            GameSettingsFormKind::Edit {
                game_id: id,
                display_name,
                world_name: STUB_WORLD_NAME.to_string(),
                persona_name: STUB_PERSONA_NAME.to_string(),
                held: games.run_held == Some(id),
            },
            &stub_game_settings(),
        ))
        .into_response(),
        None => not_found_answer(MissingRecord::Game),
    }
}

async fn llm_messages_fragment(
    State(state): State<Arc<StubState>>,
    llm_messages_filter: Option<LlmMessagesFilter>,
) -> Html<String> {
    Html(llm_messages_html(&state, llm_messages_filter))
}

async fn llm_message_record_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<i64>,
) -> Response<Body> {
    use askama::Template;
    use chronicler_engine::adapters::driving::http::templates::LlmMessageRecordTemplate;
    use std::sync::atomic::Ordering::SeqCst;

    let record = all_stub_llm_messages(&state)
        .into_iter()
        .find(|message| message.id == id)
        .filter(|_| !state.llm_records_pruned.load(SeqCst));
    match record {
        Some(message) => Html(
            LlmMessageRecordTemplate::new(&message)
                .render()
                .expect("render the LLM message record"),
        )
        .into_response(),
        None => not_found_answer(MissingRecord::LlmMessage),
    }
}

async fn delete_game(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<u64>,
) -> Response<Body> {
    state
        .games
        .lock()
        .expect("stub games lock poisoned")
        .saved
        .retain(|(saved, _)| *saved != id);
    state.bump();
    (StatusCode::OK, "").into_response()
}

#[derive(serde::Deserialize)]
struct GameSettingsSaveForm {
    display_name: String,
}

async fn save_game_settings(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<u64>,
    Form(form): Form<GameSettingsSaveForm>,
) -> Response<Body> {
    {
        let mut games = state.games.lock().expect("stub games lock poisoned");
        if games.settings_saves_refused {
            return refused(RefusalKind::Busy);
        }
        if games.settings_saves_failing {
            return failed_answer("Stub Game settings failure");
        }
        if id == 1 {
            games.active_name = form.display_name;
        } else if let Some((_, name)) = games.saved.iter_mut().find(|(saved, _)| *saved == id) {
            *name = form.display_name;
        }
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

async fn story_log_fragment(State(state): State<Arc<StubState>>) -> Html<String> {
    let world_description = state
        .author_images
        .load(std::sync::atomic::Ordering::SeqCst)
        .then(|| format!("The Test Realm lies north of the sea.\n\n![The estate]({WIDE_IMAGE})"));
    Html(story_log_html(
        &story_entries(&state),
        stub_busy(&state).as_ref(),
        world_description,
    ))
}

async fn slow_image(State(state): State<Arc<StubState>>) -> Response<Body> {
    state
        .slow_image_permits
        .acquire()
        .await
        .expect("the slow image gate closed")
        .forget();
    let picture = tokio::fs::read(SLOW_IMAGE_FILE)
        .await
        .expect("the slow image file is readable");
    (
        [
            (header::CONTENT_TYPE, "image/png"),
            (header::CACHE_CONTROL, "no-store"),
        ],
        picture,
    )
        .into_response()
}

fn story_entries(state: &StubState) -> Vec<StoryRow> {
    use std::sync::atomic::Ordering::SeqCst;
    let mut entries = if state.two_swipes.load(SeqCst) {
        if state.switched.load(SeqCst) {
            restored_swipe_entries()
        } else {
            two_swipe_entries()
        }
    } else if state.extra_oldest.load(SeqCst) {
        story_log_entries_with_extra_oldest()
    } else {
        default_story_log_entries()
    };
    if let Some(addition) = state
        .newest_addition
        .lock()
        .expect("stub addition lock poisoned")
        .clone()
    {
        if let Some(newest) = entries.last_mut() {
            newest.text = format!("{}\n\n{addition}", newest.text);
        }
    }
    if state.author_images.load(SeqCst) {
        show_an_image_in_the_opening(&mut entries);
    }
    if state.slow_image_opening.load(SeqCst) {
        show_the_slow_image_in_the_opening(&mut entries);
    }
    if let Some(text) = state
        .newest_narration
        .lock()
        .expect("stub narration lock poisoned")
        .clone()
    {
        entries.push(StoryRow {
            id: 4,
            text,
            message_type: MessageType::Narration,
            timestamp: Utc.with_ymd_and_hms(2026, 1, 1, 19, 9, 0).unwrap(),
            ..default_story_row(MessageType::Narration)
        });
    }
    if state.deleted.load(SeqCst) {
        entries.pop();
    }
    entries
}

fn refuse_unless_last_message(state: &StubState, named: u64) -> Option<Response<Body>> {
    let last = story_entries(state).last().map(|entry| entry.id);
    (last != Some(named)).then(|| refused(RefusalKind::LastMessageChanged))
}

const SLOW_IMAGE_OPENING_FILLER: &str = "The innkeeper sets down the mug and leans on the \
bar. \"The roads east are quiet this season,\" she says, \"but the pass above the village \
has been closed since the storm. Two carts went up and neither came back down, and the \
watch has stopped sending anyone after them.\" She wipes the same clean spot on the bar \
again and looks toward the door. \"If you mean to go that way, find the old surveyor first. \
He lives past the mill, and he knows every track on that mountain, including the ones that \
the maps leave out.\"\n\nThe fire settles, and the room grows quiet around the sound of \
it. A card player in the corner folds his hand and watches the door as though he expects \
someone. The merchant with the pack has already gone, and the cold that comes through the \
doorway carries the smell of snow from the high country. Somewhere above the village a \
bell rings once, slowly, and no one in the tavern looks up.";

fn show_the_slow_image_in_the_opening(entries: &mut [StoryRow]) {
    if let Some(opening) = entries.iter_mut().find(|entry| entry.id == 1) {
        opening.maker = Maker::WorldOpening;
        opening.text = format!(
            "{}\n\n{SLOW_IMAGE_OPENING_FILLER}\n\n![The headshot]({SLOW_IMAGE_ROUTE})",
            opening.text
        );
    }
}

fn show_an_image_in_the_opening(entries: &mut [StoryRow]) {
    if let Some(opening) = entries.iter_mut().find(|entry| entry.id == 1) {
        opening.maker = Maker::WorldOpening;
        opening.text = format!("![The bartender]({TALL_IMAGE})\n\n{}", opening.text);
    }
}

fn story_log_entries_with_extra_oldest() -> Vec<StoryRow> {
    let mut entries = default_story_log_entries();
    entries.insert(
        0,
        StoryRow {
            id: 3,
            text: "An older turn the next load will drop.".to_string(),
            message_type: MessageType::Narration,
            timestamp: Utc.with_ymd_and_hms(2026, 1, 1, 19, 6, 0).unwrap(),
            ..default_story_row(MessageType::Narration)
        },
    );
    entries
}

const PANEL_PARTS: [&str; 4] = ["worlds", "games", "settings", "prompt-presets"];

async fn request_answers_middleware(
    State(state): State<Arc<StubState>>,
    request: axum::extract::Request,
    next: axum::middleware::Next,
) -> Response<Body> {
    let read_changes = || {
        let changes = state.changes.lock().expect("stub changes lock poisoned");
        (changes.snapshot.stamp(), changes.game)
    };
    state
        .request_layers
        .answer(request, next, read_changes)
        .await
}

async fn count_and_fail_reads_middleware(
    State(state): State<Arc<StubState>>,
    request: axum::extract::Request,
    next: axum::middleware::Next,
) -> Response<Body> {
    use std::sync::atomic::Ordering::SeqCst;
    let path = request.uri().path().to_string();
    let query = request.uri().query().unwrap_or_default().to_string();
    let is_load = path.starts_with("/fragment/") || path == "/screen";
    let parts: Vec<&str> = if path == "/screen" {
        query
            .split('&')
            .filter_map(|pair| pair.strip_prefix("parts="))
            .flat_map(|names| names.split(','))
            .collect()
    } else {
        Vec::new()
    };
    if is_load {
        let mut loads = state.loads.lock().expect("stub load counts lock poisoned");
        *loads.entry(path.clone()).or_insert(0) += 1;
        for part in &parts {
            *loads.entry(part.to_string()).or_insert(0) += 1;
        }
    }
    if path == "/changes" {
        state.change_asks.fetch_add(1, SeqCst);
    }
    let delay_ms = state.story_log_delay_ms.load(SeqCst);
    if parts.contains(&"story-log") && delay_ms > 0 {
        tokio::time::sleep(std::time::Duration::from_millis(delay_ms)).await;
    }
    let is_panel_load = parts.iter().any(|part| PANEL_PARTS.contains(part));
    if is_panel_load && state.panel_loads_failing.load(SeqCst) {
        return failed_answer("panel load failed");
    }
    let held = (path == "/changes" && state.asks_held.load(SeqCst))
        || (path == "/screen" && state.screen_loads_held.load(SeqCst));
    if held {
        std::future::pending::<()>().await;
    }
    let is_read = is_load || path == "/changes";
    let failing =
        state.asks_and_loads_failing.load(SeqCst) || (is_load && state.loads_failing.load(SeqCst));
    if is_read && failing {
        return failed_answer("read failed");
    }
    next.run(request).await
}

async fn pace_screen_answers_middleware(
    State(state): State<Arc<StubState>>,
    request: axum::extract::Request,
    next: axum::middleware::Next,
) -> Response<Body> {
    let is_screen = request.uri().path() == "/screen";
    let answer = next.run(request).await;
    let pace = *state
        .screen_answer_pace
        .lock()
        .expect("stub screen pace lock poisoned");
    if !is_screen || pace == ScreenAnswerPace::Whole {
        return answer;
    }
    paced_answer(answer, pace).await
}

pub const SCREEN_ANSWER_PIECES: usize = 8;
pub const SCREEN_ANSWER_PIECE_GAP: std::time::Duration = std::time::Duration::from_millis(100);

async fn paced_answer(answer: Response<Body>, pace: ScreenAnswerPace) -> Response<Body> {
    let (head, body) = answer.into_parts();
    let bytes = axum::body::to_bytes(body, usize::MAX)
        .await
        .expect("stub screen answer body");
    let piece_len = bytes.len().div_ceil(SCREEN_ANSWER_PIECES).max(1);
    let pieces: Vec<axum::body::Bytes> = bytes
        .chunks(piece_len)
        .map(axum::body::Bytes::copy_from_slice)
        .collect();
    let stream = futures_util::stream::unfold(
        (pieces.into_iter(), true),
        move |(mut rest, first)| async move {
            if !first {
                if pace == ScreenAnswerPace::StallAfterStart {
                    std::future::pending::<()>().await;
                }
                tokio::time::sleep(SCREEN_ANSWER_PIECE_GAP).await;
            }
            let piece = rest.next()?;
            Some((Ok::<_, std::convert::Infallible>(piece), (rest, false)))
        },
    );
    Response::from_parts(head, Body::from_stream(stream))
}

async fn failure_banner_fragment(State(state): State<Arc<StubState>>) -> Html<String> {
    let roles = state
        .degraded_roles
        .lock()
        .expect("stub degraded roles lock poisoned");
    Html(failure_banner_html_for(&roles))
}

async fn settings_fragment(State(state): State<Arc<StubState>>) -> Html<String> {
    let settings = state.settings.lock().expect("stub settings lock poisoned");
    let roles = state
        .degraded_roles
        .lock()
        .expect("stub degraded roles lock poisoned");
    Html(settings_html(&settings, &roles))
}

async fn set_narrator(
    State(state): State<Arc<StubState>>,
    Form(form): Form<HashMap<String, String>>,
) -> Response<Body> {
    save_role(state, form, |settings, id| {
        settings.narration_connection_id = id;
    })
    .await
}

async fn set_quantifier(
    State(state): State<Arc<StubState>>,
    Form(form): Form<HashMap<String, String>>,
) -> Response<Body> {
    save_role(state, form, |settings, id| {
        settings.quantifier_connection_id = id;
    })
    .await
}

async fn save_role(
    state: Arc<StubState>,
    form: HashMap<String, String>,
    assign: impl FnOnce(&mut AppSettings, String),
) -> Response<Body> {
    if state
        .role_saves_failing
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return failed_answer("Stub role save failure");
    }
    let keeps = state
        .role_saves_keep_stored_value
        .load(std::sync::atomic::Ordering::SeqCst);
    if let (Some(id), false) = (form.get("connection_id"), keeps) {
        let mut settings = state.settings.lock().expect("stub settings lock poisoned");
        assign(&mut settings, id.clone());
    }
    state.bump();
    if state
        .role_save_answers_held
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        state
            .role_save_answer_permits
            .acquire()
            .await
            .expect("role save answer gate closed")
            .forget();
    }
    (StatusCode::OK, "").into_response()
}

async fn test_saved_connection(
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Html<String> {
    use askama::Template;

    Html(
        ConnectionTestDialogTemplate::new(id.clone(), connection_test_result_html(&id))
            .render()
            .expect("render connection test dialog"),
    )
}

pub const FAILING_TEST_MODEL: &str = "failing-model";

#[derive(serde::Deserialize)]
struct ConnectionTestForm {
    #[serde(default)]
    conn_model: String,
}

async fn test_connection_form(Form(form): Form<ConnectionTestForm>) -> Html<String> {
    if form.conn_model == FAILING_TEST_MODEL {
        return Html(connection_test_failure_html(
            "connection-test-form-popover",
            "The stub provider failed the test.",
        ));
    }
    Html(connection_test_result_html("typed-model"))
}

async fn save_connection(State(state): State<Arc<StubState>>) -> Response<Body> {
    if state
        .connection_saves_succeed
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return (StatusCode::OK, "").into_response();
    }
    invalid_answer("Unknown LLM backend 'bogus_provider'")
}

async fn save_text_check(
    State(state): State<Arc<StubState>>,
    Form(form): Form<HashMap<String, String>>,
) -> Response<Body> {
    use chronicler_engine::domain::model::settings::TextCheckMode;
    let mode = match form.get("check_mode").map(String::as_str) {
        Some("spell") => Some(TextCheckMode::Spell),
        Some("grammar") => Some(TextCheckMode::Grammar),
        Some("spell_grammar") => Some(TextCheckMode::SpellGrammar),
        Some("disabled") => Some(TextCheckMode::Disabled),
        _ => None,
    };
    if let Some(mode) = mode {
        state
            .settings
            .lock()
            .expect("stub settings lock poisoned")
            .text_check
            .mode = mode;
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

fn swipe_script_entries(text: &str, active_swipe_index: usize) -> Vec<StoryRow> {
    vec![StoryRow {
        id: 1,
        text: text.to_string(),
        message_type: MessageType::Narration,
        timestamp: Utc.with_ymd_and_hms(2026, 1, 1, 19, 7, 0).unwrap(),
        swipe_count: 2,
        active_swipe_index,
        ..default_story_row(MessageType::Narration)
    }]
}

fn two_swipe_entries() -> Vec<StoryRow> {
    swipe_script_entries("A tavern by night.", 1)
}

fn restored_swipe_entries() -> Vec<StoryRow> {
    swipe_script_entries("A road at dawn.", 0)
}

async fn switch_swipe(State(state): State<Arc<StubState>>) -> Response<Body> {
    use std::sync::atomic::Ordering::SeqCst;
    if state.story_writes_refused_as_busy.load(SeqCst) {
        return refused(RefusalKind::Busy);
    }
    if state.switch_fails.load(SeqCst) {
        return failed_answer("Stub swipe switch failure");
    }
    state.switched.store(true, SeqCst);
    state.dock_options_live.store(false, SeqCst);
    state.bump();
    Html(story_log_html(
        &restored_swipe_entries(),
        stub_busy(&state).as_ref(),
        None,
    ))
    .into_response()
}

async fn reset_busy(State(state): State<Arc<StubState>>) -> Response<Body> {
    *state.status.lock().expect("stub status lock poisoned") = StubStatus::Idle;
    state.bump();
    (StatusCode::OK, "reset").into_response()
}

async fn changes_answer(State(state): State<Arc<StubState>>) -> axum::Json<serde_json::Value> {
    let answer = state
        .changes
        .lock()
        .expect("stub changes lock poisoned")
        .answer();
    axum::Json(answer)
}

async fn options_dock_fragment(State(state): State<Arc<StubState>>) -> Html<String> {
    use std::sync::atomic::Ordering::SeqCst;
    if state.dock_options_live.load(SeqCst) {
        Html(options_dock_html(
            state.dock_options_alt.load(SeqCst),
            state.options_failed.load(SeqCst),
        ))
    } else {
        Html(String::new())
    }
}

const STUB_POLL_MS: &str = "100";

async fn index() -> impl IntoResponse {
    (
        [(header::CONTENT_TYPE, "text/html; charset=utf-8")],
        DASHBOARD_SHELL.replace(
            "data-poll-ms=\"1000\"",
            &format!("data-poll-ms=\"{STUB_POLL_MS}\""),
        ),
    )
}

async fn screen_part_html(
    state: &Arc<StubState>,
    name: &str,
    games_page: u64,
    llm_messages_filter: Option<LlmMessagesFilter>,
    rewrite_message: Option<u64>,
) -> Option<String> {
    let state = || State(Arc::clone(state));
    Some(match name {
        "header" => header_html(&state().0.games.lock().expect("stub games lock poisoned")),
        "failure-banner" => failure_banner_fragment(state()).await.0,
        "story-log" => story_log_fragment(state()).await.0,
        "visual-sidebar" => FIXTURE_VISUAL_SIDEBAR.to_string(),
        "rewrite-panel" => render_rewrite_panel_html(&state().0, rewrite_message),
        "options-dock" => options_dock_fragment(state()).await.0,
        "more-actions-control" => more_actions_control_answer(stub_busy(&state().0).as_ref()),
        "autoplay-start-control" => autoplay_start_control_answer(stub_busy(&state().0).as_ref()),
        "send-control" => send_control_answer(stub_busy(&state().0).as_ref()),
        "autoplay-controls" => autoplay_controls_answer(stub_busy(&state().0).as_ref()),
        "status-display" => status_display_html(&state().0),
        "settings" => settings_fragment(state()).await.0,
        "prompt-presets" => presets_fragment(state()).await.0,
        "worlds" => worlds_fragment(state()).await.0,
        "games" => games_html(
            &state().0.games.lock().expect("stub games lock poisoned"),
            games_page,
        ),
        "llm-messages" => llm_messages_fragment(state(), llm_messages_filter).await.0,
        _ => return None,
    })
}

async fn screen_answer(
    State(state): State<Arc<StubState>>,
    axum::extract::Query(query): axum::extract::Query<HashMap<String, String>>,
) -> Response<Body> {
    let names: Vec<String> = query
        .get("parts")
        .map(|parts| parts.split(',').map(str::to_string).collect())
        .unwrap_or_default();
    let games_page = query
        .get("games_page")
        .and_then(|page| page.parse().ok())
        .unwrap_or(1);
    let llm_messages_filter =
        match chronicler_engine::adapters::driving::http::screen::handlers::parse_llm_game_query(
            query.get("llm_game").map(String::as_str),
        ) {
            Ok(filter) => filter,
            Err(message) => return invalid_answer(message),
        };
    let rewrite_message = query
        .get("rewrite_message")
        .and_then(|value| value.parse().ok());
    let (stamp, game) = {
        let changes = state.changes.lock().expect("stub changes lock poisoned");
        (changes.snapshot.stamp(), changes.game)
    };
    state
        .screen_requests
        .lock()
        .expect("stub screen requests lock poisoned")
        .push(names.clone());
    let mut body = String::new();
    for name in &names {
        let Some(html) = screen_part_html(
            &state,
            name,
            games_page,
            llm_messages_filter,
            rewrite_message,
        )
        .await
        else {
            return (StatusCode::BAD_REQUEST, format!("unknown part {name}")).into_response();
        };
        body.push_str(&format!("<template data-part=\"{name}\">{html}</template>"));
    }
    (
        StatusCode::OK,
        [
            (header::CONTENT_TYPE, "text/html; charset=utf-8".to_string()),
            (header::HeaderName::from_static("x-revision"), stamp),
            (
                header::HeaderName::from_static("x-game"),
                game.map(|id| id.to_string()).unwrap_or_default(),
            ),
        ],
        body,
    )
        .into_response()
}

async fn touch_revision(State(state): State<Arc<StubState>>) -> Response<Body> {
    state
        .changes
        .lock()
        .expect("stub changes lock poisoned")
        .snapshot
        .revision += 1;
    (StatusCode::OK, "").into_response()
}

async fn action_check(
    State(state): State<Arc<StubState>>,
    Form(form): Form<HashMap<String, String>>,
) -> Response<Body> {
    state
        .action_requests
        .fetch_add(1, std::sync::atomic::Ordering::SeqCst);
    let command = form.get("command").map(String::as_str).unwrap_or_default();
    *state
        .last_command
        .lock()
        .expect("stub last command lock poisoned") = command.to_string();
    if command.contains(TEXT_CHECK_TRIGGER) {
        return (
            StatusCode::OK,
            [(header::CONTENT_TYPE, "text/html; charset=utf-8")],
            text_check_preview_html(),
        )
            .into_response();
    }
    let outcome = *state
        .action_outcome
        .lock()
        .expect("stub action outcome lock poisoned");
    match outcome {
        StubActionOutcome::Pending => dispatched_action(&state, command),
        StubActionOutcome::Refused => refused(RefusalKind::Busy),
        StubActionOutcome::Error => action_failure(command),
        StubActionOutcome::Invalid => invalid_answer(INVALID_ACTION_MESSAGE),
    }
}

pub const INVALID_ACTION_MESSAGE: &str = "The value is not allowed";

fn dispatched(state: &StubState) -> Response<Body> {
    *state.status.lock().expect("stub status lock poisoned") = StubStatus::Step(Step::Narrating);
    state.bump();
    (StatusCode::OK, "").into_response()
}

fn dispatched_action(state: &StubState, command: &str) -> Response<Body> {
    let status = if command.trim().is_empty() || command.starts_with('/') {
        StubStatus::Step(Step::Narrating)
    } else {
        StubStatus::Pending(PendingRow::new(command))
    };
    *state.status.lock().expect("stub status lock poisoned") = status;
    state.bump();
    (StatusCode::OK, "").into_response()
}

fn action_failure(command: &str) -> Response<Body> {
    failed_answer(format!("Failed to process action: {command}"))
}

fn busy_of(status: &StubStatus) -> Option<Busy> {
    match status.clone() {
        StubStatus::Step(step) => Some(Busy::Job(JobProgress {
            step: step.clone(),
            pending: None,
            send_free: matches!(step, Step::Options | Step::WritingAhead),
        })),
        StubStatus::Pending(row) => Some(Busy::Job(JobProgress {
            step: Step::Narrating,
            pending: Some(row),
            send_free: false,
        })),
        StubStatus::Autoplay { done, budget, step } => Some(Busy::Autoplay {
            progress: AutoplayProgress { done, budget },
            job: step.map(|step| JobProgress {
                step,
                pending: None,
                send_free: false,
            }),
        }),
        StubStatus::Idle | StubStatus::Error(..) => None,
    }
}

fn stub_busy(state: &StubState) -> Option<Busy> {
    busy_of(&state.status.lock().expect("stub status lock poisoned"))
}

fn status_display_html(state: &StubState) -> String {
    let status = state
        .status
        .lock()
        .expect("stub status lock poisoned")
        .clone();
    match (busy_of(&status), status) {
        (Some(busy), _) => busy_answer(&busy),
        (None, StubStatus::Error(kind, raw)) => failure_answer(&GenerationFailure {
            kind,
            named: raw.clone(),
            raw,
        }),
        (None, _) => idle_answer(),
    }
}

async fn action_send(
    State(state): State<Arc<StubState>>,
    Form(form): Form<HashMap<String, String>>,
) -> Response<Body> {
    let command = form.get("command").map(String::as_str).unwrap_or_default();
    let outcome = *state
        .action_outcome
        .lock()
        .expect("stub action outcome lock poisoned");
    match outcome {
        StubActionOutcome::Error => action_failure(command),
        StubActionOutcome::Refused => refused(RefusalKind::Busy),
        StubActionOutcome::Pending => dispatched_action(&state, command),
        StubActionOutcome::Invalid => invalid_answer(INVALID_ACTION_MESSAGE),
    }
}

async fn retry_swipe(
    State(state): State<Arc<StubState>>,
    Form(form): Form<LastMessageForm>,
) -> Response<Body> {
    let Some(named) = form.named() else {
        return names_no_message();
    };
    if state
        .story_writes_refused_as_busy
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return refused(RefusalKind::Busy);
    }
    if let Some(refusal) = refuse_unless_last_message(&state, named) {
        return refusal;
    }
    if state
        .generation_requests_accepted
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return dispatched(&state);
    }
    failed_answer("Stub retry failure")
}

async fn start_autoplay(State(state): State<Arc<StubState>>) -> Response<Body> {
    let outcome = *state
        .action_outcome
        .lock()
        .expect("stub action outcome lock poisoned");
    match outcome {
        StubActionOutcome::Pending => {
            *state.status.lock().expect("stub status lock poisoned") = StubStatus::Autoplay {
                done: 0,
                budget: 10,
                step: Some(Step::Narrating),
            };
            state.bump();
            (StatusCode::OK, "").into_response()
        }
        StubActionOutcome::Refused => refused(RefusalKind::Busy),
        StubActionOutcome::Error => failed_answer("Stub autoplay failure"),
        StubActionOutcome::Invalid => invalid_answer(INVALID_ACTION_MESSAGE),
    }
}

async fn record_retrigger(
    State(state): State<Arc<StubState>>,
    Form(form): Form<LastMessageForm>,
) -> Response<Body> {
    state
        .retrigger_requests
        .fetch_add(1, std::sync::atomic::Ordering::SeqCst);
    let Some(named) = form.named() else {
        return names_no_message();
    };
    if state
        .story_writes_refused_as_busy
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return refused(RefusalKind::Busy);
    }
    if let Some(refusal) = refuse_unless_last_message(&state, named) {
        return refusal;
    }
    if state
        .generation_requests_accepted
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return dispatched(&state);
    }
    failed_answer("Stub retrigger failure")
}

async fn presets_fragment(State(state): State<Arc<StubState>>) -> Html<String> {
    let presets = state.presets.lock().expect("stub presets lock poisoned");
    Html(presets_html(&presets))
}

async fn delete_preset(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    if state
        .row_deletes_succeed
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        state
            .presets
            .lock()
            .expect("stub presets lock poisoned")
            .custom
            .retain(|preset| preset.id != id);
        state.bump();
        (StatusCode::OK, "").into_response()
    } else {
        invalid_answer("Preset is a mode default; change the default before deleting")
    }
}

#[derive(serde::Deserialize)]
struct ModeDefaultQuery {
    mode: Option<String>,
}

async fn set_mode_default(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<String>,
    axum::extract::Query(query): axum::extract::Query<ModeDefaultQuery>,
) -> Response<Body> {
    if query.mode.as_deref().unwrap_or("novel") == "novel" {
        state
            .presets
            .lock()
            .expect("stub presets lock poisoned")
            .novel_default_system = id;
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

async fn duplicate_preset(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    {
        let mut presets = state.presets.lock().expect("stub presets lock poisoned");
        let Some(source) = presets.find(&id) else {
            return invalid_answer("Preset not found");
        };
        presets.copies += 1;
        let number = presets.copies;
        let mut copy = source.clone();
        copy.id = format!("{}_copy{number}", source.id);
        copy.name = format!("{} (Copy {number})", source.name);
        copy.is_default = false;
        presets.custom.push(copy);
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

async fn preset_add_form_fragment(
    axum::extract::Query(query): axum::extract::Query<HashMap<String, String>>,
) -> Response<Body> {
    let preset_type = query
        .get("type")
        .and_then(|value| PresetType::try_from(value.as_str()).ok());
    match preset_type {
        Some(preset_type) => {
            use askama::Template;
            Html(
                PresetAddFormTemplate::for_type(preset_type)
                    .render()
                    .expect("render the preset Add form"),
            )
            .into_response()
        }
        None => invalid_answer("Invalid preset type"),
    }
}

async fn preset_edit_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    use std::sync::atomic::Ordering::SeqCst;
    if state.preset_card_refused.load(SeqCst) {
        return invalid_answer("Cannot edit default presets");
    }
    let presets = state.presets.lock().expect("stub presets lock poisoned");
    match presets.find(&id) {
        Some(preset) => {
            Html(preset_edit_form_html(&preset, "system").expect("render the preset edit form"))
                .into_response()
        }
        None => not_found_answer(MissingRecord::Preset(None)),
    }
}

async fn preset_view_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(id): axum::extract::Path<String>,
) -> Response<Body> {
    let presets = state.presets.lock().expect("stub presets lock poisoned");
    match presets.find(&id) {
        Some(preset) => Html(preset_view_form_html(&preset).expect("render the preset view form"))
            .into_response(),
        None => not_found_answer(MissingRecord::Preset(None)),
    }
}

async fn worlds_fragment(State(state): State<Arc<StubState>>) -> Html<String> {
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    Html(worlds_html(&worlds))
}

async fn edit_world_form_fragment(
    State(state): State<Arc<StubState>>,
    axum::extract::Path(key): axum::extract::Path<String>,
) -> Response<Body> {
    let worlds = state.worlds.lock().expect("stub worlds lock poisoned");
    match worlds.worlds.iter().find(|world| world.key == key) {
        Some(world) => Html(world_form_html(Some(world))).into_response(),
        None => not_found_answer(MissingRecord::World(None)),
    }
}

async fn save_world(
    State(state): State<Arc<StubState>>,
    Form(form): Form<HashMap<String, String>>,
) -> Response<Body> {
    {
        let mut worlds = state.worlds.lock().expect("stub worlds lock poisoned");
        let key = form.get("key").cloned().unwrap_or_default();
        let name = form.get("name").cloned().unwrap_or_default();
        match worlds.worlds.iter_mut().find(|world| world.key == key) {
            Some(world) => world.name = name,
            None => worlds.worlds.push(WorldCard {
                key,
                name,
                ..Default::default()
            }),
        }
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

async fn delete_world(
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
        .find(|world| world.key == key)
        .and_then(|world| item_named(&world.name));
    if state.world_delete_refused.load(SeqCst) {
        return answer_response(ErrorAnswer::invalid("World still has games").with_item(name));
    }
    if state.row_deletes_succeed.load(SeqCst) {
        state
            .worlds
            .lock()
            .expect("stub worlds lock poisoned")
            .worlds
            .retain(|world| world.key != key);
        state.bump();
        (StatusCode::OK, "").into_response()
    } else {
        answer_response(ErrorAnswer::failed("Stub world delete failure").with_item(name))
    }
}

#[derive(serde::Deserialize)]
struct SaveMessageForm {
    text: String,
}

async fn save_message(
    State(state): State<Arc<StubState>>,
    Form(form): Form<SaveMessageForm>,
) -> Response<Body> {
    state
        .saved_texts
        .lock()
        .expect("stub saved texts lock poisoned")
        .push(form.text);
    if state
        .story_writes_refused_as_busy
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        return refused(RefusalKind::Busy);
    }
    if state
        .save_invalid_422
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        let mut response = invalid_answer(INVALID_ACTION_MESSAGE);
        *response.status_mut() = StatusCode::UNPROCESSABLE_ENTITY;
        return response;
    }
    if state.save_invalid.load(std::sync::atomic::Ordering::SeqCst) {
        return invalid_answer(INVALID_ACTION_MESSAGE);
    }
    if state
        .save_succeeds
        .load(std::sync::atomic::Ordering::SeqCst)
    {
        state.bump();
        (StatusCode::OK, "").into_response()
    } else {
        failed_answer("Stub save failure")
    }
}

async fn delete_message(
    State(state): State<Arc<StubState>>,
    Form(form): Form<LastMessageForm>,
) -> Response<Body> {
    use std::sync::atomic::Ordering::SeqCst;
    let Some(named) = form.named() else {
        return names_no_message();
    };
    if state.story_writes_refused_as_busy.load(SeqCst) {
        return refused(RefusalKind::Busy);
    }
    if let Some(refusal) = refuse_unless_last_message(&state, named) {
        return refusal;
    }
    if !state.delete_succeeds.load(SeqCst) {
        return failed_answer("Stub delete failure");
    }
    state.deleted.store(true, SeqCst);
    state.bump();
    (StatusCode::OK, "").into_response()
}
