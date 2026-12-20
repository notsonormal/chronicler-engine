use chronicler_engine::application::prompting::token_budget::{CHARS_PER_TOKEN, STAND_IN_INPUT_TOKENS};

use super::*;
use chronicler_engine::adapters::driven::storage::{TestOverride, TxWrite};
use crate::support::app_wiring::{
    story_near_a_cut_app, INPUT_SHORTER_THAN_THE_STAND_IN, NEAR_A_CUT_HISTORY_TOKENS,
    NEAR_A_CUT_NARRATION,
};
use crate::support::http_assertions::{assert_controls, story_changing_controls, story_memory_line_of};
use crate::support::http_assertions::assert_still_thinking;
use crate::support::http_requests::{fetch_busy_status, fetch_status_label, post_form, response_body};

pub(super) const INPUT_LONGER_THAN_THE_STAND_IN: &str = "I stand up so that the whole room can hear me, \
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

impl StoryApp {
    pub(super) fn near_a_cut(model: ScriptedModel) -> Self {
        Self::near_a_cut_over(model, empty_sqlite_storage())
    }

    fn near_a_cut_over(model: ScriptedModel, storage: Storage) -> Self {
        let model = Arc::new(model);
        let (app, state, storage, game) = story_near_a_cut_app(
            Arc::clone(&model),
            TestDataBuilder::default_test().build(),
            storage,
        );
        Self::of(model, app, state, storage, game)
    }
}

fn after_the_block(narrator: &ModelCall) -> String {
    let prompt = narrator.user_prompt();
    match prompt.split_once("</StoryMemory>") {
        Some((_, rest)) => rest.to_string(),
        None => prompt,
    }
}

fn assert_the_inputs_hold_their_sizes() {
    let tokens = |text: &str| estimate_tokens(text) + MESSAGE_OVERHEAD_TOKENS;
    assert!(
        tokens(INPUT_SHORTER_THAN_THE_STAND_IN) < STAND_IN_INPUT_TOKENS,
        "the shorter Input is under the stand-in"
    );
    assert!(
        tokens(INPUT_LONGER_THAN_THE_STAND_IN) > STAND_IN_INPUT_TOKENS,
        "the longer Input is over the stand-in"
    );
}

fn input_as_long_as_the_stand_in() -> String {
    INPUT_LONGER_THAN_THE_STAND_IN
        .chars()
        .take(STAND_IN_INPUT_TOKENS * CHARS_PER_TOKEN)
        .collect()
}

async fn look_writes_ahead(story: &StoryApp) -> Vec<u64> {
    let calls = story.calls_of_action("look").await;
    assert_eq!(
        roles(&calls),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory],
        "the Job writes the memory entries after the Narration"
    );
    story.transcribed_ids(&of_role(&calls, Role::StoryMemory))
}

