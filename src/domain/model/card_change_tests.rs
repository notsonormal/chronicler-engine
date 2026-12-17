use super::card_change::{CardChange, CardChangeField, CardChangeOrigin, CardChanges, CardTarget};
use crate::domain::model::character::{CharacterCard, CharacterSheet, PersonaCard, Relationship};

fn ann() -> CharacterCard {
    CharacterCard {
        id: "ann".to_string(),
        sheet: CharacterSheet {
            name: "Ann".to_string(),
            description: "Ann is the cook.\n\nAppearance: Short with flour on her sleeves."
                .to_string(),
            personality: "Steady".to_string(),
            scenario: "Ann has just arrived for {{user}}.".to_string(),
            example_dialogue: String::new(),
            secrets: "Ann took the key.".to_string(),
            profile_image: None,
            headshot_image: None,
        },
        inventory: vec![],
        relationships: vec![Relationship {
            with: "cy".to_string(),
            static_text: "Ann fears Cy.".to_string(),
        }],
    }
}

fn cy() -> CharacterCard {
    CharacterCard {
        id: "cy".to_string(),
        sheet: CharacterSheet {
            name: "Cy".to_string(),
            description: "Cy is the guard.\nAppearance: Tall and scarred.".to_string(),
            personality: "Suspicious".to_string(),
            scenario: "Cy keeps the gate.".to_string(),
            example_dialogue: String::new(),
            secrets: String::new(),
            profile_image: None,
            headshot_image: None,
        },
        inventory: vec![],
        relationships: vec![],
    }
}

fn bo() -> PersonaCard {
    PersonaCard {
        key: "bo".to_string(),
        sheet: CharacterSheet {
            name: "Bo".to_string(),
            description: "Bo wears a travel cloak.".to_string(),
            personality: "Quiet".to_string(),
            scenario: "Bo is new here.".to_string(),
            ..Default::default()
        },
        ..Default::default()
    }
}

fn writer_change(
    target: CardTarget,
    field: CardChangeField,
    replaces: &str,
    text: &str,
    source_message: u64,
) -> CardChange {
    CardChange {
        target,
        field,
        replaces: replaces.to_string(),
        text: text.to_string(),
        origin: CardChangeOrigin::Writer,
        source_message: Some(source_message),
    }
}

#[test]
fn test_role_extraction_and_replacement_keep_appearance_intact() {
    assert_eq!(
        CardChange::role_of_description("Ann is the cook.\n\nAppearance: Short."),
        Some("Ann is the cook.")
    );
    assert_eq!(CardChange::role_of_description("No marker here."), None);
    assert_eq!(
        CardChange::role_of_description("Appearance: Only looks."),
        None
    );

    assert_eq!(
        CardChange::replace_role_in_description(
            "Ann is the cook.\n\nAppearance: Short.",
            "the cook",
            "the housekeeper"
        ),
        Some("Ann is the housekeeper.\n\nAppearance: Short.".to_string())
    );
    assert_eq!(
        CardChange::replace_role_in_description(
            "Cy is the guard.\nAppearance: Tall.",
            "the guard",
            "retired"
        ),
        Some("Cy is retired.\nAppearance: Tall.".to_string())
    );
    assert_eq!(
        CardChange::replace_role_in_description(
            "Ann is the cook.\n\nAppearance: Short.",
            "Ann is the cook.",
            ""
        ),
        Some("Appearance: Short.".to_string())
    );
}

#[test]
fn test_placed_reaims_mislabeled_field_and_preserves_rest_of_scenario() {
    let mut chars = vec![ann(), cy()];
    let mut persona = bo();
    let mislabeled = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Relationship {
            with: CardTarget::Persona,
        },
        "has just arrived",
        "runs the kitchen",
        3,
    );

    let placed = mislabeled
        .apply_or_place_in_cards(&mut chars, &mut persona, "Bo")
        .expect("passage is found in Ann's scenario");

    assert_eq!(placed.field, CardChangeField::Scenario);
    assert_eq!(chars[0].sheet.scenario, "Ann runs the kitchen for Bo.");
    assert!(chars[0].relationships.len() == 1);
}

