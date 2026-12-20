use crate::agent::{self, Agent};
use crate::github::{is_repo, Opened};
use crate::utils::error::{Error, Result};
use crate::utils::{frontmatter, fs::read_markdown_files};
use serde::de::{Deserializer, Error as _, MapAccess, Visitor};
use serde::{Deserialize, Serialize};
use serde_saphyr::DuplicateKeyPolicy;
use std::collections::HashSet;
use std::fmt;
use std::path::Path;
use std::time::Duration;

pub const AUTOMATIONS_FOLDER: &str = "automations";

const SHORTEST_INTERVAL: Duration = Duration::from_secs(60);

/// What starts an automation, as its file writes it: `manual`, `input`, `{every: 1h}` or `{github: {on: issue, repo: owner/name}}`. An input starts it as a step of another automation, with what that step was handed.
#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Trigger {
    Manual,
    Input,
    Every(#[serde(deserialize_with = "interval")] Duration),
    GitHub { repo: String, on: Opened },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Kind {
    Trigger(Trigger),
    Agent(String),      // The agent the step runs, by name.
    Automation(String), // The automation the step runs from its input, by name.
    Output,             // Where what is handed back to an automation that runs this one comes out.
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Node {
    pub name: String,
    pub after: Vec<String>, // The nodes it waits for.
    pub kind: Kind,
}

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize)]
pub struct Automation {
    pub name: String,
    pub active: bool, // Whether its triggers start it; it can be run by hand either way.
    #[serde(skip)]
    pub nodes: Vec<Node>, // In the file's order.
    pub problem: Option<String>, // Why the file cannot run as it stands.
    #[serde(rename = "runsAsStep")]
    pub runs_as_step: bool, // Whether it has an input and an output, so another automation can run it as a step.
}

#[derive(Default, Deserialize)]
#[serde(deny_unknown_fields)]
struct WrittenNode {
    #[serde(default)]
    after: Vec<String>,
    trigger: Option<Trigger>,
    agent: Option<String>,
    automation: Option<String>,
    #[serde(default)]
    output: bool,
}

/// The nodes as they are written, in order, with a name written twice in it twice.
struct WrittenNodes(Vec<(String, WrittenNode)>);

#[derive(Default, Deserialize)]
struct Written {
    #[serde(default)]
    active: bool,
    nodes: Option<WrittenNodes>,
}

impl<'de> Deserialize<'de> for WrittenNodes {
    fn deserialize<D: Deserializer<'de>>(from: D) -> std::result::Result<Self, D::Error> {
        struct InOrder;

        impl<'de> Visitor<'de> for InOrder {
            type Value = WrittenNodes;

            fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
                f.write_str("a map of each node's name to what it is")
            }

            fn visit_map<A: MapAccess<'de>>(
                self,
                mut map: A,
            ) -> std::result::Result<WrittenNodes, A::Error> {
                let mut nodes = vec![];
                while let Some(name) = map.next_key::<String>()? {
                    let node: Option<WrittenNode> = map
                        .next_value()
                        .map_err(|e| A::Error::custom(format!("node {name:?}: {e}")))?;
                    nodes.push((name, node.unwrap_or_default()));
                }
                Ok(WrittenNodes(nodes))
            }
        }

        from.deserialize_map(InOrder)
    }
}

/// Reads a duration as Go writes one, such as 1h30m.
fn duration_of(text: &str) -> Option<Duration> {
    let mut rest = text;
    let mut seconds = 0.0;
    while !rest.is_empty() {
        let digits = rest.find(|one: char| !one.is_ascii_digit() && one != '.')?;
        let (amount, after) = rest.split_at(digits);
        let unit = after.chars().next()?;
        let unit_seconds = match unit {
            'h' => 3600.0,
            'm' => 60.0,
            's' => 1.0,
            _ => return None,
        };
        seconds += amount.parse::<f64>().ok()? * unit_seconds;
        rest = &after[1..];
    }
    Duration::try_from_secs_f64(seconds).ok()
}

