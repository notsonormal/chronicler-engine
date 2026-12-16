use proptest::prelude::*;

use crate::domain::model::trigger::{
    ComparisonOperator, Encounters, Trigger, TriggerNarration, TriggerRequirement,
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
    assert_eq!(trigger.character_id, "guard");
    assert_eq!(
        trigger.requirement,
        TriggerRequirement {
            operator: ComparisonOperator::Gte,
            threshold: 2
        }
    );
    assert_eq!(
        trigger.narration.narration_prompt,
        "The guard recognizes you."
    );
    assert!(!trigger.repeat);
    assert_eq!(trigger.room_id, None);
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
    assert_eq!(trigger.character_id, "gabriella");
    assert_eq!(
        trigger.requirement,
        TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0
        }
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
