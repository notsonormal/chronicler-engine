//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::agents::room_context::AgentRoomContext;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::TokenBudget;
use crate::domain::model::agent::{AgentSettings, HookInput, Role};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::template::DEFAULT_OPTION_COUNT;
use crate::error::EngineError;

use super::parser::read_options;
use crate::application::agents::options::prompt::OptionsPromptBuilder;
use crate::application::agents::options::types::OptionsPromptContext;

pub fn generate_options(
    input: &HookInput,
    recorder: &LlmCallRecorder,
    settings: &AgentSettings,
    budget: TokenBudget,
) -> Result<Vec<String>, EngineError> {
    let world = input.world;
    let current_room = world.room.ok_or_else(|| {
        EngineError::RoomNotFound("current room not set in the hook input".into())
    })?;

    let all_characters: Vec<_> = world.characters.values().cloned().collect();
    let context = OptionsPromptContext {
        world: world.world,
        all_characters: &all_characters,
        loaded_entries: world.loaded_entries,
        room_context: AgentRoomContext {
            room: current_room,
            characters_present: &world.present,
            recent_history: input.story,
            persona: world.persona,
        },
        options_prompt_override: settings.preset.clone(),
        option_count: settings.option_count.unwrap_or(DEFAULT_OPTION_COUNT),
        authors_note: &settings.authors_note,
        direction: input.direction,
        narrative_perspective: settings.narrative_perspective,
        narrative_tense: settings.narrative_tense,
    };

    options_with_llm_call(&context, recorder, &settings.call, budget)
}

fn options_with_llm_call(
    context: &OptionsPromptContext<'_>,
    recorder: &LlmCallRecorder,
    call: &CallSettings,
    budget: TokenBudget,
) -> Result<Vec<String>, EngineError> {
    let (system_prompt, user_prompt) = OptionsPromptBuilder::new(context.clone()).build();
    let call = &budget.call_for_prompt(call, &system_prompt, &user_prompt)?;
    let prompt = PromptPart::system_and_user(system_prompt, user_prompt);

    tracing::info!(
        "[Options] Calling provider: {}",
        call.connection.provider_and_model()
    );

    let options =
        recorder.complete_and_read(Role::Options, CallKind::Options, &prompt, call, |answer| {
            read_options(answer, context.option_count)
        })?;
    tracing::info!("[Options] Parsed {} options", options.len());
    Ok(options)
}
