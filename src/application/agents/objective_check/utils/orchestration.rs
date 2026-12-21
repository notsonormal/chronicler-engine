//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::agents::objective_check::utils::parser::read_objective_check;
use crate::application::agents::objective_check::utils::prompt::{
    askable_objectives, build_objective_check_question,
};
use crate::application::agents::utils::story_prompt::{assemble_story_prompt, story_prompt_context};
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::{ObjectiveCheckBlock, PromptAssembler};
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

    let context = story_prompt_context(input).with_objective_check(ObjectiveCheckBlock {
        question: &question,
    });

    let (assembled, call) = match assemble_story_prompt(assembler, &context, input, preset, call) {
        Ok(pair) => pair,
        Err(error) => {
            tracing::warn!(
                "[ObjectiveCheck] Prompt leaves no room for an answer, marking no Objectives done: {error}"
            );
            return ObjectiveCheckResult::default();
        }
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
