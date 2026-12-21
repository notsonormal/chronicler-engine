use std::sync::Arc;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::application::{DebugObjectiveState, DebugObjectiveView};
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::lorebook::{EntryMode, LoreEntry, Lorebook};
use chronicler_engine::domain::model::objective::Objective;
use chronicler_engine::domain::model::scenario::StartingScenario;
use chronicler_engine::domain::model::trigger::{Trigger, TriggerNarration};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{
    active_game_of, ModelCall, ScriptedModel, TestAppBuilder, TestData, TestDataBuilder, TestWorld,
};

use crate::support::http_fixtures::{create_game_in, save_game_settings, story_of};
use crate::support::http_requests::{act, fetch_body, post_empty, post_on_last_message, wait_settled};

const ARRIVE: &str = "The storm presses against the shutters.";
const LEAVE: &str = "The innkeeper reaches for the door bolt.";
const END: &str = "Dawn breaks over the empty road.";
const ARRIVE_MATERIAL: &str = "Wet coats steam beside the hearth.";
const LEAVE_MATERIAL: &str = "The iron bolt drags across weathered oak.";
const OBJECTIVE_LEAD_IN: &str = "Where the author wants the story to go next. It has not happened unless the story above shows it.";

fn objective(key: &str, direction: &str, needs: &[&str], material: &[&str]) -> Objective {
    Objective {
        key: key.to_string(),
        direction: direction.to_string(),
        done_when: None,
        done_by: None,
        needs: needs.iter().map(|need| (*need).to_string()).collect(),
        material: material.iter().map(|item| (*item).to_string()).collect(),
    }
}

fn objectives() -> Vec<Objective> {
    vec![
        Objective {
            done_by: Some("knock_done".to_string()),
            ..objective("arrive", ARRIVE, &[], &["arrive_lore"])
        },
        Objective {
            done_by: Some("bolt_door".to_string()),
            ..objective("leave", LEAVE, &["arrive"], &["leave_lore"])
        },
        objective("end", END, &["leave"], &[]),
    ]
}

fn objective_lorebook() -> Lorebook {
    Lorebook {
        character_modes: vec![],
        entries: vec![
            LoreEntry {
                key: "arrive_lore".to_string(),
                name: "Hearth Room".to_string(),
                text: ARRIVE_MATERIAL.to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
            LoreEntry {
                key: "leave_lore".to_string(),
                name: "Iron Bolt".to_string(),
                text: LEAVE_MATERIAL.to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
        ],
    }
}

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
        nudge: None,
        every: None,
    }
}

fn story_data(triggers: Vec<Trigger>) -> TestData {
    let world = WorldCard {
        objectives: objectives(),
        triggers,
        lorebook: objective_lorebook(),
        ..TestWorld::minimal()
    };
    TestDataBuilder::default_test().world(world).build()
}

fn app_over(data: TestData, model: &Arc<ScriptedModel>) -> (axum::Router, AppState) {
    TestAppBuilder::default_test()
        .data(data)
        .model(Arc::clone(model))
        .build_with_state()
}

fn calls_of(model: &ScriptedModel, role: Role) -> Vec<ModelCall> {
    model
        .calls()
        .into_iter()
        .filter(|call| call.role == role)
        .collect()
}

fn debug_objectives(state: &AppState) -> Vec<DebugObjectiveView> {
    state
        .game_view_query
        .get_debug_state(active_game_of(state))
        .expect("get_debug_state should succeed")
        .objectives
}

