use std::sync::Arc;

use crate::domain::model::agent::Role;
use crate::test_support::fixtures::{
    active_game_of, llm_message, TestCharacter, TestMap, TestPersona, TestWorld,
};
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

#[test]
fn test_role_health_finds_the_newest_call_of_a_role_behind_many_calls_of_other_roles() {
    let (app, storage) = TestAppBuilder::with_data(minimal_data()).build_service_with_storage();
    storage
        .save_llm_message(&llm_message("quantifier", "old-model", Some("kept"), -600))
        .unwrap();
    storage
        .save_llm_message(&llm_message(
            "quantifier",
            "new-model",
            Some("Q failed"),
            -500,
        ))
        .unwrap();
    for offset in 0..300 {
        storage
            .save_llm_message(&llm_message("narrator", "mock", None, offset - 300))
            .unwrap();
    }

    let health = app.game_view_query.role_health().unwrap();

    let quantifier = health
        .iter()
        .find(|health| health.role == Role::Quantifier)
        .expect("each Role has a health");
    assert_eq!(
        (
            quantifier.backend_model.as_deref(),
            quantifier.last_error.as_deref()
        ),
        (Some("Mock new-model"), Some("Q failed"))
    );
}
