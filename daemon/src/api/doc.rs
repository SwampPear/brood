use super::AppState;
use crate::file::{read_text, resolve, write_text};
use crate::project::{assert_project, roots};
use crate::utils::error::{Error, Result};
use axum::{
    extract::{Query, State},
    http::{header, StatusCode},
    response::{IntoResponse, Response},
    Json,
};
use serde::{Deserialize, Serialize};
use std::path::PathBuf;

#[derive(Deserialize)]
pub struct Place {
    root: String,
    path: String,
}

#[derive(Deserialize)]
pub struct Write {
    root: String,
    path: String,
    text: String,
}

#[derive(Serialize)]
pub struct Text {
    text: String,
}

/// The folder of one root of the open project.
fn dir_of(state: &AppState, root: &str) -> Result<PathBuf> {
    let project = state
        .store
        .config()
        .open_project
        .ok_or_else(|| Error::Invalid("No project is open.".into()))?;
    let project = PathBuf::from(project);
    assert_project(&project)?;
    roots(&project)?
        .into_iter()
        .find(|one| one.name == root)
        .map(|one| one.dir)
        .ok_or_else(|| Error::NotFound(format!("{root} is not a root of this project.")))
}

async fn blocking<T: Send + 'static>(
    work: impl FnOnce() -> Result<T> + Send + 'static,
) -> Result<T> {
    tokio::task::spawn_blocking(work)
        .await
        .map_err(|e| Error::Io(std::io::Error::other(e)))?
}

/// A file's text.
pub async fn read(State(state): State<AppState>, Query(place): Query<Place>) -> Result<Json<Text>> {
    let dir = dir_of(&state, &place.root)?;
    let text = blocking(move || read_text(&dir, &place.path)).await?;
    Ok(Json(Text { text }))
}

/// Replaces a file's text.
pub async fn write(State(state): State<AppState>, Json(body): Json<Write>) -> Result<StatusCode> {
    let dir = dir_of(&state, &body.root)?;
    blocking(move || write_text(&dir, &body.path, &body.text)).await?;
    Ok(StatusCode::NO_CONTENT)
}

fn image_type(path: &std::path::Path) -> Option<&'static str> {
    match path.extension()?.to_str()?.to_lowercase().as_str() {
        "png" => Some("image/png"),
        "jpg" | "jpeg" => Some("image/jpeg"),
        "gif" => Some("image/gif"),
        "webp" => Some("image/webp"),
        "avif" => Some("image/avif"),
        "bmp" => Some("image/bmp"),
        "svg" => Some("image/svg+xml"),
        _ => None,
    }
}

/// An image's bytes, for an `<img>`; a file that is not an image is refused.
pub async fn image(State(state): State<AppState>, Query(place): Query<Place>) -> Result<Response> {
    let dir = dir_of(&state, &place.root)?;
    let (kind, bytes) = blocking(move || {
        let file = resolve(&dir, &place.path)?;
        let kind = image_type(&file)
            .ok_or_else(|| Error::Invalid(format!("{} is not an image.", place.path)))?;
        Ok((kind, std::fs::read(file)?))
    })
    .await?;
    // An SVG can carry script; the sandbox keeps it inert if it is opened by itself.
    Ok((
        [
            (header::CONTENT_TYPE, kind),
            (header::CONTENT_SECURITY_POLICY, "sandbox"),
            (header::CACHE_CONTROL, "no-store"),
        ],
        bytes,
    )
        .into_response())
}
