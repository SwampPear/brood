use super::Models;
use crate::utils::error::{Error, Result};
use crate::utils::fs::{if_present, write_json};
use reqwest::Url;
use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;
use std::net::IpAddr;

const DEFAULT_DECISION_MODEL: &str = "typesafe/jev-1.14";
const DEFAULT_REASONING_MODEL: &str = "anthropic/claude-sonnet-5.5";

/// What `models.json` holds, in the form the old app writes too.
#[derive(Deserialize, Serialize)]
#[serde(rename_all = "camelCase", default)]
pub(super) struct Saved {
    #[serde(skip_serializing_if = "BTreeMap::is_empty")]
    pub keys: BTreeMap<Host, String>,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub custom_base_url: String,
    pub decision: ModelChoice,
    pub reasoning: ModelChoice,
}

impl Default for Saved {
    fn default() -> Saved {
        let on_open_router = |model: &str| ModelChoice {
            host: Host::OpenRouter,
            model: model.into(),
        };
        Saved {
            keys: BTreeMap::new(),
            custom_base_url: String::new(),
            decision: on_open_router(DEFAULT_DECISION_MODEL),
            reasoning: on_open_router(DEFAULT_REASONING_MODEL),
        }
    }
}

impl Saved {
    fn shown(&self) -> Settings {
        let hosts = [Host::OpenRouter, Host::Gateway, Host::Custom].map(|id| HostShown {
            id,
            has_key: self.keys.contains_key(&id),
            base_url: (id == Host::Custom).then(|| self.custom_base_url.clone()),
        });
        Settings {
            hosts: hosts.into(),
            decision: self.decision.clone(),
            reasoning: self.reasoning.clone(),
        }
    }
}

fn check_choice(role: &str, choice: &ModelChoice) -> Result<()> {
    if choice.model.trim().is_empty() {
        return Err(Error::Invalid(format!(
            "The {role} model needs a model id."
        )));
    }
    Ok(())
}

fn is_this_computer(url: &Url) -> bool {
    let host = url.host_str().unwrap_or_default();
    let address = host.trim_matches(['[', ']']); // As an IPv6 address is written in a URL.
    host == "localhost" || address.parse().is_ok_and(|ip: IpAddr| ip.is_loopback())
}

fn check_base_url(base_url: &str) -> Result<()> {
    let url = Url::parse(base_url)
        .ok()
        .filter(|url| ["https", "http"].contains(&url.scheme()) && url.has_host());
    match url {
        None => Err(Error::Invalid(format!("The Other host's base URL must be a web address, such as https://openrouter.ai/api/v1, not {base_url:?}."))),
        Some(url) if url.scheme() == "http" && !is_this_computer(&url) => Err(Error::Invalid("The Other host's base URL must start with https://, since its key goes with every call; plain http:// is for this computer alone.".into())),
        Some(_) => Ok(()),
    }
}

/// Where a model is reached. `Custom` is laid out as OpenRouter is, under a base URL the person gives: a local stand-in or a proxy.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Deserialize, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum Host {
    OpenRouter,
    Gateway,
    Custom,
}

#[derive(Debug, Clone, PartialEq, Eq, Deserialize, Serialize)]
pub struct ModelChoice {
    pub host: Host,
    pub model: String, // Its id there.
}

/// What the person sees of a host: never its key, only whether one is saved.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct HostShown {
    pub id: Host,
    pub has_key: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub base_url: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Settings {
    pub hosts: Vec<HostShown>,
    pub decision: ModelChoice,
    pub reasoning: ModelChoice,
}

/// Only what changes: a key given empty removes that host's key.
#[derive(Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct Change {
    pub decision: Option<ModelChoice>,
    pub reasoning: Option<ModelChoice>,
    pub keys: BTreeMap<Host, String>,
    pub custom_base_url: Option<String>,
}

impl Models {
    pub(super) fn saved(&self) -> Result<Saved> {
        match if_present(std::fs::read(&self.file))? {
            None => Ok(Saved::default()),
            Some(body) => serde_json::from_slice(&body).map_err(|e| {
                // The place alone: the words of the failure could quote a key.
                Error::Invalid(format!(
                    "The models' settings, in {}, do not read: see line {}.",
                    self.file.display(),
                    e.line()
                ))
            }),
        }
    }

    /// The settings saved, or the defaults with no keys when none are.
    pub fn settings(&self) -> Result<Settings> {
        Ok(self.saved()?.shown())
    }

    /// Saves a change where only its owner can read it.
    pub fn change(&self, change: Change) -> Result<Settings> {
        let _writing = self.writing.lock().unwrap();
        let mut saved = self.saved()?;
        if let Some(choice) = change.decision {
            check_choice("decision", &choice)?;
            saved.decision = choice;
        }
        if let Some(choice) = change.reasoning {
            check_choice("reasoning", &choice)?;
            saved.reasoning = choice;
        }
        for (host, key) in change.keys {
            match key.trim() {
                "" => saved.keys.remove(&host),
                key => saved.keys.insert(host, key.to_owned()),
            };
        }
        if let Some(base_url) = change.custom_base_url {
            if !base_url.is_empty() {
                check_base_url(&base_url)?;
            }
            saved.custom_base_url = base_url;
        }
        write_json(&self.file, &saved)?;
        Ok(saved.shown())
    }
}
