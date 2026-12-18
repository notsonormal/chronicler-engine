use crate::domain::model::agent::Kind;
use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::objective::Objective;
use crate::domain::model::quantifier::QuantifierResult;
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::{Trigger, TriggerLoads, TriggerNarration};
use crate::test_support::*;

use super::game_rules_tests::{
    quantifier, rule_step, rule_step_at, rule_step_of, rules_deps_with_triggers, swipe_in,
    RulesDeps,
};

// The order of the Objective steps inside `apply` is the rule of the design: the count, the
// advance that the Quantifier gives, the Triggers on the new state, and the advance that a
// fired `done_by` Trigger gives. No spec scenario sees the order of the steps inside one apply.

fn objective(key: &str, done_when: Option<&str>, done_by: Option<&str>) -> Objective {
    Objective {
        key: key.to_string(),
        direction: format!("Direction of {key}."),
        done_when: done_when.map(str::to_string),
        done_by: done_by.map(str::to_string),
    }
}

fn at_objective(key: &str, narrations: u32) -> SwipeState {
    SwipeState {
        objective: Some(ObjectiveProgress::Current {
            key: key.to_string(),
            narrations,
        }),
        ..swipe_in("room_1")
    }
}

fn objective_trigger(key: &str, objective: &str, after: Option<u32>) -> Trigger {
    Trigger {
        key: key.to_string(),
        character_id: None,
        requirement: None,
        narration: Some(TriggerNarration {
            name: key.to_string(),
            narration_prompt: "A direction.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads::default(),
        objective: Some(objective.to_string()),
        after,
    }
}

fn objective_deps(objectives: Vec<Objective>, triggers: Vec<Trigger>) -> RulesDeps {
    RulesDeps {
        objectives,
        ..rules_deps_with_triggers(TestMap::single_room("room_1"), vec![], triggers)
    }
}

fn done() -> QuantifierResult {
    QuantifierResult {
        objective_done: true,
        ..quantifier(&[], None)
    }
}

fn progress(swipe: &SwipeState) -> Option<(&str, u32)> {
    match swipe.objective.as_ref()? {
        ObjectiveProgress::Current { key, narrations } => Some((key.as_str(), *narrations)),
        ObjectiveProgress::Done => None,
    }
}

fn story_of_three() -> Vec<Objective> {
    vec![
        objective("a", Some("A happened."), None),
        objective("b", None, Some("t_b")),
        objective("c", Some("C happened."), None),
    ]
}

#[test]
fn test_only_a_narration_adds_to_the_count() {
    let deps = objective_deps(story_of_three(), vec![]);
    for (kind, expected) in [
        (Kind::Narration, 3),
        (Kind::Event, 2),
        (Kind::Impersonate, 2),
        (Kind::Draft, 2),
    ] {
        let mut swipe = at_objective("a", 2);
        rule_step_of(kind, &mut swipe, &quantifier(&[], None), &deps).unwrap();
        assert_eq!(progress(&swipe), Some(("a", expected)), "{kind:?}");
    }
}

#[test]
fn test_a_done_answer_moves_to_the_next_objective_and_restarts_the_count() {
    let deps = objective_deps(story_of_three(), vec![]);
    let mut swipe = at_objective("a", 4);

    rule_step(&mut swipe, &done(), &deps).unwrap();

    assert_eq!(progress(&swipe), Some(("b", 0)));
}

#[test]
fn test_a_done_answer_is_ignored_when_the_objective_has_no_done_when_or_the_call_asks_none() {
    let deps = objective_deps(story_of_three(), vec![]);
    let mut swipe = at_objective("b", 0);
    rule_step(&mut swipe, &done(), &deps).unwrap();
    assert_eq!(progress(&swipe), Some(("b", 1)), "a done_by Objective");

    for kind in [Kind::Impersonate, Kind::Draft] {
        let mut swipe = at_objective("a", 0);
        rule_step_of(kind, &mut swipe, &done(), &deps).unwrap();
        assert_eq!(
            progress(&swipe),
            Some(("a", 0)),
            "{kind:?} asks no question"
        );
    }
    let mut swipe = at_objective("a", 0);
    rule_step_of(Kind::Event, &mut swipe, &done(), &deps).unwrap();
    assert_eq!(progress(&swipe), Some(("b", 0)), "an event Narration asks");
}

#[test]
fn test_one_apply_moves_at_most_one_objective_per_kind_of_advance() {
    let story = vec![
        objective("a", Some("A happened."), None),
        objective("b", Some("B happened."), None),
        objective("c", None, None),
    ];
    let deps = objective_deps(story, vec![]);
    let mut swipe = at_objective("a", 0);

    rule_step(&mut swipe, &done(), &deps).unwrap();

    assert_eq!(progress(&swipe), Some(("b", 0)), "a does not run on to c");
}

#[test]
fn test_the_done_by_trigger_of_an_objective_that_just_became_current_waits_for_the_next_apply() {
    let triggers = vec![objective_trigger("t_b", "b", None)];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = at_objective("a", 0);

    let first = rule_step(&mut swipe, &done(), &deps).unwrap();
    assert!(first.fired.is_none(), "held back in the apply that began b");
    assert_eq!(progress(&swipe), Some(("b", 0)));

    let second = rule_step(&mut swipe, &quantifier(&[], None), &deps).unwrap();
    assert_eq!(
        second.fired.map(|record| record.trigger_key),
        Some("t_b".to_string())
    );
    assert_eq!(
        progress(&swipe),
        Some(("c", 0)),
        "the fired Trigger ended b"
    );
}

#[test]
fn test_a_trigger_of_the_new_objective_that_is_not_the_done_by_fires_in_the_same_apply() {
    let triggers = vec![objective_trigger("load_only", "b", None)];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = at_objective("a", 0);

    let outcome = rule_step(&mut swipe, &done(), &deps).unwrap();

    assert_eq!(
        outcome.fired.map(|record| record.trigger_key),
        Some("load_only".to_string()),
        "the Triggers read the state after the Quantifier's advance"
    );
}

#[test]
fn test_the_count_includes_the_narration_of_the_apply_before_an_after_trigger_reads_it() {
    let triggers = vec![objective_trigger("late", "a", Some(2))];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = at_objective("a", 0);

    let first = rule_step(&mut swipe, &quantifier(&[], None), &deps).unwrap();
    assert!(first.fired.is_none(), "1 Narration is short of 2");
    let second = rule_step(&mut swipe, &quantifier(&[], None), &deps).unwrap();
    assert!(second.fired.is_some(), "the second Narration reaches 2");
}

#[test]
fn test_a_trigger_of_another_or_no_current_objective_does_not_match() {
    let triggers = vec![
        objective_trigger("of_b", "b", None),
        objective_trigger("of_missing", "gone", None),
    ];
    let deps = objective_deps(story_of_three(), triggers.clone());

    let mut swipe = at_objective("a", 0);
    assert!(
        rule_step(&mut swipe, &quantifier(&[], None), &deps)
            .unwrap()
            .fired
            .is_none()
    );

    let mut done_swipe = SwipeState {
        objective: Some(ObjectiveProgress::Done),
        ..swipe_in("room_1")
    };
    let mut no_objective = swipe_in("room_1");
    for swipe in [&mut done_swipe, &mut no_objective] {
        assert!(
            rule_step(swipe, &quantifier(&[], None), &deps)
                .unwrap()
                .fired
                .is_none()
        );
    }
}

#[test]
fn test_the_last_objective_done_leaves_none_current() {
    let deps = objective_deps(story_of_three(), vec![]);
    let mut swipe = at_objective("c", 3);

    rule_step(&mut swipe, &done(), &deps).unwrap();

    assert_eq!(swipe.objective, Some(ObjectiveProgress::Done));
    rule_step(&mut swipe, &done(), &deps).unwrap();
    assert_eq!(
        swipe.objective,
        Some(ObjectiveProgress::Done),
        "done stays done"
    );
}

#[test]
fn test_a_state_that_names_an_objective_the_world_lacks_moves_nothing_and_fires_nothing() {
    let deps = objective_deps(story_of_three(), vec![objective_trigger("t", "gone", None)]);
    let mut swipe = at_objective("gone", 1);

    let outcome = rule_step(&mut swipe, &done(), &deps).unwrap();

    assert!(outcome.fired.is_none());
    assert_eq!(progress(&swipe), Some(("gone", 2)), "the count still runs");
}

#[test]
fn test_a_new_direction_loads_the_keyed_entries_that_it_names_at_the_message_that_ended_the_last() {
    use crate::domain::model::lorebook::{EntryMode, LoadedEntryKey, LoreEntry};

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
    let mut swipe = at_objective("a", 0);

    rule_step_at(Kind::Narration, &mut swipe, &done(), &deps, 7).unwrap();

    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Lore("vault".to_string())),
        Some(7)
    );
}

