use std::str::FromStr;

use crate::domain::model::agent::Role;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::test_support::test_connection;
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::settings::{
    DEFAULT_MAX_TOKENS, AppSettings, LlmConnection, ModePresetRegistry, NarrativePerspective,
    NarrativeTense, NarratorMode, ReasoningEffort, RemoveConnectionError, TextCheckMode,
    TextCheckSettings,
};

#[test]
fn narrator_mode_default_is_novel() {
    assert_eq!(NarratorMode::default(), NarratorMode::Novel);
}

#[test]
fn narrator_mode_as_str_round_trips() {
    assert_eq!(NarratorMode::Novel.as_str(), "novel");
    assert_eq!(
        NarratorMode::InteractiveFiction.as_str(),
        "interactive_fiction"
    );
    assert_eq!(
        NarratorMode::from_str("novel").unwrap(),
        NarratorMode::Novel
    );
    assert_eq!(
        NarratorMode::from_str("interactive_fiction").unwrap(),
        NarratorMode::InteractiveFiction
    );
}

#[test]
fn narrator_mode_display_label_is_the_rendered_copy() {
    assert_eq!(NarratorMode::Novel.display_label(), "Novel");
    assert_eq!(
        NarratorMode::InteractiveFiction.display_label(),
        "Interactive Fiction"
    );
}

#[test]
fn narrator_mode_parse_or_default_falls_back_to_novel() {
    assert_eq!(NarratorMode::parse_or_default("bogus"), NarratorMode::Novel);
}

#[test]
fn narrative_perspective_as_str_round_trips() {
    assert_eq!(NarrativePerspective::Second.as_str(), "second");
    assert_eq!(NarrativePerspective::Third.as_str(), "third");
    assert_eq!(
        NarrativePerspective::from_str("second").unwrap(),
        NarrativePerspective::Second
    );
    assert_eq!(
        NarrativePerspective::from_str("third").unwrap(),
        NarrativePerspective::Third
    );
}

#[test]
fn narrative_tense_as_str_round_trips() {
    assert_eq!(NarrativeTense::Past.as_str(), "past");
    assert_eq!(NarrativeTense::Present.as_str(), "present");
    assert_eq!(
        NarrativeTense::from_str("past").unwrap(),
        NarrativeTense::Past
    );
    assert_eq!(
        NarrativeTense::from_str("present").unwrap(),
        NarrativeTense::Present
    );
}

#[test]
fn narrative_perspective_from_str_unknown_errors() {
    assert!(NarrativePerspective::from_str("first").is_err());
}

#[test]
fn narrative_tense_from_str_unknown_errors() {
    assert!(NarrativeTense::from_str("future").is_err());
}

#[test]
fn mode_preset_registry_default_points_each_mode_at_its_system_preset() {
    let settings = AppSettings::default();
    let novel = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::Novel);
    let if_mode = settings
        .mode_preset_registry
        .bundle_for(NarratorMode::InteractiveFiction);
    assert_eq!(novel.mode, NarratorMode::Novel);
    assert_eq!(if_mode.mode, NarratorMode::InteractiveFiction);
    assert_eq!(novel.system_prompt_preset_id, "system_default");
    assert_eq!(if_mode.system_prompt_preset_id, "system_if_default");
    assert_eq!(
        novel.quantifier_prompt_preset_id,
        if_mode.quantifier_prompt_preset_id
    );
    assert_eq!(
        novel.impersonate_prompt_preset_id,
        if_mode.impersonate_prompt_preset_id
    );
}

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
fn bundle_for_falls_back_to_constructed_defaults() {
    let empty = crate::domain::model::settings::ModePresetRegistry::default();
    let registry = crate::domain::model::settings::ModePresetRegistry(Vec::new());
    for mode in [NarratorMode::Novel, NarratorMode::InteractiveFiction] {
        assert_eq!(registry.bundle_for(mode), empty.bundle_for(mode));
    }

    let mut registry = crate::domain::model::settings::ModePresetRegistry(Vec::new());
    let mut novel = registry.bundle_for(NarratorMode::Novel);
    novel.system_prompt_preset_id = "custom_novel".to_string();
    registry.set_bundle(novel);

    assert_eq!(
        registry
            .bundle_for(NarratorMode::Novel)
            .system_prompt_preset_id,
        "custom_novel"
    );
    assert_eq!(
        registry
            .bundle_for(NarratorMode::InteractiveFiction)
            .system_prompt_preset_id,
        "system_if_default"
    );
}

