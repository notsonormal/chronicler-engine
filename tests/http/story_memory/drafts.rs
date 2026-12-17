use super::write_ahead::edit_history_space;
use super::*;
use crate::rewrite::{assert_accepted, assert_turn, form_text, panel_of};
use crate::support::app_wiring::{INPUT_SHORTER_THAN_THE_STAND_IN, NEAR_A_CUT_NARRATION};
use crate::support::http_requests::{
    fetch_status_label, post_form, response_body, wait_for_jobs, wait_idle,
};

pub(super) const REQUEST: &str = "Shorter";
pub(super) const DRAFT: &str = "A shorter telling.";

/// A story whose history space keeps every Message but the last Narration and the next
/// Input: its first Action writes ahead an entry that covers that Narration itself.
pub(super) const TIGHT: Shape = Shape {
    window: WIDE_WINDOW,
    history: Some(600),
    padding: 3,
};

/// A Draft as long as `NEAR_A_CUT_NARRATION`, so the write ahead of its Swipe drops the
/// Narration that it replaces.
pub(super) fn long_draft() -> String {
    NEAR_A_CUT_NARRATION.replace("Mara", "Ilse")
}

impl StoryApp {
    fn last_id(&self) -> u64 {
        story_of(&self.state)
            .last()
            .expect("the Game holds a story")
            .id
    }

    fn swipe_count(&self, message: u64) -> usize {
        self.read().message(message).swipes.len()
    }

    pub(super) async fn calls_of_draft(&self, message: u64, request: &str) -> Vec<ModelCall> {
        let seen = self.model.calls().len();
        assert_accepted(self.send_request(message, request).await, "POST /rewrite").await;
        self.settle().await;
        self.calls_since(seen)
    }

    async fn send_request(
        &self,
        message: u64,
        request: &str,
    ) -> axum::response::Response<axum::body::Body> {
        post_form(
            &self.app,
            "/rewrite",
            &format!("message={message}&request={}", form_text(request)),
        )
        .await
    }

    pub(super) async fn calls_of_use(&self, message: u64, text: &str) -> Vec<ModelCall> {
        let draft = self
            .state
            .game_view_query
            .rewrite_panel(self.game, message)
            .expect("the panel reads")
            .expect("the story holds the Message")
            .chat
            .requests
            .iter()
            .flat_map(|request| &request.drafts)
            .find(|draft| draft.text == text)
            .unwrap_or_else(|| panic!("the chat holds the Draft {text:?}"))
            .id;
        let seen = self.model.calls().len();
        let used = post_form(
            &self.app,
            "/rewrite/use",
            &format!("message={message}&draft={draft}"),
        )
        .await;
        assert_accepted(used, "POST /rewrite/use").await;
        self.settle().await;
        self.calls_since(seen)
    }

    fn tokens_before(&self, message: u64) -> usize {
        let read = self.read();
        read.ids()
            .into_iter()
            .filter(|id| *id < message)
            .map(|id| read.cut_tokens(id))
            .sum()
    }
}

fn first_history_entry(story: &StoryApp, history: &str) -> String {
    story_of(&story.state)
        .into_iter()
        .map(|message| message.text().to_string())
        .find(|text| history.contains(&format!("{text}\n")))
        .expect("the prompt holds a history")
}

// [docs/specs/story_memory.md] SCENARIO: 46.28
#[tokio::test]
async fn test_a_draft_call_shows_the_entries_of_a_retry_and_of_its_own_swipe() {
    let story = story_after_two_cuts(|model| model.narration(DRAFT)).await;
    let narration = story.last_id();

    let calls = story.calls_of_draft(narration, REQUEST).await;

    assert_eq!(
        roles(&calls),
        [Role::Narrator],
        "no story memory writer call"
    );
    let prompt = calls[0].user_prompt();
    let (before_the_block, _) = prompt
        .split_once("<StoryMemory>")
        .expect("the Draft call's prompt holds a <StoryMemory> block");
    let (_, after_the_block) = prompt.split_once("</StoryMemory>").expect("the block ends");
    let first = first_history_entry(&story, after_the_block);
    assert!(
        !before_the_block.contains(&first),
        "the block stands before the first history entry: {prompt}"
    );
    let block = narrator_block(&calls[0]).expect("the block");
    assert_in_order(&block, &[FIRST_ENTRY, SECOND_ENTRY]);
}

// [docs/specs/story_memory.md] SCENARIO: 46.29
#[tokio::test]
async fn test_a_draft_job_writes_the_entries_of_its_cut_first_and_the_next_action_shows_them() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .turn("You look around.")
            .story_memory(scene(FIRST_ENTRY))
            .narration(DRAFT)
            .turn("Mara nods slowly."),
        FITTING,
    );
    story.act("look").await;
    let narration = story.last_id();
    let before = u32::try_from(story.tokens_before(narration)).expect("a small story");
    edit_history_space(&story, before - 100).await;

    let calls = story.calls_of_draft(narration, REQUEST).await;

    assert_eq!(
        roles(&calls),
        [Role::StoryMemory, Role::Narrator],
        "the writer runs before the Draft call"
    );
    let written = story.transcribed_ids(&calls[0]);
    let block = narrator_block(&calls[1]).expect("a story memory block");
    assert!(
        between(&block, "<MemoryEntries>\n", "\n</MemoryEntries>")
            .is_some_and(|entries| entries.contains(FIRST_ENTRY)),
        "the Draft call's prompt holds the new entry in <MemoryEntries>: {block}"
    );
    assert_eq!(
        story.swipe_count(narration),
        1,
        "the Narration keeps 1 Swipe"
    );

    let next = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;

    let block = narrator_block(&of_role(&next, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the next Action shows the entry: {block}"
    );
    for writer in writer_calls(&next) {
        let again = story.transcribed_ids(&writer);
        assert!(
            again.iter().all(|id| !written.contains(id)),
            "no writer call for the Messages of the entry: {again:?}"
        );
    }
}

