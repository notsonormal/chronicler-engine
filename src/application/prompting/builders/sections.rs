//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::collections::BTreeSet;

use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::lorebook::{LoadedEntryKey, LoreEntry, Lorebook};
use crate::domain::model::prompt_preset::{PresetField, PromptPreset};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::objective::Objective;
use crate::domain::model::template::TemplateVars;
use crate::domain::model::world::WorldCard;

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

const OBJECTIVE_LEAD_IN: &str = "Where the author wants the story to go next. It has not happened unless the story above shows it.\n";

/// The directions are data of the World's author, so they render template variables like the
/// Author's Note and are not sanitized.
pub(crate) fn render_objective(objectives: &[Objective], vars: &TemplateVars) -> String {
    let directions = objectives
        .iter()
        .map(|objective| vars.render(&objective.direction))
        .map(|direction| direction.trim().to_string())
        .filter(|direction| !direction.is_empty())
        .collect::<Vec<_>>()
        .join("\n\n");
    render_non_blank_layer(
        "<Objective>",
        OBJECTIVE_LEAD_IN,
        &directions,
        "</Objective>",
    )
}

const NUDGE_LEAD_IN: &str = "The narrator may let the Characters or the world bring this up, and the player may decline it.\n";

/// Nudges are author data from World Triggers, so they render template variables like
/// `<Objective>` and are not sanitized.
pub(crate) fn render_nudge(nudges: &[String], vars: &TemplateVars) -> String {
    let body = nudges
        .iter()
        .map(|nudge| vars.render(nudge))
        .map(|nudge| nudge.trim().to_string())
        .filter(|nudge| !nudge.is_empty())
        .collect::<Vec<_>>()
        .join("\n\n");
    render_non_blank_layer("<Nudge>", NUDGE_LEAD_IN, &body, "</Nudge>")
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
pub(crate) const LOADED_LORE_ADDED_HEADER: &str = "Added to the story here:";
pub(crate) const LOADED_LORE_POST_CUT_HEADER: &str = "Still active from earlier in the story:";
pub(crate) const OBJECTIVE_STARTED_HEADER: &str = "Background material for this part of the story (it has not happened unless the story shows it):";
pub(crate) const OBJECTIVE_POST_CUT_HEADER: &str = "Still active from earlier in the story (background material; it has not happened unless the story shows it):";

/// Renders an `<ObjectiveStarted>` lifecycle entry for `objective`, returning its block and
/// every keyed lore entry rendered from `objective.material`.
pub(crate) fn render_objective_started(
    world: &WorldCard,
    objective: &Objective,
    header: &str,
    vars: &TemplateVars,
) -> (String, BTreeSet<LoadedEntryKey>) {
    let mut rendered_keys = BTreeSet::new();
    let mut sections = Vec::new();
    for lore_key in &objective.material {
        let entry_key = LoadedEntryKey::Lore(lore_key.clone());
        if !world.lorebook.is_keyed_entry(&entry_key) {
            continue;
        }
        let Some(entry) = world.lorebook.entry(lore_key) else {
            continue;
        };
        if rendered_keys.insert(entry_key) {
            sections.push(render_lore_entry(entry, vars));
        }
    }
    let block = if sections.is_empty() {
        format!(
            "<ObjectiveStarted>\nObjective: {}\n</ObjectiveStarted>\n",
            objective.key
        )
    } else {
        format!(
            "<ObjectiveStarted>\nObjective: {}\n{header}\n{}\n</ObjectiveStarted>\n",
            objective.key,
            sections.join(LAYER_SEPARATOR)
        )
    };
    (block, rendered_keys)
}

pub(crate) fn render_objective_ended(key: &str, status: &str) -> String {
    format!("<ObjectiveEnded>\nObjective: {key}\nStatus: {status}\n</ObjectiveEnded>\n")
}

#[derive(Clone)]
pub(crate) struct WorldKnowledgeLayers {
    pub character_cards: String,
    pub world_lore: String,
    pub closing_line: &'static str,
}

pub(crate) fn render_world_knowledge_layers(
    world: &WorldCard,
    all_characters: &[CharacterCard],
    vars: &TemplateVars,
) -> WorldKnowledgeLayers {
    let always_on_ids = always_on_character_ids(all_characters, &world.lorebook);
    let character_cards = render_character_cards_block(all_characters, Some(&always_on_ids), vars);
    let world_lore = render_world_lore_layer(world, vars);
    WorldKnowledgeLayers {
        character_cards,
        world_lore,
        closing_line: DRAMATIC_IRONY_CLOSING_LINE,
    }
}

pub(crate) fn always_on_character_ids(
    all_characters: &[CharacterCard],
    lorebook: &Lorebook,
) -> BTreeSet<String> {
    all_characters
        .iter()
        .filter(|character| !lorebook.is_character_keyed(&character.id))
        .map(|character| character.id.clone())
        .collect()
}

pub(crate) fn render_character_cards_block(
    all_characters: &[CharacterCard],
    visible_ids: Option<&BTreeSet<String>>,
    template_vars: &TemplateVars,
) -> String {
    if all_characters.is_empty() {
        return String::from("<CharacterCards>\nNo Characters in this World.\n</CharacterCards>\n");
    }
    let cards: Vec<String> = CharacterCard::in_id_order(all_characters)
        .into_iter()
        .filter(|character| visible_ids.is_none_or(|ids| ids.contains(&character.id)))
        .map(|character| {
            render_character_card_with_partners(
                character,
                all_characters,
                visible_ids,
                template_vars,
            )
        })
        .collect();
    if cards.is_empty() {
        return String::new();
    }
    format!(
        "<CharacterCards>\n{}\n</CharacterCards>\n",
        cards.join(LAYER_SEPARATOR)
    )
}

#[cfg(test)]
pub(crate) fn render_character_card(
    character: &CharacterCard,
    all_characters: &[CharacterCard],
    template_vars: &TemplateVars,
) -> String {
    render_character_card_with_partners(character, all_characters, None, template_vars)
}

pub(crate) fn render_character_card_with_partners(
    character: &CharacterCard,
    all_characters: &[CharacterCard],
    visible_partner_ids: Option<&BTreeSet<String>>,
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
    let visible_rels: Vec<_> = character
        .relationships
        .iter()
        .filter(|rel| {
            // Hide only lines toward an unloaded World Character; a Persona relationship (including card changes) has no keyed mode.
            visible_partner_ids.is_none_or(|partners| {
                partners.contains(&rel.with) || !all_characters.iter().any(|c| c.id == rel.with)
            })
        })
        .collect();
    if !visible_rels.is_empty() {
        let mut block = String::from("Relationships:");
        for rel in visible_rels {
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

pub(crate) fn render_lore_entry(entry: &LoreEntry, vars: &TemplateVars) -> String {
    format!("--- {} ---\n{}", entry.name, vars.render(entry.text.trim()))
}

pub(crate) fn render_world_lore_layer(world: &WorldCard, vars: &TemplateVars) -> String {
    let (always_on, _) = world.lorebook.partition_entries();
    if always_on.is_empty() {
        return render_named_description_layer(
            "WorldLore",
            "World",
            &world.name,
            &world.description,
            vars,
        );
    }
    let entries = always_on
        .into_iter()
        .map(|entry| render_lore_entry(entry, vars))
        .collect::<Vec<_>>()
        .join(LAYER_SEPARATOR);
    let description = vars.render(&world.description);
    format!(
        "<WorldLore>\nWorld: {}\n\n{description}\n\n{entries}\n\n</WorldLore>\n",
        world.name
    )
}

pub(crate) fn render_loaded_lore_block<'a>(
    world: &WorldCard,
    all_characters: &[CharacterCard],
    keys: impl IntoIterator<Item = &'a LoadedEntryKey>,
    visible_partner_ids: &BTreeSet<String>,
    header: &str,
    vars: &TemplateVars,
) -> String {
    let sorted: BTreeSet<&LoadedEntryKey> = keys.into_iter().collect();
    let sections: Vec<String> = sorted
        .into_iter()
        .filter_map(|key| {
            render_single_loaded_entry(world, all_characters, key, visible_partner_ids, vars)
        })
        .collect();
    if sections.is_empty() {
        return String::new();
    }
    format!(
        "<LoadedLore>\n{header}\n{}\n</LoadedLore>\n",
        sections.join(LAYER_SEPARATOR)
    )
}

fn render_single_loaded_entry(
    world: &WorldCard,
    all_characters: &[CharacterCard],
    key: &LoadedEntryKey,
    visible_partner_ids: &BTreeSet<String>,
    vars: &TemplateVars,
) -> Option<String> {
    if !world.lorebook.is_keyed_entry(key) {
        return None;
    }
    match key {
        LoadedEntryKey::Character(id) => {
            let character = all_characters.iter().find(|c| c.id == *id)?;
            Some(render_character_card_with_partners(
                character,
                all_characters,
                Some(visible_partner_ids),
                vars,
            ))
        }
        LoadedEntryKey::Lore(lore_key) => {
            let entry = world.lorebook.entry(lore_key)?;
            Some(render_lore_entry(entry, vars))
        }
    }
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
