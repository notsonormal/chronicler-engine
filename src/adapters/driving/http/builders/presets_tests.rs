use crate::adapters::driving::http::builders::presets::preset_card_html;
use crate::domain::model::prompt_preset::{ModeTaggedPresetType, PromptPreset};
use crate::domain::model::settings::{AppSettings, NarratorMode};

fn settings_with_active_system(novel: &str, interactive_fiction: &str) -> AppSettings {
    let mut settings = AppSettings::default();
    settings.set_active_preset(
        ModeTaggedPresetType::System,
        NarratorMode::Novel,
        novel.into(),
    );
    settings.set_active_preset(
        ModeTaggedPresetType::System,
        NarratorMode::InteractiveFiction,
        interactive_fiction.into(),
    );
    settings
}

fn inactive_system_slots() -> AppSettings {
    settings_with_active_system("", "")
}

#[test]
fn test_preset_card_html_preview_drops_punctuation_before_the_ellipsis() {
    let preset = PromptPreset {
        id: "test".into(),
        name: "Test".into(),
        instructions: Some(format!(
            "{} intelligence. and then more words follow",
            "filler".repeat(17)
        )),
        ..Default::default()
    };
    let html = preset_card_html(&preset, &inactive_system_slots());
    assert!(
        html.contains(&format!("{} intelligence…", "filler".repeat(17))),
        "a cut preview must not end on punctuation before its ellipsis: {html}"
    );
    assert!(
        !html.contains(".…"),
        "the ellipsis must not follow a full stop: {html}"
    );
}
