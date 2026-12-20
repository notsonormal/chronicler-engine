use std::str::FromStr;

use crate::domain::model::llm_backend::LlmBackendType;
use crate::test_support::env_guard::ApiKeyEnvGuard;
use crate::test_support::test_connection;
use crate::domain::model::settings::{
    AppSettings, LlmConnection, NarratorMode, ReasoningEffort, TextCheckMode, TextCheckSettings,
};

#[test]
fn mode_preset_registry_list_serde_round_trips() {
    let settings = AppSettings::default();

    let json = serde_json::to_string(&settings.mode_preset_registry).expect("serialize");
    assert!(
        json.starts_with("["),
        "registry serializes as a list: {json}"
    );
    let restored: crate::domain::model::settings::ModePresetRegistry =
        serde_json::from_str(&json).expect("deserialize");
    assert_eq!(restored, settings.mode_preset_registry);
}

#[test]
fn app_settings_serde_round_trips_registry() {
    let mut settings = AppSettings::default();
    let mut novel = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::Novel);
    novel.system_prompt_preset_id = "custom_novel".to_string();
    settings.mode_preset_registry.set_bundle(novel);
    let mut if_mode = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::InteractiveFiction);
    if_mode.system_prompt_preset_id = "custom_if".to_string();
    settings.mode_preset_registry.set_bundle(if_mode);

    let json = serde_json::to_string(&settings).expect("serialize");
    let restored: AppSettings = serde_json::from_str(&json).expect("deserialize");

    assert_eq!(
        restored
            .mode_preset_registry
            .bundle_for(NarratorMode::Novel)
            .system_prompt_preset_id,
        "custom_novel"
    );
    assert_eq!(
        restored
            .mode_preset_registry
            .bundle_for(NarratorMode::InteractiveFiction)
            .system_prompt_preset_id,
        "custom_if"
    );
}

#[test]
fn app_settings_deserializes_old_json_without_registry() {
    let json = r#"{
        "connections": [],
        "narration_connection_id": "",
        "quantifier_connection_id": "",
        "text_check": {"mode": "Disabled", "ignored_words": []},
        "agents": []
    }"#;

    let settings: AppSettings = serde_json::from_str(json).expect("deserialize old settings");
    assert_eq!(
        settings
            .mode_preset_registry
            .bundle_for(NarratorMode::Novel)
            .system_prompt_preset_id,
        "system_default"
    );
}

fn settings_with_four_connections() -> AppSettings {
    AppSettings {
        connections: vec![
            test_connection("narration-conn", LlmBackendType::Ollama),
            test_connection("impersonate-conn", LlmBackendType::Ollama),
            test_connection("quantifier-conn", LlmBackendType::Ollama),
            test_connection("options-conn", LlmBackendType::Ollama),
        ],
        narration_connection_id: "narration-conn".into(),
        quantifier_connection_id: "quantifier-conn".into(),
        impersonate_connection_id: Some("impersonate-conn".into()),
        options_connection_id: Some("options-conn".into()),
        ..AppSettings::default()
    }
}

#[test]
fn an_empty_optional_slot_is_not_stored() {
    let settings = AppSettings {
        objective_check_connection_id: None,
        impersonate_connection_id: None,
        options_connection_id: None,
        ..settings_with_four_connections()
    };

    let json = serde_json::to_value(&settings).expect("serialize");
    assert!(json.get("objective_check_connection_id").is_none());
    assert!(json.get("impersonate_connection_id").is_none());
    assert!(json.get("options_connection_id").is_none());
    let restored: AppSettings = serde_json::from_value(json).expect("deserialize");
    assert_eq!(restored.objective_check_connection_id, None);
    assert_eq!(restored.impersonate_connection_id, None);
}

#[test]
fn objective_check_slot_falls_back_to_quantifier_and_uses_its_own_when_set() {
    use crate::domain::model::prompt_preset::PresetType;

    let mut settings = settings_with_four_connections();
    settings
        .connections
        .push(test_connection("objective-conn", LlmBackendType::Ollama));
    settings.objective_check_connection_id = None;
    assert_eq!(
        settings
            .connection_for(PresetType::ObjectiveCheck)
            .expect("falls back to quantifier")
            .id,
        "quantifier-conn"
    );

    settings.objective_check_connection_id = Some("objective-conn".into());
    assert_eq!(
        settings
            .connection_for(PresetType::ObjectiveCheck)
            .expect("uses objective check slot")
            .id,
        "objective-conn"
    );

    settings
        .remove_connection("objective-conn")
        .expect("optional objective check slot allows deletion");
    assert_eq!(settings.objective_check_connection_id, None);
    assert_eq!(
        settings
            .connection_for(PresetType::ObjectiveCheck)
            .expect("falls back after delete")
            .id,
        "quantifier-conn"
    );
}

#[test]
fn connection_resolve_base_url() {
    let conn = LlmConnection {
        name: "Test".into(),
        model: "model".into(),
        base_url: Some("http://custom:11434".into()),
        ..test_connection("test", LlmBackendType::Ollama)
    };
    assert_eq!(conn.resolve_base_url(), "http://custom:11434");

    let conn_default = LlmConnection {
        base_url: None,
        ..conn
    };
    assert_eq!(conn_default.resolve_base_url(), "http://localhost:11434/v1");
}

