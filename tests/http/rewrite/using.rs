use std::sync::Arc;

use axum::http::StatusCode;
use chronicler_engine::adapters::driven::storage::StorageCall;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::test_support::{
    analysis_report, empty_sqlite_storage, ScriptedModel, TestCharacter, TestDataBuilder, TestMap,
    TestTrigger,
};

use super::{assert_accepted, chat_block, current_text_block, Rewrite, DRAFT_ONE, DRAFT_TWO, NARRATION};
use crate::answer_words::error_lines_of;
use crate::support::app_wiring::{story_near_a_cut_app, NEAR_A_CUT_NARRATION};
use crate::support::http_assertions::assert_still_thinking;
use crate::support::http_fixtures::{room_header_of, seed_offered_set};
use crate::support::http_requests::{
    fetch_busy_status, fetch_part, fetch_status_label, post_action, post_empty, post_form,
    response_body,
};

const WRITER_ENTRY: &str = r#"{"entries": [{"from": 1, "to": 1, "time": "Day 1, evening", "place": "The inn", "took_part": ["Mara"], "others": [], "what_happened": "Mara counted the coins."}]}"#;
const LONGER: &str = "The old door opens with a long, slow creak.";
const SET_A: [&str; 3] = ["Search the desk", "Question the guard", "Leave the hall"];
const SET_B: &str = "<Suggestion>Open the gate</Suggestion>\
<Suggestion>Feed the horse</Suggestion><Suggestion>Climb the tower</Suggestion>";

fn stays() -> String {
    analysis_report(&[], None)
}

fn moves_to(room: &str) -> String {
    analysis_report(&[], Some(room))
}

fn two_rooms() -> chronicler_engine::test_support::TestData {
    TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .build()
}

fn assert_dock_holds(dock: &str, options: &[&str]) {
    for option in options {
        assert!(dock.contains(option), "the dock shows {option:?}: {dock}");
    }
}

// [docs/specs/rewrite.md] SCENARIO: 10
#[tokio::test]
async fn test_a_used_draft_is_the_active_swipe_at_once_and_the_original_stays() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(LONGER).after_narration(stays())).await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Make it longer", LONGER).await;
    let hold = rewrite.model.hold(Role::Quantifier);

    assert_accepted(
        rewrite.use_draft(narration, draft).await,
        "POST /rewrite/use",
    )
    .await;
    assert!(hold.wait_started(2000), "the Quantifier call starts");

    let held = rewrite.message(narration);
    assert_eq!(
        held.swipes.len(),
        2,
        "the Swipe is saved before the Quantifier"
    );
    assert_eq!(held.text(), LONGER);
    assert_eq!(fetch_status_label(&rewrite.app).await, "Quantifying…");
    let refused = post_action(&rewrite.app, "look").await;
    assert_eq!(refused.status(), StatusCode::CONFLICT);
    assert_still_thinking(&response_body(refused).await);

    hold.release();
    rewrite.settle().await;
    let after = rewrite.message(narration);
    assert_eq!(after.swipes[0].text, NARRATION, "the first Swipe stays");
    let panel = rewrite.panel(narration).await;
    assert!(
        panel.contains("<div class=\"rewrite-draft rewrite-used\""),
        "the panel marks the Draft as used: {panel}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 11
#[tokio::test]
async fn test_the_quantifier_reads_the_used_draft_and_can_move_the_player() {
    let rewrite = Rewrite::over(
        two_rooms(),
        ScriptedModel::new()
            .turn(NARRATION)
            .narration(DRAFT_ONE)
            .after_narration(moves_to("room2")),
    );
    rewrite.act("open the door").await;
    assert_eq!(rewrite.room(), "room_1");
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Go next door", DRAFT_ONE).await;

    rewrite.use_and_settle(narration, draft).await;

    let quantifier = rewrite
        .model
        .calls()
        .into_iter()
        .rfind(|call| call.role == Role::Quantifier)
        .expect("a Quantifier call");
    assert!(
        quantifier.user_prompt().contains(DRAFT_ONE),
        "the Quantifier reads the Draft: {}",
        quantifier.user_prompt()
    );
    assert_eq!(rewrite.room(), "room2");
    assert_eq!(
        room_header_of(&rewrite.state, narration).as_deref(),
        Some("Room room2")
    );
    let switched = post_empty(&rewrite.app, &format!("/message/{narration}/swipe/0")).await;
    assert_eq!(switched.status(), StatusCode::OK);
    assert_eq!(
        rewrite.room(),
        "room_1",
        "the first Swipe left the player there"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 12
#[tokio::test]
async fn test_a_draft_used_on_a_narration_makes_new_options_when_options_are_on() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .after_narration(stays())
            .options(SET_B)
    })
    .await;
    rewrite
        .save_game_settings(|settings| settings.options_always_on = true)
        .await;
    seed_offered_set(&rewrite.state, &SET_A);
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;

    rewrite.use_and_settle(narration, draft).await;

    let dock = fetch_part(&rewrite.app, "options-dock").await;
    assert_dock_holds(
        &dock,
        &["Open the gate", "Feed the horse", "Climb the tower"],
    );
    assert!(!dock.contains("Search the desk"), "{dock}");
}

