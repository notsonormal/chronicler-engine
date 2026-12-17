use std::sync::Arc;

use axum::body::to_bytes;
use axum::http::{Request, StatusCode, header};
use sha2::{Digest, Sha256};
use tower::util::ServiceExt;

use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::{empty_sqlite_storage, TestAppBuilder, TestMap};

use crate::support::http_requests::{
    assert_answers_nothing, fetch_answer, fetch_body, fetch_part, post_card_form, post_form,
    post_multipart, response_body, Part,
};

const PNG: &[u8] = include_bytes!("../data/images/test_headshot_1.png");
const JPEG: &[u8] = include_bytes!("../data/images/test_room.jpg");
const TEN_MB: usize = 10 * 1024 * 1024;
/// The size limit of a card form: two images at the limit and 1 MB for the text fields.
const FORM_LIMIT: usize = 2 * TEN_MB + 1024 * 1024;

fn webp() -> Vec<u8> {
    let mut bytes = b"RIFF".to_vec();
    bytes.extend_from_slice(&20u32.to_le_bytes());
    bytes.extend_from_slice(b"WEBPVP8 ");
    bytes.extend_from_slice(&[0; 16]);
    bytes
}

fn hash_of(bytes: &[u8]) -> String {
    Sha256::digest(bytes)
        .iter()
        .map(|byte| format!("{byte:02x}"))
        .collect()
}

fn upload_path(bytes: &[u8]) -> String {
    format!("/images/{}", hash_of(bytes))
}

fn app_with_second_world() -> axum::Router {
    let storage = Arc::new(empty_sqlite_storage());
    let app = TestAppBuilder::default_test()
        .storage(Arc::clone(&storage))
        .build();
    storage
        .seed_world(
            &WorldCard {
                key: "second_world".to_string(),
                name: "Second World".to_string(),
                ..Default::default()
            },
            &TestMap::single_room("start"),
        )
        .unwrap();
    app
}

async fn save_card(
    app: &axum::Router,
    uri: &str,
    key_field: &str,
    key: &str,
    name: &str,
    files: &[(&str, &str, &[u8])],
) -> axum::response::Response<axum::body::Body> {
    let mut parts = vec![Part::Text(key_field, key), Part::Text("name", name)];
    for (field, file_name, bytes) in files {
        parts.push(Part::File {
            field,
            file_name,
            bytes,
        });
    }
    post_multipart(app, uri, &parts).await
}