fn interval<'de, D: Deserializer<'de>>(from: D) -> std::result::Result<Duration, D::Error> {
    let text = String::deserialize(from)?;
    duration_of(&text)
        .filter(|every| *every >= SHORTEST_INTERVAL)
        .ok_or_else(|| {
            D::Error::custom(format!(
                "every {text:?} is not a duration of a minute or more, such as 30m or 24h"
            ))
        })
}

fn node_of(name: String, written: WrittenNode) -> std::result::Result<Node, String> {
    let kind = match (
        written.trigger,
        written.agent,
        written.automation,
        written.output,
    ) {
        (Some(trigger), None, None, false) => Kind::Trigger(trigger),
        (None, Some(agent), None, false) if !agent.is_empty() => Kind::Agent(agent),
        (None, None, Some(automation), false) if !automation.is_empty() => {
            Kind::Automation(automation)
        }
        (None, None, None, true) => Kind::Output,
        _ => {
            return Err(format!(
                "The node {name:?} is not one thing: give it a trigger, an agent, an automation or output: true."
            ))
        }
    };
    if let Kind::Trigger(trigger) = &kind {
        if !written.after.is_empty() {
            return Err(format!("The trigger {name:?} comes after other nodes: a trigger starts an automation, so it comes after none."));
        }
        if let Trigger::GitHub { repo, .. } = trigger {
            if !is_repo(repo) {
                return Err(format!(
                    "The trigger {name:?} has {repo:?}, which is not a repo written as owner/name."
                ));
            }
        }
    }
    Ok(Node {
        name,
        after: written.after,
        kind,
    })
}

fn nodes_of(written: Vec<(String, WrittenNode)>) -> std::result::Result<Vec<Node>, String> {
    let nodes = written
        .into_iter()
        .map(|(name, node)| node_of(name, node))
        .collect::<std::result::Result<Vec<_>, _>>()?;
    let mut names = HashSet::new();
    for Node { name, .. } in &nodes {
        // A step is told those before it as a list with commas.
        if name.trim().is_empty() || name.contains(',') {
            return Err(format!("A node's name {name:?} is empty or holds a comma."));
        }
        if !names.insert(name) {
            return Err(format!("Two nodes are named {name:?}."));
        }
    }
    for node in &nodes {
        if let Some(unknown) = node.after.iter().find(|after| !names.contains(after)) {
            return Err(format!(
                "{:?} comes after {unknown:?}, which is no node of this automation.",
                node.name
            ));
        }
    }
    match loop_in(&nodes) {
        Some(names) => Err(format!(
            "Its nodes come after each other in a loop: {}.",
            names.join(" → ")
        )),
        None => Ok(nodes),
    }
}

/// A loop of nodes each coming after the next, the first one met.
fn loop_in(nodes: &[Node]) -> Option<Vec<&str>> {
    fn visit<'a>(
        name: &'a str,
        nodes: &'a [Node],
        path: &mut Vec<&'a str>,
        clear: &mut HashSet<&'a str>,
    ) -> Option<Vec<&'a str>> {
        if clear.contains(name) {
            return None;
        }
        if let Some(start) = path.iter().position(|one| *one == name) {
            return Some([&path[start..], &[name]].concat());
        }
        path.push(name);
        let node = nodes.iter().find(|node| node.name == name)?;
        for after in &node.after {
            if let Some(found) = visit(after, nodes, path, clear) {
                return Some(found);
            }
        }
        path.pop();
        clear.insert(name);
        None
    }
    let mut clear = HashSet::new();
    nodes
        .iter()
        .find_map(|node| visit(&node.name, nodes, &mut vec![], &mut clear))
}

