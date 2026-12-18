use super::file::{Kind, Node};
use super::graph::Chosen;
use crate::agent::{Agent, Handoff};
use crate::models::{self, Models, Question};
use crate::utils::error::{Error, Result};
use futures_util::{stream, StreamExt, TryStreamExt};
use regex::Regex;
use serde_json::json;
use std::collections::BTreeMap;

const SURE_FROM: f64 = 0.5;
const MOST_PARTS: usize = 60; // What follows these goes with the last of them.
const ASKED_AT_ONCE: usize = 8;

const QUESTION: &str = "for";

// A step's own choice starts with its number, so neither of these can be taken for one.
const EVERY_STEP: &str = "every step";
const NO_STEP: &str = "no step";

/// What a part of a note is for.
#[derive(Clone, Copy, PartialEq)]
enum For {
    Step(usize), // Its place among the options.
    Every,
    None,
}

/// A part of a note, as a blank line sets it apart, and the step that handed it off.
struct Part {
    number: usize, // Counted from 1 over every note.
    from: String,
    text: String,
}

fn parts_of(handoffs: &[Handoff]) -> Vec<Part> {
    let blank_line = Regex::new(r"\n[ \t\r]*\n\s*").expect("a pattern that reads");
    let mut parts: Vec<Part> = vec![];
    for Handoff { step, note } in handoffs {
        for (index, text) in blank_line.split(note.trim()).enumerate() {
            match parts.last_mut() {
                // The first of a note is always its own, so nothing is told as another step's.
                Some(last) if index > 0 && last.number >= MOST_PARTS => {
                    last.text += &format!("\n\n{text}");
                }
                last => {
                    let number = last.map_or(0, |last| last.number) + 1;
                    parts.push(Part {
                        number,
                        from: step.clone(),
                        text: text.to_owned(),
                    });
                }
            }
        }
    }
    parts
}

impl Decision {
    fn choice_of(&self, index: usize) -> String {
        format!("{}. {}", index + 1, self.options[index].step)
    }

    fn choices(&self) -> BTreeMap<String, String> {
        let mut choices: BTreeMap<String, String> = [
            (
                EVERY_STEP,
                "Context that every step needs, and not work for one step alone.",
            ),
            (NO_STEP, "Nothing that any step needs."),
        ]
        .map(|(choice, meaning)| (choice.to_owned(), meaning.to_owned()))
        .into();
        for (index, StepOption { step, runs }) in self.options.iter().enumerate() {
            let meaning = match runs {
                Runs::Agent { agent, instructions } => format!("The step {step:?}, which runs the agent {agent:?}. That agent's instructions: {instructions}"),
                Runs::Output => format!("The output {step:?}, where the run ends and hands what it is given back to the automation that runs this one."),
            };
            choices.insert(self.choice_of(index), meaning);
        }
        choices
    }

    /// Asks which step a part is for, or with no part which step the run goes on to. An answer the model is not sure of, or was not offered, counts as every step, and one it would not give is None.
    async fn ask(
        &self,
        models: &Models,
        choices: &BTreeMap<String, String>,
        part: Option<&Part>,
    ) -> Result<Option<For>> {
        let mut state = json!({"automation": self.automation, "step": self.step});
        let asked = match part {
            None => "Which step does the run go on to?".to_owned(),
            Some(Part { from, text, .. }) => {
                state["from"] = json!(from);
                state["part"] = json!(text);
                format!("Which step is this part of what the step {from:?} handed off for?")
            }
        };
        let question = Question::Choice {
            instructions: Some(format!("{}\n\n{asked}", self.instructions)),
            criteria: choices.clone(),
        };
        let asking = models::Decide {
            state,
            questions: [(QUESTION.to_owned(), question)].into(),
        };
        let answer = models.decide(asking).await?.remove(QUESTION);
        let Some(models::Answer::Choice {
            choice,
            probabilities,
        }) = answer
        else {
            return Ok(None);
        };
        if probabilities
            .get(&choice)
            .is_none_or(|one| *one < SURE_FROM)
        {
            return Ok(Some(For::Every));
        }
        Ok(Some(match choice.as_str() {
            NO_STEP => For::None,
            choice => (0..self.options.len())
                .find(|index| self.choice_of(*index) == choice)
                .map_or(For::Every, For::Step),
        }))
    }

