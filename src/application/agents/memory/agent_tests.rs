use std::sync::Arc;

use serde_json::json;

use crate::adapters::driven::storage::Storage;
use crate::application::agents::memory::agent::StoryMemoryWriter;
use crate::application::agents::memory::parser::SCENE_STARTS_FORMAT;
use crate::application::agents::trait_def::BeforeNarrationAgent;
use crate::application::prompting::token_budget::{TokenBudget, MAX_CONTEXT_TOKENS};
use crate::domain::model::agent::{Cast, Role, StoryMemoryHookInput};
use crate::domain::model::game::GameId;
use crate::domain::model::history_cut::LeavingMessages;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::{CallKind, LlmMessage, LlmMessagesFilter};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::settings::DEFAULT_MAX_HISTORY_TOKENS;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::error::{EngineError, LlmFailure};
use crate::test_support::fixtures::{default_story_row, TestCharacter};
use crate::test_support::{
    make_test_recorder, make_test_recorder_with_storage, sent_user_text, ScriptedModel,
};

const PERSONA: &str = "Julian";
const NOT_JSON: &str = "Julian asked Mara when they would leave.";
const MEMORY_ENTRIES_FORMAT: &str = "memory entries";

fn characters() -> Vec<crate::domain::model::character::CharacterCard> {
    let mut mara = TestCharacter::named("mara", "Mara");
    mara.sheet.secrets = "Hiding the key.".to_string();
    vec![mara]
}

fn cast() -> Cast {
    Cast::new(PERSONA, &characters())
}

fn writer(model: Arc<ScriptedModel>) -> StoryMemoryWriter {
    StoryMemoryWriter::new(make_test_recorder(model))
}

