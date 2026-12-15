//! Real repositories for the tests, each in a temp folder, with a name and an email of its own and nothing read from the person's git config.
#![allow(dead_code)] // Each test file is a crate of its own, and takes only what it needs.

use std::path::{Path, PathBuf};
use std::process::Command;
use std::sync::Once;

/// Covers the git the daemon runs in this process as well as the tests' own.
fn leave_the_persons_config_alone() {
    static ONCE: Once = Once::new();
    ONCE.call_once(|| {
        std::env::set_var("GIT_CONFIG_GLOBAL", "/dev/null");
        std::env::set_var("GIT_CONFIG_NOSYSTEM", "1");
    });
}

pub fn git(dir: &Path, args: &[&str]) -> String {
    leave_the_persons_config_alone();
    let output = Command::new("git")
        .args(args)
        .current_dir(dir)
        .output()
        .unwrap();
    let said = String::from_utf8_lossy(&output.stderr);
    assert!(output.status.success(), "git {args:?}: {said}");
    String::from_utf8_lossy(&output.stdout).trim().to_owned()
}

/// A repository on `main` with one commit in it.
pub fn repository(dir: &Path) {
    std::fs::create_dir_all(dir).unwrap();
    git(dir, &["init", "--quiet", "--initial-branch=main"]);
    git(dir, &["config", "user.name", "Test"]);
    git(dir, &["config", "user.email", "test@example.com"]);
    std::fs::write(dir.join("readme.md"), "x").unwrap();
    git(dir, &["add", "."]);
    git(dir, &["commit", "--quiet", "--message=first"]);
}

/// A project named handbook whose `site` repo is a repository; its folder is the real path, as git reports one.
pub fn project_with_a_repository() -> (tempfile::TempDir, PathBuf) {
    let dir = tempfile::tempdir().unwrap();
    let project = std::fs::canonicalize(dir.path()).unwrap().join("handbook");
    repository(&project.join(".repos/site"));
    std::fs::write(project.join("notes.md"), "x").unwrap();
    (dir, project)
}

/// Makes a worktree with git alone, as an agent in a terminal does.
pub fn add_worktree(project: &Path, branch: &str, dir: &Path) {
    let dir = dir.to_string_lossy();
    git(
        &project.join(".repos/site"),
        &["worktree", "add", "--quiet", "-b", branch, &dir],
    );
}
