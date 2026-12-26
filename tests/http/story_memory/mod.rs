use std::sync::Arc;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driving::http::AppState;
use axum::http::StatusCode;
use chronicler_engine::application::prompting::token_budget::{
    estimate_tokens, MESSAGE_OVERHEAD_TOKENS, MEMORY_WRITER_CALL_TOKENS,
};
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::lorebook::{CharacterMode, EntryMode, LoreEntry, Lorebook};
use chronicler_engine::domain::model::message::Message;
use chronicler_engine::domain::model::settings::{
    LlmConnection, ReasoningEffort, DEFAULT_MAX_OUTPUT_TOKENS,
};
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    analysis_report, empty_sqlite_storage, ModelCall, ScriptedModel, TestCharacter,
    TestDataBuilder, TestTrigger,
};

use crate::support::app_wiring::{pad_story, padded_story_app_over, story_connection};
use crate::support::http_assertions::assert_story_log_ends_with_message;
use crate::support::http_fixtures::story_of;
use crate::support::http_requests::{
    fetch_part, post_action, post_empty, post_on_last_message, wait_settled,
};

mod card_changes;
mod drafts;
mod write_ahead;

const WIDE_WINDOW: u32 = 131_072;
const STORY_LENGTH: usize = 300;

#[derive(Clone, Copy)]
struct Shape {
    window: u32,
    history: Option<u32>,
    padding: usize,
}

const LONG: Shape = Shape {
    window: 8192,
    history: None,
    padding: 450,
};
/// A history space of 6,000 tokens in a wide window: the cut of this story drops between
/// 4,000 and 6,000 tokens of Messages, so it makes two writer calls of at most 4,000 tokens,
/// and it leaves the next Actions room, so the Job writes nothing ahead.
const SPLITTING: Shape = Shape {
    window: WIDE_WINDOW,
    history: Some(6_000),
    padding: 300,
};
const FITTING: Shape = Shape {
    window: WIDE_WINDOW,
    history: None,
    padding: STORY_LENGTH,
};
/// A story that passes a history space of 6,000 tokens by less than a quarter of it: its
/// cut drops fewer Messages than one writer call holds, and the next Actions fit in the
/// room that the cut left.
const ONE_CUT: Shape = Shape {
    window: WIDE_WINDOW,
    history: Some(6_000),
    padding: 205,
};
/// The new Messages that cut a story of `ONE_CUT` once more: by fewer Messages than one
/// writer call holds, with room left for the next Actions. So the Action after them makes
/// one writer call before its narrator call, and its Job writes nothing ahead.
const NEXT_CUT_PADDING: usize = 50;

const FIRST_ENTRY: &str = "Mara promised to wait at the gate at dawn.";
const SECOND_ENTRY: &str = "Mara waited at the gate; the caravan left at noon.";
const THIRD_ENTRY: &str = "The caravan reached the river by nightfall.";

const NEXT_NARRATION: &str = "You listen.";
const NEXT_ENTRY: &str = "Mara and the caravan crossed the river at first light.";

/// `from` and `to` are placeholders: the engine sets the first scene's start and every
/// range itself.
fn scene(what: &str) -> String {
    format!(
        r#"{{"entries": [{{"from": 1, "to": 1, "time": "Day 1, evening", "place": "The inn", "took_part": ["Mara"], "others": [], "what_happened": "{what}"}}]}}"#
    )
}

struct StoryApp {
    app: axum::Router,
    state: AppState,
    storage: Arc<Storage>,
    game: GameId,
    model: Arc<ScriptedModel>,
}

impl StoryApp {
    fn new(model: ScriptedModel, shape: Shape) -> Self {
        let model = Arc::new(model);
        let connection = LlmConnection {
            max_history_tokens: shape.history,
            ..story_connection(Some(shape.window))
        };
        let (app, state, storage, game) = padded_story_app_over(
            Arc::clone(&model),
            connection,
            TestDataBuilder::default_test().build(),
            empty_sqlite_storage(),
            shape.padding,
        );
        Self::of(model, app, state, storage, game)
    }

    fn of(
        model: Arc<ScriptedModel>,
        app: axum::Router,
        state: AppState,
        storage: Arc<Storage>,
        game: GameId,
    ) -> Self {
        Self {
            app,
            state,
            storage,
            game,
            model,
        }
    }

    fn pad(&self) {
        let from = story_of(&self.state).len();
        pad_story(&self.storage, self.game, from, NEXT_CUT_PADDING);
    }

    async fn act(&self, command: &str) {
        assert!(post_action(&self.app, command).await.status().is_success());
        self.settle().await;
    }

    async fn settle(&self) {
        assert!(
            wait_settled(&self.state, 5000).await,
            "the Job should settle"
        );
    }

    async fn calls_of_action(&self, command: &str) -> Vec<ModelCall> {
        let seen = self.model.calls().len();
        self.act(command).await;
        self.calls_since(seen)
    }

    fn calls_since(&self, seen: usize) -> Vec<ModelCall> {
        self.model.calls().into_iter().skip(seen).collect()
    }

