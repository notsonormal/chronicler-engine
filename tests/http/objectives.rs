use std::sync::Arc;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::objective::Objective;
use chronicler_engine::domain::model::scenario::StartingScenario;
use chronicler_engine::domain::model::trigger::{Trigger, TriggerNarration};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, ModelCall, ScriptedModel, TestAppBuilder, TestData,
    TestDataBuilder, TestWorld,
};

use crate::support::http_fixtures::{create_game_in, save_game_settings, story_of};
use crate::support::http_requests::{act, post_empty, post_on_last_message, wait_settled};

const ARRIVE: &str = "The storm presses against the shutters.";
const LEAVE: &str = "The innkeeper reaches for the door bolt.";
const END: &str = "Dawn breaks over the empty road.";
const DONE_WHEN: &str = "The Persona has sat down by the fire.";
const QUESTION: &str = "objective_done";

fn objective(key: &str, direction: &str) -> Objective {
    Objective {
        key: key.to_string(),
        direction: direction.to_string(),
        done_when: None,
        done_by: None,
    }
}

/// The Objectives of the story: "arrive" ends by an answer, "leave" by a Trigger, "end" by none.
fn objectives() -> Vec<Objective> {
    vec![
        Objective {
            done_when: Some(DONE_WHEN.to_string()),
            ..objective("arrive", ARRIVE)
        },
        Objective {
            done_by: Some("bolt_door".to_string()),
            ..objective("leave", LEAVE)
        },
        objective("end", END),
    ]
}

/// A Trigger with no Character and no condition, held to an Objective and a count.
fn timed_trigger(key: &str, objective: &str, after: Option<u32>, direction: &str) -> Trigger {
    Trigger {
        key: key.to_string(),
        character_id: None,
        requirement: None,
        narration: Some(TriggerNarration {
            name: key.to_string(),
            narration_prompt: direction.to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: Some(objective.to_string()),
        after,
    }
}

fn story_data(triggers: Vec<Trigger>) -> TestData {
    TestDataBuilder::default_test()
        .objectives(objectives())
        .triggers(triggers)
        .build()
}

fn app_over(data: TestData, model: &Arc<ScriptedModel>) -> (axum::Router, AppState) {
    TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(model))
        .build_with_state()
}

fn report(objective_done: bool) -> String {
    let mut answer: serde_json::Value =
        serde_json::from_str(&analysis_report(&["character_1"], None)).expect("a report");
    answer["objective_done"] = objective_done.into();
    answer.to_string()
}

fn calls_of(model: &ScriptedModel, role: Role) -> Vec<ModelCall> {
    model
        .calls()
        .into_iter()
        .filter(|call| call.role == role)
        .collect()
}

fn current(state: &AppState) -> (Option<String>, Option<u32>) {
    let debug = state
        .game_view_query
        .get_debug_state(active_game_of(state))
        .expect("get_debug_state should succeed");
    (debug.objective, debug.objective_narrations)
}

fn fired(state: &AppState) -> Vec<String> {
    state
        .game_view_query
        .get_debug_state(active_game_of(state))
        .expect("get_debug_state should succeed")
        .fired_triggers
        .into_iter()
        .collect()
}

const OBJECTIVE_LEAD_IN: &str = "Where the author wants the story to go next. It has not happened unless the story above shows it.";

fn block_of(direction: &str) -> String {
    format!("<Objective>\n{OBJECTIVE_LEAD_IN}\n{direction}\n</Objective>")
}

fn assert_between(text: &str, block: &str, before: &str, after: &str) {
    let at = |needle: &str| {
        text.find(needle)
            .unwrap_or_else(|| panic!("{needle} is in the prompt: {text}"))
    };
    assert!(
        at(before) < at(block) && at(block) < at(after),
        "the Objective stands after {before} and before {after}: {text}"
    );
}

// [docs/specs/objectives.md] SCENARIO: 1
#[tokio::test]
async fn test_the_direction_of_the_current_objective_shows_after_the_authors_note_and_a_later_one_never_shows_http()
 {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You look around.")
            .after_narration(report(false))
            .event_narration("Someone knocks at the door.")
            .after_narration(report(false)),
    );
    let data = story_data(vec![timed_trigger(
        "knock",
        "arrive",
        None,
        "Someone knocks.",
    )]);
    let (app, state) = app_over(data, &model);
    save_game_settings(&app, &state, |settings| {
        settings.authors_note = "Keep it dark.".to_string();
    })
    .await;

    act(&app, &state, "look").await;

    let block = block_of(ARRIVE);
    let narrations = calls_of(&model, Role::Narrator);
    assert_eq!(narrations.len(), 1, "one Narration call");
    let events = calls_of(&model, Role::Trigger);
    assert_eq!(events.len(), 1, "one event Narration call");
    for call in narrations.iter().chain(&events) {
        assert_between(
            &call.user_prompt(),
            &block,
            "</AuthorsNote>",
            "<WritingStyle>",
        );
    }
    for call in model.calls() {
        let text = format!("{}{}", call.system_prompt(), call.user_prompt());
        assert!(!text.contains(LEAVE) && !text.contains(END), "{text}");
        if call.role == Role::Quantifier {
            assert!(!text.contains(ARRIVE), "{text}");
        }
    }
}

