use std::collections::{BTreeSet, HashMap};
use std::sync::Arc;

use proptest::prelude::*;

use crate::domain::model::agent::Kind;
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::generation::GenerationOrder;
use crate::domain::model::lorebook::{LoadedEntries, Lorebook};
use crate::domain::model::map::{MapDef, Room};
use crate::domain::model::message::SwipeAt;
use crate::domain::model::objective::Objective;
use crate::domain::model::quantifier::QuantifierResult;
use crate::domain::model::state::event_record::EventRecord;
use crate::domain::model::state::movement::MovementState;
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::state::scene_state::SceneState;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::{
    ComparisonOperator, Encounters, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
};
use crate::domain::model::utils::game_rules::{apply, GameWorld, RulesOutcome};
use crate::test_support::*;

struct RulesDeps {
    map: Arc<MapDef>,
    persona: Arc<PersonaCard>,
    characters: HashMap<String, CharacterCard>,
    triggers: Vec<Trigger>,
    lorebook: Lorebook,
    objectives: Vec<Objective>,
}

fn rules_deps(map: MapDef, characters: Vec<CharacterCard>) -> RulesDeps {
    rules_deps_with_triggers(map, characters, vec![])
}

fn rules_deps_with_triggers(
    map: MapDef,
    characters: Vec<CharacterCard>,
    triggers: Vec<Trigger>,
) -> RulesDeps {
    RulesDeps {
        map: Arc::new(map),
        persona: Arc::new(TestPersona::standard()),
        characters: characters
            .into_iter()
            .map(|character| (character.id.clone(), character))
            .collect(),
        triggers,
        lorebook: Lorebook::default(),
        objectives: vec![],
    }
}

fn deps_with_carla(room_id: &str) -> RulesDeps {
    rules_deps(
        TestMap::single_room(room_id),
        vec![TestCharacter::named("carla", "Carla")],
    )
}

fn swipe_in(room_id: &str) -> SwipeState {
    swipe_with(room_id, vec![], Encounters::default())
}

fn swipe_with(room_id: &str, present: Vec<&str>, log: Encounters) -> SwipeState {
    swipe_with_fired(room_id, present, log, BTreeSet::new())
}

fn swipe_with_fired(
    room_id: &str,
    present: Vec<&str>,
    log: Encounters,
    fired_triggers: BTreeSet<String>,
) -> SwipeState {
    SwipeState {
        event_record: None,
        movement: MovementState::at(room_id),
        scene: SceneState {
            characters_present: present.into_iter().map(str::to_string).collect(),
        },
        encounters: log,
        fired_triggers,
        loaded_entries: LoadedEntries::new(),
        held_by_repeating_triggers: BTreeSet::new(),
        objective: None,
    }
}

fn log_of(character_id: &str, times_met: u32, currently_meeting: bool) -> Encounters {
    let mut log = Encounters::default();
    if times_met > 0 || currently_meeting {
        let entry = log.characters.entry(character_id.to_string()).or_default();
        entry.times_met = times_met;
        entry.currently_meeting = currently_meeting;
    }
    log
}

fn quantifier(character_ids: &[&str], destination: Option<&str>) -> QuantifierResult {
    QuantifierResult {
        present: character_ids.iter().map(|id| id.to_string()).collect(),
        destination: destination.map(str::to_string),
        new_room_description: None,
        objective_done: false,
    }
}

fn quantifier_adding(destination: &str, description: Option<&str>) -> QuantifierResult {
    QuantifierResult {
        new_room_description: description.map(str::to_string),
        ..quantifier(&[], Some(destination))
    }
}

fn rule_step_of(
    kind: Kind,
    swipe: &mut SwipeState,
    result: &QuantifierResult,
    deps: &RulesDeps,
) -> Result<RulesOutcome, crate::error::EngineError> {
    let world = GameWorld {
        map: &deps.map,
        characters: &deps.characters,
        triggers: &deps.triggers,
        lorebook: &deps.lorebook,
        persona_name: &deps.persona.sheet.name,
        objectives: &deps.objectives,
    };
    let outcome = apply(swipe.clone(), result, &world, kind, 0, 0)?;
    *swipe = outcome.state.clone();
    Ok(outcome)
}

fn rule_step(
    swipe: &mut SwipeState,
    result: &QuantifierResult,
    deps: &RulesDeps,
) -> Result<RulesOutcome, crate::error::EngineError> {
    rule_step_of(Kind::Narration, swipe, result, deps)
}

fn event_record_of(trigger_key: &str, header_name: &str, repeat: bool) -> EventRecord {
    EventRecord {
        trigger_key: trigger_key.to_string(),
        repeat,
        header_name: header_name.to_string(),
        direction: "A direction.".to_string(),
    }
}

fn make_trigger(
    key: &str,
    character_id: &str,
    requirement: TriggerRequirement,
    repeat: bool,
) -> Trigger {
    Trigger {
        key: key.to_string(),
        character_id: Some(character_id.to_string()),
        requirement: Some(requirement),
        narration: Some(TriggerNarration {
            name: "Test Event".to_string(),
            narration_prompt: "Test trigger".to_string(),
        }),
        repeat,
        room_id: None,
        region_id: None,
        loads: TriggerLoads::default(),
        objective: None,
        after: None,
    }
}

fn make_trigger_with_room(
    key: &str,
    character_id: &str,
    requirement: TriggerRequirement,
    repeat: bool,
    room_id: &str,
) -> Trigger {
    Trigger {
        key: key.to_string(),
        character_id: Some(character_id.to_string()),
        requirement: Some(requirement),
        narration: Some(TriggerNarration {
            name: "Test Event".to_string(),
            narration_prompt: "Test trigger".to_string(),
        }),
        repeat,
        room_id: Some(room_id.to_string()),
        region_id: None,
        loads: TriggerLoads::default(),
        objective: None,
        after: None,
    }
}

fn always_met_trigger(key: &str, character_id: &str, name: &str) -> Trigger {
    let mut trigger = make_trigger(
        key,
        character_id,
        requirement(ComparisonOperator::Gte, 0),
        true,
    );
    trigger.narration = Some(TriggerNarration {
        name: name.to_string(),
        narration_prompt: "Test trigger".to_string(),
    });
    trigger
}

fn requirement(operator: ComparisonOperator, threshold: u32) -> TriggerRequirement {
    TriggerRequirement {
        operator,
        threshold,
    }
}

fn trigger_shapes() -> impl Strategy<Value = (Trigger, bool)> {
    (
        any::<bool>(),
        any::<bool>(),
        prop_oneof![Just(None), Just(Some("room_1")), Just(Some("room_2"))],
        prop_oneof![
            Just((ComparisonOperator::Eq, 0u32)),
            Just((ComparisonOperator::Gte, 0u32)),
            Just((ComparisonOperator::Lt, 3u32)),
        ],
    )
        .prop_map(|(repeat, fired, room_id, (operator, threshold))| {
            (
                Trigger {
                    key: "test_event".to_string(),
                    character_id: Some("gabriella".to_string()),
                    requirement: Some(requirement(operator, threshold)),
                    narration: Some(TriggerNarration {
                        name: "Test Event".to_string(),
                        narration_prompt: "Test trigger".to_string(),
                    }),
                    repeat,
                    room_id: room_id.map(|room_id| room_id.to_string()),
                    region_id: None,
                    loads: TriggerLoads::default(),
                    objective: None,
                    after: None,
                },
                fired,
            )
        })
}

