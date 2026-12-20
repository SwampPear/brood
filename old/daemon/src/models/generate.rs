use super::call::Role;
use super::settings::{Host, ModelChoice};
use super::Models;
use crate::utils::error::{Error, Result};
use serde::Deserialize;
use serde_json::{json, Map, Value};
use std::time::Duration;

pub const MOST_GENERATE_STATE_BYTES: usize = 200_000;

const MOST_TOKENS: u32 = 16_000;
const TIME_LIMIT: Duration = Duration::from_secs(120);
const STOPPED_SHORT: &str = "length";
const BRIEF: &str = "Answer with one JSON value in the schema given, and nothing else. The user message holds the instructions and, after them, the state they are about, as JSON.";

#[derive(Deserialize)]
struct Answered {
    choices: Vec<Choice>,
}

#[derive(Deserialize)]
struct Choice {
    finish_reason: Option<String>,
    message: Message,
}

#[derive(Deserialize)]
struct Message {
    content: Option<String>,
}

/// Takes the JSON out of a fence a model may wrap it in, though asked not to.
fn value_of(content: &str) -> Result<Value> {
    let text = content.trim();
    let inside = text
        .strip_prefix("```")
        .and_then(|fenced| fenced.split_once('\n'))
        .map_or(text, |(_, body)| body.trim().trim_end_matches("```"));
    serde_json::from_str(inside).map_err(|_| {
        Error::Invalid("The reasoning model answered with something that is not JSON.".into())
    })
}

/// Asks for one JSON value in a schema, written from instructions about a state.
#[derive(Deserialize)]
pub struct Generate {
    pub instructions: String,
    #[serde(default)]
    pub state: Value,
    pub schema: Map<String, Value>,
}

impl Models {
    /// Asks the reasoning model for the value, which is answered as it was written and not checked against the schema.
    pub async fn generate(&self, asked: Generate) -> Result<Value> {
        let Generate {
            instructions,
            state,
            schema,
        } = asked;
        if instructions.trim().is_empty() {
            return Err(Error::Invalid(
                "A generation needs instructions, saying what to write.".into(),
            ));
        }
        let state = state.to_string();
        if state.len() > MOST_GENERATE_STATE_BYTES {
            return Err(Error::Invalid(format!(
                "The state is {} bytes, and a reasoning model is sent at most {MOST_GENERATE_STATE_BYTES}.",
                state.len()
            )));
        }
        let body = |choice: ModelChoice| {
            let mut chat = json!({
                "model": choice.model,
                "messages": [
                    {"role": "system", "content": BRIEF},
                    {"role": "user", "content": format!("{instructions}\n\nState:\n{state}")},
                ],
                "response_format": {"type": "json_schema", "json_schema": {"name": "answer", "strict": true, "schema": schema}},
                "max_tokens": MOST_TOKENS,
            });
            if choice.host == Host::OpenRouter {
                // Asks for a provider that keeps to the schema, rather than one that takes it as a hint.
                chat["provider"] = json!({"require_parameters": true});
            }
            chat
        };
        let answered: Answered = self.call(Role::Reasoning, body, TIME_LIMIT).await?;
        let Some(choice) = answered.choices.into_iter().next() else {
            return Err(Error::Invalid(
                "The reasoning model answered nothing.".into(),
            ));
        };
        if choice.finish_reason.as_deref() == Some(STOPPED_SHORT) {
            return Err(Error::Invalid(
                "The reasoning model stopped before it finished.".into(),
            ));
        }
        value_of(&choice.message.content.unwrap_or_default())
    }
}
