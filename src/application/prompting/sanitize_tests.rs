use crate::application::prompting::sanitize::sanitize_prompt;
use crate::domain::model::prompt_part::PromptPart;

fn sanitized_text(text: &str) -> String {
    sanitize_prompt(&[PromptPart::user(text)]).remove(0).text
}

#[test]
fn an_image_line_between_two_paragraphs_leaves_one_blank_line() {
    let text = sanitized_text("First.\n\n![The gate](data/images/w/gate.png)\n\nSecond.");
    assert_eq!(text, "First.\n\nSecond.");
}

#[test]
fn an_image_inside_a_tag_on_its_line_comes_out_and_the_tag_stays() {
    let text = sanitized_text("<Entry>![The gate](data/images/w/gate.png)\n\nYou wake.</Entry>");
    assert_eq!(text, "<Entry>You wake.</Entry>");
}

#[test]
fn every_part_keeps_its_role_and_loses_its_images() {
    let prompt = [
        PromptPart::system("Rules."),
        PromptPart::assistant("Story.\n![A](https://example.com/a.png)\nMore."),
    ];
    let sanitized = sanitize_prompt(&prompt);
    assert_eq!(
        sanitized,
        [
            PromptPart::system("Rules."),
            PromptPart::assistant("Story.\nMore.")
        ]
    );
}

#[test]
fn a_text_with_no_image_stays_the_same() {
    let text = "A [link](https://example.com) and ! [not an image] (x).\n\n\nEnd.";
    assert_eq!(sanitized_text(text), text);
}