    /// A call shows a memory entry only once the first Message of the entry has left its
    /// history, so the story first grows by `NEXT_CUT_PADDING` Messages.
    async fn next_action_shows(&self) -> Option<String> {
        self.pad();
        let calls = self.calls_of_action("listen").await;
        narrator_block(&of_role(&calls, Role::Narrator))
    }

    fn read(&self) -> StoryRead {
        StoryRead {
            messages: story_of(&self.state),
        }
    }

    fn transcribed_ids(&self, writer: &ModelCall) -> Vec<u64> {
        self.read().transcribed_ids(writer)
    }
}

struct StoryRead {
    messages: Vec<Message>,
}

impl StoryRead {
    fn ids(&self) -> Vec<u64> {
        self.messages.iter().map(|message| message.id).collect()
    }

    fn message(&self, id: u64) -> &Message {
        self.messages
            .iter()
            .find(|message| message.id == id)
            .expect("the Message is in the story")
    }

    fn transcribed_ids(&self, writer: &ModelCall) -> Vec<u64> {
        let prompt = writer.user_prompt();
        self.ids()
            .into_iter()
            .filter(|id| prompt.contains(&format!("[#{id} ")))
            .collect()
    }

    fn cut_tokens(&self, id: u64) -> usize {
        estimate_tokens(self.message(id).text()) + MESSAGE_OVERHEAD_TOKENS
    }
}

fn roles(calls: &[ModelCall]) -> Vec<Role> {
    calls.iter().map(|call| call.role).collect()
}

fn of_role(calls: &[ModelCall], role: Role) -> ModelCall {
    calls
        .iter()
        .find(|call| call.role == role)
        .cloned()
        .unwrap_or_else(|| panic!("a {role:?} call in {:?}", roles(calls)))
}

fn writer_calls(calls: &[ModelCall]) -> Vec<ModelCall> {
    calls
        .iter()
        .filter(|call| call.role == Role::StoryMemory)
        .cloned()
        .collect()
}

fn writer_calls_before_the_narration(calls: &[ModelCall]) -> Vec<ModelCall> {
    let narration = calls
        .iter()
        .position(|call| call.role == Role::Narrator)
        .unwrap_or_else(|| panic!("a narrator call in {:?}", roles(calls)));
    writer_calls(&calls[..narration])
}

fn between<'a>(prompt: &'a str, open: &str, close: &str) -> Option<&'a str> {
    let start = prompt.find(open)? + open.len();
    let end = start + prompt[start..].find(close)?;
    Some(&prompt[start..end])
}

fn narrator_block(narrator: &ModelCall) -> Option<String> {
    between(&narrator.user_prompt(), "<StoryMemory>\n", "</StoryMemory>").map(str::to_string)
}

fn previous_entry(writer: &ModelCall) -> Option<String> {
    between(
        &writer.user_prompt(),
        "<PreviousEntry>\n",
        "\n</PreviousEntry>",
    )
    .filter(|text| !text.starts_with("(none"))
    .map(str::to_string)
}

fn assert_in_order(text: &str, parts: &[&str]) {
    let mut from = 0;
    for part in parts {
        let at = text[from..]
            .find(part)
            .unwrap_or_else(|| panic!("`{part}` after byte {from} in: {text}"));
        from += at + part.len();
    }
}

fn assert_block_lacks(block: &str, entry: &str) {
    assert!(
        !block.contains(entry),
        "the block does not hold `{entry}`: {block}"
    );
}

async fn story_after_one_cut(
    later: impl FnOnce(ScriptedModel) -> ScriptedModel,
) -> (StoryApp, u64) {
    let story = StoryApp::new(
        later(
            ScriptedModel::new()
                .story_memory(scene(FIRST_ENTRY))
                .turn("You look around."),
        ),
        ONE_CUT,
    );
    let calls = story.calls_of_action("look").await;
    assert_eq!(
        roles(&calls),
        [Role::StoryMemory, Role::Narrator, Role::Quantifier],
        "the first Action cuts the history once, and its Job writes nothing ahead"
    );
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("the cut writes an entry");
    assert!(
        block.contains(FIRST_ENTRY),
        "the first cut writes a memory entry: {block}"
    );
    let covered = *story
        .transcribed_ids(&of_role(&calls, Role::StoryMemory))
        .last()
        .expect("Messages leave the history");
    (story, covered)
}

async fn story_after_two_cuts(later: impl FnOnce(ScriptedModel) -> ScriptedModel) -> StoryApp {
    let (story, _) = story_after_one_cut(|model| {
        later(model.story_memory(scene(SECOND_ENTRY)).turn("You wait."))
    })
    .await;
    story.pad();
    let calls = story.calls_of_action("wait").await;
    assert_eq!(
        roles(&calls),
        [Role::StoryMemory, Role::Narrator, Role::Quantifier],
        "the second Action cuts the history again"
    );
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert_in_order(&block, &[FIRST_ENTRY, SECOND_ENTRY]);
    story
}

