use std::sync::Arc;

use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{ModelCall, ScriptedModel, TestData, TestDataBuilder};

use crate::support::app_wiring::{app_with_data_and_script, story_of_53_messages_app};
use crate::support::html_structure::{element_text, parse_fragment, select_all, selector};
use crate::support::http_fixtures::story_of;
use crate::support::http_requests::{act, fetch_part, post_on_last_message, wait_settled};

const DESCRIPTION: &str = "The valley of Ash holds a secret, {{user}}.\n\n\
Other characters:\n\n- Mara, the smith\n- Oren, the guard";
const DESCRIPTION_SENTENCE: &str = "The valley of Ash holds a secret";
const DESCRIPTION_IMAGE: &str = "![The valley at dusk](data/images/test/valley.png)";
const DESCRIPTION_REMOTE_IMAGE: &str = "![The far hills](https://example.com/hills.png)";
const OPENING_FIRST: &str = "You wake by the gate, {{user}}.";
const OPENING_SECOND: &str = "The smith waves at you.";
const SHOWN_IMAGE: &str = "![The gate at dawn](data/images/test/gate.png)";
const REMOTE_IMAGE: &str = "![A remote image](https://example.com/remote.png)";
const MODEL_IMAGE: &str = "![A model image](data/images/test/model.png)";
const MODEL_REMOTE_IMAGE: &str = "![A remote model image](https://example.com/model.png)";

fn world_data(description: &str, opening_images: &[&str]) -> TestData {
    let base = TestDataBuilder::default_test().build();
    let mut scenario = base.world.scenarios[0].clone();
    let mut opening = vec![OPENING_FIRST];
    opening.extend_from_slice(opening_images);
    opening.push(OPENING_SECOND);
    scenario.text = opening.join("\n\n");
    let world = WorldCard {
        description: description.to_string(),
        scenarios: vec![scenario],
        ..(*base.world).clone()
    };
    TestDataBuilder::default_test().world(world).build()
}

fn imaged_world() -> TestData {
    world_data(
        &format!(
            "{DESCRIPTION}\n\n{DESCRIPTION_IMAGE}\n\n{DESCRIPTION_REMOTE_IMAGE}\n\nThe road ends here."
        ),
        &[SHOWN_IMAGE, REMOTE_IMAGE],
    )
}

