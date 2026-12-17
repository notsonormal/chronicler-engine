//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::prompt_preset::{PresetField, PromptPreset};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::template::TemplateVars;

pub(crate) const LAYER_SEPARATOR: &str = "\n\n";

pub(crate) fn sanitize_for_prompt(input: &str) -> String {
    let chars: Vec<char> = input.chars().collect();
    let mut result = String::with_capacity(input.len());
    let mut i = 0;

    while i < chars.len() {
        if chars[i] == '{' && i + 1 < chars.len() && chars[i + 1] == '{' {
            if let Some(next) = scan_filtered_block(&chars, i + 2) {
                result.push_str("[FILTERED]");
                i = next;
            } else {
                result.push('{');
                result.push('{');
                i += 2;
            }
        } else {
            result.push(chars[i]);
            i += 1;
        }
    }
    result
}

fn scan_filtered_block(chars: &[char], start: usize) -> Option<usize> {
    let mut k = start;
    while k + 1 < chars.len() {
        if chars[k] == '}' && chars[k + 1] == '}' {
            return if k > start { Some(k + 2) } else { None };
        }
        k += 1;
    }
    None
}

pub(crate) fn build_system_prompt(
    preset: &PromptPreset,
    global_rules: &[String],
    vars: &TemplateVars,
) -> String {
    preset
        .render_field_parts(global_rules, Some(vars))
        .into_iter()
        .filter(|(field, _)| {
            matches!(
                field,
                PresetField::Role | PresetField::Instructions | PresetField::GlobalRules
            )
        })
        .map(|(_, rendered)| rendered)
        .collect::<Vec<_>>()
        .join("\n\n")
}

/// An empty tagged block reads to the model as an empty instruction.
pub(crate) fn render_non_blank_layer(open: &str, lead: &str, body: &str, close: &str) -> String {
    if body.trim().is_empty() {
        return String::new();
    }
    format!("{open}\n{lead}{body}\n{close}\n")
}

/// Author's Note is configuration like a preset, so it renders template variables and is not sanitized.
pub(crate) fn render_authors_note(authors_note: &str, vars: &TemplateVars) -> String {
    let note = vars.render(authors_note);
    render_non_blank_layer("<AuthorsNote>", "", note.trim(), "</AuthorsNote>")
}

pub(crate) fn build_post_history_prompt(preset: &PromptPreset, vars: &TemplateVars) -> String {
    preset
        .render_field_parts(&[], Some(vars))
        .into_iter()
        .filter(|(field, _)| matches!(field, PresetField::WritingStyle | PresetField::OutputFormat))
        .map(|(_, rendered)| rendered)
        .collect::<Vec<_>>()
        .join("\n\n")
}

pub(crate) fn render_memory_entry(entry: &MemoryEntry) -> String {
    let took_part = if entry.took_part.is_empty() {
        "nobody of the cast".to_string()
    } else {
        entry.took_part.join(", ")
    };
    let others = if entry.others.is_empty() {
        String::new()
    } else {
        format!(" Others: {}.", entry.others.join(", "))
    };
    format!(
        "[#{}-#{}] {}. {}. Took part: {took_part}.{others}\n{}",
        entry.from,
        entry.to,
        entry.time,
        entry.place,
        entry.what_happened.trim()
    )
}

pub(crate) const DRAMATIC_IRONY_CLOSING_LINE: &str = "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them.";

pub(crate) fn render_character_cards_block(
    all_characters: &[CharacterCard],
    template_vars: &TemplateVars,
) -> String {
    if all_characters.is_empty() {
        return String::from("<CharacterCards>\nNo Characters in this World.\n</CharacterCards>\n");
    }
    let cards = CharacterCard::in_id_order(all_characters)
        .into_iter()
        .map(|character| render_character_card(character, all_characters, template_vars))
        .collect::<Vec<_>>()
        .join(LAYER_SEPARATOR);
    format!("<CharacterCards>\n{cards}\n</CharacterCards>\n")
}