// [docs/specs/story_memory.md] SCENARIO: 1
#[tokio::test]
async fn test_a_cut_writes_a_memory_entry_before_the_narration() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around.")
            .story_memory(scene(SECOND_ENTRY))
            .turn("You wait."),
        ONE_CUT,
    );

    let calls = story.calls_of_action("look").await;

    assert_eq!(
        roles(&calls),
        [Role::StoryMemory, Role::Narrator, Role::Quantifier],
        "the writer runs before the narrator"
    );
    let writer = of_role(&calls, Role::StoryMemory);
    let narration = of_role(&calls, Role::Narrator).user_prompt();
    let leaving = story.transcribed_ids(&writer);
    let newest_leaving = *leaving.last().expect("Messages leave the history");
    let messages = story_of(&story.state);
    let left = messages
        .iter()
        .find(|message| message.id == newest_leaving)
        .expect("the newest leaving Message is in the story");
    let first_kept = messages
        .iter()
        .find(|message| message.id > newest_leaving && narration.contains(message.text()))
        .expect("a Message stays in the history");

    assert!(
        writer.user_prompt().contains(left.text()),
        "the writer's prompt holds the Messages that leave: {}",
        writer.user_prompt()
    );
    let block_at = narration
        .find("<StoryMemory>")
        .expect("the narrator's prompt holds the story memory");
    let history_at = narration
        .find(first_kept.text())
        .expect("the narrator's prompt holds the kept history");
    assert!(
        block_at < history_at,
        "the story memory stands before the history"
    );
    let block = between(&narration, "<StoryMemory>\n", "</StoryMemory>").expect("the block");
    assert!(
        block.starts_with(&format!("<Opening>\n{}\n</Opening>", messages[0].text())),
        "the block opens with the first Message of the story, word for word: {block}"
    );
    assert!(
        between(block, "<MemoryEntries>\n", "\n</MemoryEntries>")
            .is_some_and(|entries| entries.contains(FIRST_ENTRY)),
        "the block holds the memory entry in <MemoryEntries>: {block}"
    );
    assert!(
        !narration.contains(left.text()),
        "the narrator's prompt holds none of the other Messages that left"
    );
    assert_eq!(
        messages.len(),
        1 + ONE_CUT.padding + 2,
        "the story log still holds every Message"
    );

    story.pad();
    let second = of_role(&story.calls_of_action("wait").await, Role::StoryMemory);
    let previous = previous_entry(&second).expect("the writer gets the memory entry");
    assert!(
        previous.starts_with(&format!("[#{}-#{newest_leaving}]", leaving[0]))
            && previous.contains(FIRST_ENTRY),
        "the entry covers the Messages of the first call, though the model named its last Message wrongly: {previous}"
    );
    assert_eq!(
        story.transcribed_ids(&second).first(),
        Some(&(newest_leaving + 1)),
        "the second call starts after the Messages that the first call held"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 2
#[tokio::test]
async fn test_an_action_that_drops_no_new_message_shows_the_memory_entries_again() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around.")
            .turn("You wait.")
            .turn("You listen."),
        ONE_CUT,
    );
    let cut = story.calls_of_action("look").await;
    assert_eq!(
        roles(&cut),
        [Role::StoryMemory, Role::Narrator, Role::Quantifier],
        "the first Action cuts the history once"
    );
    let block_of_the_cut =
        narrator_block(&of_role(&cut, Role::Narrator)).expect("a story memory block");
    assert!(
        block_of_the_cut.contains(FIRST_ENTRY),
        "the cut shows its memory entry: {block_of_the_cut}"
    );

    let calls = story.calls_of_action("wait").await;

    assert_eq!(roles(&calls), [Role::Narrator, Role::Quantifier]);
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert_eq!(
        block, block_of_the_cut,
        "the narrator's prompt holds the same <StoryMemory> block"
    );
    let next = story.calls_of_action("listen").await;
    assert_eq!(roles(&next), [Role::Narrator, Role::Quantifier]);
    assert_eq!(
        narrator_block(&of_role(&next, Role::Narrator)),
        Some(block),
        "the new Narration shows the same block"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 3
#[tokio::test]
async fn test_a_later_cut_gives_the_writer_the_last_entry_and_only_the_uncovered_messages() {
    let (story, covered) = story_after_one_cut(|model| {
        model
            .story_memory(scene(SECOND_ENTRY))
            .turn("You look again.")
    })
    .await;
    story.pad();

    let calls = story.calls_of_action("look").await;

    let writer = of_role(&calls, Role::StoryMemory);
    assert!(
        previous_entry(&writer).is_some_and(|entry| entry.contains(FIRST_ENTRY)),
        "the writer's prompt holds the last memory entry as the previous entry"
    );
    let leaving = story.transcribed_ids(&writer);
    assert!(
        leaving.first().is_some_and(|id| *id == covered + 1),
        "the writer starts after the covered Messages: {leaving:?}, covered up to {covered}"
    );
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert_in_order(&block, &[FIRST_ENTRY, SECOND_ENTRY]);
}

// [docs/specs/story_memory.md] SCENARIO: 4
#[tokio::test]
async fn test_the_writer_call_asks_for_the_max_output_of_the_connection_and_names_the_game() {
    const MAX_OUTPUT: u32 = 700;
    const { assert!(MAX_OUTPUT < DEFAULT_MAX_OUTPUT_TOKENS) };
    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around."),
    );
    let connection = LlmConnection {
        max_output_tokens: Some(MAX_OUTPUT),
        max_history_tokens: ONE_CUT.history,
        ..story_connection(Some(ONE_CUT.window))
    };
    let (app, state, storage, game) = padded_story_app_over(
        Arc::clone(&model),
        connection,
        TestDataBuilder::default_test().build(),
        empty_sqlite_storage(),
        ONE_CUT.padding,
    );
    let story = StoryApp::of(model, app, state, storage, game);

    let capped = of_role(&story.calls_of_action("look").await, Role::StoryMemory);

    assert_eq!(
        capped.settings.max_tokens, MAX_OUTPUT,
        "the writer call asks for the Max output of its Connection"
    );
    assert_eq!(
        capped.settings.game,
        Some(story.game),
        "the writer call names the Game, so the provider keeps one session for it"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 5
#[tokio::test]
async fn test_a_writer_call_under_no_max_output_asks_for_the_default_of_a_wide_window() {
    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around."),
    );
    let connection = LlmConnection {
        max_history_tokens: ONE_CUT.history,
        ..story_connection(Some(ONE_CUT.window))
    };
    let (app, state, storage, game) = padded_story_app_over(
        Arc::clone(&model),
        connection,
        TestDataBuilder::default_test().build(),
        empty_sqlite_storage(),
        ONE_CUT.padding,
    );
    let story = StoryApp::of(model, app, state, storage, game);

    let writer = of_role(&story.calls_of_action("look").await, Role::StoryMemory);

    assert_eq!(
        writer.settings.max_tokens, DEFAULT_MAX_OUTPUT_TOKENS,
        "no Max output and a wide window leave the writer the default Max output"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 45
#[tokio::test]
async fn test_the_writer_call_turns_reasoning_off() {
    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around."),
    );
    let connection = LlmConnection {
        max_output_tokens: Some(700),
        max_history_tokens: ONE_CUT.history,
        reasoning_effort: Some(ReasoningEffort::Low),
        ..story_connection(Some(ONE_CUT.window))
    };
    let (app, state, storage, game) = padded_story_app_over(
        Arc::clone(&model),
        connection,
        TestDataBuilder::default_test().build(),
        empty_sqlite_storage(),
        ONE_CUT.padding,
    );
    let story = StoryApp::of(model, app, state, storage, game);

    let calls = story.calls_of_action("look").await;
    let writer = of_role(&calls, Role::StoryMemory);
    let narrator = of_role(&calls, Role::Narrator);

    assert_eq!(
        writer.settings.reasoning_effort,
        Some(ReasoningEffort::Off),
        "the writer call turns reasoning off"
    );
    assert_eq!(
        writer.settings.max_tokens, 700,
        "the writer call keeps the Max output tokens of the Connection"
    );
    assert_eq!(
        narrator.settings.reasoning_effort,
        Some(ReasoningEffort::Low),
        "the narrator call keeps the reasoning effort of the Connection"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 6
#[tokio::test]
async fn test_one_cut_writes_at_most_one_history_space() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around.")
            // The write ahead: the next history space of the Messages that left.
            .story_memory(scene(SECOND_ENTRY))
            .story_memory(scene(THIRD_ENTRY))
            .turn("You wait.")
            .story_memory(scene(NEXT_ENTRY)),
        LONG,
    );

    let calls = story.calls_of_action("look").await;

    let read = story.read();
    let given: Vec<u64> = writer_calls_before_the_narration(&calls)
        .iter()
        .flat_map(|writer| read.transcribed_ids(writer))
        .collect();
    assert!(
        !given.is_empty() && read.ids().starts_with(&given),
        "the writer gets the oldest Messages of the story, in order: {given:?}"
    );
    let cut_covers = *given.last().expect("Messages leave the history");
    let narration = of_role(&calls, Role::Narrator).user_prompt();
    let first_left_out = read.message(cut_covers + 1);
    assert!(
        !narration.contains(first_left_out.text()),
        "the next Message left the history too, and the writer of the cut did not get it"
    );
    let writers = writer_calls(&calls);
    let covered = writers
        .iter()
        .filter_map(|writer| read.transcribed_ids(writer).last().copied())
        .max()
        .expect("the writers hold Messages");
    for writer in &writers {
        let call_tokens: usize = read
            .transcribed_ids(writer)
            .iter()
            .map(|id| read.cut_tokens(*id))
            .sum();
        assert!(
            call_tokens <= MEMORY_WRITER_CALL_TOKENS,
            "a writer call holds at most {MEMORY_WRITER_CALL_TOKENS} tokens of Messages: \
             {call_tokens}"
        );
        let request_tokens = estimate_tokens(&writer.system_prompt())
            + estimate_tokens(&writer.user_prompt())
            + writer.settings.max_tokens as usize;
        assert!(
            request_tokens <= LONG.window as usize,
            "the writer's prompt and its answer fit the window of the Connection: \
             {request_tokens} tokens of {}",
            LONG.window
        );
    }

    let second = of_role(&story.calls_of_action("wait").await, Role::StoryMemory);
    assert_eq!(
        read.transcribed_ids(&second).first(),
        Some(&(covered + 1)),
        "the writer of the next cut starts after the Messages that the memory entries cover"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 7
#[tokio::test]
async fn test_a_cut_over_one_call_makes_several_writer_calls_before_the_narration() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .story_memory(scene(SECOND_ENTRY))
            .turn("You look around."),
        SPLITTING,
    );

    let calls = story.calls_of_action("look").await;

    assert_eq!(
        roles(&calls),
        [
            Role::StoryMemory,
            Role::StoryMemory,
            Role::Narrator,
            Role::Quantifier
        ],
        "the cut of this story has two writer calls, one after the other, before the narrator"
    );
    let writers = writer_calls(&calls);
    let read = story.read();
    let first = read.transcribed_ids(&writers[0]);
    let second = read.transcribed_ids(&writers[1]);
    let first_tokens: usize = first.iter().map(|id| read.cut_tokens(*id)).sum();
    let second_tokens: usize = second.iter().map(|id| read.cut_tokens(*id)).sum();
    assert!(
        first_tokens <= MEMORY_WRITER_CALL_TOKENS && second_tokens <= MEMORY_WRITER_CALL_TOKENS,
        "a writer call holds at most 4,000 tokens of Messages: {first_tokens} and {second_tokens}"
    );
    assert!(
        first_tokens + read.cut_tokens(second[0]) > MEMORY_WRITER_CALL_TOKENS,
        "the first call is full: the next Message would pass the limit"
    );
    assert_eq!(
        first.last().map(|id| id + 1),
        second.first().copied(),
        "the Messages of the calls follow each other with no gap"
    );
    assert_eq!(
        previous_entry(&writers[0]),
        None,
        "the first call has no previous entry"
    );
    let previous = previous_entry(&writers[1]).expect("the second call has a previous entry");
    assert!(
        previous.contains(FIRST_ENTRY)
            && previous.starts_with(&format!(
                "[#{}-#{}]",
                first[0],
                first.last().expect("a Message")
            )),
        "the second call holds the last entry of the first call: {previous}"
    );
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert_in_order(&block, &[FIRST_ENTRY, SECOND_ENTRY]);
}

async fn assert_banner_names_the_story_memory(story: &StoryApp) {
    let banner = fetch_part(&story.app, "failure-banner").await;
    assert!(
        banner.contains("Story memory failed")
            && banner.contains("keeping the earlier memory entries"),
        "the banner names the story memory: {banner}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 8
#[tokio::test]
async fn test_a_failed_call_in_a_split_keeps_the_entries_of_the_calls_before_it() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .failed(Role::StoryMemory)
            .failed(Role::StoryMemory)
            .turn("You look around.")
            .failed(Role::StoryMemory)
            .failed(Role::StoryMemory)
            .story_memory(scene(SECOND_ENTRY))
            .turn("You wait."),
        SPLITTING,
    );

    let calls = story.calls_of_action("look").await;

    assert_eq!(
        roles(&calls),
        [
            Role::StoryMemory,
            Role::StoryMemory,
            Role::StoryMemory,
            Role::Narrator,
            Role::Quantifier,
            Role::StoryMemory,
            Role::StoryMemory
        ],
        "the second call fails on both tries, the Job goes on, and its write ahead fails too"
    );
    let failed_call = story.transcribed_ids(&writer_calls(&calls)[1]);
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the narrator's prompt holds the entry of the first call: {block}"
    );
    assert!(
        story_of(&story.state)
            .last()
            .is_some_and(|message| message.text() == "You look around."),
        "the Narration is saved"
    );
    assert_banner_names_the_story_memory(&story).await;

    let next = writer_calls(&story.calls_of_action("wait").await);
    assert!(
        previous_entry(&next[0]).is_some_and(|entry| entry.contains(FIRST_ENTRY)),
        "the writer's prompt holds the entry of the first call as the previous entry"
    );
    let retried = story.transcribed_ids(&next[0]);
    assert_eq!(
        retried.first(),
        failed_call.first(),
        "the next cut starts at the first Message of the failed call"
    );
    assert!(
        failed_call.iter().all(|id| retried.contains(id)),
        "the next writer call holds the Messages the failed call missed"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 9
#[tokio::test]
async fn test_a_history_inside_its_space_shows_no_story_memory() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .turn("You look around.")
            .turn(NEXT_NARRATION),
        FITTING,
    );

    let calls = story.calls_of_action("look").await;

    assert_eq!(roles(&calls), [Role::Narrator, Role::Quantifier]);
    assert!(
        !of_role(&calls, Role::Narrator)
            .user_prompt()
            .contains("<StoryMemory>"),
        "no story memory block"
    );
    assert_eq!(
        story.next_action_shows().await,
        None,
        "the next Action shows no memory entry"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 10
#[tokio::test]
async fn test_a_writer_call_that_fails_once_is_tried_again() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .failed(Role::StoryMemory)
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around."),
        ONE_CUT,
    );

    let calls = story.calls_of_action("look").await;

    assert_eq!(
        roles(&calls),
        [
            Role::StoryMemory,
            Role::StoryMemory,
            Role::Narrator,
            Role::Quantifier
        ],
        "the writer is tried twice"
    );
    let tries = writer_calls(&calls);
    assert_eq!(tries[0].system_prompt(), tries[1].system_prompt());
    assert_eq!(tries[0].user_prompt(), tries[1].user_prompt());
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the narrator's prompt holds the entry of the second try: {block}"
    );
    let banner = fetch_part(&story.app, "failure-banner").await;
    assert!(
        !banner.contains("Story memory"),
        "the failure banner does not name the story memory: {banner}"
    );
}

