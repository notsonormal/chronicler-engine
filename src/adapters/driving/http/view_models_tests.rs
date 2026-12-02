use proptest::prelude::*;

use crate::adapters::driving::http::utils::view_models::markdown_to_html;
use crate::adapters::driving::http::view_models::SelectOptionView;
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::NarratorMode;

#[test]
fn test_markdown_to_html_headers() {
    let html = markdown_to_html("# Header 1\n## Header 2");
    assert!(html.contains("<h1>"));
    assert!(html.contains("Header 1"));
    assert!(html.contains("<h2>"));
    assert!(html.contains("Header 2"));
}

#[test]
fn test_markdown_to_html_lists() {
    let html = markdown_to_html("- Item 1\n- Item 2\n- Item 3");
    assert!(html.contains("<ul>"));
    assert!(html.contains("<li>"));
    assert!(html.contains("Item 1"));
}

#[test]
fn test_markdown_to_html_links() {
    let html = markdown_to_html("[link](https://example.com)");
    assert!(html.contains("<a href="));
    assert!(html.contains("https://example.com"));
}

#[test]
fn test_markdown_to_html_code_blocks() {
    let html = markdown_to_html("```\ncode block\n```");
    assert!(html.contains("<code>"));
    assert!(html.contains("<pre>"));
    assert!(html.contains("code block"));
}

#[test]
fn test_markdown_to_html_blockquotes() {
    let html = markdown_to_html("> This is a quote");
    assert!(html.contains("<blockquote>"));
    assert!(html.contains("This is a quote"));
}

#[test]
fn test_markdown_to_html_renders_mixed_elements() {
    let html = markdown_to_html("# Title\n\nParagraph with **bold** and *italic*.\n\n- List item");
    assert!(html.contains("<h1>"));
    assert!(html.contains("<p>"));
    assert!(html.contains("<ul>"));
}

/// Presets `p0`, `p1`, ... where each flag pair says whether the preset allows Novel and
/// Interactive Fiction.
fn presets_with_modes(flags: &[(bool, bool)]) -> Vec<PromptPreset> {
    flags
        .iter()
        .enumerate()
        .map(|(index, (novel, interactive_fiction))| {
            let mut allowed_modes = Vec::new();
            if *novel {
                allowed_modes.push(NarratorMode::Novel);
            }
            if *interactive_fiction {
                allowed_modes.push(NarratorMode::InteractiveFiction);
            }
            PromptPreset {
                id: format!("p{index}"),
                name: format!("Preset {index}"),
                allowed_modes,
                ..Default::default()
            }
        })
        .collect()
}

proptest! {
    #[test]
    fn prop_a_preset_picker_lists_the_presets_that_allow_the_mode_and_the_selected_one(
        flags in proptest::collection::vec((any::<bool>(), any::<bool>()), 0..8),
        mode in prop_oneof![Just(NarratorMode::Novel), Just(NarratorMode::InteractiveFiction)],
        selected_index in 0usize..9,
    ) {
        let presets = presets_with_modes(&flags);
        let selected_id = format!("p{selected_index}");
        let selected_is_stored = selected_index < presets.len();

        let options = SelectOptionView::presets(&presets, mode, &selected_id);

        let mut expected: Vec<(String, String)> = presets
            .iter()
            .filter(|preset| preset.allows(mode) || preset.id == selected_id)
            .map(|preset| (preset.id.clone(), preset.name.clone()))
            .collect();
        if !selected_is_stored {
            expected.insert(0, (selected_id.clone(), format!("(missing) {selected_id}")));
        }
        let listed: Vec<(String, String)> = options
            .iter()
            .map(|option| (option.value.clone(), option.label.clone()))
            .collect();
        prop_assert_eq!(
            listed,
            expected,
            "the options are the presets that allow the mode plus the selected one, in input order, and a missing selection comes first"
        );

        let selected: Vec<&str> = options
            .iter()
            .filter(|option| option.selected)
            .map(|option| option.value.as_str())
            .collect();
        prop_assert_eq!(selected, vec![selected_id.as_str()], "exactly the selected id is selected");
    }
}
