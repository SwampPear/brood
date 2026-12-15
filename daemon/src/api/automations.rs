use super::terminals::known_project;
use super::{agents, blocking, AppState};
use crate::automation::{list as automations_in, Automation, Run};
use crate::utils::error::Result;
use axum::{
    extract::{Query, State},
    Json,
};
use serde::{Deserialize, Serialize};
use std::sync::Arc;

#[derive(Deserialize)]
pub struct Of {
    project: String, // Its folder.
}

#[derive(Serialize)]
pub struct Automations {
    automations: Vec<Automation>,
    runs: Vec<Run>, // Newest first.
}

pub async fn list(
    State(state): State<AppState>,
    Query(of): Query<Of>,
) -> Result<Json<Automations>> {
    blocking(move || {
        let project = known_project(&state.store.config(), &of.project)?;
        Ok(Json(Automations {
            automations: automations_in(project)?,
            runs: state.automations.runs(&of.project)?,
        }))
    })
    .await
}

#[derive(Deserialize)]
pub struct Named {
    project: String,
    name: String,
}

/// Runs an automation by hand, from all of its triggers.
pub async fn run(State(state): State<AppState>, Json(body): Json<Named>) -> Result<Json<Run>> {
    blocking(move || {
        known_project(&state.store.config(), &body.project)?;
        let runner = state.automations.clone();
        let start_agent = Arc::new(move |project: &str, agent: &str, cause: &_| {
            agents::start(&state, project, agent, cause)
        });
        runner
            .run(&body.project, &body.name, None, start_agent)
            .map(Json)
    })
    .await
}

pub async fn stop(State(state): State<AppState>, Query(of): Query<Named>) -> Result<Json<()>> {
    state.automations.stop(&of.project, &of.name)?;
    Ok(Json(()))
}
