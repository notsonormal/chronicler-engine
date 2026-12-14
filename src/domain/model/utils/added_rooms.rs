//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::map::{MapDef, Room};
use crate::domain::model::state::swipe_state::SwipeState;

const ADDED_ROOM_ID_PREFIX: &str = "added_";
const ARTICLE: &str = "the";
const SLUG_OF_A_NAME_WITHOUT_WORDS: &str = "room";

/// What two spellings of one place share: lower case, no punctuation, `_` read as a space,
/// no leading "the". The Quantifier writes a Room id or a plain name, and a later Narration
/// can spell the same place another way.
fn name_key(name: &str) -> String {
    let separated: String = name
        .to_lowercase()
        .chars()
        .filter_map(|character| match character {
            '_' => Some(' '),
            character if character.is_whitespace() => Some(' '),
            character if character.is_alphanumeric() => Some(character),
            _ => None,
        })
        .collect();
    let mut words: Vec<&str> = separated.split_whitespace().collect();
    if words.len() > 1 && words[0] == ARTICLE {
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
    let mut added: Vec<&Room> = state.movement.added_rooms.values().collect();
    added.sort_by(|first, second| first.id.cmp(&second.id));
    map.rooms()
        .find(spells_the_same)
        .or_else(|| added.into_iter().find(spells_the_same))
        .map(|room| room.id.clone())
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
