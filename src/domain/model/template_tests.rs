use crate::domain::model::prompt_preset::{PresetField, PresetType, PromptPreset};
use crate::domain::model::settings::NarratorMode;
use crate::domain::model::template::TemplateVars;

const OPTIONS_SEEDS: [(&str, &str); 3] = [
    (
        "options/default.json",
        include_str!("../../../data/prompt_presets/options/default.json"),
    ),
    (
        "options/if_default.json",
        include_str!("../../../data/prompt_presets/options/if_default.json"),
    ),
    (
        "options/roadway_domains.json",
        include_str!("../../../data/prompt_presets/options/roadway_domains.json"),
    ),
];

#[test]
fn every_options_seed_renders_its_option_count_and_no_unknown_macro() {
    let vars = make_vars("second", "present").with_option_count(4);
    for (name, content) in OPTIONS_SEEDS {
        let preset: PromptPreset =
            serde_json::from_str(content).expect("options seed should parse");
        let rendered = preset.assemble_text(&[], Some(&vars));
        assert!(
            rendered.contains("exactly 4"),
            "{name} asks for the option count"
        );
        assert!(
            !rendered.contains("{{"),
            "{name} leaves a macro unrendered: {rendered}"
        );
    }
}

fn make_vars(perspective: &str, tense: &str) -> TemplateVars {
    let mut vars = TemplateVars::new("Julian");
    vars.persona_description = "A courier with a torn coat.".to_string();
    vars.persona_personality = "Guarded, dry, slow to trust.".to_string();
    vars.persona_background = "Raised in the docks of Islaport.".to_string();
    vars.narrative_perspective = perspective.to_string();
    vars.narrative_tense = tense.to_string();
    vars
}

const NOVEL_SYSTEM_SEED: &str = include_str!("../../../data/prompt_presets/system/default.json");
const IF_SYSTEM_SEED: &str = include_str!("../../../data/prompt_presets/system/if_default.json");
const NOVEL_IMPERSONATE_SEED: &str =
    include_str!("../../../data/prompt_presets/impersonate/default.json");
const IF_IMPERSONATE_SEED: &str =
    include_str!("../../../data/prompt_presets/impersonate/if_default.json");

fn seed_preset(json: &str) -> PromptPreset {
    serde_json::from_str(json).expect("a shipped seed should parse")
}

fn rendered_field(preset: &PromptPreset, vars: &TemplateVars, field: PresetField) -> String {
    preset
        .render_field_parts(&[], Some(vars))
        .into_iter()
        .find_map(|(part, text)| (part == field).then_some(text))
        .unwrap_or_else(|| panic!("{} has no {field:?} field", preset.id))
}

#[test]
fn each_system_seed_serves_one_narrator_mode() {
    for (mode, seed) in [
        (NarratorMode::Novel, NOVEL_SYSTEM_SEED),
        (NarratorMode::InteractiveFiction, IF_SYSTEM_SEED),
    ] {
        let preset = seed_preset(seed);
        assert_eq!(
            preset.allowed_modes,
            [mode],
            "{} serves one Mode",
            preset.id
        );
    }
}

#[test]
fn system_preset_writing_style_renders_coherently_for_all_voices() {
    for seed in [NOVEL_SYSTEM_SEED, IF_SYSTEM_SEED] {
        let preset = seed_preset(seed);
        let writing_style = |perspective: &str, tense: &str| {
            rendered_field(
                &preset,
                &make_vars(perspective, tense),
                PresetField::WritingStyle,
            )
        };

        let third_past = writing_style("third", "past");
        assert!(third_past.contains("third-person limited perspective"));
        assert!(third_past.contains("focused on the protagonist"));
        assert!(third_past.contains("past tense narrative prose"));

        let second_past = writing_style("second", "past");
        assert!(second_past.contains("second-person limited perspective"));
        assert!(second_past.contains("past tense narrative prose"));

        let third_present = writing_style("third", "present");
        assert!(third_present.contains("third-person limited perspective"));
        assert!(third_present.contains("present tense narrative prose"));

        let second_present = writing_style("second", "present");
        assert!(second_present.contains("second-person limited perspective"));
        assert!(second_present.contains("present tense narrative prose"));
    }
}