struct TriggerCase {
    deps: RulesDeps,
    swipe: SwipeState,
}

fn trigger_case(
    trigger: Trigger,
    fired: bool,
    present_before: bool,
    times_met: u32,
) -> TriggerCase {
    let character = TestCharacter::named("gabriella", "Gabriella");
    let trigger_key = trigger.key.clone();
    let deps = rules_deps_with_triggers(
        TestMap::two_rooms("room_1", "room_2"),
        vec![character],
        vec![trigger],
    );

    let log = log_of("gabriella", times_met, present_before);
    let mut fired_triggers = BTreeSet::new();
    if fired {
        fired_triggers.insert(trigger_key);
    }
    let present = if present_before {
        vec!["gabriella"]
    } else {
        vec![]
    };

    TriggerCase {
        deps,
        swipe: swipe_with_fired("room_1", present, log, fired_triggers),
    }
}

fn matched(swipe: &mut SwipeState, deps: &RulesDeps, named: &[&str]) -> Option<EventRecord> {
    rule_step(swipe, &quantifier(named, None), deps)
        .expect("the rule step keeps the state consistent")
        .fired
}

fn event_state_of(start: &SwipeState, record: &EventRecord) -> SwipeState {
    GenerationOrder::event_after(
        SwipeAt {
            message: 1,
            swipe: 0,
        },
        record.clone(),
    )
    .write(String::new(), start)
    .swipe
    .state
}

#[test]
fn test_the_step_without_a_movement_keeps_the_room() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("room1");

    rule_step(&mut swipe, &quantifier(&["carla"], None), &deps).unwrap();

    assert_eq!(swipe.movement.current_room_id, "room1");
}

#[test]
fn test_the_step_sets_the_characters_it_names() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("room1");

    rule_step(&mut swipe, &quantifier(&["carla"], None), &deps).unwrap();

    assert_eq!(swipe.scene.characters_present, vec!["carla".to_string()]);
    assert!(swipe.encounters.is_currently_meeting("carla"));
    assert_eq!(swipe.encounters.get_times_met("carla"), 1);
}

#[test]
fn test_the_step_walks_into_a_room_of_the_map() {
    let deps = rules_deps(
        TestMap::two_rooms("room1", "room2"),
        vec![TestCharacter::named("carla", "Carla")],
    );
    let mut swipe = swipe_in("room1");

    rule_step(&mut swipe, &quantifier(&["carla"], Some("room2")), &deps).unwrap();

    assert_eq!(swipe.movement.current_room_id, "room2");
    assert!(swipe.movement.added_rooms.is_empty());
}

#[test]
fn test_the_step_adds_a_room_the_map_does_not_know() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("room1");

    rule_step(
        &mut swipe,
        &quantifier_adding(
            "Salt Lane Chandlery",
            Some("A cramped shop that smells of tar."),
        ),
        &deps,
    )
    .unwrap();

    assert_eq!(swipe.movement.current_room_id, "added_salt_lane_chandlery");
    let added = &swipe.movement.added_rooms["added_salt_lane_chandlery"];
    assert_eq!(added.name, "Salt Lane Chandlery");
    assert_eq!(added.description, "A cramped shop that smells of tar.");
}

#[test]
fn test_the_step_describes_an_added_room_the_fixed_way_when_the_answer_gives_no_description() {
    let deps = deps_with_carla("room1");

    for description in [None, Some(""), Some("  ")] {
        let mut swipe = swipe_in("room1");

        rule_step(&mut swipe, &quantifier_adding("Cellar", description), &deps).unwrap();

        assert_eq!(
            swipe.movement.added_rooms["added_cellar"].description,
            "A place you have never seen before."
        );
    }
}

#[test]
fn test_the_step_moves_nowhere_for_a_blank_destination() {
    let deps = deps_with_carla("room1");

    for destination in ["", "   "] {
        let mut swipe = swipe_in("room1");

        rule_step(&mut swipe, &quantifier(&[], Some(destination)), &deps).unwrap();

        assert_eq!(swipe.movement.current_room_id, "room1");
        assert!(swipe.movement.added_rooms.is_empty());
    }
}

#[test]
fn test_the_step_uses_a_room_the_rules_added() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("room1");
    let added_id = "added_secret_cave".to_string();
    swipe.movement.added_rooms.insert(
        added_id.clone(),
        Room::added(added_id.clone(), "Secret Cave", "Dark and damp.", None),
    );

    rule_step(&mut swipe, &quantifier(&[], Some(&added_id)), &deps).unwrap();

    assert_eq!(swipe.movement.current_room_id, added_id);
    assert_eq!(
        swipe.movement.added_rooms.len(),
        1,
        "the room is used, not added again"
    );
}

#[test]
fn test_the_step_returns_to_an_added_room_by_a_spelling_of_its_name() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("room1");
    rule_step(
        &mut swipe,
        &quantifier_adding("The Parsonage Kitchen", Some("A cold stone kitchen.")),
        &deps,
    )
    .unwrap();
    swipe.movement.current_room_id = "room1".to_string();

    for spelling in [
        "parsonage kitchen",
        "the Parsonage Kitchen!",
        "Parsonage-Kitchen",
        "parsonage_kitchen",
    ] {
        rule_step(
            &mut swipe,
            &quantifier_adding(spelling, Some("A different text that nothing reads.")),
            &deps,
        )
        .unwrap();

        assert_eq!(
            swipe.movement.current_room_id, "added_parsonage_kitchen",
            "{spelling}"
        );
        assert_eq!(
            swipe.movement.added_rooms.len(),
            1,
            "{spelling} adds no second Room"
        );
        assert_eq!(
            swipe.movement.added_rooms["added_parsonage_kitchen"].description,
            "A cold stone kitchen.",
            "the description is written once"
        );
        swipe.movement.current_room_id = "room1".to_string();
    }
}

#[test]
fn test_the_step_walks_to_a_map_room_named_by_its_name_or_a_spelling_of_its_id() {
    let mut map = TestMap::two_rooms("room1", "front_gates");
    map.overworld.regions[0].rooms[1].name = "Front Gates".to_string();
    let deps = rules_deps(map, vec![]);

    for destination in ["Front Gates", "the front gates", "FRONT_GATES"] {
        let mut swipe = swipe_in("room1");

        rule_step(&mut swipe, &quantifier(&[], Some(destination)), &deps).unwrap();

        assert_eq!(
            swipe.movement.current_room_id, "front_gates",
            "{destination}"
        );
        assert!(swipe.movement.added_rooms.is_empty(), "{destination}");
    }
}

#[test]
fn test_the_step_numbers_the_id_of_an_added_room_that_clashes() {
    let deps = rules_deps(TestMap::two_rooms("room1", "added_cellar"), vec![]);
    let mut swipe = swipe_in("room1");

    rule_step(&mut swipe, &quantifier_adding("Cellar", None), &deps).unwrap();

    assert_eq!(swipe.movement.current_room_id, "added_cellar_2");
}

#[test]
fn test_the_step_does_not_meet_a_character_again() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_with("room1", vec!["carla"], log_of("carla", 1, true));

    rule_step(&mut swipe, &quantifier(&["carla"], Some("room1")), &deps).unwrap();

    assert_eq!(
        swipe.encounters.get_times_met("carla"),
        1,
        "a Character already in the scene does not enter again"
    );
}

