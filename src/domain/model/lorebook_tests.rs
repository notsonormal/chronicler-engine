use std::collections::BTreeSet;

use super::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook, UnpromptedEntry,
    UnpromptedEntryKind,
};

#[test]
fn boundary_scan_matches_keys_ending_in_punctuation_and_apostrophes() {
    assert!(Lorebook::text_matches_key("R.O.S.A. complex", "R.O.S.A."));
    assert!(Lorebook::text_matches_key("At R.O.S.A.'s gate", "R.O.S.A."));
    assert!(Lorebook::text_matches_key("Look at R.O.S.A.", "R.O.S.A."));
    assert!(!Lorebook::text_matches_key("R.O.S.A.complex", "R.O.S.A."));
    assert!(!Lorebook::text_matches_key("xR.O.S.A.", "R.O.S.A."));
    assert!(!Lorebook::text_matches_key("R.O.S.A.2", "R.O.S.A."));

    assert!(Lorebook::text_matches_key("Laurie's notebook", "Laurie"));
    assert!(Lorebook::text_matches_key(
        "Laurie\u{2019}s notebook",
        "Laurie"
    ));
    assert!(Lorebook::text_matches_key("(LAURIE!)", "Laurie"));
}

#[test]
fn boundary_scan_rejects_substrings_and_collapses_multiword_spaces() {
    assert!(!Lorebook::text_matches_key("Laurieanne arrived", "Laurie"));
    assert!(!Lorebook::text_matches_key("McLaurie", "Laurie"));
    assert!(!Lorebook::text_matches_key("arcade and search", "arc"));
    assert!(!Lorebook::text_matches_key("arc2 and 2arc", "arc"));
    assert!(Lorebook::text_matches_key("arcade and arc", "arc"));

    assert!(Lorebook::text_matches_key(
        "The   R.O.S.A.\n\t complex waits.",
        "r.o.s.a.   complex"
    ));
    assert!(Lorebook::text_matches_key("At the café!", "Café"));
    assert!(!Lorebook::text_matches_key("Drink caféine", "Café"));
    assert!(!Lorebook::text_matches_key("Anything here", "   "));
    assert!(!Lorebook::text_matches_key("Anything here", ""));
}

#[test]
fn character_mode_defaults_always_on_and_keyed_character_defaults_name_keys() {
    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
            CharacterMode {
                character_id: "octal".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Octal".to_string(), "the boss".to_string()],
            },
            CharacterMode {
                character_id: "laurie".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
        ],
        entries: vec![],
    };

    assert_eq!(lorebook.character_mode("cassie"), EntryMode::AlwaysOn);
    assert!(!lorebook.is_character_keyed("cassie"));
    assert_eq!(lorebook.character_mode("laurie"), EntryMode::AlwaysOn);
    assert!(lorebook.is_character_keyed("katryn"));

    assert_eq!(
        lorebook.character_keys("katryn", "Katryn Vance"),
        vec!["Katryn".to_string(), "Katryn Vance".to_string()]
    );
    assert_eq!(
        lorebook.character_keys("katryn", "Katryn"),
        vec!["Katryn".to_string()]
    );
    assert_eq!(
        lorebook.character_keys("octal", "Octal"),
        vec!["Octal".to_string(), "the boss".to_string()]
    );
    assert!(lorebook.matches_character("katryn", "Katryn Vance", "Ask Katryn about it."));
    assert!(!lorebook.matches_character("katryn", "Katryn Vance", "Ask Katrynna about it."));
}

