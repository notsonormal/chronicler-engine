//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::agents::room_context::AgentRoomContext;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::call_for_prompt;
use crate::domain::model::agent::{AgentSettings, HookInput, Role};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::utils::added_rooms::added_rooms_in_id_order;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::quantifier::QuantifierResult;
use crate::error::EngineError;

use crate::application::agents::quantifier::parser::read_room_report;
use crate::application::agents::quantifier::prompt::QuantifierPromptBuilder;
use crate::application::agents::quantifier::types::{
    MovementParseResult, QuantifierConfidence, QuantifierParseResult, QuantifierPromptContext,
    QuantifierReading, RegionInfo, RoomInfo,
};

pub(crate) fn determine_characters_present(
    input: &HookInput,
    recorder: &LlmCallRecorder,
    settings: &AgentSettings,
) -> Result<QuantifierReading, EngineError> {
    let text = input
        .text
        .ok_or_else(|| EngineError::Config("the Quantifier needs the saved text".into()))?;
    let world = input.world;
    let current_room = world.room.ok_or_else(|| {
        EngineError::RoomNotFound("current room not set in the hook input".into())
    })?;

    let previous_characters_present: Vec<CharacterCard> = world.present.to_vec();
    let all_characters: Vec<CharacterCard> = world.characters.values().cloned().collect();

    let all_regions: Vec<RegionInfo> = world
        .map
        .overworld
        .regions
        .iter()
        .map(|region| RegionInfo {
            id: region.id.clone(),
            name: region.name.clone(),
        })
        .collect();
    let map_rooms = world
        .map
        .rooms_with_region()
        .map(|(region, room)| RoomInfo {
            id: room.id.clone(),
            name: room.name.clone(),
            region_id: Some(region.id.clone()),
        });
    let added_rooms = added_rooms_in_id_order(world.added_rooms)
        .into_iter()
        .map(|room| RoomInfo {
            id: room.id.clone(),
            name: room.name.clone(),
            region_id: room.region_id.clone(),
        });
    let all_rooms: Vec<RoomInfo> = map_rooms.chain(added_rooms).collect();

    let context = QuantifierPromptContext {
        room_context: AgentRoomContext {
            room: current_room,
            characters_present: &previous_characters_present,
            recent_history: input.story,
            persona: world.persona,
        },
        all_known_characters: &all_characters,
        all_regions: &all_regions,
        all_rooms: &all_rooms,
        latest_message: text,
        quantifier_prompt_override: settings.preset.clone(),
    };

    let result = quantify_room_with_llm_call(&context, recorder, &settings.call);
    Ok(process_quantifier_result(result, world))
}

pub(crate) fn quantify_room_with_llm_call(
    context: &QuantifierPromptContext,
    recorder: &LlmCallRecorder,
    call: &CallSettings,
) -> QuantifierReading {
    let builder = QuantifierPromptBuilder::new(context);

    let (system_prompt, user_prompt) = builder.build();
    let call = &match call_for_prompt(call, &system_prompt, &user_prompt) {
        Ok(call) => call,
        Err(error) => {
            tracing::warn!(
                "[Quantifier] The prompt leaves no room for an answer, keeping the Room and the Characters present: {error}"
            );
            return QuantifierReading::default();
        }
    };
    let prompt = PromptPart::system_and_user(system_prompt, user_prompt);

    tracing::info!(
        "[Quantifier] Calling provider: {} for room: {}",
        call.connection.provider_and_model(),
        context.room_context.room.name
    );

    let known_ids: Vec<String> = context
        .all_known_characters
        .iter()
        .map(|character| character.id.clone())
        .collect();

    let reading = recorder.complete_and_read(
        Role::Quantifier,
        CallKind::Quantifier,
        &prompt,
        call,
        |answer| read_room_report(answer, &known_ids),
    );
    match reading {
        Ok(result) => {
            tracing::info!(
                "[Quantifier] Detected Characters: {:?} (confidence: {:?}), movement: {:?} destination: {:?}",
                result.characters.character_ids,
                result.characters.confidence,
                result.movement.movement_type,
                result.movement.destination
            );
            result
        }
        Err(error) => {
            tracing::warn!(
                "[Quantifier] All attempts failed, keeping the Room and the Characters present. Last error: {error}"
            );
            QuantifierReading::default()
        }
    }
}

pub(crate) fn process_quantifier_result(
    result: QuantifierReading,
    world: &crate::domain::model::agent::WorldView<'_>,
) -> QuantifierReading {
    match result.characters.confidence {
        QuantifierConfidence::High | QuantifierConfidence::Medium => {
            tracing::info!(
                "[Quantifier] Using dynamic Characters: {:?}",
                result.characters.character_ids
            );
            let character_ids = result
                .characters
                .character_ids
                .into_iter()
                .filter(|id| world.characters.contains_key(id))
                .collect();
            QuantifierReading {
                characters: QuantifierParseResult {
                    character_ids,
                    confidence: result.characters.confidence,
                },
                movement: result.movement,
            }
        }
        QuantifierConfidence::Low => {
            tracing::info!("[Quantifier] Low confidence, using static Characters");
            static_character_result(world, result.movement)
        }
    }
}

fn static_character_result(
    world: &crate::domain::model::agent::WorldView<'_>,
    movement: MovementParseResult,
) -> QuantifierReading {
    let kept = QuantifierResult::keeping_present(&world.present);

    QuantifierReading {
        characters: QuantifierParseResult {
            character_ids: kept.present,
            confidence: QuantifierConfidence::Low,
        },
        movement,
    }
}
