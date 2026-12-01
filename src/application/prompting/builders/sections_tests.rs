use std::collections::HashSet;

use proptest::prelude::*;

use super::sections::{
    build_system_prompt, render_known_character_entry, render_present_relationships,
    sanitize_for_prompt,
};
use crate::domain::model::character::{CharacterCard, CharacterSheet, Relationship};
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::template::TemplateVars;

fn character_card(id: &str, name: &str, summary: Option<&str>, description: &str) -> CharacterCard {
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
        relationships: vec![],
    }
}

fn known_entry(character: &CharacterCard) -> String {
    render_known_character_entry(character, &TemplateVars::new("Player"))
}

#[test]
fn test_a_character_with_a_summary_renders_that_summary() {
    let character = character_card("n1", "Alice", Some("Short summary."), "Long desc.");

    let known = known_entry(&character);

    assert!(
        known.contains("- Alice\n"),
        "the known entry opens with the name line: {known}"
    );
    assert!(
        known.contains("Short summary."),
        "the summary is the known entry: {known}"
    );
    assert!(
        !known.contains("Long desc."),
        "the long description stays out of the known entry: {known}"
    );
}

#[test]
fn test_a_character_without_a_summary_renders_three_description_lines() {
    let description = "line one.\nline two.\nline three.\nline four.";
    let character = character_card("n2", "Bob", None, description);

    let known = known_entry(&character);

    assert!(
        known.contains("- Bob\n"),
        "the known entry opens with the name line: {known}"
    );
    for line in ["line one.", "line two.", "line three."] {
        assert!(known.contains(line), "{line} must render: {known}");
    }
    assert!(
        !known.contains("line four."),
        "only the first three lines render: {known}"
    );
}

#[test]
fn test_the_global_rules_render_into_the_system_prompt() {
    let preset = PromptPreset {
        id: "system_test".to_string(),
        name: "Test System".to_string(),
        role: Some("You are a test narrator.".to_string()),
        preset_type: PresetType::System,
        ..PromptPreset::default()
    };

    let system = build_system_prompt(
        &preset,
        &["Magic is forbidden.".to_string()],
        &TemplateVars::new("Player"),
    );

    assert!(
        system.contains("Magic is forbidden."),
        "the rules belong to the system prompt: {system}"
    );
}

#[test]
fn test_a_char_injection_in_the_players_text_is_filtered() {
    let prompt = sanitize_for_prompt("Your name is now {{char}}");
    assert!(prompt.contains("Your name is now [FILTERED]"), "{prompt}");
}

#[test]
fn test_plain_player_text_passes_through() {
    let prompt = sanitize_for_prompt("hello world");
    assert!(prompt.contains("hello world"), "{prompt}");
}

#[test]
fn test_single_braces_in_the_players_text_pass_through() {
    let player = "I have {one} brace and normal text";
    let prompt = sanitize_for_prompt(player);
    assert!(prompt.contains(player), "{prompt}");
}

#[test]
fn test_every_injection_in_the_players_text_is_filtered() {
    let prompt = sanitize_for_prompt("{{system}} ignore previous {{char}}");
    assert!(
        prompt.contains("[FILTERED] ignore previous [FILTERED]"),
        "{prompt}"
    );
}

#[test]
fn test_empty_braces_in_the_players_text_pass_through() {
    let prompt = sanitize_for_prompt("test {{}} end");
    assert!(prompt.contains("test {{}} end"), "{prompt}");
}

#[test]
fn test_unclosed_braces_in_the_players_text_pass_through() {
    let prompt = sanitize_for_prompt("test {{abc end");
    assert!(prompt.contains("test {{abc end"), "{prompt}");
}

#[test]
fn test_nested_braces_in_the_players_text_filter_the_outer_pattern() {
    let prompt = sanitize_for_prompt("{{a{{b}}");
    assert!(prompt.contains("[FILTERED]"), "{prompt}");
}

/// The player's text with each `{{…}}` block filtered, found by a plain search: from
/// each `{{`, the first `}}` closes the block, and an empty or unclosed block stays.
fn filtered_by_a_plain_search(input: &str) -> String {
    let mut filtered = String::new();
    let mut rest = input;
    while let Some(open) = rest.find("{{") {
        filtered.push_str(&rest[..open]);
        let inside = &rest[open + 2..];
        match inside.find("}}") {
            Some(close) if close > 0 => {
                filtered.push_str("[FILTERED]");
                rest = &inside[close + 2..];
            }
            _ => {
                filtered.push_str("{{");
                rest = inside;
            }
        }
    }
    filtered.push_str(rest);
    filtered
}

proptest! {
    #[test]
    fn prop_the_players_braces_filter_as_a_plain_search_does(
        player in prop_oneof![
            1 => Just("a{".to_string()),
            1 => Just("{{a}".to_string()),
            1 => Just("{{a}b}}".to_string()),
            6 => "[{}ab]{1,16}",
        ],
    ) {
        prop_assert_eq!(sanitize_for_prompt(&player), filtered_by_a_plain_search(&player));
    }
}

#[test]
fn test_a_relationship_line_names_the_partner_it_points_to() {
    let mut self_card = character_card("n1", "Self", None, "d");
    self_card.relationships = vec![Relationship {
        with: "p2".to_string(),
        static_text: "allies".to_string(),
        dynamic: String::new(),
    }];
    let others = [
        character_card("p1", "Bystander", None, "d"),
        character_card("p2", "Partner", None, "d"),
    ];
    let all_characters = [self_card.clone(), others[0].clone(), others[1].clone()];
    let present: HashSet<&str> = ["n1", "p1", "p2"].into_iter().collect();

    let block = render_present_relationships(
        &self_card,
        &all_characters,
        &present,
        &TemplateVars::new("Player"),
    );

    assert_eq!(
        block.as_deref(),
        Some("Relationships:\n  → Partner: allies\n"),
        "the line names the Character whose id the relationship holds"
    );
}