#[test]
fn partition_entries_splits_always_on_and_keyed_in_order() {
    let lorebook = Lorebook {
        character_modes: vec![],
        entries: vec![
            LoreEntry {
                key: "plot".to_string(),
                name: "Plot".to_string(),
                text: "Outline".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            LoreEntry {
                key: "rosa_complex".to_string(),
                name: "R.O.S.A. Complex".to_string(),
                text: "Hidden base".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["R.O.S.A. complex".to_string()],
            },
            LoreEntry {
                key: "rosa_org".to_string(),
                name: "R.O.S.A.".to_string(),
                text: "Organization".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
        ],
    };

    let (always_on, keyed) = lorebook.partition_entries();
    assert_eq!(
        always_on.iter().map(|e| e.key.as_str()).collect::<Vec<_>>(),
        vec!["plot", "rosa_org"]
    );
    assert_eq!(
        keyed.iter().map(|e| e.key.as_str()).collect::<Vec<_>>(),
        vec!["rosa_complex"]
    );
    assert!(keyed[0].matches_text("Approach the R.O.S.A. complex."));
}

#[test]
fn loaded_entries_preserve_deterministic_order_anchors_and_json_roundtrip() {
    let mut loaded = LoadedEntries::new();
    loaded.record_if_absent(LoadedEntryKey::Lore("z_lore".to_string()), 4);
    loaded.record_if_absent(LoadedEntryKey::Character("z_char".to_string()), 4);
    loaded.record_if_absent(LoadedEntryKey::Lore("a_lore".to_string()), 4);
    loaded.record_if_absent(LoadedEntryKey::Character("a_char".to_string()), 4);
    loaded.record_if_absent(LoadedEntryKey::Character("a_char".to_string()), 9);
    assert_eq!(
        loaded.get(&LoadedEntryKey::Character("a_char".to_string())),
        Some(4),
        "record_if_absent keeps the earlier anchor"
    );

    loaded.set_anchor(LoadedEntryKey::Lore("a_lore".to_string()), 7);
    assert_eq!(
        loaded.entries_at(4),
        vec![
            &LoadedEntryKey::Character("a_char".to_string()),
            &LoadedEntryKey::Character("z_char".to_string()),
            &LoadedEntryKey::Lore("z_lore".to_string()),
        ]
    );

    let json = serde_json::to_string(&loaded).unwrap();
    let decoded: LoadedEntries = serde_json::from_str(&json).unwrap();
    assert_eq!(decoded, loaded);
}

#[test]
fn record_matches_at_captures_only_keyed_entries_and_keeps_earlier_anchor() {
    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "laurie".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
            CharacterMode {
                character_id: "octal".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["the boss".to_string()],
            },
        ],
        entries: vec![
            LoreEntry {
                key: "plot".to_string(),
                name: "Plot".to_string(),
                text: "Outline".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec!["Laurie".to_string()],
            },
            LoreEntry {
                key: "rosa_complex".to_string(),
                name: "R.O.S.A. Complex".to_string(),
                text: "Base".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["R.O.S.A. complex".to_string()],
            },
        ],
    };
    let characters = [
        ("laurie", "Laurie Hayes"),
        ("katryn", "Katryn Vance"),
        ("octal", "Octal"),
    ];

    let mut loaded = LoadedEntries::new();
    lorebook.record_matches_at(
        characters,
        "Laurie visits R.O.S.A. complex to ask Katryn.",
        2,
        &mut loaded,
    );
    lorebook.record_matches_at(characters, "Katryn meets the boss inside.", 5, &mut loaded);

    assert_eq!(
        loaded.get(&LoadedEntryKey::Character("laurie".to_string())),
        None
    );
    assert_eq!(loaded.get(&LoadedEntryKey::Lore("plot".to_string())), None);
    assert_eq!(
        loaded.get(&LoadedEntryKey::Character("katryn".to_string())),
        Some(2),
        "repeated match keeps the earlier anchor"
    );
    assert_eq!(
        loaded.get(&LoadedEntryKey::Lore("rosa_complex".to_string())),
        Some(2)
    );
    assert_eq!(
        loaded.get(&LoadedEntryKey::Character("octal".to_string())),
        Some(5)
    );
}

#[test]
fn unprompted_entries_finds_only_keyed_entries_not_in_prompted() {
    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "laurie".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec![],
            },
            CharacterMode {
                character_id: "octal".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["the boss".to_string()],
            },
        ],
        entries: vec![
            LoreEntry {
                key: "plot".to_string(),
                name: "Plot Outline".to_string(),
                text: "Outline".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec!["outline".to_string()],
            },
            LoreEntry {
                key: "rosa_complex".to_string(),
                name: "R.O.S.A. Complex".to_string(),
                text: "Base".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["R.O.S.A. complex".to_string()],
            },
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Beneath the chapel.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["arc".to_string()],
            },
        ],
    };
    let characters = [
        ("laurie", "Laurie Hayes"),
        ("katryn", "Katryn Vance"),
        ("octal", "Octal"),
    ];
    let mut prompted = BTreeSet::new();
    prompted.insert(LoadedEntryKey::Character("katryn".to_string()));

    let found = lorebook.unprompted_entries(
        characters.iter().copied(),
        "Laurie reads the outline near the arcade, Katryn mentions the boss inside R.O.S.A. complex, and the boss leaves.",
        &prompted,
    );

    assert_eq!(
        found,
        vec![
            UnpromptedEntry {
                kind: UnpromptedEntryKind::Character,
                key: "octal".to_string(),
                name: "Octal".to_string(),
            },
            UnpromptedEntry {
                kind: UnpromptedEntryKind::Lore,
                key: "rosa_complex".to_string(),
                name: "R.O.S.A. Complex".to_string(),
            },
        ],
        "must exclude always-on entries, prompted entries, and substring matches (arc in arcade)"
    );
    assert!(
        lorebook
            .unprompted_entries(characters.iter().copied(), "   ", &prompted)
            .is_empty()
    );
}