// [docs/specs/story_memory.md] SCENARIO: 46.30
#[tokio::test]
async fn test_a_swipe_made_from_a_draft_shows_the_entries_of_the_swipe_it_came_from() {
    let (story, _) = story_after_one_cut(|model| {
        model
            .narration(DRAFT)
            .after_narration(analysis_report(&[], None))
            .turn(NEXT_NARRATION)
    })
    .await;
    let narration = story.last_id();
    let drafted = story.calls_of_draft(narration, REQUEST).await;
    assert_eq!(
        roles(&drafted),
        [Role::Narrator],
        "the Draft Job writes no entry"
    );

    let used = story.calls_of_use(narration, DRAFT).await;

    assert_eq!(
        roles(&used),
        [Role::Quantifier],
        "a Quantifier call and no story memory writer call"
    );
    let next = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;
    assert!(
        writer_calls_before_the_narration(&next).is_empty(),
        "no writer call before the narrator call: {:?}",
        roles(&next)
    );
    let block = narrator_block(&of_role(&next, Role::Narrator)).expect("a story memory block");
    assert!(
        between(&block, "<MemoryEntries>\n", "\n</MemoryEntries>")
            .is_some_and(|entries| entries.contains(FIRST_ENTRY)),
        "the narrator's prompt holds the entry of the first Swipe in <MemoryEntries>: {block}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 46.31
#[tokio::test]
async fn test_a_swipe_made_from_a_draft_leaves_out_an_entry_of_itself_and_writes_it_again() {
    let draft = long_draft();
    let story = StoryApp::new(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .narration(draft.clone())
            .after_narration(analysis_report(&[], None))
            .story_memory(scene(SECOND_ENTRY))
            .turn(NEXT_NARRATION)
            .story_memory(scene(THIRD_ENTRY))
            .optional(),
        TIGHT,
    );
    let calls = story.calls_of_action("look").await;
    let narration = story.last_id();
    assert_eq!(
        roles(&calls),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory],
        "the Job writes ahead"
    );
    assert!(
        story
            .transcribed_ids(&of_role(&calls, Role::StoryMemory))
            .contains(&narration),
        "the entry written ahead covers the Narration itself"
    );
    let drafted = story.calls_of_draft(narration, REQUEST).await;
    assert_eq!(
        roles(&drafted),
        [Role::Narrator],
        "the Draft Job writes no entry"
    );

    let used = story.calls_of_use(narration, &draft).await;

    assert_eq!(
        roles(&used),
        [Role::Quantifier, Role::StoryMemory],
        "after the Quantifier, the writer writes ahead"
    );
    let writer = used[1].user_prompt();
    assert!(
        writer.contains(&draft) && !writer.contains(NEAR_A_CUT_NARRATION),
        "the writer's prompt holds the Draft and not the first Swipe: {writer}"
    );
    let switched = post_empty(&story.app, &format!("/message/{narration}/swipe/0")).await;
    assert!(switched.status().is_success(), "the switch answers");
    let next = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;
    let block = narrator_block(&of_role(&next, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the narrator's prompt holds the entry of the first Swipe: {block}"
    );
    assert_block_lacks(&block, SECOND_ENTRY);
}

// [docs/specs/story_memory.md] SCENARIO: 46.32
#[tokio::test]
async fn test_a_stop_during_the_writer_of_a_draft_job_keeps_the_entries_of_the_calls_before_it() {
    let story = StoryApp::new(
        ScriptedModel::new()
            .turn("You look around.")
            .story_memory(scene(FIRST_ENTRY))
            .story_memory(scene(THIRD_ENTRY))
            .optional()
            .story_memory(scene(SECOND_ENTRY))
            .turn(NEXT_NARRATION),
        FITTING,
    );
    story.act("look").await;
    let narration = story.last_id();
    // The cut of the Draft prompt drops more than one writer call holds.
    edit_history_space(&story, 6_000).await;
    let first = story.model.hold(Role::StoryMemory);
    assert_accepted(
        story.send_request(narration, REQUEST).await,
        "POST /rewrite",
    )
    .await;
    assert!(first.wait_started(5000), "the first writer call starts");
    let second = story.model.hold(Role::StoryMemory);
    first.release();
    assert!(second.wait_started(5000), "the second writer call starts");
    assert_eq!(
        fetch_status_label(&story.app).await,
        "Writing the story memory…"
    );

    let stopped = post_empty(&story.app, "/status/reset-busy").await;
    assert_eq!(
        response_body(stopped).await,
        "reset",
        "the stop answers reset"
    );
    assert!(wait_idle(&story.state, 2000).await, "the Game is idle");
    second.release();
    assert!(second.wait_taken(2000), "the held writer answer arrives");
    assert!(wait_for_jobs(&story.state, 2000).await, "the late Job ends");

    assert_eq!(
        story.swipe_count(narration),
        1,
        "the Narration keeps 1 Swipe"
    );
    let next = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;
    let block = narrator_block(&of_role(&next, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the next Action shows the entry of the first writer call: {block}"
    );
    assert_block_lacks(&block, THIRD_ENTRY);
    let panel = panel_of(&story.app, narration).await;
    assert_turn(&panel, 0, REQUEST, None);
}
