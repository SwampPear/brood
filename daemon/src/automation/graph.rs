use super::file::{Kind, Node};
use crate::agent::{Cause, Handoff, Outcome};
use crate::utils::time::now;
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum StepOutcome {
    /// It waits on the nodes it comes after.
    Pending,
    /// A trigger that did not fire, or a step after a node that did not end well.
    Skipped,
    #[serde(untagged)]
    Ran(Outcome),
}

/// How far a run has come with one node of its automation.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct StepRun {
    pub node: String,
    pub session: Option<String>, // Its agent's, once that has started.
    pub started_at: Option<u64>, // Milliseconds since 1970.
    pub ended_at: Option<u64>,
    pub outcome: StepOutcome,
    pub error: Option<String>,
    pub note: Option<String>, // What the steps after it are told.
}

/// A step made ready to start: the agent it runs, and what that is told.
pub struct Start {
    pub step: String,
    pub agent: String,
    pub cause: Cause,
}

impl StepRun {
    pub fn new(node: &str, outcome: StepOutcome) -> StepRun {
        StepRun {
            node: node.to_owned(),
            session: None,
            started_at: None,
            ended_at: None,
            outcome,
            error: None,
            note: None,
        }
    }

    pub fn is_over(&self) -> bool {
        use StepOutcome::{Pending, Ran};
        !matches!(self.outcome, Pending | Ran(Outcome::Running))
    }
}

/// Where a step stands given the nodes before it: a run is read as it is, so a node not in it counts as skipped.
fn standing(steps: &[StepRun], node: &Node) -> StepOutcome {
    use StepOutcome::{Pending, Ran, Skipped};
    let before: Vec<StepOutcome> = node
        .after
        .iter()
        .map(|after| step(steps, after).map_or(Skipped, |one| one.outcome))
        .collect();
    let is_going = |one: &StepOutcome| matches!(one, Pending | Ran(Outcome::Running));
    if before
        .iter()
        .any(|one| !is_going(one) && *one != Ran(Outcome::Ended))
    {
        Skipped
    } else if before.iter().any(is_going) {
        Pending
    } else {
        Ran(Outcome::Running)
    }
}

fn step<'a>(steps: &'a [StepRun], name: &str) -> Option<&'a StepRun> {
    steps.iter().find(|step| step.node == name)
}

fn cause_of(automation: &str, steps: &[StepRun], node: &Node) -> Cause {
    let mut started_by = format!("{automation}, step {}", node.name);
    if !node.after.is_empty() {
        started_by += &format!(", after {}", node.after.join(", "));
    }
    let handed_off = |after: &String| {
        Some(Handoff {
            step: after.clone(),
            note: step(steps, after)?.note.clone()?,
        })
    };
    Cause {
        started_by: Some(started_by),
        handoffs: node.after.iter().filter_map(handed_off).collect(),
    }
}

/// Moves each pending step as far as the nodes before it allow, and answers those made ready to start. A step starts once every node before it has ended, and is skipped as soon as one of them cannot.
pub fn settle(automation: &str, nodes: &[Node], steps: &mut [StepRun]) -> Vec<Start> {
    let mut ready = vec![];
    let mut is_settling = true;
    while is_settling {
        is_settling = false;
        for node in nodes {
            let Some(index) = steps.iter().position(|step| step.node == node.name) else {
                continue;
            };
            if steps[index].outcome != StepOutcome::Pending {
                continue;
            }
            let outcome = standing(steps, node);
            steps[index].outcome = outcome;
            match (&node.kind, outcome) {
                (_, StepOutcome::Skipped) => is_settling = true,
                (Kind::Agent(agent), StepOutcome::Ran(_)) => {
                    steps[index].started_at = Some(now());
                    ready.push(Start {
                        step: node.name.clone(),
                        agent: agent.clone(),
                        cause: cause_of(automation, steps, node),
                    });
                }
                _ => {}
            }
        }
    }
    ready
}

/// How a run whose steps are all over went.
pub fn outcome_of(steps: &[StepRun]) -> Outcome {
    let has = |outcome| {
        steps
            .iter()
            .any(|step| step.outcome == StepOutcome::Ran(outcome))
    };
    if has(Outcome::Interrupted) {
        Outcome::Interrupted
    } else if has(Outcome::Failed) || has(Outcome::TimedOut) {
        Outcome::Failed
    } else {
        Outcome::Ended
    }
}
