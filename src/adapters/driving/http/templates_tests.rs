#[test]
fn test_markdown_to_html_mixed_content() {
    let input = "She said \"Hello there\" and walked away.";
    let output = crate::adapters::driving::http::utils::view_models::markdown_to_html(
        input,
        crate::adapters::driving::http::utils::view_models::ImagesShown::None,
    );
    assert!(output.contains("<q>Hello there</q>"));
    assert!(output.contains("She said"));
    assert!(output.contains("and walked away"));
}
