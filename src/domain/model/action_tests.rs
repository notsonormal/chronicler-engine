use crate::domain::model::action::Action;

#[test]
fn test_parse_options_without_argument_has_no_direction() {
    assert_eq!(Action::parse("/options"), Action::Options(None));
    assert_eq!(Action::parse("  /options \t\n"), Action::Options(None));
    assert!(Action::parse("/options").is_engine_command());
}

#[test]
fn test_parse_options_with_argument_keeps_trimmed_direction() {
    assert_eq!(
        Action::parse("/options combat"),
        Action::Options(Some("combat".to_string()))
    );
    assert_eq!(
        Action::parse("  /OPTIONS   cautious, look for traps  "),
        Action::Options(Some("cautious, look for traps".to_string()))
    );
    assert!(Action::parse("/options combat").is_engine_command());
}

#[test]
fn test_parse_unknown_slash_command_stays_free_action() {
    assert_eq!(
        Action::parse("/options_extra combat"),
        Action::FreeAction("/options_extra combat".to_string())
    );
    assert!(!Action::parse("/options_extra combat").is_engine_command());
}