    /// Splits what the step was handed among those after it: the run goes on to each step a part is for, handed its parts and those for every step. With no part for one step alone it goes on to every step if a part is for them all, and else to none.
    pub async fn decide(&self, models: &Models, handoffs: &[Handoff]) -> Result<Vec<Chosen>> {
        if self.options.is_empty() {
            return Ok(vec![]);
        }
        let parts = parts_of(handoffs);
        let asked_of: Vec<Option<&Part>> = match parts.as_slice() {
            [] => vec![None],
            parts => parts.iter().map(Some).collect(),
        };
        let choices = self.choices();
        // Collected first, since a closure over borrowed parts inside the stream does not stay Send.
        let asking: Vec<_> = asked_of
            .into_iter()
            .map(|part| self.ask(models, &choices, part))
            .collect();
        let answers: Vec<Option<For>> = stream::iter(asking)
            .buffered(ASKED_AT_ONCE)
            .try_collect()
            .await?;
        if answers.iter().all(Option::is_none) {
            return Err(Error::Invalid(
                "The decision model would not say which step the run goes on to.".into(),
            ));
        }
        let routes: Vec<For> = answers
            .into_iter()
            .map(|answer| answer.unwrap_or(For::Every))
            .collect();
        let is_split = routes.iter().any(|route| matches!(route, For::Step(_)));
        let chosen = |index: &usize| {
            routes.contains(&For::Step(*index)) || (!is_split && routes.contains(&For::Every))
        };
        Ok((0..self.options.len())
            .filter(chosen)
            .map(|index| {
                let mut handed: Vec<Handoff> = vec![];
                for (part, route) in parts.iter().zip(&routes) {
                    if ![For::Step(index), For::Every].contains(route) {
                        continue;
                    }
                    match handed.last_mut().filter(|last| last.step == part.from) {
                        Some(last) => last.note += &format!("\n\n{}", part.text),
                        None => handed.push(Handoff {
                            step: part.from.clone(),
                            note: part.text.clone(),
                        }),
                    }
                }
                Chosen {
                    step: self.options[index].step.clone(),
                    handed,
                }
            })
            .collect())
    }
}

/// What a node a decision can go on to does.
#[derive(Debug, Clone)]
pub enum Runs {
    Agent { agent: String, instructions: String }, // Its agent's.
    Output,
}

/// A node a decision can go on to, and what it does.
#[derive(Debug, Clone)]
pub struct StepOption {
    pub step: String,
    pub runs: Runs,
}

/// A step whose agent is a decision: the decision model chooses which of the steps after it, or the output after it, the run goes on to.
#[derive(Debug, Clone)]
pub struct Decision {
    pub automation: String,
    pub step: String,
    pub instructions: String,
    pub options: Vec<StepOption>, // In the file's order.
}

/// The decisions among an automation's nodes, as the project's agents stand.
pub fn decisions_of(automation: &str, nodes: &[Node], agents: &[Agent]) -> Vec<Decision> {
    let agent_of = |node: &Node| match &node.kind {
        Kind::Agent(name) => agents.iter().find(|agent| agent.name == *name),
        Kind::Trigger(_) | Kind::Automation(_) | Kind::Output => None,
    };
    let option_of = |node: &Node| {
        let runs = match node.kind {
            Kind::Output => Runs::Output,
            _ => {
                let agent = agent_of(node)?;
                Runs::Agent {
                    agent: agent.name.clone(),
                    instructions: agent.instructions.clone(),
                }
            }
        };
        Some(StepOption {
            step: node.name.clone(),
            runs,
        })
    };
    let deciding = |node: &Node| {
        let agent = agent_of(node).filter(|agent| agent.is_decision)?;
        let after = nodes.iter().filter(|one| one.after.contains(&node.name));
        Some(Decision {
            automation: automation.to_owned(),
            step: node.name.clone(),
            instructions: agent.instructions.clone(),
            options: after.filter_map(option_of).collect(),
        })
    };
    nodes.iter().filter_map(deciding).collect()
}
