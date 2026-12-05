use crate::domain::model::action::Action;

#[test]
fn test_parse_options_with_argument_falls_back_to_free_action() {
    assert_eq!(
        Action::parse("/options combat"),
        Action::FreeAction("/options combat".to_string())
    );
}
