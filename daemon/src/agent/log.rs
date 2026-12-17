use crate::project::CONTEXT_FOLDER;
use crate::utils::error::Result;
use crate::utils::fs::{if_present, write_json};
use serde::{Deserialize, Serialize};
use std::path::{Path, PathBuf};

/// Not runs.json, which the old app writes in a form of its own in the same projects.
const LOG_FILE: &str = "agents/run-log.json";

const KEPT_RUNS: usize = 200;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Outcome {
    Running,
    Ended,
    Failed,
    #[serde(rename = "timed out")]
    TimedOut,
    /// Its shell went with a daemon that stopped before it ended.
    Interrupted,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Run {
    pub agent: String,
    pub session: String,
    pub terminal_agent: String,
    pub model: Option<String>,
    pub started_at: u64, // Milliseconds since 1970.
    pub ended_at: Option<u64>,
    pub outcome: Outcome,
    pub error: Option<String>,
    pub note: Option<String>, // What the agent handed off as it ended the run.
    pub started_by: Option<String>, // The automation's step it is; None for a run by hand.
}

fn log_of(project: &Path) -> PathBuf {
    project.join(CONTEXT_FOLDER).join(LOG_FILE)
}

/// A project's runs, newest first, as they were logged.
pub fn read(project: &Path) -> Result<Vec<Run>> {
    match if_present(std::fs::read(log_of(project)))? {
        None => Ok(vec![]),
        Some(body) => Ok(serde_json::from_slice(&body)?),
    }
}

/// Logs a run in place of what was logged of it before, and lets the oldest past the limit go.
pub fn write(project: &Path, run: &Run) -> Result<()> {
    let mut runs = read(project)?;
    match runs.iter_mut().find(|one| one.session == run.session) {
        Some(logged) => *logged = run.clone(),
        None => runs.insert(0, run.clone()),
    }
    runs.truncate(KEPT_RUNS);
    write_json(&log_of(project), &runs)
}
