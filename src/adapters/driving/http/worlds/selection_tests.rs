use super::selection::{WorldGroupKind, WorldsSelection};

#[test]
fn round_trips_keys_with_colons_percent_and_unicode() {
    let cases = [
        WorldsSelection::World("ns:redmist".to_string()),
        WorldsSelection::WorldGroup {
            world_key: "ns:redmist".to_string(),
            group: WorldGroupKind::Characters,
        },
        WorldsSelection::Character {
            world_key: "ns:redmist".to_string(),
            character_id: "char:100%".to_string(),
        },
        WorldsSelection::WorldPersona {
            world_key: "a:b".to_string(),
            persona_key: "é/p:1".to_string(),
        },
        WorldsSelection::Trigger {
            world_key: "a:b".to_string(),
            trigger_key: "t:1".to_string(),
        },
        WorldsSelection::FreePersonas,
        WorldsSelection::FreePersona("free:hero".to_string()),
    ];

    for selection in cases {
        let encoded = selection.encode();
        assert_eq!(
            WorldsSelection::parse_query(Some(&encoded)),
            Ok(Some(selection)),
        );
    }
}

#[test]
fn rejects_malformed_percent_escapes_and_non_utf8() {
    for bad in [
        "world:%",
        "world:%2",
        "world:%ZZ",
        "world:%FF",
        "world:%00:",
    ] {
        assert!(
            WorldsSelection::parse_query(Some(bad)).is_err(),
            "expected error for {bad:?}"
        );
    }
}
