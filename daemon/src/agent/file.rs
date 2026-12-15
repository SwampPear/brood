use crate::terminal::agent_by_id;
use crate::utils::error::{Error, Result};
use crate::utils::{frontmatter, fs::if_present};
use serde::Serialize;
use std::path::Path;

pub const AGENTS_FOLDER: &str = "agents";

const TERMINAL_AGENT: &str = "terminalAgent";
const MODEL: &str = "model";
const ON_PULL_REQUEST: &str = "onPullRequest";
const ON_ISSUE: &str = "onIssue";

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Agent {
    pub name: String,
    pub terminal_agent: String,
    pub model: Option<String>, // As the terminal agent's --model takes it; None starts it on its own.
    pub on_pull_request: Option<String>, // The repo, as owner/name, in which a new one starts it.
    pub on_issue: Option<String>,
    #[serde(skip)]
    pub instructions: String,
    pub problem: Option<String>, // Why the file cannot run as it stands.
}

/// Whether this is a repo written as owner/name. It goes into a path GitHub is asked for, so nothing else is let through.
fn is_repo(text: &str) -> bool {
    let is_word = |word: &str, marks: &str| {
        let is_allowed = |one: char| one.is_ascii_alphanumeric() || marks.contains(one);
        !word.is_empty() && word.chars().all(is_allowed)
    };
    text.split_once('/').is_some_and(|(owner, name)| {
        is_word(owner, "-_") && is_word(name, "-_.") && ![".", ".."].contains(&name)
    })
}

fn problem_of(agent: &Agent, unknown_key: Option<&String>) -> Option<String> {
    if let Some(key) = unknown_key {
        return Some(format!("Its frontmatter has {key}, which brood does not know: an agent has a {TERMINAL_AGENT} and may have a {MODEL}, {ON_PULL_REQUEST} and {ON_ISSUE}."));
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
    for (key, repo) in [
        (ON_PULL_REQUEST, &agent.on_pull_request),
        (ON_ISSUE, &agent.on_issue),
    ] {
        if let Some(repo) = repo.as_ref().filter(|repo| !is_repo(repo)) {
            return Some(format!(
                "Its {key} {repo:?} is not a repo written as owner/name."
            ));
        }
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
        model: filled(MODEL),
        on_pull_request: filled(ON_PULL_REQUEST),
        on_issue: filled(ON_ISSUE),
        instructions: body.trim().to_owned(),
        problem: None,
    };
    let unknown_key = keys
        .keys()
        .find(|key| ![TERMINAL_AGENT, MODEL, ON_PULL_REQUEST, ON_ISSUE].contains(&key.as_str()));
    agent.problem = problem_of(&agent, unknown_key);
    agent
}

/// The project's agents by name: each markdown file directly in its agents folder.
pub fn list(project: &Path) -> Result<Vec<Agent>> {
    let Some(found) = if_present(std::fs::read_dir(project.join(AGENTS_FOLDER)))? else {
        return Ok(vec![]);
    };
    let mut agents = vec![];
    for item in found {
        let path = item?.path();
        let (Some(name), Some("md")) = (
            path.file_stem().and_then(|stem| stem.to_str()),
            path.extension().and_then(|extension| extension.to_str()),
        ) else {
            continue;
        };
        if name.starts_with('.') || !path.is_file() {
            continue;
        }
        let text = String::from_utf8_lossy(&std::fs::read(&path)?).into_owned();
        agents.push(parse(name, &text));
    }
    agents.sort_by(|a, b| a.name.cmp(&b.name));
    Ok(agents)
}

pub fn read(project: &Path, name: &str) -> Result<Agent> {
    list(project)?
        .into_iter()
        .find(|agent| agent.name == name)
        .ok_or_else(|| Error::NotFound(format!("There is no agent named {name}.")))
}