#[test]
fn set_bundle_replaces_matching_mode_and_pushes_missing_mode() {
    use crate::domain::model::settings::ModePresetRegistry;

    let mut registry = ModePresetRegistry::default();
    let mut novel = registry.bundle_for(NarratorMode::Novel);
    novel.system_prompt_preset_id = "custom_novel".to_string();
    registry.set_bundle(novel);
    assert_eq!(registry.0.len(), 2, "replace keeps one entry per mode");

    registry.0.clear();
    let mut if_bundle = registry.bundle_for(NarratorMode::InteractiveFiction);
    if_bundle.system_prompt_preset_id = "custom_if".to_string();
    registry.set_bundle(if_bundle);
    assert_eq!(registry.0.len(), 1, "push adds the missing mode");
    assert_eq!(
        registry
            .bundle_for(NarratorMode::Novel)
            .system_prompt_preset_id,
        "system_default"
    );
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
        "text_check": {"mode": "Disabled", "enable_auto_check": true, "ignored_words": []},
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

#[test]
fn narration_connection_resolves_a_listed_id() {
    let settings = AppSettings::default();
    let conn = settings
        .connection_for(PresetType::System)
        .expect("default settings list their own narrator id");
    assert_eq!(conn.id, settings.narration_connection_id);
}

#[test]
fn narration_connection_errors_on_a_dangling_id() {
    let settings = AppSettings {
        narration_connection_id: "does-not-exist".into(),
        ..AppSettings::default()
    };

    let err = settings
        .connection_for(PresetType::System)
        .expect_err("a dangling id is a configuration fault");
    let msg = err.to_string();
    assert!(
        msg.contains("does-not-exist"),
        "error should name the missing id, got: {msg}"
    );
}

#[test]
fn quantifier_connection_resolves_a_listed_id() {
    let settings = AppSettings::default();
    let conn = settings
        .connection_for(PresetType::Quantifier)
        .expect("default settings list their own quantifier id");
    assert_eq!(conn.id, settings.quantifier_connection_id);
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
fn connection_for_gives_each_call_kind_its_own_slot() {
    let settings = settings_with_four_connections();
    let id_for = |preset_type| settings.connection_for(preset_type).expect("slot").id;

    assert_eq!(id_for(PresetType::System), "narration-conn");
    assert_eq!(id_for(PresetType::Impersonate), "impersonate-conn");
    assert_eq!(id_for(PresetType::Quantifier), "quantifier-conn");
    assert_eq!(id_for(PresetType::Options), "options-conn");
}

#[test]
fn connection_for_falls_back_to_narration_for_an_empty_optional_slot() {
    let settings = AppSettings {
        impersonate_connection_id: None,
        options_connection_id: None,
        ..settings_with_four_connections()
    };
    let id_for = |preset_type| settings.connection_for(preset_type).expect("slot").id;

    assert_eq!(id_for(PresetType::Impersonate), "narration-conn");
    assert_eq!(id_for(PresetType::Options), "narration-conn");
    assert_eq!(id_for(PresetType::Quantifier), "quantifier-conn");
}

#[test]
fn check_connection_slots_names_the_dangling_slot() {
    assert!(
        settings_with_four_connections()
            .check_connection_slots()
            .is_ok()
    );

    for (settings, dangling_id) in [
        (
            AppSettings {
                impersonate_connection_id: Some("impersonate-missing".into()),
                ..settings_with_four_connections()
            },
            "impersonate-missing",
        ),
        (
            AppSettings {
                options_connection_id: Some("options-missing".into()),
                ..settings_with_four_connections()
            },
            "options-missing",
        ),
    ] {
        let err = settings
            .check_connection_slots()
            .expect_err("a dangling optional slot fails the check");
        assert!(err.to_string().contains(dangling_id));
    }
}

#[test]
fn slot_field_names_the_field_of_each_slot() {
    assert_eq!(
        AppSettings::slot_field(PresetType::System),
        "narration_connection_id"
    );
    assert_eq!(
        AppSettings::slot_field(PresetType::Impersonate),
        "impersonate_connection_id"
    );
    assert_eq!(
        AppSettings::slot_field(PresetType::Quantifier),
        "quantifier_connection_id"
    );
    assert_eq!(
        AppSettings::slot_field(PresetType::Options),
        "options_connection_id"
    );
}

#[test]
fn clearing_a_deleted_connection_empties_only_the_slots_that_name_it() {
    let mut settings = AppSettings {
        options_connection_id: Some("impersonate-conn".into()),
        ..settings_with_four_connections()
    };

    settings
        .remove_connection("impersonate-conn")
        .expect("no required slot names it");
    assert_eq!(settings.impersonate_connection_id, None);
    assert_eq!(settings.options_connection_id, None);

    let mut settings = settings_with_four_connections();
    settings
        .remove_connection("options-conn")
        .expect("no required slot names it");
    assert_eq!(
        settings.impersonate_connection_id.as_deref(),
        Some("impersonate-conn")
    );
    assert_eq!(settings.options_connection_id, None);
}

#[test]
fn a_refused_removal_leaves_the_whole_settings_unchanged() {
    let mut settings = AppSettings {
        impersonate_connection_id: Some("narration-conn".into()),
        options_connection_id: Some("narration-conn".into()),
        ..settings_with_four_connections()
    };
    let before = settings.clone();

    let refusal = settings
        .remove_connection("narration-conn")
        .expect_err("the Narration slot requires this Connection");

    assert_eq!(refusal, RemoveConnectionError::InUse(vec![Role::Narrator]));
    assert_eq!(settings, before);
}

#[test]
fn a_refused_removal_names_every_role_that_requires_the_connection() {
    let mut settings = AppSettings {
        quantifier_connection_id: "narration-conn".into(),
        ..settings_with_four_connections()
    };

    let refusal = settings
        .remove_connection("narration-conn")
        .expect_err("two required slots name this Connection");

    assert_eq!(
        refusal,
        RemoveConnectionError::InUse(vec![Role::Narrator, Role::Quantifier])
    );
}

#[test]
fn a_removal_refuses_an_unknown_id_and_the_last_connection() {
    let mut settings = settings_with_four_connections();
    assert_eq!(
        settings.remove_connection("missing"),
        Err(RemoveConnectionError::NotFound)
    );

    let mut single = AppSettings {
        connections: vec![test_connection("only", LlmBackendType::Ollama)],
        narration_connection_id: "only".into(),
        quantifier_connection_id: "only".into(),
        impersonate_connection_id: None,
        options_connection_id: None,
        ..AppSettings::default()
    };
    assert_eq!(
        single.remove_connection("only"),
        Err(RemoveConnectionError::LastConnection)
    );
}

#[test]
fn an_empty_optional_slot_is_not_stored() {
    let settings = AppSettings {
        impersonate_connection_id: None,
        options_connection_id: None,
        ..settings_with_four_connections()
    };

    let json = serde_json::to_value(&settings).expect("serialize");
    assert!(json.get("impersonate_connection_id").is_none());
    assert!(json.get("options_connection_id").is_none());
    let restored: AppSettings = serde_json::from_value(json).expect("deserialize");
    assert_eq!(restored.impersonate_connection_id, None);
}

#[test]
fn quantifier_connection_errors_on_a_dangling_id() {
    let settings = AppSettings {
        quantifier_connection_id: "also-missing".into(),
        ..AppSettings::default()
    };

    let err = settings
        .connection_for(PresetType::Quantifier)
        .expect_err("a dangling id is a configuration fault");
    assert!(err.to_string().contains("also-missing"));
}

#[test]
fn text_check_effective_auto_check_drops_disabled_mode() {
    let settings = TextCheckSettings {
        mode: TextCheckMode::Disabled,
        enable_auto_check: true,
        ignored_words: Vec::new(),
    };
    assert!(!settings.effective_enable_auto_check());
}

#[test]
fn text_check_effective_auto_check_keeps_an_enabled_mode() {
    let settings = TextCheckSettings {
        mode: TextCheckMode::Spell,
        enable_auto_check: true,
        ignored_words: Vec::new(),
    };
    assert!(settings.effective_enable_auto_check());
}

#[test]
fn text_check_set_mode_and_auto_check_normalises_the_pair() {
    let mut settings = TextCheckSettings::default();

    settings.set_mode_and_auto_check(TextCheckMode::Disabled, true);
    assert!(!settings.enable_auto_check);

    settings.set_mode_and_auto_check(TextCheckMode::Grammar, true);
    assert!(settings.enable_auto_check);
}

#[test]
fn active_preset_id_reads_the_slot_for_its_type_and_mode() {
    use crate::domain::model::prompt_preset::PresetType;

    let mut settings = AppSettings::default();
    settings.set_active_preset(PresetType::System, NarratorMode::Novel, "sys_n".into());
    settings.set_active_preset(
        PresetType::System,
        NarratorMode::InteractiveFiction,
        "sys_if".into(),
    );
    settings.set_active_preset(PresetType::Quantifier, NarratorMode::Novel, "quant".into());
    settings.set_active_preset(
        PresetType::Impersonate,
        NarratorMode::InteractiveFiction,
        "imp_if".into(),
    );

    assert_eq!(
        settings.active_preset_id(PresetType::System, NarratorMode::Novel),
        "sys_n"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::System, NarratorMode::InteractiveFiction),
        "sys_if"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::Quantifier, NarratorMode::Novel),
        "quant"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::Impersonate, NarratorMode::InteractiveFiction),
        "imp_if"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::Quantifier, NarratorMode::InteractiveFiction),
        "quantifier_default",
        "an untouched slot keeps its per-mode default"
    );
}