#[test]
fn test_the_step_counts_each_return_of_a_character_as_one_more_visit() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("room1");
    let visits = [
        (vec!["carla"], 1),
        (vec!["carla"], 1),
        (vec![], 1),
        (vec!["carla"], 2),
        (vec![], 2),
        (vec![], 2),
        (vec!["carla"], 3),
    ];

    for (named, expected_times_met) in visits {
        rule_step(&mut swipe, &quantifier(&named, None), &deps).unwrap();

        assert_eq!(
            swipe.encounters.get_times_met("carla"),
            expected_times_met,
            "after the Quantifier named {named:?}"
        );
    }
}

#[test]
fn test_the_step_removes_a_character_that_left() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_with("room1", vec!["carla"], log_of("carla", 1, true));

    rule_step(&mut swipe, &quantifier(&[], Some("room1")), &deps).unwrap();

    assert!(!swipe.encounters.is_currently_meeting("carla"));
    assert!(swipe.scene.characters_present.is_empty());
    assert_eq!(swipe.encounters.get_times_met("carla"), 1);
}

#[test]
fn test_the_step_matches_no_trigger_without_one() {
    let deps = rules_deps(
        TestMap::single_room("room_1"),
        vec![TestCharacter::named("gabriella", "Gabriella")],
    );
    let mut swipe = swipe_in("room_1");

    assert!(matched(&mut swipe, &deps, &[]).is_none());
}

#[test]
fn test_the_step_matches_a_first_encounter_trigger() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
        ),
        false,
        false,
        0,
    );

    let matched =
        matched(&mut case.swipe, &case.deps, &["gabriella"]).expect("the first meeting matches");

    assert_eq!(matched.trigger_key, "test_event");
    assert!(!matched.repeat);
}

#[test]
fn test_the_step_matches_no_trigger_when_the_requirement_is_past() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
        ),
        false,
        false,
        1,
    );

    assert!(matched(&mut case.swipe, &case.deps, &["gabriella"]).is_none());
}

#[test]
fn test_the_step_skips_a_one_shot_trigger_that_fired() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
        ),
        true,
        false,
        0,
    );

    assert!(matched(&mut case.swipe, &case.deps, &["gabriella"]).is_none());
}

#[test]
fn test_two_matching_triggers_fire_the_first_in_the_worlds_trigger_list() {
    let characters = vec![
        TestCharacter::named("zora", "Zora"),
        TestCharacter::named("alma", "Alma"),
    ];
    let triggers = vec![
        always_met_trigger("zora_first", "zora", "zora first"),
        always_met_trigger("alma_first", "alma", "alma first"),
        always_met_trigger("alma_second", "alma", "alma second"),
    ];
    let deps = rules_deps_with_triggers(TestMap::single_room("room1"), characters, triggers);

    let fired = matched(&mut swipe_in("room1"), &deps, &[]).expect("a Trigger matches");

    assert_eq!(fired.trigger_key, "zora_first");
    assert_eq!(fired.header_name, "zora first");
}

#[test]
fn test_a_global_trigger_matches_for_a_character_outside_the_scene() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
        ),
        false,
        false,
        0,
    );

    assert!(
        case.swipe.scene.characters_present.is_empty(),
        "the scene is empty"
    );

    let matched = matched(&mut case.swipe, &case.deps, &[])
        .expect("a global Trigger fires for a Character not in the scene");

    assert_eq!(matched.trigger_key, "test_event");
}

#[test]
fn test_a_global_trigger_matches_in_any_room() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
        ),
        false,
        false,
        0,
    );
    case.swipe.movement.current_room_id = "room_2".to_string();

    assert!(matched(&mut case.swipe, &case.deps, &[]).is_some());
}

#[test]
fn test_a_room_scoped_trigger_matches_in_its_room() {
    let mut case = trigger_case(
        make_trigger_with_room(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
            "room_1",
        ),
        false,
        false,
        0,
    );

    assert_eq!(case.swipe.movement.current_room_id, "room_1");

    assert!(matched(&mut case.swipe, &case.deps, &[]).is_some());
}

#[test]
fn test_a_room_scoped_trigger_is_skipped_in_another_room() {
    let mut case = trigger_case(
        make_trigger_with_room(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
            "room_2",
        ),
        false,
        false,
        0,
    );

    assert_eq!(case.swipe.movement.current_room_id, "room_1");

    assert!(
        matched(&mut case.swipe, &case.deps, &[]).is_none(),
        "a room-scoped Trigger does not fire in another room"
    );
}

#[test]
fn test_a_repeatable_trigger_matches_again() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Lt, 3),
            true,
        ),
        false,
        false,
        1,
    );

    assert!(matched(&mut case.swipe, &case.deps, &[]).is_some());
}

#[test]
fn test_world_trigger_list_skips_fired_one_shot_and_fires_next() {
    let triggers = vec![
        make_trigger(
            "first_event",
            "gabriella",
            requirement(ComparisonOperator::Eq, 0),
            false,
        ),
        make_trigger(
            "second_event",
            "gabriella",
            requirement(ComparisonOperator::Gte, 0),
            false,
        ),
    ];
    let deps = rules_deps_with_triggers(
        TestMap::single_room("room_1"),
        vec![TestCharacter::named("gabriella", "Gabriella")],
        triggers,
    );
    let mut swipe = swipe_with_fired(
        "room_1",
        vec![],
        Encounters::default(),
        ["first_event".to_string()].into_iter().collect(),
    );

    let matched = rule_step(&mut swipe, &quantifier(&[], None), &deps)
        .expect("the rule step keeps the state consistent")
        .fired
        .expect("the second Trigger matches");
    assert_eq!(matched.trigger_key, "second_event");

    swipe.fired_triggers.insert("second_event".to_string());
    assert!(
        rule_step(&mut swipe, &quantifier(&[], None), &deps)
            .expect("the rule step keeps the state consistent")
            .fired
            .is_none(),
        "both Triggers are now skipped"
    );
}

#[test]
fn test_an_orphan_fired_trigger_key_is_ignored() {
    let triggers = vec![make_trigger(
        "gabriella_intro",
        "gabriella",
        requirement(ComparisonOperator::Eq, 0),
        false,
    )];
    let deps = rules_deps_with_triggers(
        TestMap::single_room("room_1"),
        vec![TestCharacter::named("gabriella", "Gabriella")],
        triggers,
    );
    let mut swipe = swipe_with_fired(
        "room_1",
        vec![],
        Encounters::default(),
        ["removed_trigger".to_string()].into_iter().collect(),
    );

    let fired = matched(&mut swipe, &deps, &[]).expect("live Trigger still fires");
    assert_eq!(fired.trigger_key, "gabriella_intro");
    assert!(
        swipe.fired_triggers.contains("removed_trigger"),
        "orphan fired marks stay in the set without failing"
    );
}

#[test]
fn test_a_trigger_naming_a_missing_character_does_not_fire_and_logs_a_warning() {
    let triggers = vec![make_trigger(
        "ghost_intro",
        "missing_character",
        requirement(ComparisonOperator::Eq, 0),
        false,
    )];
    let deps = rules_deps_with_triggers(
        TestMap::single_room("room_1"),
        vec![TestCharacter::named("gabriella", "Gabriella")],
        triggers,
    );
    let mut swipe = swipe_in("room_1");

    let mut fired = None;
    let logs = capture_warn_logs(|| {
        fired = matched(&mut swipe, &deps, &[]);
    });

    assert!(
        fired.is_none(),
        "an Eq 0 Trigger for a missing Character must not fire"
    );
    assert!(
        logs.contains("missing_character") && logs.contains("ghost_intro"),
        "expected warning naming missing Character and Trigger key, got: {logs}"
    );
}

