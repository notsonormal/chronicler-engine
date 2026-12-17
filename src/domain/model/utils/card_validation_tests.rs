use crate::domain::model::character::Relationship;
use crate::domain::model::utils::card_validation::{
    clean_inventory, ensure_unique_card_name, is_valid_card_key, parse_relationships_json,
    validate_and_clean_relationships, validate_card_key, validate_card_name,
};

#[test]
fn test_key_validation_accepts_lowercase_underscore_and_refuses_bad_keys() {
    assert!(is_valid_card_key("a"));
    assert!(is_valid_card_key("elara_vance_2"));
    assert!(is_valid_card_key(&"a".repeat(64)));

    assert!(validate_card_key("", "Character").is_err());
    assert!(validate_card_key("9lives", "Character").is_err());
    assert!(validate_card_key("_private", "Character").is_err());
    assert!(validate_card_key("Gabriella", "Character").is_err());
    assert!(validate_card_key("bad-key", "Character").is_err());
    assert!(validate_card_key("with space", "Character").is_err());
    assert!(validate_card_key(&"a".repeat(65), "Character").is_err());
}

#[test]
fn test_validate_card_name_and_uniqueness_trim_and_fold_case() {
    assert_eq!(validate_card_name("  Gabriella  ").unwrap(), "Gabriella");
    assert!(validate_card_name("   \n\t ").is_err());

    let existing = [("gabriella", "Gabriella"), ("marcus", "Marcus")];
    assert!(
        ensure_unique_card_name(existing, "  gabriella ", None, "Character", "in this World")
            .is_err()
    );
    assert!(
        ensure_unique_card_name(
            existing,
            "  GABRIELLA ",
            Some("gabriella"),
            "Character",
            "in this World"
        )
        .is_ok()
    );
    assert!(
        ensure_unique_card_name(existing, "Julian", None, "Character", "in this World").is_ok()
    );
}

#[test]
fn test_clean_inventory_trims_and_drops_blank_lines() {
    assert_eq!(
        clean_inventory("\n  brass key \n\n  \t \nrusted dagger\n"),
        vec!["brass key".to_string(), "rusted dagger".to_string()]
    );
    assert!(clean_inventory("  \n \n").is_empty());
}

#[test]
fn test_relationships_parse_and_validate_rules() {
    assert!(parse_relationships_json("").unwrap().is_empty());
    assert!(parse_relationships_json("{not array}").is_err());
    assert!(parse_relationships_json("[{\"with\":123,\"static\":\"x\"}]").is_err());

    let kept = validate_and_clean_relationships(
        "gabriella",
        vec![
            Relationship {
                with: String::new(),
                static_text: "   ".to_string(),
            },
            Relationship {
                with: " missing_char ".to_string(),
                static_text: "  Old acquaintance  ".to_string(),
            },
        ],
    )
    .unwrap();
    assert_eq!(
        kept,
        vec![Relationship {
            with: "missing_char".to_string(),
            static_text: "Old acquaintance".to_string(),
        }]
    );

    assert!(
        validate_and_clean_relationships(
            "gabriella",
            vec![Relationship {
                with: "gabriella".to_string(),
                static_text: "Self".to_string(),
            }]
        )
        .is_err()
    );

    assert!(
        validate_and_clean_relationships(
            "gabriella",
            vec![
                Relationship {
                    with: "marcus".to_string(),
                    static_text: "First".to_string(),
                },
                Relationship {
                    with: "marcus".to_string(),
                    static_text: "Second".to_string(),
                }
            ]
        )
        .is_err()
    );

    assert!(
        validate_and_clean_relationships(
            "gabriella",
            vec![Relationship {
                with: "marcus".to_string(),
                static_text: "   \t ".to_string(),
            }]
        )
        .is_err()
    );

    assert!(
        validate_and_clean_relationships(
            "gabriella",
            vec![Relationship {
                with: "  ".to_string(),
                static_text: "Unnamed target".to_string(),
            }]
        )
        .is_err()
    );
}
