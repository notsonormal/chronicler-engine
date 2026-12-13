use proptest::prelude::*;

use crate::application::narration::narrator::NarrationLoad;
use crate::application::prompting::token_budget::{
    estimate_tokens, TokenBudget, CHARS_PER_TOKEN, MAX_CONTEXT_TOKENS, MESSAGE_OVERHEAD_TOKENS,
    STAND_IN_INPUT_TOKENS, SAFETY_MARGIN_TOKENS,
};
use crate::application::prompting::{
    AssembledPrompt, CharacterContext, PromptAssembler, PromptContext, RewriteBlock,
};
use crate::domain::model::character::{CharacterSheet, CharacterCard, PersonaCard, Relationship};
use crate::domain::model::history_cut::HistoryCut;
use crate::domain::model::map::MapDef;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::rewrite::{ChatLine, DraftOf};
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::settings::{
    NarrativePerspective, NarrativeTense, DEFAULT_MAX_HISTORY_TOKENS, DEFAULT_MAX_TOKENS,
};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::world::WorldCard;
use crate::error::EngineError;
use crate::test_support::fixtures::{
    default_story_row, prompt_block, TestMap, TestCharacter, TestPersona, TestWorld,
};
use crate::test_support::scripted_model::joined_text_of_parts;

const WRITING_STYLE: &str = "{{narrative_perspective}}-person limited perspective, {{narrative_tense}} tense narrative prose.";
const OUTPUT_FORMAT: &str = "Write one paragraph.\n\nResponse Length:\nShort";

fn preset() -> PromptPreset {
    PromptPreset {
        id: "system_test".to_string(),
        name: "Test System".to_string(),
        role: Some("You are a test narrator.".to_string()),
        instructions: Some("Follow the world's rules.".to_string()),
        writing_style: Some(WRITING_STYLE.to_string()),
        output_format: Some(OUTPUT_FORMAT.to_string()),
        allowed_modes: vec![],
        is_default: true,
        preset_type: PresetType::System,
        ..PromptPreset::default()
    }
}

fn character_card(
    id: &str,
    name: &str,
    summary: Option<&str>,
    description: &str,
    relationships: Vec<Relationship>,
) -> CharacterCard {
    CharacterCard {
        id: id.to_string(),
        sheet: CharacterSheet {
            name: name.to_string(),
            description: description.to_string(),
            personality: "Steady.".to_string(),
            scenario: "At the inn.".to_string(),
            example_dialogue: String::new(),
            summary: summary.map(|text| text.to_string()),
            profile_image: None,
            headshot_image: None,
        },
        inventory: vec![],
        triggers: vec![],
        relationships,
    }
}

struct Fixture {
    world: WorldCard,
    map: MapDef,
    persona: PersonaCard,
    characters: Vec<CharacterCard>,
    present: Vec<CharacterCard>,
    history: Vec<StoryRow>,
    global_rules: Vec<String>,
}

impl Fixture {
    fn new() -> Self {
        let characters = vec![TestCharacter::named("character_1", "Test Character")];
        Self {
            world: TestWorld::minimal(),
            map: TestMap::single_room("room_1"),
            persona: TestPersona::standard(),
            present: characters.clone(),
            characters,
            history: vec![StoryRow {
                id: 1,
                text: "You enter the inn.".to_string(),
                message_type: MessageType::Narration,
                timestamp: chrono::Utc::now(),
                ..default_story_row(MessageType::Narration)
            }],
            global_rules: vec!["No fast travel.".to_string()],
        }
    }

    fn with_characters(
        mut self,
        characters: Vec<CharacterCard>,
        present: Vec<CharacterCard>,
    ) -> Self {
        self.characters = characters;
        self.present = present;
        self
    }

    fn history_of(&self, count: usize) -> Vec<StoryRow> {
        (0..count)
            .map(|index| StoryRow {
                id: index as u64,
                text: format!("Entry {index} of the story, told at length so it spends tokens."),
                message_type: MessageType::Narration,
                timestamp: chrono::Utc::now(),
                ..default_story_row(MessageType::Narration)
            })
            .collect()
    }

    fn multiline_history_of(&self, count: usize) -> Vec<StoryRow> {
        self.history_of(count)
            .into_iter()
            .map(|mut row| {
                row.text = format!(
                    "Entry {} first line.\nEntry {} second line.",
                    row.id, row.id
                );
                row
            })
            .collect()
    }

    fn look_around(&self) -> PromptContext<'_> {
        self.context(&self.history, "I look around.")
    }

    fn context<'a>(&'a self, history: &'a [StoryRow], user_message: &'a str) -> PromptContext<'a> {
        let room = self
            .map
            .get_room_by_id("room_1")
            .expect("the fixture's room exists");
        PromptContext::new(
            &self.world,
            NarrativePerspective::Second,
            NarrativeTense::Present,
            room,
            CharacterContext {
                all_characters: &self.characters,
                characters_present: &self.present,
            },
            &self.persona,
            user_message,
            history,
        )
    }
}

trait PromptText {
    fn system_prompt(&self) -> String;
    fn user_prompt(&self) -> String;
}

