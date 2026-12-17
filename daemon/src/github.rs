//! What was opened in a GitHub repo, asked of the `gh` CLI, so the login is the person's own.

use crate::utils::error::{Error, Result};
use serde::Deserialize;
use std::path::PathBuf;
use std::process::{Output, Stdio};
use std::time::Duration;
use tokio::process::Command;

const REQUEST_TIME_LIMIT: Duration = Duration::from_secs(30);

const PER_PAGE: usize = 100; // The most GitHub lists at once.

const NOT_SIGNED_IN: i32 = 4; // What gh exits with when it has no login.

const TRUSTED_AUTHORS: [&str; 3] = ["OWNER", "MEMBER", "COLLABORATOR"];

/// Its title, branch and body are whatever its author wrote, and would reach an agent nobody watches, so they are not read.
#[derive(Deserialize)]
struct Listed {
    number: u64,
    #[serde(default)]
    author_association: String,
    pull_request: Option<serde::de::IgnoredAny>, // Set on a pull request that GitHub lists among the issues.
}

impl Listed {
    fn starts(&self, opened: Opened) -> bool {
        let is_kind = opened == Opened::PullRequest || self.pull_request.is_none();
        is_kind && TRUSTED_AUTHORS.contains(&self.author_association.as_str())
    }
}

fn unreachable() -> Error {
    Error::Invalid("GitHub could not be reached.".into())
}

fn http_status(stderr: &str) -> Option<u16> {
    let (_, after) = stderr.rsplit_once("(HTTP ")?;
    after.split_once(')')?.0.parse().ok()
}

/// Words a failure without what gh or GitHub wrote.
fn refusal(output: &Output) -> Error {
    if output.status.code() == Some(NOT_SIGNED_IN) {
        return Error::Invalid(
            "Nobody is signed in to GitHub: run gh auth login in a terminal.".into(),
        );
    }
    match http_status(&String::from_utf8_lossy(&output.stderr)) {
        Some(401) => Error::Invalid(
            "GitHub no longer takes this login: run gh auth login in a terminal.".into(),
        ),
        Some(404) => Error::NotFound("GitHub has no such repo that this login can read.".into()),
        Some(status) => Error::Invalid(format!("GitHub answered with an error, {status}.")),
        None => unreachable(),
    }
}

/// Whether this is a repo written as owner/name. It goes into a path GitHub is asked for, so nothing else is let through.
pub fn is_repo(text: &str) -> bool {
    let is_word = |word: &str, marks: &str| {
        let is_allowed = |one: char| one.is_ascii_alphanumeric() || marks.contains(one);
        !word.is_empty() && word.chars().all(is_allowed)
    };
    text.split_once('/').is_some_and(|(owner, name)| {
        is_word(owner, "-_") && is_word(name, "-_.") && ![".", ".."].contains(&name)
    })
}

/// What can be opened in a repo.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Opened {
    PullRequest,
    Issue,
}

impl Opened {
    fn list(self) -> &'static str {
        match self {
            Opened::PullRequest => "pulls",
            Opened::Issue => "issues",
        }
    }
}

#[derive(Debug, PartialEq, Eq)]
pub struct News {
    pub numbers: Vec<u64>, // Oldest first.
    pub highest: u64,      // Where the next poll starts from: 0 in a repo with nothing opened yet.
}

pub struct GitHub {
    program: PathBuf,
}

impl GitHub {
    pub fn new(program: impl Into<PathBuf>) -> GitHub {
        GitHub {
            program: program.into(),
        }
    }

    /// What people with a say in the repo opened after `highest`. A first poll has none, and only marks the place.
    pub async fn opened_since(
        &self,
        repo: &str,
        opened: Opened,
        highest: Option<u64>,
    ) -> Result<News> {
        let mut listed = vec![];
        for page in 1.. {
            let found = self.page(repo, opened, page).await?;
            let is_last = found.len() < PER_PAGE
                || highest.is_none_or(|seen| found.iter().any(|one| one.number <= seen));
            listed.extend(found);
            if is_last {
                break;
            }
        }
        let seen = highest.unwrap_or(0);
        let mut numbers: Vec<u64> = listed
            .iter()
            .filter(|one| highest.is_some() && one.number > seen && one.starts(opened))
            .map(|one| one.number)
            .collect();
        numbers.sort_unstable();
        numbers.dedup(); // One opened between two pages moves the rest along, so a number can come twice.
        Ok(News {
            numbers,
            highest: listed.iter().map(|one| one.number).fold(seen, u64::max),
        })
    }

    async fn page(&self, repo: &str, opened: Opened, page: usize) -> Result<Vec<Listed>> {
        let list = opened.list();
        let path = format!("repos/{repo}/{list}?state=all&sort=created&direction=desc&per_page={PER_PAGE}&page={page}");
        let asking = Command::new(&self.program)
            .args(["api", "--hostname", "github.com", &path])
            .stdin(Stdio::null())
            .kill_on_drop(true)
            .output();
        let output = match tokio::time::timeout(REQUEST_TIME_LIMIT, asking).await {
            Err(_) => return Err(unreachable()),
            Ok(Err(e)) if e.kind() == std::io::ErrorKind::NotFound => {
                return Err(Error::Invalid(
                    "Reaching GitHub needs its gh command, which is not installed.".into(),
                ))
            }
            Ok(output) => output?,
        };
        if !output.status.success() {
            return Err(refusal(&output));
        }
        serde_json::from_slice(&output.stdout)
            .map_err(|_| Error::Invalid("GitHub's answer could not be read.".into()))
    }
}
