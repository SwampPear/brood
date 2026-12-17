use super::terminals::known_project;
use super::{blocking, AppState};
use crate::project::{repo_root, start_repo, RepoStart};
use crate::utils::error::Result;
use axum::{extract::State, Json};
use serde::{Deserialize, Serialize};

#[derive(Deserialize)]
#[serde(rename_all = "lowercase")]
enum Git {
    None,
    Local,
    Remote,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Create {
    project: String,
    name: String,
    git: Git,
    #[serde(default)]
    remote_url: String,
}

#[derive(Serialize)]
pub struct Made {
    root: String,
}

/// Makes a repo in the project: a plain folder, a new repository, or a clone of a remote.
pub async fn create(State(state): State<AppState>, Json(body): Json<Create>) -> Result<Json<Made>> {
    blocking(move || {
        let config = state.store.config();
        let project = known_project(&config, &body.project)?;
        let remote_url = body.remote_url.trim();
        let start = match body.git {
            Git::None => RepoStart::Plain,
            Git::Local => RepoStart::Local,
            Git::Remote => RepoStart::Remote(remote_url),
        };
        start_repo(project, &body.name, &start)?;
        Ok(Json(Made {
            root: repo_root(&body.name),
        }))
    })
    .await
}
