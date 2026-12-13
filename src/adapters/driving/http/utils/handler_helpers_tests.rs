use super::handler_helpers::opt_string;

#[test]
fn test_opt_string_answers_none_only_for_an_empty_field() {
    assert_eq!(opt_string(""), None);
    assert_eq!(opt_string("   "), Some("   ".to_string()));
    assert_eq!(opt_string("sk-test123"), Some("sk-test123".to_string()));
}
