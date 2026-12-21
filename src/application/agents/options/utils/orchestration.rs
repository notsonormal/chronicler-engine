//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::agents::utils::story_prompt::{assemble_story_prompt, story_prompt_context};
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::{OptionsBlock, PromptAssembler};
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
    let context = story_prompt_context(&input.story)
        .with_objectives(input.current_objectives)
        .with_nudges(input.due_nudges)
        .with_options(OptionsBlock {
            direction: input.direction,
            option_count,
        });
    let (assembled, call) = assemble_story_prompt(assembler, &context, &input.story, preset, call)?;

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
