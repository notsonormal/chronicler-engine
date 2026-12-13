use super::rewrite::{ChatLine, ChatRequest, Draft, RewriteChat};

fn draft(id: u64, text: &str, used: bool) -> Draft {
    Draft {
        id,
        text: text.to_string(),
        used,
    }
}

fn request(id: u64, text: &str, drafts: Vec<Draft>, shown: Option<usize>) -> ChatRequest {
    ChatRequest {
        id,
        text: text.to_string(),
        drafts,
        shown,
    }
}

fn chat_of_two_requests() -> RewriteChat {
    RewriteChat {
        requests: vec![
            request(
                1,
                "Make it longer",
                vec![draft(2, "Draft one.", true), draft(3, "Draft two.", false)],
                Some(1),
            ),
            request(
                4,
                "Less dialogue",
                vec![
                    draft(5, "Draft three.", false),
                    draft(6, "Draft four.", false),
                ],
                Some(1),
            ),
        ],
    }
}

#[test]
fn so_far_shows_each_earlier_request_with_its_shown_draft_then_the_last_request_alone() {
    let chat = chat_of_two_requests();

    assert_eq!(
        chat.so_far(),
        [
            ChatLine::Request("Make it longer"),
            ChatLine::Draft("Draft two."),
            ChatLine::Request("Less dialogue"),
        ]
    );
}

#[test]
fn so_far_of_an_earlier_request_with_no_draft_shows_the_request_alone() {
    let chat = RewriteChat {
        requests: vec![
            request(1, "Make it longer", Vec::new(), None),
            request(2, "Less dialogue", Vec::new(), None),
        ],
    };

    assert_eq!(
        chat.so_far(),
        [
            ChatLine::Request("Make it longer"),
            ChatLine::Request("Less dialogue"),
        ]
    );
}

#[test]
fn so_far_of_an_empty_chat_is_empty() {
    assert!(RewriteChat::default().so_far().is_empty());
}