#[test]
fn system_seeds_name_the_protagonist_without_the_user_macro() {
    for seed in [NOVEL_SYSTEM_SEED, IF_SYSTEM_SEED] {
        let preset = seed_preset(seed);
        for raw in [
            preset.role.as_deref(),
            preset.instructions.as_deref(),
            preset.writing_style.as_deref(),
            preset.output_format.as_deref(),
        ]
        .into_iter()
        .flatten()
        {
            assert!(
                !raw.contains("{{user}}"),
                "{} must refer to the protagonist without injecting {{{{user}}}}",
                preset.id
            );
        }
    }
}

fn impersonate_seeds() -> [(PromptPreset, NarratorMode); 2] {
    [
        (seed_preset(NOVEL_IMPERSONATE_SEED), NarratorMode::Novel),
        (
            seed_preset(IF_IMPERSONATE_SEED),
            NarratorMode::InteractiveFiction,
        ),
    ]
}

#[test]
fn the_impersonate_seeds_give_each_narrator_mode_its_own_default() {
    for (preset, mode) in impersonate_seeds() {
        assert_eq!(preset.preset_type, PresetType::Impersonate, "{}", preset.id);
        assert!(preset.is_default, "{} is a built-in default", preset.id);
        assert_eq!(
            preset.allowed_modes,
            [mode],
            "{} serves one Mode only",
            preset.id
        );
    }
    assert_ne!(
        seed_preset(NOVEL_IMPERSONATE_SEED).id,
        seed_preset(IF_IMPERSONATE_SEED).id,
        "each Mode has its own Impersonate preset"
    );
}

#[test]
fn the_impersonate_seeds_render_every_template_variable() {
    for (preset, _mode) in impersonate_seeds() {
        for (perspective, tense) in [("third", "past"), ("second", "present")] {
            let vars = make_vars(perspective, tense);
            let assembled = preset.assemble_text(&[], Some(&vars));
            assert!(
                !assembled.contains("{{"),
                "{} keeps a placeholder: {assembled}",
                preset.id
            );

            let role = rendered_field(&preset, &vars, PresetField::Role);
            assert!(
                role.contains("Julian"),
                "{} role names the Persona",
                preset.id
            );
            assert!(
                role.contains("A courier with a torn coat.")
                    && role.contains("Guarded, dry, slow to trust.")
                    && role.contains("Raised in the docks of Islaport."),
                "{} role carries the Persona sheet: {role}",
                preset.id
            );
        }
    }
}

/// GLM 5.3 Flash followed a mid-prompt person-and-tense rule in 0 of 10 samples, but the output_format line in 10 of 10.
#[test]
fn the_impersonate_seeds_name_the_person_and_tense_only_in_their_output_format() {
    for (preset, _mode) in impersonate_seeds() {
        for (perspective, tense) in [("third", "past"), ("second", "present")] {
            let vars = make_vars(perspective, tense);
            let output_format = rendered_field(&preset, &vars, PresetField::OutputFormat);
            assert!(
                output_format.contains(&format!("in {perspective} person and {tense} tense")),
                "{} names the person and the tense in its output format: {output_format}",
                preset.id
            );
            for field in [PresetField::Instructions, PresetField::WritingStyle] {
                let rendered = rendered_field(&preset, &vars, field);
                assert!(
                    !rendered.contains(&format!("{perspective} person")),
                    "{} {field:?} names the perspective: {rendered}",
                    preset.id
                );
                assert!(
                    !rendered.contains(&format!("{tense} tense")),
                    "{} {field:?} names the tense: {rendered}",
                    preset.id
                );
            }
        }
    }
}

#[test]
fn the_impersonate_seeds_carry_the_perspective_selector_rule() {
    for (preset, _mode) in impersonate_seeds() {
        for perspective in ["third", "second"] {
            let rendered = rendered_field(
                &preset,
                &make_vars(perspective, "past"),
                PresetField::OutputFormat,
            );
            assert!(
                rendered.contains(&format!(
                    "This story uses the {perspective}-person rule below, whatever person earlier messages used:"
                )),
                "{} points at the rule for the story's person: {rendered}",
                preset.id
            );
            assert!(
                rendered.contains("Second-person rule: outside dialogue,")
                    && rendered.contains("Third-person rule: outside dialogue,"),
                "{} states both pronoun rules: {rendered}",
                preset.id
            );
        }
    }
}