#[test]
fn test_a_trigger_naming_a_missing_room_does_not_fire_and_logs_a_warning() {
    let triggers = vec![make_trigger_with_room(
        "bad_room_trigger",
        "gabriella",
        requirement(ComparisonOperator::Eq, 0),
        false,
        "missing_room",
    )];
    let deps = rules_deps_with_triggers(
        TestMap::single_room("room_1"),
        vec![TestCharacter::named("gabriella", "Gabriella")],
        triggers,
    );
    let mut swipe = swipe_in("room_1");

    let mut fired = None;
    let logs = capture_warn_logs(|| {
        fired = matched(&mut swipe, &deps, &[]);
    });

    assert!(
        fired.is_none(),
        "a Trigger naming a missing Room must not fire"
    );
    assert!(
        logs.contains("missing_room") && logs.contains("bad_room_trigger"),
        "expected warning naming missing Room and Trigger key, got: {logs}"
    );
}

#[test]
fn test_a_one_shot_trigger_does_not_fire_again_from_the_state_of_its_event() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Gte, 0),
            false,
        ),
        false,
        false,
        0,
    );

    let fired = matched(&mut case.swipe, &case.deps, &["gabriella"]).expect("the Trigger fires");

    let mut event_state = event_state_of(&case.swipe, &fired);
    assert!(
        matched(&mut event_state, &case.deps, &["gabriella"]).is_none(),
        "a one-shot Trigger fires once"
    );
}

#[test]
fn game_rules_times_met_before_encounters() {
    let character = TestCharacter::named("carla", "Carla");
    let trigger = make_trigger(
        "carla_first",
        "carla",
        requirement(ComparisonOperator::Eq, 0),
        false,
    );
    let deps = rules_deps_with_triggers(
        TestMap::single_room("test_room"),
        vec![character],
        vec![trigger],
    );
    let mut swipe = swipe_in("test_room");

    let outcome = rule_step(&mut swipe, &quantifier(&["carla"], None), &deps).unwrap();

    assert!(
        outcome.fired.is_some(),
        "a first-encounter Trigger fires on the Narration that brings its Character"
    );
    assert_eq!(swipe.encounters.get_times_met("carla"), 1);
}

#[test]
fn game_rules_event_no_movement() {
    let deps = rules_deps(
        TestMap::two_rooms("room1", "room2"),
        vec![TestCharacter::named("carla", "Carla")],
    );
    let mut swipe = swipe_in("room1");

    rule_step_of(
        Kind::Event,
        &mut swipe,
        &quantifier(&["carla"], Some("room2")),
        &deps,
    )
    .unwrap();

    assert_eq!(swipe.movement.current_room_id, "room1");
    assert!(swipe.movement.added_rooms.is_empty());
    assert!(
        swipe.encounters.is_currently_meeting("carla"),
        "an event still updates the Characters present"
    );
}

#[test]
fn game_rules_event_no_trigger() {
    let mut case = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Gte, 0),
            true,
        ),
        false,
        false,
        0,
    );
    case.swipe.event_record = Some(event_record_of("earlier_event", "Earlier Event", false));

    let outcome = rule_step_of(
        Kind::Event,
        &mut case.swipe,
        &quantifier(&["gabriella"], None),
        &case.deps,
    )
    .unwrap();

    assert!(
        outcome.fired.is_none(),
        "a Trigger condition holds, and none fires"
    );
    assert!(outcome.state.event_record.is_none());

    let mut control = trigger_case(
        make_trigger(
            "test_event",
            "gabriella",
            requirement(ComparisonOperator::Gte, 0),
            true,
        ),
        false,
        false,
        0,
    );
    let control_outcome = rule_step_of(
        Kind::Narration,
        &mut control.swipe,
        &quantifier(&["gabriella"], None),
        &control.deps,
    )
    .unwrap();
    assert!(
        control_outcome.fired.is_some(),
        "the same input fires the Trigger for a Narration"
    );
}

#[test]
fn game_rules_narration_replaces_the_event_record() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("room1");
    swipe.event_record = Some(event_record_of("earlier_event", "Earlier Event", false));

    let outcome = rule_step(&mut swipe, &quantifier(&["carla"], None), &deps).unwrap();

    assert!(outcome.fired.is_none());
    assert!(
        swipe.event_record.is_none(),
        "a Narration that fires no Trigger leaves no event record"
    );
}

#[test]
fn game_rules_fired_record_rendered() {
    let mut trigger = make_trigger(
        "test_event",
        "gabriella",
        requirement(ComparisonOperator::Eq, 0),
        false,
    );
    trigger.narration = Some(TriggerNarration {
        name: "Test Event".to_string(),
        narration_prompt: "{{user}} hears the gate open.".to_string(),
    });
    let mut case = trigger_case(trigger, false, false, 0);
    let persona_name = case.deps.persona.sheet.name.clone();

    let outcome = rule_step(
        &mut case.swipe,
        &quantifier(&["gabriella"], None),
        &case.deps,
    )
    .unwrap();

    let fired = outcome.fired.expect("the Trigger fires");
    assert_eq!(
        fired.direction,
        format!("{persona_name} hears the gate open.")
    );
    assert_eq!(fired.header_name, "Test Event");
    assert_eq!(
        outcome.state.event_record,
        Some(fired),
        "the event record is the fired record"
    );
}

#[test]
fn test_state_mutation_order() {
    let character_id = "shopkeeper";
    let deps = rules_deps_with_triggers(
        TestMap::single_room("room1"),
        vec![shopkeeper_character()],
        vec![make_trigger(
            "shopkeeper_greeting",
            "shopkeeper",
            requirement(ComparisonOperator::Eq, 0),
            false,
        )],
    );
    let mut swipe = swipe_in("room1");

    assert_eq!(
        swipe.encounters.get_times_met(character_id),
        0,
        "pre-condition: times_met should be 0"
    );

    let outcome = rule_step(&mut swipe, &quantifier(&[character_id], None), &deps).unwrap();

    assert!(
        outcome.fired.is_some(),
        "trigger should have fired (evaluated before times_met increment)"
    );
    assert_eq!(
        swipe.encounters.get_times_met(character_id),
        1,
        "times_met should be 1 after the Character events are applied"
    );
}

#[cfg(feature = "diagnostics")]
#[test]
fn test_a_state_in_a_room_the_map_lost_fails_the_check() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_in("cellar");

    let outcome = rule_step(&mut swipe, &quantifier(&[], None), &deps);

    assert!(
        matches!(
            &outcome,
            Err(crate::error::EngineError::Internal(error))
                if error.invariant.contains("current_room_id 'cellar' not found")
        ),
        "a room the map no longer has fails the check: {outcome:?}"
    );
}

#[cfg(feature = "diagnostics")]
#[test]
fn test_a_state_with_a_character_the_world_lost_fails_the_check() {
    let deps = deps_with_carla("room1");
    let mut swipe = swipe_with("room1", vec!["stranger"], Encounters::default());

    let outcome = rule_step(&mut swipe, &quantifier(&[], None), &deps);

    assert!(
        matches!(
            &outcome,
            Err(crate::error::EngineError::Internal(error))
                if error.invariant.contains("'stranger' which is not in the characters map")
        ),
        "a Character the World no longer has fails the check: {outcome:?}"
    );
}

