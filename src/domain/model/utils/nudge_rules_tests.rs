use crate::domain::model::agent::Kind;
use crate::domain::model::lorebook::{EntryMode, LoadedEntryKey, LoreEntry, Lorebook};
use crate::domain::model::objective::Objective;
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::trigger::{Trigger, TriggerLoads};
use crate::domain::model::utils::game_rules::{due_nudges, GameWorld};
use crate::domain::model::utils::game_rules_tests::{
    quantifier, rule_step_at, rules_deps_with_triggers, swipe_in, RulesDeps,
};
use crate::test_support::TestMap;

fn nudge_trigger(
    key: &str,
    nudge: &str,
    every: Option<u32>,
    objective: Option<&str>,
    after: Option<u32>,
    room_id: Option<&str>,
) -> Trigger {
    Trigger {
        key: key.to_string(),
        character_id: None,
        requirement: None,
        narration: None,
        repeat: false,
        room_id: room_id.map(str::to_string),
        region_id: None,
        loads: TriggerLoads::default(),
        objective: objective.map(str::to_string),
        after,
        nudge: Some(nudge.to_string()),
        every,
    }
}

fn world_of<'a>(deps: &'a RulesDeps) -> GameWorld<'a> {
    GameWorld {
        map: &deps.map,
        characters: &deps.characters,
        triggers: &deps.triggers,
        objectives: &deps.objectives,
        lorebook: &deps.lorebook,
        persona_name: &deps.persona.sheet.name,
    }
}

#[test]
fn test_one_shot_nudge_shows_once_never_fires_event_and_respects_starting_state_room() {
    let mut deps = rules_deps_with_triggers(
        TestMap::two_rooms("hall", "kitchen"),
        vec![],
        vec![Trigger {
            repeat: true,
            ..nudge_trigger("tea", "Offer tea.", None, None, None, Some("kitchen"))
        }],
    );
    deps.triggers[0].loads.lore.push("kettle".to_string());
    deps.lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![LoreEntry {
            key: "kettle".to_string(),
            name: "Kettle".to_string(),
            text: "A copper kettle.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["kettle".to_string()],
        }],
    };
    let mut swipe = swipe_in("hall");

    assert!(due_nudges(&swipe, &world_of(&deps)).is_empty());
    // Entering kitchen during Narration 1 must not consume the nudge before Narration 2 starts in kitchen.
    let outcome_1 = rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("kitchen")),
        &deps,
        1,
    )
    .unwrap();
    assert_eq!(outcome_1.fired, None);
    assert!(!swipe.fired_triggers.contains("tea"));
    assert_eq!(swipe.narration_count, 1);

    let start_of_2 = swipe.clone();
    assert_eq!(
        due_nudges(&start_of_2, &world_of(&deps))
            .iter()
            .map(|t| t.key.as_str())
            .collect::<Vec<_>>(),
        vec!["tea"]
    );
    // Retry reads the same starting state and sees the same nudge.
    assert_eq!(
        due_nudges(&start_of_2, &world_of(&deps))
            .iter()
            .map(|t| t.key.as_str())
            .collect::<Vec<_>>(),
        vec!["tea"]
    );

    // Leaving kitchen during Narration 2 still consumes the nudge because Narration 2 showed it.
    let outcome_2 = rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("hall")),
        &deps,
        2,
    )
    .unwrap();
    assert_eq!(outcome_2.fired, None);
    assert!(swipe.fired_triggers.contains("tea"));
    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Lore("kettle".to_string())),
        Some(2)
    );
    assert!(due_nudges(&swipe, &world_of(&deps)).is_empty());

    // Returning to kitchen never shows the one-shot nudge again, even with `repeat: true`.
    swipe.movement.current_room_id = "kitchen".to_string();
    assert!(due_nudges(&swipe, &world_of(&deps)).is_empty());
}