#[test]
fn test_user_placeholder_expands_before_matching_and_sequential_changes_chain() {
    let first = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Scenario,
        "has just arrived for Bo",
        "cooks for Bo",
        2,
    );
    let second = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Scenario,
        "cooks for Bo",
        "cooks and keeps accounts for Bo",
        4,
    );

    let applied = CardChanges::new(vec![first, second]).apply(&[ann(), cy()], &bo());

    assert_eq!(
        applied.characters[0].sheet.scenario,
        "Ann cooks and keeps accounts for Bo."
    );
}

#[test]
fn test_persona_and_character_relationships_add_update_and_remove() {
    let changes = CardChanges::new(vec![
        writer_change(
            CardTarget::Character("ann".to_string()),
            CardChangeField::Relationship {
                with: CardTarget::Persona,
            },
            "",
            "Ann likes Bo.",
            1,
        ),
        writer_change(
            CardTarget::Persona,
            CardChangeField::Relationship {
                with: CardTarget::Character("ann".to_string()),
            },
            "",
            "Bo trusts Ann with the cellar.",
            2,
        ),
        writer_change(
            CardTarget::Persona,
            CardChangeField::Relationship {
                with: CardTarget::Character("ann".to_string()),
            },
            "Bo trusts Ann with the cellar.",
            "Bo watches Ann closely.",
            4,
        ),
        writer_change(
            CardTarget::Character("ann".to_string()),
            CardChangeField::Relationship {
                with: CardTarget::Character("cy".to_string()),
            },
            "Ann fears Cy.",
            "",
            5,
        ),
    ]);

    let applied = changes.apply(&[ann(), cy()], &bo());

    assert_eq!(
        applied.characters[0].relationships,
        vec![Relationship {
            with: "Bo".to_string(),
            static_text: "Ann likes Bo.".to_string(),
        }]
    );
    assert_eq!(
        applied.persona.relationships,
        vec![Relationship {
            with: "Ann".to_string(),
            static_text: "Bo watches Ann closely.".to_string(),
        }]
    );
}

#[test]
fn test_shown_before_holds_back_kept_messages_but_always_keeps_person_edits() {
    let writer_early = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Scenario,
        "has just arrived",
        "runs the kitchen",
        3,
    );
    let writer_kept = writer_change(
        CardTarget::Persona,
        CardChangeField::Scenario,
        "is new here",
        "owns the deed",
        10,
    );
    let person_edit = CardChange {
        target: CardTarget::Character("cy".to_string()),
        field: CardChangeField::Role,
        replaces: "the guard".to_string(),
        text: "the captain".to_string(),
        origin: CardChangeOrigin::Person,
        source_message: None,
    };
    let all = CardChanges::new(vec![
        writer_early.clone(),
        writer_kept.clone(),
        person_edit.clone(),
    ]);

    assert_eq!(
        all.shown_before(Some(10)),
        CardChanges::new(vec![writer_early.clone(), person_edit.clone()])
    );
    assert_eq!(
        all.shown_before(Some(3)),
        CardChanges::new(vec![person_edit])
    );
    assert_eq!(all.shown_before(None), all);
}

#[test]
fn test_stale_change_after_author_edit_is_skipped_and_later_changes_still_apply() {
    let stale = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Scenario,
        "passage removed by author edit",
        "never applied",
        1,
    );
    let valid_role = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Role,
        "the cook",
        "the steward",
        2,
    );

    let applied = CardChanges::new(vec![stale, valid_role]).apply(&[ann(), cy()], &bo());

    assert_eq!(
        applied.characters[0].sheet.scenario,
        "Ann has just arrived for Bo."
    );
    assert_eq!(
        applied.characters[0].sheet.description,
        "Ann is the steward.\n\nAppearance: Short with flour on her sleeves."
    );
}