// [docs/specs/rewrite.md] SCENARIO: 13
#[tokio::test]
async fn test_a_draft_used_on_a_narration_empties_the_dock_when_options_are_off() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).after_narration(stays()))
            .await;
    rewrite
        .save_game_settings(|settings| settings.options_always_on = false)
        .await;
    seed_offered_set(&rewrite.state, &SET_A);
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;

    rewrite.use_and_settle(narration, draft).await;

    let dock = fetch_part(&rewrite.app, "options-dock").await;
    assert!(!dock.contains("options-strip"), "{dock}");
    assert_eq!(rewrite.calls_of(Role::Options), 0, "no Options call");
}

async fn after_a_typed_input(rewrite: &Rewrite) -> u64 {
    rewrite.act("I walk north.").await;
    let narration = rewrite.last().id;
    let deleted = post_form(
        &rewrite.app,
        "/history/delete",
        &format!("message={narration}"),
    )
    .await;
    assert_eq!(deleted.status(), StatusCode::OK, "the delete is accepted");
    let input = rewrite.last();
    assert_eq!(input.message_type, MessageType::Input);
    assert_eq!(input.text(), "I walk north.");
    input.id
}

// [docs/specs/rewrite.md] SCENARIO: 14
#[tokio::test]
async fn test_a_draft_used_on_a_typed_input_skips_the_quantifier_and_leaves_the_dock() {
    const STRIDE: &str = "I stride north, fast.";
    let rewrite = Rewrite::over(
        two_rooms(),
        ScriptedModel::new()
            .turn(NARRATION)
            .narration(STRIDE)
            .after_narration(moves_to("room2"))
            .optional(),
    );
    let input = after_a_typed_input(&rewrite).await;
    seed_offered_set(&rewrite.state, &SET_A);
    let draft = rewrite.draft(input, "Say it faster", STRIDE).await;
    let quantifier_calls = rewrite.calls_of(Role::Quantifier);

    rewrite.use_and_settle(input, draft).await;

    let after = rewrite.message(input);
    assert_eq!(after.swipes.len(), 2);
    assert_eq!(after.text(), STRIDE);
    assert_eq!(rewrite.calls_of(Role::Quantifier), quantifier_calls);
    assert_eq!(rewrite.calls_of(Role::Options), 0);
    assert_eq!(rewrite.room(), "room_1", "the player has not moved");
    assert_dock_holds(&fetch_part(&rewrite.app, "options-dock").await, &SET_A);
}