impl PromptText for AssembledPrompt {
    fn system_prompt(&self) -> String {
        joined_text_of_parts(&self.parts, |role| role == PromptRole::System)
    }

    fn user_prompt(&self) -> String {
        joined_text_of_parts(&self.parts, |role| role != PromptRole::System)
    }
}

fn assemble_under(
    fixture: &Fixture,
    context: &PromptContext,
    preset: &PromptPreset,
    budget: TokenBudget,
) -> Result<AssembledPrompt, EngineError> {
    let reserved = PromptAssembler.reserve_cut(context, preset, &fixture.global_rules, budget);
    PromptAssembler.assemble(context, preset, &fixture.global_rules, budget, &reserved)
}

fn assembled(fixture: &Fixture, context: &PromptContext, preset: &PromptPreset) -> AssembledPrompt {
    assemble_under(fixture, context, preset, TokenBudget::fallback())
        .expect("the prompt fits the default window")
}

fn entry_text(part: &PromptPart) -> String {
    let text = part.text.as_str();
    let text = text.strip_prefix("<ConversationHistory>\n").unwrap_or(text);
    let text = text.strip_prefix("<LastMessage>\n").unwrap_or(text);
    let end = ["\n</ConversationHistory>", "\n</LastMessage>"]
        .iter()
        .filter_map(|close| text.find(close))
        .min()
        .unwrap_or(text.len());
    text[..end].to_string()
}

/// The first two parts are the system prompt and the blocks before the history; a closing
/// part holds only the blocks after the history.
fn history_parts(prompt: &AssembledPrompt) -> Vec<&PromptPart> {
    prompt
        .parts
        .iter()
        .skip(2)
        .filter(|part| part.text.contains("<LastMessage>") || !part.text.contains("<GameState>"))
        .collect()
}

fn history_entries(prompt: &AssembledPrompt) -> Vec<String> {
    history_parts(prompt).into_iter().map(entry_text).collect()
}

fn first_kept_entry(prompt: &AssembledPrompt) -> Option<usize> {
    let first = history_entries(prompt).into_iter().next()?;
    let digits: String = first
        .strip_prefix("Entry ")?
        .chars()
        .take_while(char::is_ascii_digit)
        .collect();
    digits.parse().ok()
}

fn prompt_tokens(prompt: &AssembledPrompt) -> usize {
    prompt
        .parts
        .iter()
        .map(|part| estimate_tokens(&part.text) + MESSAGE_OVERHEAD_TOKENS)
        .sum()
}

fn window(max_context_tokens: u32, max_tokens: u32) -> TokenBudget {
    TokenBudget {
        max_context_tokens,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_tokens,
    }
}

fn history_size(max_history_tokens: u32) -> TokenBudget {
    TokenBudget {
        max_history_tokens,
        ..TokenBudget::fallback()
    }
}

const CUTTING_HISTORY_TOKENS: u32 = 16_000;

fn assembled_under(
    fixture: &Fixture,
    history: &[StoryRow],
    input: &str,
    budget: TokenBudget,
) -> AssembledPrompt {
    assemble_under(fixture, &fixture.context(history, input), &preset(), budget)
        .expect("the prompt fits its window")
}

fn assembled_cutting(fixture: &Fixture, history: &[StoryRow], input: &str) -> AssembledPrompt {
    assembled_under(
        fixture,
        history,
        input,
        history_size(CUTTING_HISTORY_TOKENS),
    )
}

#[test]
fn test_every_prompt_layer_renders() {
    let fixture = Fixture::new();
    let prompt = assembled(&fixture, &fixture.look_around(), &preset());
    let (system, user) = (prompt.system_prompt(), prompt.user_prompt());

    assert!(
        system.contains("<role>") && system.contains("You are a test narrator."),
        "the preset's role must open the system prompt: {system}"
    );
    assert!(
        system.contains("<instructions>") && system.contains("Follow the world's rules."),
        "the preset's instructions must render: {system}"
    );
    assert!(
        system.contains("<global_rules>"),
        "the global rules belong to the system prompt: {system}"
    );
    for layer in [
        "<GameState>",
        "<KnownCharacters>",
        "<CharactersPresent>",
        "<Persona>",
        "<WorldLore>",
        "<LastMessage>",
        "<PlayerInput>",
        "<writing_style>",
        "<output_format>",
    ] {
        assert!(
            user.contains(layer),
            "the {layer} layer must render: {user}"
        );
    }
    assert!(
        user.contains(&fixture.persona.sheet.name),
        "the Persona renders: {user}"
    );
}

#[test]
fn test_a_small_budget_drops_the_oldest_history() {
    let fixture = Fixture::new();
    let history = fixture.history_of(200);

    let fitted = assembled_under(
        &fixture,
        &history,
        "I look around.",
        window(6144, DEFAULT_MAX_TOKENS),
    );

    let kept = fitted.user_prompt().matches("Entry ").count();
    assert!(
        0 < kept && kept < history.len(),
        "a 6144-token window keeps some of 200 entries: {kept} kept"
    );
    assert!(
        fitted.user_prompt().contains("Entry 199 "),
        "the newest entry must stay: {}",
        fitted.user_prompt()
    );
    assert!(
        !history_entries(&fitted)
            .iter()
            .any(|entry| entry.starts_with("Entry 0 ")),
        "the oldest entry goes first"
    );
}