#[test]
fn test_render_changeable_cards_omits_appearance_and_marks_persona() {
    let rendered = CardChanges::render_changeable_cards(&[cy(), ann()], &bo(), "Bo");

    let expected = "\
--- Ann ---
Role: Ann is the cook.
Scenario: Ann has just arrived for Bo.
Secrets: Ann took the key.
Relationships:
- Cy: Ann fears Cy.

--- Cy ---
Role: Cy is the guard.
Scenario: Cy keeps the gate.
Relationships: (none)

--- Bo (the player character) ---
Scenario: Bo is new here.
Relationships: (none)";

    assert_eq!(rendered, expected);
}

#[test]
fn test_nameless_persona_uses_default_label_in_apply_and_apply_to_map() {
    use std::collections::HashMap;

    let mut nameless = bo();
    nameless.sheet.name.clear();
    let scenario_change = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Scenario,
        "has just arrived for Player",
        "cooks for Player",
        2,
    );
    let rel_change = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Relationship {
            with: CardTarget::Persona,
        },
        "",
        "Ann trusts Player.",
        3,
    );
    let changes = CardChanges::new(vec![scenario_change, rel_change]);

    let applied = changes.apply(&[ann(), cy()], &nameless);
    assert_eq!(
        applied.characters[0].sheet.scenario,
        "Ann cooks for Player."
    );
    assert!(applied.characters[0].relationships.contains(&Relationship {
        with: "Player".to_string(),
        static_text: "Ann trusts Player.".to_string(),
    }));

    let mut map = HashMap::from([("ann".to_string(), ann()), ("cy".to_string(), cy())]);
    let mut map_persona = nameless;
    changes.apply_to_map(&mut map, &mut map_persona);
    assert_eq!(map["ann"].sheet.scenario, "Ann cooks for Player.");
    assert!(map["ann"].relationships.contains(&Relationship {
        with: "Player".to_string(),
        static_text: "Ann trusts Player.".to_string(),
    }));
}

#[test]
fn test_partner_relationship_change_toward_deleted_character_stays_without_dropping() {
    let char_update = writer_change(
        CardTarget::Character("ann".to_string()),
        CardChangeField::Relationship {
            with: CardTarget::Character("cy".to_string()),
        },
        "Ann fears Cy.",
        "Ann misses Cy.",
        1,
    );
    let persona_add = writer_change(
        CardTarget::Persona,
        CardChangeField::Relationship {
            with: CardTarget::Character("cy".to_string()),
        },
        "",
        "Bo owes Cy a debt.",
        2,
    );
    let persona_update = writer_change(
        CardTarget::Persona,
        CardChangeField::Relationship {
            with: CardTarget::Character("cy".to_string()),
        },
        "Bo owes Cy a debt.",
        "Bo settled his debt to Cy.",
        3,
    );
    let changes = CardChanges::new(vec![char_update, persona_add, persona_update]);

    // `cy` was deleted from the World so `characters` holds only `ann`.
    let applied = changes.apply(&[ann()], &bo());
    assert_eq!(
        applied.characters[0].relationships,
        vec![Relationship {
            with: "cy".to_string(),
            static_text: "Ann misses Cy.".to_string(),
        }]
    );
    assert_eq!(
        applied.persona.relationships,
        vec![Relationship {
            with: "cy".to_string(),
            static_text: "Bo settled his debt to Cy.".to_string(),
        }]
    );

    let changeable = CardChanges::render_changeable_cards(
        &applied.characters,
        &applied.persona,
        &applied.persona.sheet.name,
    );
    assert!(changeable.contains("- cy: Ann misses Cy."));
    assert!(changeable.contains("- cy: Bo settled his debt to Cy."));
}
