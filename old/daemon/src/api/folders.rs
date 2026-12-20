use crate::file::select_folder;
use crate::utils::error::{Error, Result};
use axum::Json;
use serde::Serialize;

#[derive(Serialize)]
pub struct Chosen {
    path: Option<String>, // None when the dialog was cancelled.
}

/// Asks the person for a folder, in the platform's own dialog.
pub async fn choose() -> Result<Json<Chosen>> {
    let start_in = std::env::var("HOME").unwrap_or_else(|_| "/".into());
    let path = tokio::task::spawn_blocking(move || select_folder(&start_in))
        .await
        .map_err(|e| Error::Io(std::io::Error::other(e)))??;
    Ok(Json(Chosen { path }))
}
