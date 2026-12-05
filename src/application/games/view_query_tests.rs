use std::sync::Arc;

use crate::test_support::fixtures::{active_game_of, TestCharacter, TestMap, TestPersona, TestWorld};
use crate::test_support::{TestAppBuilder, TestData};

/// `TestAppBuilder` seeds the Game through the create path, so it holds its opening Narration.
fn minimal_data() -> TestData {
    TestData {
        world: Arc::new(TestWorld::minimal()),
        map: Arc::new(TestMap::single_room("start")),
        persona: Arc::new(TestPersona::standard()),
        characters: Vec::new(),
        room_characters: Vec::new(),
    }
}

#[test]
fn test_get_character_headshots_gives_the_image_and_name_of_the_present_character_only() {
    let with_image = |id: &str, name: &str, image: &str| {
        let mut card = TestCharacter::named(id, name);
        card.sheet.headshot_image = Some(image.to_string());
        card
    };
    let data = TestData {
        characters: vec![
            with_image("aaron", "Aaron", "data/images/aaron.png"),
            with_image("mira", "Mira", "data/images/mira.png"),
            with_image("zed", "Zed", "data/images/zed.png"),
        ],
        room_characters: vec!["mira".to_string()],
        ..minimal_data()
    };
    let app = TestAppBuilder::with_data(data).build_service();

    let headshots = app
        .game_view_query
        .get_character_headshots(active_game_of(&app))
        .unwrap();

    assert_eq!(
        headshots,
        vec![("data/images/mira.png".to_string(), "Mira".to_string())]
    );
}