#[test]
fn set_active_preset_touches_only_its_own_slot() {
    use crate::domain::model::prompt_preset::PresetType;

    let mut settings = AppSettings::default();
    settings.set_active_preset(
        PresetType::Quantifier,
        NarratorMode::InteractiveFiction,
        "new_q".into(),
    );

    assert_eq!(
        settings.active_preset_id(PresetType::Quantifier, NarratorMode::InteractiveFiction),
        "new_q"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::Quantifier, NarratorMode::Novel),
        "quantifier_default"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::System, NarratorMode::Novel),
        "system_default"
    );
}

#[test]
fn options_slot_ignores_the_narrator_mode() {
    use crate::domain::model::prompt_preset::PresetType;

    let mut settings = AppSettings::default();
    settings.set_active_preset(PresetType::Options, NarratorMode::Novel, "opt".into());

    assert_eq!(
        settings.active_preset_id(PresetType::Options, NarratorMode::Novel),
        "opt"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::Options, NarratorMode::InteractiveFiction),
        "opt",
        "an Options preset serves both modes from the one settings slot"
    );
    assert_eq!(settings.active_options_prompt_preset_id, "opt");
}

#[test]
fn active_preset_id_falls_back_when_the_mode_has_no_bundle() {
    use crate::domain::model::prompt_preset::PresetType;

    let settings = AppSettings {
        mode_preset_registry: ModePresetRegistry(Vec::new()),
        active_options_prompt_preset_id: "opt_custom".into(),
        ..AppSettings::default()
    };

    assert_eq!(
        settings.active_preset_id(PresetType::System, NarratorMode::InteractiveFiction),
        "system_if_default"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::Impersonate, NarratorMode::Novel),
        "impersonate_default"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::Options, NarratorMode::Novel),
        "opt_custom",
        "the Options slot never consults the mode registry"
    );
}

