use super::{blocking, content_type, AppState};
use crate::file::resolve;
use crate::utils::error::{Error, Result};
use axum::{
    extract::State,
    http::{header, Uri},
    response::{IntoResponse, Response},
};

const HOME_PAGE: &str = "index.html";
const HASHED_FILES: &str = "_next/static/"; // Next names these for what they hold.

/// One file of the built site; the site is a single page, so only `/` names one without its file name.
pub async fn file(State(state): State<AppState>, uri: Uri) -> Result<Response> {
    let dir = state
        .site_dir
        .ok_or_else(|| Error::NotFound("There is no such route.".into()))?;
    let path = match uri.path().trim_start_matches('/') {
        "" => HOME_PAGE.to_string(),
        path => path.to_string(),
    };
    let cache = if path.starts_with(HASHED_FILES) {
        "public, max-age=31536000, immutable"
    } else {
        "no-cache"
    };
    let (kind, bytes) = blocking(move || {
        let file = resolve(&dir, &path)?;
        Ok((content_type(&file), std::fs::read(file)?))
    })
    .await?;
    let headers = [
        (header::CONTENT_TYPE, kind),
        (header::CACHE_CONTROL, cache),
        (header::X_CONTENT_TYPE_OPTIONS, "nosniff"),
    ];
    Ok((headers, bytes).into_response())
}