#[test]
fn the_if_impersonate_seed_asks_for_one_short_action() {
    let vars = make_vars("third", "past");
    let if_format = rendered_field(
        &seed_preset(IF_IMPERSONATE_SEED),
        &vars,
        PresetField::OutputFormat,
    );
    assert!(
        if_format.contains("one short paragraph of one or two brief sentences, under 60 words"),
        "the Interactive Fiction output format caps the Action: {if_format}"
    );
    assert!(
        if_format.contains("Write Julian's next Action only"),
        "the Interactive Fiction output format names the Action: {if_format}"
    );

    let novel_format = rendered_field(
        &seed_preset(NOVEL_IMPERSONATE_SEED),
        &vars,
        PresetField::OutputFormat,
    );
    assert!(
        novel_format.contains("Write Julian's next message only"),
        "the Novel output format writes a message: {novel_format}"
    );
    assert!(
        !novel_format.contains("under 60 words"),
        "the Novel message is not capped as an Action: {novel_format}"
    );
}

#[test]
fn replace_user_placeholder_leaves_text_unchanged_when_persona_name_is_blank() {
    let text = "{{user}} steps forward.";
    assert_eq!(TemplateVars::replace_user_placeholder(text, ""), text);
    assert_eq!(
        TemplateVars::replace_user_placeholder(text, "   \t\n "),
        text
    );
}

#[test]
fn system_seeds_render_every_response_length_with_no_unrendered_macro() {
    use crate::domain::model::settings::ResponseLength;

    for seed in [NOVEL_SYSTEM_SEED, IF_SYSTEM_SEED] {
        let preset = seed_preset(seed);
        for length in ResponseLength::ALL {
            let vars = make_vars("third", "past").with_response_length(length);
            let output_format = rendered_field(&preset, &vars, PresetField::OutputFormat);
            assert!(
                output_format.contains(length.prompt_text()),
                "{} must contain {:?} prompt text: {output_format}",
                preset.id,
                length
            );
            assert!(
                !output_format.contains("{{"),
                "{} leaves a macro unrendered: {output_format}",
                preset.id
            );
        }
    }
}

#[test]
fn options_and_impersonate_seeds_state_the_knowledge_boundary_rule() {
    let vars = make_vars("second", "present").with_option_count(4);
    let seeds = [
        ("options/default.json", OPTIONS_SEEDS[0].1),
        ("options/if_default.json", OPTIONS_SEEDS[1].1),
        ("impersonate/default.json", NOVEL_IMPERSONATE_SEED),
        ("impersonate/if_default.json", IF_IMPERSONATE_SEED),
    ];

    for (name, content) in seeds {
        let preset = seed_preset(content);
        let instructions = rendered_field(&preset, &vars, PresetField::Instructions);
        for required in [
            "narrator reference only",
            "Persona card",
            "established relationships with Julian",
            "unintroduced people",
            "unseen places",
            "unrevealed facts",
        ] {
            assert!(
                instructions.contains(required),
                "{name} instructions must carry knowledge-boundary phrase {required:?}: {instructions}"
            );
        }
        for forbidden in [
            "<WorldLore>",
            "<LoadedLore>",
            "<GameState>",
            "<Objective>",
            "Do not act on information",
        ] {
            assert!(
                !instructions.contains(forbidden),
                "{name} should not carry tag or old boundary phrasing {forbidden:?}: {instructions}"
            );
        }
    }
}

#[test]
fn quantifier_seed_forbids_guessing_unnamed_strangers() {
    let preset = seed_preset(include_str!(
        "../../../data/prompt_presets/quantifier/default.json"
    ));
    let instructions = preset
        .instructions
        .as_deref()
        .expect("quantifier seed has instructions");

    for required in [
        "<PreviousCharactersPresent>",
        "<AvailableCharacterIds>",
        "Never guess a Character ID for an unnamed stranger",
        r#""characters_present": []"#,
    ] {
        assert!(
            instructions.contains(required),
            "quantifier/default.json must include {required:?}: {instructions}"
        );
    }
    assert!(
        !instructions.contains("would logically be in the room"),
        "quantifier/default.json must not invite guessing from context: {instructions}"
    );
}

