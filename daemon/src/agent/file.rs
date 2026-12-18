use crate::terminal::agent_by_id;
use crate::utils::error::{Error, Result};
use crate::utils::{frontmatter, fs::read_markdown_files};
use serde::Serialize;
use std::path::Path;

pub const AGENTS_FOLDER: &str = "agents";

const TERMINAL_AGENT: &str = "terminalAgent";
const MODEL: &str = "model";
const TYPE: &str = "type";
const DECISION: &str = "decision";

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Agent {
    pub name: String,
    pub terminal_agent: String, // Empty for a decision.
    pub is_decision: bool, // Whether the decision model answers it, as a step of an automation, in place of a terminal agent.
    pub model: Option<String>, // As the terminal agent's --model takes it; None starts it on its own.
    #[serde(skip)]
    pub instructions: String,
    pub problem: Option<String>, // Why the file cannot run as it stands.
}

impl Agent {
    /// Why it is not run. Having no instructions is not a problem with the file, which is only not written yet.
    pub fn refusal(&self) -> Option<String> {
        let unwritten = || format!("{} has no instructions.", self.name);
        self.problem
            .clone()
            .or_else(|| self.instructions.is_empty().then(unwritten))
    }
}

fn problem_of(
    agent: &Agent,
    kind: Option<&String>,
    unknown_key: Option<&String>,
) -> Option<String> {
    if let Some(key) = unknown_key {
        return Some(format!("Its frontmatter has {key}, which brood does not know: an agent has a {TERMINAL_AGENT} and may have a {MODEL}, or else has {TYPE}: {DECISION}."));
    }
    if agent.is_decision {
        let is_run = !agent.terminal_agent.is_empty() || agent.model.is_some();
        return is_run.then(|| format!("It is a decision, which the decision model answers: take out its {TERMINAL_AGENT} and {MODEL}."));
    }
    if let Some(kind) = kind {
        return Some(format!(
            "Its type {kind:?} is not one brood knows: leave it out, or make it {DECISION}."
        ));
    }
    if agent_by_id(&agent.terminal_agent).is_none() {
        return Some(format!(
            "Its terminal agent {:?} is not one brood runs.",
            agent.terminal_agent
        ));
    }
    if let Some(model) = agent
        .model
        .as_ref()
        .filter(|m| m.contains(char::is_whitespace))
    {
        return Some(format!(
            "Its model {model:?} has a space in it: name one model."
        ));
    }
    None
}

pub fn parse(name: &str, text: &str) -> Agent {
    let Some((keys, body)) = frontmatter::read(text) else {
        return Agent {
            name: name.to_owned(),
            instructions: text.trim().to_owned(),
            problem: Some(format!(
                "It has no frontmatter: start it with --- lines naming its {TERMINAL_AGENT}."
            )),
            ..Agent::default()
        };
    };
    let filled = |key: &str| keys.get(key).filter(|value| !value.is_empty()).cloned();
    let mut agent = Agent {
        name: name.to_owned(),
        terminal_agent: keys.get(TERMINAL_AGENT).cloned().unwrap_or_default(),
        is_decision: keys.get(TYPE).is_some_and(|kind| kind == DECISION),
        model: filled(MODEL),
        instructions: body.trim().to_owned(),
        problem: None,
    };
    let unknown_key = keys
        .keys()
        .find(|key| ![TERMINAL_AGENT, MODEL, TYPE].contains(&key.as_str()));
    agent.problem = problem_of(&agent, filled(TYPE).as_ref(), unknown_key);
    agent
}

/// The project's agents by name: each markdown file in its agents folder or a folder in it.
pub fn list(project: &Path) -> Result<Vec<Agent>> {
    let files = read_markdown_files(&project.join(AGENTS_FOLDER))?;
    Ok(files.iter().map(|(name, text)| parse(name, text)).collect())
}

pub fn read(project: &Path, name: &str) -> Result<Agent> {
    list(project)?
        .into_iter()
        .find(|agent| agent.name == name)
        .ok_or_else(|| Error::NotFound(format!("There is no agent named {name}.")))
}