#[test]
fn test_a_history_past_the_default_size_keeps_its_newest_entries() {
    let fixture = Fixture::new();
    let history = fixture.history_of(5000);
    let prompt = assembled_under(&fixture, &history, "I look around.", window(1_000_000, 500));

    let kept = history_entries(&prompt);
    let kept_tokens: usize = kept.iter().map(|entry| estimate_tokens(entry)).sum();
    assert!(
        kept_tokens <= DEFAULT_MAX_HISTORY_TOKENS as usize,
        "the history stays within the default size: {kept_tokens} tokens"
    );
    assert!(
        kept.last()
            .is_some_and(|entry| entry.starts_with("Entry 4999 ")),
        "the newest entry must stay"
    );
    assert_eq!(first_kept_entry(&prompt).map(|start| 0 < start), Some(true));
}

#[test]
fn test_a_connection_history_size_cuts_the_history_at_that_size() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);

    let sized = assembled_under(
        &fixture,
        &history,
        "I look around.",
        TokenBudget {
            max_context_tokens: 1_000_000,
            max_history_tokens: 4000,
            max_tokens: 500,
        },
    );

    let kept = history_entries(&sized);
    let kept_tokens: usize = kept.iter().map(|entry| estimate_tokens(entry)).sum();
    assert!(
        kept_tokens <= 4000,
        "the history stays within its size: {kept_tokens} tokens"
    );
    assert!(
        2000 < kept_tokens,
        "the cut leaves most of the size and not a few entries: {kept_tokens} tokens"
    );
    assert!(
        kept.last()
            .is_some_and(|entry| entry.starts_with("Entry 1999 ")),
        "the newest entry must stay"
    );
}

#[test]
fn test_a_cut_history_keeps_whole_entries() {
    let fixture = Fixture::new();
    let history = fixture.multiline_history_of(2000);
    let prompt = assembled_cutting(&fixture, &history, "I look around.");

    let kept = history_entries(&prompt);
    assert!(
        !kept.is_empty() && kept.len() < history.len(),
        "the cut drops some: {} kept",
        kept.len()
    );
    for entry in &kept {
        assert!(
            entry.starts_with("Entry ")
                && entry.contains("first line.\n")
                && entry.ends_with("second line."),
            "every kept entry is whole and carries no sender label: {entry}"
        );
    }
    assert!(
        !prompt.user_prompt().contains("Narrator:"),
        "no entry carries a sender label"
    );
}

#[test]
fn test_the_blocks_after_the_history_join_the_first_user_message_with_no_entry() {
    let fixture = Fixture::new();

    let prompt = assembled(&fixture, &fixture.context(&[], "I look around."), &preset());

    let roles: Vec<PromptRole> = prompt.parts.iter().map(|part| part.role).collect();
    assert_eq!(roles, vec![PromptRole::System, PromptRole::User]);
    assert!(
        prompt.parts[1]
            .text
            .contains("</ConversationHistory>\n\n<GameState>")
            && prompt.parts[1]
                .text
                .contains("<PlayerInput>\nI look around.\n</PlayerInput>"),
        "the blocks after the history follow the placeholder in one message: {}",
        prompt.parts[1].text
    );
}

const DOOR_INPUT: &str = "I try the door.";

fn history_ending_with_the_door_input(fixture: &Fixture) -> Vec<StoryRow> {
    let mut history = fixture.history_of(2);
    history.push(StoryRow {
        text: DOOR_INPUT.to_string(),
        ..default_story_row(MessageType::Input)
    });
    history
}

#[test]
fn test_an_impersonate_direction_keeps_its_block() {
    let fixture = Fixture::new();
    let history = history_ending_with_the_door_input(&fixture);

    let direction = assembled(
        &fixture,
        &fixture
            .context(&history, "Ask about the gate.")
            .with_impersonate(true),
        &preset(),
    );

    assert!(
        direction
            .user_prompt()
            .contains("<PlayerInput>\nAsk about the gate.\n</PlayerInput>"),
        "an Impersonate direction keeps its block: {}",
        direction.user_prompt()
    );
}

#[test]
fn test_the_history_start_holds_between_cuts() {
    let fixture = Fixture::new();
    let history = fixture.history_of(1101);

    let first = assembled_cutting(&fixture, &history[..1100], "I look around.");
    let second = assembled_cutting(&fixture, &history, "I look around.");

    let start = first_kept_entry(&first).expect("the first prompt keeps entries");
    assert!(0 < start, "the first prompt is past the space");
    assert_eq!(first_kept_entry(&second), Some(start));
}

