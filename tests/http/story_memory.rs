//! HTTP tests of the story memory: the memory entries a history cut writes, and the block the narrator sees.

use std::sync::Arc;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driving::http::AppState;
use axum::http::StatusCode;
use chronicler_engine::application::prompting::token_budget::{
    estimate_tokens, MESSAGE_OVERHEAD_TOKENS, MEMORY_WRITER_ANSWER_TOKENS, CHARS_PER_TOKEN,
    MEMORY_WRITER_CALL_TOKENS, NEXT_INPUT_RESERVE_TOKENS,
};
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::message::Message;
use chronicler_engine::domain::model::settings::LlmConnection;
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::test_support::{
    analysis_report, ModelCall, ScriptedModel, TestCharacter, TestDataBuilder,
};

use crate::support::app_wiring::{
    pad_story, padded_story_app_over, story_connection, story_near_a_cut_app,
    INPUT_WITHIN_THE_RESERVE, NEAR_A_CUT_NARRATION,
};
use crate::support::http_assertions::{assert_story_log_ends_with_message, story_memory_line_of};
use crate::support::http_fixtures::story_of;
use crate::support::http_requests::{
    fetch_busy_status, fetch_part, fetch_status_label, post_action, post_empty, post_form,
    post_on_last_message, wait_settled,
};
use crate::SettingsTestGuard;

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
    padding: 2_000,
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

/// A player's speech of about 750 tokens, past the stand-in of the write ahead.
const INPUT_PAST_THE_RESERVE: &str = "I stand up so that the whole room can hear me, \
and I tell the caravan master that his drivers will not take the wagons into the marsh \
tonight, whatever he pays them. I remind him that the bridge at Harrow fell two nights ago, \
that the flood has not gone down since, and that the smuggler path was never meant for \
wagons in the first place. I tell him what Mara told me: that the path is narrow, that the \
water stands knee deep on the best day of the year, and that the reeds hide the holes where \
a mule can break a leg. I ask him how many mules he can afford to lose, and how many \
drivers. Then I turn to the drivers themselves and ask which of them has walked the marsh \
before, and nobody answers. I tell them that I have, once, in the dry season, with a guide \
who knew every stone, and that it still took us a whole day to cross. I say that we can wait \
one more day at the inn, that the innkeeper has room and bread enough, and that at first \
light Mara and I will ride to the ford below Harrow to see whether the water has gone down. \
If the ford is passable, the wagons go that way and lose nothing but a morning. If it is \
not, we hire a guide, we unload the heaviest crates, and we take the marsh path in daylight, \
with the mules on short ropes and a lantern at the front and the back. I tell the caravan \
master that I will pay for the guide myself, out of my share, and that he can keep his \
coins. I tell him that a day lost is nothing beside a wagon lost, and that the buyers in the \
north will wait for their cloth if they want it at all. Then I look at the stranger by the \
fire, who has not moved, and I ask him, loud enough for everyone, which way he came, and \
whether he saw the ford on his road. I wait for his answer with my hand on the table, next \
to my coins, and I do not sit down until he speaks. When he does not, I tell the room that a \
man who will not say where he came from does not ride with this caravan, and I ask the \
innkeeper to give him a room as far from the stables as the house allows.";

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

    /// A story whose next Narration brings it near its cut: see `story_near_a_cut_app`.
    fn near_a_cut(model: ScriptedModel) -> Self {
        let model = Arc::new(model);
        let (app, state, storage, game) =
            story_near_a_cut_app(Arc::clone(&model), TestDataBuilder::default_test().build());
        Self::of(model, app, state, storage, game)
    }

    /// The new Messages number on from the story, so each Message keeps a text of its own.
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
    /// history, so the story first grows by `NEXT_CUT_PADDING` Messages. That Action of a
    /// cut story then makes one writer call: the script must hold its reply, see
    /// `NEXT_ENTRY`, and that Action's Narration, see `NEXT_NARRATION`.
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

/// One read of the story. A test that looks at many Messages of a long story reads it once:
/// each read of a story of 2,000 Messages takes a large part of a second.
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

    /// The ids of the Messages that the writer's prompt holds, in the order of the story.
    fn transcribed_ids(&self, writer: &ModelCall) -> Vec<u64> {
        let prompt = writer.user_prompt();
        self.ids()
            .into_iter()
            .filter(|id| prompt.contains(&format!("[#{id} ")))
            .collect()
    }

    /// The token count of one Message in a history cut: the engine's own count, as the
    /// `HistoryCut` takes it from the text of the Message.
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