fn objective_view(key: &str, progress: DebugObjectiveState) -> DebugObjectiveView {
    DebugObjectiveView {
        key: key.to_string(),
        progress,
        quote: None,
    }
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
            .turn("You look around.")
            .event_narration("Someone knocks at the door.")
            .after_narration(chronicler_engine::test_support::analysis_report(
                &["character_1"],
                None,
            )),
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
        let user = call.user_prompt();
        assert_between(&user, &block, "</AuthorsNote>", "<WritingStyle>");
        assert!(
            user.contains("<ObjectiveStarted>\nObjective: arrive\n")
                && user.contains(ARRIVE_MATERIAL)
                && user.find("</ObjectiveStarted>").unwrap()
                    < user.find("<ConversationHistory>").unwrap(),
            "opening Objective material renders before history: {user}"
        );
    }
    assert!(
        calls_of(&model, Role::ObjectiveCheck).is_empty(),
        "no Objective check call runs when no Objective has done_when"
    );
    for call in model.calls() {
        let text = format!("{}{}", call.system_prompt(), call.user_prompt());
        assert!(!text.contains(LEAVE) && !text.contains(END), "{text}");
        assert!(!text.contains("<ObjectiveCheck>"), "{text}");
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
            .turn("I sit by the fire.")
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
    assert!(
        calls_of(&model, Role::ObjectiveCheck).is_empty(),
        "Impersonate makes no Objective check call"
    );
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Current { narrations: 0 }),
            objective_view("leave", DebugObjectiveState::Waiting),
            objective_view("end", DebugObjectiveState::Waiting),
        ],
        "an Impersonate Input adds nothing to the count"
    );

    act(&app, &state, "look").await;

    assert_eq!(
        debug_objectives(&state)[0],
        objective_view("arrive", DebugObjectiveState::Current { narrations: 1 })
    );
}

// [docs/specs/objectives.md] SCENARIO: 3
#[tokio::test]
async fn test_a_done_by_trigger_with_an_event_ends_the_objective_in_the_event_state_and_emits_lifecycle_blocks_http()
 {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You listen to the shutters.")
            .event_narration("A heavy knock rattles the door.")
            .after_narration(chronicler_engine::test_support::analysis_report(
                &["character_1"],
                None,
            ))
            .turn("You cross toward the bolt."),
    );
    let data = story_data(vec![timed_trigger(
        "knock_done",
        "arrive",
        None,
        "A heavy knock rattles the door.",
    )]);
    let (app, state) = app_over(data, &model);

    act(&app, &state, "listen").await;

    assert_eq!(fired(&state), ["knock_done"]);
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Done),
            objective_view("leave", DebugObjectiveState::Current { narrations: 0 }),
            objective_view("end", DebugObjectiveState::Waiting),
        ]
    );
    let event = calls_of(&model, Role::Trigger).pop().expect("the event");
    assert!(
        event.user_prompt().contains(&block_of(ARRIVE)),
        "the event Narration runs before its saved state ends arrive: {}",
        event.user_prompt()
    );

    act(&app, &state, "cross the room").await;

    let next_narration = calls_of(&model, Role::Narrator)
        .pop()
        .expect("next narration");
    let user = next_narration.user_prompt();
    assert!(
        user.contains("<ObjectiveEnded>\nObjective: arrive\nStatus: done\n</ObjectiveEnded>"),
        "done block renders at event message: {user}"
    );
    assert!(
        user.contains("<ObjectiveStarted>\nObjective: leave\n") && user.contains(LEAVE_MATERIAL),
        "promoted Objective material renders at event message: {user}"
    );
    assert!(
        user.contains(&block_of(LEAVE)),
        "next direction renders: {user}"
    );
    assert!(!user.contains(&block_of(ARRIVE)));
}