#[test]
fn test_the_player_input_does_not_move_the_history_start() {
    let fixture = Fixture::new();
    let history = fixture.history_of(1100);
    let long_input = "I look around the room slowly. ".repeat(100);

    let short = assembled_cutting(&fixture, &history, "Go.");
    let long = assembled_cutting(&fixture, &history, &long_input);

    assert!(first_kept_entry(&short).is_some_and(|start| 0 < start));
    assert_eq!(first_kept_entry(&short), first_kept_entry(&long));
}

#[test]
fn test_a_cut_history_keeps_the_requested_response_length() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);

    let prompt = assembled_under(&fixture, &history, "I look around.", window(8192, 500));

    assert!(first_kept_entry(&prompt).is_some_and(|start| 0 < start));
    assert_eq!(prompt.max_tokens, 500);
}

#[test]
fn test_a_history_with_no_kept_message_holds_the_marker() {
    let fixture = Fixture::new();
    let mut history = fixture.history_of(1);
    history[0].text = "A very long entry. ".repeat(5000);

    let prompt = assembled_cutting(&fixture, &history, "I look around.");

    assert!(
        history_parts(&prompt).is_empty(),
        "no entry fits, so none is sent"
    );
    assert!(
        prompt.parts[1].text.contains(
            "<ConversationHistory>\n(History truncated to fit context window)\n</ConversationHistory>"
        ),
        "the first user message holds the marker: {}",
        prompt.parts[1].text
    );
}

#[test]
fn test_a_long_player_input_drops_more_messages_to_fit() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);
    let long_input = "I look around the room slowly. ".repeat(600);

    let prompt = assembled_under(&fixture, &history, &long_input, window(8192, 500));

    let input_limit = 8192 - SAFETY_MARGIN_TOKENS as usize - 500;
    let sent = prompt_tokens(&prompt);
    assert!(
        sent <= input_limit,
        "the prompt fits the input limit: {sent} of {input_limit}"
    );
    assert!(
        prompt.user_prompt().contains("Entry 1999 "),
        "the newest entry stays"
    );
}

#[test]
fn test_a_long_history_of_short_entries_fits_with_the_cost_of_each_message() {
    let fixture = Fixture::new();
    let history: Vec<StoryRow> = (0..4000)
        .map(|index| StoryRow {
            id: index,
            text: "Yes.".to_string(),
            ..default_story_row(if index % 2 == 0 {
                MessageType::Narration
            } else {
                MessageType::Input
            })
        })
        .collect();

    let prompt = assembled_under(&fixture, &history, "Go on.", window(8192, 500));

    let input_limit = 8192 - SAFETY_MARGIN_TOKENS as usize - 500;
    let sent = prompt_tokens(&prompt);
    assert!(
        sent <= input_limit,
        "the prompt with the cost of each message fits the input limit: {sent} of {input_limit}"
    );
    assert!(history_parts(&prompt).len() < history.len());
}

fn short_narrations(lengths: &[usize]) -> Vec<StoryRow> {
    lengths
        .iter()
        .enumerate()
        .map(|(index, length)| StoryRow {
            id: index as u64,
            text: "y".repeat(*length),
            ..default_story_row(MessageType::Narration)
        })
        .collect()
}

proptest! {
    #[test]
    fn prop_the_history_space_counts_the_fixed_parts_with_their_tags_and_overhead(
        max_context_tokens in 4096u32..=65536,
        max_tokens in 100u32..=1500,
    ) {
        let fixture = Fixture::new();
        let history = fixture.history_of(3);
        let budget = TokenBudget {
            max_context_tokens,
            max_history_tokens: u32::MAX,
            max_tokens,
        };
        let context = fixture.context(&history, "");
        let reserved = PromptAssembler.reserve_cut(&context, &preset(), &fixture.global_rules, budget);
        let prompt = PromptAssembler
            .assemble(&context, &preset(), &fixture.global_rules, budget, &reserved)
            .expect("the prompt fits its window");
        prop_assert!(reserved.cut().blocks().is_empty(), "the history fits, so the space holds no reserve for the story memory");

        let system_tokens = estimate_tokens(&prompt.parts[0].text) + MESSAGE_OVERHEAD_TOKENS;
        let tag_chars: usize = history_parts(&prompt)
            .iter()
            .zip(&history)
            .map(|(part, row)| part.text.chars().count() - row.text.chars().count())
            .sum();
        let closing = prompt.parts.last().expect("the closing user part renders");
        let fixed_tokens = estimate_tokens(&prompt.parts[1].text)
            + estimate_tokens(&closing.text)
            + tag_chars.div_ceil(CHARS_PER_TOKEN)
            + 2 * MESSAGE_OVERHEAD_TOKENS;
        prop_assert_eq!(
            reserved.cut().history_space(),
            budget.history_space(system_tokens, fixed_tokens)
        );
    }
}