proptest! {
    #[test]
    fn prop_the_step_keeps_the_state_consistent(
        destination in prop_oneof![
            Just(None),
            Just(Some("room1")),
            Just(Some("room2")),
            Just(Some("nowhere")),
        ],
        present_before in any::<bool>(),
        times_met in 0u32..3,
        named_now in any::<bool>(),
    ) {
        let carla = TestCharacter::named("carla", "Carla");
        let deps = rules_deps(TestMap::two_rooms("room1", "room2"), vec![carla]);
        let present = if present_before { vec!["carla"] } else { vec![] };
        let mut swipe = swipe_with("room1", present, log_of("carla", times_met, present_before));
        let named: Vec<&str> = if named_now { vec!["carla"] } else { vec![] };

        rule_step(&mut swipe, &quantifier(&named, destination), &deps)
            .expect("the rule step leaves a consistent state");

        let scene: Vec<&str> = swipe.scene.characters_present.iter().map(String::as_str).collect();
        prop_assert_eq!(scene, named.clone(), "the scene is what the Quantifier named");
        let known = matches!(destination, None | Some("room1") | Some("room2"));
        prop_assert_eq!(
            swipe.movement.added_rooms.is_empty(),
            known,
            "only a destination the map does not know adds a room"
        );
        prop_assert_eq!(
            swipe.movement.current_room_id.starts_with("added_"),
            !known,
            "the player stands in the destination, added when unknown"
        );
    }

    #[test]
    fn prop_the_step_preserves_the_mutation_order(
        times_met in 0u32..3,
    ) {
        let character = TestCharacter::named("carla", "Carla");
        let trigger = make_trigger(
            "carla_visit",
            "carla",
            requirement(ComparisonOperator::Eq, times_met),
            false,
        );
        let deps = rules_deps_with_triggers(
            TestMap::single_room("room1"),
            vec![character],
            vec![trigger],
        );
        let mut swipe = swipe_with("room1", vec![], log_of("carla", times_met, false));

        let outcome = rule_step(&mut swipe, &quantifier(&["carla"], None), &deps)
            .expect("the rule step keeps the state consistent");

        prop_assert!(
            outcome.fired.is_some(),
            "a Trigger that meets its requirement before the events fires"
        );
        prop_assert_eq!(
            swipe.encounters.get_times_met("carla"),
            times_met + 1,
            "the events advance times_met after the Triggers read it"
        );
    }

    #[test]
    fn prop_a_trigger_never_breaks_the_state(
        (trigger, fired) in trigger_shapes(),
        present_before in any::<bool>(),
        times_met in 0u32..3,
    ) {
        let repeat = trigger.repeat;
        let expected_key = trigger.key.clone();
        let mut case = trigger_case(trigger, fired, present_before, times_met);

        let matched = matched(&mut case.swipe, &case.deps, &["gabriella"]);

        prop_assert!(
            !fired || repeat || matched.is_none(),
            "a fired one-shot Trigger does not match"
        );
        if let Some(matched) = matched {
            prop_assert_eq!(matched.trigger_key, expected_key);
            prop_assert_eq!(matched.repeat, repeat);
        }
    }

    #[test]
    fn prop_a_one_shot_trigger_fires_at_most_once(
        repeat in any::<bool>(),
        fired_before in any::<bool>(),
    ) {
        let trigger = make_trigger("test_event", "gabriella", requirement(ComparisonOperator::Gte, 0), repeat);
        let case = trigger_case(trigger, fired_before, false, 0);
        let record = event_record_of("test_event", "Test Event", repeat);

        let mut event_state = event_state_of(&case.swipe, &record);

        prop_assert_eq!(
            matched(&mut event_state, &case.deps, &["gabriella"]).is_some(),
            repeat,
            "only a repeating Trigger matches from the state of its event"
        );
    }

    #[test]
    fn prop_a_room_limited_trigger_fires_only_in_its_room(
        destination in prop_oneof![Just("room_1"), Just("room_2")],
        room_id in prop_oneof![Just(None), Just(Some("room_1")), Just(Some("room_2"))],
    ) {
        let trigger = match room_id {
            Some(room_id) => make_trigger_with_room(
                "test_event",
                "gabriella",
                requirement(ComparisonOperator::Gte, 0),
                true,
                room_id,
            ),
            None => make_trigger("test_event", "gabriella", requirement(ComparisonOperator::Gte, 0), true),
        };
        let mut case = trigger_case(trigger, false, false, 0);

        let outcome = rule_step(&mut case.swipe, &quantifier(&["gabriella"], Some(destination)), &case.deps)
            .expect("the rule step keeps the state consistent");
        let arrived = case.swipe.movement.current_room_id.clone();

        prop_assert_eq!(arrived.clone(), destination.to_string());
        prop_assert_eq!(
            outcome.fired.is_some(),
            room_id.is_none_or(|room_id| room_id == arrived),
            "a room-limited Trigger fires only in its room"
        );
    }

    #[test]
    fn prop_characters_that_leave_are_removed(
        present_before in any::<bool>(),
        named_now in any::<bool>(),
    ) {
        let deps = deps_with_carla("room1");
        let present = if present_before { vec!["carla"] } else { vec![] };
        let mut swipe = swipe_with("room1", present, log_of("carla", 1, present_before));
        let named: Vec<&str> = if named_now { vec!["carla"] } else { vec![] };

        rule_step(&mut swipe, &quantifier(&named, None), &deps)
            .expect("the rule step keeps the state consistent");

        let in_scene = swipe.scene.characters_present.iter().any(|id| id == "carla");
        prop_assert_eq!(in_scene, named_now, "the scene is what the Quantifier named");
        prop_assert_eq!(
            swipe.encounters.is_currently_meeting("carla"),
            named_now,
            "a Character that left is not meeting"
        );
    }

    #[test]
    fn prop_one_state_fires_the_same_trigger_on_every_read_of_the_world(
        cast in Just(vec!["anna", "bert", "carla", "dora"]).prop_shuffle(),
        size in 2usize..=4,
    ) {
        let characters: Vec<CharacterCard> = cast[..size]
            .iter()
            .map(|id| TestCharacter::named(id, id))
            .collect();
        let triggers: Vec<Trigger> = cast[..size]
            .iter()
            .map(|id| always_met_trigger(&format!("{id}_first"), id, id))
            .collect();
        let expected_first = triggers.first().map(|t| t.key.clone());
        let fired_by = |characters: Vec<CharacterCard>, triggers: Vec<Trigger>| {
            let deps = rules_deps_with_triggers(TestMap::single_room("room1"), characters, triggers);
            matched(&mut swipe_in("room1"), &deps, &[])
                .map(|record| record.trigger_key)
        };

        for _ in 0..8 {
            prop_assert_eq!(
                fired_by(characters.clone(), triggers.clone()),
                expected_first.clone(),
                "the first matching Trigger in the World's list always fires"
            );
        }
    }

    #[test]
    fn prop_times_met_rises_by_exactly_one_on_each_entry_and_never_otherwise(
        steps in prop::collection::vec(any::<bool>(), 1..10),
    ) {
        let deps = deps_with_carla("room1");
        let mut swipe = swipe_in("room1");
        let mut present = false;

        for named in steps {
            let before = swipe.encounters.get_times_met("carla");
            let ids: Vec<&str> = if named { vec!["carla"] } else { vec![] };
            rule_step(&mut swipe, &quantifier(&ids, None), &deps)
                .expect("the rule step keeps the state consistent");
            let after = swipe.encounters.get_times_met("carla");
            let enters = named && !present;

            prop_assert_eq!(after, before + u32::from(enters), "times_met follows the entries");
            present = named;
        }
    }
}

