use super::terminals::known_project;
use super::AppState;
use crate::agent::Run;
use crate::inbox::Question;
use crate::utils::error::{Error, Result};
use axum::{
    extract::{Query, State},
    Json,
};
use serde::{Deserialize, Serialize};
use serde_json::{json, Value};

#[derive(Deserialize)]
pub struct Of {
    project: String, // Its folder.
}

/// What waits on the person in a project: the questions they were asked, then the runs whose terminal needs them, each oldest first.
#[derive(Serialize)]
pub struct Waiting {
    questions: Vec<Question>,
    stuck: Vec<Run>,
}

pub async fn list(State(state): State<AppState>, Query(of): Query<Of>) -> Result<Json<Waiting>> {
    known_project(&state.store.config(), &of.project)?;
    let mut questions = state.inbox.open();
    questions.retain(|one| state.shells.project_of(&one.session).as_ref() == Some(&of.project));
    Ok(Json(Waiting {
        questions,
        stuck: state.runner.stuck(&of.project),
    }))
}

#[derive(Deserialize)]
pub struct Answer {
    id: String,
    answer: String,
}

/// Sends the person's answer to the agent that asked, as mail.
pub async fn answer(
    State(state): State<AppState>,
    Json(body): Json<Answer>,
) -> Result<Json<Value>> {
    let answer = body.answer.trim();
    if answer.is_empty() {
        return Err(Error::Invalid("An answer needs to say something.".into()));
    }
    state.inbox.settle(&body.id, |question| {
        state.broker.tell(&question.session, answer)
    })?;
    Ok(Json(json!({ "ok": true })))
}

#[derive(Deserialize)]
pub struct Dismiss {
    id: String,
}

/// Takes a question out of the inbox unanswered, as one answered in the terminal itself.
pub async fn dismiss(
    State(state): State<AppState>,
    Query(body): Query<Dismiss>,
) -> Result<Json<Value>> {
    state.inbox.settle(&body.id, |_| Ok(()))?;
    Ok(Json(json!({ "ok": true })))
}
