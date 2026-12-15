use super::AppState;
use crate::file::{read_root, Entry};
use crate::project::{assert_project, roots};
use crate::utils::error::{Error, Result};
use axum::{extract::State, Json};
use serde::Serialize;
use std::path::PathBuf;

#[derive(Serialize)]
pub struct RootTree {
    root: String,
    label: String,
    branch: Option<String>,
    entries: Vec<Entry>,
}

#[derive(Serialize)]
pub struct Tree {
    project: Option<String>, // The project these roots were read from, so a page can drop an answer for one it has left.
    roots: Vec<RootTree>,
}

fn read_project(folder: &str) -> Result<Vec<RootTree>> {
    let project = PathBuf::from(folder);
    assert_project(&project)?;
    roots(&project)?
        .into_iter()
        .map(|root| {
            Ok(RootTree {
                entries: read_root(&root)?,
                root: root.name,
                label: root.label,
                branch: root.branch,
            })
        })
        .collect()
}

/// Every root of the open project, read whole.
pub async fn tree(State(state): State<AppState>) -> Result<Json<Tree>> {
    let Some(project) = state.store.config().open_project else {
        return Ok(Json(Tree {
            project: None,
            roots: vec![],
        }));
    };
    let folder = project.clone();
    let roots = tokio::task::spawn_blocking(move || read_project(&folder))
        .await
        .map_err(|e| Error::Io(std::io::Error::other(e)))??;
    Ok(Json(Tree {
        project: Some(project),
        roots,
    }))
}