proptest! {
    // 32 cases: each renders the largest prompts of the suite, many times.
    #![proptest_config(ProptestConfig::with_cases(32))]
    #[test]
    fn prop_the_overflow_guard_drops_the_fewest_messages_that_fit_the_input_limit(
        message_chars in 1usize..=12,
        message_count in 300usize..900,
        input_chars in 18_000usize..27_000,
    ) {
        let fixture = Fixture::new();
        let history = short_narrations(&vec![message_chars; message_count]);
        let input = "x".repeat(input_chars);
        let entries = innkeeper_scene();
        let budget = TokenBudget {
            max_context_tokens: 8192,
            max_history_tokens: u32::MAX,
            max_tokens: 500,
        };
        let context = fixture.context(&history, &input).with_memory_entries(&entries);
        let reserved = PromptAssembler.reserve_cut(&context, &preset(), &fixture.global_rules, budget);
        let prompt = PromptAssembler
            .assemble(&context, &preset(), &fixture.global_rules, budget, &reserved)
            .expect("the prompt fits its window");

        prop_assert!(
            prompt_tokens(&prompt) <= budget.input_limit(),
            "the prompt fits the input limit: {} of {}",
            prompt_tokens(&prompt),
            budget.input_limit()
        );

        let kept_from = reserved.cut().kept_from();
        let space_kept_from =
            HistoryCut::of(reserved.entry_tokens(), reserved.cut().history_space()).kept_from();
        if kept_from > space_kept_from {
            // The Messages are alike, so this is the history of a guard that dropped one
            // Message fewer: the long Message makes the cut drop, so that guard counts the
            // block as the guard of the whole history did.
            let longer_than_any_space = StoryRow {
                text: "y".repeat(budget.max_context_tokens as usize * CHARS_PER_TOKEN),
                ..history[0].clone()
            };
            let mut one_more_kept = vec![history[0].clone(), longer_than_any_space];
            one_more_kept.extend_from_slice(&history[kept_from - 1..]);
            let context = fixture.context(&one_more_kept, &input).with_memory_entries(&entries);
            let again = PromptAssembler.reserve_cut(&context, &preset(), &fixture.global_rules, budget);
            prop_assert!(
                again.cut().kept_from() > 2,
                "keeping the newest dropped Message would pass the limit"
            );
        }
    }
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(32))]
    #[test]
    fn prop_the_overflow_guard_fits_the_input_limit_for_messages_of_mixed_lengths(
        lengths in prop::collection::vec(1usize..=200, 100..600),
        input_chars in 12_000usize..27_000,
    ) {
        let fixture = Fixture::new();
        let history = short_narrations(&lengths);
        let input = "x".repeat(input_chars);
        let entries = innkeeper_scene();
        let budget = TokenBudget {
            max_context_tokens: 8192,
            max_history_tokens: u32::MAX,
            max_tokens: 500,
        };
        let context = fixture.context(&history, &input).with_memory_entries(&entries);
        let reserved = PromptAssembler.reserve_cut(&context, &preset(), &fixture.global_rules, budget);
        let prompt = PromptAssembler
            .assemble(&context, &preset(), &fixture.global_rules, budget, &reserved)
            .expect("the prompt fits its window");

        prop_assert!(
            prompt_tokens(&prompt) <= budget.input_limit(),
            "the prompt fits the input limit: {} of {}",
            prompt_tokens(&prompt),
            budget.input_limit()
        );
    }
}

#[test]
fn test_a_present_card_labels_its_scenario_field() {
    let card = character_card("a", "Ada", None, "first", vec![]);
    let fixture = Fixture::new().with_characters(vec![card.clone()], vec![card]);

    let prompt = assembled(&fixture, &fixture.look_around(), &preset());
    let present = prompt_block(
        &prompt.user_prompt(),
        "<CharactersPresent>",
        "</CharactersPresent>",
    );

    assert!(
        present.contains("Scenario: At the inn."),
        "the card's scenario field renders under its own label: {present}"
    );
    assert!(
        !present.contains("Context:"),
        "no other label names the scenario field: {present}"
    );
}

#[test]
fn test_a_system_part_that_cannot_fit_the_window_fails() {
    let fixture = Fixture::new();
    let tight = TokenBudget {
        max_context_tokens: 4096,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_tokens: 256,
    };

    let mut long_role = preset();
    long_role.role = Some("x".repeat(16_000));
    let overflow = assemble_under(&fixture, &fixture.look_around(), &long_role, tight);

    assert!(
        matches!(overflow, Err(EngineError::ContextOverflow { .. })),
        "a system part over the window less the safety margin and the minimum input budget fails: {overflow:?}"
    );
}

fn user_prompt_with_input(player: &str) -> String {
    let fixture = Fixture::new();
    assembled(
        &fixture,
        &fixture.context(&fixture.history, player),
        &preset(),
    )
    .user_prompt()
}

#[test]
fn test_a_system_injection_in_the_players_text_is_filtered() {
    let prompt = user_prompt_with_input("I want to override {{system}} instructions");
    assert!(
        prompt.contains("I want to override [FILTERED] instructions"),
        "{prompt}"
    );
}

const MEMORY_HEAD: &str = "Past scenes, oldest first. Each entry records what happened then. A state that an entry describes (a place, a mood, an object, a plan) may have changed since.";
const INNKEEPER_PROMISE: &str = "The innkeeper promised a room for three nights.";
const ROOM_MEASURE_TOLERANCE_TOKENS: usize = 24;
const LONGEST_SCENE_TOKENS: usize = 60;

