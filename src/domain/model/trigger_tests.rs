use proptest::prelude::*;

use crate::domain::model::trigger::{
    ComparisonOperator, Encounters, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
};

#[test]
fn test_comparison_operator_serde() {
    let json = r#""Eq""#;
    let op: ComparisonOperator = serde_json::from_str(json).unwrap();
    assert_eq!(op, ComparisonOperator::Eq);

    let json = r#""Lt""#;
    let op: ComparisonOperator = serde_json::from_str(json).unwrap();
    assert_eq!(op, ComparisonOperator::Lt);

    let json = r#""Gte""#;
    let op: ComparisonOperator = serde_json::from_str(json).unwrap();
    assert_eq!(op, ComparisonOperator::Gte);
}

#[test]
fn test_trigger_requirement_serde() {
    let json = r#"{"operator": "Eq", "threshold": 3}"#;
    let cond: TriggerRequirement = serde_json::from_str(json).unwrap();
    assert_eq!(
        cond,
        TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 3
        }
    );
}

#[test]
fn test_trigger_narration_serde() {
    let json = r#"{"name": "Old Friend", "narration_prompt": "You meet an old friend."}"#;
    let narration: TriggerNarration = serde_json::from_str(json).unwrap();
    assert_eq!(narration.name, "Old Friend");
    assert_eq!(narration.narration_prompt, "You meet an old friend.");
}

#[test]
fn test_trigger_serde_without_room_id() {
    let json = r#"{
        "key": "guard_recognition",
        "character_id": "guard",
        "requirement": {"operator": "Gte", "threshold": 2},
        "narration": {"name": "Guard Recognition", "narration_prompt": "The guard recognizes you."},
        "repeat": false
    }"#;
    let trigger: Trigger = serde_json::from_str(json).unwrap();
    assert_eq!(trigger.key, "guard_recognition");
    assert_eq!(trigger.character_id.as_deref(), Some("guard"));
    assert_eq!(
        trigger.requirement,
        Some(TriggerRequirement {
            operator: ComparisonOperator::Gte,
            threshold: 2
        })
    );
    assert_eq!(
        trigger
            .narration
            .as_ref()
            .map(|n| n.narration_prompt.as_str()),
        Some("The guard recognizes you.")
    );
    assert!(!trigger.repeat);
    assert_eq!(trigger.room_id, None);
    assert_eq!(trigger.region_id, None);
}

#[test]
fn test_trigger_serde_with_room_id() {
    let json = r#"{
        "key": "gabriella_introduction",
        "character_id": "gabriella",
        "requirement": {"operator": "Eq", "threshold": 0},
        "narration": {"name": "Introduction", "narration_prompt": "They appear."},
        "repeat": false,
        "room_id": "entrance_hall"
    }"#;
    let trigger: Trigger = serde_json::from_str(json).unwrap();
    assert_eq!(trigger.key, "gabriella_introduction");
    assert_eq!(trigger.character_id.as_deref(), Some("gabriella"));
    assert_eq!(
        trigger.requirement,
        Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0
        })
    );
    assert_eq!(trigger.room_id, Some("entrance_hall".to_string()));
}

#[test]
fn test_check_condition_missing_character_defaults_to_zero() {
    let encounters = Encounters::default();
    let condition = TriggerRequirement {
        operator: ComparisonOperator::Eq,
        threshold: 0,
    };
    assert!(encounters.check_condition("unknown_character", &condition));
}

proptest! {
    #[test]
    fn prop_a_condition_compares_times_met_with_its_threshold(
        operator in prop_oneof![
            Just(ComparisonOperator::Eq),
            Just(ComparisonOperator::Lt),
            Just(ComparisonOperator::Gte),
        ],
        (threshold, times_met) in (0u32..5).prop_flat_map(|threshold| (Just(threshold), 0..=threshold + 1)),
    ) {
        let mut encounters = Encounters::default();
        for _ in 0..times_met {
            encounters.increment_times_met("gabriella");
        }

        let met = encounters.check_condition("gabriella", &TriggerRequirement { operator, threshold });

        let expected = match operator {
            ComparisonOperator::Eq => times_met == threshold,
            ComparisonOperator::Lt => times_met < threshold,
            ComparisonOperator::Gte => times_met >= threshold,
        };
        prop_assert_eq!(met, expected, "times_met {} against {}", times_met, threshold);
    }
}