#[test]
fn set_active_preset_adds_a_bundle_for_an_absent_mode() {
    use crate::domain::model::prompt_preset::PresetType;

    let mut settings = AppSettings::default();
    settings.mode_preset_registry.0.clear();
    settings.set_active_preset(PresetType::System, NarratorMode::Novel, "sys_n".into());

    assert_eq!(settings.mode_preset_registry.0.len(), 1);
    assert_eq!(
        settings.active_preset_id(PresetType::System, NarratorMode::Novel),
        "sys_n"
    );
    assert_eq!(
        settings.active_preset_id(PresetType::System, NarratorMode::InteractiveFiction),
        "system_if_default",
        "the other mode still falls back to its own default"
    );
}

#[test]
fn connection_resolve_api_key() {
    let conn = LlmConnection {
        name: "Test".into(),
        model: "model".into(),
        api_key: Some("direct-key".into()),
        ..test_connection("test", LlmBackendType::OpenRouter)
    };
    assert_eq!(
        conn.resolve_api_key_with(|_| None),
        Some("direct-key".into())
    );

    let conn_no_key = LlmConnection {
        api_key: None,
        ..conn
    };
    let env = |name: &str| (name == "OPENROUTER_API_KEY").then(|| "env-key".to_string());
    assert_eq!(
        conn_no_key.resolve_api_key_with(env),
        Some("env-key".into()),
        "the provider's environment fallback answers when the connection holds no key"
    );
    assert_eq!(conn_no_key.resolve_api_key_with(|_| None), None);
}

