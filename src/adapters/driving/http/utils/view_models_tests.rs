use crate::adapters::driving::http::utils::view_models::{markdown_to_html, ImagesShown};

#[test]
fn markdown_to_html_escapes_raw_html_but_renders_curly_quote_tags() {
    let out = markdown_to_html("<b>x</b> \u{201C}quote\u{201D}", ImagesShown::None);
    assert!(out.contains("&lt;b&gt;"), "raw html escaped: {out}");
    assert!(out.contains("<q>quote</q>"), "curly quotes rendered: {out}");
}

#[test]
fn every_image_shows_in_text_of_the_author_local_or_remote() {
    for path in [
        "data/images/w/gate.png",
        "https://example.com/gate.png",
        "assets/gate.png",
    ] {
        let out = markdown_to_html(&format!("Text.\n\n![The gate]({path})"), ImagesShown::All);
        assert!(
            out.contains(&format!(r#"<img src="{path}" alt="The gate" />"#)),
            "{path} shows: {out}"
        );
    }
}

#[test]
fn no_image_shows_in_text_that_is_not_of_the_author_even_a_local_one() {
    for path in ["https://example.com/a.png", "data/images/w/a.png"] {
        let out = markdown_to_html(
            &format!("Before.\n\n![Alt]({path})\n\nAfter."),
            ImagesShown::None,
        );
        assert_eq!(out, "<p>Before.</p>\n<p>After.</p>\n", "{path}");
    }
}

#[test]
fn text_that_shows_no_image_drops_the_image_and_keeps_the_words_on_its_line() {
    let out = markdown_to_html(
        "Before.\n\n![Alt](data/images/w/a.png)\n\nWords ![Alt](data/images/w/a.png) here.",
        ImagesShown::None,
    );
    assert_eq!(out, "<p>Before.</p>\n<p>Words  here.</p>\n");
}