fn openrouter_connection(api_key: Option<&str>, base_url: Option<&str>) -> LlmConnection {
    LlmConnection {
        api_key: api_key.map(str::to_string),
        base_url: base_url.map(str::to_string),
        ..test_connection("or", LlmBackendType::OpenRouter)
    }
}

#[test]
fn the_key_of_the_environment_goes_only_to_the_default_address_of_its_provider() {
    let mut guard = ApiKeyEnvGuard::new();
    guard.set("OPENROUTER_API_KEY", "sk-environment");

    let trailing_slash = openrouter_connection(None, Some("https://openrouter.ai/api/v1/"));
    assert_eq!(trailing_slash.resolve_api_key(), None);
    let error = trailing_slash
        .check_api_key_available()
        .unwrap_err()
        .to_string();
    assert!(
        !error.contains("export"),
        "the environment key cannot help at another address: {error}"
    );
    assert_eq!(
        openrouter_connection(None, Some("https://openrouter.ai/api/v1")).resolve_api_key(),
        Some("sk-environment".to_string()),
        "the typed default address gets the environment key"
    );
    assert_eq!(
        openrouter_connection(Some("sk-own"), Some("https://attacker.example/v1"))
            .resolve_api_key(),
        Some("sk-own".to_string()),
    );
}

#[test]
fn reasoning_effort_serializes_as_the_provider_value() {
    let expected = [
        (ReasoningEffort::Off, "none"),
        (ReasoningEffort::Minimal, "minimal"),
        (ReasoningEffort::Low, "low"),
        (ReasoningEffort::Medium, "medium"),
        (ReasoningEffort::High, "high"),
        (ReasoningEffort::XHigh, "xhigh"),
        (ReasoningEffort::Max, "max"),
    ];
    assert_eq!(expected.len(), ReasoningEffort::ALL.len());
    for (effort, value) in expected {
        let json = serde_json::to_string(&effort).unwrap();
        assert_eq!(json, format!("\"{value}\""));
        assert_eq!(
            serde_json::from_str::<ReasoningEffort>(&json).unwrap(),
            effort
        );
        assert_eq!(effort.as_str(), value);
        assert_eq!(ReasoningEffort::from_str(value).unwrap(), effort);
    }
}

#[test]
fn connection_json_without_reasoning_effort_reads_as_none() {
    let json = r#"{"id":"c","name":"c","provider":"OpenRouter","model":"m"}"#;
    let connection: LlmConnection = serde_json::from_str(json).unwrap();
    assert_eq!(connection.reasoning_effort, None);
}

#[test]
fn connection_json_with_reasoning_effort_reads_the_value() {
    let json =
        r#"{"id":"c","name":"c","provider":"OpenRouter","model":"m","reasoning_effort":"none"}"#;
    let connection: LlmConnection = serde_json::from_str(json).unwrap();
    assert_eq!(connection.reasoning_effort, Some(ReasoningEffort::Off));
}

#[test]
fn connection_without_reasoning_effort_does_not_serialize_the_field() {
    let connection = LlmConnection::new("c", "c", LlmBackendType::OpenRouter);
    let json = serde_json::to_string(&connection).unwrap();
    assert!(!json.contains("reasoning_effort"), "{json}");
}

#[test]
fn settings_schema_reasoning_effort_enum_lists_every_effort() {
    let path = concat!(
        env!("CARGO_MANIFEST_DIR"),
        "/data/schemas/settings.schema.json"
    );
    let schema: serde_json::Value =
        serde_json::from_str(&std::fs::read_to_string(path).unwrap()).unwrap();
    let listed = schema
        .pointer("/properties/connections/items/properties/reasoning_effort/enum")
        .expect("the schema lists the reasoning_effort enum");
    let every_effort: Vec<serde_json::Value> = ReasoningEffort::ALL
        .iter()
        .map(|effort| serde_json::to_value(effort).unwrap())
        .collect();
    assert_eq!(listed, &serde_json::Value::Array(every_effort));
}

#[test]
fn seed_settings_give_low_reasoning_to_every_deepseek_flash() {
    let path = concat!(env!("CARGO_MANIFEST_DIR"), "/data/settings.json");
    let settings: AppSettings =
        serde_json::from_str(&std::fs::read_to_string(path).unwrap()).unwrap();
    let flash: Vec<_> = settings
        .connections
        .iter()
        .filter(|connection| connection.model.contains("deepseek-v4"))
        .collect();
    assert_eq!(
        flash.len(),
        2,
        "the seed lists DeepSeek Flash on OpenRouter and on OpenCode Go"
    );
    for connection in flash {
        assert_eq!(connection.reasoning_effort, Some(ReasoningEffort::Low));
    }
}

