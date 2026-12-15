use super::terminals::{known_project, new_shell, Asked};
use super::{blocking, AppState};
use crate::agent::{command_for, list as agents_in, Agent, Run, TriggerHooks};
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
struct Listed {
    #[serde(flatten)]
    agent: Agent,
    notice: Option<String>, // Why nothing on GitHub starts it, though it can be run by hand.
}

#[derive(Serialize)]
pub struct Agents {
    agents: Vec<Listed>,
    runs: Vec<Run>, // Newest first.
}

pub async fn list(State(state): State<AppState>, Query(of): Query<Of>) -> Result<Json<Agents>> {
    blocking(move || {
        let project = known_project(&state.store.config(), &of.project)?;
        Ok(Json(Agents {
            agents: agents_in(project)?
                .into_iter()
                .map(|agent| Listed {
                    notice: state.triggers.notice(&of.project, &agent.name),
                    agent,
                })
                .collect(),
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

/// Runs an agent in a shell of its own, in the project's folder.
fn start(state: &AppState, project: &str, name: &str, started_by: Option<String>) -> Result<Run> {
    known_project(&state.store.config(), project)?;
    let mut filing = None;
    let run = state
        .runner
        .run(project, name, started_by.clone(), |agent, session| {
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
                .map(|line| command_for(&line, agent, started_by.as_deref(), env));
            filing = Some((new.token, new.card));
            Ok(new.opening)
        })?;
    if let Some((token, card)) = filing {
        state.broker.file(&token, &run.session, card.as_deref());
    }
    Ok(run)
}

/// Runs an agent by hand. Stopping one is ending its shell.
pub async fn run(State(state): State<AppState>, Json(body): Json<Start>) -> Result<Json<Run>> {
    blocking(move || start(&state, &body.project, &body.name, None).map(Json)).await
}

/// How what is opened on GitHub finds the open project and runs its agents.
pub fn trigger_hooks(state: AppState) -> TriggerHooks {
    let store = state.store.clone();
    TriggerHooks {
        open_project: Box::new(move || store.config().open_project),
        start: Box::new(move |project, name, started_by| {
            start(&state, project, name, Some(started_by)).map(|_| ())
        }),
    }
}
