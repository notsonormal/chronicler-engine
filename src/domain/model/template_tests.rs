use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::template::TemplateVars;

#[test]
fn render_option_count_survives_preset_seed_render() {
    let content = include_str!("../../../data/prompt_presets/options/default.json");
    let preset: PromptPreset = serde_json::from_str(content).expect("options seed should parse");
    let instructions = preset.instructions.expect("options seed has instructions");

    let rendered = TemplateVars::new("Julian").render(&instructions);
    assert!(
        !rendered.contains("{{option_count}}"),
        "{{option_count}} must substitute in the options seed"
    );
    assert!(rendered.contains("3 brief distinct single-sentence suggestions"));
}

fn make_vars(perspective: &str, tense: &str) -> TemplateVars {
    let mut vars = TemplateVars::new("Julian");
    vars.narrative_perspective = perspective.to_string();
    vars.narrative_tense = tense.to_string();
    vars
}

fn load_system_preset_seed_json() -> PromptPreset {
    let content = include_str!("../../../data/prompt_presets/system/default.json");
    serde_json::from_str(content).expect("system preset JSON should parse")
}

fn load_impersonate_preset_seed_json() -> PromptPreset {
    let content = include_str!("../../../data/prompt_presets/impersonate/default.json");
    serde_json::from_str(content).expect("impersonate preset JSON should parse")
}

#[test]
fn system_preset_writing_style_renders_coherently_for_all_voices() {
    let preset = load_system_preset_seed_json();
    let writing_style = preset
        .writing_style
        .expect("system preset has writing_style");

    let third_past = make_vars("third", "past").render(&writing_style);
    assert!(third_past.contains("third-person limited perspective"));
    assert!(third_past.contains("past tense narrative prose"));

    let second_past = make_vars("second", "past").render(&writing_style);
    assert!(second_past.contains("second-person limited perspective"));
    assert!(second_past.contains("past tense narrative prose"));

    let third_present = make_vars("third", "present").render(&writing_style);
    assert!(third_present.contains("third-person limited perspective"));
    assert!(third_present.contains("present tense narrative prose"));

    let second_present = make_vars("second", "present").render(&writing_style);
    assert!(second_present.contains("second-person limited perspective"));
    assert!(second_present.contains("present tense narrative prose"));
}

/// One line names the person and the tense, and it is the closing
/// instruction: a second line that names them again, in other words, gave the
/// model two rules to reconcile, and GLM 5.3 Flash followed a mid-prompt rule
/// in 0 of 10 samples but the closing line in 10 of 10.
#[test]
fn impersonate_preset_names_the_perspective_and_tense_once_in_its_closing_line() {
    let preset = load_impersonate_preset_seed_json();
    let instructions = preset
        .instructions
        .expect("impersonate preset has instructions");
    let writing_style = preset
        .writing_style
        .expect("impersonate preset has writing_style");
    let output_format = preset
        .output_format
        .expect("impersonate preset has output_format");

    for (perspective, tense) in [("third", "past"), ("second", "present")] {
        let vars = make_vars(perspective, tense);
        assert!(vars.render(&output_format).contains(&format!(
            "in {perspective} person and {tense} tense, as the story does."
        )));
        for (field, text) in [
            ("instructions", &instructions),
            ("writing_style", &writing_style),
        ] {
            let rendered = vars.render(text);
            assert!(
                !rendered.contains(&format!("{perspective} person")),
                "{field} names the perspective: {rendered}"
            );
            assert!(
                !rendered.contains(&format!("{tense} tense")),
                "{field} names the tense: {rendered}"
            );
        }
    }
}
