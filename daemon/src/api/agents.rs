use super::terminals::{known_project, new_shell, Asked};
use super::{blocking, AppState};
use crate::agent::{command_for, list as agents_in, Agent, Run};
use crate::utils::error::Result;
use axum::{
    extract::{Query, State},
    Json,
};
use serde::{Deserialize, Serialize};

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

/// Runs an agent in a shell of its own, in the project's folder. Stopping one is ending its shell.
pub async fn run(State(state): State<AppState>, Json(start): Json<Start>) -> Result<Json<Run>> {
    blocking(move || {
        known_project(&state.store.config(), &start.project)?;
        let mut filing = None;
        let run = state
            .runner
            .run(&start.project, &start.name, |agent, session| {
                let asked = Asked {
                    session: session.to_owned(),
                    project: start.project.clone(),
                    agent: Some(agent.terminal_agent.clone()),
                    ..Asked::default()
                };
                let mut new = new_shell(&state, &asked, true)?;
                new.opening.command = new
                    .opening
                    .command
                    .map(|line| command_for(&line, agent, &mut new.opening.env));
                filing = Some((new.token, new.card));
                Ok(new.opening)
            })?;
        if let Some((token, card)) = filing {
            state.broker.file(&token, &run.session, card.as_deref());
        }
        Ok(Json(run))
    })
    .await
}
