use super::terminals::known_project;
use super::{blocking, AppState};
use crate::config::repo_key;
use crate::utils::error::Result;
use crate::worktree::{self, Branch};
use axum::{
    extract::{Query, State},
    http::StatusCode,
    Json,
};
use serde::{Deserialize, Serialize};

#[derive(Deserialize)]
pub struct Of {
    project: String, // Its folder, as in every request here.
    repo: String,
}

#[derive(Deserialize)]
pub struct Create {
    project: String,
    repo: String,
    name: String,
}

#[derive(Deserialize)]
pub struct Open {
    project: String,
    repo: String,
    branch: String,
}

#[derive(Deserialize)]
pub struct Remove {
    project: String,
    root: String,
}

/// The root a branch is checked out in.
#[derive(Serialize)]
pub struct CheckedOut {
    root: String,
}

/// A repo's checkouts, and then its local branches with none.
pub async fn list(
    State(state): State<AppState>,
    Query(of): Query<Of>,
) -> Result<Json<Vec<Branch>>> {
    blocking(move || {
        let config = state.store.config();
        let project = known_project(&config, &of.project)?;
        worktree::branches(project, &of.repo).map(Json)
    })
    .await
}

/// Makes a branch in a worktree of its own, cut from the repo's chosen default branch.
pub async fn create(
    State(state): State<AppState>,
    Json(body): Json<Create>,
) -> Result<Json<CheckedOut>> {
    blocking(move || {
        let config = state.store.config();
        let project = known_project(&config, &body.project)?;
        let chosen = config
            .repos
            .get(&repo_key(&body.project, &body.repo))
            .map(|repo| repo.default_branch.as_str())
            .filter(|branch| !branch.is_empty());
        let root = worktree::create(project, &body.repo, chosen, &body.name)?;
        Ok(Json(CheckedOut { root }))
    })
    .await
}

/// Answers where a branch is checked out, in a worktree made for it when it is nowhere yet.
pub async fn open(
    State(state): State<AppState>,
    Json(body): Json<Open>,
) -> Result<Json<CheckedOut>> {
    blocking(move || {
        let config = state.store.config();
        let project = known_project(&config, &body.project)?;
        let root = worktree::open(project, &body.repo, &body.branch)?;
        Ok(Json(CheckedOut { root }))
    })
    .await
}

/// Takes a worktree off disk and keeps its branch. The shells in it end only once git has let it go.
pub async fn remove(
    State(state): State<AppState>,
    Query(body): Query<Remove>,
) -> Result<StatusCode> {
    blocking(move || {
        let config = state.store.config();
        let project = known_project(&config, &body.project)?;
        let dir = worktree::remove(project, &body.root)?;
        state.shells.finish_in(&dir);
        Ok(StatusCode::NO_CONTENT)
    })
    .await
}
