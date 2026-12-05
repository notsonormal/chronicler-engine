use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::test_support::TestSwipeState;

fn swipe(text: &str) -> Swipe {
    Swipe::new(text, Maker::Narrator, TestSwipeState::in_room("room1"))
}

fn message(text: &str, message_type: MessageType) -> Message {
    Message::new(message_type, MessageKind::Narration, swipe(text))
}

fn message_with_event_header(
    text: &str,
    message_type: MessageType,
    event_header: Option<&str>,
) -> Message {
    let mut message = message(text, message_type);
    message.swipes[0].event_header = event_header.map(str::to_string);
    message
}
#[test]
fn test_message_swipe_fields_roundtrip() {
    let mut msg =
        message_with_event_header("Original text", MessageType::Narration, Some("EventX"));

    msg.swipes.push(Swipe {
        event_header: Some("EventY".to_string()),
        ..swipe("Swiped text")
    });

    assert_eq!(msg.text(), "Original text");
    assert_eq!(msg.event_header(), Some("EventX"));

    msg.active_swipe_index = 1;
    assert_eq!(msg.text(), "Swiped text");
    assert_eq!(msg.event_header(), Some("EventY"));
}
