use super::settings::{Host, ModelChoice};
use super::Models;
use crate::utils::error::{Error, Result};
use reqwest::{Response, StatusCode};
use serde::{de::DeserializeOwned, Deserialize, Serialize};
use std::time::Duration;

const MOST_ANSWER_BYTES: usize = 4 << 20; // Well above the longest a model is asked for.

const OPEN_ROUTER: &str = "https://openrouter.ai/api/v1";
const GATEWAY_DECISIONS: &str = "https://ai-gateway.vercel.sh/typesafe/v1/systemone";
const GATEWAY_CHAT: &str = "https://ai-gateway.vercel.sh/v1/chat/completions";

#[derive(Clone, Copy)]
pub(super) enum Role {
    Decision,
    Reasoning,
}

/// A host's error: OpenRouter and the Gateway's providers nest the message, and the Gateway's own refusals do not.
#[derive(Default, Deserialize)]
#[serde(default)]
struct Failure {
    message: String,
    error: Option<Nested>,
}

#[derive(Deserialize)]
struct Nested {
    #[serde(default)]
    message: String,
}

fn failure_of(role: &str, status: StatusCode, body: &[u8]) -> Error {
    let said = match serde_json::from_slice::<Failure>(body) {
        Ok(failure) => failure.error.map_or(failure.message, |error| error.message),
        Err(_) => String::from_utf8_lossy(body).trim().to_owned(),
    };
    let said = match said.as_str() {
        "" => status.canonical_reason().unwrap_or("nothing more"),
        said => said,
    };
    Error::Invalid(format!(
        "The {role} model answered {}: {said}",
        status.as_u16()
    ))
}

fn endpoint(role: Role, host: Host, custom_base_url: &str) -> String {
    let path = match role {
        Role::Decision => "decisions",
        Role::Reasoning => "chat/completions",
    };
    match (host, role) {
        (Host::Gateway, Role::Decision) => GATEWAY_DECISIONS.into(),
        (Host::Gateway, Role::Reasoning) => GATEWAY_CHAT.into(),
        (Host::OpenRouter, _) => format!("{OPEN_ROUTER}/{path}"),
        (Host::Custom, _) => format!("{}/{path}", custom_base_url.trim_end_matches('/')),
    }
}

async fn body_of(mut response: Response) -> reqwest::Result<Option<Vec<u8>>> {
    let mut body = vec![];
    while let Some(chunk) = response.chunk().await? {
        body.extend_from_slice(&chunk);
        if body.len() > MOST_ANSWER_BYTES {
            return Ok(None);
        }
    }
    Ok(Some(body))
}

impl Models {
    /// Asks a role's model, with what `body` makes for the model and host chosen.
    pub(super) async fn call<Body: Serialize, Answered: DeserializeOwned>(
        &self,
        role: Role,
        body: impl FnOnce(ModelChoice) -> Body,
        time_limit: Duration,
    ) -> Result<Answered> {
        let saved = self.saved()?;
        let (name, choice) = match role {
            Role::Decision => ("decision", saved.decision),
            Role::Reasoning => ("reasoning", saved.reasoning),
        };
        let host = match choice.host {
            Host::OpenRouter => "OpenRouter",
            Host::Gateway => "the Vercel AI Gateway",
            Host::Custom => "the Other host",
        };
        let Some(key) = saved.keys.get(&choice.host) else {
            return Err(Error::Invalid(format!("The {name} model needs a key for {host}, which is set in Profile Settings, under Models.")));
        };
        if choice.host == Host::Custom && saved.custom_base_url.is_empty() {
            return Err(Error::Invalid(format!("The {name} model is on the Other host, which has no base URL. It is set in Profile Settings, under Models.")));
        }
        let asking = self
            .client
            .post(endpoint(role, choice.host, &saved.custom_base_url))
            .bearer_auth(key)
            .timeout(time_limit) // Which holds until the whole answer is read.
            .json(&body(choice))
            .send();
        let unreached = |e: reqwest::Error| {
            Error::Invalid(if e.is_timeout() {
                format!(
                    "The {name} model did not answer in {} seconds.",
                    time_limit.as_secs()
                )
            } else {
                format!("The {name} model could not be reached on {host}.")
            })
        };
        let response = asking.await.map_err(unreached)?;
        let status = response.status();
        let unread =
            || Error::Invalid(format!("The {name} model's answer is not one brood reads."));
        let answered = body_of(response)
            .await
            .map_err(unreached)?
            .ok_or_else(unread)?;
        if status != StatusCode::OK {
            return Err(failure_of(name, status, &answered));
        }
        serde_json::from_slice(&answered).map_err(|_| unread())
    }
}
