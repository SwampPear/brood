use super::repo_keys::{move_keys, rename_key};
use crate::terminal;

use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;
use std::path::Path;

pub const DEFAULT_THEME: &str = "sand";
pub const DEFAULT_SLEEP_AFTER_DAYS: i64 = 14;

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct Profile {
    pub name: String,
    pub color: String,
    pub theme: String,
    /// Holds only the lines this profile has written; an agent missing from it runs its default.
    pub terminal_agent_commands: BTreeMap<String, String>,
    /// Holds only the agents this profile has switched nudges off for, each as false; brood types a nudge into every other agent's terminal when it has mail.
    pub nudges: BTreeMap<String, bool>,
    /// How many days a worktree goes without activity before the sweep puts it to sleep; 0 turns the sweep off.
    pub sleep_after_days: Option<i64>,
}

impl Profile {
    pub fn nudges_on(&self, terminal_agent_id: &str) -> bool {
        self.nudges.get(terminal_agent_id).copied().unwrap_or(true)
    }

    /// Fills in what a profile saved before a setting existed, or made without naming it, leaves out.
    pub fn with_defaults(mut self) -> Profile {
        if self.theme.is_empty() {
            self.theme = DEFAULT_THEME.into();
        }
        self.terminal_agent_commands
            .retain(|id, _| terminal::agent_by_id(id).is_some());
        self.nudges
            .retain(|id, on| terminal::agent_by_id(id).is_some() && !*on);
        self.sleep_after_days
            .get_or_insert(DEFAULT_SLEEP_AFTER_DAYS);
        self
    }
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct RepoSettings {
    /// The branch new branches are cut from and whose checkout leads its repo; empty leaves it to origin.
    #[serde(skip_serializing_if = "String::is_empty")]
    pub default_branch: String,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct Config {
    pub profile: Option<String>,
    pub profiles: Vec<Profile>,
    /// The open project's folder; projects belong to no profile, so it stays open when another profile opens.
    pub open_project: Option<String>,
    /// Every project folder brood has opened, most recently opened first.
    pub project_folders: Vec<String>,
    /// The branches opened in brood for each repo, in the order they were opened, keyed <project folder>#<repo>. The tree shows every checkout git has and only puts these first.
    pub open_worktrees: BTreeMap<String, Vec<String>>,
    /// What each repo's settings set, keyed as open_worktrees is.
    pub repos: BTreeMap<String, RepoSettings>,
}

impl Config {
    pub fn has_profile(&self, name: &str) -> bool {
        self.profiles.iter().any(|profile| profile.name == name)
    }

    pub fn project_folder(&self, name: &str) -> Option<&str> {
        self.project_folders
            .iter()
            .find(|folder| {
                Path::new(folder)
                    .file_name()
                    .is_some_and(|base| base == name)
            })
            .map(String::as_str)
    }

    pub fn open_project_name(&self) -> Option<String> {
        let folder = self.open_project.as_deref()?;
        Some(
            Path::new(folder)
                .file_name()?
                .to_string_lossy()
                .into_owned(),
        )
    }

    /// Files what is saved for each repo under one project folder under another, or forgets it when `to_project_dir` is empty.
    pub fn move_project_repos(&mut self, from_project_dir: &str, to_project_dir: &str) {
        move_keys(&mut self.open_worktrees, from_project_dir, to_project_dir);
        move_keys(&mut self.repos, from_project_dir, to_project_dir);
    }

    /// Files what is saved for one repo under another key, or forgets it when `to_key` is empty.
    pub fn rename_repo(&mut self, from_key: &str, to_key: &str) {
        rename_key(&mut self.open_worktrees, from_key, to_key);
        rename_key(&mut self.repos, from_key, to_key);
    }
}
