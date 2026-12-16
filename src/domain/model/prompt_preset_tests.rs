use crate::domain::model::prompt_preset::{PresetType, PromptPreset};

#[test]
fn test_prompt_preset_deserialization_from_json() {
    let json = r#"{"id":"preset-1","name":"Default","role":"System prompt.","instructions":"Be descriptive.","is_default":true,"preset_type":"System"}"#;
    let preset: PromptPreset = serde_json::from_str(json).unwrap();

    assert_eq!(preset.id, "preset-1");
    assert_eq!(preset.name, "Default");
    assert_eq!(preset.role, Some("System prompt.".into()));
    assert_eq!(preset.instructions, Some("Be descriptive.".into()));
    assert!(preset.is_default);
}

#[test]
fn test_assemble_prompt_text_with_all_sections() {
    let preset = PromptPreset {
        id: "test".into(),
        name: "Test".into(),
        role: Some("You are a narrator.".into()),
        instructions: Some("Be descriptive.".into()),
        writing_style: Some("Past tense.".into()),
        output_format: Some("No GPTisms.".into()),
        ..Default::default()
    };

    let result = preset.assemble_text(&["Rule 1".into()], None);

    assert!(result.contains("<role>"));
    assert!(result.contains("You are a narrator."));
    assert!(result.contains("<instructions>"));
    assert!(result.contains("Be descriptive."));
    assert!(result.contains("<writing_style>"));
    assert!(result.contains("Past tense."));
    assert!(result.contains("<global_rules>"));
    assert!(result.contains("- Rule 1"));
    assert!(result.contains("<output_format>"));
    assert!(result.contains("No GPTisms."));
}

#[test]
fn serde_missing_allowed_modes_defaults_to_all_modes() {
    use crate::domain::model::settings::NarratorMode;

    let json = r#"{"id":"p","name":"P","is_default":false,"preset_type":"System"}"#;
    let preset: PromptPreset = serde_json::from_str(json).unwrap();
    assert_eq!(
        preset.allowed_modes,
        vec![NarratorMode::Novel, NarratorMode::InteractiveFiction]
    );
}

fn options_preset() -> PromptPreset {
    PromptPreset {
        id: "options-preset".into(),
        preset_type: PresetType::Options,
        ..Default::default()
    }
}

#[test]
fn validate_refuses_each_engine_key_in_the_free_object_and_names_it() {
    for key in ["model", "messages", "stream", "max_tokens"] {
        let mut preset = PromptPreset {
            id: "bad".into(),
            ..Default::default()
        };
        preset
            .parameters
            .custom
            .insert(key.into(), serde_json::json!(1));

        let error = preset.validate().unwrap_err().to_string();

        assert!(error.contains(&format!("`{key}`")), "{error}");
    }
}

#[test]
fn validate_refuses_a_sampler_with_its_own_field_in_the_free_object_and_names_it() {
    for key in ["temperature", "top_p"] {
        let mut preset = PromptPreset {
            id: "bad".into(),
            ..Default::default()
        };
        preset
            .parameters
            .custom
            .insert(key.into(), serde_json::json!(0.5));

        let error = preset.validate().unwrap_err().to_string();

        assert!(error.contains(&format!("`{key}`")), "{error}");
    }
}

#[test]
fn validate_refuses_an_option_count_of_zero() {
    let mut preset = options_preset();
    preset.option_count = Some(0);

    assert!(preset.validate().is_err());
}

#[test]
fn serde_missing_parameters_and_option_count_default_to_unset() {
    let json = r#"{"id":"p","name":"P","is_default":false,"preset_type":"Options"}"#;
    let preset: PromptPreset = serde_json::from_str(json).unwrap();

    assert_eq!(preset.parameters, Default::default());
    assert_eq!(preset.option_count, None);
    assert_eq!(preset.response_length, None);
}

#[test]
fn validate_refuses_response_length_on_non_system_presets() {
    use crate::domain::model::settings::ResponseLength;

    for preset_type in [
        PresetType::Quantifier,
        PresetType::Impersonate,
        PresetType::Options,
    ] {
        let preset = PromptPreset {
            id: "non-system".into(),
            preset_type,
            response_length: Some(ResponseLength::Short),
            ..Default::default()
        };

        let error = preset.validate().unwrap_err().to_string();
        assert!(
            error.contains("not a System preset"),
            "{preset_type:?}: {error}"
        );
    }

    let valid = PromptPreset {
        id: "system".into(),
        preset_type: PresetType::System,
        response_length: Some(ResponseLength::Short),
        ..Default::default()
    };
    assert!(valid.validate().is_ok());
}

#[test]
fn default_max_tokens_leaves_reasoning_room_for_each_preset_type() {
    use crate::domain::model::settings::{DEFAULT_AGENT_MAX_TOKENS, DEFAULT_MAX_TOKENS};

    assert_eq!(DEFAULT_MAX_TOKENS, 6_144);
    assert_eq!(PresetType::System.default_max_tokens(), DEFAULT_MAX_TOKENS);
    assert_eq!(
        PresetType::Impersonate.default_max_tokens(),
        DEFAULT_MAX_TOKENS
    );
    assert_eq!(
        PresetType::Quantifier.default_max_tokens(),
        DEFAULT_AGENT_MAX_TOKENS
    );
    assert_eq!(
        PresetType::Options.default_max_tokens(),
        DEFAULT_AGENT_MAX_TOKENS
    );
}
