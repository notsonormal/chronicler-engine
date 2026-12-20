//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::TokenBudget;
use crate::application::prompting::{CharacterContext, OptionsBlock, PromptAssembler, PromptContext};
use crate::domain::model::agent::{OptionsHookInput, Role};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::template::DEFAULT_OPTION_COUNT;
use crate::error::EngineError;

use super::parser::read_options;

pub fn generate_options(
    input: &OptionsHookInput,
    assembler: &PromptAssembler,
    recorder: &LlmCallRecorder,
    preset: &PromptPreset,
    call: &CallSettings,
) -> Result<Vec<String>, EngineError> {
    let option_count = preset.option_count.unwrap_or(DEFAULT_OPTION_COUNT);
    let context = PromptContext::new(
        input.world,
        input.narrative_perspective,
        input.narrative_tense,
        input.room,
        CharacterContext {
            all_characters: input.all_characters,
            characters_present: input.characters_present,
        },
        input.persona,
        "",
        input.history,
    )
    .with_memory_entries(input.memory_entries)
    .with_card_changes(input.card_changes)
    .with_loaded_entries(input.loaded_entries)
    .with_held_by_repeating_triggers(input.held_by_repeating_triggers)
    .with_authors_note(input.authors_note)
    .with_objectives(input.current_objectives)
    .with_objective_progress(input.objective_progress)
    .with_nudges(input.due_nudges)
    .with_options(OptionsBlock {
        direction: input.direction,
        option_count,
    });
    let budget = TokenBudget::of(&call.connection);
    let max_kept_from = input.memory_entries.first_uncovered(input.history);
    let reserved = assembler.reserve_cut_within(
        &context,
        preset,
        &input.world.global_rules,
        budget,
        max_kept_from,
    );
    let assembled = assembler.assemble(
        &context,
        preset,
        &input.world.global_rules,
        budget,
        &reserved,
    )?;
    let call = CallSettings {
        max_tokens: assembled.max_tokens,
        ..call.clone()
    };

    tracing::info!(
        "[Options] Calling provider: {}",
        call.connection.provider_and_model()
    );

    let options = recorder.complete_and_read(
        Role::Options,
        CallKind::Options,
        &assembled.parts,
        &call,
        |answer| read_options(answer, option_count),
    )?;
    tracing::info!("[Options] Parsed {} options", options.len());
    Ok(options)
}