/// Intentional id gap (12, 13, 15) to simulate a deleted Message.
fn leaving() -> Vec<StoryRow> {
    vec![
        StoryRow {
            id: 12,
            text: "I ask Mara when we leave.".to_string(),
            ..default_story_row(MessageType::Input)
        },
        StoryRow {
            id: 13,
            text: "Mara says she will wait at the gate at dawn.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
        StoryRow {
            id: 15,
            text: "At dawn, the gate is empty.".to_string(),
            ..default_story_row(MessageType::Narration)
        },
    ]
}

fn previous_entry() -> MemoryEntry {
    MemoryEntry {
        from: 8,
        to: 11,
        time: "Day 1, evening".to_string(),
        place: "The inn".to_string(),
        took_part: vec![PERSONA.to_string()],
        others: vec![],
        what_happened: "Julian rented a room for three nights.".to_string(),
    }
}

fn settings() -> CallSettings {
    CallSettings {
        temperature: Some(0.3),
        max_tokens: 2_000,
        game: Some(GameId(7)),
        ..CallSettings::default()
    }
}

fn budget() -> TokenBudget {
    TokenBudget {
        max_context_tokens: MAX_CONTEXT_TOKENS,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_tokens: settings().max_tokens,
    }
}

fn answer_entry(from: u64, to: u64) -> serde_json::Value {
    json!({
        "from": from,
        "to": to,
        "time": format!("Day 2, scene at #{from}"),
        "place": format!("Place of #{from}"),
        "took_part": [PERSONA, "Mara"],
        "others": ["the guard"],
        "what_happened": format!("What happened from #{from}."),
    })
}

fn answer(scenes: &[(u64, u64)]) -> String {
    let entries: Vec<_> = scenes
        .iter()
        .map(|&(from, to)| answer_entry(from, to))
        .collect();
    json!({ "entries": entries }).to_string()
}

fn kept_entry(answered_from: u64, from: u64, to: u64) -> MemoryEntry {
    MemoryEntry {
        from,
        to,
        time: format!("Day 2, scene at #{answered_from}"),
        place: format!("Place of #{answered_from}"),
        took_part: vec![PERSONA.to_string(), "Mara".to_string()],
        others: vec!["the guard".to_string()],
        what_happened: format!("What happened from #{answered_from}."),
    }
}

fn run_with(
    model: &Arc<ScriptedModel>,
    previous: Option<&MemoryEntry>,
) -> Result<Vec<MemoryEntry>, EngineError> {
    let rows = leaving();
    let cast = cast();
    let characters = characters();
    let input = StoryMemoryHookInput::new(
        previous,
        &cast,
        &characters,
        LeavingMessages::new(&rows).expect("Messages leave"),
    );
    writer(Arc::clone(model)).run(&input, &settings(), budget())
}

fn entries_of(model: ScriptedModel) -> Vec<MemoryEntry> {
    run_with(&Arc::new(model), Some(&previous_entry())).expect("a good answer gives entries")
}

fn twice(answer: impl Into<String>) -> ScriptedModel {
    let answer = answer.into();
    ScriptedModel::new()
        .story_memory(answer.clone())
        .story_memory(answer)
}

fn failure_of(model: ScriptedModel) -> (EngineError, usize) {
    let model = Arc::new(model);
    let error = run_with(&model, Some(&previous_entry())).expect_err("the writer fails");
    (error, model.calls().len())
}

fn recorded_run(model: ScriptedModel) -> Vec<LlmMessage> {
    let storage = Arc::new(Storage::new_in_memory());
    let rows = leaving();
    let cast = cast();
    let characters = characters();
    let input = StoryMemoryHookInput::new(
        None,
        &cast,
        &characters,
        LeavingMessages::new(&rows).expect("Messages leave"),
    );
    let recorder = make_test_recorder_with_storage(Arc::new(model), Arc::clone(&storage));
    let _ = StoryMemoryWriter::new(recorder).run(&input, &settings(), budget());
    let mut recorded = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the LLM message read back");
    recorded.sort_by_key(|call| call.id);
    recorded
}

fn first_user_prompt(previous: Option<&MemoryEntry>) -> String {
    let model = Arc::new(ScriptedModel::new().story_memory(answer(&[(12, 15)])));
    run_with(&model, previous).expect("a good answer gives entries");
    model
        .calls()
        .into_iter()
        .next()
        .expect("one call")
        .user_prompt()
}

fn is_parse_error(error: &EngineError, format: &str) -> bool {
    matches!(
        error,
        EngineError::Llm(LlmFailure::ParseError { expected_format, .. }) if *expected_format == format
    )
}

#[test]
fn test_a_good_answer_gives_its_entries_over_the_call() {
    let entries = entries_of(ScriptedModel::new().story_memory(answer(&[(12, 13), (15, 15)])));

    assert_eq!(
        entries,
        vec![kept_entry(12, 12, 13), kept_entry(15, 15, 15)]
    );
}

#[test]
fn test_the_ranges_come_from_the_scene_starts() {
    let entries = entries_of(ScriptedModel::new().story_memory(answer(&[(12, 15), (15, 13)])));

    assert_eq!(
        entries,
        vec![kept_entry(12, 12, 13), kept_entry(15, 15, 15)]
    );
}

#[test]
fn test_the_first_scene_starts_at_the_first_message() {
    let entries = entries_of(ScriptedModel::new().story_memory(answer(&[(8, 15)])));

    assert_eq!(entries, vec![kept_entry(8, 12, 15)]);
}

#[test]
fn test_a_fenced_answer_is_read() {
    let fenced = format!("```json\n{}\n```", answer(&[(12, 15)]));

    let entries = entries_of(ScriptedModel::new().story_memory(fenced));

    assert_eq!(entries, vec![kept_entry(12, 12, 15)]);
}

#[test]
fn test_text_around_the_answer_is_ignored() {
    let wrapped = format!(
        "Here are the entries:\n{}\nI hope they help.",
        answer(&[(12, 15)])
    );

    let entries = entries_of(ScriptedModel::new().story_memory(wrapped));

    assert_eq!(entries, vec![kept_entry(12, 12, 15)]);
}

#[test]
fn test_a_key_written_twice_keeps_the_last_value() {
    let repeated = answer(&[(12, 15)]).replacen(
        r#""others":["the guard"]"#,
        r#""others":["a stranger"],"others":["the guard"]"#,
        1,
    );
    assert!(repeated.contains("a stranger"), "the answer repeats a key");

    let entries = entries_of(ScriptedModel::new().story_memory(repeated));

    assert_eq!(entries, vec![kept_entry(12, 12, 15)]);
}

#[test]
fn test_the_prompt_holds_the_cast_the_previous_entry_and_the_messages() {
    let model = Arc::new(ScriptedModel::new().story_memory(answer(&[(12, 15)])));

    run_with(&model, Some(&previous_entry())).expect("a good answer gives entries");

    let call = model.calls().into_iter().next().expect("one call");
    let user = call.user_prompt();
    assert!(
        user.starts_with("The cast: Julian, Mara. Julian is the player character."),
        "the cast and the player character: {user}"
    );
    assert!(
        user.contains("<CharacterCards>")
            && user.contains("--- Mara ---")
            && user.contains("Secrets (dramatic irony): Hiding the key."),
        "the character cards block: {user}"
    );
    assert!(
        user.contains(
            "<PreviousEntry>\n[#8-#11] Day 1, evening. The inn. Took part: Julian.\n\
             Julian rented a room for three nights.\n</PreviousEntry>"
        ),
        "the previous entry: {user}"
    );
    assert!(
        user.contains("These are the story Messages #12 to #15,"),
        "the range of the call: {user}"
    );
    assert!(
        user.contains(
            "<Messages>\n[#12 Julian]\nI ask Mara when we leave.\n\n\
             [#13 Narration]\nMara says she will wait at the gate at dawn.\n\n\
             [#15 Narration]\nAt dawn, the gate is empty.\n</Messages>"
        ),
        "each leaving Message with its id and label: {user}"
    );
    assert!(
        user.ends_with(
            "{\"entries\": [{\"from\": 0, \"to\": 0, \"time\": \"\", \"place\": \"\", \
             \"took_part\": [], \"others\": [], \"what_happened\": \"\"}]}"
        ),
        "the answer shape: {user}"
    );
    assert!(
        call.system_prompt()
            .starts_with("You write the memory entries of the memory of an interactive story."),
        "the writer's instructions: {}",
        call.system_prompt()
    );
}

#[test]
fn test_a_persona_with_no_name_is_labelled_player_in_the_prompt() {
    let model = Arc::new(ScriptedModel::new().story_memory(answer(&[(12, 15)])));
    let rows = leaving();
    let characters = [TestCharacter::named("mara", "Mara")];
    let cast = Cast::new("", &characters);
    let input = StoryMemoryHookInput::new(
        None,
        &cast,
        &characters,
        LeavingMessages::new(&rows).expect("Messages leave"),
    );

    writer(Arc::clone(&model))
        .run(&input, &settings(), budget())
        .expect("a good answer gives entries");

    let user = model
        .calls()
        .into_iter()
        .next()
        .expect("one call")
        .user_prompt();
    assert!(
        user.starts_with("The cast: Player, Mara. Player is the player character."),
        "the cast and the player character: {user}"
    );
    assert!(
        user.contains("Messages marked Player are written by the player character."),
        "the label sentence: {user}"
    );
    assert!(
        user.contains("<Messages>\n[#12 Player]\nI ask Mara when we leave."),
        "the Input label: {user}"
    );
}

#[test]
fn test_a_character_with_no_name_is_not_labelled_player_in_the_prompt() {
    let model = Arc::new(ScriptedModel::new().story_memory(answer(&[(12, 15)])));
    let rows = leaving();
    let characters = [TestCharacter::named("mara", "")];
    let cast = Cast::new(PERSONA, &characters);
    let input = StoryMemoryHookInput::new(
        None,
        &cast,
        &characters,
        LeavingMessages::new(&rows).expect("Messages leave"),
    );

    writer(Arc::clone(&model))
        .run(&input, &settings(), budget())
        .expect("a good answer gives entries");

    let user = model
        .calls()
        .into_iter()
        .next()
        .expect("one call")
        .user_prompt();
    assert!(
        user.starts_with(&format!(
            "The cast: {PERSONA}, . {PERSONA} is the player character."
        )),
        "the Persona keeps its name and the nameless Character stays empty: {user}"
    );
    assert!(
        !user.contains("Player"),
        "no stand-in for a Character: {user}"
    );
}

#[test]
fn test_the_first_cut_has_no_previous_entry() {
    let user = first_user_prompt(None);

    assert!(
        user.contains(
            "<PreviousEntry>\n(none: these are the first Messages of the story)\n</PreviousEntry>"
        ),
        "no previous entry: {user}"
    );
}

#[test]
fn test_the_call_keeps_the_call_settings_it_gets() {
    let model = Arc::new(ScriptedModel::new().story_memory(answer(&[(12, 15)])));

    run_with(&model, None).expect("a good answer gives entries");

    let call = model.calls().into_iter().next().expect("one call");
    assert_eq!(call.role, Role::StoryMemory);
    assert_eq!(call.settings.max_tokens, 2_000);
    assert_eq!(call.settings.temperature, Some(0.3));
    assert_eq!(call.settings.game, Some(GameId(7)));
}

#[test]
fn test_a_second_try_after_a_failed_one_gives_its_entries() {
    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(NOT_JSON)
            .story_memory(answer(&[(12, 15)])),
    );

    let entries = run_with(&model, Some(&previous_entry())).expect("the second try is good");

    assert_eq!(entries, vec![kept_entry(12, 12, 15)]);
    let calls = model.calls();
    assert_eq!(calls.len(), 2, "two tries");
    assert_eq!(
        calls[0].parts, calls[1].parts,
        "the same prompt on both tries"
    );
}