// [docs/specs/objectives.md] SCENARIO: 4
#[tokio::test]
async fn test_a_failed_event_call_for_a_done_by_trigger_leaves_the_objective_current_http() {
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You listen to the shutters.")
            .failed(Role::Trigger)
            .turn("You listen again.")
            .event_narration("A heavy knock rattles the door.")
            .after_narration(chronicler_engine::test_support::analysis_report(
                &["character_1"],
                None,
            )),
    );
    let data = story_data(vec![timed_trigger(
        "knock_done",
        "arrive",
        None,
        "A heavy knock rattles the door.",
    )]);
    let (app, state) = app_over(data, &model);

    act(&app, &state, "listen").await;

    assert!(
        fired(&state).is_empty(),
        "failed event did not mark trigger fired"
    );
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Current { narrations: 1 }),
            objective_view("leave", DebugObjectiveState::Waiting),
            objective_view("end", DebugObjectiveState::Waiting),
        ],
        "failed event call ends nothing"
    );

    act(&app, &state, "listen again").await;

    assert_eq!(fired(&state), ["knock_done"]);
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Done),
            objective_view("leave", DebugObjectiveState::Current { narrations: 0 }),
            objective_view("end", DebugObjectiveState::Waiting),
        ]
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
            .after_narration(chronicler_engine::test_support::analysis_report(
                &["character_1"],
                None,
            )),
    );
    let world = WorldCard {
        objectives: vec![
            objective("branch_a", ARRIVE, &[], &[]),
            objective("branch_b", LEAVE, &[], &[]),
        ],
        triggers: vec![
            timed_trigger("late_a", "branch_a", Some(2), "A knock sounds."),
            timed_trigger("never_b", "branch_b", Some(3), "B knocks."),
        ],
        ..TestWorld::minimal()
    };
    let (app, state) = app_over(TestDataBuilder::default_test().world(world).build(), &model);
    let model_calls = || calls_of(&model, Role::Trigger).len();

    act(&app, &state, "look").await;
    assert_eq!((fired(&state), model_calls()), (vec![], 0));
    act(&app, &state, "look again").await;
    assert_eq!(
        (fired(&state), model_calls()),
        (vec!["late_a".to_string()], 1),
        "only the Trigger whose Objective reached 2 Narrations fires"
    );
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("branch_a", DebugObjectiveState::Current { narrations: 2 }),
            objective_view("branch_b", DebugObjectiveState::Current { narrations: 2 }),
        ]
    );
}

// [docs/specs/objectives.md] SCENARIO: 6
#[tokio::test]
async fn test_a_retry_undoes_a_done_by_advance_and_restores_the_prior_objective_state_http() {
    let mut immediate_knock = timed_trigger("knock_done", "arrive", None, "unused");
    immediate_knock.narration = None;
    let model = Arc::new(
        ScriptedModel::new()
            .turn("You look around.")
            .turn("You wait by the door."),
    );
    let (app, state) = app_over(story_data(vec![immediate_knock]), &model);

    act(&app, &state, "look").await;
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Done),
            objective_view("leave", DebugObjectiveState::Current { narrations: 0 }),
            objective_view("end", DebugObjectiveState::Waiting),
        ]
    );

    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 5000).await, "the Retry settles");

    let retry = calls_of(&model, Role::Narrator).pop().expect("the Retry");
    assert!(retry.user_prompt().contains(&block_of(ARRIVE)));
    assert!(!retry.user_prompt().contains(LEAVE_MATERIAL));
}

fn two_scenario_story() -> TestData {
    let scenario = |id: &str, objectives: &[&str]| StartingScenario {
        id: id.to_string(),
        name: id.to_string(),
        description: id.to_string(),
        starting_room_id: "room_1".to_string(),
        text: format!("The {id} scenario opens."),
        characters_present: vec![],
        fired_triggers: vec![],
        objectives: objectives.iter().map(|key| (*key).to_string()).collect(),
    };
    let world = WorldCard {
        scenarios: vec![scenario("first", &[]), scenario("second", &["leave"])],
        objectives: objectives(),
        lorebook: objective_lorebook(),
        ..TestWorld::minimal()
    };
    TestDataBuilder::default_test().world(world).build()
}

// [docs/specs/objectives.md] SCENARIO: 7
#[tokio::test]
async fn test_a_scenario_swipe_starts_at_its_objectives_and_marks_transitive_needs_done_http() {
    let model = Arc::new(ScriptedModel::new().turn("You wait."));
    let (app, state) = app_over(two_scenario_story(), &model);
    let opening_id = create_game_in(&app, &state).await;
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Current { narrations: 0 }),
            objective_view("leave", DebugObjectiveState::Waiting),
            objective_view("end", DebugObjectiveState::Waiting),
        ],
        "the first Scenario names no Objectives, so roots without needs start current"
    );

    let response = post_empty(&app, &format!("/message/{opening_id}/swipe/1")).await;
    assert!(response.status().is_success());
    assert_eq!(story_of(&state)[0].active_swipe_index, 1);
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Done),
            objective_view("leave", DebugObjectiveState::Current { narrations: 0 }),
            objective_view("end", DebugObjectiveState::Waiting),
        ],
        "the second Scenario starts at leave and marks arrive done"
    );

    act(&app, &state, "wait").await;
    let narrator = calls_of(&model, Role::Narrator).pop().expect("the call");
    let user = narrator.user_prompt();
    assert!(user.contains(&block_of(LEAVE)));
    assert!(user.contains(LEAVE_MATERIAL));
    assert!(!user.contains(ARRIVE));
}

