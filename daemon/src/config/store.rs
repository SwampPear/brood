use super::migrate::migrate;
use super::types::Config;
use super::user_data::{default_user_data_dir, ensure_user_data_dir, UserDataDir};
use crate::utils::{error::Result, fs as fsutil};
use serde_json::Value;
use std::path::PathBuf;
use std::sync::Mutex;

/// Reads a saved config, or None when it will not parse.
fn parse(body: &[u8]) -> Option<Config> {
    let value = serde_json::from_slice::<Value>(body).ok()?;
    serde_json::from_value(migrate(value)).ok()
}

pub struct Store {
    pub file: PathBuf,
    /// Where a config.json that would not parse was moved, so the app can start on the defaults without the next save destroying it.
    pub set_aside: Option<PathBuf>,
    /// Never held across anything that can panic, so a poisoned lock is not expected.
    current: Mutex<Config>,
}

impl Store {
    /// Opens the config in the user data directory, laying the directory out first; `BROOD_USER_DATA_DIR` moves it.
    pub fn open_default() -> Result<Store> {
        Store::open_in(&ensure_user_data_dir(default_user_data_dir()?)?)
    }

    pub fn open_in(user_data: &UserDataDir) -> Result<Store> {
        Store::open(user_data.config_file())
    }

    pub fn open(file: impl Into<PathBuf>) -> Result<Store> {
        let file = file.into();
        let mut set_aside = None;
        let config = match fsutil::if_present(std::fs::read(&file))? {
            None => Config::default(),
            Some(body) => match parse(&body) {
                Some(config) => config.normalized(),
                None => {
                    let mut aside = file.clone().into_os_string();
                    aside.push(".malformed");
                    let aside = PathBuf::from(aside);
                    std::fs::rename(&file, &aside)?;
                    set_aside = Some(aside);
                    Config::default()
                }
            },
        };
        Ok(Store {
            file,
            set_aside,
            current: Mutex::new(config),
        })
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
