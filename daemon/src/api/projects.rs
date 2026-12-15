use super::AppState;
use crate::config::Config;
use crate::project::assert_project;
use crate::utils::error::{Error, Result};
use axum::{extract::State, Json};
use serde::{Deserialize, Serialize};
use std::path::Path;

#[derive(Serialize)]
pub struct ProjectSummary {
    name: String,
    folder: String, // Its identity: two projects can share a name.
}

#[derive(Serialize)]
pub struct Projects {
    open: Option<String>,
    projects: Vec<ProjectSummary>,
}

fn projects_of(config: &Config) -> Projects {
    Projects {
        open: config.open_project.clone(),
        projects: config
            .project_folders
            .iter()
            .map(|folder| ProjectSummary {
                name: Path::new(folder).file_name().map_or_else(
                    || folder.clone(),
                    |name| name.to_string_lossy().into_owned(),
                ),
                folder: folder.clone(),
            })
            .collect(),
    }
}

pub async fn list(State(state): State<AppState>) -> Json<Projects> {
    Json(projects_of(&state.store.config()))
}

#[derive(Deserialize)]
pub struct Open {
    folder: String,
}

/// Opens a project folder, first among the ones opened.
pub async fn open(State(state): State<AppState>, Json(body): Json<Open>) -> Result<Json<Projects>> {
    let folder = Path::new(&body.folder);
    if !folder.is_absolute() {
        return Err(Error::Invalid(format!(
            "{} is not an absolute path.",
            body.folder
        )));
    }
    assert_project(folder)?;
    state.watcher.follow(Some(folder))?;
    let config = state.store.update(|config| {
        config.project_folders.retain(|one| one != &body.folder);
        config.project_folders.insert(0, body.folder.clone());
        config.open_project = Some(body.folder.clone());
        Ok(())
    })?;
    Ok(Json(projects_of(&config)))
}
