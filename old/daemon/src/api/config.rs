use super::AppState;
use crate::config::Config;
use axum::{extract::State, Json};

pub async fn config(State(state): State<AppState>) -> Json<Config> {
    Json(state.store.config())
}