/// Why a graph that reads cannot run in a project with these agents.
fn problem_among(agents: &[Agent], nodes: &[Node]) -> Option<String> {
    let is_decision = |node: &Node| match &node.kind {
        Kind::Agent(name) => agents
            .iter()
            .any(|agent| agent.name == *name && agent.is_decision),
        Kind::Trigger(_) | Kind::Automation(_) | Kind::Output => false,
    };
    for node in nodes.iter().filter(|node| is_decision(node)) {
        if let Some(nested) = nodes
            .iter()
            .find(|one| one.after.contains(&node.name) && matches!(one.kind, Kind::Automation(_)))
        {
            return Some(format!(
                "{:?} comes right after the decision {:?}: a decision goes on only to steps that run agents and to the output.",
                nested.name, node.name
            ));
        }
    }
    for node in nodes.iter().filter(|node| !is_decision(node)) {
        let followers: Vec<String> = nodes
            .iter()
            .filter(|one| one.after.contains(&node.name))
            .map(|one| format!("{:?}", one.name))
            .collect();
        if followers.len() > 1 {
            return Some(format!(
                "{:?} is followed by {}: only a step that runs a decision goes on to more than one node, so put one after it.",
                node.name,
                followers.join(" and ")
            ));
        }
    }
    nodes.iter().find_map(|node| {
        let Kind::Agent(name) = &node.kind else {
            return None;
        };
        let step = &node.name;
        let Some(agent) = agents.iter().find(|agent| &agent.name == name) else {
            return Some(format!(
                "Its step {step:?} runs {name:?}, and the project has no agent of that name."
            ));
        };
        let problem = agent.refusal()?;
        Some(format!(
            "Its step {step:?} runs {name:?}, which cannot run. {problem}"
        ))
    })
}

/// The nodes that come after a node, and those after them.
fn reached_from<'a>(nodes: &'a [Node], start: &'a str) -> HashSet<&'a str> {
    let mut reached = HashSet::from([start]);
    let mut is_growing = true;
    while is_growing {
        is_growing = false;
        for node in nodes {
            if !reached.contains(node.name.as_str())
                && node
                    .after
                    .iter()
                    .any(|after| reached.contains(after.as_str()))
            {
                reached.insert(&node.name);
                is_growing = true;
            }
        }
    }
    reached
}

/// Why an automation's input and output do not make one way through it: one of each, the output reached from the input, and nothing after the output.
fn ends_problem(nodes: &[Node]) -> Option<String> {
    let input = nodes
        .iter()
        .filter(|node| node.kind == Kind::Trigger(Trigger::Input));
    let output = nodes.iter().filter(|node| node.kind == Kind::Output);
    let (inputs, outputs): (Vec<&Node>, Vec<&Node>) = (input.collect(), output.collect());
    match (inputs.as_slice(), outputs.as_slice()) {
        ([], []) => None,
        ([_, _, ..], _) => {
            Some("It has more than one input: what it is handed comes in at one.".into())
        }
        (_, [_, _, ..]) => {
            Some("It has more than one output: what it hands back goes out at one.".into())
        }
        ([_], []) => Some("It has an input and no output: add one for what it hands back.".into()),
        ([], [_]) => Some("It has an output and no input: add one for what it is handed.".into()),
        ([input], [output]) => {
            if let Some(after) = nodes.iter().find(|node| node.after.contains(&output.name)) {
                return Some(format!(
                    "{:?} comes after the output {:?}: the output is where a run ends.",
                    after.name, output.name
                ));
            }
            (!reached_from(nodes, &input.name).contains(output.name.as_str())).then(|| {
                format!(
                    "Its output {:?} is not reached from its input {:?}: join them with steps.",
                    output.name, input.name
                )
            })
        }
    }
}

