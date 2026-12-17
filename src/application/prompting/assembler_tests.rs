use std::collections::BTreeSet;

use proptest::prelude::*;

use crate::application::narration::narrator::NarrationLoad;
use crate::application::prompting::builders::sections::{
    DRAMATIC_IRONY_CLOSING_LINE, LOADED_LORE_ADDED_HEADER, LOADED_LORE_POST_CUT_HEADER,
};
use crate::application::prompting::token_budget::{
    estimate_tokens, message_tokens, TokenBudget, CHARS_PER_TOKEN, MAX_CONTEXT_TOKENS,
    MESSAGE_OVERHEAD_TOKENS, SAFETY_MARGIN_TOKENS, STAND_IN_INPUT_TOKENS,
};
use crate::application::prompting::{AssembledPrompt, PromptAssembler, PromptContext, RewriteBlock};
use crate::domain::model::character::{CharacterCard, CharacterSheet, Relationship};
use crate::domain::model::history_cut::HistoryCut;
use crate::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook,
};
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::rewrite::{ChatLine, DraftOf};
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::settings::{DEFAULT_MAX_HISTORY_TOKENS, DEFAULT_MAX_TOKENS};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::error::EngineError;
use crate::test_support::fixtures::{default_story_row, prompt_block};
use crate::test_support::prompt_scene::{prompt_preset, TestPromptScene};
use crate::test_support::scripted_model::joined_text_of_parts;

fn character_card(
    id: &str,
    name: &str,
    secrets: &str,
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
            secrets: secrets.to_string(),
            profile_image: None,
            headshot_image: None,
        },
        inventory: vec![],
        relationships,
    }
}

fn look_around(scene: &TestPromptScene) -> PromptContext<'_> {
    scene.prompt_context(&scene.history, "I look around.")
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
    scene: &TestPromptScene,
    context: &PromptContext,
    preset: &PromptPreset,
    budget: TokenBudget,
) -> Result<AssembledPrompt, EngineError> {
    let reserved = PromptAssembler.reserve_cut(context, preset, &scene.world.global_rules, budget);
    PromptAssembler.assemble(
        context,
        preset,
        &scene.world.global_rules,
        budget,
        &reserved,
    )
}

fn assembled(
    scene: &TestPromptScene,
    context: &PromptContext,
    preset: &PromptPreset,
) -> AssembledPrompt {
    assemble_under(scene, context, preset, TokenBudget::fallback())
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
    scene: &TestPromptScene,
    history: &[StoryRow],
    input: &str,
    budget: TokenBudget,
) -> AssembledPrompt {
    assemble_under(
        scene,
        &scene.prompt_context(history, input),
        &prompt_preset(),
        budget,
    )
    .expect("the prompt fits its window")
}

fn assembled_cutting(
    scene: &TestPromptScene,
    history: &[StoryRow],
    input: &str,
) -> AssembledPrompt {
    assembled_under(scene, history, input, history_size(CUTTING_HISTORY_TOKENS))
}

#[test]
fn test_every_prompt_layer_renders() {
    let scene = TestPromptScene::standard();
    let prompt = assembled(&scene, &look_around(&scene), &prompt_preset());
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
        "<CharacterCards>",
        "<CharactersPresent>",
        "<Persona>",
        "<WorldLore>",
        "<LastMessage>",
        "<PlayerInput>",
        "<writing_style>",
        "<output_format>",
        DRAMATIC_IRONY_CLOSING_LINE,
    ] {
        assert!(
            user.contains(layer),
            "the {layer} layer must render: {user}"
        );
    }
    assert!(
        !user.contains("<KnownCharacters>"),
        "the legacy <KnownCharacters> block must not render: {user}"
    );
    assert!(
        user.trim_end().ends_with(DRAMATIC_IRONY_CLOSING_LINE),
        "the dramatic-irony closing line ends the narration prompt: {user}"
    );
    assert!(
        user.contains(&scene.persona.sheet.name),
        "the Persona renders: {user}"
    );
}