#[test]
fn resolve_api_key_blank_counts_as_absent() {
    let base = LlmConnection {
        name: "Blank".into(),
        model: "model".into(),
        api_key: Some(String::new()),
        ..test_connection("blank", LlmBackendType::OpenRouter)
    };
    let env = |_: &str| Some("env-key".to_string());
    for blank in ["", "   ", "\t"] {
        let conn = LlmConnection {
            api_key: Some(blank.to_string()),
            ..base.clone()
        };
        assert_eq!(
            conn.resolve_api_key_with(env),
            Some("env-key".into()),
            "blank stored key {blank:?} must not shadow the environment fallback"
        );
    }
    let conn = LlmConnection {
        api_key: None,
        ..base.clone()
    };
    assert_eq!(
        conn.resolve_api_key_with(|_| Some("   ".to_string())),
        None,
        "a blank environment value is not a key"
    );
    assert_eq!(conn.resolve_api_key_with(|_| None), None);
}

#[test]
fn opencode_go_connection_falls_back_to_its_own_env_var() {
    let keyless = LlmConnection::new("go-1", "Go", LlmBackendType::OpenCodeGo);
    let lookup = |name: &str| (name == "OPENCODE_GO_API_KEY").then(|| "go-env-key".to_string());

    assert_eq!(
        keyless.resolve_api_key_with(lookup),
        Some("go-env-key".to_string())
    );
    let keyed = LlmConnection {
        api_key: Some("go-stored-key".into()),
        ..keyless
    };
    assert_eq!(
        keyed.resolve_api_key_with(lookup),
        Some("go-stored-key".to_string()),
        "a stored key wins over the environment"
    );
}