fn two_region_map() -> MapDef {
    use crate::domain::model::map::{Overworld, Region};
    MapDef {
        overworld: Overworld {
            id: "ow".to_string(),
            name: "World".to_string(),
            regions: vec![
                Region {
                    id: "mall".to_string(),
                    name: "Mall".to_string(),
                    rooms: vec![TestMap::room("fountain"), TestMap::room("bookstore")],
                },
                Region {
                    id: "valley".to_string(),
                    name: "Valley".to_string(),
                    rooms: vec![TestMap::room("valley_road"), TestMap::room("rosa_gate")],
                },
            ],
        },
    }
}

fn keyed_lorebook(chars: &[&str], lore: &[&str]) -> Lorebook {
    use crate::domain::model::lorebook::{CharacterMode, EntryMode, LoreEntry};
    Lorebook {
        character_modes: chars
            .iter()
            .map(|id| CharacterMode {
                character_id: (*id).to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            })
            .collect(),
        entries: lore
            .iter()
            .map(|key| LoreEntry {
                key: (*key).to_string(),
                name: (*key).to_string(),
                text: "Lore text.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            })
            .collect(),
    }
}

fn rule_step_at(
    kind: Kind,
    swipe: &mut SwipeState,
    result: &QuantifierResult,
    deps: &RulesDeps,
    message_id: i64,
) -> Result<RulesOutcome, crate::error::EngineError> {
    rule_step_at_floor(kind, swipe, result, deps, message_id, 0)
}

fn rule_step_at_floor(
    kind: Kind,
    swipe: &mut SwipeState,
    result: &QuantifierResult,
    deps: &RulesDeps,
    message_id: i64,
    kept_history_floor: i64,
) -> Result<RulesOutcome, crate::error::EngineError> {
    let world = GameWorld {
        map: &deps.map,
        characters: &deps.characters,
        triggers: &deps.triggers,
        lorebook: &deps.lorebook,
        persona_name: &deps.persona.sheet.name,
        objectives: &deps.objectives,
    };
    let outcome = apply(
        swipe.clone(),
        result,
        &world,
        kind,
        message_id,
        kept_history_floor,
    )?;
    *swipe = outcome.state.clone();
    Ok(outcome)
}

#[test]
fn test_added_room_inherits_starting_room_region_in_game_rules() {
    let deps = rules_deps(two_region_map(), vec![]);
    let mut swipe = swipe_in("valley_road");

    rule_step(
        &mut swipe,
        &quantifier_adding("Guard Shack", Some("A wooden post.")),
        &deps,
    )
    .unwrap();
    assert_eq!(swipe.current_region_id(&deps.map), Some("valley"));
    assert_eq!(
        swipe.movement.added_rooms["added_guard_shack"]
            .region_id
            .as_deref(),
        Some("valley")
    );

    rule_step(
        &mut swipe,
        &quantifier_adding("Storage Shed", Some("Behind the shack.")),
        &deps,
    )
    .unwrap();
    assert_eq!(
        swipe.movement.added_rooms["added_storage_shed"]
            .region_id
            .as_deref(),
        Some("valley")
    );
}

#[test]
fn test_region_scoped_trigger_fires_in_authored_and_added_rooms_of_its_region() {
    use crate::domain::model::lorebook::LoadedEntryKey;

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![TestCharacter::named("katryn", "Katryn")],
        vec![Trigger {
            key: "valley_arrival".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "Valley Arrival".to_string(),
                narration_prompt: "You enter the valley.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec!["katryn".to_string()],
                lore: vec!["rosa_complex".to_string()],
            },
            objective: None,
            after: None,
        }],
    );
    deps.lorebook = keyed_lorebook(&["katryn"], &["rosa_complex"]);

    let mut authored_swipe = swipe_in("fountain");
    let mall_outcome = rule_step_at(
        Kind::Narration,
        &mut authored_swipe,
        &quantifier(&[], Some("bookstore")),
        &deps,
        2,
    )
    .unwrap();
    assert!(mall_outcome.fired.is_none());
    assert!(authored_swipe.loaded_entries.is_empty());

    let authored_valley_outcome = rule_step_at(
        Kind::Narration,
        &mut authored_swipe,
        &quantifier(&[], Some("valley_road")),
        &deps,
        3,
    )
    .unwrap();
    assert_eq!(authored_swipe.current_region_id(&deps.map), Some("valley"));
    assert_eq!(
        authored_valley_outcome
            .fired
            .as_ref()
            .map(|r| r.trigger_key.as_str()),
        Some("valley_arrival")
    );
    assert_eq!(
        authored_swipe
            .loaded_entries
            .get(&LoadedEntryKey::Character("katryn".to_string())),
        Some(3)
    );

    let mut added_swipe = swipe_in("valley_road");
    let valley_outcome = rule_step_at(
        Kind::Narration,
        &mut added_swipe,
        &quantifier_adding("Trailhead", Some("A dusty trail.")),
        &deps,
        4,
    )
    .unwrap();
    assert_eq!(added_swipe.current_region_id(&deps.map), Some("valley"));
    assert_eq!(
        valley_outcome
            .fired
            .as_ref()
            .map(|r| r.trigger_key.as_str()),
        Some("valley_arrival")
    );
    assert_eq!(
        added_swipe
            .loaded_entries
            .get(&LoadedEntryKey::Character("katryn".to_string())),
        Some(4)
    );
    assert_eq!(
        added_swipe
            .loaded_entries
            .get(&LoadedEntryKey::Lore("rosa_complex".to_string())),
        Some(4)
    );
}

#[test]
fn test_load_only_trigger_loads_entries_and_marks_one_shot_fired_without_event() {
    use crate::domain::model::lorebook::LoadedEntryKey;

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![TestCharacter::named("chadwick", "Chadwick")],
        vec![Trigger {
            key: "load_valley_lore".to_string(),
            character_id: None,
            requirement: None,
            narration: None,
            repeat: false,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec!["chadwick".to_string()],
                lore: vec!["rosa_complex".to_string()],
            },
            objective: None,
            after: None,
        }],
    );
    deps.lorebook = keyed_lorebook(&["chadwick"], &["rosa_complex"]);
    let mut swipe = swipe_in("valley_road");

    let outcome = rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], None),
        &deps,
        5,
    )
    .unwrap();

    assert!(outcome.fired.is_none());
    assert!(swipe.event_record.is_none());
    assert!(swipe.fired_triggers.contains("load_valley_lore"));
    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Character("chadwick".to_string())),
        Some(5)
    );
    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Lore("rosa_complex".to_string())),
        Some(5)
    );
}

