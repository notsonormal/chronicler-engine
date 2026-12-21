#![allow(clippy::expect_used)]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::agents::memory::StoryMemoryWriter;
use crate::application::agents::AgentRunner;
use crate::application::autoplay::pause::AutoplayPause;
use crate::application::generation::job_tasks::JobTasks;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::narration::Narrator;
use crate::application::pipeline::job::JobDeps;
use crate::application::prompting::PromptAssembler;
use crate::domain::model::agent::AgentConfig;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::NarratorMode;
use crate::domain::model::utils::settings_defaults;

/// Mirrors production system presets so Perspective and Tense macros resolve in recorded prompts.
const FIXTURE_WRITING_STYLE: &str = "{{narrative_perspective}}-person limited perspective, focused on the protagonist.\n{{narrative_tense}} tense narrative prose.";

pub fn seed_default_preset(storage: &Storage) {
    storage
        .save_preset(&PromptPreset {
            id: "system_default".to_string(),
            name: "Default Test System".to_string(),
            role: Some("You are a test narrator.".to_string()),
            instructions: None,
            writing_style: Some(FIXTURE_WRITING_STYLE.to_string()),
            output_format: None,
            allowed_modes: vec![NarratorMode::Novel],
            is_default: true,
            preset_type: PresetType::System,
            ..PromptPreset::default()
        })
        .expect("test setup: save_preset must succeed for default preset");

    // The default Interactive Fiction bundle selects this id; without it an
    // IF-mode game built on this fixture fails preset resolution.
    storage
        .save_preset(&PromptPreset {
            id: "system_if_default".to_string(),
            name: "Test Interactive Fiction".to_string(),
            role: Some("You are a test interactive fiction narrator.".to_string()),
            instructions: None,
            writing_style: Some(FIXTURE_WRITING_STYLE.to_string()),
            output_format: None,
            allowed_modes: vec![NarratorMode::InteractiveFiction],
            is_default: true,
            preset_type: PresetType::System,
            ..PromptPreset::default()
        })
        .expect("test setup: save_preset must succeed for IF default preset");

    seed_default_impersonate_presets(storage);
    seed_default_hook_presets(storage);
}

fn seed_default_hook_presets(storage: &Storage) {
    for (id, name, role, preset_type) in [
        (
            settings_defaults::DEFAULT_QUANTIFIER_PROMPT_PRESET_ID,
            "Default Test Quantifier",
            "You are a test quantifier.",
            PresetType::Quantifier,
        ),
        (
            settings_defaults::DEFAULT_OBJECTIVE_CHECK_PROMPT_PRESET_ID,
            "Default Test Objective Check",
            "You judge whether story Objectives happened.",
            PresetType::ObjectiveCheck,
        ),
        (
            settings_defaults::DEFAULT_OPTIONS_PROMPT_PRESET_ID,
            "Default Test Options",
            "You are a test options writer.",
            PresetType::Options,
        ),
        (
            settings_defaults::DEFAULT_IF_OPTIONS_PROMPT_PRESET_ID,
            "Default Test Interactive Fiction Options",
            "You are a test interactive fiction options writer.",
            PresetType::Options,
        ),
    ] {
        storage
            .save_preset(&PromptPreset {
                id: id.to_string(),
                name: name.to_string(),
                role: Some(role.to_string()),
                instructions: None,
                writing_style: None,
                output_format: None,
                allowed_modes: settings_defaults::default_allowed_modes(),
                is_default: true,
                preset_type,
                ..PromptPreset::default()
            })
            .expect("test setup: save_preset must succeed for a default hook preset");
    }
}

pub fn seed_default_impersonate_presets(storage: &Storage) {
    storage
        .save_preset(&PromptPreset {
            id: settings_defaults::DEFAULT_IMPERSONATE_PROMPT_PRESET_ID.to_string(),
            name: "Default Test Impersonate".to_string(),
            role: Some("You are writing as {{user}}. {{persona_description}}".to_string()),
            instructions: Some("Write only as {{user}}.".to_string()),
            writing_style: Some("First person as {{user}}.".to_string()),
            output_format: Some("Write {{user}}'s next message.".to_string()),
            allowed_modes: vec![NarratorMode::Novel],
            is_default: true,
            preset_type: PresetType::Impersonate,
            ..PromptPreset::default()
        })
        .expect("test setup: save_preset must succeed for default impersonate preset");

    storage
        .save_preset(&PromptPreset {
            id: settings_defaults::DEFAULT_IF_IMPERSONATE_PROMPT_PRESET_ID.to_string(),
            name: "Test Interactive Fiction Impersonate".to_string(),
            role: Some("You are writing an Action as {{user}}.".to_string()),
            instructions: Some("Write only the Action of {{user}}.".to_string()),
            writing_style: Some("A short Action as {{user}}.".to_string()),
            output_format: Some("Write {{user}}'s next Action.".to_string()),
            allowed_modes: vec![NarratorMode::InteractiveFiction],
            is_default: true,
            preset_type: PresetType::Impersonate,
            ..PromptPreset::default()
        })
        .expect("test setup: save_preset must succeed for IF default impersonate preset");
}

pub fn configured_runner(recorder: Arc<LlmCallRecorder>) -> AgentRunner {
    runner_from_configs(&AgentConfig::defaults(), recorder)
}

pub fn configured_runner_without(recorder: Arc<LlmCallRecorder>, agent_type: &str) -> AgentRunner {
    let configs: Vec<AgentConfig> = AgentConfig::defaults()
        .into_iter()
        .filter(|config| config.agent_type != agent_type)
        .collect();
    runner_from_configs(&configs, recorder)
}

fn runner_from_configs(configs: &[AgentConfig], recorder: Arc<LlmCallRecorder>) -> AgentRunner {
    AgentRunner::from_configs(configs, recorder)
}

pub fn make_test_job_deps(
    storage: Arc<Storage>,
    recorder: Arc<LlmCallRecorder>,
    agent_runner: AgentRunner,
) -> JobDeps {
    seed_default_preset(&storage);
    JobDeps {
        story_memory_writer: Arc::new(StoryMemoryWriter::new(Arc::clone(&recorder))),
        narrator: Arc::new(Narrator::new(PromptAssembler, recorder)),
        agent_runner: Arc::new(agent_runner),
        storage,
        tasks: Arc::new(JobTasks::default()),
        pause: Arc::new(AutoplayPause::default()),
    }
}
