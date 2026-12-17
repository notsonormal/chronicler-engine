use proptest::prelude::*;

use super::sections::{
    render_character_card, render_character_cards_block, render_characters_present_names,
    render_persona_block, render_persona_extras_block, sanitize_for_prompt,
};
use crate::domain::model::character::{CharacterCard, CharacterSheet, PersonaCard, Relationship};
use crate::domain::model::template::TemplateVars;

fn character_card(id: &str, name: &str, secrets: &str, description: &str) -> CharacterCard {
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
        relationships: vec![],
    }
}

#[test]
fn test_a_character_card_renders_the_minimal_fields_in_irony_layout() {
    let mut partner = character_card("p2", "Partner", "", "Partner desc.");
    partner.sheet.name = "Partner".to_string();
    let mut character = character_card(
        "n1",
        "Alice",
        "She forged the ledger.",
        "Desc for {{user}}.",
    );
    character.sheet.example_dialogue = "\"Quiet,\" Alice told {{user}}.".to_string();
    character.relationships = vec![Relationship {
        with: "p2".to_string(),
        static_text: "Alice trusts Partner around {{user}}.".to_string(),
    }];

    let card = render_character_card(
        &character,
        &[partner, character.clone()],
        &TemplateVars::new("Julian"),
    );

    assert_eq!(
        card,
        "--- Alice ---\n\
         Description: Desc for Julian.\n\
         Personality: Steady.\n\
         Scenario: At the inn.\n\
         Secrets (dramatic irony): She forged the ledger.\n\
         Relationships:\n\
         - Partner: Alice trusts Partner around Julian.\n\
         Example dialogue (an example of her voice, not an event of the story):\n\
         \"Quiet,\" Alice told Julian."
    );
}

#[test]
fn test_characters_present_renders_names_only_or_nobody() {
    assert_eq!(
        render_characters_present_names(&[]),
        "<CharactersPresent>nobody</CharactersPresent>\n"
    );
    let a = character_card("b", "Bea", "", "d");
    let b = character_card("a", "Ada", "", "d");
    assert_eq!(
        render_characters_present_names(&[a, b]),
        "<CharactersPresent>Ada, Bea</CharactersPresent>\n"
    );
}

#[test]
fn test_character_cards_block_renders_sorted_cards_and_omits_blank_optional_sections() {
    let a = character_card("b", "Bea", "", "Second.");
    let mut b = character_card("a", "Ada", "", "First.");
    b.sheet.scenario = "   ".to_string();
    let block = render_character_cards_block(&[a, b], &TemplateVars::new("Julian"));
    assert_eq!(
        block,
        "<CharacterCards>\n\
         --- Ada ---\nDescription: First.\nPersonality: Steady.\n\n\
         --- Bea ---\nDescription: Second.\nPersonality: Steady.\nScenario: At the inn.\n\
         </CharacterCards>\n"
    );
}

#[test]
fn test_persona_block_renders_secrets_and_example_dialogue_only_when_present() {
    let bare = PersonaCard {
        key: "julian".to_string(),
        sheet: CharacterSheet {
            name: "Julian".to_string(),
            description: "Heir".to_string(),
            personality: "Observant".to_string(),
            scenario: "Estate".to_string(),
            ..Default::default()
        },
        ..Default::default()
    };
    let bare_block = render_persona_block(&bare, &TemplateVars::from_persona(&bare));
    assert!(!bare_block.contains("Secrets"));
    assert!(!bare_block.contains("Example dialogue"));

    let mut rich = bare;
    assert!(
        !render_persona_block(&rich, &TemplateVars::from_persona(&rich)).contains("Relationships")
    );
    rich.sheet.secrets = "Carries a burned letter.".to_string();
    rich.sheet.example_dialogue = "\"Morning.\"".to_string();
    rich.relationships = vec![Relationship {
        with: "Carla".to_string(),
        static_text: "Julian trusts Carla with his back.".to_string(),
    }];
    let vars = TemplateVars::from_persona(&rich);
    let rich_block = render_persona_block(&rich, &vars);
    assert!(rich_block.contains("Secrets (dramatic irony): Carries a burned letter."));
    assert!(rich_block.contains("Relationships:\n- Carla: Julian trusts Carla with his back."));
    assert!(rich_block.contains(
        "Example dialogue (an example of Julian's voice, not an event of the story):\n\"Morning.\""
    ));
    let extras_block = render_persona_extras_block(&rich, &vars);
    assert!(extras_block.contains("Relationships:\n- Carla: Julian trusts Carla with his back."));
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
fn test_a_relationship_line_points_to_absent_or_present_characters() {
    let mut self_card = character_card("n1", "Self", "", "d");
    self_card.relationships = vec![Relationship {
        with: "p2".to_string(),
        static_text: "allies".to_string(),
    }];
    let others = [
        character_card("p1", "Bystander", "", "d"),
        character_card("p2", "Partner", "", "d"),
    ];
    let all_characters = [self_card.clone(), others[0].clone(), others[1].clone()];

    let rendered = render_character_card(&self_card, &all_characters, &TemplateVars::new("Player"));

    assert!(
        rendered.contains("Relationships:\n- Partner: allies"),
        "every relationship renders with its static text and partner name: {rendered}"
    );
}

#[test]
fn test_partner_card_changes_render_deleted_character_by_stored_key() {
    use crate::domain::model::card_change::{
        CardChange, CardChangeField, CardChangeOrigin, CardChanges, CardTarget,
    };

    let mut owner = character_card("n1", "Self", "", "d");
    owner.relationships = vec![Relationship {
        with: "cy".to_string(),
        static_text: "old stance".to_string(),
    }];
    let persona = PersonaCard {
        key: "bo".to_string(),
        sheet: CharacterSheet {
            name: "Bo".to_string(),
            description: "Desc".to_string(),
            personality: "Calm".to_string(),
            scenario: "Arrival".to_string(),
            ..Default::default()
        },
        ..Default::default()
    };
    let applied = CardChanges::new(vec![
        CardChange {
            target: CardTarget::Character("n1".to_string()),
            field: CardChangeField::Relationship {
                with: CardTarget::Character("cy".to_string()),
            },
            replaces: "old stance".to_string(),
            text: "updated stance".to_string(),
            origin: CardChangeOrigin::Writer,
            source_message: Some(1),
        },
        CardChange {
            target: CardTarget::Persona,
            field: CardChangeField::Relationship {
                with: CardTarget::Character("cy".to_string()),
            },
            replaces: String::new(),
            text: "Bo remembers Cy.".to_string(),
            origin: CardChangeOrigin::Writer,
            source_message: Some(1),
        },
    ])
    .apply(&[owner], &persona);

    let vars = TemplateVars::new("Bo");
    let char_block = render_character_card(&applied.characters[0], &applied.characters, &vars);
    let persona_block = render_persona_block(&applied.persona, &vars);
    assert!(char_block.contains("Relationships:\n- cy: updated stance"));
    assert!(persona_block.contains("Relationships:\n- cy: Bo remembers Cy."));
}
