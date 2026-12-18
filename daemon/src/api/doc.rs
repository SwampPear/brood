use super::{blocking, AppState};
use crate::file::{
    create_folder, create_text, delete_file, delete_folder, move_file, read_text, resolve,
    write_text,
};
use crate::project::{assert_project, left_out_of, root_dir};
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

#[derive(Deserialize)]
pub struct Move {
    root: String,
    from: String,
    to: String,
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
    root_dir(&project, root)
}

/// A file's text.
pub async fn read(State(state): State<AppState>, Query(place): Query<Place>) -> Result<Json<Text>> {
    let text = blocking(move || read_text(&dir_of(&state, &place.root)?, &place.path)).await?;
    Ok(Json(Text { text }))
}

/// Replaces a file's text.
pub async fn write(State(state): State<AppState>, Json(body): Json<Write>) -> Result<StatusCode> {
    blocking(move || write_text(&dir_of(&state, &body.root)?, &body.path, &body.text)).await?;
    Ok(StatusCode::NO_CONTENT)
}

/// Makes a file; one already there is refused rather than written over.
pub async fn create(State(state): State<AppState>, Json(body): Json<Write>) -> Result<StatusCode> {
    blocking(move || create_text(&dir_of(&state, &body.root)?, &body.path, &body.text)).await?;
    Ok(StatusCode::NO_CONTENT)
}

/// Makes a folder; one already there is refused.
pub async fn create_folder_at(
    State(state): State<AppState>,
    Json(place): Json<Place>,
) -> Result<StatusCode> {
    blocking(move || create_folder(&dir_of(&state, &place.root)?, &place.path)).await?;
    Ok(StatusCode::NO_CONTENT)
}

/// Moves a file within its root, which is how one is renamed.
pub async fn relocate(State(state): State<AppState>, Json(body): Json<Move>) -> Result<StatusCode> {
    blocking(move || move_file(&dir_of(&state, &body.root)?, &body.from, &body.to)).await?;
    Ok(StatusCode::NO_CONTENT)
}

pub async fn delete(
    State(state): State<AppState>,
    Query(place): Query<Place>,
) -> Result<StatusCode> {
    blocking(move || delete_file(&dir_of(&state, &place.root)?, &place.path)).await?;
    Ok(StatusCode::NO_CONTENT)
}

/// Deletes a folder and everything in it; in the project's notes, the folders holding its repos and worktrees are refused.
pub async fn delete_folder_at(
    State(state): State<AppState>,
    Query(place): Query<Place>,
) -> Result<StatusCode> {
    blocking(move || {
        delete_folder(
            &dir_of(&state, &place.root)?,
            &place.path,
            left_out_of(&place.root),
        )
    })
    .await?;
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
    let (kind, bytes) = blocking(move || {
        let file = resolve(&dir_of(&state, &place.root)?, &place.path)?;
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