#[test]
fn check_api_key_available() {
    let keyless = LlmConnection::new("or-1", "Narrator", LlmBackendType::OpenRouter);

    let error = keyless
        .check_api_key_available_with(|_| None)
        .expect_err("a keyless OpenRouter connection cannot call");
    let message = error.to_string();
    assert!(
        message.contains("Narrator"),
        "the error must name the connection, got: {message}"
    );
    assert!(
        message.contains("OPENROUTER_API_KEY"),
        "the error must name the environment fallback, got: {message}"
    );

    let keyed = LlmConnection {
        api_key: Some("sk-or-test".into()),
        ..keyless.clone()
    };
    assert!(keyed.check_api_key_available_with(|_| None).is_ok());
    assert!(
        keyless
            .check_api_key_available_with(|_| Some("env-key".to_string()))
            .is_ok(),
        "the environment fallback satisfies the check"
    );

    for provider in [LlmBackendType::Ollama, LlmBackendType::Mock] {
        let conn = LlmConnection::new("keyless", "Keyless", provider);
        assert!(
            conn.check_api_key_available_with(|_| None).is_ok(),
            "{provider:?} needs no API key"
        );
    }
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

#[test]
fn connection_resolve_max_context_tokens_defaults() {
    assert_eq!(
        LlmConnection::new("t", "T", LlmBackendType::Ollama).resolve_max_context_tokens(),
        8192
    );
    assert_eq!(
        LlmConnection::new("t", "T", LlmBackendType::OpenRouter).resolve_max_context_tokens(),
        32768
    );
    assert_eq!(
        LlmConnection::new("t", "T", LlmBackendType::Mock).resolve_max_context_tokens(),
        4096
    );
}

#[test]
fn connection_resolve_max_context_tokens_override() {
    let mut conn = LlmConnection::new("t", "T", LlmBackendType::Ollama);
    conn.max_context_tokens = Some(16384);
    assert_eq!(conn.resolve_max_context_tokens(), 16384);

    conn.max_context_tokens = Some(2048);
    assert_eq!(conn.resolve_max_context_tokens(), 2048);
}

#[test]
fn connection_resolve_max_history_tokens_defaults_and_overrides() {
    let mut conn = LlmConnection::new("t", "T", LlmBackendType::Ollama);
    assert_eq!(conn.resolve_max_history_tokens(), 65536);

    conn.max_history_tokens = Some(16000);
    assert_eq!(conn.resolve_max_history_tokens(), 16000);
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
fn reasoning_effort_from_str_unknown_errors() {
    assert!(ReasoningEffort::from_str("turbo").is_err());
    assert!(ReasoningEffort::from_str("").is_err());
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
fn connection_json_with_unknown_reasoning_effort_fails() {
    let json =
        r#"{"id":"c","name":"c","provider":"OpenRouter","model":"m","reasoning_effort":"turbo"}"#;
    assert!(serde_json::from_str::<LlmConnection>(json).is_err());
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
fn seed_settings_turn_reasoning_off_for_every_deepseek_flash() {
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
        assert_eq!(connection.reasoning_effort, Some(ReasoningEffort::Off));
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
    assert_eq!(connection.max_tokens_ceiling, Some(512));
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

fn connection_with_ceiling(ceiling: Option<u32>) -> LlmConnection {
    LlmConnection {
        max_tokens_ceiling: ceiling,
        ..LlmConnection::new("c", "C", LlmBackendType::Ollama)
    }
}

#[test]
fn max_tokens_for_uses_the_preset_value_below_the_ceiling() {
    assert_eq!(
        connection_with_ceiling(Some(4096)).max_tokens_for(Some(900)),
        900
    );
}

#[test]
fn max_tokens_for_lowers_a_preset_value_above_the_ceiling() {
    assert_eq!(
        connection_with_ceiling(Some(512)).max_tokens_for(Some(900)),
        512
    );
}

#[test]
fn max_tokens_for_uses_the_default_when_the_preset_sets_none() {
    assert_eq!(
        connection_with_ceiling(Some(4096)).max_tokens_for(None),
        DEFAULT_MAX_TOKENS
    );
}

#[test]
fn max_tokens_for_lowers_the_default_to_a_small_ceiling() {
    assert_eq!(connection_with_ceiling(Some(100)).max_tokens_for(None), 100);
}

#[test]
fn max_tokens_for_without_a_ceiling_sends_the_preset_value_or_the_default() {
    let connection = connection_with_ceiling(None);

    assert_eq!(connection.max_tokens_for(Some(9000)), 9000);
    assert_eq!(connection.max_tokens_for(None), DEFAULT_MAX_TOKENS);
}

#[test]
fn a_stored_text_check_without_the_auto_check_flag_reads_it_as_on() {
    let stored: TextCheckSettings = serde_json::from_str(r#"{"mode":"Spell"}"#)
        .expect("a text check row without the flag must parse");

    assert!(stored.enable_auto_check);
    assert!(stored.effective_enable_auto_check());
}

#[test]
fn a_new_install_text_check_has_auto_check_on() {
    let fresh = TextCheckSettings::default();

    assert!(fresh.enable_auto_check);
}

#[test]
fn a_stored_bundle_without_its_slots_reads_the_default_preset_ids() {
    use crate::domain::model::settings::ModePresetBundle;

    let stored: ModePresetBundle = serde_json::from_str(r#"{"mode":"novel"}"#)
        .expect("a bundle row with only its mode must parse");

    assert_eq!(stored.mode, NarratorMode::Novel);
    assert_eq!(stored.system_prompt_preset_id, "system_default");
    assert_eq!(stored.quantifier_prompt_preset_id, "quantifier_default");
    assert_eq!(stored.impersonate_prompt_preset_id, "impersonate_default");
}

#[test]
fn the_registry_refuses_to_lose_a_preset_that_any_one_slot_names() {
    use crate::domain::model::settings::ModePresetBundle;

    let bundle = |slot: PresetType| {
        let mut bundle = ModePresetBundle {
            mode: NarratorMode::Novel,
            system_prompt_preset_id: "sys".into(),
            quantifier_prompt_preset_id: "quant".into(),
            impersonate_prompt_preset_id: "imp".into(),
        };
        *bundle.slot_mut(slot).expect("a mode slot") = "named".into();
        bundle
    };

    for slot in [
        PresetType::System,
        PresetType::Quantifier,
        PresetType::Impersonate,
    ] {
        let registry = ModePresetRegistry(vec![bundle(slot)]);
        assert!(
            registry.references("named"),
            "a preset named only by the {slot:?} slot is a mode default"
        );
        assert!(!registry.references("unnamed"));
    }
}
