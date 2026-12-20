//! Runs git for brood: it never prompts for a login, and what it refuses is told in its own words.

use super::error::{Error, Result};
use std::path::Path;
use std::process::{Command, Stdio};
use std::time::{Duration, Instant};

const FETCH_TIME_LIMIT: Duration = Duration::from_secs(30);

const LOOK_EVERY: Duration = Duration::from_millis(20);

fn git(dir: &Path, args: &[&str]) -> Command {
    let mut command = Command::new("git");
    command
        .args(args)
        .current_dir(dir)
        .env("GIT_TERMINAL_PROMPT", "0")
        .env("GIT_SSH_COMMAND", "ssh -oBatchMode=yes")
        .env("GIT_OPTIONAL_LOCKS", "0") // So a read neither fails the person's own commit nor writes what the watch would hear.
        .stdin(Stdio::null());
    command
}

/// What git says when run in a folder.
pub fn run(dir: &Path, args: &[&str]) -> Result<String> {
    let output = git(dir, args).output()?;
    if output.status.success() {
        return Ok(String::from_utf8_lossy(&output.stdout).into_owned());
    }
    let said = String::from_utf8_lossy(&output.stderr);
    Err(Error::Invalid(format!("git refused: {}", said.trim())))
}

/// Whether a folder is a repository's own checkout, whose .git is a folder; a worktree's is a file.
pub fn is_repository(dir: &Path) -> bool {
    dir.join(".git").is_dir()
}

/// Whether a full ref, such as refs/heads/main, names a commit.
pub fn has_ref(dir: &Path, name: &str) -> bool {
    run(dir, &["rev-parse", "--verify", "--quiet", name]).is_ok()
}

/// Refuses a name git does not take for a branch, one it would read as an option, and one it takes for another branch, as @{-1} is the one before.
pub fn assert_branch_name(dir: &Path, name: &str) -> Result<()> {
    let is_name = !name.starts_with('-')
        && run(dir, &["check-ref-format", "--branch", name]).is_ok_and(|read| read.trim() == name);
    if is_name {
        Ok(())
    } else {
        Err(Error::Invalid(format!(
            "{name:?} is not a name git takes for a branch."
        )))
    }
}

/// Brings a branch up to date from origin, given up on after a while. Whether it worked shows in what the repository then has.
pub fn fetch(dir: &Path, branch: &str) -> Result<()> {
    let mut fetching = git(dir, &["fetch", "--quiet", "origin", branch])
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()?;
    let started = Instant::now();
    while fetching.try_wait()?.is_none() {
        if started.elapsed() >= FETCH_TIME_LIMIT {
            fetching.kill()?;
            fetching.wait()?;
            break;
        }
        std::thread::sleep(LOOK_EVERY);
    }
    Ok(())
}
