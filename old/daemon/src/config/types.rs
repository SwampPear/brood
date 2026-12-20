use crate::terminal;

use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;

pub const DEFAULT_THEME: &str = "sand";
pub const DEFAULT_SLEEP_AFTER_DAYS: i64 = 14;

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct Profile {
    pub name: String,
    pub color: String,
    pub theme: String,
    #[serde(alias = "agentCommands")] // As v0.2.0 wrote it.
    pub terminal_agent_commands: BTreeMap<String, String>, // Custom command lines by agent id; a missing agent runs its default.
    pub nudges: BTreeMap<String, bool>, // Agents with nudges switched off, each as false; every other agent is nudged.
    pub sleep_after_days: Option<i64>, // Idle days before a worktree is put to sleep; 0 turns the sweep off.
}

impl Profile {
    pub fn nudges_on(&self, terminal_agent_id: &str) -> bool {
        self.nudges.get(terminal_agent_id).copied().unwrap_or(true)
    }

    /// Fills in settings the profile leaves out.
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
    #[serde(skip_serializing_if = "String::is_empty")]
    pub default_branch: String, // The branch new branches are cut from; empty defers to origin.
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct Config {
    pub profile: Option<String>,
    pub profiles: Vec<Profile>,
    pub open_project: Option<String>, // The open project's folder; it stays open across profile switches.
    pub project_folders: Vec<String>, // Every project folder opened, most recent first.
    pub open_worktrees: BTreeMap<String, Vec<String>>, // Opened branches per repo, in opening order, keyed `<project folder>#<repo>`.
    pub repos: BTreeMap<String, RepoSettings>, // Per-repo settings, keyed like `open_worktrees`.
}

impl Config {
    /// Applies profile defaults and clears a chosen profile that no longer exists.
    pub fn normalized(mut self) -> Config {
        self.profiles = self
            .profiles
            .into_iter()
            .map(Profile::with_defaults)
            .collect();
        if self
            .profile
            .as_deref()
            .is_some_and(|name| !self.has_profile(name))
        {
            self.profile = None;
        }
        self
    }

    pub fn profile_open(&self) -> Option<&Profile> {
        let name = self.profile.as_deref()?;
        self.profiles.iter().find(|profile| profile.name == name)
    }

    pub fn has_profile(&self, name: &str) -> bool {
        self.profiles.iter().any(|profile| profile.name == name)
    }

    /// Moves saved repo data to another project folder, or drops it when `to_project_dir` is empty.
    pub fn move_project_repos(&mut self, from_project_dir: &str, to_project_dir: &str) {
        move_keys(&mut self.open_worktrees, from_project_dir, to_project_dir);
        move_keys(&mut self.repos, from_project_dir, to_project_dir);
    }
}

pub fn repo_key(project_dir: &str, repo: &str) -> String {
    format!("{project_dir}#{repo}")
}

fn move_keys<T>(by_repo: &mut BTreeMap<String, T>, from_project_dir: &str, to_project_dir: &str) {
    let prefix = repo_key(from_project_dir, "");
    let (moving, staying): (BTreeMap<_, _>, BTreeMap<_, _>) = std::mem::take(by_repo)
        .into_iter()
        .partition(|(key, _)| key.starts_with(&prefix));
    *by_repo = staying;
    if to_project_dir.is_empty() {
        return;
    }
    for (key, saved) in moving {
        by_repo.insert(repo_key(to_project_dir, &key[prefix.len()..]), saved);
    }
}
