use super::rewrite::{ChatLine, ChatRequest, Draft, RewriteChat};

fn request(id: u64, text: &str, drafts: Vec<Draft>, shown: Option<usize>) -> ChatRequest {
    ChatRequest {
        id,
        text: text.to_string(),
        drafts,
        shown,
    }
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
