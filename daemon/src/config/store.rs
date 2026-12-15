use super::types::{Config, Profile};
use crate::utils::{error::Result, fs as fsutil};
use serde_json::Value;
use std::path::PathBuf;
use std::sync::Mutex;

/// A JSON null reads as the field's default, as it did for a Go map or slice: drop every null so `#[serde(default)]` fills it.
fn without_nulls(body: &mut Value) {
    match body {
        Value::Object(map) => {
            map.retain(|_, value| !value.is_null());
            map.values_mut().for_each(without_nulls);
        }
        Value::Array(items) => items.iter_mut().for_each(without_nulls),
        _ => {}
    }
}

/// Reads a config.json from before "agent" came to mean an agent file: its profiles' agentCommands take their new name, terminalAgentCommands.
fn with_terminal_agent_keys(mut body: Value) -> Value {
    without_nulls(&mut body);
    if let Some(profiles) = body.get_mut("profiles").and_then(Value::as_array_mut) {
        for profile in profiles.iter_mut().filter_map(Value::as_object_mut) {
            if let Some(commands) = profile.remove("agentCommands") {
                profile.insert("terminalAgentCommands".into(), commands);
            }
        }
    }
    body
}

pub struct Store {
    pub file: PathBuf,
    /// Where a config.json that would not parse was moved, so the app can start on the defaults without the next save destroying it.
    pub set_aside: Option<PathBuf>,
    current: Mutex<Config>,
}

impl Store {
    pub fn open(file: impl Into<PathBuf>) -> Result<Store> {
        let file = file.into();
        let mut store = Store {
            file: file.clone(),
            set_aside: None,
            current: Mutex::new(Config::default()),
        };
        let body = match std::fs::read(&file) {
            Ok(body) => body,
            Err(e) if e.kind() == std::io::ErrorKind::NotFound => return Ok(store),
            Err(e) => return Err(e.into()),
        };
        let parsed = serde_json::from_slice::<Value>(&body)
            .map(with_terminal_agent_keys)
            .and_then(serde_json::from_value::<Config>);
        let mut loaded = match parsed {
            Ok(loaded) => loaded,
            Err(_) => {
                let mut aside = file.clone().into_os_string();
                aside.push(".malformed");
                let aside = PathBuf::from(aside);
                std::fs::rename(&file, &aside)?;
                store.set_aside = Some(aside);
                return Ok(store);
            }
        };
        loaded.profiles = loaded
            .profiles
            .into_iter()
            .map(Profile::with_defaults)
            .collect();
        if loaded
            .profile
            .as_deref()
            .is_some_and(|name| !loaded.has_profile(name))
        {
            loaded.profile = None;
        }
        store.current = Mutex::new(loaded);
        Ok(store)
    }

    pub fn config(&self) -> Config {
        self.current.lock().unwrap().clone()
    }

    /// Applies a change and saves it, holding the lock throughout so the disk work inside the change and the config it leads to cannot interleave with another.
    pub fn update(&self, change: impl FnOnce(&mut Config) -> Result<()>) -> Result<Config> {
        let mut current = self.current.lock().unwrap();
        let mut next = current.clone();
        change(&mut next)?;
        fsutil::write_json(&self.file, &next)?;
        *current = next.clone();
        Ok(next)
    }
}
