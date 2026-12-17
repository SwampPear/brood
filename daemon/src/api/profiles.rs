use super::AppState;
use crate::config::{Config, Profile};
use crate::terminal::{agent_by_id, Agent};
use crate::utils::error::{Error, Result};
use axum::{
    extract::{Path, State},
    Json,
};
use serde::Deserialize;
use std::collections::BTreeMap;

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Changes {
    name: Option<String>,
    color: Option<String>,
    theme: Option<String>,
    #[serde(default)]
    terminal_agent_commands: BTreeMap<String, String>, // By agent id; an empty line, or the default itself, goes back to the default.
    #[serde(default)]
    nudges: BTreeMap<String, bool>,
}

/// A name that can sit in a menu and in a config key: no slash, no colon, no leading dot.
fn assert_name(name: &str) -> Result<()> {
    let refusal = if name.is_empty() {
        "A profile needs a name."
    } else if name.contains(['/', '\\']) {
        "A profile name cannot hold a slash."
    } else if name.contains(':') {
        "A profile name cannot hold a colon."
    } else if name.starts_with('.') {
        "A profile name cannot start with a dot."
    } else {
        return Ok(());
    };
    Err(Error::Invalid(refusal.into()))
}

fn assert_color(color: &str) -> Result<()> {
    let hex = color.strip_prefix('#').unwrap_or("");
    if hex.len() == 6 && hex.chars().all(|digit| digit.is_ascii_hexdigit()) {
        Ok(())
    } else {
        Err(Error::Invalid(format!(
            "{color:?} is not a colour written as #rrggbb."
        )))
    }
}

fn known_agent(id: &str) -> Result<&'static Agent> {
    agent_by_id(id).ok_or_else(|| Error::Invalid(format!("There is no terminal agent {id}.")))
}

#[derive(Deserialize)]
pub struct Open {
    name: String,
}

#[derive(Deserialize)]
pub struct New {
    name: String,
    color: String,
}

/// Makes a profile and opens it. A refusal leaves the config as it was.
pub async fn create(State(state): State<AppState>, Json(body): Json<New>) -> Result<Json<Config>> {
    let name = body.name.trim().to_string();
    assert_name(&name)?;
    assert_color(&body.color)?;
    let config = state.store.update(|config| {
        if config.has_profile(&name) {
            return Err(Error::Taken(format!("{name} already exists.")));
        }
        let profile = Profile {
            name: name.clone(),
            color: body.color,
            ..Profile::default()
        };
        config.profiles.push(profile.with_defaults());
        config.profile = Some(name);
        Ok(())
    })?;
    Ok(Json(config))
}

/// Opens the named profile. The open project stays open.
pub async fn open(State(state): State<AppState>, Json(body): Json<Open>) -> Result<Json<Config>> {
    let config = state.store.update(|config| {
        if !config.has_profile(&body.name) {
            return Err(Error::NotFound(format!(
                "There is no profile named {}.",
                body.name
            )));
        }
        config.profile = Some(body.name);
        Ok(())
    })?;
    Ok(Json(config))
}

/// Changes the named profile's name, colour, theme, or what it says of the terminal agents named, and keeps it the open profile when it was. A name already taken, or a change that is refused, leaves the config as it was.
pub async fn update(
    State(state): State<AppState>,
    Path(from): Path<String>,
    Json(changes): Json<Changes>,
) -> Result<Json<Config>> {
    let config = state.store.update(|config| {
        let index = config
            .profiles
            .iter()
            .position(|profile| profile.name == from)
            .ok_or_else(|| Error::NotFound(format!("There is no profile named {from}.")))?;
        let mut profile = config.profiles[index].clone();
        if let Some(name) = changes.name {
            profile.name = name.trim().to_string();
        }
        if let Some(color) = changes.color {
            profile.color = color;
        }
        if let Some(theme) = changes.theme {
            profile.theme = theme;
        }
        for (id, command) in changes.terminal_agent_commands {
            let default_command = known_agent(&id)?.default_command;
            let line = command.trim();
            if line.is_empty() || line == default_command {
                profile.terminal_agent_commands.remove(&id);
            } else {
                profile.terminal_agent_commands.insert(id, line.to_owned());
            }
        }
        for (id, on) in changes.nudges {
            known_agent(&id)?;
            if on {
                profile.nudges.remove(&id);
            } else {
                profile.nudges.insert(id, false);
            }
        }
        assert_name(&profile.name)?;
        assert_color(&profile.color)?;
        if profile.name != from && config.has_profile(&profile.name) {
            return Err(Error::Taken(format!("{} already exists.", profile.name)));
        }
        if config.profile.as_deref() == Some(from.as_str()) {
            config.profile = Some(profile.name.clone());
        }
        config.profiles[index] = profile;
        Ok(())
    })?;
    Ok(Json(config))
}