#[test]
fn test_an_answer_stopped_at_the_limit_fails() {
    let cut = "{\"entries\": [{\"from\": 12, \"time\": \"Day 2";
    let (error, calls) = failure_of(
        ScriptedModel::new()
            .cut_off(Role::StoryMemory, cut)
            .cut_off(Role::StoryMemory, cut),
    );

    assert!(
        matches!(error, EngineError::Llm(LlmFailure::AnswerTooLong { .. })),
        "a cut-off answer gives no entries: {error:?}"
    );
    assert_eq!(calls, 2);
}

#[test]
fn test_an_empty_answer_fails() {
    let (error, calls) = failure_of(ScriptedModel::new().story_memory("   \n").story_memory(""));

    assert!(
        matches!(error, EngineError::Llm(LlmFailure::EmptyResponse { .. })),
        "a blank answer gives no entries: {error:?}"
    );
    assert_eq!(calls, 2);
}

#[test]
fn test_an_answer_that_does_not_parse_fails() {
    let (error, calls) = failure_of(twice(NOT_JSON));

    assert!(is_parse_error(&error, MEMORY_ENTRIES_FORMAT), "{error:?}");
    assert_eq!(calls, 2);
}

#[test]
fn test_an_entry_with_a_missing_field_fails() {
    let missing = json!({ "entries": [{ "from": 12, "to": 15, "time": "Day 2", "place": "The gate",
        "took_part": [], "others": [] }] })
    .to_string();
    let (error, _) = failure_of(twice(missing));

    assert!(is_parse_error(&error, MEMORY_ENTRIES_FORMAT), "{error:?}");
}

