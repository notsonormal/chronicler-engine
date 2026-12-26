//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::prompting::token_budget::TokenBudget;
use crate::application::prompting::{AssembledPrompt, CharacterContext, PromptAssembler, PromptContext};
use crate::domain::model::agent::StoryHookInput;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::error::EngineError;

pub(crate) fn story_prompt_context<'a>(input: &'a StoryHookInput<'a>) -> PromptContext<'a> {
    PromptContext::new(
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
    .with_objective_progress(input.objective_progress)
}

pub(crate) fn assemble_story_prompt(
    assembler: &PromptAssembler,
    context: &PromptContext,
    story: &StoryHookInput,
    preset: &PromptPreset,
    call: &CallSettings,
) -> Result<(AssembledPrompt, CallSettings), EngineError> {
    let budget = TokenBudget::of(&call.connection);
    let max_kept_from = story.memory_entries.first_uncovered(story.history);
    let reserved = assembler.reserve_cut_within(
        context,
        preset,
        &story.world.global_rules,
        budget,
        max_kept_from,
    );
    let assembled = assembler.assemble(
        context,
        preset,
        &story.world.global_rules,
        budget,
        &reserved,
    )?;
    let call = CallSettings {
        max_tokens: assembled.max_tokens,
        ..call.clone()
    };
    Ok((assembled, call))
}