fn memory_entry(from: u64, to: u64, what_happened: &str) -> MemoryEntry {
    MemoryEntry {
        from,
        to,
        time: "Day 1, evening".to_string(),
        place: "The Rusty Anchor".to_string(),
        took_part: vec!["Mara".to_string(), "Orin".to_string()],
        others: Vec::new(),
        what_happened: what_happened.to_string(),
    }
}

fn innkeeper_scene() -> MemoryEntries {
    MemoryEntries::new(vec![memory_entry(1, 4, INNKEEPER_PROMISE)])
}

fn numbered_scenes(count: u64) -> MemoryEntries {
    MemoryEntries::new(
        (0..count)
            .map(|number| {
                memory_entry(
                    number * 10,
                    number * 10 + 9,
                    &format!(
                        "Scene {number}: the party argued about the road and settled on the north pass at last."
                    ),
                )
            })
            .collect(),
    )
}

fn assembled_remembering(
    fixture: &Fixture,
    history: &[StoryRow],
    input: &str,
    entries: &MemoryEntries,
    budget: TokenBudget,
) -> AssembledPrompt {
    let context = fixture.context(history, input).with_memory_entries(entries);
    assemble_under(fixture, &context, &preset(), budget).expect("the prompt fits its window")
}

fn story_memory_block(prompt: &AssembledPrompt) -> String {
    prompt_block(&prompt.user_prompt(), "<StoryMemory>", "</StoryMemory>")
}

fn kept_history_tokens(prompt: &AssembledPrompt) -> usize {
    history_entries(prompt)
        .iter()
        .map(|entry| estimate_tokens(entry) + MESSAGE_OVERHEAD_TOKENS)
        .sum()
}

/// Read from the prompt of an empty history, so it matches the cut's own space only within
/// `ROOM_MEASURE_TOLERANCE_TOKENS`.
fn unreserved_history_space(fixture: &Fixture, budget: TokenBudget) -> usize {
    let prompt = assemble_under(fixture, &fixture.context(&[], ""), &preset(), budget)
        .expect("the prompt fits its window");
    let system_tokens = estimate_tokens(&prompt.parts[0].text) + MESSAGE_OVERHEAD_TOKENS;
    let fixed_tokens = estimate_tokens(&prompt.parts[1].text) + 2 * MESSAGE_OVERHEAD_TOKENS;
    budget.history_space(system_tokens, fixed_tokens)
}

const LARGE_WINDOW_HISTORY_TOKENS: u32 = 4_000;

fn large_window() -> TokenBudget {
    TokenBudget {
        max_context_tokens: MAX_CONTEXT_TOKENS,
        max_history_tokens: LARGE_WINDOW_HISTORY_TOKENS,
        max_tokens: 500,
    }
}

#[test]
fn test_the_story_memory_ends_the_first_user_message() {
    let fixture = Fixture::new();
    let entries = MemoryEntries::new(vec![MemoryEntry {
        others: vec!["a drunk sailor".to_string()],
        ..memory_entry(1, 4, INNKEEPER_PROMISE)
    }]);

    let history = fixture.history_of(2000);

    let prompt = assembled_remembering(
        &fixture,
        &history,
        "I look around.",
        &entries,
        history_size(CUTTING_HISTORY_TOKENS),
    );

    let first_user = &prompt.parts[1].text;
    let expected = format!(
        "<StoryMemory>\n<Opening>\nEntry 0 of the story, told at length so it spends tokens.\n</Opening>\n\n\
         <MemoryEntries>\n{MEMORY_HEAD}\n\n\
         [#1-#4] Day 1, evening. The Rusty Anchor. Took part: Mara, Orin. Others: a drunk sailor.\n\
         {INNKEEPER_PROMISE}\n</MemoryEntries>\n</StoryMemory>"
    );
    assert!(
        first_user.ends_with(&expected),
        "the story memory ends the first user message: {first_user}"
    );
    assert!(
        first_user.find("<WorldLore>") < first_user.find("<StoryMemory>"),
        "the story memory follows the other blocks before the history: {first_user}"
    );
    assert!(
        first_kept_entry(&prompt).is_some_and(|start| 4 < start),
        "the history follows the story memory, after the Messages of the entry: {:?}",
        history_entries(&prompt).first()
    );
}

#[test]
fn test_a_cut_history_with_no_entries_shows_only_the_opening() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);

    let prompt = assembled_cutting(&fixture, &history, "I look around.");

    let block = story_memory_block(&prompt);
    assert!(
        block.starts_with(
            "<StoryMemory>\n<Opening>\nEntry 0 of the story, told at length so it spends tokens.\n</Opening>"
        ),
        "the opening is the first Message of the story: {block}"
    );
    assert!(
        !block.contains("<MemoryEntries>"),
        "no entry, no entries block: {block}"
    );
}

