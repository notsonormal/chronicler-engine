use crate::domain::model::action::Action;

#[test]
fn test_is_steering_true_for_guide_and_impersonate() {
    assert!(Action::Guide(String::new()).is_steering());
    assert!(Action::Impersonate(None).is_steering());
    assert!(Action::Impersonate(Some("be brave".to_string())).is_steering());
}

#[test]
fn test_is_steering_false_for_free_action() {
    assert!(!Action::FreeAction(String::new()).is_steering());
    assert!(!Action::FreeAction("/shrug".to_string()).is_steering());
    assert!(!Action::FreeAction("look around".to_string()).is_steering());
    assert!(!Action::Options.is_steering());
}

#[test]
fn test_parse_options_with_argument_falls_back_to_free_action() {
    assert_eq!(
        Action::parse("/options combat"),
        Action::FreeAction("/options combat".to_string())
    );
}
