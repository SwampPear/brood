use super::{blocking, AppState};
use crate::models::{Answer, Change, Decide, Generate, Settings};
use crate::utils::error::{Error, Result};
use axum::{extract::State, Json};
use serde::{de::DeserializeOwned, Serialize};
use serde_json::Value;
use std::collections::BTreeMap;

#[derive(Serialize)]
pub struct Decided {
    answers: BTreeMap<String, Answer>,
}

#[derive(Serialize)]
pub struct Generated {
    value: Value,
}

/// Reads what an extension asked, whose author is told what is wrong with it.
fn asked<Asked: DeserializeOwned>(method: &str, body: Value) -> Result<Asked> {
    serde_json::from_value(body)
        .map_err(|e| Error::Invalid(format!("{method} does not take this: {e}.")))
}

pub async fn settings(State(state): State<AppState>) -> Result<Json<Settings>> {
    blocking(move || state.models.settings().map(Json)).await
}

pub async fn change(
    State(state): State<AppState>,
    Json(body): Json<Change>,
) -> Result<Json<Settings>> {
    blocking(move || state.models.change(body).map(Json)).await
}

pub async fn decide(
    State(state): State<AppState>,
    Json(body): Json<Value>,
) -> Result<Json<Decided>> {
    let answers = state
        .models
        .decide(asked::<Decide>("decide", body)?)
        .await?;
    Ok(Json(Decided { answers }))
}

pub async fn generate(
    State(state): State<AppState>,
    Json(body): Json<Value>,
) -> Result<Json<Generated>> {
    let value = state
        .models
        .generate(asked::<Generate>("generate", body)?)
        .await?;
    Ok(Json(Generated { value }))
}