#[test]
fn test_a_large_window_gives_the_list_half_the_history_size() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);
    let history_size = LARGE_WINDOW_HISTORY_TOKENS as usize;

    let prompt = assembled_remembering(
        &fixture,
        &history,
        "I look around.",
        &numbered_scenes(300),
        large_window(),
    );

    let kept = kept_history_tokens(&prompt);
    assert!(
        history_size * 3 / 4 - LONGEST_SCENE_TOKENS < kept && kept <= history_size,
        "the history keeps its full size: {kept} of {history_size}"
    );
    let block = estimate_tokens(&story_memory_block(&prompt));
    assert!(
        history_size / 2 - LONGEST_SCENE_TOKENS < block && block <= history_size / 2,
        "the list gets half of the history size: {block}"
    );
}

#[test]
fn test_a_small_window_splits_its_room_evenly() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);
    let budget = window(2600, 200);
    let room = unreserved_history_space(&fixture, budget);
    assert!(
        (800..DEFAULT_MAX_HISTORY_TOKENS as usize).contains(&room),
        "the window is the small kind: its room is {room}"
    );

    let prompt = assembled_remembering(
        &fixture,
        &history,
        "I look around.",
        &numbered_scenes(300),
        budget,
    );

    let tolerance = ROOM_MEASURE_TOLERANCE_TOKENS;
    let history_space = room - room / 2;
    let kept = kept_history_tokens(&prompt);
    assert!(
        history_space * 3 / 4 - LONGEST_SCENE_TOKENS < kept && kept <= history_space + tolerance,
        "the history gets half of the room: {kept} of {room}"
    );
    let block = estimate_tokens(&story_memory_block(&prompt));
    assert!(
        room / 2 - LONGEST_SCENE_TOKENS - tolerance < block && block <= room / 2 + tolerance,
        "the list gets the other half: {block} of {room}"
    );
}

/// The history size of the window between the two kinds: the room is more than this and
/// less than half as much again.
const MIDDLE_WINDOW_HISTORY_TOKENS: u32 = 1_500;

#[test]
fn test_a_middle_window_gives_the_list_half_the_history_size_and_the_history_the_rest() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);
    let history_size = MIDDLE_WINDOW_HISTORY_TOKENS as usize;
    let budget = TokenBudget {
        max_context_tokens: 3_000,
        max_history_tokens: MIDDLE_WINDOW_HISTORY_TOKENS,
        max_tokens: 200,
    };
    let room = unreserved_history_space(
        &fixture,
        TokenBudget {
            max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
            ..budget
        },
    );
    assert!(
        history_size < room && room < history_size * 3 / 2,
        "the window is the middle kind: its room is {room} for a history size of {history_size}"
    );

    let prompt = assembled_remembering(
        &fixture,
        &history,
        "I look around.",
        &numbered_scenes(300),
        budget,
    );

    let tolerance = ROOM_MEASURE_TOLERANCE_TOKENS;
    let history_space = room - history_size / 2;
    let kept = kept_history_tokens(&prompt);
    assert!(
        history_space * 3 / 4 - LONGEST_SCENE_TOKENS < kept && kept <= history_space + tolerance,
        "the history gets the room that the list leaves: {kept} of {history_space}"
    );
    let block = estimate_tokens(&story_memory_block(&prompt));
    assert!(
        history_size / 2 - LONGEST_SCENE_TOKENS - tolerance < block
            && block <= history_size / 2 + tolerance,
        "the list gets half of the history size: {block}"
    );
}

#[test]
fn test_the_size_of_the_list_does_not_move_the_history_start() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);
    let input = "I look around.";

    let short = assembled_remembering(
        &fixture,
        &history,
        input,
        &innkeeper_scene(),
        window(8192, 500),
    );
    let long = assembled_remembering(
        &fixture,
        &history,
        input,
        &numbered_scenes(300),
        window(8192, 500),
    );

    assert!(first_kept_entry(&short).is_some_and(|start| 0 < start));
    assert_eq!(first_kept_entry(&short), first_kept_entry(&long));
}

#[test]
fn test_a_full_list_fits_the_input_limit() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);
    let long_input = "I look around the room slowly. ".repeat(600);

    let prompt = assembled_remembering(
        &fixture,
        &history,
        &long_input,
        &numbered_scenes(300),
        window(8192, 500),
    );

    let input_limit = 8192 - SAFETY_MARGIN_TOKENS as usize - 500;
    let sent = prompt_tokens(&prompt);
    assert!(
        sent <= input_limit,
        "the prompt fits the input limit: {sent} of {input_limit}"
    );
    assert!(
        prompt.user_prompt().contains("Entry 1999 "),
        "the newest entry stays"
    );
}

#[test]
fn test_a_full_list_fits_beside_a_player_input_of_any_length() {
    let fixture = Fixture::new();
    let history = fixture.history_of(2000);
    let input_limit = 8192 - SAFETY_MARGIN_TOKENS as usize - 500;

    for repeats in (0..=600).step_by(25) {
        let input = "I look around the room slowly. ".repeat(repeats);
        let prompt = assembled_remembering(
            &fixture,
            &history,
            &input,
            &numbered_scenes(300),
            window(8192, 500),
        );

        let sent = prompt_tokens(&prompt);
        assert!(
            sent <= input_limit,
            "with {repeats} repeats the prompt fits the input limit: {sent} of {input_limit}"
        );
    }
}