#[test]
fn test_an_answer_with_no_entry_fails() {
    let empty = json!({ "entries": [] }).to_string();
    let (error, _) = failure_of(twice(empty));

    assert!(is_parse_error(&error, MEMORY_ENTRIES_FORMAT), "{error:?}");
}

#[test]
fn test_a_scene_start_outside_the_call_fails() {
    let outside = answer(&[(12, 13), (14, 15)]);
    let (error, _) = failure_of(twice(outside));

    assert!(is_parse_error(&error, SCENE_STARTS_FORMAT), "{error:?}");
}

#[test]
fn test_scene_starts_that_do_not_go_up_fail() {
    let falling = answer(&[(12, 13), (15, 15), (13, 13)]);
    let (error, _) = failure_of(twice(falling));

    assert!(is_parse_error(&error, SCENE_STARTS_FORMAT), "{error:?}");
}

#[test]
fn test_a_later_scene_start_at_the_first_message_fails() {
    let doubled = answer(&[(13, 15), (12, 12)]);
    let (error, _) = failure_of(twice(doubled));

    assert!(is_parse_error(&error, SCENE_STARTS_FORMAT), "{error:?}");
}

#[test]
fn test_a_good_call_is_recorded_with_its_prompts() {
    let storage = Arc::new(Storage::new_in_memory());
    let good = answer(&[(12, 15)]);
    let model = Arc::new(ScriptedModel::new().story_memory(good.clone()));
    let rows = leaving();
    let cast = cast();
    let characters = characters();
    let input = StoryMemoryHookInput::new(
        None,
        &cast,
        &characters,
        LeavingMessages::new(&rows).expect("Messages leave"),
    );
    StoryMemoryWriter::new(make_test_recorder_with_storage(model, Arc::clone(&storage)))
        .run(&input, &settings(), budget())
        .expect("a good answer gives entries");

    let recorded = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("the LLM message read back");
    assert_eq!(recorded.len(), 1);
    let call = &recorded[0];
    assert_eq!(call.agent_name, "memory");
    assert_eq!(call.call_kind, Some(CallKind::StoryMemory));
    assert!(call.error_message.is_none());
    assert_eq!(call.parsed_response, good);
    assert!(sent_user_text(call).contains("[#13 Narration]"));
}