#[test]
fn test_repeating_nudge_fires_every_three_objective_narrations_and_stops_when_condition_fails() {
    let mut deps = rules_deps_with_triggers(
        TestMap::two_rooms("hall", "kitchen"),
        vec![],
        vec![nudge_trigger(
            "tired",
            "Laurie yawns.",
            Some(3),
            Some("first_night"),
            Some(2),
            Some("kitchen"),
        )],
    );
    deps.objectives = vec![Objective {
        key: "first_night".to_string(),
        direction: "Night deepens.".to_string(),
        done_when: None,
        done_by: None,
        needs: vec![],
        material: vec![],
    }];
    let mut swipe = swipe_in("kitchen");
    swipe.objectives = ObjectiveProgress::starting(&deps.objectives, &[]);

    let mut shown_on = Vec::new();
    for narration_num in 1..=10 {
        let in_room = narration_num != 6;
        swipe.movement.current_room_id = if in_room {
            "kitchen".to_string()
        } else {
            "hall".to_string()
        };
        if !due_nudges(&swipe, &world_of(&deps)).is_empty() {
            shown_on.push(narration_num);
        }
        rule_step_at(
            Kind::Narration,
            &mut swipe,
            &quantifier(&[], None),
            &deps,
            narration_num as i64,
        )
        .unwrap();
    }
    // `after: 2` makes narration 3 the 1st matching narration; `every: 3` hits 3, 6 (skipped: in hall), and 9.
    assert_eq!(shown_on, vec![3, 9]);
    assert_eq!(swipe.nudge_first_shown.get("tired"), Some(&2));
}

#[test]
fn test_game_level_repeating_nudge_tracks_game_narrations_and_event_does_not_advance() {
    let deps = rules_deps_with_triggers(
        TestMap::single_room("hall"),
        vec![],
        vec![nudge_trigger(
            "clock",
            "Clock chimes.",
            Some(3),
            None,
            None,
            None,
        )],
    );
    let mut swipe = swipe_in("hall");

    let mut shown_on = Vec::new();
    for narration_num in 1..=7 {
        if !due_nudges(&swipe, &world_of(&deps)).is_empty() {
            shown_on.push(narration_num);
        }
        rule_step_at(
            Kind::Narration,
            &mut swipe,
            &quantifier(&[], None),
            &deps,
            narration_num as i64,
        )
        .unwrap();
        if narration_num == 1 {
            // An Event narration must not advance narration_count or touch nudge state.
            let before = (
                swipe.narration_count,
                swipe.fired_triggers.clone(),
                swipe.nudge_first_shown.clone(),
            );
            rule_step_at(Kind::Event, &mut swipe, &quantifier(&[], None), &deps, 100).unwrap();
            assert_eq!(
                (
                    swipe.narration_count,
                    swipe.fired_triggers.clone(),
                    swipe.nudge_first_shown.clone(),
                ),
                before
            );
        }
    }
    assert_eq!(shown_on, vec![1, 4, 7]);
}

#[test]
fn test_repeating_nudge_with_loads_tracks_held_entries_only_when_due() {
    let mut deps = rules_deps_with_triggers(
        TestMap::single_room("hall"),
        vec![],
        vec![Trigger {
            loads: TriggerLoads {
                characters: vec![],
                lore: vec!["fatigue".to_string()],
            },
            ..nudge_trigger("tired", "Laurie yawns.", Some(3), None, None, None)
        }],
    );
    deps.lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![LoreEntry {
            key: "fatigue".to_string(),
            name: "Fatigue".to_string(),
            text: "Heavy eyes.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec![],
        }],
    };
    let mut swipe = swipe_in("hall");
    let fatigue = LoadedEntryKey::Lore("fatigue".to_string());

    rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], None),
        &deps,
        1,
    )
    .unwrap();
    assert!(swipe.held_by_repeating_triggers.contains(&fatigue));
    assert_eq!(swipe.loaded_entries.get(&fatigue), Some(1));

    rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], None),
        &deps,
        2,
    )
    .unwrap();
    assert!(!swipe.held_by_repeating_triggers.contains(&fatigue));
}