/// The edit form of a card shows what the card names in an image field.
async fn edit_form_names(app: &axum::Router, edit_uri: &str, field: &str, path: &str) -> bool {
    fetch_body(app, edit_uri)
        .await
        .contains(&format!(r#"name="{field}" value="{path}""#))
}

async fn image_answer(app: &axum::Router, path: &str) -> (StatusCode, Option<String>, Vec<u8>) {
    let request = Request::builder()
        .uri(path)
        .body(axum::body::Body::empty())
        .unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    let status = response.status();
    let content_type = response
        .headers()
        .get(header::CONTENT_TYPE)
        .map(|value| value.to_str().unwrap().to_string());
    let bytes = to_bytes(response.into_body(), 32 * 1024 * 1024)
        .await
        .unwrap();
    (status, content_type, bytes.to_vec())
}

async fn is_served(app: &axum::Router, bytes: &[u8]) -> bool {
    image_answer(app, &upload_path(bytes)).await.0 == StatusCode::OK
}

// [docs/specs/characters.md] SCENARIO: 51.10
#[tokio::test]
async fn test_uploading_character_portraits_stores_serves_and_shows_them_in_the_strip_http() {
    let app = app_with_second_world();
    let webp = webp();

    let resp = save_card(
        &app,
        "/worlds/test/characters",
        "id",
        "uploader",
        "Uploader",
        &[
            ("headshot_upload", "face.png", PNG),
            ("profile_upload", "full.webp", &webp),
        ],
    )
    .await;
    assert_answers_nothing(resp).await;

    let edit_uri = "/fragment/worlds/test/characters/uploader/edit";
    assert!(edit_form_names(&app, edit_uri, "headshot_image", &upload_path(PNG)).await);
    assert!(edit_form_names(&app, edit_uri, "profile_image", &upload_path(&webp)).await);
    let (status, content_type, bytes) = image_answer(&app, &upload_path(PNG)).await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(content_type.as_deref(), Some("image/png"));
    assert_eq!(bytes, PNG);
    let (_, content_type, bytes) = image_answer(&app, &upload_path(&webp)).await;
    assert_eq!(content_type.as_deref(), Some("image/webp"));
    assert_eq!(bytes, webp);

    let request = Request::builder()
        .uri(upload_path(PNG))
        .body(axum::body::Body::empty())
        .unwrap();
    let response = app.clone().oneshot(request).await.unwrap();
    let cache = response.headers().get(header::CACHE_CONTROL).unwrap();
    assert!(cache.to_str().unwrap().contains("immutable"));

    let resp = save_card(
        &app,
        "/worlds/test/characters/character_1",
        "id",
        "character_1",
        "Test Character",
        &[("headshot_upload", "face.svg", JPEG)],
    )
    .await;
    assert_answers_nothing(resp).await;
    let strip = fetch_part(&app, "visual-sidebar").await;
    assert!(
        strip.contains(&format!(r#"src="{}""#, upload_path(JPEG))),
        "the portrait strip shows the upload: {strip}"
    );
    let (_, content_type, _) = image_answer(&app, &upload_path(JPEG)).await;
    assert_eq!(
        content_type.as_deref(),
        Some("image/jpeg"),
        "the type comes from the bytes, not from the file name"
    );

    let mut at_limit = PNG.to_vec();
    at_limit.resize(TEN_MB, 0);
    let resp = save_card(
        &app,
        "/worlds/test/characters",
        "id",
        "maxed",
        "Maxed",
        &[("profile_upload", "max.png", &at_limit)],
    )
    .await;
    assert_answers_nothing(resp).await;
    assert!(
        is_served(&app, &at_limit).await,
        "a file of exactly 10 MB is accepted"
    );

    let png_path = upload_path(PNG);
    let webp_path = upload_path(&webp);
    let resp = post_multipart(
        &app,
        "/worlds/test/characters/uploader",
        &[
            Part::Text("name", "Uploader"),
            Part::Text("headshot_image", &png_path),
            Part::Text("profile_image", &webp_path),
            Part::File {
                field: "headshot_upload",
                file_name: "",
                bytes: b"",
            },
            Part::File {
                field: "profile_upload",
                file_name: "",
                bytes: b"",
            },
        ],
    )
    .await;
    assert_answers_nothing(resp).await;
    assert!(
        edit_form_names(&app, edit_uri, "headshot_image", &png_path).await,
        "a browser sends an empty part for a slot with no file, and the card keeps its image"
    );
    assert!(edit_form_names(&app, edit_uri, "profile_image", &webp_path).await);
}

// [docs/specs/characters.md] SCENARIO: 51.11
#[tokio::test]
async fn test_refused_character_uploads_answer_400_or_413_and_store_nothing_http() {
    let app = app_with_second_world();
    let svg = br#"<svg xmlns="http://www.w3.org/2000/svg"/>"#.as_slice();
    let gif = b"GIF89a\x01\x00\x01\x00".as_slice();
    let wave = b"RIFF\x24\x00\x00\x00WAVEfmt ".as_slice();
    for (what, bytes) in [
        ("svg", svg),
        ("gif", gif),
        ("text", b"hello".as_slice()),
        ("wave", wave),
        ("two JPEG bytes", b"\xFF\xD8".as_slice()),
        ("empty file with a name", b"".as_slice()),
    ] {
        let resp = save_card(
            &app,
            "/worlds/test/characters",
            "id",
            "refused",
            "Refused",
            &[("headshot_upload", "face.png", bytes)],
        )
        .await;
        assert_eq!(resp.status(), StatusCode::BAD_REQUEST, "{what}");
        let text = response_body(resp).await;
        assert!(text.contains("PNG, JPEG or WebP"), "{what}: {text}");
        assert!(text.contains("headshot"), "{what}: {text}");
    }

    let mut over_limit = PNG.to_vec();
    over_limit.resize(TEN_MB + 1, 0);
    let resp = save_card(
        &app,
        "/worlds/test/characters",
        "id",
        "refused",
        "Refused",
        &[("profile_upload", "big.png", &over_limit)],
    )
    .await;
    assert_eq!(resp.status(), StatusCode::BAD_REQUEST);
    assert!(response_body(resp).await.contains("10 MB"));

    let mut too_big_body = PNG.to_vec();
    too_big_body.resize(FORM_LIMIT + 1024 * 1024, 0);
    let resp = save_card(
        &app,
        "/worlds/test/characters",
        "id",
        "refused",
        "Refused",
        &[("headshot_upload", "huge.png", &too_big_body)],
    )
    .await;
    assert_eq!(resp.status(), StatusCode::PAYLOAD_TOO_LARGE);
    let text = response_body(resp).await;
    assert!(text.contains("larger than 21 MB"), "{text}");

    let resp = save_card(
        &app,
        "/worlds/test/characters",
        "id",
        "nameless",
        "  ",
        &[("headshot_upload", "face.png", PNG)],
    )
    .await;
    assert_eq!(resp.status(), StatusCode::BAD_REQUEST);

    let resp = save_card(
        &app,
        "/worlds/test/characters/gone",
        "id",
        "gone",
        "Gone",
        &[("headshot_upload", "face.png", PNG)],
    )
    .await;
    assert_eq!(resp.status(), StatusCode::NOT_FOUND);

    let made_up = upload_path(b"no such upload");
    let resp = post_multipart(
        &app,
        "/worlds/test/characters",
        &[
            Part::Text("id", "made_up"),
            Part::Text("name", "Made Up"),
            Part::Text("headshot_image", &made_up),
        ],
    )
    .await;
    assert_eq!(resp.status(), StatusCode::BAD_REQUEST);
    let text = response_body(resp).await;
    assert!(
        text.contains("headshot image is no longer stored"),
        "{text}"
    );

    assert!(
        !is_served(&app, PNG).await,
        "no refused save stored its image"
    );
    for key in ["refused", "nameless", "made_up"] {
        let (status, _) = fetch_answer(
            &app,
            &format!("/fragment/worlds/test/characters/{key}/edit"),
        )
        .await;
        assert_eq!(status, StatusCode::NOT_FOUND, "{key} is not stored");
    }
    let (status, _, _) = image_answer(&app, &made_up).await;
    assert_eq!(status, StatusCode::NOT_FOUND);
}

// [docs/specs/characters.md] SCENARIO: 51.12
#[tokio::test]
async fn test_an_upload_no_card_names_is_deleted_and_a_shared_one_stays_http() {
    let app = app_with_second_world();
    let path = upload_path(PNG);
    for (uri, key_field, key) in [
        ("/worlds/test/characters", "id", "uploader"),
        ("/worlds/second_world/characters", "id", "twin"),
        ("/personas", "key", "keeper"),
    ] {
        let resp = save_card(
            &app,
            uri,
            key_field,
            key,
            key,
            &[("headshot_upload", "a.png", PNG)],
        )
        .await;
        assert_answers_nothing(resp).await;
    }
    assert!(is_served(&app, PNG).await, "the shared bytes are stored");

    let resp = post_card_form(
        &app,
        "/worlds/test/characters/uploader",
        "name=uploader&headshot_image=",
    )
    .await;
    assert_answers_nothing(resp).await;
    assert!(
        edit_form_names(
            &app,
            "/fragment/worlds/test/characters/uploader/edit",
            "headshot_image",
            ""
        )
        .await
    );
    assert_eq!(image_answer(&app, &path).await.0, StatusCode::OK);

    let resp = post_form(
        &app,
        "/worlds/second_world/characters/twin/delete",
        "name=twin",
    )
    .await;
    assert_answers_nothing(resp).await;
    assert_eq!(
        image_answer(&app, &path).await.0,
        StatusCode::OK,
        "the Persona still names the upload"
    );

    let resp = post_card_form(
        &app,
        "/personas/keeper",
        "name=keeper&headshot_image=data%2Fimages%2Fx.png",
    )
    .await;
    assert_answers_nothing(resp).await;
    assert_eq!(
        image_answer(&app, &path).await.0,
        StatusCode::NOT_FOUND,
        "the last card that named it changed to a seed image"
    );
    assert!(
        edit_form_names(
            &app,
            "/fragment/personas/keeper/edit",
            "headshot_image",
            "data/images/x.png"
        )
        .await,
        "a seed image path stays as it is"
    );

    let resp = save_card(
        &app,
        "/worlds/test/characters/uploader",
        "id",
        "uploader",
        "uploader",
        &[
            ("headshot_upload", "a.png", JPEG),
            ("profile_upload", "b.png", PNG),
        ],
    )
    .await;
    assert_answers_nothing(resp).await;
    assert!(is_served(&app, JPEG).await && is_served(&app, PNG).await);
    let png_path = upload_path(PNG);
    let resp = post_multipart(
        &app,
        "/worlds/test/characters/uploader",
        &[
            Part::Text("name", "uploader"),
            Part::Text("profile_image", &png_path),
            Part::File {
                field: "headshot_upload",
                file_name: "a.png",
                bytes: &webp(),
            },
        ],
    )
    .await;
    assert_answers_nothing(resp).await;
    assert!(
        !is_served(&app, JPEG).await,
        "the replaced upload is deleted"
    );
    assert!(is_served(&app, PNG).await, "the profile upload stays");
    assert!(is_served(&app, &webp()).await);

    let resp = post_form(
        &app,
        "/worlds/test/characters/uploader/delete",
        "name=uploader",
    )
    .await;
    assert_answers_nothing(resp).await;
    assert!(!is_served(&app, PNG).await && !is_served(&app, &webp()).await);
}

// [docs/specs/characters.md] SCENARIO: 51.13
#[tokio::test]
async fn test_character_picker_lists_the_uploads_beside_the_seed_images_http() {
    let app = app_with_second_world();
    let resp = save_card(
        &app,
        "/worlds/test/characters",
        "id",
        "uploader",
        "Uploader",
        &[("headshot_upload", "face.png", PNG)],
    )
    .await;
    assert_answers_nothing(resp).await;

    let html = fetch_body(&app, "/fragment/worlds/test/characters/new").await;

    let upload = html
        .find(&format!(r#"data-path="{}""#, upload_path(PNG)))
        .expect("the picker lists the upload");
    let seed = html
        .find(r#"data-path="data/images/"#)
        .or_else(|| html.find(r#"data-path="tests/data/images/"#))
        .expect("the picker lists the seed images");
    assert!(seed < upload, "the seed images come first");
}

// [docs/specs/characters.md] SCENARIO: 51.14
#[tokio::test]
async fn test_deleting_a_world_deletes_the_uploads_only_its_cards_name_http() {
    let app = app_with_second_world();
    let webp = webp();
    for (uri, key_field, key, file) in [
        ("/worlds/second_world/characters", "id", "alone", PNG),
        ("/worlds/second_world/characters", "id", "shared", JPEG),
        ("/worlds/test/characters", "id", "elsewhere", JPEG),
        (
            "/worlds/second_world/personas",
            "key",
            "resident",
            &webp[..],
        ),
    ] {
        let resp = save_card(
            &app,
            uri,
            key_field,
            key,
            key,
            &[("headshot_upload", "a.png", file)],
        )
        .await;
        assert_answers_nothing(resp).await;
    }

    let resp = post_form(&app, "/worlds/second_world/delete", "").await;
    assert_answers_nothing(resp).await;

    assert!(
        !is_served(&app, PNG).await,
        "only a deleted Character named it"
    );
    assert!(
        !is_served(&app, &webp).await,
        "only a deleted World Persona named it"
    );
    assert!(
        is_served(&app, JPEG).await,
        "a Character of another World still names it"
    );
}

// [docs/specs/personas.md] SCENARIO: 53.9
#[tokio::test]
async fn test_uploading_persona_portraits_stores_and_serves_them_http() {
    let app = app_with_second_world();
    let webp = webp();

    let resp = save_card(
        &app,
        "/worlds/test/personas",
        "key",
        "world_uploader",
        "World Uploader",
        &[
            ("headshot_upload", "a.png", PNG),
            ("profile_upload", "b.webp", &webp),
        ],
    )
    .await;
    assert_answers_nothing(resp).await;
    let resp = save_card(
        &app,
        "/personas",
        "key",
        "free_uploader",
        "Free Uploader",
        &[("headshot_upload", "a.jpg", JPEG)],
    )
    .await;
    assert_answers_nothing(resp).await;

    let world_edit = "/fragment/worlds/test/personas/world_uploader/edit";
    assert!(edit_form_names(&app, world_edit, "headshot_image", &upload_path(PNG)).await);
    assert!(edit_form_names(&app, world_edit, "profile_image", &upload_path(&webp)).await);
    assert!(
        edit_form_names(
            &app,
            "/fragment/personas/free_uploader/edit",
            "headshot_image",
            &upload_path(JPEG)
        )
        .await
    );
    for (bytes, content_type) in [(PNG, "image/png"), (JPEG, "image/jpeg")] {
        let (status, served_type, served) = image_answer(&app, &upload_path(bytes)).await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(served_type.as_deref(), Some(content_type));
        assert_eq!(served, bytes);
    }

    let form = fetch_body(&app, "/fragment/personas/free_uploader/edit").await;
    assert!(
        form.contains(&format!(r#"data-path="{}""#, upload_path(PNG))),
        "the picker lists the uploads: {form}"
    );
}

// [docs/specs/personas.md] SCENARIO: 53.10
#[tokio::test]
async fn test_refused_persona_uploads_answer_400_or_413_and_store_nothing_http() {
    let app = app_with_second_world();
    let made_up = upload_path(b"no such upload");

    for uri in ["/worlds/test/personas", "/personas"] {
        let resp = save_card(
            &app,
            uri,
            "key",
            "refused",
            "Refused",
            &[("profile_upload", "x.png", b"<svg/>")],
        )
        .await;
        assert_eq!(resp.status(), StatusCode::BAD_REQUEST, "{uri}");
        assert!(
            response_body(resp).await.contains("profile picture"),
            "{uri}"
        );

        let mut huge = PNG.to_vec();
        huge.resize(FORM_LIMIT + 1024 * 1024, 0);
        let resp = save_card(
            &app,
            uri,
            "key",
            "refused",
            "Refused",
            &[("headshot_upload", "x.png", &huge)],
        )
        .await;
        assert_eq!(resp.status(), StatusCode::PAYLOAD_TOO_LARGE, "{uri}");
        assert!(response_body(resp).await.contains("larger than 21 MB"));

        let resp = save_card(
            &app,
            uri,
            "key",
            "BadKey",
            "Bad Key",
            &[("headshot_upload", "x.png", PNG)],
        )
        .await;
        assert_eq!(resp.status(), StatusCode::BAD_REQUEST, "{uri}");

        let resp = post_multipart(
            &app,
            uri,
            &[
                Part::Text("key", "made_up"),
                Part::Text("name", "Made Up"),
                Part::Text("profile_image", &made_up),
            ],
        )
        .await;
        assert_eq!(resp.status(), StatusCode::BAD_REQUEST, "{uri}");
        assert!(
            response_body(resp)
                .await
                .contains("profile picture image is no longer stored"),
            "{uri}"
        );
    }
    let resp = save_card(
        &app,
        "/personas/gone",
        "key",
        "gone",
        "Gone",
        &[("headshot_upload", "x.png", PNG)],
    )
    .await;
    assert_eq!(resp.status(), StatusCode::NOT_FOUND);

    assert!(
        !is_served(&app, PNG).await,
        "no refused save stored its image"
    );
    for edit_uri in [
        "/fragment/worlds/test/personas/refused/edit",
        "/fragment/personas/refused/edit",
        "/fragment/personas/made_up/edit",
    ] {
        let (status, _) = fetch_answer(&app, edit_uri).await;
        assert_eq!(status, StatusCode::NOT_FOUND, "{edit_uri}");
    }
}

// [docs/specs/personas.md] SCENARIO: 53.11
#[tokio::test]
async fn test_a_persona_upload_is_deleted_with_the_last_card_that_names_it_http() {
    let app = app_with_second_world();
    let path = upload_path(PNG);
    for (uri, key) in [
        ("/worlds/test/personas", "resident"),
        ("/personas", "nomad"),
    ] {
        let resp = save_card(
            &app,
            uri,
            "key",
            key,
            key,
            &[("profile_upload", "a.png", PNG)],
        )
        .await;
        assert_answers_nothing(resp).await;
    }

    let resp = post_form(
        &app,
        "/worlds/test/personas/resident/delete",
        "name=resident",
    )
    .await;
    assert_answers_nothing(resp).await;
    assert_eq!(
        image_answer(&app, &path).await.0,
        StatusCode::OK,
        "nomad still names it"
    );

    let resp = post_form(&app, "/personas/nomad/delete", "name=nomad").await;
    assert_answers_nothing(resp).await;
    assert_eq!(image_answer(&app, &path).await.0, StatusCode::NOT_FOUND);
}
