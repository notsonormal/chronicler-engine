//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::agents::objective_check::utils::parser::read_objective_check;
use crate::application::agents::objective_check::utils::prompt::{
    askable_objectives, build_objective_check_question,
};
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::TokenBudget;
use crate::application::prompting::{
    CharacterContext, ObjectiveCheckBlock, PromptAssembler, PromptContext,
};
use crate::domain::model::agent::{ObjectiveCheckHookInput, Role};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::objective::ObjectiveCheckResult;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::template::TemplateVars;

pub fn check_objectives(
    input: &ObjectiveCheckHookInput,
    assembler: &PromptAssembler,
    recorder: &LlmCallRecorder,
    preset: &PromptPreset,
    call: &CallSettings,
) -> ObjectiveCheckResult {
    let askable = askable_objectives(&input.world.objectives, input.objective_progress);
    if askable.is_empty() {
        return ObjectiveCheckResult::default();
    }

    let vars = TemplateVars::from_persona(input.persona)
        .with_perspective_and_tense(input.narrative_perspective, input.narrative_tense);
    let question = build_objective_check_question(&askable, &vars);
    let asked_keys: Vec<String> = askable
        .iter()
        .map(|objective| objective.key.clone())
        .collect();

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
    .with_objective_progress(input.objective_progress)
    .with_objective_check(ObjectiveCheckBlock {
        question: &question,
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
    let assembled = match assembler.assemble(
        &context,
        preset,
        &input.world.global_rules,
        budget,
        &reserved,
    ) {
        Ok(assembled) => assembled,
        Err(error) => {
            tracing::warn!(
                "[ObjectiveCheck] Prompt leaves no room for an answer, marking no Objectives done: {error}"
            );
            return ObjectiveCheckResult::default();
        }
    };
    let call = CallSettings {
        max_tokens: assembled.max_tokens,
        ..call.clone()
    };

    tracing::info!(
        "[ObjectiveCheck] Calling provider: {} for {} Objective(s)",
        call.connection.provider_and_model(),
        asked_keys.len()
    );

    match recorder.complete_and_read(
        Role::ObjectiveCheck,
        CallKind::ObjectiveCheck,
        &assembled.parts,
        &call,
        |answer| read_objective_check(answer, &asked_keys),
    ) {
        Ok(result) => {
            tracing::info!(
                "[ObjectiveCheck] Marked {} Objective(s) done",
                result.done.len()
            );
            result
        }
        Err(error) => {
            tracing::warn!(
                "[ObjectiveCheck] All attempts failed, marking no Objectives done. Last error: {error}"
            );
            ObjectiveCheckResult::default()
        }
    }
}
