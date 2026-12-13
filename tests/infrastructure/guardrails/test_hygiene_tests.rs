use crate::test_hygiene::check_sleep_has_reason;

#[test]
fn test_check_sleep_has_reason_catches_a_bare_sleep() {
    let content = "\
async fn waits() {
    let ready = false;
    tokio::time::sleep(std::time::Duration::from_millis(100)).await;
    std::thread::sleep(std::time::Duration::from_millis(5));
    tokio::select! { _ = sleep(SETTLE) => {} }
}
";
    let violations = check_sleep_has_reason("http/foo.rs", content);
    let lines: Vec<usize> = violations.iter().map(|v| v.line).collect();
    assert_eq!(lines, vec![3, 4, 5]);
    assert!(violations[0].message.contains("tests/test_utils/"));
}

#[test]
fn test_check_sleep_has_reason_allows_a_sleep_with_a_comment_above() {
    let content = "\
async fn waits() {
    // Give the submit a chance to reach the stub.
    tokio::time::sleep(SETTLE).await;
    let text = \"tokio::time::sleep(x)\";
    // sleep(1) in a comment
    assert!(!text.is_empty()); // then sleep(2)
    clock.sleep(SETTLE);
}
async fn sleep(duration: Duration) {}
";
    assert!(check_sleep_has_reason("browser/stub/x.rs", content).is_empty());
}
