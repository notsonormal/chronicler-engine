//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;
use std::sync::LazyLock;

use regex::Regex;

use crate::domain::model::map::{MapDef, Room};
use crate::domain::model::state::swipe_state::SwipeState;

const ADDED_ROOM_ID_PREFIX: &str = "added_";
const LEADING_ARTICLE: &str = "the";
const SLUG_OF_A_NAME_WITHOUT_WORDS: &str = "room";

/// The Quantifier writes a Room id or a plain name, and a later Narration can spell the same
/// place another way.
#[allow(clippy::expect_used)]
pub(crate) fn name_key(name: &str) -> String {
    static JOINED_INTO_THE_WORD: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"['\u{2019}\p{M}]").expect("valid regex"));
    static SEPARATOR: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"[^\p{L}\p{N}]+").expect("valid regex"));
    let lowered = name.to_lowercase();
    let joined = JOINED_INTO_THE_WORD.replace_all(&lowered, "");
    let mut words: Vec<&str> = SEPARATOR
        .split(&joined)
        .filter(|word| !word.is_empty())
        .collect();
    if words.len() > 1 && words[0] == LEADING_ARTICLE {
        words.remove(0);
    }
    words.join(" ")
}

/// The id of the Room that `destination` names: an id first, then a name or id that
/// spells the same, in a map Room before an added Room.
pub(crate) fn room_id_named(state: &SwipeState, map: &MapDef, destination: &str) -> Option<String> {
    if state.room_by_id(map, destination).is_some() {
        return Some(destination.to_string());
    }
    let key = name_key(destination);
    if key.is_empty() {
        return None;
    }
    let spells_the_same = |room: &&Room| name_key(&room.name) == key || name_key(&room.id) == key;
    map.rooms()
        .find(spells_the_same)
        .or_else(|| {
            added_rooms_in_id_order(&state.movement.added_rooms)
                .into_iter()
                .find(spells_the_same)
        })
        .map(|room| room.id.clone())
}

/// The added Rooms in id order, so a Room list and a lookup do not depend on the map's order.
pub(crate) fn added_rooms_in_id_order(added_rooms: &HashMap<String, Room>) -> Vec<&Room> {
    let mut rooms: Vec<&Room> = added_rooms.values().collect();
    rooms.sort_by(|first, second| first.id.cmp(&second.id));
    rooms
}

/// The id is `added_<name as slug>`, with `_2`, `_3` and so on after a clash.
pub(crate) fn add_room(
    state: &mut SwipeState,
    map: &MapDef,
    name: &str,
    description: &str,
) -> String {
    let key = name_key(name);
    let slug = if key.is_empty() {
        SLUG_OF_A_NAME_WITHOUT_WORDS.to_string()
    } else {
        key.replace(' ', "_")
    };
    let base_id = format!("{ADDED_ROOM_ID_PREFIX}{slug}");
    let mut id = base_id.clone();
    let mut number = 2;
    while state.room_by_id(map, &id).is_some() {
        id = format!("{base_id}_{number}");
        number += 1;
    }
    state.movement.added_rooms.insert(
        id.clone(),
        Room::new_added(id.clone(), name.trim(), description),
    );
    id
}