// [docs/specs/objectives.md] SCENARIO: 8
#[tokio::test]
async fn test_a_world_without_objectives_shows_none_and_adds_no_words_to_any_call_http() {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state) = app_over(TestDataBuilder::default_test().build(), &model);

    act(&app, &state, "look").await;

    assert!(debug_objectives(&state).is_empty());
    assert!(calls_of(&model, Role::ObjectiveCheck).is_empty());
    for call in model.calls() {
        let text = format!("{}{}", call.system_prompt(), call.user_prompt());
        assert!(
            !text.contains("<Objective>")
                && !text.contains("<ObjectiveStarted>")
                && !text.contains("<ObjectiveEnded>")
                && !text.contains("<ObjectiveCheck>"),
            "{text}"
        );
    }
}

fn done_when_story_data() -> TestData {
    let world = WorldCard {
        objectives: vec![Objective {
            done_when: Some("The player unlocked the iron door.".to_string()),
            ..objective("unlock_door", "Press toward the iron door.", &[], &[])
        }],
        ..TestWorld::minimal()
    };
    TestDataBuilder::default_test().world(world).build()
}

// [docs/specs/objectives.md] SCENARIO: 9
#[tokio::test]
async fn test_objective_ends_on_check_yes_shows_quote_in_debug_state_and_retry_undoes_it_http() {
    use chronicler_engine::domain::model::llm_message::{CallKind, LlmMessagesFilter};

    let quote = "The iron door clicks open at your twist of the key.";
    let model = Arc::new(
        ScriptedModel::new()
            .turn(quote)
            .objective_check(format!(
                r#"[{{"key":"unlock_door","done":true,"quote":"{quote}"}}]"#
            ))
            .turn("The iron door remains shut.")
            .objective_check(r#"[{"key":"unlock_door","done":false}]"#),
    );
    let (app, state) = app_over(done_when_story_data(), &model);

    act(&app, &state, "turn the key").await;

    let debug_json: serde_json::Value =
        serde_json::from_str(&fetch_body(&app, "/debug/state").await)
            .expect("/debug/state answers JSON");
    assert_eq!(
        debug_json["objectives"],
        serde_json::json!([
            {
                "key": "unlock_door",
                "state": "done",
                "quote": quote,
            }
        ]),
        "GET /debug/state reports the ended Objective and its quote"
    );

    let llm_rows = state
        .job_deps
        .storage
        .list_latest_llm_messages(LlmMessagesFilter::Game(active_game_of(&state)), 10)
        .expect("llm_messages read");
    let check_row = llm_rows
        .iter()
        .find(|row| row.call_kind == Some(CallKind::ObjectiveCheck))
        .expect("llm_messages stores objective_check row");
    assert_eq!(
        check_row.call_kind.map(CallKind::as_str),
        Some("objective_check")
    );
    assert!(
        check_row.error_message.is_none(),
        "objective_check row succeeded: {:?}",
        check_row.error_message
    );
    assert!(
        !check_row.created_at.to_rfc3339().is_empty(),
        "objective_check row records created_at"
    );

    assert!(
        post_on_last_message(&app, "/swipe/new")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 5000).await, "the Retry settles");

    let retried_json: serde_json::Value =
        serde_json::from_str(&fetch_body(&app, "/debug/state").await)
            .expect("/debug/state answers JSON after retry");
    assert_eq!(
        retried_json["objectives"],
        serde_json::json!([
            {
                "key": "unlock_door",
                "state": "current",
                "narrations": 1,
            }
        ]),
        "Retry undoes the Objective completion and removes its quote"
    );
}