pub(super) async fn edit_history_space(story: &StoryApp, tokens: u32) {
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

// [docs/specs/story_memory.md] SCENARIO: 18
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
    let calls = story
        .calls_of_action(&input_as_long_as_the_stand_in())
        .await;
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

/// The Narration of the write ahead has one Swipe, so its Previous swipe control is disabled.
fn edit_delete_and_retry(story_log: &str) -> Vec<(&'static str, Vec<String>)> {
    let mut controls = story_changing_controls(story_log);
    controls.retain(|(kind, _)| *kind != "Previous swipe");
    controls
}

// [docs/specs/story_memory.md] SCENARIO: 19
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
    assert_controls(
        &edit_delete_and_retry(&log),
        true,
        "the write ahead holds the Game",
    );
    let send = fetch_part(&story.app, "send-control").await;
    let more = fetch_part(&story.app, "more-actions-control").await;
    assert!(
        send.contains(r#"id="submit-btn""#)
            && !send.contains(" disabled")
            && !send.contains("Generating")
            && !send.contains("icon-spin")
            && send.contains(r#"id="stop-btn""#)
            && !more.contains(" disabled"),
        "Send and More actions render enabled beside Stop with no spinner: {send} {more}"
    );
    assert_eq!(
        fetch_status_label(&story.app).await,
        "Writing the story memory…",
        "the status display names the write"
    );
    assert_eq!(
        post_form(
            &story.app,
            "/swipe/new",
            &format!("message={}", narration.id)
        )
        .await
        .status(),
        StatusCode::CONFLICT,
        "story-changing Retry is refused while the write ahead runs"
    );
    hold.release();
    story.settle().await;

    let log = fetch_part(&story.app, "story-log").await;
    assert!(
        !log.contains("story-memory-line"),
        "the line leaves once the Game is idle: {log}"
    );
    assert_controls(&edit_delete_and_retry(&log), false, "the write ahead ended");
    let send = fetch_part(&story.app, "send-control").await;
    assert!(
        send.contains(r#"id="submit-btn""#)
            && !send.contains(" disabled")
            && !send.contains("stop-btn"),
        "Send renders enabled without Stop again: {send}"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 20
#[tokio::test]
async fn test_an_input_longer_than_the_stand_in_leaves_the_rest_to_the_writer_before_the_narration()
{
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

    let calls = story.calls_of_action(INPUT_LONGER_THAN_THE_STAND_IN).await;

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

// [docs/specs/story_memory.md] SCENARIO: 21
#[tokio::test]
async fn test_an_entry_whose_messages_are_all_in_the_history_stays_out_of_the_prompt() {
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .turn("You wait.")
            .turn("Mara nods slowly."),
    );
    look_writes_ahead(&story).await;
    edit_history_space(&story, 2 * NEAR_A_CUT_HISTORY_TOKENS).await;

    let widened = story.calls_of_action("wait").await;

    assert_eq!(roles(&widened), [Role::Narrator, Role::Quantifier]);
    assert!(
        !of_role(&widened, Role::Narrator)
            .user_prompt()
            .contains(FIRST_ENTRY),
        "the narrator's prompt does not hold the entry"
    );
    assert_eq!(
        narrator_block(&of_role(&widened, Role::Narrator)),
        None,
        "a story with no cut yet has no block"
    );
    edit_history_space(&story, NEAR_A_CUT_HISTORY_TOKENS).await;
    let narrowed = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;
    assert!(
        narrator_block(&of_role(&narrowed, Role::Narrator))
            .is_some_and(|block| block.contains(FIRST_ENTRY)),
        "the narrator's prompt holds the entry once its Messages left the history"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 22
#[tokio::test]
async fn test_a_retry_does_not_show_the_entries_written_ahead_for_the_retried_narration() {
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
    let next = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;
    let block = narrator_block(&of_role(&next, Role::Narrator)).expect("a story memory block");
    assert!(
        block.contains(FIRST_ENTRY),
        "the next Action shows the entry of the first Swipe: {block}"
    );
    assert_block_lacks(&block, SECOND_ENTRY);
}

// [docs/specs/story_memory.md] SCENARIO: 23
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

    let next = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;

    let writers = writer_calls_before_the_narration(&next);
    assert_eq!(writers.len(), 1, "one writer call before the narrator call");
    assert_eq!(
        story.transcribed_ids(&writers[0]).first(),
        failed.first(),
        "the writer starts at the first Message of the failed call"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 26
#[tokio::test]
async fn test_a_failed_save_of_the_entries_written_ahead_keeps_the_narration_with_no_failure_line()
{
    let (storage, failures) = empty_sqlite_storage().with_test_failures();
    let story = StoryApp::near_a_cut_over(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .story_memory(scene(FIRST_ENTRY))
            .turn("Mara nods slowly."),
        storage,
    );
    failures.set_write(
        TxWrite::InsertMemoryEntries,
        TestOverride::internal("the memory entry save failed"),
    );

    let calls = story.calls_of_action("look").await;

    assert_eq!(
        roles(&calls),
        [Role::Narrator, Role::Quantifier, Role::StoryMemory],
        "the writer call after the Narration answers"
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
    let banner = fetch_part(&story.app, "failure-banner").await;
    assert!(
        !banner.contains("failed"),
        "the failure banner is empty: {banner}"
    );
    let unsaved = story.transcribed_ids(&of_role(&calls, Role::StoryMemory));
    failures.clear_all();

    let next = story.calls_of_action(INPUT_SHORTER_THAN_THE_STAND_IN).await;

    let writers = writer_calls_before_the_narration(&next);
    assert_eq!(writers.len(), 1, "one writer call before the narrator call");
    assert_eq!(
        story.transcribed_ids(&writers[0]).first(),
        unsaved.first(),
        "the writer starts at the first Message of the call whose entries failed to save"
    );
}

// [docs/specs/story_memory.md] SCENARIO: 24
#[tokio::test]
async fn test_the_job_of_an_impersonate_writes_ahead_for_the_narration_that_answers_it() {
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .narration(INPUT_LONGER_THAN_THE_STAND_IN)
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

// [docs/specs/story_memory.md] SCENARIO: 44
#[tokio::test]
async fn test_an_impersonate_job_holds_send_during_its_write_ahead() {
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .narration(INPUT_LONGER_THAN_THE_STAND_IN)
            .after_narration(analysis_report(&[], None))
            .story_memory(scene(FIRST_ENTRY))
            .turn("The room falls silent."),
    );
    let hold = story.model.hold(Role::StoryMemory);
    assert!(
        post_action(&story.app, "/impersonate")
            .await
            .status()
            .is_success()
    );
    assert!(
        hold.wait_started(2000),
        "the Job reaches the writer call after the Input"
    );

    let refused = post_action(&story.app, "look").await;

    assert_eq!(refused.status(), StatusCode::CONFLICT);
    assert_still_thinking(&response_body(refused).await);
    assert_eq!(
        fetch_status_label(&story.app).await,
        "Writing the story memory…",
        "the status display names the write"
    );

    hold.release();
    story.settle().await;
    assert!(
        post_action(&story.app, "look").await.status().is_success(),
        "Send is free once the Job ends"
    );
    story.settle().await;
}

// [docs/specs/story_memory.md] SCENARIO: 25
#[tokio::test]
async fn test_a_job_that_ends_with_a_failure_line_writes_nothing_ahead() {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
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
            .trigger(trigger)
            .build(),
        empty_sqlite_storage(),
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

// [docs/specs/story_memory.md] SCENARIO: 33
#[tokio::test]
async fn test_a_second_action_accepted_during_write_ahead_lets_entry_land_on_its_saved_swipe() {
    assert_the_inputs_hold_their_sizes();
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(FIRST_ENTRY))
            .turn("Mara nods slowly.")
            .story_memory(scene(SECOND_ENTRY))
            .optional()
            .turn("You watch the lantern."),
    );
    let hold_wa = story.model.hold(Role::StoryMemory);

    assert!(post_action(&story.app, "look").await.status().is_success());
    assert!(
        hold_wa.wait_started(2000),
        "the first Job reaches its write ahead call"
    );
    let first_swipe = story
        .storage
        .stories()
        .tail(story.game)
        .expect("tail reads")
        .map(|tail| tail.current_at())
        .expect("first Narration Swipe exists");

    let hold_second_narrator = story.model.hold(Role::Narrator);
    let second_resp = post_action(&story.app, "listen").await;
    assert_eq!(
        second_resp.status(),
        StatusCode::OK,
        "a second Action accepts while the write ahead runs"
    );
    assert!(
        hold_second_narrator.wait_started(1000),
        "the second Job starts its narrator call"
    );

    hold_wa.release();
    assert!(
        hold_wa.wait_taken(1000),
        "the held write ahead takes its answer"
    );
    let landed = crate::test_utils::wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(10),
        || async {
            let on_first_swipe = story
                .storage
                .stories()
                .memory_entries_of_swipe(story.game, first_swipe, i64::MAX as u64)
                .expect("swipe memory entries read");
            on_first_swipe
                .iter()
                .any(|entry| entry.what_happened.contains(FIRST_ENTRY))
        },
    )
    .await;
    assert!(
        landed,
        "timed out waiting for write-ahead entry on first saved Swipe {first_swipe:?}"
    );

    hold_second_narrator.release();
    story.settle().await;

    let third_calls = story
        .calls_of_action(&input_as_long_as_the_stand_in())
        .await;
    assert_eq!(
        roles(&third_calls),
        [Role::Narrator, Role::Quantifier],
        "no before-narration writer call runs when the write-ahead entry landed"
    );
    let narrator = of_role(&third_calls, Role::Narrator);
    assert!(
        narrator.user_prompt().contains(FIRST_ENTRY),
        "the later Action reads the write-ahead entry from the first Narration's saved Swipe: {}",
        narrator.user_prompt()
    );
}

// [docs/specs/story_memory.md] SCENARIO: 34
#[tokio::test]
async fn test_overlapping_write_ahead_skips_already_covered_memory_entries() {
    assert_the_inputs_hold_their_sizes();
    let story = StoryApp::near_a_cut(
        ScriptedModel::new()
            .turn(NEAR_A_CUT_NARRATION)
            .story_memory(scene(SECOND_ENTRY))
            .story_memory(scene(FIRST_ENTRY))
            .turn("Mara nods slowly.")
            .turn("You watch the lantern."),
    );
    let hold_wa = story.model.hold(Role::StoryMemory);

    assert!(post_action(&story.app, "look").await.status().is_success());
    assert!(
        hold_wa.wait_started(2000),
        "the first Job reaches its write ahead call"
    );

    let second_resp = post_action(&story.app, INPUT_LONGER_THAN_THE_STAND_IN).await;
    assert_eq!(
        second_resp.status(),
        StatusCode::OK,
        "the second Action is accepted while the write ahead runs"
    );

    let second_saved = crate::test_utils::wait_for_condition_async(
        std::time::Duration::from_secs(2),
        std::time::Duration::from_millis(10),
        || async {
            story
                .storage
                .stories()
                .memory_entries(story.game, None)
                .expect("memory entries read")
                .entries()
                .iter()
                .any(|entry| entry.what_happened.contains(SECOND_ENTRY))
        },
    )
    .await;
    assert!(
        second_saved,
        "timed out waiting for second Job's before-narration entry to save"
    );

    hold_wa.release();
    assert!(
        hold_wa.wait_taken(1000),
        "the delayed write ahead takes its answer"
    );
    story.settle().await;

    let saved = story
        .storage
        .stories()
        .memory_entries(story.game, None)
        .expect("memory entries read");
    assert_eq!(
        saved.entries().len(),
        1,
        "overlapping delayed write ahead must not add a duplicate entry: {:?}",
        saved.entries()
    );
    assert!(
        saved.entries()[0].what_happened.contains(SECOND_ENTRY),
        "the entry saved by the second Job stays: {:?}",
        saved.entries()
    );

    let third_calls = story
        .calls_of_action(&input_as_long_as_the_stand_in())
        .await;
    let narrator = of_role(&third_calls, Role::Narrator);
    assert!(
        narrator.user_prompt().contains(SECOND_ENTRY)
            && !narrator.user_prompt().contains(FIRST_ENTRY),
        "narrator prompt must contain only the non-duplicated entry: {}",
        narrator.user_prompt()
    );
}