pub(crate) fn render_character_card(
    character: &CharacterCard,
    all_characters: &[CharacterCard],
    template_vars: &TemplateVars,
) -> String {
    let mut lines = vec![
        format!("--- {} ---", character.sheet.name),
        format!(
            "Description: {}",
            template_vars.render(&character.sheet.description)
        ),
        format!(
            "Personality: {}",
            template_vars.render(&character.sheet.personality)
        ),
    ];
    let scenario = template_vars.render(character.sheet.scenario.trim());
    if !scenario.is_empty() {
        // Card field label for the model, distinct from the glossary's Scenario.
        lines.push(format!("Scenario: {scenario}"));
    }
    let secrets = template_vars.render(character.sheet.secrets.trim());
    if !secrets.is_empty() {
        lines.push(format!("Secrets (dramatic irony): {secrets}"));
    }
    if !character.relationships.is_empty() {
        let mut block = String::from("Relationships:");
        for rel in &character.relationships {
            let partner_name = all_characters
                .iter()
                .find(|n| n.id == rel.with)
                .map(|n| n.sheet.name.as_str())
                .unwrap_or(&rel.with);
            block.push_str(&format!(
                "\n- {partner_name}: {}",
                template_vars.render(&rel.static_text)
            ));
        }
        lines.push(block);
    }
    let example_dialogue = template_vars.render(character.sheet.example_dialogue.trim());
    if !example_dialogue.is_empty() {
        lines.push(format!(
            "Example dialogue (an example of her voice, not an event of the story):\n{example_dialogue}"
        ));
    }
    lines.join("\n")
}

fn render_persona_extras(persona: &PersonaCard, template_vars: &TemplateVars) -> Vec<String> {
    let mut extras = Vec::new();
    let secrets = template_vars.render(persona.sheet.secrets.trim());
    if !secrets.is_empty() {
        extras.push(format!("Secrets (dramatic irony): {secrets}"));
    }
    if !persona.relationships.is_empty() {
        let mut block = String::from("Relationships:");
        for rel in &persona.relationships {
            block.push_str(&format!(
                "\n- {}: {}",
                rel.with,
                template_vars.render(&rel.static_text)
            ));
        }
        extras.push(block);
    }
    let example_dialogue = template_vars.render(persona.sheet.example_dialogue.trim());
    if !example_dialogue.is_empty() {
        extras.push(format!(
            "Example dialogue (an example of {}'s voice, not an event of the story):\n{example_dialogue}",
            persona.sheet.name
        ));
    }
    extras
}

pub(crate) fn render_persona_block(persona: &PersonaCard, template_vars: &TemplateVars) -> String {
    let mut sections = vec![
        format!("Name: {}", persona.sheet.name),
        format!(
            "Description: {}",
            template_vars.render(&persona.sheet.description)
        ),
        format!(
            "Personality: {}",
            template_vars.render(&persona.sheet.personality)
        ),
        format!(
            "Background: {}",
            template_vars.render(&persona.sheet.scenario)
        ),
    ];
    sections.extend(render_persona_extras(persona, template_vars));
    format!(
        "<Persona>\n{}\n</Persona>\n",
        sections.join(LAYER_SEPARATOR)
    )
}

pub(crate) fn render_persona_extras_block(
    persona: &PersonaCard,
    template_vars: &TemplateVars,
) -> String {
    let extras = render_persona_extras(persona, template_vars);
    if extras.is_empty() {
        String::new()
    } else {
        format!("<Persona>\n{}\n</Persona>\n", extras.join(LAYER_SEPARATOR))
    }
}

pub(crate) fn render_named_description_layer(
    tag: &'static str,
    label: &str,
    name: &str,
    description: &str,
    vars: &TemplateVars,
) -> String {
    let description = vars.render(description);
    format!("<{tag}>\n{label}: {name}\n\n{description}\n\n</{tag}>\n")
}

pub(crate) fn render_characters_present_names(present: &[CharacterCard]) -> String {
    let names = CharacterCard::in_id_order(present)
        .into_iter()
        .map(|character| character.sheet.name.as_str())
        .collect::<Vec<_>>();
    let body = if names.is_empty() {
        String::from("nobody")
    } else {
        names.join(", ")
    };
    format!("<CharactersPresent>{body}</CharactersPresent>\n")
}