#[test]
fn test_multi_trigger_loads_all_matching_and_fires_only_first_event() {
    use crate::domain::model::lorebook::LoadedEntryKey;

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![
            TestCharacter::named("katryn", "Katryn"),
            TestCharacter::named("octal", "Octal"),
            TestCharacter::named("ethan", "Ethan"),
        ],
        vec![
            Trigger {
                key: "load_ethan".to_string(),
                character_id: None,
                requirement: None,
                narration: None,
                repeat: false,
                room_id: None,
                region_id: Some("valley".to_string()),
                loads: TriggerLoads {
                    characters: vec!["ethan".to_string()],
                    lore: vec![],
                },
                objective: None,
                after: None,
            },
            Trigger {
                key: "first_event".to_string(),
                character_id: None,
                requirement: None,
                narration: Some(TriggerNarration {
                    name: "First Event".to_string(),
                    narration_prompt: "First.".to_string(),
                }),
                repeat: false,
                room_id: None,
                region_id: Some("valley".to_string()),
                loads: TriggerLoads {
                    characters: vec!["katryn".to_string()],
                    lore: vec![],
                },
                objective: None,
                after: None,
            },
            Trigger {
                key: "second_event".to_string(),
                character_id: None,
                requirement: None,
                narration: Some(TriggerNarration {
                    name: "Second Event".to_string(),
                    narration_prompt: "Second.".to_string(),
                }),
                repeat: false,
                room_id: None,
                region_id: Some("valley".to_string()),
                loads: TriggerLoads {
                    characters: vec!["octal".to_string()],
                    lore: vec!["rosa_complex".to_string()],
                },
                objective: None,
                after: None,
            },
            Trigger {
                key: "repeat_holder".to_string(),
                character_id: None,
                requirement: None,
                narration: None,
                repeat: true,
                room_id: None,
                region_id: Some("valley".to_string()),
                loads: TriggerLoads {
                    characters: vec![],
                    lore: vec!["valley_lore".to_string()],
                },
                objective: None,
                after: None,
            },
        ],
    );
    deps.lorebook = keyed_lorebook(
        &["katryn", "octal", "ethan"],
        &["rosa_complex", "valley_lore"],
    );
    let mut swipe = swipe_in("valley_road");

    let outcome = rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], None),
        &deps,
        7,
    )
    .unwrap();

    let fired = outcome.fired.expect("first narration trigger fires");
    assert_eq!(fired.trigger_key, "first_event");
    assert!(swipe.fired_triggers.contains("load_ethan"));
    assert!(!swipe.fired_triggers.contains("first_event"));
    assert!(!swipe.fired_triggers.contains("second_event"));
    for key in [
        LoadedEntryKey::Character("ethan".to_string()),
        LoadedEntryKey::Character("katryn".to_string()),
        LoadedEntryKey::Character("octal".to_string()),
        LoadedEntryKey::Lore("rosa_complex".to_string()),
        LoadedEntryKey::Lore("valley_lore".to_string()),
    ] {
        assert_eq!(swipe.loaded_entries.get(&key), Some(7), "{key:?}");
    }

    let mut event_state = event_state_of(&swipe, &fired);
    let event_outcome = rule_step_at(
        Kind::Event,
        &mut event_state,
        &quantifier(&["katryn"], None),
        &deps,
        8,
    )
    .unwrap();
    assert!(event_outcome.fired.is_none());
    assert!(
        event_state
            .held_by_repeating_triggers
            .contains(&LoadedEntryKey::Lore("valley_lore".to_string())),
        "Kind::Event keeps held_by_repeating_triggers from the Narration"
    );

    let next_outcome = rule_step_at(
        Kind::Narration,
        &mut event_state,
        &quantifier(&["katryn"], None),
        &deps,
        10,
    )
    .unwrap();
    assert_eq!(
        next_outcome.fired.as_ref().map(|r| r.trigger_key.as_str()),
        Some("second_event")
    );
    assert_eq!(
        event_state
            .loaded_entries
            .get(&LoadedEntryKey::Character("octal".to_string())),
        Some(7),
        "second_event already loaded octal at message 7 and keeps that anchor"
    );
}

#[test]
fn test_repeating_trigger_updates_hold_and_keeps_existing_anchor() {
    use crate::domain::model::lorebook::LoadedEntryKey;

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![TestCharacter::named("katryn", "Katryn")],
        vec![Trigger {
            key: "valley_repeat".to_string(),
            character_id: None,
            requirement: None,
            narration: None,
            repeat: true,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec!["katryn".to_string()],
                lore: vec!["rosa_complex".to_string()],
            },
            objective: None,
            after: None,
        }],
    );
    deps.lorebook = keyed_lorebook(&["katryn"], &["rosa_complex"]);
    let katryn = LoadedEntryKey::Character("katryn".to_string());
    let complex = LoadedEntryKey::Lore("rosa_complex".to_string());

    let mut swipe = swipe_in("valley_road");
    rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], None),
        &deps,
        5,
    )
    .unwrap();
    assert_eq!(swipe.loaded_entries.get(&katryn), Some(5));
    assert_eq!(swipe.loaded_entries.get(&complex), Some(5));
    assert!(swipe.held_by_repeating_triggers.contains(&katryn));

    rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("rosa_gate")),
        &deps,
        6,
    )
    .unwrap();
    assert_eq!(swipe.loaded_entries.get(&katryn), Some(5));
    assert_eq!(swipe.loaded_entries.get(&complex), Some(5));

    rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("fountain")),
        &deps,
        8,
    )
    .unwrap();
    assert!(swipe.held_by_repeating_triggers.is_empty());
    assert_eq!(swipe.loaded_entries.get(&katryn), Some(5));

    rule_step_at(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("valley_road")),
        &deps,
        12,
    )
    .unwrap();
    assert_eq!(swipe.loaded_entries.get(&katryn), Some(5));
    assert_eq!(swipe.loaded_entries.get(&complex), Some(5));
    assert!(swipe.held_by_repeating_triggers.contains(&katryn));
    assert!(swipe.held_by_repeating_triggers.contains(&complex));
}

#[test]
fn test_repeating_trigger_keeps_earlier_anchor_when_inside_kept_history() {
    use crate::domain::model::lorebook::LoadedEntryKey;

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![TestCharacter::named("katryn", "Katryn")],
        vec![Trigger {
            key: "valley_repeat".to_string(),
            character_id: None,
            requirement: None,
            narration: None,
            repeat: true,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec!["katryn".to_string()],
                lore: vec!["rosa_complex".to_string()],
            },
            objective: None,
            after: None,
        }],
    );
    deps.lorebook = keyed_lorebook(&["katryn"], &["rosa_complex"]);
    let katryn = LoadedEntryKey::Character("katryn".to_string());
    let complex = LoadedEntryKey::Lore("rosa_complex".to_string());

    let mut swipe = swipe_in("fountain");
    swipe.loaded_entries.record_if_absent(katryn.clone(), 3);

    rule_step_at_floor(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("valley_road")),
        &deps,
        5,
        3,
    )
    .unwrap();
    assert_eq!(swipe.loaded_entries.get(&katryn), Some(3));
    assert_eq!(swipe.loaded_entries.get(&complex), Some(5));
    assert!(swipe.held_by_repeating_triggers.contains(&katryn));
    assert!(swipe.held_by_repeating_triggers.contains(&complex));
}