#[test]
fn test_a_refused_try_is_recorded_with_its_failure_text() {
    let recorded = recorded_run(twice(answer(&[(12, 13), (14, 15)])));

    let failures: Vec<_> = recorded
        .iter()
        .map(|call| (call.agent_name.as_str(), call.error_message.as_deref()))
        .collect();
    let refused = Some(
        "LLM Error: Failed to parse LLM response as scene starts that are Messages of the call, in story order: \
         scene start #14 is no Message of the call",
    );
    assert_eq!(failures, vec![("memory", refused), ("memory", refused)]);
}

#[test]
fn test_a_good_second_try_is_recorded_after_the_refused_one() {
    let good = answer(&[(12, 15)]);

    let recorded = recorded_run(
        ScriptedModel::new()
            .story_memory(NOT_JSON)
            .story_memory(good.clone()),
    );

    assert_eq!(recorded.len(), 2);
    assert!(
        recorded[0].error_message.is_some(),
        "the refused try comes first"
    );
    assert_eq!(recorded[1].agent_name, "memory");
    assert!(recorded[1].error_message.is_none());
    assert_eq!(recorded[1].parsed_response, good);
}

const MEASURED_ANSWERS: &str = include_str!("measured_answers.json");

#[derive(serde::Deserialize)]
struct MeasuredAnswer {
    first: u64,
    last: u64,
    answer: String,
    #[serde(rename = "entries")]
    recorded_entries: Vec<serde_json::Value>,
}

fn measured_answers() -> Vec<MeasuredAnswer> {
    serde_json::from_str(MEASURED_ANSWERS).expect("the measured answers are JSON")
}

fn replay(measured: &MeasuredAnswer) -> Result<Vec<MemoryEntry>, EngineError> {
    let rows: Vec<StoryRow> = (measured.first..=measured.last)
        .map(|id| StoryRow {
            id,
            text: format!("Message #{id}."),
            ..default_story_row(MessageType::Narration)
        })
        .collect();
    let cast = cast();
    let characters = characters();
    let input = StoryMemoryHookInput::new(
        None,
        &cast,
        &characters,
        LeavingMessages::new(&rows).expect("Messages leave"),
    );
    writer(Arc::new(
        ScriptedModel::new().story_memory(measured.answer.clone()),
    ))
    .run(&input, &settings(), budget())
}

/// The engine sets the first start to the first Message of the call, whatever the file recorded.
fn recorded_scene(entry: &serde_json::Value, index: usize, first: u64) -> serde_json::Value {
    json!({
        "from": if index == 0 { json!(first) } else { entry["from"].clone() },
        "time": entry["time"],
        "place": entry["place"],
        "took_part": entry["took_part"],
        "others": entry["others"],
        "what_happened": entry["what_happened"],
    })
}

fn engine_scene(entry: &MemoryEntry) -> serde_json::Value {
    json!({
        "from": entry.from,
        "time": entry.time,
        "place": entry.place,
        "took_part": entry.took_part,
        "others": entry.others,
        "what_happened": entry.what_happened,
    })
}

#[test]
fn test_every_recorded_writer_answer_reads_to_the_same_scenes() {
    let answers = measured_answers();
    assert!(!answers.is_empty(), "the fixture holds answers");

    for measured in &answers {
        let name = format!("Messages #{} to #{}", measured.first, measured.last);
        let entries =
            replay(measured).unwrap_or_else(|error| panic!("{name}: the answer reads: {error}"));
        let expected: Vec<_> = measured
            .recorded_entries
            .iter()
            .enumerate()
            .map(|(index, entry)| recorded_scene(entry, index, measured.first))
            .collect();
        let read: Vec<_> = entries.iter().map(engine_scene).collect();
        assert_eq!(
            read, expected,
            "{name}: the answer reads to the recorded scenes"
        );
    }
}