// [docs/specs/objectives.md] SCENARIO: 10
#[tokio::test]
async fn test_impersonate_does_not_call_objective_check_or_end_an_objective_http() {
    let model = Arc::new(ScriptedModel::new().turn("I reach toward the iron door."));
    let (app, state) = app_over(done_when_story_data(), &model);

    act(&app, &state, "/impersonate").await;

    assert!(
        calls_of(&model, Role::ObjectiveCheck).is_empty(),
        "Impersonate must not run Objective check"
    );
    assert_eq!(
        debug_objectives(&state),
        vec![objective_view(
            "unlock_door",
            DebugObjectiveState::Current { narrations: 0 }
        )],
        "Impersonate leaves done_when Objective current"
    );
}

// [docs/specs/objectives.md] SCENARIO: 11
#[tokio::test]
async fn test_objective_check_asks_only_the_active_frontier_http() {
    let mut knock_done = timed_trigger("knock_done", "arrive", None, "unused");
    knock_done.narration = None;

    let world = WorldCard {
        objectives: vec![
            Objective {
                done_by: Some("knock_done".to_string()),
                ..objective("arrive", "Wait for the knock.", &[], &[])
            },
            Objective {
                done_when: Some("The player opened the cellar.".to_string()),
                ..objective("investigate", "Press toward the cellar.", &["arrive"], &[])
            },
            Objective {
                done_when: Some("The player reached the gate.".to_string()),
                ..objective("escape", "Drive toward the gate.", &["investigate"], &[])
            },
            Objective {
                done_when: Some("Dawn broke over the road.".to_string()),
                ..objective("dawn", "Wait for dawn.", &["escape"], &[])
            },
        ],
        triggers: vec![knock_done],
        ..TestWorld::minimal()
    };
    let data = TestDataBuilder::default_test().world(world).build();
    let quote = "You slip past the cellar and reach the gate.";
    let model = Arc::new(
        ScriptedModel::new()
            .turn("A heavy knock rattles the shutter.")
            .turn(quote)
            .objective_check(format!(
                r#"[{{"key":"investigate","done":false}},{{"key":"escape","done":true,"quote":"{quote}"}}]"#
            )),
    );
    let (app, state) = app_over(data, &model);

    act(&app, &state, "look").await;

    assert!(
        calls_of(&model, Role::ObjectiveCheck).is_empty(),
        "no Objective check call runs while only a done_by Objective is current"
    );
    assert_eq!(
        debug_objectives(&state),
        vec![
            objective_view("arrive", DebugObjectiveState::Done),
            objective_view(
                "investigate",
                DebugObjectiveState::Current { narrations: 0 }
            ),
            objective_view("escape", DebugObjectiveState::Waiting),
            objective_view("dawn", DebugObjectiveState::Waiting),
        ]
    );

    act(&app, &state, "reach the gate").await;

    let checks = calls_of(&model, Role::ObjectiveCheck);
    assert_eq!(checks.len(), 1, "one Objective check call runs on frontier");
    let prompt = checks[0].user_prompt();
    let block_start = prompt
        .find("<ObjectiveCheck>")
        .expect("<ObjectiveCheck> block present");
    let question_block = &prompt[block_start..];
    assert!(
        question_block.contains("\"investigate\"") && question_block.contains("\"escape\""),
        "frontier asks current and immediate next done_when Objectives: {question_block}"
    );
    assert!(
        !question_block.contains("\"dawn\"") && !question_block.contains("\"arrive\""),
        "frontier omits two-hops-ahead and ended Objectives: {question_block}"
    );

    let debug_json: serde_json::Value =
        serde_json::from_str(&fetch_body(&app, "/debug/state").await)
            .expect("/debug/state answers JSON");
    assert_eq!(
        debug_json["objectives"],
        serde_json::json!([
            {
                "key": "arrive",
                "state": "done",
            },
            {
                "key": "investigate",
                "state": "skipped",
            },
            {
                "key": "escape",
                "state": "done",
                "quote": quote,
            },
            {
                "key": "dawn",
                "state": "current",
                "narrations": 0,
            },
        ])
    );
}
