use crate::domain::model::map::Room;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::quantifier::AddedRoomRegion;
use crate::domain::model::utils::added_rooms::{
    add_room, added_room_region_id, name_key, room_id_named,
};
use crate::test_support::*;

fn state_with_added(rooms: &[(&str, &str)]) -> SwipeState {
    let mut state = TestSwipeState::in_room("room1");
    for (id, name) in rooms {
        state
            .movement
            .added_rooms
            .insert(id.to_string(), Room::added(id.to_string(), name, "d", None));
    }
    state
}

#[test]
fn an_id_wins_over_a_name_that_spells_like_it() {
    let map = TestMap::two_rooms("room1", "room2");
    let state = state_with_added(&[("added_room2", "Room2"), ("room2_copy", "room2")]);

    assert_eq!(
        room_id_named(&state, &map, "room2").as_deref(),
        Some("room2")
    );
}

#[test]
fn a_map_room_wins_over_an_added_room_with_the_same_spelling() {
    let mut map = TestMap::two_rooms("room1", "room2");
    map.overworld.regions[0].rooms[1].name = "Old Mill".to_string();
    let state = state_with_added(&[("added_old_mill", "Old Mill")]);

    assert_eq!(
        room_id_named(&state, &map, "old mill").as_deref(),
        Some("room2")
    );
}

#[test]
fn two_added_rooms_of_one_spelling_give_the_lowest_id() {
    let map = TestMap::two_rooms("room1", "room2");
    let state = state_with_added(&[("dynamic_20", "Misty Glade"), ("dynamic_10", "Misty Glade")]);

    assert_eq!(
        room_id_named(&state, &map, "misty glade").as_deref(),
        Some("dynamic_10")
    );
}

#[test]
fn a_destination_with_no_word_names_no_room() {
    let map = TestMap::two_rooms("room1", "room2");
    let state = state_with_added(&[("added_room", "...")]);

    assert_eq!(room_id_named(&state, &map, "?!"), None);
}

#[test]
fn only_a_leading_the_is_dropped() {
    let map = TestMap::two_rooms("room1", "room2");
    let state = state_with_added(&[
        ("added_the", "The"),
        ("added_cave_of_the_winds", "Cave of the Winds"),
    ]);

    assert_eq!(
        room_id_named(&state, &map, "the").as_deref(),
        Some("added_the")
    );
    assert_eq!(
        room_id_named(&state, &map, "cave of winds"),
        None,
        "a word inside the name stays"
    );
    assert_eq!(
        room_id_named(&state, &map, "The Cave of the Winds").as_deref(),
        Some("added_cave_of_the_winds")
    );
}

#[test]
fn a_hyphen_a_slash_and_an_underscore_separate_words() {
    let map = TestMap::two_rooms("room1", "room2");
    let state = state_with_added(&[("added_parsonage_kitchen", "Parsonage Kitchen")]);

    for spelling in [
        "Parsonage-Kitchen",
        "parsonage/kitchen",
        "Parsonage_Kitchen.",
    ] {
        assert_eq!(
            room_id_named(&state, &map, spelling).as_deref(),
            Some("added_parsonage_kitchen"),
            "{spelling}"
        );
    }
}

#[test]
fn an_apostrophe_is_dropped_and_joins_the_letters_around_it() {
    let map = TestMap::two_rooms("room1", "room2");
    let state = state_with_added(&[("added_lisettes_room", "Lisette's Room")]);

    for spelling in ["Lisettes Room", "lisette\u{2019}s room", "LISETTE'S ROOM"] {
        assert_eq!(
            room_id_named(&state, &map, spelling).as_deref(),
            Some("added_lisettes_room"),
            "{spelling}"
        );
    }
    assert_eq!(room_id_named(&state, &map, "Lisette s Room"), None);
}

#[test]
fn a_mixed_spelling_finds_the_room() {
    let map = TestMap::two_rooms("room1", "room2");
    let state = state_with_added(&[(
        "added_widows_counter_back_room",
        "The Widow's Counter / Back-Room",
    )]);

    assert_eq!(
        room_id_named(&state, &map, "the  widows counter -- back_room!").as_deref(),
        Some("added_widows_counter_back_room")
    );
}

#[test]
fn a_name_with_punctuation_between_words_gets_an_id_of_separate_words() {
    let map = TestMap::two_rooms("room1", "room2");
    let mut state = state_with_added(&[]);

    assert_eq!(
        add_room(&mut state, &map, "Salt-Lane/Chandlery", "d", None),
        "added_salt_lane_chandlery"
    );
}