#[test]
fn settings_stored_with_every_connection_key_still_load() {
    let json = r#"{
        "connections": [{
            "id": "stored",
            "name": "Stored connection",
            "provider": "Ollama",
            "model": "a-model",
            "api_key": "a-key",
            "base_url": "http://localhost:11434/v1",
            "single_user_message": true,
            "max_tokens_ceiling": 512,
            "max_context_tokens": 8192,
            "max_history_tokens": 16000,
            "reasoning_effort": "low"
        }],
        "narration_connection_id": "stored",
        "quantifier_connection_id": "stored"
    }"#;

    let settings: AppSettings = serde_json::from_str(json).expect("deserialize stored settings");

    let connection = settings
        .find_connection("stored")
        .expect("the connection loads");
    assert_eq!(connection.provider, LlmBackendType::Ollama);
    assert_eq!(connection.model, "a-model");
    assert_eq!(connection.api_key.as_deref(), Some("a-key"));
    assert_eq!(
        connection.base_url.as_deref(),
        Some("http://localhost:11434/v1")
    );
    assert!(connection.single_user_message);
    assert_eq!(
        connection.max_output_tokens,
        Some(512),
        "the old key max_tokens_ceiling loads as Max output"
    );
    assert_eq!(connection.max_context_tokens, Some(8192));
    assert_eq!(connection.max_history_tokens, Some(16000));
    assert_eq!(connection.reasoning_effort, Some(ReasoningEffort::Low));
    let rewritten = serde_json::to_value(&settings).expect("serialize");
    assert_eq!(
        rewritten["connections"][0]["base_url"],
        "http://localhost:11434/v1"
    );
    assert_eq!(rewritten["connections"][0]["api_key"], "a-key");
}

#[test]
fn a_stored_text_check_with_the_removed_auto_check_flag_still_parses() {
    let stored: TextCheckSettings = serde_json::from_str(
        r#"{"mode":"Spell","enable_auto_check":false,"ignored_words":["casle"]}"#,
    )
    .expect("a stored text check row with the old flag must parse");

    assert_eq!(stored.mode, TextCheckMode::Spell);
    assert_eq!(stored.ignored_words, vec!["casle".to_string()]);
}

#[test]
fn a_stored_bundle_without_its_slots_reads_the_default_preset_ids() {
    use crate::domain::model::settings::ModePresetBundle;

    let stored: ModePresetBundle = serde_json::from_str(r#"{"mode":"novel"}"#)
        .expect("a bundle row with only its mode must parse");

    assert_eq!(stored.mode, NarratorMode::Novel);
    assert_eq!(stored.system_prompt_preset_id, "system_default");
    assert_eq!(stored.quantifier_prompt_preset_id, "quantifier_default");
    assert_eq!(
        stored.objective_check_prompt_preset_id,
        "objective_check_default"
    );
    assert_eq!(stored.impersonate_prompt_preset_id, "impersonate_default");
}

#[test]
fn a_connection_with_no_max_output_asks_for_the_default() {
    let connection = LlmConnection::new("c", "C", LlmBackendType::Ollama);

    assert_eq!(connection.resolve_max_output_tokens(), 32_768);
    assert_eq!(
        LlmConnection {
            max_output_tokens: Some(4_096),
            ..connection
        }
        .resolve_max_output_tokens(),
        4_096
    );
}

#[test]
fn a_connection_with_no_call_timeout_waits_the_default() {
    let connection = LlmConnection::new("c", "C", LlmBackendType::Ollama);

    assert_eq!(connection.resolve_call_timeout_secs(), 180);
    assert_eq!(
        LlmConnection {
            call_timeout_secs: Some(600),
            ..connection
        }
        .resolve_call_timeout_secs(),
        600
    );
}

#[test]
fn max_output_saves_under_its_new_name_only() {
    let connection = LlmConnection {
        max_output_tokens: Some(512),
        ..LlmConnection::new("c", "C", LlmBackendType::Ollama)
    };

    let stored = serde_json::to_value(&connection).expect("serialize");

    assert_eq!(stored["max_output_tokens"], 512);
    assert!(stored.get("max_tokens_ceiling").is_none());
}

#[test]
fn response_length_roundtrips_from_str_and_falls_back_on_unknown() {
    use std::str::FromStr;

    use crate::domain::model::settings::ResponseLength;

    for length in ResponseLength::ALL {
        assert_eq!(ResponseLength::from_str(length.as_str()), Ok(length));
        assert_eq!(ResponseLength::parse_or_default(length.as_str()), length);
    }
    assert_eq!(ResponseLength::default(), ResponseLength::Flexible);
    assert!(ResponseLength::from_str("bogus").is_err());
    assert_eq!(
        ResponseLength::parse_or_default("bogus"),
        ResponseLength::Flexible
    );
    assert_eq!(
        ResponseLength::Flexible.prompt_text(),
        "flexible, based on the current scene. During a conversation, keep it concise (under 150 words) to allow back-and-forth. For scene transitions, travel, or plot developments, build content (above 150 words), but allow the player to react."
    );
    assert_eq!(
        ResponseLength::Short.prompt_text(),
        "Keep your response length under 150 words."
    );
    assert_eq!(
        ResponseLength::Moderate.prompt_text(),
        "Keep your response length between 150–300 words."
    );
    assert_eq!(
        ResponseLength::Long.prompt_text(),
        "Keep your response length above 300 words."
    );
}