// [docs/specs/rewrite.md] SCENARIO: 45
#[tokio::test]
async fn test_a_draft_used_on_the_opening_narration_runs_the_quantifier_the_rules_then_options() {
    const MOVING: &str = "You hurry into the next room.";
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![TestCharacter::named("gabriella", "Gabriella")])
        .trigger(TestTrigger::room_scoped(
            "gabriella",
            "Gabriella",
            ComparisonOperator::Eq,
            0,
            "room2",
        ))
        .build();
    let rewrite = Rewrite::over(
        data,
        ScriptedModel::new()
            .narration(MOVING)
            .after_narration(moves_to("room2"))
            .event_narration("Gabriella is here.")
            .after_narration(analysis_report(&["gabriella"], None))
            .options(SET_B),
    );
    rewrite
        .save_game_settings(|settings| settings.options_always_on = true)
        .await;
    let opening = rewrite.last();
    assert_eq!(rewrite.story().len(), 1, "the story holds only the opening");
    assert_eq!(rewrite.room(), "room_1");
    let draft = rewrite.draft(opening.id, "Make it move", MOVING).await;

    rewrite.use_and_settle(opening.id, draft).await;

    let after = rewrite.message(opening.id);
    assert_eq!(after.swipes.len(), 2, "the opening Narration has 2 Swipes");
    assert_eq!(
        after.text(),
        MOVING,
        "the active Swipe holds the Draft text"
    );
    assert!(
        rewrite
            .model
            .calls()
            .iter()
            .any(|call| call.role == Role::Quantifier && call.user_prompt().contains(MOVING)),
        "the Quantifier read the Draft text"
    );
    assert_eq!(rewrite.room(), "room2", "the player stands in room2");
    let story = rewrite.story();
    assert!(
        story[1..]
            .iter()
            .any(|message| message.event_header().is_some()),
        "the story log holds an event Narration after the opening Narration"
    );
    assert_dock_holds(
        &fetch_part(&rewrite.app, "options-dock").await,
        &["Open the gate", "Feed the horse"],
    );
}

