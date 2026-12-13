//! [DOC: docs/diataxis/reference/startup.md]

use std::path::{Component, Path, PathBuf};

use axum::Router;
use axum::extract::{Path as AxumPath, State};
use axum::http::{StatusCode, header};
use axum::response::{IntoResponse, Response};
use axum::routing::get;

const DATA_ROOT: &str = "data";

pub(crate) fn data_service(seed_dirs: Vec<PathBuf>) -> Router {
    Router::new()
        .route("/*path", get(serve_data_handler))
        .with_state(seed_dirs)
}

pub(crate) fn mount_seed_image_routes<S: Clone + Send + Sync + 'static>(
    mut router: Router<S>,
    seed_dirs: &[PathBuf],
) -> Router<S> {
    let mut mounted = std::collections::HashSet::new();
    for seed_dir in seed_dirs {
        let Some(mount_path) = relative_images_mount_path(seed_dir) else {
            continue;
        };
        if mounted.insert(mount_path.clone()) {
            router = router.nest_service(&mount_path, seed_images_service(seed_dir.join("images")));
        }
    }
    router
}

fn seed_images_service(images_root: PathBuf) -> Router {
    Router::new()
        .route("/*path", get(serve_seed_image_handler))
        .with_state(images_root)
}

fn relative_images_mount_path(seed_dir: &Path) -> Option<String> {
    let mut segments = Vec::new();
    for component in seed_dir.components() {
        match component {
            Component::CurDir => {}
            Component::Normal(part) => {
                let text = part.to_str()?;
                if text.is_empty() {
                    return None;
                }
                segments.push(text);
            }
            Component::ParentDir | Component::RootDir | Component::Prefix(_) => return None,
        }
    }
    if segments.is_empty() || (segments.len() == 1 && segments[0] == DATA_ROOT) {
        return None;
    }
    Some(format!("/{}/images", segments.join("/")))
}

async fn serve_data_handler(
    State(seed_dirs): State<Vec<PathBuf>>,
    AxumPath(raw_path): AxumPath<String>,
) -> Response {
    serve_validated(&raw_path, |rel| {
        let mut candidates = vec![(PathBuf::from(DATA_ROOT), rel.to_path_buf())];
        if let Ok(image_rel) = rel.strip_prefix("images") {
            let image_rel = image_rel.to_path_buf();
            for seed_dir in &seed_dirs {
                candidates.push((seed_dir.join("images"), image_rel.clone()));
            }
        }
        candidates
    })
    .await
}

async fn serve_seed_image_handler(
    State(images_root): State<PathBuf>,
    AxumPath(raw_path): AxumPath<String>,
) -> Response {
    serve_validated(&raw_path, |rel| vec![(images_root, rel.to_path_buf())]).await
}

async fn serve_validated(
    raw_path: &str,
    candidates: impl FnOnce(&Path) -> Vec<(PathBuf, PathBuf)>,
) -> Response {
    let rel = match validate_relative_subpath(raw_path) {
        Ok(rel) => rel,
        Err(status) => return status.into_response(),
    };
    for (root, sub) in candidates(&rel) {
        match resolve_safe_file(&root, &sub).await {
            Ok(Some(file)) => return read_and_respond(&file).await,
            Ok(None) => {}
            Err(status) => return status.into_response(),
        }
    }
    StatusCode::NOT_FOUND.into_response()
}

fn validate_relative_subpath(raw_path: &str) -> Result<PathBuf, StatusCode> {
    if raw_path.is_empty() {
        return Err(StatusCode::NOT_FOUND);
    }
    if raw_path.starts_with('/') || raw_path.contains('\\') || raw_path.contains('\0') {
        return Err(StatusCode::BAD_REQUEST);
    }
    let mut clean = PathBuf::new();
    for segment in raw_path.split('/') {
        if segment.is_empty() || segment == "." || segment == ".." {
            return Err(StatusCode::BAD_REQUEST);
        }
        clean.push(segment);
    }
    if !clean
        .components()
        .all(|component| matches!(component, Component::Normal(_)))
    {
        return Err(StatusCode::BAD_REQUEST);
    }
    Ok(clean)
}

async fn resolve_safe_file(root: &Path, rel: &Path) -> Result<Option<PathBuf>, StatusCode> {
    let Ok(canonical_root) = tokio::fs::canonicalize(root).await else {
        return Ok(None);
    };
    let candidate = root.join(rel);
    match tokio::fs::canonicalize(&candidate).await {
        Ok(canonical_file) => {
            if !canonical_file.starts_with(&canonical_root) {
                return Err(StatusCode::FORBIDDEN);
            }
            let Ok(meta) = tokio::fs::metadata(&canonical_file).await else {
                return Ok(None);
            };
            if !meta.is_file() {
                return Ok(None);
            }
            Ok(Some(canonical_file))
        }
        Err(err) if err.kind() == std::io::ErrorKind::NotFound => Ok(None),
        Err(_) => Err(StatusCode::FORBIDDEN),
    }
}

async fn read_and_respond(path: &Path) -> Response {
    match tokio::fs::read(path).await {
        Ok(bytes) => (
            StatusCode::OK,
            [(header::CONTENT_TYPE, content_type_for(path))],
            bytes,
        )
            .into_response(),
        Err(_) => StatusCode::NOT_FOUND.into_response(),
    }
}

fn content_type_for(path: &Path) -> &'static str {
    match path
        .extension()
        .and_then(|ext| ext.to_str())
        .map(|ext| ext.to_ascii_lowercase())
        .as_deref()
    {
        Some("png") => "image/png",
        Some("jpg" | "jpeg") => "image/jpeg",
        Some("webp") => "image/webp",
        Some("gif") => "image/gif",
        Some("svg") => "image/svg+xml",
        Some("json") => "application/json",
        _ => "application/octet-stream",
    }
}
