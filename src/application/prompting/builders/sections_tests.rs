use proptest::prelude::*;

use super::sections::{
    render_character_card, render_character_cards_block, render_characters_present_names,
    render_loaded_lore_block, render_objective, render_objective_ended, render_objective_started,
    render_persona_block, render_persona_extras_block, render_world_knowledge_layers,
    sanitize_for_prompt, DRAMATIC_IRONY_CLOSING_LINE, LOADED_LORE_ADDED_HEADER,
    OBJECTIVE_STARTED_HEADER,
};
use crate::domain::model::character::{CharacterCard, CharacterSheet, PersonaCard, Relationship};
use crate::domain::model::lorebook::{CharacterMode, EntryMode, LoadedEntryKey, LoreEntry, Lorebook};
use crate::domain::model::objective::Objective;
use crate::domain::model::template::TemplateVars;
use crate::test_support::fixtures::create_test_world;
use std::collections::BTreeSet;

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
    let block = render_character_cards_block(&[a, b], None, &TemplateVars::new("Julian"));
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

#[test]
fn test_relationship_filtering_omits_unloaded_partners_and_empty_header() {
    let mut laurie = character_card("laurie", "Laurie", "", "Always on.");
    laurie.relationships = vec![
        Relationship {
            with: "katryn".to_string(),
            static_text: "Keyed ally.".to_string(),
        },
        Relationship {
            with: "octal".to_string(),
            static_text: "Always-on friend.".to_string(),
        },
        Relationship {
            with: "Julian".to_string(),
            static_text: "Trusts the player.".to_string(),
        },
    ];
    let mut katryn = character_card("katryn", "Katryn", "Keyed secret.", "Keyed card.");
    katryn.relationships = vec![Relationship {
        with: "laurie".to_string(),
        static_text: "Knows Laurie.".to_string(),
    }];
    let mut solo_always = character_card("solo", "Solo", "", "Only keyed ties.");
    solo_always.relationships = vec![Relationship {
        with: "katryn".to_string(),
        static_text: "Only knows Katryn.".to_string(),
    }];
    let octal = character_card("octal", "Octal", "", "Also always on.");

    let mut world = create_test_world();
    world.lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![],
    };
    let chars = vec![laurie, octal, solo_always, katryn];
    let layers = render_world_knowledge_layers(&world, &chars, &TemplateVars::new("Julian"));

    assert!(layers.character_cards.contains("Octal"));
    assert!(
        layers
            .character_cards
            .contains("- Octal: Always-on friend.")
    );
    assert!(
        layers
            .character_cards
            .contains("- Julian: Trusts the player."),
        "a line toward the Persona is no keyed Character and stays: {}",
        layers.character_cards
    );
    assert!(!layers.character_cards.contains("Katryn"));
    assert!(!layers.character_cards.contains("Keyed ally."));
    assert!(
        !layers.character_cards.contains("Only knows Katryn.")
            && !layers
                .character_cards
                .contains("--- Solo ---\nDescription: Only keyed ties.\nPersonality: Steady.\nScenario: At the inn.\nRelationships:"),
        "empty Relationships header omitted when all partners are filtered out: {}",
        layers.character_cards
    );
    assert_eq!(layers.closing_line, DRAMATIC_IRONY_CLOSING_LINE);
}

#[test]
fn test_all_keyed_characters_omit_character_cards_and_loaded_lore_sorts_entries() {
    let mut world = create_test_world();
    world.name = "Hollow".to_string();
    world.description = "World desc for {{user}}.".to_string();
    let c_b = character_card("c2", "Bea", "", "Second.");
    let mut c_a = character_card("c1", "Ada", "A secret.", "First.");
    c_a.relationships = vec![Relationship {
        with: "c2".to_string(),
        static_text: "Works with {{user}} and Bea.".to_string(),
    }];
    world.lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "c1".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Ada".to_string()],
            },
            CharacterMode {
                character_id: "c2".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Bea".to_string()],
            },
        ],
        entries: vec![
            LoreEntry {
                key: "always_entry".to_string(),
                name: "City Charter".to_string(),
                text: "Always active for {{user}}.".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            LoreEntry {
                key: "b_lore".to_string(),
                name: "Vault".to_string(),
                text: "Locked door.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
            LoreEntry {
                key: "a_lore".to_string(),
                name: "Archive".to_string(),
                text: "Dusty shelves.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["archive".to_string()],
            },
        ],
    };
    let chars = vec![c_b, c_a];
    let vars = TemplateVars::new("Julian");

    let empty_layers = render_world_knowledge_layers(&world, &chars, &vars);
    assert!(empty_layers.character_cards.is_empty());
    assert!(
        empty_layers
            .world_lore
            .contains("--- City Charter ---\nAlways active for Julian.")
    );
    assert!(!empty_layers.world_lore.contains("Vault"));

    let keys = vec![
        LoadedEntryKey::Lore("b_lore".to_string()),
        LoadedEntryKey::Character("c2".to_string()),
        LoadedEntryKey::Lore("a_lore".to_string()),
        LoadedEntryKey::Character("c1".to_string()),
    ];
    let partners: BTreeSet<String> = ["c1".to_string(), "c2".to_string()].into_iter().collect();
    let block = render_loaded_lore_block(
        &world,
        &chars,
        &keys,
        &partners,
        LOADED_LORE_ADDED_HEADER,
        &vars,
    );
    let ada = block.find("--- Ada ---").expect("Ada renders");
    let bea = block.find("--- Bea ---").expect("Bea renders");
    let archive = block.find("--- Archive ---").expect("Archive renders");
    let vault = block.find("--- Vault ---").expect("Vault renders");
    assert!(ada < bea && bea < archive && archive < vault, "{block}");
    assert!(
        block.contains("- Bea: Works with Julian and Bea."),
        "{block}"
    );
}