// [docs/specs/rewrite.md] SCENARIO: 46
#[tokio::test]
async fn test_a_draft_used_on_a_typed_input_holds_the_game_for_its_write_ahead_and_keeps_the_failure_line()
 {
    const STRIDE: &str = "I stride north, fast.";
    // A Draft that fills the history space of a story near a cut, so the write ahead of the
    // next Narration needs an entry.
    let long_draft = format!("{NEAR_A_CUT_NARRATION} {NEAR_A_CUT_NARRATION}");
    for (draft_text, writes_ahead) in [(STRIDE, false), (long_draft.as_str(), true)] {
        let model = Arc::new(
            ScriptedModel::new()
                .turn(NARRATION)
                .narration(draft_text)
                .failed(Role::Narrator)
                .story_memory(WRITER_ENTRY)
                .story_memory(WRITER_ENTRY)
                .optional()
                .story_memory(WRITER_ENTRY)
                .optional()
                .story_memory(WRITER_ENTRY)
                .optional(),
        );
        let (app, state, _storage, _game) =
            story_near_a_cut_app(Arc::clone(&model), two_rooms(), empty_sqlite_storage());
        let rewrite = Rewrite { app, state, model };
        let input = after_a_typed_input(&rewrite).await;
        let draft = rewrite.draft(input, "Say it faster", draft_text).await;
        rewrite.ask_again(input).await;
        let line = fetch_busy_status(&rewrite.app).await;
        assert!(
            line.contains(r#"data-status="failed""#),
            "the failed Another Draft request leaves a failure line: {line}"
        );
        let calls = rewrite.model.calls().len();
        let writers = rewrite.calls_of(Role::StoryMemory);

        let hold = rewrite.model.hold(Role::StoryMemory);
        // The write ahead reads the story entries first, so this pause holds a Job that
        // calls no writer.
        let pause = rewrite.storage().pause_next(StorageCall::StoriesEntries);
        assert_accepted(rewrite.use_draft(input, draft).await, "POST /rewrite/use").await;
        assert!(
            pause.wait_entered(2000),
            "the Job reaches the read of its write ahead"
        );
        assert!(
            rewrite.state.game_view_query.busy(rewrite.game()).is_some(),
            "the Job holds the Game before it settles"
        );
        pause.release();
        if writes_ahead {
            assert!(hold.wait_started(2000), "the write ahead calls the writer");
            assert_eq!(
                fetch_status_label(&rewrite.app).await,
                "Writing the story memory…",
                "the Job holds the Game for its write ahead"
            );
            hold.release();
        }
        rewrite.settle().await;

        let after = rewrite.message(input);
        assert_eq!(after.swipes.len(), 2, "the Input has 2 Swipes");
        assert_eq!(after.text(), draft_text, "its active Swipe holds the Draft");
        let new_calls: Vec<Role> = rewrite.model.calls()[calls..]
            .iter()
            .map(|call| call.role)
            .collect();
        assert_eq!(
            new_calls,
            if writes_ahead {
                vec![Role::StoryMemory]
            } else {
                vec![]
            },
            "the Job calls no narrator, Quantifier or Options: at most the writer"
        );
        assert_eq!(
            rewrite.calls_of(Role::StoryMemory),
            writers + usize::from(writes_ahead)
        );
        assert_eq!(
            fetch_busy_status(&rewrite.app).await,
            line,
            "the status display still carries that failure line"
        );
    }
}

// [docs/specs/rewrite.md] SCENARIO: 15
#[tokio::test]
async fn test_a_draft_used_on_an_impersonate_input_runs_the_quantifier_and_keeps_the_direction() {
    const SLIP: &str = "I slip past the guard.";
    let rewrite = Rewrite::over(
        two_rooms(),
        ScriptedModel::new()
            .turn("I sneak past.")
            .narration(SLIP)
            .after_narration(moves_to("room2")),
    );
    rewrite.act("/impersonate Sneak past the guard.").await;
    let input = rewrite.last();
    assert_eq!(input.message_type, MessageType::Input);
    let draft = rewrite.draft(input.id, "Quieter", SLIP).await;

    rewrite.use_and_settle(input.id, draft).await;

    let after = rewrite.message(input.id);
    assert_eq!(after.swipes.len(), 2);
    assert_eq!(after.text(), SLIP);
    assert!(after.impersonated(), "the new Swipe is an impersonation");
    assert_eq!(after.impersonate_direction(), Some("Sneak past the guard."));
    assert_eq!(rewrite.room(), "room2");
}

// [docs/specs/rewrite.md] SCENARIO: 16
#[tokio::test]
async fn test_a_draft_used_on_an_event_narration_keeps_its_event_header_and_moves_as_it_says() {
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![TestCharacter::named("gabriella", "Gabriella")])
        .trigger(TestTrigger::room_scoped(
            "gabriella",
            "Gabriella",
            ComparisonOperator::Eq,
            0,
            "room2",
        ))
        .build();
    let rewrite = Rewrite::over(
        data,
        ScriptedModel::new()
            .narration("You walk into the next room.")
            .after_narration(moves_to("room2"))
            .event_narration("Gabriella is here.")
            .after_narration(analysis_report(&["gabriella"], None))
            .narration(DRAFT_ONE)
            .after_narration(moves_to("room_1")),
    );
    rewrite.act("walk around").await;
    let event = rewrite.last();
    let header = event
        .event_header()
        .expect("the last Message is an event Narration");
    assert_eq!(rewrite.room(), "room2");
    let draft = rewrite.draft(event.id, "Shorter", DRAFT_ONE).await;

    rewrite.use_and_settle(event.id, draft).await;

    let after = rewrite.message(event.id);
    assert_eq!(after.swipes.len(), 2);
    assert_eq!(after.text(), DRAFT_ONE);
    assert_eq!(after.event_header(), Some(header), "the event header stays");
    assert_eq!(
        rewrite.room(),
        "room_1",
        "the Draft moved the player to room_1"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 17
#[tokio::test]
async fn test_the_swipe_made_from_a_draft_copies_the_guide_direction() {
    let rewrite = Rewrite::new(
        ScriptedModel::new()
            .turn("You look for the key.")
            .narration(DRAFT_ONE)
            .after_narration(stays())
            .turn("You look for the key again."),
    );
    rewrite.act("/guide look for the key").await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;
    rewrite.use_and_settle(narration, draft).await;

    let retried = post_form(&rewrite.app, "/swipe/new", &format!("message={narration}")).await;
    assert_eq!(retried.status(), StatusCode::OK);
    rewrite.settle().await;

    let narrator = rewrite
        .model
        .calls()
        .into_iter()
        .rfind(|call| call.role == Role::Narrator)
        .expect("the Retry's narrator call");
    let prompt = narrator.user_prompt();
    assert!(
        prompt.contains("<Guide>") && prompt.contains("look for the key"),
        "{prompt}"
    );
    assert!(!prompt.contains("Shorter"), "{prompt}");
    assert_eq!(rewrite.message(narration).swipes.len(), 3);
}

// [docs/specs/rewrite.md] SCENARIO: 18
#[tokio::test]
async fn test_a_trigger_after_a_used_draft_adds_an_event_narration_and_the_old_message_is_refused()
{
    let data = TestDataBuilder::default_test()
        .map(TestMap::two_rooms("room_1", "room2"))
        .characters(vec![TestCharacter::named("gabriella", "Gabriella")])
        .trigger(TestTrigger::room_scoped(
            "gabriella",
            "Gabriella",
            ComparisonOperator::Eq,
            0,
            "room2",
        ))
        .build();
    let rewrite = Rewrite::over(
        data,
        ScriptedModel::new()
            .turn(NARRATION)
            .narration(DRAFT_ONE)
            .after_narration(moves_to("room2"))
            .event_narration("Gabriella steps out.")
            .after_narration(stays()),
    );
    rewrite.act("open the door").await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;

    rewrite.use_and_settle(narration, draft).await;

    let last = rewrite.last();
    assert!(
        last.event_header().is_some(),
        "the story ends with an event Narration"
    );
    assert_ne!(last.id, narration);
    let refused = rewrite.rewrite(narration, "Shorter").await;
    assert_eq!(refused.status(), StatusCode::CONFLICT);
    assert_eq!(
        error_lines_of("POST /rewrite", &response_body(refused).await),
        [
            "The last Message changed, so the Draft was not started.",
            "The page showed a Message that is no longer the last one."
        ]
    );
    assert_eq!(rewrite.chat(narration).requests.len(), 1, "no new request");
}

// [docs/specs/rewrite.md] SCENARIO: 19
#[tokio::test]
async fn test_after_a_use_a_comment_revises_from_the_used_draft() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .after_narration(stays())
            .narration("Draft two.")
    })
    .await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Make it longer", DRAFT_ONE).await;
    rewrite.use_and_settle(narration, draft).await;

    rewrite.ask(narration, "Shorter").await;

    let call = rewrite.last_draft_call();
    assert_eq!(current_text_block(&call), DRAFT_ONE);
    assert!(chat_block(&call).ends_with("<Request>Shorter</Request>"));
    let panel = rewrite.panel(narration).await;
    let first = super::turns(&panel)[0];
    assert!(
        first.contains(&format!(
            "<div class=\"rewrite-draft rewrite-used\" data-draft=\"{draft}\">"
        )),
        "the panel still marks Draft one. as used: {first}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 20
#[tokio::test]
async fn test_a_draft_that_is_already_a_swipe_is_refused() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).after_narration(stays()))
            .await;
    let narration = rewrite.last().id;
    let draft = rewrite.draft(narration, "Shorter", DRAFT_ONE).await;
    rewrite.use_and_settle(narration, draft).await;

    let refused = rewrite.use_draft(narration, draft).await;

    assert_eq!(refused.status(), StatusCode::BAD_REQUEST);
    assert_eq!(
        error_lines_of("POST /rewrite/use", &response_body(refused).await),
        ["The Draft was not used: The Draft is already a Swipe of the Message."]
    );
    assert_eq!(rewrite.message(narration).swipes.len(), 2);
}