#[test]
fn test_a_done_by_trigger_that_loses_to_an_earlier_event_trigger_keeps_its_objective_current() {
    let triggers = vec![
        objective_trigger("first", "b", None),
        objective_trigger("t_b", "b", None),
    ];
    let deps = objective_deps(story_of_three(), triggers);
    let mut swipe = at_objective("b", 0);

    let first = rule_step(&mut swipe, &quantifier(&[], None), &deps).unwrap();
    assert_eq!(
        first.fired.map(|record| record.trigger_key),
        Some("first".to_string())
    );
    assert_eq!(
        progress(&swipe),
        Some(("b", 1)),
        "the done_by Trigger wrote no event yet"
    );

    swipe.fired_triggers.insert("first".to_string());
    let second = rule_step(&mut swipe, &quantifier(&[], None), &deps).unwrap();
    assert_eq!(
        second.fired.map(|record| record.trigger_key),
        Some("t_b".to_string())
    );
    assert_eq!(
        progress(&swipe),
        Some(("c", 0)),
        "its own event ends the Objective"
    );
}

#[test]
fn test_an_objective_whose_done_by_trigger_the_world_lacks_never_ends() {
    let deps = objective_deps(story_of_three(), vec![]);
    let mut swipe = at_objective("b", 0);

    rule_step(&mut swipe, &quantifier(&[], None), &deps).unwrap();

    assert_eq!(progress(&swipe), Some(("b", 1)));
}