#[test]
fn test_render_objective_renders_lead_in_and_omits_blank_direction() {
    let vars = TemplateVars::new("Julian");
    assert_eq!(render_objective(&[], &vars), "");

    let blank = Objective {
        key: "blank".to_string(),
        direction: "   \n  ".to_string(),
        done_when: None,
        done_by: None,
        needs: vec![],
        material: vec![],
    };
    assert_eq!(render_objective(&[blank], &vars), "");

    let active = Objective {
        key: "arrive".to_string(),
        direction: "  {{user}} faces the storm at the gate.  ".to_string(),
        done_when: None,
        done_by: None,
        needs: vec![],
        material: vec![],
    };
    let second = Objective {
        key: "side".to_string(),
        direction: "The bell rings in the square.".to_string(),
        done_when: None,
        done_by: None,
        needs: vec![],
        material: vec![],
    };
    assert_eq!(
        render_objective(&[active, second], &vars),
        "<Objective>\nWhere the author wants the story to go next. It has not happened unless the story above shows it.\nJulian faces the storm at the gate.\n\nThe bell rings in the square.\n</Objective>\n"
    );
}

#[test]
fn test_render_objective_started_and_ended_render_pascal_case_tags_and_keyed_material_only() {
    let mut world = create_test_world();
    world.lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![
            LoreEntry {
                key: "always_entry".to_string(),
                name: "Always".to_string(),
                text: "Already in WorldLore.".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            LoreEntry {
                key: "mat_one".to_string(),
                name: "Bridge Bar".to_string(),
                text: "{{user}} sees the neon sign.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
        ],
    };
    let vars = TemplateVars::new("Julian");
    let with_material = Objective {
        key: "bridge".to_string(),
        direction: "Reach the bridge.".to_string(),
        done_when: None,
        done_by: None,
        needs: vec![],
        material: vec![
            "always_entry".to_string(),
            "missing".to_string(),
            "mat_one".to_string(),
            "mat_one".to_string(),
        ],
    };
    let (block, keys) =
        render_objective_started(&world, &with_material, OBJECTIVE_STARTED_HEADER, &vars);
    assert_eq!(
        block,
        format!(
            "<ObjectiveStarted>\nObjective: bridge\n{OBJECTIVE_STARTED_HEADER}\n--- Bridge Bar ---\nJulian sees the neon sign.\n</ObjectiveStarted>\n"
        )
    );
    assert_eq!(
        keys,
        BTreeSet::from([LoadedEntryKey::Lore("mat_one".to_string())])
    );

    let bare = Objective {
        material: vec![],
        ..with_material
    };
    let (bare_block, bare_keys) =
        render_objective_started(&world, &bare, OBJECTIVE_STARTED_HEADER, &vars);
    assert_eq!(
        bare_block,
        "<ObjectiveStarted>\nObjective: bridge\n</ObjectiveStarted>\n"
    );
    assert!(bare_keys.is_empty());

    assert_eq!(
        render_objective_ended("bridge", "done"),
        "<ObjectiveEnded>\nObjective: bridge\nStatus: done\n</ObjectiveEnded>\n"
    );
    assert_eq!(
        render_objective_ended("chase", "skipped"),
        "<ObjectiveEnded>\nObjective: chase\nStatus: skipped\n</ObjectiveEnded>\n"
    );
}
