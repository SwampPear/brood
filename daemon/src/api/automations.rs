use super::terminals::known_project;
use super::{agents, blocking, AppState};
use crate::automation::{
    list as automations_in, Automation, Firing, Run, StartAgent, TriggerHooks,
};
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
struct Listed {
    #[serde(flatten)]
    automation: Automation,
    notice: Option<String>, // Why nothing on GitHub starts it, though it can be run by hand.
}

#[derive(Serialize)]
pub struct Automations {
    automations: Vec<Listed>,
    runs: Vec<Run>, // Newest first.
}

pub async fn list(
    State(state): State<AppState>,
    Query(of): Query<Of>,
) -> Result<Json<Automations>> {
    blocking(move || {
        let project = known_project(&state.store.config(), &of.project)?;
        Ok(Json(Automations {
            automations: automations_in(project)?
                .into_iter()
                .map(|automation| Listed {
                    notice: state.triggers.notice(&of.project, &automation.name),
                    automation,
                })
                .collect(),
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

fn start(state: &AppState, project: &str, name: &str, fired: Option<Firing>) -> Result<Run> {
    known_project(&state.store.config(), project)?;
    let of_agents = state.clone();
    let start_agent: StartAgent =
        Arc::new(move |project, agent, cause| agents::start(&of_agents, project, agent, cause));
    state.automations.run(project, name, fired, start_agent)
}

/// Runs an automation by hand, from all of its triggers.
pub async fn run(State(state): State<AppState>, Json(body): Json<Named>) -> Result<Json<Run>> {
    blocking(move || start(&state, &body.project, &body.name, None).map(Json)).await
}

pub async fn stop(State(state): State<AppState>, Query(of): Query<Named>) -> Result<Json<()>> {
    state.automations.stop(&of.project, &of.name)?;
    Ok(Json(()))
}

/// How the triggers find the open project and run its automations.
pub fn trigger_hooks(state: AppState) -> TriggerHooks {
    let (store, automations) = (state.store.clone(), state.automations.clone());
    TriggerHooks {
        open_project: Box::new(move || store.config().open_project),
        runs: Box::new(move |project| automations.runs(project)),
        start: Box::new(move |project, name, fired| {
            start(&state, project, name, Some(fired)).map(|_| ())
        }),
    }
}
