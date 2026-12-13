use std::sync::Arc;

use crate::adapters::driven::llm::providers::MockBackend;
use crate::application::agents::runner::AgentRunner;
use crate::domain::model::agent::AgentConfig;
use crate::test_support::make_test_recorder;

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
    let runner = AgentRunner::from_configs(&configs, mock_recorder(), mock_recorder());
    assert!(runner.is_empty());
}

#[test]
fn test_runner_from_configs_keeps_one_agent_per_hook() {
    let configs = vec![config("quantifier", true), config("quantifier", true)];
    let runner = AgentRunner::from_configs(&configs, mock_recorder(), mock_recorder());
    assert!(!runner.is_empty());
}

#[test]
fn test_runner_from_configs_unknown_type_skipped() {
    let configs = vec![config("unknown_agent", true)];
    let runner = AgentRunner::from_configs(&configs, mock_recorder(), mock_recorder());
    assert!(runner.is_empty());
}

#[test]
fn test_runner_from_configs_skips_unknown_type_and_keeps_valid_agent() {
    for valid_type in ["quantifier", "options"] {
        let configs = vec![config("unknown_agent", true), config(valid_type, true)];
        let runner = AgentRunner::from_configs(&configs, mock_recorder(), mock_recorder());
        assert!(
            !runner.is_empty(),
            "an unknown agent_type must not drop valid Agent '{valid_type}'"
        );
    }
}
