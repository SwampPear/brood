use super::call::Role;
use super::Models;
use crate::utils::error::{Error, Result};
use serde::{Deserialize, Serialize};
use serde_json::{json, Value};
use std::collections::BTreeMap;
use std::time::Duration;

/// Above this the decision model reads in a slower, less accurate mode.
pub const MOST_STATE_BYTES: usize = 32_000;
pub const MOST_CHOICES: usize = 255;

const TIME_LIMIT: Duration = Duration::from_secs(20);

#[derive(Deserialize)]
struct Answered {
    answers: BTreeMap<String, Value>,
}

/// An answer as the model writes it. It calls a yes-or-no question a noul, and answers it with the probability of yes.
#[derive(Deserialize)]
#[serde(tag = "type", rename_all = "lowercase")]
enum Wire {
    Noul {
        noul: f64,
    },
    Choice {
        choice: String,
        #[serde(default)]
        probabilities: BTreeMap<String, f64>,
    },
    Score {
        score: f64,
        #[serde(default)]
        probabilities: BTreeMap<String, f64>,
    },
}

impl Question {
    fn check(&self, name: &str) -> Result<()> {
        let wrong = match self {
            Question::Boolean {
                instructions: None,
                criteria: None,
            } => "a boolean, and needs instructions or criteria".to_owned(),
            Question::Choice { criteria, .. } if criteria.is_empty() => {
                "a choice, and offers nothing to choose".to_owned()
            }
            Question::Choice { criteria, .. } if criteria.len() > MOST_CHOICES => {
                format!(
                    "a choice of {}, and a decision model takes at most {MOST_CHOICES}",
                    criteria.len()
                )
            }
            Question::Score { criteria, .. } if criteria.is_empty() => {
                "a score, and has no levels".to_owned()
            }
            _ => return Ok(()),
        };
        Err(Error::Invalid(format!("The question {name:?} is {wrong}.")))
    }

    /// An answer missing, of another kind or to something not offered counts as a refusal.
    fn answer(&self, answered: Option<Value>) -> Answer {
        match (
            self,
            answered.and_then(|one| serde_json::from_value(one).ok()),
        ) {
            (Question::Boolean { .. }, Some(Wire::Noul { noul })) => {
                Answer::Boolean { probability: noul }
            }
            (
                Question::Choice { criteria, .. },
                Some(Wire::Choice {
                    choice,
                    probabilities,
                }),
            ) if criteria.contains_key(&choice) => Answer::Choice {
                choice,
                probabilities,
            },
            (
                Question::Score { .. },
                Some(Wire::Score {
                    score,
                    probabilities,
                }),
            ) => Answer::Score {
                score,
                probabilities,
            },
            _ => Answer::Refusal,
        }
    }
}

/// What says yes and what says no, either of which may be left out.
#[derive(Debug, Clone, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct BooleanCriteria {
    #[serde(rename = "true", skip_serializing_if = "Option::is_none")]
    pub yes: Option<String>,
    #[serde(rename = "false", skip_serializing_if = "Option::is_none")]
    pub no: Option<String>,
}

/// One typed question, in the AI SDK's shapes, which are the model's own but for a boolean's name.
#[derive(Debug, Clone, Deserialize, Serialize)]
#[serde(tag = "type", rename_all = "lowercase")]
pub enum Question {
    #[serde(rename(serialize = "noul"))]
    Boolean {
        #[serde(skip_serializing_if = "Option::is_none")]
        instructions: Option<String>,
        #[serde(skip_serializing_if = "Option::is_none")]
        criteria: Option<BooleanCriteria>,
    },
    Choice {
        #[serde(skip_serializing_if = "Option::is_none")]
        instructions: Option<String>,
        criteria: BTreeMap<String, String>, // Each option, and what it means.
    },
    Score {
        #[serde(skip_serializing_if = "Option::is_none")]
        instructions: Option<String>,
        criteria: Vec<String>, // Its levels, lowest first.
    },
}

/// Questions about a state, which is text or any JSON.
#[derive(Deserialize)]
pub struct Decide {
    #[serde(default)]
    pub state: Value,
    pub questions: BTreeMap<String, Question>,
}

#[derive(Debug, Clone, PartialEq, Serialize)]
#[serde(tag = "type", rename_all = "lowercase")]
pub enum Answer {
    Boolean {
        probability: f64, // Of yes.
    },
    Choice {
        choice: String,
        probabilities: BTreeMap<String, f64>,
    },
    Score {
        score: f64,
        probabilities: BTreeMap<String, f64>,
    },
    Refusal,
}

impl Models {
    /// Asks the decision model, and answers each question by its name.
    pub async fn decide(&self, asked: Decide) -> Result<BTreeMap<String, Answer>> {
        let Decide { state, questions } = asked;
        if state.is_null() {
            return Err(Error::Invalid(
                "A decision needs a state to be about, as text or any JSON.".into(),
            ));
        }
        let size = serde_json::to_vec(&state)?.len();
        if size > MOST_STATE_BYTES {
            return Err(Error::Invalid(format!(
                "The state is {size} bytes, and a decision model is sent at most {MOST_STATE_BYTES}."
            )));
        }
        if questions.is_empty() {
            return Err(Error::Invalid("A decision needs a question.".into()));
        }
        for (name, question) in &questions {
            question.check(name)?;
        }
        let body = |choice: super::ModelChoice| json!({"model": choice.model, "state": state, "questions": questions});
        let mut answered: Answered = self.call(Role::Decision, body, TIME_LIMIT).await?;
        Ok(questions
            .iter()
            .map(|(name, question)| (name.clone(), question.answer(answered.answers.remove(name))))
            .collect())
    }
}
