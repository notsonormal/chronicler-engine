use crate::domain::model::agent::Kind;
use crate::domain::model::lorebook::{EntryMode, LoadedEntryKey, LoreEntry, Lorebook};
use crate::domain::model::objective::{CompletedObjective, Objective};
use crate::domain::model::state::objective_progress::{ObjectiveProgress, ObjectiveState};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::{Trigger, TriggerLoads, TriggerNarration};
use crate::domain::model::utils::game_rules::{apply, objectives_done_by, GameWorld, RulesOutcome};
use crate::test_support::*;

use super::game_rules_tests::{quantifier, rules_deps_with_triggers, swipe_in, RulesDeps};

fn objective(
    key: &str,
    done_when: Option<&str>,
    done_by: Option<&str>,
    needs: &[&str],
    material: &[&str],
) -> Objective {
    Objective {
        key: key.to_string(),
        direction: format!("Direction of {key}."),
        done_when: done_when.map(str::to_string),
        done_by: done_by.map(str::to_string),
        needs: needs.iter().map(|s| (*s).to_string()).collect(),
        material: material.iter().map(|s| (*s).to_string()).collect(),
    }
}

fn objective_trigger(key: &str, objective: &str, after: Option<u32>, with_event: bool) -> Trigger {
    Trigger {
        key: key.to_string(),
        character_id: None,
        requirement: None,
        narration: with_event.then(|| TriggerNarration {
            name: key.to_string(),
            narration_prompt: "A direction.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads::default(),
        objective: Some(objective.to_string()),
        after,
        nudge: None,
        every: None,
    }
}

fn objective_deps(objectives: Vec<Objective>, triggers: Vec<Trigger>) -> RulesDeps {
    RulesDeps {
        objectives,
        ..rules_deps_with_triggers(TestMap::single_room("room_1"), vec![], triggers)
    }
}

fn run_apply(
    kind: Kind,
    swipe: &mut SwipeState,
    done_objectives: &[&str],
    deps: &RulesDeps,
    current_message: i64,
    kept_history_floor: i64,
) -> RulesOutcome {
    let world = GameWorld {
        map: &deps.map,
        characters: &deps.characters,
        triggers: &deps.triggers,
        lorebook: &deps.lorebook,
        persona_name: &deps.persona.sheet.name,
        objectives: &deps.objectives,
    };
    let done: Vec<CompletedObjective> = done_objectives
        .iter()
        .map(|k| CompletedObjective::without_quote(*k))
        .collect();
    let outcome = apply(
        swipe.clone(),
        &quantifier(&[], None),
        &done,
        &world,
        kind,
        current_message,
        kept_history_floor,
    )
    .expect("apply succeeds");
    *swipe = outcome.state.clone();
    outcome
}

fn starting_swipe(objectives: &[Objective], scenario_objectives: &[&str]) -> SwipeState {
    let named: Vec<String> = scenario_objectives
        .iter()
        .map(|s| (*s).to_string())
        .collect();
    SwipeState {
        objectives: ObjectiveProgress::starting(objectives, &named),
        ..swipe_in("room_1")
    }
}

fn story_of_three() -> Vec<Objective> {
    vec![
        objective("a", Some("A happened."), None, &[], &[]),
        objective("b", None, Some("t_b"), &["a"], &[]),
        objective("c", Some("C happened."), None, &["b"], &[]),
    ]
}

#[test]
fn test_starting_state_from_scenario_marks_named_current_and_transitive_needs_done() {
    let objectives = vec![
        objective("a", Some("A."), None, &[], &[]),
        objective("b", Some("B."), None, &["a"], &[]),
        objective("c", Some("C."), None, &["b"], &[]),
        objective("side", Some("Side."), None, &[], &[]),
    ];

    let empty_scenario = starting_swipe(&objectives, &[]);
    assert!(empty_scenario.objectives.is_current("a"));
    assert!(empty_scenario.objectives.is_current("side"));
    assert_eq!(
        empty_scenario.objectives.get("b"),
        Some(&ObjectiveState::Waiting)
    );
    assert_eq!(
        empty_scenario.objectives.get("c"),
        Some(&ObjectiveState::Waiting)
    );

    let late_scenario = starting_swipe(&objectives, &["c"]);
    assert_eq!(
        late_scenario.objectives.get("a"),
        Some(&ObjectiveState::Done {
            started_at: None,
            ended_at: None,
            quote: None,
        })
    );
    assert_eq!(
        late_scenario.objectives.get("b"),
        Some(&ObjectiveState::Done {
            started_at: None,
            ended_at: None,
            quote: None,
        })
    );
    assert_eq!(
        late_scenario.objectives.get("c"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 0,
        })
    );
    assert_eq!(
        late_scenario.objectives.get("side"),
        Some(&ObjectiveState::Waiting)
    );
}

#[test]
fn test_only_a_narration_adds_to_the_count_of_each_current_objective() {
    let story = vec![
        objective("a", Some("A."), None, &[], &[]),
        objective("b", Some("B."), None, &[], &[]),
    ];
    let deps = objective_deps(story.clone(), vec![]);
    for (kind, expected) in [
        (Kind::Narration, 1),
        (Kind::Event, 0),
        (Kind::Impersonate, 0),
        (Kind::Draft, 0),
    ] {
        let mut swipe = starting_swipe(&story, &[]);
        run_apply(kind, &mut swipe, &[], &deps, 1, 0);
        assert_eq!(
            swipe.objectives.current_narrations("a"),
            Some(expected),
            "{kind:?}"
        );
        assert_eq!(
            swipe.objectives.current_narrations("b"),
            Some(expected),
            "{kind:?}"
        );
    }
}

#[test]
fn test_a_done_objective_skips_every_needed_objective_through_two_steps() {
    let story = vec![
        objective("a", Some("A."), None, &[], &[]),
        objective("b", Some("B."), None, &["a"], &[]),
        objective("c", Some("C."), None, &["b"], &[]),
        objective("d", Some("D."), None, &["c"], &[]),
    ];
    let deps = objective_deps(story.clone(), vec![]);
    let mut swipe = starting_swipe(&story, &[]);

    run_apply(Kind::Narration, &mut swipe, &["c"], &deps, 4, 0);

    assert_eq!(
        swipe.objectives.get("c"),
        Some(&ObjectiveState::Done {
            started_at: None,
            ended_at: Some(4),
            quote: None,
        })
    );
    assert_eq!(
        swipe.objectives.get("b"),
        Some(&ObjectiveState::Skipped {
            started_at: None,
            ended_at: 4,
        })
    );
    assert_eq!(
        swipe.objectives.get("a"),
        Some(&ObjectiveState::Skipped {
            started_at: Some(0),
            ended_at: 4,
        })
    );
    assert_eq!(
        swipe.objectives.get("d"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 4,
        })
    );
}

