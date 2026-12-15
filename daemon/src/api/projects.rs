use super::AppState;
use crate::config::Config;
use crate::project::{assert_name, assert_project, create_project, relocated};
use crate::utils::error::{Error, Result};
use axum::{
    extract::{Query, State},
    Json,
};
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

pub fn projects_of(config: &Config) -> Projects {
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
    open_folder(&state, folder)
}

/// Opens a project folder, first among the ones opened. A project that cannot be watched is not opened.
fn open_folder(state: &AppState, folder: &Path) -> Result<Json<Projects>> {
    assert_project(folder)?;
    let folder = folder.to_string_lossy().into_owned();
    state.watcher.follow(Some(Path::new(&folder)))?;
    let config = state.store.update(|config| {
        config.project_folders.retain(|one| one != &folder);
        config.project_folders.insert(0, folder.clone());
        config.open_project = Some(folder.clone());
        Ok(())
    })?;
    Ok(Json(projects_of(&config)))
}

#[derive(Deserialize)]
pub struct Create {
    name: String,
    parent: String,
}

/// Makes a project's folder in `parent`, with its .repos, and opens it. A folder already there is refused rather than adopted.
pub async fn create(
    State(state): State<AppState>,
    Json(body): Json<Create>,
) -> Result<Json<Projects>> {
    let parent = Path::new(&body.parent);
    if !parent.is_absolute() {
        return Err(Error::Invalid(
            "A project needs a location, written as an absolute path.".into(),
        ));
    }
    if !parent.is_dir() {
        return Err(Error::NotFound(format!(
            "There is no folder at {}.",
            body.parent
        )));
    }
    let folder = create_project(&std::fs::canonicalize(parent)?, &body.name)?;
    open_folder(&state, &folder)
}

#[derive(Deserialize)]
pub struct Rename {
    folder: String,
    name: String,
}

/// Renames a project's folder where it stands, and tells git where its worktrees went. A name whose folder is already there is refused, and a rename git cannot follow puts the folder back.
pub async fn rename(
    State(state): State<AppState>,
    Json(body): Json<Rename>,
) -> Result<Json<Projects>> {
    let name = body.name.trim();
    assert_name("project", name)?;
    let target = Path::new(&body.folder)
        .with_file_name(name)
        .to_string_lossy()
        .into_owned();
    let config = state.store.update(|config| {
        if !config.project_folders.contains(&body.folder) {
            return Err(Error::NotFound(format!(
                "There is no project at {}.",
                body.folder
            )));
        }
        let from = Path::new(&body.folder);
        let to = Path::new(&target);
        if to == from {
            return Ok(());
        }
        // A disk that ignores case answers for the folder itself under another spelling.
        let itself = std::fs::canonicalize(to)
            .is_ok_and(|there| std::fs::canonicalize(from).is_ok_and(|here| there == here));
        if to.exists() && !itself {
            return Err(Error::Taken(format!("{name} already exists.")));
        }
        let open = config.open_project.as_deref() == Some(body.folder.as_str());
        if open {
            state.watcher.follow(None)?;
        }
        let moved = std::fs::rename(from, to)
            .map_err(Error::from)
            .and_then(|()| {
                relocated(to).inspect_err(|_| {
                    let _ = std::fs::rename(to, from);
                })
            });
        let followed = match moved {
            Ok(()) if open => state.watcher.follow(Some(to)).inspect_err(|_| {
                let _ = std::fs::rename(to, from);
            }),
            other => other,
        };
        if let Err(refusal) = followed {
            if open {
                let _ = state.watcher.follow(Some(from));
            }
            return Err(refusal);
        }
        config.move_project_repos(&body.folder, &target);
        config.project_folders.retain(|one| one != &target);
        for folder in config.project_folders.iter_mut() {
            if *folder == body.folder {
                *folder = target.clone();
            }
        }
        if open {
            config.open_project = Some(target.clone());
        }
        Ok(())
    })?;
    state.shells.project_moved(&body.folder, &target);
    state.runner.project_moved(&body.folder, &target);
    state.automations.project_moved(&body.folder, &target);
    Ok(Json(projects_of(&config)))
}

#[derive(Deserialize)]
pub struct Forget {
    folder: String,
}

/// Deletes a project's folder with every repo in it, and forgets the project; one whose folder already went away outside the app is only forgotten. When it was the open project, the most recent one that still opens takes its place, or none does.
pub async fn delete(
    State(state): State<AppState>,
    Query(body): Query<Forget>,
) -> Result<Json<Projects>> {
    let config = state.store.update(|config| {
        if !config.project_folders.contains(&body.folder) {
            return Err(Error::NotFound(format!(
                "There is no project at {}.",
                body.folder
            )));
        }
        let folder = Path::new(&body.folder);
        let was_open = config.open_project.as_deref() == Some(body.folder.as_str());
        if was_open {
            state.watcher.follow(None)?;
        }
        state.automations.forget_project(&body.folder);
        state.runner.forget_project(&body.folder);
        state.shells.finish_project(&body.folder);
        let removed = match std::fs::metadata(folder) {
            Ok(_) if assert_project(folder).is_ok() => std::fs::remove_dir_all(folder),
            Ok(_) => Ok(()),
            Err(e) if e.kind() == std::io::ErrorKind::NotFound => Ok(()),
            Err(e) => Err(e),
        };
        if let Err(refusal) = removed {
            if was_open {
                let _ = state.watcher.follow(Some(folder));
            }
            return Err(refusal.into());
        }
        config.move_project_repos(&body.folder, "");
        config.project_folders.retain(|one| one != &body.folder);
        if was_open {
            config.open_project = None;
            for next in config.project_folders.clone() {
                let next_dir = Path::new(&next);
                if assert_project(next_dir).is_ok() && state.watcher.follow(Some(next_dir)).is_ok()
                {
                    config.open_project = Some(next);
                    break;
                }
            }
            if config.open_project.is_none() {
                state.watcher.follow(None)?;
            }
        }
        Ok(())
    })?;
    Ok(Json(projects_of(&config)))
}