// [docs/specs/objectives.md] SCENARIO: 2
#[tokio::test]
async fn test_an_impersonate_shows_no_direction_asks_no_question_and_adds_nothing_to_the_count_http()
 {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("I sit by the fire.")
            .after_narration(report(true))
            .turn("You look around."),
    );
    let (app, state) = app_over(story_data(vec![]), &model);

    act(&app, &state, "/impersonate").await;

    let impersonate = calls_of(&model, Role::Narrator).pop().expect("the call");
    assert!(
        !impersonate.user_prompt().contains("<Objective>")
            && !impersonate.user_prompt().contains(OBJECTIVE_LEAD_IN),
        "{}",
        impersonate.user_prompt()
    );
    let quantifier = calls_of(&model, Role::Quantifier).pop().expect("the call");
    assert!(
        !quantifier.system_prompt().contains(QUESTION),
        "{}",
        quantifier.system_prompt()
    );
    assert_eq!(
        current(&state),
        (Some("arrive".to_string()), Some(0)),
        "an Impersonate Input neither counts nor ends the Objective"
    );

    act(&app, &state, "look").await;

    assert_eq!(current(&state), (Some("arrive".to_string()), Some(1)));
}

// [docs/specs/objectives.md] SCENARIO: 3
#[tokio::test]
async fn test_the_quantifier_is_asked_only_while_the_objective_has_a_done_when_and_done_moves_on_http()
 {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You look around.")
            .after_narration(report(false))
            .narration("You sit by the fire.")
            .after_narration(report(true))
            .narration("You wait.")
            .after_narration(report(true)),
    );
    let (app, state) = app_over(story_data(vec![]), &model);

    act(&app, &state, "look").await;
    assert_eq!(current(&state), (Some("arrive".to_string()), Some(1)));
    act(&app, &state, "sit by the fire").await;
    assert_eq!(
        current(&state),
        (Some("leave".to_string()), Some(0)),
        "a confirmed done_when makes the next Objective current, with the count at 0"
    );
    act(&app, &state, "wait").await;

    let questions: Vec<bool> = calls_of(&model, Role::Quantifier)
        .iter()
        .map(|call| call.system_prompt().contains(QUESTION))
        .collect();
    assert_eq!(
        questions,
        [true, true, false],
        "a done_by Objective asks none"
    );
    let quantifier = calls_of(&model, Role::Quantifier).remove(0);
    assert!(
        quantifier
            .system_prompt()
            .contains(&format!("<DoneWhen>{DONE_WHEN}</DoneWhen>")),
        "{}",
        quantifier.system_prompt()
    );
    let narrations = calls_of(&model, Role::Narrator);
    assert!(narrations[1].user_prompt().contains(&block_of(ARRIVE)));
    assert!(narrations[2].user_prompt().contains(&block_of(LEAVE)));
    assert!(!narrations[2].user_prompt().contains(ARRIVE));
    assert_eq!(
        current(&state),
        (Some("leave".to_string()), Some(1)),
        "an answer for a done_by Objective moves nothing"
    );
}

// [docs/specs/objectives.md] SCENARIO: 4
#[tokio::test]
async fn test_a_fired_done_by_trigger_ends_the_objective_and_its_event_shows_the_next_direction_http()
 {
    let model = Arc::new(
        ScriptedModel::new()
            .narration("You sit by the fire.")
            .after_narration(report(true))
            .narration("You wait.")
            .after_narration(report(false))
            .event_narration("The bolt slides home.")
            .after_narration(report(false)),
    );
    let data = story_data(vec![timed_trigger(
        "bolt_door",
        "leave",
        None,
        "The innkeeper bolts the door.",
    )]);
    let (app, state) = app_over(data, &model);

    act(&app, &state, "sit by the fire").await;
    assert_eq!(
        (current(&state), fired(&state)),
        ((Some("leave".to_string()), Some(0)), Vec::<String>::new()),
        "the Trigger of an Objective that just became current waits for the next Action"
    );
    act(&app, &state, "wait").await;

    assert_eq!(fired(&state), ["bolt_door"]);
    assert_eq!(
        current(&state),
        (Some("end".to_string()), Some(0)),
        "the fired Trigger ended the Objective"
    );
    let event = calls_of(&model, Role::Trigger).pop().expect("the event");
    assert!(
        event.user_prompt().contains(&block_of(END)),
        "the event Narration shows the next direction: {}",
        event.user_prompt()
    );
}