#[test]
fn test_two_objectives_become_current_at_once_when_they_need_the_same_done_objective() {
    let story = vec![
        objective("root", Some("Root."), None, &[], &[]),
        objective("left", Some("Left."), None, &["root"], &[]),
        objective("right", Some("Right."), None, &["root"], &[]),
    ];
    let deps = objective_deps(story.clone(), vec![]);
    let mut swipe = starting_swipe(&story, &[]);

    run_apply(Kind::Narration, &mut swipe, &["root"], &deps, 2, 0);

    assert!(swipe.objectives.is_ended("root"));
    assert_eq!(
        swipe.objectives.get("left"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 2,
        })
    );
    assert_eq!(
        swipe.objectives.get("right"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 2,
        })
    );
}

#[test]
fn test_an_objective_that_needs_two_others_waits_until_both_have_ended() {
    let story = vec![
        objective("left", Some("Left."), None, &[], &[]),
        objective("right", Some("Right."), None, &[], &[]),
        objective("join", Some("Join."), None, &["left", "right"], &[]),
    ];
    let deps = objective_deps(story.clone(), vec![]);
    let mut swipe = starting_swipe(&story, &[]);

    run_apply(Kind::Narration, &mut swipe, &["left"], &deps, 1, 0);
    assert_eq!(
        swipe.objectives.get("join"),
        Some(&ObjectiveState::Waiting),
        "join must wait while right is still current"
    );

    run_apply(Kind::Narration, &mut swipe, &["right"], &deps, 2, 0);
    assert_eq!(
        swipe.objectives.get("join"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 2,
        }),
        "join becomes current once both needs have ended"
    );
}

#[test]
fn test_completing_both_a_dependent_and_its_dependency_in_one_apply_leaves_both_done() {
    let story = vec![
        objective("a", Some("A."), None, &[], &[]),
        objective("b", Some("B."), None, &["a"], &[]),
    ];
    let deps = objective_deps(story.clone(), vec![]);
    let mut swipe = starting_swipe(&story, &[]);

    run_apply(Kind::Narration, &mut swipe, &["b", "a"], &deps, 3, 0);

    assert_eq!(
        swipe.objectives.get("a"),
        Some(&ObjectiveState::Done {
            started_at: Some(0),
            ended_at: Some(3),
            quote: None,
        })
    );
    assert_eq!(
        swipe.objectives.get("b"),
        Some(&ObjectiveState::Done {
            started_at: None,
            ended_at: Some(3),
            quote: None,
        })
    );
}

