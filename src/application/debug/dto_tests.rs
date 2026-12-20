use std::collections::{BTreeSet, HashMap};

use serde_json::{json, Value};

use super::dto::{DebugObjectiveState, DebugObjectiveView, DebugStateView, DebugStatus};
use crate::domain::model::lorebook::LoadedEntries;

// The debug state is the inspection surface of the engine, and no spec scenario
// states its field names. Serialization is the shape that a reader of the
// endpoint depends on, and no mutant can see a key.
#[test]
fn the_debug_state_answers_every_field() {
    let view = DebugStateView {
        current_room_id: "room_1".to_string(),
        characters_present: vec![],
        generation_status: DebugStatus::Idle,
        step: None,
        encounters: HashMap::new(),
        fired_triggers: BTreeSet::new(),
        loaded_entries: LoadedEntries::new(),
        held_by_repeating_triggers: BTreeSet::new(),
        objectives: vec![
            DebugObjectiveView {
                key: "a".to_string(),
                progress: DebugObjectiveState::Done,
                quote: Some("Cassie walked out the gate.".to_string()),
            },
            DebugObjectiveView {
                key: "b".to_string(),
                progress: DebugObjectiveState::Current { narrations: 2 },
                quote: None,
            },
            DebugObjectiveView {
                key: "c".to_string(),
                progress: DebugObjectiveState::Skipped,
                quote: None,
            },
            DebugObjectiveView {
                key: "d".to_string(),
                progress: DebugObjectiveState::Waiting,
                quote: None,
            },
        ],
        narration_history_tail: vec![],
        narration_history_length: 0,
        added_rooms: vec![],
        added_room_count: 0,
        last_error: None,
        backend_name: None,
        model_name: None,
        current_options: vec![],
    };

    let json: Value = serde_json::to_value(view).expect("the debug state serializes");
    let object = json.as_object().expect("the debug state is a JSON object");
    let mut fields: Vec<&str> = object.keys().map(String::as_str).collect();
    fields.sort_unstable();

    assert_eq!(
        fields,
        [
            "added_room_count",
            "added_rooms",
            "backend_name",
            "characters_present",
            "current_options",
            "current_room_id",
            "encounters",
            "fired_triggers",
            "generation_status",
            "held_by_repeating_triggers",
            "last_error",
            "loaded_entries",
            "model_name",
            "narration_history_length",
            "narration_history_tail",
            "objectives",
            "step",
        ],
        "the debug state answers each field that a reader of the endpoint uses"
    );
    assert_eq!(
        object["objectives"],
        json!([
            { "key": "a", "state": "done", "quote": "Cassie walked out the gate." },
            { "key": "b", "state": "current", "narrations": 2 },
            { "key": "c", "state": "skipped" },
            { "key": "d", "state": "waiting" },
        ])
    );
}
