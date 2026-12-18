use std::collections::HashMap;
use std::sync::Arc;

use crate::adapters::driven::llm::providers::MockBackend;
use crate::application::agents::runner::AgentRunner;
use crate::application::prompting::token_budget::TokenBudget;
use crate::domain::model::agent::{AgentConfig, AgentSettings, HookInput, WorldView};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::test_support::fixtures::{
    create_test_world, default_story_row, TestCharacter, TestMap, TestPersona,
};
use crate::test_support::{analysis_report, make_test_recorder, ScriptedModel};

fn mock_recorder() -> Arc<crate::application::llm_recorder::LlmCallRecorder> {
    make_test_recorder(Arc::new(MockBackend::new()))
}

fn config(agent_type: &str, enabled: bool) -> AgentConfig {
    AgentConfig {
        name: agent_type.to_string(),
        agent_type: agent_type.to_string(),
        enabled,
    }
}

#[test]
fn test_runner_from_configs_disabled_skipped() {
    let configs = vec![config("quantifier", false)];
    let runner = AgentRunner::from_configs(&configs, mock_recorder());
    assert!(runner.is_empty());
}

#[test]
fn test_runner_from_configs_keeps_one_agent_per_hook() {
    let configs = vec![config("quantifier", true), config("quantifier", true)];
    let model = Arc::new(
        ScriptedModel::new().after_narration(analysis_report(&["character_1"], Some("kitchen"))),
    );
    let runner = AgentRunner::from_configs(&configs, make_test_recorder(model.clone()));

    let map = TestMap::single_room("room1");
    let persona = TestPersona::standard();
    let present = vec![TestCharacter::named("character_1", "Test Character")];
    let characters: HashMap<String, _> = present
        .iter()
        .map(|character| (character.id.clone(), character.clone()))
        .collect();
    let story = vec![StoryRow {
        text: "You look around.".to_string(),
        ..default_story_row(MessageType::Narration)
    }];
    let world_card = create_test_world();
    let world = WorldView {
        world: &world_card,
        room: map.get_room_by_id("room1"),
        added_rooms: &std::collections::HashMap::new(),
        map: &map,
        persona: &persona,
        characters: &characters,
        present,
        loaded_entries: crate::domain::model::lorebook::LoadedEntries::none(),
    };
    let input = HookInput {
        text: Some("You look around."),
        story: &story,
        world: &world,
        direction: None,
    };

    let reading =
        runner.after_narration(&input, &AgentSettings::default(), TokenBudget::fallback());

    assert_eq!(
        reading.destination,
        Some("kitchen".to_string()),
        "the hook ran its one Agent once, which answered the scripted movement"
    );
}

#[test]
fn test_runner_from_configs_unknown_type_skipped() {
    let configs = vec![config("unknown_agent", true)];
    let runner = AgentRunner::from_configs(&configs, mock_recorder());
    assert!(runner.is_empty());
}

#[test]
fn test_runner_from_configs_skips_unknown_type_and_keeps_valid_agent() {
    for valid_type in ["quantifier", "options"] {
        let configs = vec![config("unknown_agent", true), config(valid_type, true)];
        let runner = AgentRunner::from_configs(&configs, mock_recorder());
        assert!(
            !runner.is_empty(),
            "an unknown agent_type must not drop valid Agent '{valid_type}'"
        );
    }
}