#[test]
fn test_ended_objective_never_changes_again_except_by_restoring_earlier_swipe_state() {
    let story = vec![
        objective("a", Some("A."), None, &[], &["mat_a"]),
        objective("b", Some("B."), None, &["a"], &["mat_b"]),
    ];
    let mut deps = objective_deps(story.clone(), vec![]);
    deps.lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![
            LoreEntry {
                key: "mat_a".to_string(),
                name: "Mat A".to_string(),
                text: "A.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
            LoreEntry {
                key: "mat_b".to_string(),
                name: "Mat B".to_string(),
                text: "B.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
        ],
    };
    let before = starting_swipe(&story, &[]);
    let mut after = before.clone();

    run_apply(Kind::Narration, &mut after, &["b"], &deps, 5, 0);
    let mat_b = LoadedEntryKey::Lore("mat_b".to_string());
    assert_eq!(
        after.objectives.get("a"),
        Some(&ObjectiveState::Skipped {
            started_at: Some(0),
            ended_at: 5,
        })
    );
    assert_eq!(
        after.objectives.get("b"),
        Some(&ObjectiveState::Done {
            started_at: None,
            ended_at: Some(5),
            quote: None,
        })
    );

    // Calling apply again cannot turn Skipped `a` into Done or change `ended_at`.
    run_apply(Kind::Narration, &mut after, &["a", "b"], &deps, 6, 0);
    assert_eq!(
        after.objectives.get("a"),
        Some(&ObjectiveState::Skipped {
            started_at: Some(0),
            ended_at: 5,
        })
    );
    assert_eq!(
        after.objectives.get("b"),
        Some(&ObjectiveState::Done {
            started_at: None,
            ended_at: Some(5),
            quote: None,
        })
    );

    // Retry restores `before`, undoing the done, the skip, and the started_at stamp.
    let mut retried = before.clone();
    run_apply(Kind::Narration, &mut retried, &["a"], &deps, 5, 0);
    assert_eq!(
        retried.loaded_entries.get(&mat_b),
        None,
        "material belongs to <ObjectiveStarted>, not loaded_entries"
    );
    assert_eq!(
        retried.objectives.get("b"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 5,
        })
    );
    assert!(before.objectives.is_current("a"));
    assert_eq!(before.objectives.get("b"), Some(&ObjectiveState::Waiting));
}

#[test]
fn test_the_done_by_trigger_of_an_objective_that_just_became_current_waits_for_the_next_apply() {
    let triggers = vec![objective_trigger("t_b", "b", None, false)];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = starting_swipe(&deps.objectives, &[]);

    let first = run_apply(Kind::Narration, &mut swipe, &["a"], &deps, 1, 0);
    assert!(first.fired.is_none(), "held back in the apply that began b");
    assert!(swipe.objectives.is_current("b"));

    let second = run_apply(Kind::Narration, &mut swipe, &[], &deps, 2, 0);
    assert!(second.fired.is_none(), "no event trigger");
    assert!(swipe.objectives.is_ended("b"));
    assert!(swipe.objectives.is_current("c"));
}

#[test]
fn test_a_trigger_of_the_new_objective_that_is_not_the_done_by_fires_in_the_same_apply() {
    let triggers = vec![objective_trigger("load_only", "b", None, true)];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = starting_swipe(&deps.objectives, &[]);

    let outcome = run_apply(Kind::Narration, &mut swipe, &["a"], &deps, 1, 0);

    assert_eq!(
        outcome.fired.map(|record| record.trigger_key),
        Some("load_only".to_string())
    );
}

#[test]
fn test_each_current_objective_keeps_its_own_narration_count_for_after() {
    let story = vec![
        objective("a", Some("A."), None, &[], &[]),
        objective("b", Some("B."), None, &[], &[]),
    ];
    let triggers = vec![
        objective_trigger("late_a", "a", Some(2), true),
        objective_trigger("early_b", "b", Some(1), true),
    ];
    let deps = objective_deps(story.clone(), triggers);
    let mut swipe = starting_swipe(&story, &[]);
    swipe.objectives.insert(
        "a".to_string(),
        ObjectiveState::Current {
            narrations: 0,
            started_at: 0,
        },
    );
    swipe.objectives.insert(
        "b".to_string(),
        ObjectiveState::Current {
            narrations: 0,
            started_at: 0,
        },
    );

    let first = run_apply(Kind::Narration, &mut swipe, &[], &deps, 1, 0);
    assert_eq!(
        first.fired.map(|record| record.trigger_key),
        Some("early_b".to_string())
    );
    swipe.fired_triggers.insert("early_b".to_string());

    let second = run_apply(Kind::Narration, &mut swipe, &[], &deps, 2, 0);
    assert_eq!(
        second.fired.map(|record| record.trigger_key),
        Some("late_a".to_string())
    );
}