// [docs/specs/objectives.md] SCENARIO: 5
#[tokio::test]
async fn test_a_trigger_with_an_after_count_waits_for_that_many_narrations_of_its_objective_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .turn("You look again.")
            .event_narration("A late knock sounds.")
            .after_narration(report(false)),
    );
    let data = story_data(vec![timed_trigger(
        "late_knock",
        "arrive",
        Some(2),
        "A knock sounds.",
    )]);
    let (app, state) = app_over(data, &model);
    let model_calls = || calls_of(&model, Role::Trigger).len();

    act(&app, &state, "look").await;
    assert_eq!((fired(&state), model_calls()), (vec![], 0));
    act(&app, &state, "look again").await;
    assert_eq!(
        (fired(&state), model_calls()),
        (vec!["late_knock".to_string()], 1),
        "the Trigger fires once the Objective has been current for 2 Narrations"
    );
}

// [docs/specs/objectives.md] SCENARIO: 6
#[tokio::test]
async fn test_a_retry_undoes_an_advance_and_counts_its_narration_once_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .narration("You sit by the fire.")
            .after_narration(report(true))
            .narration("You sit by the window.")
            .after_narration(report(false)),
    );
    let (app, state) = app_over(story_data(vec![]), &model);

    act(&app, &state, "look").await;
    act(&app, &state, "sit by the fire").await;
    assert_eq!(current(&state), (Some("leave".to_string()), Some(0)));

    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 5000).await, "the Retry settles");

    assert_eq!(
        current(&state),
        (Some("arrive".to_string()), Some(2)),
        "the Retry starts from the state before the Message, so it counts once"
    );
    let retry = calls_of(&model, Role::Narrator).pop().expect("the Retry");
    assert!(retry.user_prompt().contains(&block_of(ARRIVE)));
}

fn two_scenario_story() -> TestData {
    let scenario = |id: &str, objective: Option<&str>| StartingScenario {
        id: id.to_string(),
        name: id.to_string(),
        description: id.to_string(),
        starting_room_id: "room_1".to_string(),
        text: format!("The {id} scenario opens."),
        characters_present: vec![],
        fired_triggers: vec![],
        objective: objective.map(str::to_string),
    };
    let world = WorldCard {
        scenarios: vec![scenario("first", None), scenario("second", Some("leave"))],
        objectives: objectives(),
        ..TestWorld::minimal()
    };
    TestDataBuilder::default_test().world(world).build()
}

// [docs/specs/objectives.md] SCENARIO: 7
#[tokio::test]
async fn test_a_scenario_swipe_starts_at_its_objective_http() {
    let model = Arc::new(ScriptedModel::new().turn("You wait."));
    let (app, state) = app_over(two_scenario_story(), &model);
    let opening_id = create_game_in(&app, &state).await;
    assert_eq!(
        current(&state),
        (Some("arrive".to_string()), Some(0)),
        "the first Scenario names no Objective, so the first Objective starts"
    );

    let response = post_empty(&app, &format!("/message/{opening_id}/swipe/1")).await;
    assert!(response.status().is_success());
    assert_eq!(
        story_of(&state)[0].active_swipe_index,
        1,
        "test setup: the second Scenario shows"
    );
    assert_eq!(
        current(&state),
        (Some("leave".to_string()), Some(0)),
        "the second Scenario starts at its Objective"
    );

    act(&app, &state, "wait").await;
    let narrator = calls_of(&model, Role::Narrator).pop().expect("the call");
    assert!(narrator.user_prompt().contains(&block_of(LEAVE)));
    assert!(!narrator.user_prompt().contains(ARRIVE));
}

// [docs/specs/objectives.md] SCENARIO: 8
#[tokio::test]
async fn test_a_world_without_objectives_shows_none_and_adds_no_words_to_any_call_http() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state) = app_over(TestDataBuilder::default_test().build(), &model);

    act(&app, &state, "look").await;

    assert_eq!(current(&state), (None, None));
    for call in model.calls() {
        let text = format!("{}{}", call.system_prompt(), call.user_prompt());
        assert!(
            !text.contains("<Objective>") && !text.contains(QUESTION),
            "{text}"
        );
    }
}
