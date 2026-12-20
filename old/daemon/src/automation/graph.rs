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
    /// A step no decision before it went on to, as with one after only such steps.
    #[serde(rename = "not chosen")]
    NotChosen,
    #[serde(untagged)]
    Ran(Outcome),
}

/// A step a decision went on to, and what of the notes the decision was handed it handed on.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Chosen {
    pub step: String,
    pub handed: Vec<Handoff>,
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
    pub note: Option<String>,       // What the steps after it are told.
    pub chose: Option<Vec<Chosen>>, // Those a decision went on to; None for any other step.
}

/// A step made ready to start: the agent or the automation it runs, and what that is told.
pub struct Start {
    pub step: String,
    pub runs: Kind,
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
            chose: None,
        }
    }

    /// Whether one that ended lets a step after it go on.
    fn goes_on_to(&self, next: &str) -> bool {
        let chose = self.chose.as_ref();
        chose.is_none_or(|chose| chose.iter().any(|one| one.step == next))
    }

    fn handed_to(&self, next: &str) -> Vec<Handoff> {
        if let Some(chose) = &self.chose {
            let chosen = chose.iter().find(|one| one.step == next);
            return chosen.map_or_else(Vec::new, |one| one.handed.clone());
        }
        let note = self.note.iter();
        note.map(|note| Handoff {
            step: self.node.clone(),
            note: note.clone(),
        })
        .collect()
    }

    pub fn is_over(&self) -> bool {
        use StepOutcome::{Pending, Ran};
        !matches!(self.outcome, Pending | Ran(Outcome::Running))
    }
}

/// Where a step stands given the nodes before it: a run is read as it is, so a node not in it counts as skipped.
fn standing(steps: &[StepRun], node: &Node) -> StepOutcome {
    use StepOutcome::{NotChosen, Pending, Ran, Skipped};
    let (mut is_waiting, mut is_chosen) = (false, node.after.is_empty());
    for after in &node.after {
        let Some(before) = step(steps, after) else {
            return Skipped;
        };
        match before.outcome {
            Ran(Outcome::Ended) => is_chosen |= before.goes_on_to(&node.name),
            NotChosen => {}
            Pending | Ran(Outcome::Running) => is_waiting = true,
            _ => return Skipped,
        }
    }
    if is_waiting {
        Pending
    } else if is_chosen {
        Ran(Outcome::Running)
    } else {
        NotChosen
    }
}

fn step<'a>(steps: &'a [StepRun], name: &str) -> Option<&'a StepRun> {
    steps.iter().find(|step| step.node == name)
}

fn cause_of(automation: &str, steps: &[StepRun], node: &Node) -> Cause {
    let before: Vec<&StepRun> = node
        .after
        .iter()
        .filter_map(|after| step(steps, after))
        .filter(|one| one.outcome == StepOutcome::Ran(Outcome::Ended) && one.goes_on_to(&node.name))
        .collect();
    let mut started_by = format!("{automation}, step {}", node.name);
    if !before.is_empty() {
        let names: Vec<&str> = before.iter().map(|one| one.node.as_str()).collect();
        started_by += &format!(", after {}", names.join(", "));
    }
    let mut handoffs: Vec<Handoff> = vec![];
    for handed in before.iter().flat_map(|one| one.handed_to(&node.name)) {
        // Two decisions can hand on the same note.
        if !handoffs.contains(&handed) {
            handoffs.push(handed);
        }
    }
    Cause {
        started_by: Some(started_by),
        handoffs,
    }
}

/// Moves each pending step as far as the nodes before it allow, and answers those made ready to start. A step is skipped as soon as a node before it did not end well. Otherwise it waits for them all, then starts if any went on to it, and is not chosen if none did.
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
                (_, StepOutcome::Skipped | StepOutcome::NotChosen) => is_settling = true,
                (Kind::Output, StepOutcome::Ran(_)) => {
                    let handed = cause_of(automation, steps, node).handoffs;
                    let notes: Vec<String> = handed.into_iter().map(|one| one.note).collect();
                    let step = &mut steps[index];
                    (step.started_at, step.ended_at) = (Some(now()), Some(now()));
                    step.outcome = StepOutcome::Ran(Outcome::Ended);
                    step.note = (!notes.is_empty()).then(|| notes.join("\n\n"));
                }
                (Kind::Agent(_) | Kind::Automation(_), StepOutcome::Ran(_)) => {
                    steps[index].started_at = Some(now());
                    ready.push(Start {
                        step: node.name.clone(),
                        runs: node.kind.clone(),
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