#[test]
fn test_a_trigger_of_a_waiting_done_or_skipped_objective_does_not_match() {
    let triggers = vec![
        objective_trigger("of_a", "a", None, true),
        objective_trigger("of_b", "b", None, true),
        objective_trigger("of_missing", "gone", None, true),
    ];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = starting_swipe(&deps.objectives, &[]);
    swipe.objectives.insert(
        "a".to_string(),
        ObjectiveState::Skipped {
            started_at: Some(0),
            ended_at: 1,
        },
    );
    swipe.objectives.insert(
        "b".to_string(),
        ObjectiveState::Done {
            started_at: None,
            ended_at: Some(1),
            quote: None,
        },
    );

    assert!(
        run_apply(Kind::Narration, &mut swipe, &[], &deps, 2, 0)
            .fired
            .is_none()
    );
}

#[test]
fn test_a_done_by_trigger_with_an_event_ends_nothing_on_the_matching_narration() {
    let triggers = vec![objective_trigger("t_b", "b", None, true)];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = starting_swipe(&deps.objectives, &["b"]);

    // Matching Narration queues the event Narration, but leaves `b` Current until the event saves.
    let matching = run_apply(Kind::Narration, &mut swipe, &[], &deps, 5, 0);
    assert_eq!(
        matching
            .fired
            .as_ref()
            .map(|record| record.trigger_key.as_str()),
        Some("t_b")
    );
    assert!(
        swipe.objectives.is_current("b"),
        "if the event call fails, `b` stays current so the Trigger can fire again or be Retriggered"
    );
    assert_eq!(swipe.objectives.get("c"), Some(&ObjectiveState::Waiting));

    // When the event Narration succeeds and saves, its state ends `b` and promotes `c`.
    let event_done = objectives_done_by(&swipe, "t_b", &deps.objectives);
    assert_eq!(event_done, vec![CompletedObjective::without_quote("b")]);
    let done_refs: Vec<&str> = event_done.iter().map(|entry| entry.key.as_str()).collect();
    run_apply(Kind::Event, &mut swipe, &done_refs, &deps, 6, 0);
    assert_eq!(
        swipe.objectives.get("b"),
        Some(&ObjectiveState::Done {
            started_at: Some(0),
            ended_at: Some(6),
            quote: None,
        })
    );
    assert_eq!(
        swipe.objectives.get("c"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 6,
        })
    );
}

#[test]
fn test_a_done_by_trigger_without_an_event_ends_its_objective_on_the_matching_narration() {
    let triggers = vec![objective_trigger("t_b", "b", None, false)];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = starting_swipe(&deps.objectives, &["b"]);

    let outcome = run_apply(Kind::Narration, &mut swipe, &[], &deps, 3, 0);

    assert!(outcome.fired.is_none());
    assert_eq!(
        swipe.objectives.get("b"),
        Some(&ObjectiveState::Done {
            started_at: Some(0),
            ended_at: Some(3),
            quote: None,
        })
    );
    assert_eq!(
        swipe.objectives.get("c"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 3,
        })
    );
}

#[test]
fn test_material_stays_out_of_loaded_entries_and_records_started_at_for_same_turn_end() {
    let story = vec![
        objective("chase", Some("Lost heli."), None, &[], &[]),
        objective(
            "bridge",
            Some("Found bar."),
            None,
            &["chase"],
            &["bridge_lore"],
        ),
    ];
    let mut deps = objective_deps(story.clone(), vec![]);
    deps.lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![LoreEntry {
            key: "bridge_lore".to_string(),
            name: "Langston Bridge".to_string(),
            text: "A bar sits near the bridge.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec![],
        }],
    };
    let mut swipe = starting_swipe(&story, &[]);

    run_apply(Kind::Narration, &mut swipe, &["chase"], &deps, 5, 0);
    let bridge_lore = LoadedEntryKey::Lore("bridge_lore".to_string());
    assert_eq!(
        swipe.loaded_entries.get(&bridge_lore),
        None,
        "material is rendered in <ObjectiveStarted>, not duplicated in loaded_entries"
    );
    assert_eq!(
        swipe.objectives.get("bridge"),
        Some(&ObjectiveState::Current {
            narrations: 0,
            started_at: 5,
        })
    );

    // Even when `bridge` ends on the very next Narration (its first Narration), `started_at`
    // stays recorded so `<ObjectiveStarted>` still renders its material at Message 5.
    run_apply(Kind::Narration, &mut swipe, &["bridge"], &deps, 6, 0);
    assert_eq!(swipe.loaded_entries.get(&bridge_lore), None);
    assert_eq!(
        swipe.objectives.get("bridge"),
        Some(&ObjectiveState::Done {
            started_at: Some(5),
            ended_at: Some(6),
            quote: None,
        })
    );
}

