use std::collections::HashMap;

use crate::domain::model::utils::opening::opening_message;
use crate::domain::model::world::WorldCard;

#[test]
fn a_world_without_scenarios_opens_on_one_empty_swipe_in_the_start_room() {
    let world = WorldCard {
        name: "Test World".to_string(),
        ..Default::default()
    };

    let opening = opening_message(&world, "Julian", &HashMap::new());

    assert_eq!(opening.swipes.len(), 1);
    assert_eq!(opening.active_swipe_index, 0);
    assert_eq!(opening.swipes[0].text, "");
    assert_eq!(opening.swipes[0].state.movement.current_room_id, "start");
}