#[test]
fn a_name_without_words_gets_the_id_added_room() {
    let map = TestMap::two_rooms("room1", "room2");
    let mut state = state_with_added(&[]);

    assert_eq!(add_room(&mut state, &map, "***", "d", None), "added_room");
    assert_eq!(add_room(&mut state, &map, "???", "d", None), "added_room_2");
}

#[test]
fn the_name_of_an_added_room_keeps_its_spelling() {
    let map = TestMap::two_rooms("room1", "room2");
    let mut state = state_with_added(&[]);

    let id = add_room(&mut state, &map, "  The Widow's Counter ", "d", None);

    assert_eq!(id, "added_widows_counter");
    assert_eq!(state.movement.added_rooms[&id].name, "The Widow's Counter");
}

/// The eval loop scores Quantifier answers with a Python copy of `name_key`
/// (`scripts/eval/quantifier.py`). Its test reads the same fixture, so a change here that the
/// copy does not follow fails one of the two tests.
const NAME_KEYS_FIXTURE: &str = concat!(
    env!("CARGO_MANIFEST_DIR"),
    "/scripts/tests/fixtures/eval/added_room_name_keys.jsonl"
);

#[test]
fn the_engine_keys_each_fixture_name_as_the_fixture_says() {
    let fixture = std::fs::read_to_string(NAME_KEYS_FIXTURE).unwrap_or_default();
    let rows: Vec<serde_json::Value> = fixture
        .lines()
        .map(|line| serde_json::from_str(line).expect("a fixture row is JSON"))
        .collect();

    let mismatches: Vec<String> = rows
        .iter()
        .filter_map(|row| {
            let name = row["name"].as_str().expect("a name");
            let expected = row["key"].as_str().expect("a key");
            let actual = name_key(name);
            (actual != expected).then(|| format!("{name:?} keys as {actual:?}, not {expected:?}"))
        })
        .collect();

    assert!(rows.len() >= 15, "the fixture holds {} rows", rows.len());
    assert_eq!(mismatches, Vec::<String>::new());
}

#[test]
fn added_room_stores_its_inherited_region_id() {
    let map = TestMap::two_rooms("room1", "room2");
    let mut state = state_with_added(&[]);

    let id = add_room(
        &mut state,
        &map,
        "Old Shed",
        "A damp shed.",
        Some("test_region".to_string()),
    );

    assert_eq!(
        state.movement.added_rooms[&id].region_id.as_deref(),
        Some("test_region")
    );
}

fn region_of_added_room(from_room: &str, answer: AddedRoomRegion) -> Option<String> {
    let map = TestMap::two_regions();
    let state = TestSwipeState::in_room(from_room);
    added_room_region_id(&state, &map, &answer)
}

#[test]
fn an_added_room_takes_the_region_the_answer_names_and_not_the_one_the_player_leaves() {
    assert_eq!(
        region_of_added_room("fountain", AddedRoomRegion::Named("valley".to_string())).as_deref(),
        Some("valley")
    );
}

#[test]
fn an_added_room_outside_every_region_has_none() {
    assert_eq!(
        region_of_added_room("valley_road", AddedRoomRegion::Outside),
        None
    );
}

#[test]
fn an_answer_that_names_no_region_leaves_the_added_room_in_the_region_of_the_room_before_it() {
    assert_eq!(
        region_of_added_room("valley_road", AddedRoomRegion::OfTheCurrentRoom).as_deref(),
        Some("valley")
    );
}

#[test]
fn a_region_the_map_lacks_reads_like_an_answer_that_named_none() {
    assert_eq!(
        region_of_added_room(
            "valley_road",
            AddedRoomRegion::Named("atlantis".to_string())
        )
        .as_deref(),
        Some("valley")
    );
}

#[test]
fn an_added_room_of_no_region_passes_none_on_to_the_next_added_room() {
    let map = TestMap::two_regions();
    let mut state = TestSwipeState::in_room("valley_road");
    let quay = add_room(&mut state, &map, "Harbour Quay", "A quay.", None);
    state.movement.current_room_id = quay;

    assert_eq!(
        added_room_region_id(&state, &map, &AddedRoomRegion::OfTheCurrentRoom),
        None
    );
}