#[test]
fn test_a_new_direction_loads_the_keyed_entries_that_it_names_at_the_message_that_ended_the_last() {
    let mut deps = objective_deps(story_of_three(), vec![]);
    deps.objectives[1].direction = "The vault hums under the floor.".to_string();
    deps.lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![LoreEntry {
            key: "vault".to_string(),
            name: "Vault".to_string(),
            text: "Hidden.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["vault".to_string()],
        }],
    };
    let mut swipe = starting_swipe(&deps.objectives, &[]);

    run_apply(Kind::Narration, &mut swipe, &["a"], &deps, 7, 0);

    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Lore("vault".to_string())),
        Some(7)
    );
}

#[test]
fn test_a_state_that_names_an_objective_the_world_lacks_moves_nothing_and_fires_nothing() {
    let deps = objective_deps(
        story_of_three(),
        vec![objective_trigger("t", "gone", None, true)],
    );
    let mut swipe = swipe_in("room_1");
    swipe.objectives.insert(
        "gone".to_string(),
        ObjectiveState::Current {
            narrations: 1,
            started_at: 0,
        },
    );

    let outcome = run_apply(Kind::Narration, &mut swipe, &["gone"], &deps, 2, 0);

    assert!(outcome.fired.is_none());
    assert_eq!(swipe.objectives.current_narrations("gone"), Some(2));
}

#[test]
fn test_an_objective_whose_done_by_trigger_the_world_lacks_never_ends() {
    let deps = objective_deps(story_of_three(), vec![]);
    let mut swipe = starting_swipe(&deps.objectives, &["b"]);

    run_apply(Kind::Narration, &mut swipe, &[], &deps, 1, 0);

    assert_eq!(swipe.objectives.current_narrations("b"), Some(1));
}

#[test]
fn test_done_quote_is_stored_serialized_deserialized_and_undone_on_retry() {
    let story = vec![
        objective("a", Some("Cassie is free."), None, &[], &[]),
        objective("b", Some("They left town."), None, &["a"], &[]),
    ];
    let deps = objective_deps(story.clone(), vec![]);
    let world = GameWorld {
        map: &deps.map,
        characters: &deps.characters,
        triggers: &deps.triggers,
        lorebook: &deps.lorebook,
        persona_name: &deps.persona.sheet.name,
        objectives: &deps.objectives,
    };
    let before = starting_swipe(&story, &[]);
    let done = vec![
        CompletedObjective {
            key: "a".to_string(),
            quote: Some("  Cassie stepped out onto the street.  ".to_string()),
        },
        CompletedObjective {
            key: "b".to_string(),
            quote: Some("   ".to_string()),
        },
    ];
    let outcome = apply(
        before.clone(),
        &quantifier(&[], None),
        &done,
        &world,
        Kind::Narration,
        3,
        0,
    )
    .expect("apply succeeds");

    assert_eq!(
        outcome
            .state
            .objectives
            .get("a")
            .and_then(ObjectiveState::quote),
        Some("Cassie stepped out onto the street.")
    );
    assert_eq!(
        outcome
            .state
            .objectives
            .get("b")
            .and_then(ObjectiveState::quote),
        None
    );

    let json = serde_json::to_value(&outcome.state.objectives).expect("objectives serialize");
    assert_eq!(json["a"]["quote"], "Cassie stepped out onto the street.");
    assert!(json["b"].get("quote").is_none());

    let legacy: ObjectiveState =
        serde_json::from_str(r#"{"state":"done","started_at":0,"ended_at":3}"#)
            .expect("legacy Done without quote deserializes");
    assert_eq!(legacy.quote(), None);

    // Retry restores `before`, removing the ended state and its quote.
    assert!(before.objectives.is_current("a"));
    assert_eq!(
        before.objectives.get("a").and_then(ObjectiveState::quote),
        None
    );
}