#[test]
fn test_a_small_budget_drops_the_oldest_history() {
    let scene = TestPromptScene::standard();
    let history = scene.history_of(200);

    let fitted = assembled_under(
        &scene,
        &history,
        "I look around.",
        window(10_240, DEFAULT_MAX_TOKENS),
    );

    let kept = fitted.user_prompt().matches("Entry ").count();
    assert!(
        0 < kept && kept < history.len(),
        "a 10,240-token window keeps some of 200 entries: {kept} kept"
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(5000);
    let prompt = assembled_under(&scene, &history, "I look around.", window(1_000_000, 500));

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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);

    let sized = assembled_under(
        &scene,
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
    let scene = TestPromptScene::standard();
    let history = scene.multiline_history_of(2000);
    let prompt = assembled_cutting(&scene, &history, "I look around.");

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
    let scene = TestPromptScene::standard();

    let prompt = assembled(
        &scene,
        &scene.prompt_context(&[], "I look around."),
        &prompt_preset(),
    );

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

fn history_ending_with_the_door_input(scene: &TestPromptScene) -> Vec<StoryRow> {
    let mut history = scene.history_of(2);
    history.push(StoryRow {
        text: DOOR_INPUT.to_string(),
        ..default_story_row(MessageType::Input)
    });
    history
}

#[test]
fn test_an_impersonate_direction_keeps_its_block() {
    let scene = TestPromptScene::standard();
    let history = history_ending_with_the_door_input(&scene);

    let direction = assembled(
        &scene,
        &scene
            .prompt_context(&history, "Ask about the gate.")
            .with_impersonate(true),
        &prompt_preset(),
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(1101);

    let first = assembled_cutting(&scene, &history[..1100], "I look around.");
    let second = assembled_cutting(&scene, &history, "I look around.");

    let start = first_kept_entry(&first).expect("the first prompt keeps entries");
    assert!(0 < start, "the first prompt is past the space");
    assert_eq!(first_kept_entry(&second), Some(start));
}

#[test]
fn test_the_player_input_does_not_move_the_history_start() {
    let scene = TestPromptScene::standard();
    let history = scene.history_of(1100);
    let long_input = "I look around the room slowly. ".repeat(100);

    let short = assembled_cutting(&scene, &history, "Go.");
    let long = assembled_cutting(&scene, &history, &long_input);

    assert!(first_kept_entry(&short).is_some_and(|start| 0 < start));
    assert_eq!(first_kept_entry(&short), first_kept_entry(&long));
}

#[test]
fn test_a_cut_history_keeps_the_requested_response_length() {
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);

    let prompt = assembled_under(&scene, &history, "I look around.", window(8192, 500));

    assert!(first_kept_entry(&prompt).is_some_and(|start| 0 < start));
    assert_eq!(prompt.max_tokens, 500);
}

#[test]
fn test_a_history_with_no_kept_message_holds_the_marker() {
    let scene = TestPromptScene::standard();
    let mut history = scene.history_of(1);
    history[0].text = "A very long entry. ".repeat(5000);

    let prompt = assembled_cutting(&scene, &history, "I look around.");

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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);
    let long_input = "I look around the room slowly. ".repeat(600);

    let prompt = assembled_under(&scene, &history, &long_input, window(8192, 500));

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
    let scene = TestPromptScene::standard();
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

    let prompt = assembled_under(&scene, &history, "Go on.", window(8192, 500));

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
        let scene = TestPromptScene::standard();
        let history = scene.history_of(3);
        let budget = TokenBudget {
            max_context_tokens,
            max_history_tokens: u32::MAX,
            max_tokens,
        };
        let context = scene.prompt_context(&history, "");
        let reserved = PromptAssembler.reserve_cut(&context, &prompt_preset(), &scene.world.global_rules, budget);
        let prompt = PromptAssembler
            .assemble(&context, &prompt_preset(), &scene.world.global_rules, budget, &reserved)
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
        let scene = TestPromptScene::standard();
        let history = short_narrations(&vec![message_chars; message_count]);
        let input = "x".repeat(input_chars);
        let entries = innkeeper_scene();
        let budget = TokenBudget {
            max_context_tokens: 8192,
            max_history_tokens: u32::MAX,
            max_tokens: 500,
        };
        let context = scene.prompt_context(&history, &input).with_memory_entries(&entries);
        let reserved = PromptAssembler.reserve_cut(&context, &prompt_preset(), &scene.world.global_rules, budget);
        let prompt = PromptAssembler
            .assemble(&context, &prompt_preset(), &scene.world.global_rules, budget, &reserved)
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
            let context = scene.prompt_context(&one_more_kept, &input).with_memory_entries(&entries);
            let again = PromptAssembler.reserve_cut(&context, &prompt_preset(), &scene.world.global_rules, budget);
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
        let scene = TestPromptScene::standard();
        let history = short_narrations(&lengths);
        let input = "x".repeat(input_chars);
        let entries = innkeeper_scene();
        let budget = TokenBudget {
            max_context_tokens: 8192,
            max_history_tokens: u32::MAX,
            max_tokens: 500,
        };
        let context = scene.prompt_context(&history, &input).with_memory_entries(&entries);
        let reserved = PromptAssembler.reserve_cut(&context, &prompt_preset(), &scene.world.global_rules, budget);
        let prompt = PromptAssembler
            .assemble(&context, &prompt_preset(), &scene.world.global_rules, budget, &reserved)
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
fn test_present_shows_names_only_while_character_cards_holds_all_cards() {
    let mut ada = character_card("a", "Ada", "Keeping a key.", "first", vec![]);
    ada.sheet.example_dialogue = "\"Stay quiet.\"".to_string();
    let bea = character_card(
        "b",
        "Bea",
        "",
        "second",
        vec![Relationship {
            with: "a".to_string(),
            static_text: "Suspicious of Ada.".to_string(),
        }],
    );
    let scene = TestPromptScene::standard().with_characters(vec![bea, ada.clone()], vec![ada]);

    let prompt = assembled(&scene, &look_around(&scene), &prompt_preset());
    let user = prompt.user_prompt();
    let cards = prompt_block(&user, "<CharacterCards>", "</CharacterCards>");
    let present = prompt_block(&user, "<CharactersPresent>", "</CharactersPresent>");

    assert!(
        cards.contains("--- Ada ---") && cards.contains("--- Bea ---"),
        "all World characters appear in <CharacterCards>: {cards}"
    );
    assert!(
        cards.contains("Scenario: At the inn."),
        "the card's scenario field renders under its own label: {cards}"
    );
    assert!(
        cards.contains("Secrets (dramatic irony): Keeping a key."),
        "secrets render under their own label: {cards}"
    );
    assert!(
        cards.contains("- Ada: Suspicious of Ada."),
        "relationships render against any World Character: {cards}"
    );
    assert!(
        cards.contains("Example dialogue (an example of her voice, not an event of the story):\n\"Stay quiet.\""),
        "example dialogue renders under its header: {cards}"
    );
    assert_eq!(
        present, "<CharactersPresent>Ada</CharactersPresent>",
        "<CharactersPresent> names only the present Characters: {present}"
    );
}

#[test]
fn test_a_system_part_that_cannot_fit_the_window_fails() {
    let scene = TestPromptScene::standard();
    let tight = TokenBudget {
        max_context_tokens: 4096,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_tokens: 256,
    };

    let mut long_role = prompt_preset();
    long_role.role = Some("x".repeat(16_000));
    let overflow = assemble_under(&scene, &look_around(&scene), &long_role, tight);

    assert!(
        matches!(overflow, Err(EngineError::ContextOverflow { .. })),
        "a system part over the window less the safety margin and the minimum input budget fails: {overflow:?}"
    );
}

fn user_prompt_with_input(player: &str) -> String {
    let scene = TestPromptScene::standard();
    assembled(
        &scene,
        &scene.prompt_context(&scene.history, player),
        &prompt_preset(),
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
    scene: &TestPromptScene,
    history: &[StoryRow],
    input: &str,
    entries: &MemoryEntries,
    budget: TokenBudget,
) -> AssembledPrompt {
    let context = scene
        .prompt_context(history, input)
        .with_memory_entries(entries);
    assemble_under(scene, &context, &prompt_preset(), budget).expect("the prompt fits its window")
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
fn unreserved_history_space(scene: &TestPromptScene, budget: TokenBudget) -> usize {
    let prompt = assemble_under(
        scene,
        &scene.prompt_context(&[], ""),
        &prompt_preset(),
        budget,
    )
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
    let scene = TestPromptScene::standard();
    let entries = MemoryEntries::new(vec![MemoryEntry {
        others: vec!["a drunk sailor".to_string()],
        ..memory_entry(1, 4, INNKEEPER_PROMISE)
    }]);

    let history = scene.history_of(2000);

    let prompt = assembled_remembering(
        &scene,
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);

    let prompt = assembled_cutting(&scene, &history, "I look around.");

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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);
    let history_size = LARGE_WINDOW_HISTORY_TOKENS as usize;

    let prompt = assembled_remembering(
        &scene,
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);
    let budget = window(2600, 200);
    let room = unreserved_history_space(&scene, budget);
    assert!(
        (800..DEFAULT_MAX_HISTORY_TOKENS as usize).contains(&room),
        "the window is the small kind: its room is {room}"
    );

    let prompt = assembled_remembering(
        &scene,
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

const MIDDLE_WINDOW_HISTORY_TOKENS: u32 = 1_500;

#[test]
fn test_a_middle_window_gives_the_list_half_the_history_size_and_the_history_the_rest() {
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);
    let history_size = MIDDLE_WINDOW_HISTORY_TOKENS as usize;
    let budget = TokenBudget {
        max_context_tokens: 3_000,
        max_history_tokens: MIDDLE_WINDOW_HISTORY_TOKENS,
        max_tokens: 200,
    };
    let room = unreserved_history_space(
        &scene,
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
        &scene,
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);
    let input = "I look around.";

    let short = assembled_remembering(
        &scene,
        &history,
        input,
        &innkeeper_scene(),
        window(8192, 500),
    );
    let long = assembled_remembering(
        &scene,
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);
    let long_input = "I look around the room slowly. ".repeat(600);

    let prompt = assembled_remembering(
        &scene,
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(2000);
    let input_limit = 8192 - SAFETY_MARGIN_TOKENS as usize - 500;

    for repeats in (0..=600).step_by(25) {
        let input = "I look around the room slowly. ".repeat(repeats);
        let prompt = assembled_remembering(
            &scene,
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
    let scene = TestPromptScene::standard();
    let history = scene.history_of(280);
    let budget = window(8192, 500);
    let input = "I look around.";

    let without = assembled_under(&scene, &history, input, budget);
    let with = assembled_remembering(&scene, &history, input, &innkeeper_scene(), budget);
    let longer = scene.history_of(2000);
    let cut_without = assembled_under(&scene, &longer, input, budget);
    let cut_with = assembled_remembering(&scene, &longer, input, &innkeeper_scene(), budget);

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
        let scene = TestPromptScene::standard();
        let story = scene.history_of(message_count);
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
            let context = scene.prompt_context(&history, &input.text).with_memory_entries(&entries);
            PromptAssembler.reserve_cut(&context, &prompt_preset(), &scene.world.global_rules, budget)
        };

        prop_assert_eq!(cut_with(&stand_in), cut_with(&typed));
    }
}

const REWRITE_OPEN: &str =
    "<Rewrite>\nWrite a new text of the last Message of the story. That Message is ";
const REWRITE_TASK: &str = ". Keep what happens in it. Change only what the request asks for, and keep the rest word for word. A request about the whole text, such as a new tone or style, may change every sentence.\n";
const REWRITE_CLOSE: &str = "Follow the last Request. If a Draft comes before it, revise that Draft. Answer with the new text only, with no title and no comment.\n</Rewrite>";

fn assembled_draft_prompt(of: DraftOf, chat: &[ChatLine]) -> String {
    let scene = TestPromptScene::standard();
    let history = history_ending_with_the_door_input(&scene);
    let rewrite = RewriteBlock {
        of,
        current_text: "The door creaks open.",
        chat,
    };
    assembled(
        &scene,
        &scene
            .prompt_context(&history, "")
            .with_guide(Some("go north".to_string()))
            .with_rewrite(rewrite),
        &prompt_preset(),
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
fn test_impersonate_includes_character_cards_and_dramatic_irony_line() {
    let mut ada = character_card("a", "Ada", "Secret plan.", "Innkeeper.", vec![]);
    ada.sheet.example_dialogue = "\"Welcome.\"".to_string();
    let scene = TestPromptScene::standard().with_characters(vec![ada.clone()], vec![ada]);
    let mut preset = prompt_preset();
    preset.role = Some(
        "{{user}} is:\n{{persona_description}}\n\nPersonality:\n{{persona_personality}}\n\nBackground:\n{{persona_background}}"
            .to_string(),
    );

    let prompt = assembled(&scene, &look_around(&scene).with_impersonate(true), &preset);
    let system = prompt.system_prompt();
    let user = prompt.user_prompt();

    assert!(
        system.contains("<global_rules>"),
        "World rules stay in system: {system}"
    );
    assert!(
        system.contains(&scene.persona.sheet.description),
        "Persona stays in system role: {system}"
    );
    assert!(
        user.contains("<CharacterCards>"),
        "impersonate sees loaded Character cards: {user}"
    );
    assert!(
        !user.contains("<Persona>"),
        "Persona omits duplicate block when secrets/example empty: {user}"
    );
    assert!(
        user.contains("Secrets (dramatic irony): Secret plan."),
        "impersonate sees Character dramatic-irony secrets: {user}"
    );
    assert!(user.contains("<WorldLore>"), "World lore stays: {user}");
    assert_eq!(
        prompt_block(&user, "<CharactersPresent>", "</CharactersPresent>"),
        "<CharactersPresent>Ada</CharactersPresent>"
    );
    assert!(
        user.contains(DRAMATIC_IRONY_CLOSING_LINE),
        "dramatic irony line is included on impersonate: {user}"
    );
}

#[test]
fn test_impersonate_surfaces_persona_extras_with_character_cards_and_irony_line() {
    let mut ada = character_card("a", "Ada", "Ada secret.", "Innkeeper.", vec![]);
    ada.sheet.example_dialogue = "\"Welcome.\"".to_string();
    let mut scene = TestPromptScene::standard().with_characters(vec![ada.clone()], vec![ada]);
    scene.persona.sheet.secrets = "Hiding a forged letter for {{user}}.".to_string();
    scene.persona.sheet.example_dialogue = "\"Keep your voice down.\"".to_string();
    let mut preset = prompt_preset();
    preset.role = Some(
        "{{user}} is:\n{{persona_description}}\n\nPersonality:\n{{persona_personality}}\n\nBackground:\n{{persona_background}}"
            .to_string(),
    );

    let prompt = assembled(&scene, &look_around(&scene).with_impersonate(true), &preset);
    let user = prompt.user_prompt();
    let persona_block = prompt_block(&user, "<Persona>", "</Persona>");

    assert!(persona_block.contains("Secrets (dramatic irony): Hiding a forged letter for Hero."));
    assert!(persona_block.contains(
        "Example dialogue (an example of Hero's voice, not an event of the story):\n\"Keep your voice down.\""
    ));
    assert!(user.contains("<CharacterCards>"));
    assert!(user.contains("Secrets (dramatic irony): Ada secret."));
    assert!(user.contains(DRAMATIC_IRONY_CLOSING_LINE));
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

#[test]
fn test_draft_narration_and_draft_input_both_include_cards_and_irony_line() {
    let chat = [ChatLine::Request("Make it tense.")];
    let scene = TestPromptScene::standard();
    let history = history_ending_with_the_door_input(&scene);

    let narration_draft = assembled(
        &scene,
        &scene
            .prompt_context(&history, "")
            .with_rewrite(RewriteBlock {
                of: DraftOf::Narration,
                current_text: "The door creaks open.",
                chat: &chat,
            }),
        &prompt_preset(),
    )
    .user_prompt();
    let irony_pos = narration_draft
        .find(DRAMATIC_IRONY_CLOSING_LINE)
        .expect("Narration draft includes dramatic-irony closing line");
    let rewrite_pos = narration_draft.find("<Rewrite>").expect("<Rewrite> opens");
    assert!(
        irony_pos < rewrite_pos && narration_draft.trim_end().ends_with("</Rewrite>"),
        "Narration draft places closing line before <Rewrite>: {narration_draft}"
    );

    let input_draft = assembled(
        &scene,
        &scene
            .prompt_context(&history, "")
            .with_impersonate(true)
            .with_rewrite(RewriteBlock {
                of: DraftOf::Input,
                current_text: "I step inside.",
                chat: &chat,
            }),
        &prompt_preset(),
    )
    .user_prompt();
    let irony_pos_input = input_draft
        .find(DRAMATIC_IRONY_CLOSING_LINE)
        .expect("Input draft includes dramatic-irony closing line");
    let rewrite_pos_input = input_draft.find("<Rewrite>").expect("<Rewrite> opens");
    assert!(input_draft.contains("<CharacterCards>"), "{input_draft}");
    assert!(irony_pos_input < rewrite_pos_input, "{input_draft}");
    assert!(
        input_draft.trim_end().ends_with("</Rewrite>"),
        "{input_draft}"
    );
}

#[test]
fn test_redmist_narration_and_impersonate_match_card_probe_irony_and_own_card_layouts() {
    use crate::domain::model::character::PersonaCard;
    use crate::domain::model::map::MapDef;
    use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
    use crate::domain::model::world::{WorldCard, WorldManifest};

    let manifest: WorldManifest = serde_json::from_str(include_str!(
        "../../../data/worlds/redmist_estate/world.json"
    ))
    .unwrap();
    let world = WorldCard::from(manifest);
    let map: MapDef =
        serde_json::from_str(include_str!("../../../data/worlds/redmist_estate/map.json")).unwrap();
    let persona: PersonaCard = serde_json::from_str(include_str!(
        "../../../data/personas/redmist_estate/julian.json"
    ))
    .unwrap();
    let characters: Vec<CharacterCard> = [
        include_str!("../../../data/characters/redmist_estate/carla.json"),
        include_str!("../../../data/characters/redmist_estate/gabriella.json"),
        include_str!("../../../data/characters/redmist_estate/jezebel.json"),
        include_str!("../../../data/characters/redmist_estate/lisette.json"),
        include_str!("../../../data/characters/redmist_estate/louise.json"),
    ]
    .into_iter()
    .map(|raw| serde_json::from_str(raw).unwrap())
    .collect();
    let system_preset: PromptPreset = serde_json::from_str(include_str!(
        "../../../data/prompt_presets/system/default.json"
    ))
    .unwrap();
    let impersonate_preset: PromptPreset = serde_json::from_str(include_str!(
        "../../../data/prompt_presets/impersonate/default.json"
    ))
    .unwrap();
    let room = map.get_room_by_id("entrance_hall").unwrap();
    let present = vec![
        characters[0].clone(),
        characters[1].clone(),
        characters[2].clone(),
        characters[3].clone(),
    ];
    let history = vec![StoryRow {
        id: 1,
        message_type: MessageType::Narration,
        text: "The iron gates part.".to_string(),
        ..default_story_row(MessageType::Narration)
    }];
    let budget = TokenBudget {
        max_context_tokens: MAX_CONTEXT_TOKENS,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_tokens: DEFAULT_MAX_TOKENS,
    };
    let make_context = |impersonate: bool| PromptContext {
        world: &world,
        narrative_perspective: NarrativePerspective::Third,
        narrative_tense: NarrativeTense::Past,
        room,
        characters: crate::application::prompting::CharacterContext {
            all_characters: &characters,
            characters_present: &present,
        },
        persona: &persona,
        user_message: "Julian steps inside.",
        history: &history,
        template_vars: crate::domain::model::template::TemplateVars::from_persona(&persona),
        guide: None,
        impersonate,
        memory_entries: MemoryEntries::none(),
        loaded_entries: LoadedEntries::none(),
        held_by_repeating_triggers: LoadedEntries::empty_held(),
        authors_note: "",
        rewrite: None,
    };

    let ctx_narration = make_context(false);
    let reserved_narration =
        PromptAssembler.reserve_cut(&ctx_narration, &system_preset, &world.global_rules, budget);
    let narration = PromptAssembler
        .assemble(
            &ctx_narration,
            &system_preset,
            &world.global_rules,
            budget,
            &reserved_narration,
        )
        .unwrap();
    let first_user = narration.parts[1].text.as_str();
    let last_user = narration.parts.last().unwrap().text.as_str();
    assert!(first_user.starts_with("<CharacterCards>\n--- Carla ---"));
    assert!(first_user.contains("Secrets (dramatic irony): Instead, Gabriella moved out"));
    assert!(first_user.contains("Secrets (dramatic irony): Jezebel had many conversations"));
    assert!(first_user.contains("- Gabriella: Carla considers Gabriella"));
    assert!(
        first_user
            .contains("Example dialogue (an example of her voice, not an event of the story):\n")
    );
    assert!(!first_user.contains("Carla will never speak for Julian"));
    assert!(first_user.find("</CharacterCards>").unwrap() < first_user.find("<Persona>").unwrap());
    assert!(first_user.find("<Persona>").unwrap() < first_user.find("<WorldLore>").unwrap());
    assert!(
        last_user
            .contains("<CharactersPresent>Carla, Gabriella, Jezebel, Lisette</CharactersPresent>")
    );
    assert!(last_user.trim_end().ends_with(DRAMATIC_IRONY_CLOSING_LINE));

    let ctx_impersonate = make_context(true);
    let reserved_imp = PromptAssembler.reserve_cut(
        &ctx_impersonate,
        &impersonate_preset,
        &world.global_rules,
        budget,
    );
    let impersonate = PromptAssembler
        .assemble(
            &ctx_impersonate,
            &impersonate_preset,
            &world.global_rules,
            budget,
            &reserved_imp,
        )
        .unwrap();
    let imp_system = impersonate.system_prompt();
    let imp_first_user = impersonate.parts[1].text.as_str();
    let imp_last_user = impersonate.parts.last().unwrap().text.as_str();
    assert!(imp_system.contains("Julian Redmist is a relatively attractive man"));
    assert!(imp_system.contains("<global_rules>"));
    assert!(imp_first_user.starts_with("<CharacterCards>\n--- Carla ---"));
    assert!(
        imp_first_user.contains(
            "<Persona>\nExample dialogue (an example of Julian's voice, not an event of the story):"
        ),
        "impersonate surfaces non-empty persona example_dialogue in <Persona>: {imp_first_user}"
    );
    assert!(imp_first_user.contains("<WorldLore>"));
    assert!(imp_last_user.contains(DRAMATIC_IRONY_CLOSING_LINE));
    assert!(
        imp_last_user
            .contains("<CharactersPresent>Carla, Gabriella, Jezebel, Lisette</CharactersPresent>")
    );
}

#[test]
fn test_loaded_lore_placement_zero_mid_story_and_prefix_cache_stability() {
    let always_char = character_card("always", "Laurie", "", "Always present.", vec![]);
    let keyed_char = character_card("katryn", "Katryn", "Keyed secret.", "Keyed spy.", vec![]);
    let mut scene = TestPromptScene::standard()
        .with_characters(vec![always_char.clone(), keyed_char], vec![always_char]);
    scene.world.lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![
            LoreEntry {
                key: "premise_lore".to_string(),
                name: "City Charter".to_string(),
                text: "Always active lore.".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            LoreEntry {
                key: "open_lore".to_string(),
                name: "Starting Gate".to_string(),
                text: "Loaded at Scenario zero.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["gate".to_string()],
            },
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Loaded mid-story.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
        ],
    };
    let history_turn3 = vec![
        StoryRow {
            id: 1,
            message_type: MessageType::Narration,
            text: "You enter the city.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(2, "Ask about Katryn.".to_string()),
        StoryRow {
            id: 3,
            message_type: MessageType::Narration,
            text: "The clerk whispers back.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(4, "Walk on.".to_string()),
    ];
    let mut loaded_t3 = LoadedEntries::new();
    loaded_t3.record_if_absent(LoadedEntryKey::Lore("open_lore".to_string()), 0);
    loaded_t3.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);

    let p3 = assembled(
        &scene,
        &scene
            .prompt_context(&history_turn3, "Walk on.")
            .with_loaded_entries(&loaded_t3),
        &prompt_preset(),
    );
    // Layer 1 has Laurie + AlwaysOn City Charter; before also has 0-anchored Starting Gate after <WorldLore>.
    let before = &p3.parts[1].text;
    assert!(before.contains("--- Laurie ---"));
    assert!(!before.contains("--- Katryn ---"));
    assert!(before.contains("--- City Charter ---\nAlways active lore."));
    let world_pos = before.find("</WorldLore>").unwrap();
    let gate_pos = before
        .find(&format!(
            "<LoadedLore>\n{LOADED_LORE_ADDED_HEADER}\n--- Starting Gate ---"
        ))
        .unwrap();
    assert!(world_pos < gate_pos, "{before}");
    // No consecutive User roles anywhere.
    for pair in p3.parts.windows(2) {
        assert!(!(pair[0].role == PromptRole::User && pair[1].role == PromptRole::User));
    }
    // Message 2's Katryn block sits right after message 2 (parts[3]) and before message 3 (parts[4]).
    assert!(p3.parts[3].text.contains("Ask about Katryn."));
    assert!(
        p3.parts[3]
            .text
            .contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---")
    );
    assert!(p3.parts[4].text.contains("The clerk whispers back."));
    assert!(!p3.user_prompt().contains("Obsidian Vault"));

    // Turn 4: assistant message 5 + new input 6 that loads Obsidian Vault (and 3 loads nothing extra).
    let mut history_turn4 = history_turn3;
    history_turn4.push(StoryRow {
        id: 5,
        message_type: MessageType::Narration,
        text: "You reach an iron door.".to_string(),
        ..default_story_row(MessageType::Narration)
    });
    history_turn4.push(StoryRow::typed_input(6, "Inspect the vault.".to_string()));
    let mut loaded_t4 = loaded_t3.clone();
    loaded_t4.record_if_absent(LoadedEntryKey::Lore("vault".to_string()), 6);

    let p4 = assembled(
        &scene,
        &scene
            .prompt_context(&history_turn4, "Inspect the vault.")
            .with_loaded_entries(&loaded_t4),
        &prompt_preset(),
    );
    // Prefix cache: parts[0..=3] up through message 2 + Katryn <LoadedLore> are byte-identical!
    assert_eq!(
        p3.parts[..4],
        p4.parts[..4],
        "prefix before message 3 must be byte-identical"
    );
    assert!(
        p4.parts
            .last()
            .unwrap()
            .text
            .contains("--- Obsidian Vault ---\nLoaded mid-story.")
    );
}

#[test]
fn test_relationship_filtering_keeps_layer_one_stable_and_orders_loaded_partners() {
    let mut laurie = character_card(
        "laurie",
        "Laurie",
        "",
        "Always on.",
        vec![Relationship {
            with: "katryn".to_string(),
            static_text: "LAURIE_TO_KATRYN".to_string(),
        }],
    );
    laurie.relationships.push(Relationship {
        with: "octal".to_string(),
        static_text: "LAURIE_TO_OCTAL".to_string(),
    });
    let octal = character_card("octal", "Octal", "", "Always on ally.", vec![]);
    let katryn = character_card(
        "katryn",
        "Katryn",
        "",
        "Keyed first.",
        vec![
            Relationship {
                with: "bren".to_string(),
                static_text: "KATRYN_TO_BREN_FUTURE".to_string(),
            },
            Relationship {
                with: "octal".to_string(),
                static_text: "KATRYN_TO_OCTAL".to_string(),
            },
        ],
    );
    let bren = character_card(
        "bren",
        "Bren",
        "",
        "Keyed later.",
        vec![Relationship {
            with: "katryn".to_string(),
            static_text: "BREN_TO_KATRYN".to_string(),
        }],
    );
    let mut scene = TestPromptScene::standard()
        .with_characters(vec![laurie.clone(), octal, katryn, bren], vec![laurie]);
    scene.world.lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Katryn".to_string()],
            },
            CharacterMode {
                character_id: "bren".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Bren".to_string()],
            },
        ],
        entries: vec![],
    };
    let history = vec![
        StoryRow {
            id: 1,
            message_type: MessageType::Narration,
            text: "Start.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(2, "Meet Katryn.".to_string()),
        StoryRow {
            id: 3,
            message_type: MessageType::Narration,
            text: "Katryn speaks.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow::typed_input(4, "Meet Bren.".to_string()),
    ];
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("bren".to_string()), 4);

    let prompt = assembled(
        &scene,
        &scene
            .prompt_context(&history, "Meet Bren.")
            .with_loaded_entries(&loaded),
        &prompt_preset(),
    );
    let full = prompt.user_prompt();
    let layer1 = &prompt.parts[1].text;
    assert!(layer1.contains("LAURIE_TO_OCTAL"));
    assert!(!layer1.contains("LAURIE_TO_KATRYN"));
    assert!(full.contains("KATRYN_TO_OCTAL"));
    assert!(!full.contains("KATRYN_TO_BREN_FUTURE"));
    assert!(full.contains("BREN_TO_KATRYN"));
}

fn keyed_lorebook(chars: &[(&str, &str)]) -> Lorebook {
    Lorebook {
        character_modes: chars
            .iter()
            .map(|(id, name)| CharacterMode {
                character_id: (*id).to_string(),
                mode: EntryMode::Keyed,
                keys: vec![(*name).to_string()],
            })
            .collect(),
        entries: vec![],
    }
}

fn cut_history_with_filler(
    opening: &str,
    filler_unit: &str,
    filler_repeats: usize,
    last_id: u64,
    special: &[(u64, &str)],
) -> Vec<StoryRow> {
    let filler = filler_unit.repeat(filler_repeats);
    let mut rows = vec![StoryRow {
        id: 1,
        message_type: MessageType::Narration,
        text: opening.to_string(),
        ..default_story_row(MessageType::Narration)
    }];
    for id in 2..=last_id {
        let msg_type = if id % 2 == 0 {
            MessageType::Input
        } else {
            MessageType::Narration
        };
        let text = match special.iter().find(|(target, _)| *target == id) {
            Some((_, custom)) => format!("{custom} {filler}"),
            None => format!("Turn {id}: {filler}"),
        };
        rows.push(StoryRow {
            id,
            text,
            ..default_story_row(msg_type)
        });
    }
    rows
}

#[test]
fn test_history_cut_post_cut_block_and_reanchor_into_kept_history() {
    let opener_char = character_card("c_open", "Mara", "", "In opening.", vec![]);
    let mem_char = character_card("c_mem", "Orin", "", "In memory entry.", vec![]);
    let rep_char = character_card("c_rep", "Talia", "", "Held by repeat trigger.", vec![]);
    let kept_char = character_card("c_kept", "Dorian", "", "Re-named in kept history.", vec![]);
    let dropped_char = character_card("c_drop", "Bram", "", "Dropped out completely.", vec![]);

    let mut scene = TestPromptScene::standard().with_characters(
        vec![
            opener_char.clone(),
            mem_char,
            rep_char,
            kept_char,
            dropped_char,
        ],
        vec![opener_char],
    );
    scene.world.lorebook = keyed_lorebook(&[
        ("c_open", "Mara"),
        ("c_mem", "Orin"),
        ("c_rep", "Talia"),
        ("c_kept", "Dorian"),
        ("c_drop", "Bram"),
    ]);

    let mut history = cut_history_with_filler(
        "You arrive with Mara at the cold iron gate.",
        "The corridor stretches onward step after step. ",
        5,
        40,
        &[
            (2, "Meet Orin and Bram."),
            (3, "Dorian waited briefly then left."),
            (38, "You run into Dorian by the stairs."),
        ],
    );
    history.push(StoryRow::typed_input(41, "Keep walking.".to_string()));

    let memory = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 4,
        time: "Day 1".to_string(),
        place: "Gate".to_string(),
        took_part: vec!["Mara".to_string(), "Orin".to_string()],
        others: vec![],
        what_happened: "Orin met the protagonist at the gate.".to_string(),
    }]);
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("c_open".to_string()), 0);
    loaded.record_if_absent(LoadedEntryKey::Character("c_mem".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("c_kept".to_string()), 3);
    loaded.record_if_absent(LoadedEntryKey::Character("c_drop".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("c_rep".to_string()), 2);
    let mut held = BTreeSet::new();
    held.insert(LoadedEntryKey::Character("c_rep".to_string()));

    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 800,
        max_tokens: 200,
    };
    let ctx = scene
        .prompt_context(&history, "Keep walking.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded)
        .with_held_by_repeating_triggers(&held);
    let reserved =
        PromptAssembler.reserve_cut(&ctx, &prompt_preset(), &scene.world.global_rules, budget);
    assert!(
        !reserved.cut().blocks().is_empty(),
        "history must be cut for this check"
    );
    let first_kept_id = history[reserved.cut().kept_from()].id;
    assert!(
        first_kept_id > 4 && first_kept_id <= 38,
        "cut expected between 5 and 38, got {first_kept_id}"
    );
    let prompt = PromptAssembler
        .assemble(
            &ctx,
            &prompt_preset(),
            &scene.world.global_rules,
            budget,
            &reserved,
        )
        .expect("cut prompt fits budget");

    let total_tokens: usize = prompt.parts.iter().map(|p| message_tokens(&p.text)).sum();
    assert!(
        total_tokens <= budget.input_limit(),
        "total {total_tokens} <= {}",
        budget.input_limit()
    );

    let before = &prompt.parts[1].text;
    let memory_end = before
        .find("</StoryMemory>")
        .expect("<StoryMemory> present");
    let post_cut_header = format!("<LoadedLore>\n{LOADED_LORE_POST_CUT_HEADER}");
    let post_cut_pos = before
        .find(&post_cut_header)
        .expect("post-cut <LoadedLore> present");
    assert!(memory_end < post_cut_pos, "{before}");
    assert!(
        before[post_cut_pos..].contains("--- Mara ---"),
        "Opening match in post-cut: {before}"
    );
    assert!(
        before[post_cut_pos..].contains("--- Orin ---"),
        "Memory match in post-cut: {before}"
    );
    assert!(
        before[post_cut_pos..].contains("--- Talia ---"),
        "Repeating trigger in post-cut: {before}"
    );
    assert!(
        !before[post_cut_pos..].contains("--- Dorian ---"),
        "Dorian not in post-cut: {before}"
    );

    let user_joined = prompt.user_prompt();
    assert!(
        !user_joined.contains("Dropped out completely."),
        "Bram stays dropped"
    );
    // Dorian re-anchors inside kept history at message 38 (since 38 >= first_kept_id).
    let dorian_part = prompt
        .parts
        .iter()
        .skip(2)
        .find(|p| p.text.contains("--- Dorian ---"))
        .expect("Dorian re-anchors into kept history");
    assert!(dorian_part.text.contains(LOADED_LORE_ADDED_HEADER));
}

#[test]
fn test_cut_drops_oldest_memory_entry_when_its_unlocked_lore_exceeds_input_limit() {
    let katryn = character_card(
        "katryn",
        "Katryn",
        "Huge secret.".repeat(60).as_str(),
        &"Long courier backstory. ".repeat(180),
        vec![],
    );
    let mut scene = TestPromptScene::standard().with_characters(vec![katryn.clone()], vec![]);
    scene.world.lorebook = keyed_lorebook(&[("katryn", "Katryn")]);
    let mut history = cut_history_with_filler(
        "You start at the gate.",
        "The road winds steadily onward without pause. ",
        14,
        30,
        &[],
    );
    history.push(StoryRow::typed_input(31, "Look ahead.".to_string()));

    let memory = MemoryEntries::new(vec![
        MemoryEntry {
            from: 2,
            to: 4,
            time: "Day 1".to_string(),
            place: "Gate".to_string(),
            took_part: vec![],
            others: vec![],
            what_happened: "Spoke briefly with Katryn.".to_string(),
        },
        MemoryEntry {
            from: 5,
            to: 6,
            time: "Day 1".to_string(),
            place: "Road".to_string(),
            took_part: vec![],
            others: vec![],
            what_happened: "Moved on down the road.".to_string(),
        },
    ]);
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);

    // Budget big enough for Opening + cut + small memory, too small if Katryn's huge post-cut card joins.
    let budget = TokenBudget {
        max_context_tokens: 2000,
        max_history_tokens: 900,
        max_tokens: 200,
    };
    let ctx = scene
        .prompt_context(&history, "Look ahead.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded);
    let reserved =
        PromptAssembler.reserve_cut(&ctx, &prompt_preset(), &scene.world.global_rules, budget);
    assert!(!reserved.cut().blocks().is_empty());
    let prompt = PromptAssembler
        .assemble(
            &ctx,
            &prompt_preset(),
            &scene.world.global_rules,
            budget,
            &reserved,
        )
        .expect("cut fits within tight budget");
    let total_tokens: usize = prompt.parts.iter().map(|p| message_tokens(&p.text)).sum();
    assert!(
        total_tokens <= budget.input_limit(),
        "prompt tokens {total_tokens} must stay <= input_limit {}",
        budget.input_limit()
    );
    let before = &prompt.parts[1].text;
    assert!(
        !before.contains("Spoke briefly with Katryn.") && !before.contains("--- Katryn ---"),
        "{before}"
    );
}

#[test]
fn test_guide_and_impersonate_resurface_pre_cut_keyed_entry_at_last_kept_message() {
    let katryn = character_card(
        "katryn",
        "Katryn",
        "Old courier.",
        "Knows the gate.",
        vec![],
    );
    let mut scene = TestPromptScene::standard().with_characters(vec![katryn], vec![]);
    scene.world.lorebook = keyed_lorebook(&[("katryn", "Katryn")]);
    let history = cut_history_with_filler(
        "You start at the gate.",
        "The road winds steadily onward without pause. ",
        6,
        36,
        &[],
    );
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 2);

    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 700,
        max_tokens: 200,
    };

    let quiet_ctx = scene
        .prompt_context(&history, "")
        .with_loaded_entries(&loaded)
        .with_guide(Some("Focus on the fog.".to_string()));
    let quiet_reserved = PromptAssembler.reserve_cut(
        &quiet_ctx,
        &prompt_preset(),
        &scene.world.global_rules,
        budget,
    );
    assert!(!quiet_reserved.cut().blocks().is_empty());
    assert!(history[quiet_reserved.cut().kept_from()].id > 2);
    let quiet = assemble_under(&scene, &quiet_ctx, &prompt_preset(), budget).unwrap();
    assert!(!quiet.user_prompt().contains("--- Katryn ---"));

    let guide_ctx = scene
        .prompt_context(&history, "")
        .with_loaded_entries(&loaded)
        .with_guide(Some("Ask what Katryn left behind.".to_string()));
    let guided = assemble_under(&scene, &guide_ctx, &prompt_preset(), budget).unwrap();
    let guided_last = guided.parts.last().unwrap().text.as_str();
    assert!(
        guided_last.contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---"),
        "{guided_last}"
    );
    assert!(guided_last.contains("<Guide>"), "{guided_last}");

    let imp_ctx = scene
        .prompt_context(&history, "Speak as though answering Katryn.")
        .with_loaded_entries(&loaded)
        .with_impersonate(true);
    let impersonated = assemble_under(&scene, &imp_ctx, &prompt_preset(), budget).unwrap();
    let imp_last = impersonated.parts.last().unwrap().text.as_str();
    assert!(
        imp_last.contains("<LoadedLore>\nAdded to the story here:\n--- Katryn ---"),
        "{imp_last}"
    );
}

#[test]
fn test_cut_accounts_for_post_cut_relationship_delta_in_kept_history() {
    let mara = character_card("mara", "Mara", "", "In opening.", vec![]);
    let orin = character_card("orin", "Orin", "", "Tiny memory card.", vec![]);
    let big_rel = "Quiet ledger tie stretching over winter. ".repeat(55);
    let katryn = character_card(
        "katryn",
        "Katryn",
        "",
        "At end of history.",
        vec![
            Relationship {
                with: "mara".to_string(),
                static_text: big_rel.clone(),
            },
            Relationship {
                with: "orin".to_string(),
                static_text: big_rel,
            },
        ],
    );
    let mut scene = TestPromptScene::standard().with_characters(vec![mara, orin, katryn], vec![]);
    scene.world.lorebook =
        keyed_lorebook(&[("mara", "Mara"), ("orin", "Orin"), ("katryn", "Katryn")]);

    let mut history = cut_history_with_filler(
        "You start with Mara at the iron gate.",
        "The quiet corridor stretches onward step after step. ",
        6,
        34,
        &[],
    );
    history.push(StoryRow::typed_input(35, "Meet Katryn.".to_string()));

    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Character("mara".to_string()), 0);
    loaded.record_if_absent(LoadedEntryKey::Character("orin".to_string()), 2);
    loaded.record_if_absent(LoadedEntryKey::Character("katryn".to_string()), 35);

    let tight_open_budget = TokenBudget {
        max_context_tokens: 1850,
        max_history_tokens: 750,
        max_tokens: 200,
    };
    let open_ctx = scene
        .prompt_context(&history, "Meet Katryn.")
        .with_loaded_entries(&loaded);
    let open_prompt = assemble_under(&scene, &open_ctx, &prompt_preset(), tight_open_budget)
        .expect("Opening post-cut partner relationship in kept stays within budget");
    let open_tokens: usize = open_prompt
        .parts
        .iter()
        .map(|p| message_tokens(&p.text))
        .sum();
    assert!(
        open_tokens <= tight_open_budget.input_limit(),
        "{open_tokens} <= {}",
        tight_open_budget.input_limit()
    );
    assert!(
        open_prompt
            .user_prompt()
            .contains("- Mara: Quiet ledger tie")
    );

    let memory = MemoryEntries::new(vec![MemoryEntry {
        from: 2,
        to: 4,
        time: "Day 1".to_string(),
        place: "Gate".to_string(),
        took_part: vec!["Orin".to_string()],
        others: vec![],
        what_happened: "Orin handed over the wax seal.".to_string(),
    }]);
    let mem_ctx = scene
        .prompt_context(&history, "Meet Katryn.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded);
    let mem_prompt = assemble_under(&scene, &mem_ctx, &prompt_preset(), tight_open_budget)
        .expect("prompt must never overflow when MemoryEntry relationship delta is bounded");
    let mem_tokens: usize = mem_prompt
        .parts
        .iter()
        .map(|p| message_tokens(&p.text))
        .sum();
    assert!(
        mem_tokens <= tight_open_budget.input_limit(),
        "total {mem_tokens} <= {}",
        tight_open_budget.input_limit()
    );
    assert!(
        !mem_prompt
            .user_prompt()
            .contains("- Orin: Quiet ledger tie"),
        "{}",
        mem_prompt.user_prompt()
    );
}

#[test]
fn test_assembled_prompt_tracks_prompted_keyed_entries_across_cuts() {
    let mara = character_card("c_open", "Mara", "", "In opening.", vec![]);
    let orin = character_card("c_mem", "Orin", "", "In memory.", vec![]);
    let dorian = character_card("c_kept", "Dorian", "", "In kept history.", vec![]);
    let bram = character_card("c_drop", "Bram", "", "Cut out.", vec![]);
    let mut scene = TestPromptScene::standard()
        .with_characters(vec![mara.clone(), orin, dorian, bram], vec![mara]);
    scene.world.lorebook = keyed_lorebook(&[
        ("c_open", "Mara"),
        ("c_mem", "Orin"),
        ("c_kept", "Dorian"),
        ("c_drop", "Bram"),
    ]);
    scene.world.lorebook.entries.push(LoreEntry {
        key: "vault".to_string(),
        name: "Obsidian Vault".to_string(),
        text: "Beneath the chapel.".to_string(),
        mode: EntryMode::Keyed,
        keys: vec!["vault".to_string()],
    });
    let mut history = cut_history_with_filler(
        "You arrive with Mara.",
        "The corridor stretches onward step after step. ",
        5,
        40,
        &[
            (2, "Meet Orin and Bram."),
            (38, "You see Dorian by the stairs."),
        ],
    );
    history.push(StoryRow::typed_input(41, "Keep walking.".to_string()));
    let memory = MemoryEntries::new(vec![MemoryEntry {
        from: 1,
        to: 4,
        time: "Day 1".to_string(),
        place: "Gate".to_string(),
        took_part: vec!["Mara".to_string(), "Orin".to_string()],
        others: vec![],
        what_happened: "Orin met you at the gate.".to_string(),
    }]);
    let mut loaded = LoadedEntries::new();
    for (id, msg) in [("c_open", 0), ("c_mem", 2), ("c_drop", 2), ("c_kept", 3)] {
        loaded.record_if_absent(LoadedEntryKey::Character(id.to_string()), msg);
    }
    let budget = TokenBudget {
        max_context_tokens: 1800,
        max_history_tokens: 800,
        max_tokens: 200,
    };
    let ctx = scene
        .prompt_context(&history, "Keep walking.")
        .with_memory_entries(&memory)
        .with_loaded_entries(&loaded);
    let reserved =
        PromptAssembler.reserve_cut(&ctx, &prompt_preset(), &scene.world.global_rules, budget);
    assert!(!reserved.cut().blocks().is_empty());
    let prompt = PromptAssembler
        .assemble(
            &ctx,
            &prompt_preset(),
            &scene.world.global_rules,
            budget,
            &reserved,
        )
        .expect("cut prompt fits budget");
    let expected: BTreeSet<_> = ["c_open", "c_mem", "c_kept"]
        .into_iter()
        .map(|id| LoadedEntryKey::Character(id.to_string()))
        .collect();
    assert_eq!(prompt.prompted_entries, expected);
}