#[test]
fn test_load_only_trigger_with_region_and_loads_roundtrips() {
    let json = r#"{
        "key": "enter_valley",
        "repeat": true,
        "region_id": "valley_road",
        "loads": {
            "characters": ["katryn"],
            "lore": ["rosa_complex", "chadwick"]
        }
    }"#;
    let trigger: Trigger = serde_json::from_str(json).unwrap();
    assert_eq!(trigger.key, "enter_valley");
    assert_eq!(trigger.character_id, None);
    assert_eq!(trigger.requirement, None);
    assert_eq!(trigger.narration, None);
    assert_eq!(trigger.room_id, None);
    assert_eq!(trigger.region_id.as_deref(), Some("valley_road"));
    assert_eq!(trigger.loads.characters, vec!["katryn"]);
    assert_eq!(trigger.loads.lore, vec!["rosa_complex", "chadwick"]);

    let roundtrip: Trigger =
        serde_json::from_str(&serde_json::to_string(&trigger).unwrap()).unwrap();
    assert_eq!(roundtrip, trigger);
}

#[test]
fn test_after_needs_an_objective() {
    let mut trigger = Trigger {
        key: "late".to_string(),
        character_id: None,
        requirement: None,
        narration: None,
        repeat: false,
        room_id: None,
        region_id: None,
        loads: Default::default(),
        objective: None,
        after: Some(2),
        nudge: None,
        every: None,
    };

    assert_eq!(
        trigger.validate_fields(),
        Err("Trigger 'after' needs an Objective.".to_string())
    );

    trigger.objective = Some("arrive".to_string());
    assert_eq!(trigger.validate_fields(), Ok(()));
}

#[test]
fn test_nudge_validation_and_roundtrip() {
    let base_nudge = Trigger {
        key: "laurie_tired".to_string(),
        character_id: None,
        requirement: None,
        narration: None,
        repeat: false,
        room_id: Some("living_room".to_string()),
        region_id: None,
        loads: TriggerLoads {
            characters: vec![],
            lore: vec!["sleepy_house".to_string()],
        },
        objective: Some("first_night".to_string()),
        after: Some(2),
        nudge: Some("Laurie yawns and asks about bed.".to_string()),
        every: Some(3),
    };
    assert_eq!(base_nudge.validate_fields(), Ok(()));
    let roundtrip: Trigger =
        serde_json::from_str(&serde_json::to_string(&base_nudge).unwrap()).unwrap();
    assert_eq!(roundtrip, base_nudge);

    let mut both = base_nudge.clone();
    both.narration = Some(TriggerNarration {
        name: "Conflict".to_string(),
        narration_prompt: "Event text.".to_string(),
    });
    assert_eq!(
        both.validate_fields(),
        Err("Trigger cannot have both a narration and a nudge.".to_string())
    );

    let mut blank = base_nudge.clone();
    blank.nudge = Some("   ".to_string());
    assert_eq!(
        blank.validate_fields(),
        Err("Trigger nudge cannot be empty.".to_string())
    );

    let mut zero_every = base_nudge.clone();
    zero_every.every = Some(0);
    assert_eq!(
        zero_every.validate_fields(),
        Err("Trigger 'every' must be at least 1.".to_string())
    );

    let mut every_without_nudge = base_nudge.clone();
    every_without_nudge.nudge = None;
    assert_eq!(
        every_without_nudge.validate_fields(),
        Err("Trigger 'every' needs a nudge.".to_string())
    );
}