// [docs/specs/rewrite.md] SCENARIO: 21
#[tokio::test]
async fn test_using_a_draft_on_the_opening_saves_and_feeds_continue_and_impersonate() {
    const NEW_OPENING: &str = "Rain hammers the brass plaque of the harbour office.";
    const CONTINUED: &str = "A clerk slides an envelope across the counter.";
    const IMPERSONATED: &str = "I tear open the envelope and read the first line.";
    let rewrite = Rewrite::new(
        ScriptedModel::new()
            .narration(NEW_OPENING)
            .after_narration(stays())
            .turn(CONTINUED)
            .turn(IMPERSONATED),
    );
    let opening = rewrite.last();
    let original_opening = opening.text().to_string();
    assert_eq!(rewrite.story().len(), 1, "the story holds only its opening");

    let draft = rewrite
        .draft(opening.id, "Start in the harbour office", NEW_OPENING)
        .await;
    rewrite.use_and_settle(opening.id, draft).await;

    let after_use = rewrite.message(opening.id);
    assert_eq!(after_use.swipes.len(), 2);
    assert_eq!(after_use.text(), NEW_OPENING);

    rewrite.act("").await;
    let continue_call = rewrite
        .model
        .calls()
        .into_iter()
        .rfind(|call| call.role == Role::Narrator)
        .expect("the Continue narrator call");
    let continue_prompt = super::whole_prompt(&continue_call);
    assert!(
        continue_prompt.contains(&format!("<LatestMessage>\n{NEW_OPENING}\n</LatestMessage>")),
        "Continue reads the rewritten opening in <LatestMessage>: {continue_prompt}"
    );
    assert!(
        !continue_prompt.contains(&original_opening),
        "Continue does not send the original opening: {continue_prompt}"
    );

    rewrite.act("/impersonate").await;
    let impersonate_call = rewrite
        .model
        .calls()
        .into_iter()
        .rfind(|call| call.role == Role::Narrator)
        .expect("the Impersonate call");
    let impersonate_prompt = super::whole_prompt(&impersonate_call);
    assert!(
        impersonate_prompt.contains(NEW_OPENING),
        "Impersonate reads the rewritten opening: {impersonate_prompt}"
    );
    assert!(
        !impersonate_prompt.contains(&original_opening),
        "Impersonate does not send the original opening: {impersonate_prompt}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47
#[tokio::test]
async fn test_a_use_accepts_a_draft_of_an_earlier_request() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .narration(DRAFT_TWO)
            .narration("Draft three.")
            .after_narration(stays())
    })
    .await;
    let narration = rewrite.last().id;
    let first = rewrite.draft(narration, "Make it longer", DRAFT_ONE).await;
    rewrite.ask_again(narration).await;
    rewrite.ask(narration, "Shorter").await;
    let chat = rewrite.chat(narration);
    assert_eq!(
        chat.requests[0].shown_draft().map(|draft| draft.id),
        Some(chat.requests[0].drafts[1].id),
        "the newer Draft of the first request is the shown one"
    );

    rewrite.use_and_settle(narration, first).await;

    let used = rewrite.message(narration);
    assert_eq!(used.text(), DRAFT_ONE, "the Draft is the active Swipe");
    assert_eq!(used.swipes[0].text, NARRATION, "the first Swipe stays");
    assert_eq!(used.swipes.len(), 2);
    let drafts = &rewrite.chat(narration).requests[0].drafts;
    assert_eq!(
        drafts
            .iter()
            .map(|draft| (draft.id == first, draft.used))
            .collect::<Vec<_>>(),
        [(true, true), (false, false)],
        "only that Draft is marked used"
    );
}