/// An automation as its file has it and the project's agents stand.
pub fn parse(name: &str, text: &str, agents: &[Agent]) -> Automation {
    let mut automation = Automation {
        name: name.to_owned(),
        ..Automation::default()
    };
    let Some((written, _)) = frontmatter::split(text) else {
        automation.problem =
            Some("It has no frontmatter: start it with --- lines holding its nodes.".into());
        return automation;
    };
    let options = serde_saphyr::options! {
        with_snippet: false,
        duplicate_keys: DuplicateKeyPolicy::LastWins, // Which leaves both to be seen here.
    };
    // Under its first line again, so a line number in a refusal is the file's.
    let yaml = format!("---\n{written}");
    let nodes = match serde_saphyr::from_str_with_options::<Option<Written>>(&yaml, options) {
        Err(refusal) => Err(format!("Its frontmatter does not read: {refusal}.")),
        Ok(written) => {
            let written = written.unwrap_or_default();
            automation.active = written.active;
            nodes_of(written.nodes.map_or_else(Vec::new, |nodes| nodes.0))
        }
    };
    match nodes {
        Err(problem) => automation.problem = Some(problem),
        Ok(nodes) => {
            automation.problem = problem_among(agents, &nodes).or_else(|| ends_problem(&nodes));
            automation.runs_as_step =
                automation.problem.is_none() && nodes.iter().any(|node| node.kind == Kind::Output);
            automation.nodes = nodes;
        }
    }
    automation
}

/// The automations an automation runs as steps, by name.
fn nested(automation: &Automation) -> impl Iterator<Item = &String> {
    automation.nodes.iter().filter_map(|node| match &node.kind {
        Kind::Automation(name) => Some(name),
        _ => None,
    })
}

/// A way back to `start` through the automations `from` runs as steps, the first one met.
fn way_back<'a>(
    automations: &'a [Automation],
    start: &str,
    from: &'a str,
    path: &mut Vec<&'a str>,
) -> Option<Vec<&'a str>> {
    if path.contains(&from) {
        return None;
    }
    path.push(from);
    let automation = automations.iter().find(|one| one.name == from)?;
    for name in nested(automation) {
        if name == start {
            return Some([path.as_slice(), &[name.as_str()]].concat());
        }
        if let Some(found) = way_back(automations, start, name, path) {
            return Some(found);
        }
    }
    path.pop();
    None
}

/// Why an automation cannot run the automations it has as steps, among the project's.
fn nested_problem(automations: &[Automation], automation: &Automation) -> Option<String> {
    for node in &automation.nodes {
        let Kind::Automation(name) = &node.kind else {
            continue;
        };
        let step = &node.name;
        let Some(nested) = automations.iter().find(|one| &one.name == name) else {
            return Some(format!(
                "Its step {step:?} runs {name:?}, and the project has no automation of that name."
            ));
        };
        if !nested.runs_as_step {
            return Some(format!(
                "Its step {step:?} runs {name:?}, which has no input and output to run as a step by."
            ));
        }
    }
    let way = way_back(automations, &automation.name, &automation.name, &mut vec![])?;
    Some(format!("It runs itself: {}.", way.join(" → ")))
}

/// The project's automations by name: each markdown file in its automations folder or a folder in it.
pub fn list(project: &Path) -> Result<Vec<Automation>> {
    let agents = agent::list(project)?;
    let files = read_markdown_files(&project.join(AUTOMATIONS_FOLDER))?;
    let mut automations: Vec<Automation> = files
        .iter()
        .map(|(name, text)| parse(name, text, &agents))
        .collect();
    // Until none is left, since one that cannot run makes those that run it unable to as well.
    loop {
        let problems: Vec<Option<String>> = automations
            .iter()
            .map(|automation| {
                automation
                    .problem
                    .is_none()
                    .then(|| nested_problem(&automations, automation))
                    .flatten()
            })
            .collect();
        if problems.iter().all(Option::is_none) {
            return Ok(automations);
        }
        for (automation, problem) in automations.iter_mut().zip(problems) {
            if problem.is_some() {
                automation.problem = problem;
                automation.runs_as_step = false;
            }
        }
    }
}

pub fn read(project: &Path, name: &str) -> Result<Automation> {
    list(project)?
        .into_iter()
        .find(|automation| automation.name == name)
        .ok_or_else(|| Error::NotFound(format!("There is no automation named {name}.")))
}
