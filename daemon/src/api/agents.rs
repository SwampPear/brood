use super::terminals::{known_project, new_shell, Asked};
use super::{blocking, AppState};
use crate::agent::{command_for, list as agents_in, Agent, Cause, Run};
use crate::utils::error::Result;
use axum::{
    extract::{Query, State},
    Json,
};
use serde::{Deserialize, Serialize};
use tokio::sync::oneshot;

#[derive(Deserialize)]
pub struct Of {
    project: String, // Its folder.
}

#[derive(Serialize)]
pub struct Agents {
    agents: Vec<Agent>,
    runs: Vec<Run>, // Newest first.
}

pub async fn list(State(state): State<AppState>, Query(of): Query<Of>) -> Result<Json<Agents>> {
    blocking(move || {
        let project = known_project(&state.store.config(), &of.project)?;
        Ok(Json(Agents {
            agents: agents_in(project)?,
            runs: state.runner.runs(&of.project)?,
        }))
    })
    .await
}

#[derive(Deserialize)]
pub struct Start {
    project: String,
    name: String,
}

/// Runs an agent in a shell of its own, in the project's folder, and answers what will say how the run ended.
pub fn start(
    state: &AppState,
    project: &str,
    name: &str,
    cause: &Cause,
) -> Result<(Run, oneshot::Receiver<Run>)> {
    known_project(&state.store.config(), project)?;
    let mut filing = None;
    let (run, ended) =
        state
            .runner
            .run(project, name, cause.started_by.clone(), |agent, session| {
                let asked = Asked {
                    session: session.to_owned(),
                    project: project.to_owned(),
                    agent: Some(agent.terminal_agent.clone()),
                    ..Asked::default()
                };
                let mut new = new_shell(state, &asked, true)?;
                let env = &mut new.opening.env;
                new.opening.command = new
                    .opening
                    .command
                    .map(|line| command_for(&line, agent, cause, env));
                filing = Some((new.token, new.card));
                Ok(new.opening)
            })?;
    if let Some((token, card)) = filing {
        state.broker.file(&token, &run.session, card.as_deref());
    }
    Ok((run, ended))
}

/// Runs an agent by hand. Stopping one is ending its shell.
pub async fn run(State(state): State<AppState>, Json(body): Json<Start>) -> Result<Json<Run>> {
    blocking(move || {
        let (run, _) = start(&state, &body.project, &body.name, &Cause::default())?;
        Ok(Json(run))
    })
    .await
}
