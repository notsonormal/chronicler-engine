use crate::adapters::driving::http::utils::view_models::{
    markdown_to_html, markdown_to_inline_html, ImagesShown,
};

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

#[test]
fn a_link_shows_only_for_a_web_address_and_keeps_its_words() {
    for address in [
        "javascript:alert(document.domain)",
        "JAVASCRIPT:alert(1)",
        "JaVaScRiPt:alert(1)",
        "< javascript:alert(1)>",
        "vbscript:msgbox(1)",
        "data:text/html,<script>alert(1)</script>",
        "/games/1/delete",
        "#top",
    ] {
        for images in [ImagesShown::All, ImagesShown::None] {
            let out = markdown_to_html(&format!("[Open the ledger]({address}) now."), images);
            assert_eq!(out, "<p>Open the ledger now.</p>\n", "{address}");
        }
    }
    let out = markdown_to_html("Go <javascript:alert(1)> now.", ImagesShown::All);
    assert!(
        !out.contains("<a"),
        "an autolink to a script is no link: {out}"
    );
}

#[test]
fn a_link_to_a_web_address_shows_whatever_the_case_of_its_scheme() {
    for address in [
        "http://example.com/a",
        "https://example.com/a",
        "HTTPS://Example.com/a",
    ] {
        let out = markdown_to_html(&format!("[The ledger]({address})"), ImagesShown::None);
        assert_eq!(
            out,
            format!("<p><a href=\"{address}\">The ledger</a></p>\n"),
            "{address}"
        );
    }
}

#[test]
fn a_link_or_a_picture_in_raw_html_of_the_model_shows_as_text() {
    let out = markdown_to_html(
        "<a href=\"javascript:alert(document.domain)\">Open the ledger</a>\n\n<img src=\"http://127.0.0.1:39111/track.png?leak=story\" alt=\"map\" />",
        ImagesShown::None,
    );
    assert!(!out.contains("<a ") && !out.contains("<img"), "{out}");
    assert!(
        out.contains("&lt;a href=") && out.contains("&lt;img src="),
        "{out}"
    );
}

#[test]
fn inline_markdown_keeps_the_marks_and_drops_every_block_and_link() {
    assert_eq!(
        markdown_to_inline_html("Ask *Mrs. R.* and **Dr. T.** about `x`"),
        "Ask <em>Mrs. R.</em> and <strong>Dr. T.</strong> about <code>x</code>"
    );
    let words = |html: String| html.split_whitespace().collect::<Vec<_>>().join(" ");
    assert_eq!(
        words(markdown_to_inline_html(
            "Read [the ledger](https://example.com/a) ![map](map.png) now"
        )),
        "Read the ledger now"
    );
    assert_eq!(
        words(markdown_to_inline_html("One,  \ntwo")),
        "One, two",
        "a hard break is a space"
    );
    assert_eq!(
        markdown_to_inline_html("# Title\n\n- one\n- two\n\n> quoted"),
        "Title one two quoted"
    );
    assert_eq!(markdown_to_inline_html("One.\n\nTwo."), "One. Two.");
}

#[test]
fn inline_markdown_escapes_raw_html_and_renders_curly_quote_tags() {
    assert_eq!(
        markdown_to_inline_html("<b>x</b> \u{201C}quote\u{201D}"),
        "&lt;b&gt;x&lt;/b&gt; <q>quote</q>"
    );
}
