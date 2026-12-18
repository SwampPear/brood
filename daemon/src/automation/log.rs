use super::graph::{StepOutcome, StepRun};
use crate::agent::Outcome;
use crate::project::CONTEXT_FOLDER;
use crate::utils::error::Result;
use crate::utils::fs::{if_present, write_json};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::path::{Path, PathBuf};

/// Not runs.json, which the old app writes in a form of its own in the same projects.
const LOG_FILE: &str = "automations/run-log.json";

/// Of each automation, so a busy one does not push out the run another's schedule counts from.
const KEPT_RUNS: usize = 50;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Run {
    pub automation: String,
    pub id: String,
    pub started_at: u64, // Milliseconds since 1970.
    pub ended_at: Option<u64>,
    pub outcome: Outcome,
    pub started_by: Option<String>, // What was opened on GitHub; None for a run by hand or by a schedule.
    pub steps: Vec<StepRun>,        // One for each node, in the file's order.
}

impl Run {
    /// The run as a daemon that has stopped left it. When that daemon stopped is not known, so the run and the step it was in end at the last moment the log holds.
    pub fn interrupted(mut self) -> Run {
        let last_known = self
            .steps
            .iter()
            .flat_map(|step| [step.started_at, step.ended_at])
            .flatten()
            .fold(self.started_at, u64::max);
        self.outcome = Outcome::Interrupted;
        self.ended_at = self.ended_at.or(Some(last_known));
        for step in &mut self.steps {
            match step.outcome {
                StepOutcome::Pending => step.outcome = StepOutcome::Skipped,
                StepOutcome::Ran(Outcome::Running) => {
                    step.outcome = StepOutcome::Ran(Outcome::Interrupted);
                    step.ended_at = step.ended_at.or(Some(last_known));
                }
                _ => {}
            }
        }
        self
    }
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

/// Logs a run in place of what was logged of it before, and lets the oldest of an automation past the limit go.
pub fn write(project: &Path, run: &Run) -> Result<()> {
    let mut runs = read(project)?;
    match runs.iter_mut().find(|one| one.id == run.id) {
        Some(logged) => *logged = run.clone(),
        None => runs.insert(0, run.clone()),
    }
    let mut kept: HashMap<String, usize> = HashMap::new();
    runs.retain(|one| {
        let count = kept.entry(one.automation.clone()).or_default();
        *count += 1;
        *count <= KEPT_RUNS
    });
    write_json(&log_of(project), &runs)
}