/// Strip `data-raw-text` so assertions inspect only what the player sees.
async fn shown_story_log(app: &axum::Router) -> String {
    let story_log = fetch_part(app, "story-log").await;
    let mut shown = String::new();
    let mut rest = story_log.as_str();
    while let Some(at) = rest.find(r#" data-raw-text=""#) {
        shown.push_str(&rest[..at]);
        let value = &rest[at + r#" data-raw-text=""#.len()..];
        rest = value.split_once('"').map_or("", |(_, after)| after);
    }
    shown.push_str(rest);
    shown
}

fn world_description_block(story_log: &str) -> Option<&str> {
    let start = story_log.find(r#"<details class="world-description""#)?;
    let end = start + story_log[start..].find("</details>")?;
    Some(&story_log[start..end])
}

fn opening_entry(story_log: &str) -> &str {
    let start = story_log
        .find(r#"<div class="log-entry"#)
        .expect("the story log shows the opening Narration");
    let rest = &story_log[start + 1..];
    let end = rest
        .find(r#"<div class="log-entry"#)
        .map_or(rest.len(), |at| at);
    &story_log[start..start + 1 + end]
}

fn of_role(calls: &[ModelCall], role: Role) -> &ModelCall {
    calls
        .iter()
        .find(|call| call.role == role)
        .unwrap_or_else(|| panic!("a {role:?} call"))
}

fn assert_no_image_line(text: &str, place: &str) {
    assert!(!text.contains("!["), "{place} holds no image line: {text}");
}

// [docs/specs/story_log.md] SCENARIO: 8.19
#[tokio::test]
async fn test_a_new_game_shows_the_world_description_above_the_opening() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state, _storage) =
        app_with_data_and_script(world_data(DESCRIPTION, &[]), Arc::clone(&model));

    let story_log = shown_story_log(&app).await;

    let block = world_description_block(&story_log).expect("the story log shows the description");
    assert!(
        story_log.find("world-description") < story_log.find(r#"<div class="log-entry"#),
        "the description stands before the first entry: {story_log}"
    );
    assert!(block.contains(" open"), "the block is open: {block}");
    assert!(
        block.contains("holds a secret, Test Player."),
        "the description fills the Persona name: {block}"
    );
    assert!(
        block.contains("<li>Mara, the smith</li>"),
        "the description renders as Markdown: {block}"
    );
    assert_eq!(story_of(&state).len(), 1, "the description is no Message");

    act(&app, &state, "look").await;

    let narrator = of_role(&model.calls(), Role::Narrator).user_prompt();
    assert_eq!(
        narrator.matches(DESCRIPTION_SENTENCE).count(),
        1,
        "the prompt holds the description once: {narrator}"
    );
    let lore = narrator
        .split("<WorldLore>")
        .nth(1)
        .and_then(|rest| rest.split("</WorldLore>").next())
        .expect("the prompt holds the World lore");
    assert!(lore.contains(DESCRIPTION_SENTENCE), "{lore}");
}

// [docs/specs/story_log.md] SCENARIO: 8.20
#[tokio::test]
async fn test_a_world_with_an_empty_description_shows_no_description_block() {
    let (app, _state, _storage) =
        app_with_data_and_script(world_data("", &[]), Arc::new(ScriptedModel::new()));

    let story_log = shown_story_log(&app).await;

    assert!(story_log.contains("You wake by the gate"), "{story_log}");
    assert!(
        world_description_block(&story_log).is_none(),
        "no description block: {story_log}"
    );
}

// [docs/specs/story_log.md] SCENARIO: 8.21
#[tokio::test]
async fn test_the_world_description_leaves_the_story_log_with_the_opening() {
    let (app, _state) = story_of_53_messages_app();

    let story_log = shown_story_log(&app).await;

    assert_eq!(story_log.matches(r#"<div class="log-entry"#).count(), 50);
    assert!(
        world_description_block(&story_log).is_none(),
        "no description block: {story_log}"
    );
}

// [docs/specs/story_log.md] SCENARIO: 8.22
#[tokio::test]
async fn test_the_opening_and_the_description_show_every_image_local_or_remote() {
    let (app, _state, _storage) =
        app_with_data_and_script(imaged_world(), Arc::new(ScriptedModel::new()));

    let story_log = shown_story_log(&app).await;

    let opening = opening_entry(&story_log);
    assert!(
        opening.contains(r#"<img src="data/images/test/gate.png" alt="The gate at dawn""#),
        "the opening shows its image: {opening}"
    );
    assert!(
        opening.contains(r#"<img src="https://example.com/remote.png" alt="A remote image""#),
        "the opening shows its remote image: {opening}"
    );
    let block = world_description_block(&story_log).expect("the story log shows the description");
    assert!(
        block.contains(r#"<img src="data/images/test/valley.png" alt="The valley at dusk""#),
        "the description shows its image: {block}"
    );
    assert!(
        block.contains(r#"<img src="https://example.com/hills.png" alt="The far hills""#),
        "the description shows its remote image: {block}"
    );
}

// [docs/specs/story_log.md] SCENARIO: 8.23
#[tokio::test]
async fn test_a_narration_an_input_and_a_retry_of_the_opening_show_no_image() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn(format!(
                "The gate creaks.\n\n{MODEL_IMAGE}\n\n{MODEL_REMOTE_IMAGE}\n\nIt opens."
            ))
            .turn(format!("You look.\n\n{MODEL_IMAGE}\n\nNothing moves.")),
    );
    let (app, state, _storage) =
        app_with_data_and_script(world_data(DESCRIPTION, &[]), Arc::clone(&model));

    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 5000).await, "the Retry should settle");
    let story_log = shown_story_log(&app).await;
    assert!(
        story_log.contains("The gate creaks."),
        "the Retry shows: {story_log}"
    );
    assert!(
        !story_log.contains("<img"),
        "a Retry of the opening shows no image: {story_log}"
    );

    act(
        &app,
        &state,
        &format!("look\n\n{MODEL_IMAGE}\n\n{MODEL_REMOTE_IMAGE}\n\nclosely"),
    )
    .await;

    let story_log = shown_story_log(&app).await;
    assert!(story_log.contains("Nothing moves."), "{story_log}");
    assert!(
        !story_log.contains("<img")
            && !story_log.contains("A model image")
            && !story_log.contains("example.com"),
        "a Narration and an Input show no image: {story_log}"
    );
    assert!(
        !story_log.contains("<p></p>"),
        "an image that does not show leaves no empty paragraph: {story_log}"
    );
}

// [docs/specs/story_log.md] SCENARIO: 8.24
#[tokio::test]
async fn test_no_image_line_of_the_author_reaches_a_prompt() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .options("<suggestion>Wait</suggestion><suggestion>Leave</suggestion>"),
    );
    let (app, state, storage) = app_with_data_and_script(imaged_world(), Arc::clone(&model));

    act(&app, &state, "look").await;
    act(&app, &state, "/options").await;

    let calls = model.calls();
    let narrator = of_role(&calls, Role::Narrator).user_prompt();
    assert!(narrator.contains(DESCRIPTION_SENTENCE), "{narrator}");
    assert!(narrator.contains("The road ends here."), "{narrator}");
    assert!(narrator.contains("You wake by the gate"), "{narrator}");
    assert!(
        narrator.contains("The smith waves at you."),
        "the opening keeps its text: {narrator}"
    );
    for call in &calls {
        assert_no_image_line(&call.user_prompt(), &format!("the {:?} prompt", call.role));
        assert_no_image_line(
            &call.system_prompt(),
            &format!("the {:?} prompt", call.role),
        );
    }
    let options = of_role(&calls, Role::Options).user_prompt();
    assert!(
        options.contains("The smith waves at you."),
        "the Options prompt reads the opening: {options}"
    );
    let records = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("the LLM messages read back");
    assert!(!records.is_empty(), "the calls are recorded");
    for record in &records {
        assert_no_image_line(&record.raw_request_json, "the record of an LLM message");
    }
}

// [docs/specs/story_log.md] SCENARIO: 8.25
#[tokio::test]
async fn test_a_narration_shows_a_link_only_to_a_web_address() {
    let model = Arc::new(ScriptedModel::new().turn(
        "The clerk points. [Open the ledger](javascript:alert(document.domain)) \
         or [read the notice](https://example.com/notice).",
    ));
    let (app, state, _storage) =
        app_with_data_and_script(world_data(DESCRIPTION, &[]), Arc::clone(&model));

    act(&app, &state, "look").await;

    let story_log = shown_story_log(&app).await;
    assert!(
        story_log.contains("Open the ledger") && !story_log.contains("javascript:"),
        "a link to a script shows only its words: {story_log}"
    );
    assert!(
        story_log.contains(r#"<a href="https://example.com/notice">read the notice</a>"#),
        "a link to a web address shows: {story_log}"
    );
}

fn last_shown_narration_text(story_log: &str) -> String {
    let document = parse_fragment(story_log);
    let texts = select_all(&document, ".log-entry .text");
    element_text(*texts.last().expect("the story log shows a message text"))
}

// [docs/specs/story_log.md] SCENARIO: 8.28
#[tokio::test]
async fn test_a_shown_narration_carries_no_markers_and_no_thought_text() {
    let cases = [
        (
            "<thought>The player is waiting.</thought>The gate creaks open.",
            "The gate creaks open.",
            "The player is waiting.",
        ),
        (
            "<|channel>thought\nA quiet plan.\n<channel|>The door swings wide.",
            "The door swings wide.",
            "A quiet plan.",
        ),
        (
            "<channel|>The lantern flickers.",
            "The lantern flickers.",
            "",
        ),
        (
            "<|turn>modelThe bells ring.<turn|> Then the wind rises.<|turn> End.",
            "The bells ring. Then the wind rises. End.",
            "",
        ),
    ];
    for (narration, expected, thought_text) in cases {
        let model = Arc::new(ScriptedModel::new().turn(narration));
        let (app, state, _storage) =
            app_with_data_and_script(world_data(DESCRIPTION, &[]), Arc::clone(&model));

        act(&app, &state, "look").await;

        let story_log = shown_story_log(&app).await;
        let shown = last_shown_narration_text(&story_log);
        assert_eq!(
            shown, expected,
            "the shown Narration for {narration:?}: {story_log}"
        );
        assert!(
            thought_text.is_empty() || !shown.contains(thought_text),
            "the thought text {thought_text:?} must not show: {story_log}"
        );
    }
}

// [docs/specs/story_log.md] SCENARIO: 8.29
#[tokio::test]
async fn test_a_narration_paragraph_that_starts_with_spaces_shows_as_plain_story_text() {
    let model = Arc::new(ScriptedModel::new().turn("The first line.\n\n    The second line."));
    let (app, state, _storage) =
        app_with_data_and_script(world_data(DESCRIPTION, &[]), Arc::clone(&model));

    act(&app, &state, "look").await;

    let story_log = shown_story_log(&app).await;
    let document = parse_fragment(&story_log);
    let texts = select_all(&document, ".log-entry .text");
    let entry = *texts
        .last()
        .expect("the story log shows the Narration entry");
    let code_blocks = entry.select(&selector("pre, code")).count();
    assert_eq!(
        code_blocks, 0,
        "a paragraph that starts with spaces shows as plain story text, not a code block: {story_log}"
    );
    let shown = element_text(entry);
    assert!(
        shown.contains("The first line.") && shown.contains("The second line."),
        "the Narration shows both paragraphs: {shown}"
    );
}