#[test]
fn test_one_shot_trigger_reanchors_only_entries_outside_kept_history() {
    use crate::domain::model::lorebook::LoadedEntryKey;

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![
            TestCharacter::named("katryn", "Katryn"),
            TestCharacter::named("octal", "Octal"),
        ],
        vec![Trigger {
            key: "valley_arrival".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "Valley Arrival".to_string(),
                narration_prompt: "You enter the valley.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec!["katryn".to_string(), "octal".to_string()],
                lore: vec!["rosa_complex".to_string()],
            },
            objective: None,
            after: None,
        }],
    );
    deps.lorebook = keyed_lorebook(&["katryn", "octal"], &["rosa_complex"]);
    let katryn = LoadedEntryKey::Character("katryn".to_string());
    let octal = LoadedEntryKey::Character("octal".to_string());
    let complex = LoadedEntryKey::Lore("rosa_complex".to_string());

    let mut swipe = swipe_in("fountain");
    swipe.loaded_entries.record_if_absent(katryn.clone(), 3);
    swipe.loaded_entries.record_if_absent(octal.clone(), 5);

    let outcome = rule_step_at_floor(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("valley_road")),
        &deps,
        10,
        5,
    )
    .unwrap();
    assert!(outcome.fired.is_some());
    assert_eq!(
        swipe.loaded_entries.get(&katryn),
        Some(10),
        "entry anchored before kept_history_floor (3 < 5) re-anchors at current message"
    );
    assert_eq!(
        swipe.loaded_entries.get(&octal),
        Some(5),
        "entry anchored at kept_history_floor (5 >= 5) keeps its anchor for prefix cache"
    );
    assert_eq!(swipe.loaded_entries.get(&complex), Some(10));
}

#[test]
fn test_repeating_trigger_reanchors_on_hold_entry_after_cut_and_keeps_held_across_cut() {
    use crate::domain::model::lorebook::LoadedEntryKey;

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![
            TestCharacter::named("katryn", "Katryn"),
            TestCharacter::named("octal", "Octal"),
        ],
        vec![Trigger {
            key: "valley_repeat".to_string(),
            character_id: None,
            requirement: None,
            narration: None,
            repeat: true,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec!["katryn".to_string(), "octal".to_string()],
                lore: vec!["rosa_complex".to_string()],
            },
            objective: None,
            after: None,
        }],
    );
    deps.lorebook = keyed_lorebook(&["katryn", "octal"], &["rosa_complex"]);
    let katryn = LoadedEntryKey::Character("katryn".to_string());
    let octal = LoadedEntryKey::Character("octal".to_string());
    let complex = LoadedEntryKey::Lore("rosa_complex".to_string());

    let mut swipe = swipe_in("fountain");
    swipe.loaded_entries.record_if_absent(katryn.clone(), 2);
    swipe.loaded_entries.record_if_absent(complex.clone(), 3);
    swipe.loaded_entries.record_if_absent(octal.clone(), 6);
    swipe.held_by_repeating_triggers.insert(complex.clone());

    rule_step_at_floor(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("valley_road")),
        &deps,
        10,
        5,
    )
    .unwrap();
    assert_eq!(
        swipe.loaded_entries.get(&katryn),
        Some(10),
        "entering hold after cut (2 < 5) re-anchors at current message"
    );
    assert_eq!(
        swipe.loaded_entries.get(&complex),
        Some(3),
        "entry already held across cut keeps its anchor in the post-cut block"
    );
    assert_eq!(
        swipe.loaded_entries.get(&octal),
        Some(6),
        "entry still inside kept history (6 >= 5) keeps its anchor"
    );

    rule_step_at_floor(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("fountain")),
        &deps,
        11,
        5,
    )
    .unwrap();
    assert!(swipe.held_by_repeating_triggers.is_empty());

    rule_step_at_floor(
        Kind::Narration,
        &mut swipe,
        &quantifier(&[], Some("valley_road")),
        &deps,
        12,
        5,
    )
    .unwrap();
    assert_eq!(
        swipe.loaded_entries.get(&complex),
        Some(12),
        "re-entering hold after cut (3 < 5) re-anchors at current message"
    );
}

#[test]
fn test_trigger_warns_and_skips_missing_references_and_skips_always_on_loads() {
    use crate::domain::model::lorebook::{CharacterMode, EntryMode, LoadedEntryKey, LoreEntry};

    let mut deps = rules_deps_with_triggers(
        two_region_map(),
        vec![TestCharacter::named("laurie", "Laurie")],
        vec![
            Trigger {
                key: "missing_region_trigger".to_string(),
                character_id: None,
                requirement: None,
                narration: None,
                repeat: false,
                room_id: None,
                region_id: Some("nowhere".to_string()),
                loads: TriggerLoads::default(),
                objective: None,
                after: None,
            },
            Trigger {
                key: "unpaired_trigger".to_string(),
                character_id: Some("laurie".to_string()),
                requirement: None,
                narration: None,
                repeat: false,
                room_id: None,
                region_id: None,
                loads: TriggerLoads::default(),
                objective: None,
                after: None,
            },
            Trigger {
                key: "already_fired_stale".to_string(),
                character_id: None,
                requirement: None,
                narration: None,
                repeat: false,
                room_id: None,
                region_id: Some("nowhere_fired".to_string()),
                loads: TriggerLoads::default(),
                objective: None,
                after: None,
            },
            Trigger {
                key: "both_places".to_string(),
                character_id: None,
                requirement: None,
                narration: None,
                repeat: false,
                room_id: Some("valley_road".to_string()),
                region_id: Some("valley".to_string()),
                loads: TriggerLoads::default(),
                objective: None,
                after: None,
            },
            Trigger {
                key: "loads_mixed".to_string(),
                character_id: None,
                requirement: None,
                narration: None,
                repeat: false,
                room_id: None,
                region_id: Some("valley".to_string()),
                loads: TriggerLoads {
                    characters: vec!["laurie".to_string(), "ghost".to_string()],
                    lore: vec![
                        "plot".to_string(),
                        "missing_lore".to_string(),
                        "rosa".to_string(),
                    ],
                },
                objective: None,
                after: None,
            },
        ],
    );
    deps.lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "laurie".to_string(),
            mode: EntryMode::AlwaysOn,
            keys: vec![],
        }],
        entries: vec![
            LoreEntry {
                key: "plot".to_string(),
                name: "Plot".to_string(),
                text: "Always on.".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            LoreEntry {
                key: "rosa".to_string(),
                name: "ROSA".to_string(),
                text: "Keyed.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["ROSA".to_string()],
            },
        ],
    };
    let mut swipe = swipe_in("valley_road");
    swipe
        .fired_triggers
        .insert("already_fired_stale".to_string());

    let logs = capture_warn_logs(|| {
        rule_step_at(
            Kind::Narration,
            &mut swipe,
            &quantifier(&[], None),
            &deps,
            3,
        )
        .unwrap();
    });

    assert!(logs.contains("missing_region_trigger") && logs.contains("nowhere"));
    assert!(logs.contains("unpaired_trigger"));
    assert!(logs.contains("both_places"));
    assert!(!logs.contains("already_fired_stale"));
    assert!(logs.contains("ghost") && logs.contains("missing_lore"));
    assert!(swipe.fired_triggers.contains("loads_mixed"));
    assert!(!swipe.fired_triggers.contains("missing_region_trigger"));
    assert!(!swipe.fired_triggers.contains("unpaired_trigger"));
    assert!(!swipe.fired_triggers.contains("both_places"));
    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Lore("rosa".to_string())),
        Some(3)
    );
    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Character("laurie".to_string())),
        None
    );
    assert_eq!(
        swipe
            .loaded_entries
            .get(&LoadedEntryKey::Lore("plot".to_string())),
        None
    );
}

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
