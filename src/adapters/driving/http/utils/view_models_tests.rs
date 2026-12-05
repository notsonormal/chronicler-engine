use crate::adapters::driving::http::utils::view_models::markdown_to_html;

#[test]
fn markdown_to_html_escapes_raw_html_but_renders_curly_quote_tags() {
    let out = markdown_to_html("<b>x</b> \u{201C}quote\u{201D}");
    assert!(out.contains("&lt;b&gt;"), "raw html escaped: {out}");
    assert!(out.contains("<q>quote</q>"), "curly quotes rendered: {out}");
}