/// The writer calls of a Job before its first narrator call: the writer of the cut.
fn writer_calls_before_the_narration(calls: &[ModelCall]) -> Vec<ModelCall> {
    let narration = calls
        .iter()
        .position(|call| call.role == Role::Narrator)
        .unwrap_or_else(|| panic!("a narrator call in {:?}", roles(calls)));
    writer_calls(&calls[..narration])
}

/// The prompt of a narrator call after its `<StoryMemory>` block: the history and what
/// follows it.
fn after_the_block(narrator: &ModelCall) -> String {
    let prompt = narrator.user_prompt();
    match prompt.split_once("</StoryMemory>") {
        Some((_, rest)) => rest.to_string(),
        None => prompt,
    }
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

/// `later` scripts the replies after that Action's.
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

// [docs/specs/story_memory.md] SCENARIO: 46.1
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

// [docs/specs/story_memory.md] SCENARIO: 46.2
#[tokio::test]
async fn test_an_action_that_drops_no_new_message_shows_the_memory_entries_again() {
    let _guard = SettingsTestGuard::new();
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

    let calls = story.calls_of_action("wait").await;

    assert_eq!(roles(&calls), [Role::Narrator, Role::Quantifier]);
    let block = narrator_block(&of_role(&calls, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the narrator's prompt holds the same memory entry: {block}"
    );
    let next = story.calls_of_action("listen").await;
    assert_eq!(roles(&next), [Role::Narrator, Role::Quantifier]);
    assert_eq!(
        narrator_block(&of_role(&next, Role::Narrator)),
        Some(block),
        "the new Narration shows the same block"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.3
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

// [docs/specs/story_memory.md] SCENARIO: 46.11
#[tokio::test]
async fn test_the_writer_call_asks_for_no_more_than_the_connection_ceiling_and_names_the_game() {
    const CEILING: u32 = 700;
    const { assert!(CEILING < MEMORY_WRITER_ANSWER_TOKENS) };
    let model = Arc::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around."),
    );
    let connection = LlmConnection {
        max_tokens_ceiling: Some(CEILING),
        max_history_tokens: ONE_CUT.history,
        ..story_connection(Some(ONE_CUT.window))
    };
    let (app, state, storage, game) = padded_story_app_over(
        Arc::clone(&model),
        connection,
        TestDataBuilder::default_test().build(),
        ONE_CUT.padding,
    );
    let story = StoryApp::of(model, app, state, storage, game);

    let capped = of_role(&story.calls_of_action("look").await, Role::StoryMemory);

    assert_eq!(
        capped.settings.max_tokens, CEILING,
        "the writer call asks for the ceiling, not the answer size of a writer call"
    );
    assert_eq!(
        capped.settings.game,
        Some(story.game),
        "the writer call names the Game, so the provider keeps one session for it"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.13
#[tokio::test]
async fn test_one_cut_writes_at_most_one_history_space() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .story_memory(scene(FIRST_ENTRY))
            .turn("You look around.")
            // The Job writes ahead the next history space of the Messages that left.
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

// [docs/specs/story_memory.md] SCENARIO: 46.14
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

// [docs/specs/story_memory.md] SCENARIO: 46.15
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

// [docs/specs/story_memory.md] SCENARIO: 46.4
#[tokio::test]
async fn test_a_history_inside_its_space_shows_no_story_memory() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/story_memory.md] SCENARIO: 46.16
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

/// Gives the ids the writer calls missed.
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

// [docs/specs/story_memory.md] SCENARIO: 46.5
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

// [docs/specs/story_memory.md] SCENARIO: 46.6
#[tokio::test]
async fn test_a_memory_entry_cut_off_at_the_limit_on_both_tries_keeps_the_earlier_one() {
    const CUT_OFF: &str = r#"{"entries": [{"from": 1, "to": 1, "time": "Day 2, mor"#;
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/story_memory.md] SCENARIO: 46.7
#[tokio::test]
async fn test_the_impersonate_call_shows_the_story_memory() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/story_memory.md] SCENARIO: 46.8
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

/// The id of the last Narration and the index of the Swipe a switch control of
/// the story log offers.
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

// [docs/specs/story_memory.md] SCENARIO: 46.9
#[tokio::test]
async fn test_a_swipe_switch_gives_the_entries_of_that_swipe_back() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/story_memory.md] SCENARIO: 46.10
#[tokio::test]
async fn test_a_delete_of_the_last_message_gives_the_older_entries_back() {
    let _guard = SettingsTestGuard::new();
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

// [docs/specs/story_memory.md] SCENARIO: 46.12
#[tokio::test]
async fn test_the_event_narration_call_shows_the_story_memory() {
    let character = TestCharacter::with_times_met_trigger(
        "character_1",
        "Test Character",
        ComparisonOperator::Eq,
        0,
    );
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
            .build(),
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

/// The Inputs of the write-ahead scenarios hold the size their names give, against the
/// stand-in of the write ahead.
fn assert_the_inputs_hold_their_sizes() {
    let tokens = |text: &str| estimate_tokens(text) + MESSAGE_OVERHEAD_TOKENS;
    assert!(
        tokens(INPUT_WITHIN_THE_RESERVE) < NEXT_INPUT_RESERVE_TOKENS,
        "the Input within the reserve is under the stand-in"
    );
    assert!(
        tokens(INPUT_PAST_THE_RESERVE) > NEXT_INPUT_RESERVE_TOKENS,
        "the Input past the reserve is over the stand-in"
    );
}

/// A player's speech as long as the stand-in of the write ahead, so the next cut is the
/// one the write ahead planned.
fn input_as_long_as_the_reserve() -> String {
    INPUT_PAST_THE_RESERVE
        .chars()
        .take(NEXT_INPUT_RESERVE_TOKENS * CHARS_PER_TOKEN)
        .collect()
}

/// The Job of `look` writes the entry `FIRST_ENTRY` ahead. Gives the ids of the Messages
/// that its writer call held.
async fn look_writes_ahead(story: &StoryApp) -> Vec<u64> {
    let calls = story.calls_of_action("look").await;
    assert_eq!(
        roles(&calls),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory],
        "the Job writes the memory entries after the Narration"
    );
    story.transcribed_ids(&of_role(&calls, Role::StoryMemory))
}

async fn edit_history_space(story: &StoryApp, tokens: u32) {
    let edited = post_form(
        &story.app,
        "/connections/narration-conn/edit",
        &format!(
            "conn_name=Story&conn_provider=mock&conn_model=mock-model&conn_api_key=\
             &conn_base_url=&conn_max_context_tokens={WIDE_WINDOW}\
             &conn_max_history_tokens={tokens}"
        ),
    )
    .await;
    assert_eq!(edited.status(), StatusCode::OK, "the Connection edit saves");
}

// [docs/specs/story_memory.md] SCENARIO: 46.17
#[tokio::test]
async fn test_a_narration_before_a_cut_writes_the_entries_after_it_is_saved() {
    assert_the_inputs_hold_their_sizes();
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .turn("Mara nods slowly."),
    );

    let written = look_writes_ahead(&story).await;

    assert!(
        !written.is_empty() && story.read().ids().starts_with(&written),
        "the writer's prompt holds the oldest Messages of the story: {written:?}"
    );
    let calls = story.calls_of_action(&input_as_long_as_the_reserve()).await;
    assert!(
        writer_calls_before_the_narration(&calls).is_empty(),
        "no writer call before the narrator call: {:?}",
        roles(&calls)
    );
    let narrator = of_role(&calls, Role::Narrator);
    let block = narrator_block(&narrator).expect("a story memory block");
    assert!(
        between(&block, "<MemoryEntries>\n", "\n</MemoryEntries>")
            .is_some_and(|entries| entries.contains(FIRST_ENTRY)),
        "the narrator's prompt holds the memory entry in <MemoryEntries>: {block}"
    );
    let history = after_the_block(&narrator);
    let read = story.read();
    for id in &written {
        assert!(
            !history.contains(read.message(*id).text()),
            "the history holds none of the Messages the entry covers: #{id}"
        );
    }
}

// [docs/specs/story_memory.md] SCENARIO: 46.18
#[tokio::test]
async fn test_while_the_write_ahead_runs_the_log_shows_the_narration_and_the_game_is_busy() {
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY)),
    );
    let hold = story.model.hold(Role::StoryMemory);

    assert!(post_action(&story.app, "look").await.status().is_success());
    assert!(
        hold.wait_started(2000),
        "the Job reaches the writer call after the Narration"
    );

    let log = fetch_part(&story.app, "story-log").await;
    assert!(
        log.contains(NEAR_A_CUT_NARRATION),
        "the story log shows the Narration: {log}"
    );
    let narration = story
        .read()
        .messages
        .pop()
        .expect("the Job saved its Narration");
    assert_eq!(narration.text(), NEAR_A_CUT_NARRATION);
    assert_story_log_ends_with_message(&log, narration.id, "the Narration is the newest entry");
    assert_eq!(
        story_memory_line_of(&log).as_deref(),
        Some("Writing the story memory…"),
        "the story log ends with the story memory line, under the Narration: {log}"
    );
    let send = fetch_part(&story.app, "send-control").await;
    assert!(
        send.contains("Writing memory…") && send.contains(" disabled"),
        "Send renders disabled and names the write: {send}"
    );
    assert_eq!(
        fetch_status_label(&story.app).await,
        "Writing the story memory...",
        "the status display names the write"
    );
    assert_eq!(
        post_action(&story.app, "wait").await.status(),
        StatusCode::CONFLICT,
        "a second Action is refused while the write ahead runs"
    );
    hold.release();
    story.settle().await;

    let log = fetch_part(&story.app, "story-log").await;
    assert!(
        !log.contains("story-memory-line"),
        "the line leaves once the Game is idle: {log}"
    );
    let send = fetch_part(&story.app, "send-control").await;
    assert!(
        send.contains("Send") && !send.contains(" disabled"),
        "Send renders enabled again: {send}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.19
#[tokio::test]
async fn test_an_input_past_the_reserve_leaves_the_rest_to_the_writer_before_the_narration() {
    assert_the_inputs_hold_their_sizes();
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .story_memory(scene(SECOND_ENTRY))
            .turn("The caravan master scowls."),
    );
    let written = look_writes_ahead(&story).await;
    let covered = *written.last().expect("the write ahead holds Messages");

    let calls = story.calls_of_action(INPUT_PAST_THE_RESERVE).await;

    let writers = writer_calls_before_the_narration(&calls);
    assert_eq!(writers.len(), 1, "one writer call before the narrator call");
    let read = story.read();
    let rest = read.transcribed_ids(&writers[0]);
    assert_eq!(
        rest.first(),
        Some(&(covered + 1)),
        "the writer starts after the Messages that the entry covers"
    );
    let history = after_the_block(&of_role(&calls, Role::Narrator));
    for id in &rest {
        assert!(
            !history.contains(read.message(*id).text()),
            "each Message the writer holds leaves the history: #{id}"
        );
    }
    assert!(
        previous_entry(&writers[0]).is_some_and(|entry| entry.contains(FIRST_ENTRY)),
        "the writer's previous entry is the memory entry written ahead"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.20
#[tokio::test]
async fn test_an_entry_whose_messages_are_all_in_the_history_stays_out_of_the_prompt() {
    let _guard = SettingsTestGuard::new();
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .turn("You wait.")
            .turn("Mara nods slowly."),
    );
    look_writes_ahead(&story).await;
    edit_history_space(&story, 12_000).await;

    let widened = story.calls_of_action("wait").await;

    assert_eq!(roles(&widened), [Role::Narrator, Role::Quantifier]);
    assert!(
        !of_role(&widened, Role::Narrator)
            .user_prompt()
            .contains(FIRST_ENTRY),
        "the narrator's prompt does not hold the entry"
    );
    edit_history_space(&story, 6_000).await;
    let narrowed = story.calls_of_action(INPUT_WITHIN_THE_RESERVE).await;
    assert!(
        narrator_block(&of_role(&narrowed, Role::Narrator))
            .is_some_and(|block| block.contains(FIRST_ENTRY)),
        "the narrator's prompt holds the entry once its Messages left the history"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.21
#[tokio::test]
async fn test_a_retry_does_not_show_the_entries_written_ahead_for_the_retried_narration() {
    let _guard = SettingsTestGuard::new();
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(SECOND_ENTRY))
            .turn("Mara nods slowly."),
    );
    let written = look_writes_ahead(&story).await;
    let seen = story.model.calls().len();

    assert!(
        post_on_last_message(&story.app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    story.settle().await;

    let retry = story.calls_since(seen);
    assert_eq!(
        roles(&retry),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory],
        "the Retry writes ahead after its Narration"
    );
    assert!(
        !of_role(&retry, Role::Narrator)
            .user_prompt()
            .contains(FIRST_ENTRY),
        "the Retry does not show the entry written ahead for the retried Narration"
    );
    assert_eq!(
        story.transcribed_ids(&of_role(&retry, Role::StoryMemory)),
        written,
        "the Retry writes ahead for the same Messages"
    );
    let (message, index) = switch_target(&fetch_part(&story.app, "story-log").await);
    assert_eq!(index, 0, "the switch goes back to the first Swipe");
    let switched = post_empty(&story.app, &format!("/message/{message}/swipe/{index}")).await;
    assert!(switched.status().is_success(), "the switch answers");
    let next = story.calls_of_action(INPUT_WITHIN_THE_RESERVE).await;
    let block = narrator_block(&of_role(&next, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the next Action shows the entry of the first Swipe: {block}"
    );
    assert_block_lacks(&block, SECOND_ENTRY);
}

// [docs/specs/story_memory.md] SCENARIO: 46.22
#[tokio::test]
async fn test_a_failed_write_ahead_keeps_the_narration_and_leaves_the_rest_to_the_next_job() {
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .failed(Role::StoryMemory)
            .failed(Role::StoryMemory)
            .story_memory(scene(FIRST_ENTRY))
            .turn("Mara nods slowly."),
    );

    let calls = story.calls_of_action("look").await;

    assert_eq!(
        roles(&calls),
        [
            Role::Narrator,
            Role::Quantifier,
            Role::StoryMemory,
            Role::StoryMemory
        ],
        "the writer call after the Narration fails on both tries"
    );
    assert!(
        story_of(&story.state)
            .last()
            .is_some_and(|message| message.text() == NEAR_A_CUT_NARRATION),
        "the Narration is saved"
    );
    assert_eq!(
        fetch_status_label(&story.app).await,
        "Ready",
        "the Game is idle"
    );
    assert_banner_names_the_story_memory(&story).await;
    let failed = story.transcribed_ids(&of_role(&calls, Role::StoryMemory));

    let next = story.calls_of_action(INPUT_WITHIN_THE_RESERVE).await;

    let writers = writer_calls_before_the_narration(&next);
    assert_eq!(writers.len(), 1, "one writer call before the narrator call");
    assert_eq!(
        story.transcribed_ids(&writers[0]).first(),
        failed.first(),
        "the writer starts at the first Message of the failed call"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.23
#[tokio::test]
async fn test_the_job_of_an_impersonate_writes_ahead_for_the_narration_that_answers_it() {
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .narration(INPUT_PAST_THE_RESERVE)
            .after_narration(analysis_report(&[], None))
            .story_memory(scene(FIRST_ENTRY))
            .turn("The room falls silent."),
    );

    let calls = story.calls_of_action("/impersonate").await;

    assert_eq!(
        roles(&calls),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory],
        "the Impersonate Job writes the memory entries after the Input is saved"
    );
    let next = story.calls_of_action("").await;
    assert!(
        writer_calls_before_the_narration(&next).is_empty(),
        "the Continue makes no writer call before its narrator call: {:?}",
        roles(&next)
    );
    assert!(
        narrator_block(&of_role(&next, Role::Narrator))
            .is_some_and(|block| block.contains(FIRST_ENTRY)),
        "the Continue's narrator call shows the entry written ahead"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.24
#[tokio::test]
async fn test_a_job_that_ends_with_a_failure_line_writes_nothing_ahead() {
    let character = TestCharacter::with_times_met_trigger(
        "character_1",
        "Test Character",
        ComparisonOperator::Eq,
        0,
    );
    let model = Arc::new(
        ScriptedModel::new()
            .narration(NEAR_A_CUT_NARRATION)
            .after_narration(analysis_report(&["character_1"], None))
            .failed(Role::Trigger),
    );
    let (app, state, storage, game) = story_near_a_cut_app(
        Arc::clone(&model),
        TestDataBuilder::default_test()
            .characters(vec![character])
            .build(),
    );
    let story = StoryApp::of(model, app, state, storage, game);

    let calls = story.calls_of_action("look").await;

    let status = fetch_busy_status(&story.app).await;
    assert!(
        status.contains("The event narration failed."),
        "the status display answers with the failure line of the event Narration: {status}"
    );
    assert_eq!(
        roles(&calls),
        [Role::Narrator, Role::Quantifier, Role::Trigger],
        "no writer call after the narrator call"
    );
}