fn assert_the_job_goes_on(story: &StoryApp, calls: &[ModelCall], narration: &str) -> Vec<u64> {
    assert_eq!(
        roles(calls),
        [
            Role::StoryMemory,
            Role::StoryMemory,
            Role::Narrator,
            Role::Quantifier,
            Role::StoryMemory,
            Role::StoryMemory
        ],
        "the Job continues after the writer fails on both tries, and its write ahead fails too"
    );
    let block = narrator_block(&of_role(calls, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the narrator's prompt holds the earlier memory entry: {block}"
    );
    assert!(
        story_of(&story.state)
            .last()
            .is_some_and(|message| message.text() == narration),
        "the Narration is saved"
    );
    story.transcribed_ids(&of_role(calls, Role::StoryMemory))
}

// [docs/specs/story_memory.md] SCENARIO: 11
#[tokio::test]
async fn test_a_failed_writer_keeps_the_earlier_memory_entries() {
    let (story, _) = story_after_one_cut(|model| {
        model
            .failed(Role::StoryMemory)
            .failed(Role::StoryMemory)
            .turn("You look again.")
            .failed(Role::StoryMemory)
            .failed(Role::StoryMemory)
            .story_memory(scene(THIRD_ENTRY))
            .turn("You wait.")
    })
    .await;
    story.pad();

    let calls = story.calls_of_action("look").await;

    let missed = assert_the_job_goes_on(&story, &calls, "You look again.");
    assert_banner_names_the_story_memory(&story).await;

    let retry = of_role(&story.calls_of_action("wait").await, Role::StoryMemory);
    assert!(
        previous_entry(&retry).is_some_and(|entry| entry.contains(FIRST_ENTRY)),
        "the writer's prompt holds the earlier memory entry as the previous entry"
    );
    let retried = story.transcribed_ids(&retry);
    assert!(
        missed.iter().all(|id| retried.contains(id)),
        "the next writer call holds the Messages the failed call missed: \
         missed {missed:?}, given {retried:?}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 12
#[tokio::test]
async fn test_a_memory_entry_cut_off_at_the_limit_on_both_tries_keeps_the_earlier_one() {
    const CUT_OFF: &str = r#"{"entries": [{"from": 1, "to": 1, "time": "Day 2, mor"#;
    let (story, _) = story_after_one_cut(|model| {
        model
            .cut_off(Role::StoryMemory, CUT_OFF)
            .cut_off(Role::StoryMemory, CUT_OFF)
            .turn("You look again.")
            .cut_off(Role::StoryMemory, CUT_OFF)
            .cut_off(Role::StoryMemory, CUT_OFF)
            .story_memory(scene(NEXT_ENTRY))
            .turn(NEXT_NARRATION)
    })
    .await;
    story.pad();

    let calls = story.calls_of_action("look").await;

    assert_the_job_goes_on(&story, &calls, "You look again.");
    assert_banner_names_the_story_memory(&story).await;
    let shown = story
        .next_action_shows()
        .await
        .expect("the earlier memory entry is still shown");
    assert!(
        shown.contains(FIRST_ENTRY),
        "the next Action shows the earlier memory entry: {shown}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 13
#[tokio::test]
async fn test_the_impersonate_call_shows_the_story_memory() {
    let (story, _) = story_after_one_cut(|model| {
        model
            .narration("I wave to Mara.")
            .after_narration(analysis_report(&[], None))
    })
    .await;

    let calls = story.calls_of_action("/impersonate I wave").await;

    assert_eq!(
        roles(&calls),
        [Role::Narrator, Role::Quantifier],
        "the first entry's Messages left the history at the first cut"
    );
    let impersonate = of_role(&calls, Role::Narrator);
    assert!(
        narrator_block(&impersonate).is_some_and(|block| block.contains(FIRST_ENTRY)),
        "the Impersonate call's prompt holds the memory entry: {}",
        impersonate.user_prompt()
    );
}

// [docs/specs/story_memory.md] SCENARIO: 14
#[tokio::test]
async fn test_a_retry_shows_the_entries_of_the_messages_before_the_last_message() {
    let story = story_after_two_cuts(|model| {
        model
            .story_memory(scene(THIRD_ENTRY))
            .turn("You wait, and wait.")
    })
    .await;
    let seen = story.model.calls().len();

    assert!(
        post_on_last_message(&story.app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    story.settle().await;

    let calls = story.calls_since(seen);
    assert_eq!(
        roles(&calls),
        [Role::StoryMemory, Role::Narrator, Role::Quantifier],
        "the Retry cuts the history again"
    );
    assert!(
        previous_entry(&of_role(&calls, Role::StoryMemory))
            .is_some_and(|entry| entry.contains(FIRST_ENTRY) && !entry.contains(SECOND_ENTRY)),
        "the Retry starts from the memory entry before the last Message"
    );
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert_in_order(&block, &[FIRST_ENTRY, THIRD_ENTRY]);
    assert_block_lacks(&block, SECOND_ENTRY);
}

fn switch_target(story_log: &str) -> (u64, usize) {
    let route = between(story_log, r#"hx-post="/message/"#, "\"")
        .expect("the log renders an enabled swipe switch");
    let (id, index) = route
        .split_once("/swipe/")
        .expect("the switch route names a Swipe");
    (
        id.parse().expect("the Message id is a number"),
        index.parse().expect("the Swipe index is a number"),
    )
}

// [docs/specs/story_memory.md] SCENARIO: 15
#[tokio::test]
async fn test_a_swipe_switch_gives_the_entries_of_that_swipe_back() {
    let story = story_after_two_cuts(|model| {
        model
            .story_memory(scene(THIRD_ENTRY))
            .turn("You wait, and wait.")
            .story_memory(scene(NEXT_ENTRY))
            .turn(NEXT_NARRATION)
    })
    .await;
    assert!(
        post_on_last_message(&story.app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    story.settle().await;
    let (message, index) = switch_target(&fetch_part(&story.app, "story-log").await);
    assert_eq!(index, 0, "the switch goes back to the first Swipe");

    let switched = post_empty(&story.app, &format!("/message/{message}/swipe/{index}")).await;
    assert!(switched.status().is_success(), "the switch answers");

    let shown = story
        .next_action_shows()
        .await
        .expect("a story memory block");
    assert_in_order(&shown, &[FIRST_ENTRY, SECOND_ENTRY]);
    assert_block_lacks(&shown, THIRD_ENTRY);
}

// [docs/specs/story_memory.md] SCENARIO: 16
#[tokio::test]
async fn test_a_delete_of_the_last_message_gives_the_older_entries_back() {
    let story =
        story_after_two_cuts(|model| model.story_memory(scene(NEXT_ENTRY)).turn(NEXT_NARRATION))
            .await;

    assert!(
        post_on_last_message(&story.app, "/history/delete")
            .await
            .status()
            .is_success()
    );

    let shown = story
        .next_action_shows()
        .await
        .expect("a story memory block");
    assert!(
        shown.contains(FIRST_ENTRY),
        "the memory entry of the Message before the deleted one is back: {shown}"
    );
    assert_block_lacks(&shown, SECOND_ENTRY);
}

// [docs/specs/story_memory.md] SCENARIO: 17
#[tokio::test]
async fn test_the_event_narration_call_shows_the_story_memory() {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .narration("You look around.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("The Character greets you warmly.")
            .after_narration(analysis_report(&["character_1"], None)),
    );
    let connection = LlmConnection {
        max_history_tokens: ONE_CUT.history,
        ..story_connection(Some(ONE_CUT.window))
    };
    let (app, state, storage, game) = padded_story_app_over(
        Arc::clone(&model),
        connection,
        TestDataBuilder::default_test()
            .characters(vec![character])
            .trigger(trigger)
            .build(),
        empty_sqlite_storage(),
        ONE_CUT.padding,
    );
    let story = StoryApp::of(model, app, state, storage, game);

    let calls = story.calls_of_action("look").await;

    let event = of_role(&calls, Role::Trigger);
    assert!(
        narrator_block(&event).is_some_and(|block| block.contains(FIRST_ENTRY)),
        "the event Narration call's prompt holds the memory entry: {}",
        event.user_prompt()
    );
}

// [docs/specs/story_memory.md] SCENARIO: 27
#[tokio::test]
async fn test_the_writer_and_the_opening_block_read_the_opening_without_its_images() {
    let base = TestDataBuilder::default_test().build();
    let mut scenario = base.world.scenarios[0].clone();
    scenario.text =
        "You wake by the gate.\n\n![The gate](data/images/test/gate.png)\n\nThe smith waves."
            .to_string();
    let world = WorldCard {
        scenarios: vec![scenario],
        ..(*base.world).clone()
    };
    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around."),
    );
    let connection = LlmConnection {
        max_history_tokens: ONE_CUT.history,
        ..story_connection(Some(ONE_CUT.window))
    };
    let (app, state, storage, game) = padded_story_app_over(
        Arc::clone(&model),
        connection,
        TestDataBuilder::default_test().world(world).build(),
        empty_sqlite_storage(),
        ONE_CUT.padding,
    );
    let story = StoryApp::of(model, app, state, storage, game);

    let calls = story.calls_of_action("look").await;

    let writer = of_role(&calls, Role::StoryMemory).user_prompt();
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    let opening = between(&block, "<Opening>", "</Opening>").expect("the block holds the opening");
    for (place, text) in [
        ("the writer's prompt", writer.as_str()),
        ("<Opening>", opening),
    ] {
        assert_in_order(text, &["You wake by the gate.", "The smith waves."]);
        assert!(!text.contains("!["), "{place} holds no image line: {text}");
    }
}

// [docs/specs/story_memory.md] SCENARIO: 35
#[tokio::test]
async fn test_history_cut_post_cut_loaded_lore_and_unfiltered_story_memory_writer_http() {
    let base = TestDataBuilder::default_test().build();
    let mut scenario = base.world.scenarios[0].clone();
    scenario.text = "You start beside Mara near the rusted gate.".to_string();

    let mara = TestCharacter::named("mara", "Mara");
    let mut dorian = TestCharacter::named("dorian", "Dorian");
    dorian.sheet.description = "Unloaded key character.".to_string();
    let mut always = TestCharacter::named("carla", "Carla");
    always.sheet.description = "Always active caretaker.".to_string();

    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "mara".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Mara".to_string()],
            },
            CharacterMode {
                character_id: "dorian".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Dorian".to_string()],
            },
        ],
        entries: vec![LoreEntry {
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
            text: "Sealed beneath the stairs.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["vault".to_string()],
        }],
    };
    let mut world = WorldCard {
        scenarios: vec![scenario],
        lorebook,
        ..(*base.world).clone()
    };
    world.triggers = vec![];

    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(scene("Spoke at the obsidian vault."))
            .turn("You look down the quiet corridor."),
    );
    let connection = LlmConnection {
        max_history_tokens: Some(ONE_CUT.history.unwrap()),
        ..story_connection(Some(ONE_CUT.window))
    };
    let (app, state, storage, game) = padded_story_app_over(
        Arc::clone(&model),
        connection,
        TestDataBuilder::default_test()
            .world(world)
            .characters(vec![always, mara, dorian])
            .build(),
        empty_sqlite_storage(),
        ONE_CUT.padding,
    );
    let early_msgs = storage.stories().messages(game).expect("messages");
    let first_padded_id = early_msgs[1].id;
    let last_msg = early_msgs.last().expect("last padded message");
    let mut updated_last_state = last_msg.swipes[0].state.clone();
    updated_last_state.loaded_entries.record_if_absent(
        chronicler_engine::domain::model::lorebook::LoadedEntryKey::Character("mara".to_string()),
        0,
    );
    updated_last_state.loaded_entries.record_if_absent(
        chronicler_engine::domain::model::lorebook::LoadedEntryKey::Lore("vault".to_string()),
        first_padded_id as i64,
    );
    updated_last_state.loaded_entries.record_if_absent(
        chronicler_engine::domain::model::lorebook::LoadedEntryKey::Character("dorian".to_string()),
        first_padded_id as i64,
    );
    storage
        .transaction(game, chronicler_engine::test_support::tx_token(), |tx| {
            tx.set_swipe_state(
                chronicler_engine::domain::model::message::SwipeAt {
                    message: last_msg.id,
                    swipe: 0,
                },
                &updated_last_state,
            )
        })
        .expect("state updated");

    let story = StoryApp::of(model.clone(), app, state, storage, game);
    let calls = story.calls_of_action("look").await;

    let writer_prompt = of_role(&calls, Role::StoryMemory).user_prompt();
    assert!(writer_prompt.contains("--- Carla ---"), "{writer_prompt}");
    assert!(writer_prompt.contains("--- Mara ---"), "{writer_prompt}");
    assert!(writer_prompt.contains("--- Dorian ---"), "{writer_prompt}");

    let narrator_prompt = of_role(&calls, Role::Narrator).user_prompt();
    let mem_end = narrator_prompt
        .find("</StoryMemory>")
        .expect("<StoryMemory> rendered");
    let post_cut_start = narrator_prompt
        .find("<LoadedLore>\nStill active from earlier in the story:")
        .expect("post-cut <LoadedLore> rendered");
    assert!(mem_end < post_cut_start, "{narrator_prompt}");
    assert!(
        narrator_prompt[post_cut_start..].contains("--- Mara ---"),
        "{narrator_prompt}"
    );
    assert!(
        narrator_prompt[post_cut_start..]
            .contains("--- Obsidian Vault ---\nSealed beneath the stairs."),
        "{narrator_prompt}"
    );
    assert!(
        !narrator_prompt.contains("Unloaded key character."),
        "dropped Dorian card stays out of narrator prompt: {narrator_prompt}"
    );
}
