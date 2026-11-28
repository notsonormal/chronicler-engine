//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]
//! Multi-stage prompt builder.

use crate::domain::model::character::{CharacterCard, Relationship};
use crate::domain::model::prompt_preset::{PresetField, PromptPreset};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::template::TemplateVars;

/// The text between two layers of one prompt part.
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

pub(crate) fn build_post_history_prompt(preset: &PromptPreset, vars: &TemplateVars) -> String {
    preset
        .render_field_parts(&[], Some(vars))
        .into_iter()
        .filter(|(field, _)| matches!(field, PresetField::WritingStyle | PresetField::OutputFormat))
        .map(|(_, rendered)| rendered)
        .collect::<Vec<_>>()
        .join("\n\n")
}

/// The text of one memory entry in the prompt: its Message range, its place in the story
/// and who took part, then what happened. The memory entries block and the writer prompt
/// share it.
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

pub(crate) fn render_known_character_entry(
    character: &CharacterCard,
    template_vars: &TemplateVars,
) -> String {
    let mut entry = format!("- {}\n", character.sheet.name);

    let summary_text = character
        .sheet
        .summary
        .clone()
        .filter(|s| !s.is_empty())
        .unwrap_or_else(|| {
            character
                .sheet
                .description
                .lines()
                .take(3)
                .collect::<Vec<_>>()
                .join("\n")
        });
    let rendered_summary = template_vars.render(&summary_text);

    for line in rendered_summary.lines() {
        entry.push_str(&format!("  {line}\n"));
    }
    entry.push('\n');
    entry
}

pub(crate) fn render_present_relationships(
    character: &CharacterCard,
    all_characters: &[CharacterCard],
    in_area_ids: &std::collections::HashSet<&str>,
    template_vars: &TemplateVars,
) -> Option<String> {
    let present_relations: Vec<&Relationship> = character
        .relationships
        .iter()
        .filter(|r| in_area_ids.contains(r.with.as_str()))
        .collect();

    if present_relations.is_empty() {
        return None;
    }

    let mut block = String::from("Relationships:\n");
    for rel in present_relations {
        let partner_name = all_characters
            .iter()
            .find(|n| n.id == rel.with)
            .map(|n| n.sheet.name.as_str())
            .unwrap_or(&rel.with);
        block.push_str(&format!(
            "  → {}: {}\n",
            partner_name,
            template_vars.render(rel.display_text())
        ));
    }
    Some(block)
}
