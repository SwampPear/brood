use super::{blocking, AppState};
use crate::extension::{read_extensions, Extension, SDK};
use crate::file::resolve;
use crate::utils::error::{Error, Result};
use axum::{
    extract::{Path, State},
    http::header,
    response::{IntoResponse, Response},
    Json,
};

/// The extensions brood ships with; none when the daemon was not told where they are.
pub async fn list(State(state): State<AppState>) -> Result<Json<Vec<Extension>>> {
    Ok(Json(match state.extensions_dir {
        Some(dir) => blocking(move || read_extensions(&dir)).await?,
        None => vec![],
    }))
}

/// Answers a page in a sandboxed frame. Its origin is `null`, so a module is loaded only if `null` is allowed; the files are brood's own and hold nothing private.
fn sandboxed(content_type: &'static str, body: impl IntoResponse) -> Response {
    (
        [
            (header::CONTENT_TYPE, content_type),
            (header::CONTENT_SECURITY_POLICY, "sandbox allow-scripts"),
            (header::ACCESS_CONTROL_ALLOW_ORIGIN, "null"),
            (header::X_CONTENT_TYPE_OPTIONS, "nosniff"),
            (header::CACHE_CONTROL, "no-cache"),
        ],
        body,
    )
        .into_response()
}

pub async fn sdk() -> Response {
    sandboxed("text/javascript; charset=utf-8", SDK)
}

fn content_type(path: &std::path::Path) -> &'static str {
    match path.extension().and_then(|extension| extension.to_str()) {
        Some("html") => "text/html; charset=utf-8",
        Some("js") => "text/javascript; charset=utf-8",
        Some("css") => "text/css; charset=utf-8",
        Some("json") => "application/json",
        _ => "application/octet-stream",
    }
}

/// One file of an extension, its path starting with the extension's name.
pub async fn file(State(state): State<AppState>, Path(path): Path<String>) -> Result<Response> {
    let dir = state
        .extensions_dir
        .ok_or_else(|| Error::NotFound("There are no extensions.".into()))?;
    let (kind, bytes) = blocking(move || {
        let file = resolve(&dir, &path)?;
        Ok((content_type(&file), std::fs::read(file)?))
    })
    .await?;
    Ok(sandboxed(kind, bytes))
}
