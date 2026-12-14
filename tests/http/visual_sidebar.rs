use std::path::PathBuf;

use axum::body::{Body, to_bytes};
use axum::http::{Request, StatusCode};
use chronicler_engine::test_support::{TestAppBuilder, TestCharacter, TestDataBuilder, TestMap};
use tower::util::ServiceExt;

use crate::support::http_requests::fetch_part;

// [docs/specs/visual_sidebar.md] SCENARIO: 32.1
#[tokio::test]
async fn test_visual_sidebar_shows_character_name_label_http() {
    let mut second = TestCharacter::named("character_2", "Second Character");
    second.sheet.headshot_image = Some("data/images/character_2.png".to_string());
    let data = TestDataBuilder::default_test()
        .character(second)
        .room_character("character_2")
        .build();
    let app = TestAppBuilder::default_test().data(data).build();

    let body = fetch_part(&app, "visual-sidebar").await;

    assert_eq!(
        body.matches(r#"class="image-container character-portrait"#)
            .count(),
        2,
        "the Room's two Characters must render two portraits: {body}"
    );
    assert!(
        body.contains(r#"title="Test Character""#) && body.contains(">Test Character</div>"),
        "each portrait must show the Character's name as visible label text: {body}"
    );
    assert!(
        body.contains(r#"title="Second Character""#) && body.contains(">Second Character</div>"),
        "each portrait must show the Character's name as visible label text: {body}"
    );
}

// [docs/specs/visual_sidebar.md] SCENARIO: 32.2
#[tokio::test]
async fn test_visual_sidebar_escapes_character_name_label_http() {
    let mut character = TestCharacter::named("escapist", "Ben & Jerry <Script>");
    character.sheet.headshot_image = Some("data/images/escapist.png".to_string());
    let data = TestDataBuilder::default_test()
        .character(character)
        .room_character("escapist")
        .build();
    let app = TestAppBuilder::default_test().data(data).build();

    let body = fetch_part(&app, "visual-sidebar").await;

    assert!(
        !body.contains("<Script>"),
        "the Character's name must not render as markup: {body}"
    );
    assert!(
        !body.contains("Ben & Jerry"),
        "the ampersand in the Character's name must be escaped: {body}"
    );
    assert!(
        body.contains("Ben &#") || body.contains("Ben &amp;"),
        "the Character's name must still render in its escaped form: {body}"
    );
    assert!(
        body.contains("Jerry"),
        "the Character's name must still render in the label: {body}"
    );
}

// [docs/specs/visual_sidebar.md] SCENARIO: 32.3
#[tokio::test]
async fn test_seed_dir_image_serves_200_with_bytes() {
    let seed_dir = tempfile::tempdir().expect("tempdir for seed-dir");
    let images_dir = seed_dir.path().join("images");
    std::fs::create_dir_all(&images_dir).expect("create seed images dir");
    let expected_bytes = b"\x89PNG\r\n\x1a\nseed-room-bytes".to_vec();
    std::fs::write(images_dir.join("custom_room.png"), &expected_bytes).expect("write seed image");

    let app = TestAppBuilder::default_test()
        .seed_dirs(vec![
            seed_dir.path().to_path_buf(),
            PathBuf::from("tests/data"),
        ])
        .build();

    let response = app
        .clone()
        .oneshot(
            Request::builder()
                .uri("/data/images/custom_room.png")
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::OK);
    let body = to_bytes(response.into_body(), usize::MAX).await.unwrap();
    assert_eq!(body.as_ref(), expected_bytes.as_slice());

    let test_room_disk =
        std::fs::read("tests/data/images/test_room.jpg").expect("read tests/data image");
    let response = app
        .oneshot(
            Request::builder()
                .uri("/tests/data/images/test_room.jpg")
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::OK);
    let body = to_bytes(response.into_body(), usize::MAX).await.unwrap();
    assert_eq!(body.as_ref(), test_room_disk.as_slice());
}

// [docs/specs/visual_sidebar.md] SCENARIO: 32.4
#[tokio::test]
async fn test_data_and_seed_dir_routes_reject_path_traversal_and_symlink_escape() {
    let outside_dir = tempfile::tempdir().expect("tempdir for outside secret");
    let outside_secret = outside_dir.path().join("secret.txt");
    std::fs::write(&outside_secret, b"top-secret").expect("write outside secret");

    let seed_dir = tempfile::tempdir().expect("tempdir for seed-dir");
    let images_dir = seed_dir.path().join("images");
    std::fs::create_dir_all(&images_dir).expect("create seed images dir");
    let seed_non_image = seed_dir.path().join("secret_world.json");
    std::fs::write(&seed_non_image, b"{}").expect("write non-image seed file");

    #[cfg(unix)]
    std::os::unix::fs::symlink(&outside_secret, images_dir.join("escape.png"))
        .expect("create escaping symlink");

    let app = TestAppBuilder::default_test()
        .seed_dirs(vec![
            seed_dir.path().to_path_buf(),
            PathBuf::from("tests/data"),
        ])
        .build();

    let rejected_uris = [
        "/data/images/../../Cargo.toml",
        "/data/images/%2e%2e/%2e%2e/Cargo.toml",
        "/data/%2e%2e/Cargo.toml",
        "/data/images/../secret_world.json",
        "/data//etc/passwd",
        "/data/images/\\..\\Cargo.toml",
        "/tests/data/images/../worlds/test/world.json",
        "/tests/data/images/%2e%2e/worlds/test/world.json",
        #[cfg(unix)]
        "/data/images/escape.png",
    ];

    for uri in rejected_uris {
        let response = app
            .clone()
            .oneshot(Request::builder().uri(uri).body(Body::empty()).unwrap())
            .await
            .unwrap();
        assert!(
            response.status().is_client_error(),
            "expected client error (4xx) for traversal/escape URI '{uri}', got {}",
            response.status()
        );
    }
}

// [docs/specs/visual_sidebar.md] SCENARIO: 32.5
#[tokio::test]
async fn test_visual_sidebar_shows_the_room_image_or_the_placeholder_http() {
    let with_image = TestAppBuilder::default_app();
    let body = fetch_part(&with_image, "visual-sidebar").await;
    assert!(
        body.contains(r#"class="image-container location-image""#)
            && body.contains(r#"src="data/images/test_room.png""#),
        "the Room image shows in the sidebar when the current Room has one: {body}"
    );
    assert!(
        !body.contains("No Room Image"),
        "a Room with an image shows no placeholder: {body}"
    );

    let data = TestDataBuilder::default_test()
        .map(TestMap::single_room("room_1"))
        .build();
    let without_image = TestAppBuilder::default_test().data(data).build();
    let body = fetch_part(&without_image, "visual-sidebar").await;
    assert!(
        body.contains(r#"<div class="placeholder">No Room Image</div>"#),
        "a Room without an image shows the No Room Image placeholder: {body}"
    );
    assert!(
        !body.contains(r#"class="image-container location-image""#),
        "a Room without an image shows no Room image: {body}"
    );
}
