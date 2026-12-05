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

    msg.set_active_swipe(1);
    assert_eq!(msg.text(), "Swiped text");
    assert_eq!(msg.event_header(), Some("EventY"));

    msg.set_active_swipe(0);
    msg.update_active_swipe_text("Updated original");
    assert_eq!(msg.text(), "Updated original");
    assert_eq!(msg.swipes[0].text, "Updated original");
}

#[test]
fn test_set_stored_inputs_on_active_swipe() {
    let mut msg = message("n", MessageType::Narration);
    msg.set_stored_inputs(false, Some("steer".to_string()), None);
    assert!(msg.is_guided());

    msg.set_stored_inputs(true, None, Some("as the player".to_string()));
    assert!(msg.impersonated());
    assert!(!msg.is_guided());

    msg.set_stored_inputs(false, None, None);
    assert!(!msg.impersonated());
    assert_eq!(msg.guide_text(), None);
}