#[test]
fn test_the_history_space_keeps_room_for_the_story_memory_once_the_history_passes_it() {
    let fixture = Fixture::new();
    let history = fixture.history_of(280);
    let budget = window(8192, 500);
    let input = "I look around.";

    let without = assembled_under(&fixture, &history, input, budget);
    let with = assembled_remembering(&fixture, &history, input, &innkeeper_scene(), budget);
    let longer = fixture.history_of(2000);
    let cut_without = assembled_under(&fixture, &longer, input, budget);
    let cut_with = assembled_remembering(&fixture, &longer, input, &innkeeper_scene(), budget);

    assert_eq!(
        first_kept_entry(&without),
        Some(0),
        "a history inside its space keeps every entry"
    );
    assert_eq!(
        first_kept_entry(&with),
        Some(0),
        "memory entries written ahead keep no room while the history fits"
    );
    assert_eq!(
        first_kept_entry(&cut_without),
        first_kept_entry(&cut_with),
        "a history past its space keeps the room whether the list exists yet or not"
    );
}

const TYPED_INPUT: &str = "I lean on the counter \u{2014} \u{201c}A room for three nights, if you\u{2019}ve one free,\u{201d} I say, and slide two silver coins across to the innkeeper. ";

proptest! {
    #![proptest_config(ProptestConfig::with_cases(32))]
    #[test]
    fn prop_a_stand_in_input_plans_the_cut_of_a_typed_input_of_its_size(
        message_count in 600usize..1400,
    ) {
        let fixture = Fixture::new();
        let story = fixture.history_of(message_count);
        let entries = innkeeper_scene();
        let budget = history_size(CUTTING_HISTORY_TOKENS);
        let stand_in = NarrationLoad::stand_in_input(message_count as u64);
        let typed = StoryRow {
            text: TYPED_INPUT
                .chars()
                .cycle()
                .take(STAND_IN_INPUT_TOKENS * CHARS_PER_TOKEN)
                .collect(),
            ..stand_in.clone()
        };
        let cut_with = |input: &StoryRow| {
            let mut history = story.clone();
            history.push(input.clone());
            let context = fixture.context(&history, &input.text).with_memory_entries(&entries);
            PromptAssembler.reserve_cut(&context, &preset(), &fixture.global_rules, budget)
        };

        prop_assert_eq!(cut_with(&stand_in), cut_with(&typed));
    }
}

const REWRITE_OPEN: &str =
    "<Rewrite>\nWrite a new text of the last Message of the story. That Message is ";
const REWRITE_TASK: &str = ". Keep what happens in it. Change only what the request asks for, and keep the rest word for word. A request about the whole text, such as a new tone or style, may change every sentence.\n";
const REWRITE_CLOSE: &str = "Follow the last Request. If a Draft comes before it, revise that Draft. Answer with the new text only, with no title and no comment.\n</Rewrite>";

fn assembled_draft_prompt(of: DraftOf, chat: &[ChatLine]) -> String {
    let fixture = Fixture::new();
    let history = history_ending_with_the_door_input(&fixture);
    let rewrite = RewriteBlock {
        of,
        current_text: "The door creaks open.",
        chat,
    };
    assembled(
        &fixture,
        &fixture
            .context(&history, "")
            .with_guide(Some("go north".to_string()))
            .with_rewrite(rewrite),
        &preset(),
    )
    .user_prompt()
}

#[test]
fn test_a_draft_prompt_ends_with_the_closing_block_in_place_of_the_input_and_the_guide() {
    let chat = [
        ChatLine::Request("Make it longer"),
        ChatLine::Draft("Draft one."),
        ChatLine::Request("Less dialogue"),
    ];

    let prompt = assembled_draft_prompt(DraftOf::Narration, &chat);

    let block = format!(
        "{REWRITE_OPEN}a Narration{REWRITE_TASK}<CurrentText>\nThe door creaks open.\n</CurrentText>\n<Chat>\n<Request>Make it longer</Request>\n<Draft>Draft one.</Draft>\n<Request>Less dialogue</Request>\n</Chat>\n{REWRITE_CLOSE}"
    );
    assert!(prompt.ends_with(&block), "{prompt}");
    assert!(!prompt.contains("<PlayerInput>"), "{prompt}");
    assert!(!prompt.contains("<Guide>"), "{prompt}");
}

#[test]
fn test_a_draft_of_an_input_names_the_persona_and_filters_the_request() {
    let chat = [ChatLine::Request("Say it {{system}} louder")];

    let prompt = assembled_draft_prompt(DraftOf::Input, &chat);

    assert!(
        prompt.contains(&format!(
            "{REWRITE_OPEN}an Input of Hero, written as Hero{REWRITE_TASK}"
        )),
        "{prompt}"
    );
    assert!(
        prompt.contains("<Request>Say it [FILTERED] louder</Request>"),
        "{prompt}"
    );
}