#[test]
fn story_frame_and_writing_style_expand_when_set_and_disappear_when_empty() {
    use crate::domain::model::template::STORY_FRAME_LEAD_IN;
    use crate::domain::model::world::{WorldCard, WorldManifest};

    let manifest: WorldManifest = serde_json::from_str(include_str!(
        "../../../data/worlds/redmist_estate/world.json"
    ))
    .expect("redmist world should parse");
    let redmist = WorldCard::from(manifest);

    let all_seeds = [
        ("system/default.json", NOVEL_SYSTEM_SEED),
        ("system/if_default.json", IF_SYSTEM_SEED),
        ("impersonate/default.json", NOVEL_IMPERSONATE_SEED),
        ("impersonate/if_default.json", IF_IMPERSONATE_SEED),
    ]
    .into_iter()
    .chain(OPTIONS_SEEDS);

    let world_writing_style = "Slow, heavy sentences full of dread.";
    let empty_vars = make_vars("second", "present").with_option_count(3);
    let whitespace_vars = make_vars("second", "present")
        .with_option_count(3)
        .with_story_frame_and_writing_style("   \n\t ", "  ");
    let filled_vars = make_vars("second", "present")
        .with_option_count(3)
        .with_story_frame_and_writing_style(&redmist.story_frame, world_writing_style);

    for (name, content) in all_seeds {
        let preset = seed_preset(content);

        for (label, vars) in [("empty", &empty_vars), ("whitespace", &whitespace_vars)] {
            let instructions = rendered_field(&preset, vars, PresetField::Instructions);
            let writing_style = rendered_field(&preset, vars, PresetField::WritingStyle);
            assert!(
                !instructions.contains("<StoryFrame>")
                    && !instructions.contains(STORY_FRAME_LEAD_IN)
                    && !instructions.contains("{{story_frame}}"),
                "{name} ({label}) instructions keep story frame marker: {instructions}"
            );
            assert!(
                !instructions.contains("\n    -\n") && !instructions.contains("\n-\n"),
                "{name} ({label}) instructions leave dangling bullet: {instructions}"
            );
            assert!(
                !instructions.contains("\n\n\n"),
                "{name} ({label}) instructions leave triple blank line: {instructions}"
            );
            assert!(
                !writing_style.contains("<WorldWritingStyle>")
                    && !writing_style.contains("{{writing_style}}")
                    && !writing_style.ends_with("\n\n</WritingStyle>"),
                "{name} ({label}) writing_style leaves tag or trailing blank line: {writing_style}"
            );
        }

        let instructions = rendered_field(&preset, &filled_vars, PresetField::Instructions);
        let writing_style = rendered_field(&preset, &filled_vars, PresetField::WritingStyle);
        assert!(
            instructions.contains(&format!(
                "{STORY_FRAME_LEAD_IN}\n    <StoryFrame>\n    {}\n    </StoryFrame>",
                redmist.story_frame
            )),
            "{name} instructions must carry Redmist story frame: {instructions}"
        );
        assert!(
            writing_style.contains(&format!(
                "<WorldWritingStyle>\n    {world_writing_style}\n    </WorldWritingStyle>\n</WritingStyle>")),
            "{name} writing_style must carry the World's Writing style at the end of <WritingStyle>: {writing_style}"
        );
    }

    for (name, content) in [
        ("system/default.json", NOVEL_SYSTEM_SEED),
        ("system/if_default.json", IF_SYSTEM_SEED),
    ] {
        let preset = seed_preset(content);
        let output_format = rendered_field(&preset, &empty_vars, PresetField::OutputFormat);
        assert!(
            output_format.contains("Response Length:"),
            "{name} must take its length from the Response Length setting: {output_format}"
        );
        assert!(
            !output_format.contains("subverted turns of phrase"),
            "{name} must not hardcode the moved voice line: {output_format}"
        );
        let raw_instructions = preset.instructions.as_deref().unwrap_or_default();
        assert!(
            !raw_instructions.contains("Proactively introduce new challenges"),
            "{name} must not hardcode the moved twist line"
        );
        let writing_style = rendered_field(&preset, &filled_vars, PresetField::WritingStyle);
        let tense_pos = writing_style
            .find("present tense narrative prose.")
            .unwrap();
        let plain_narrator_pos = writing_style.find("The narrator is plain").unwrap();
        let world_pos = writing_style.find("<WorldWritingStyle>").unwrap();
        assert!(
            tense_pos < plain_narrator_pos && plain_narrator_pos < world_pos,
            "{name} places <WorldWritingStyle> after the plain narrator it overrides: {writing_style}"
        );
    }

    let vars_with_user = make_vars("third", "past").with_story_frame_and_writing_style(
        "Keep pressure on {{user}}.",
        "Sparse voice for {{user}}.",
    );
    let rendered_user = vars_with_user.render("{{story_frame}}\n\n{{writing_style}}");
    assert!(
        rendered_user.contains("Keep pressure on Julian."),
        "{rendered_user}"
    );
    assert!(
        rendered_user.contains("Sparse voice for Julian."),
        "{rendered_user}"
    );
    assert!(!rendered_user.contains("{{user}}"), "{rendered_user}");
}
