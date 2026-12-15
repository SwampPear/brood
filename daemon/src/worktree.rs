//! A repo's branches and their checkouts: its own in .repos/<repo>, and each other branch's in a git worktree. Which there are is asked of git and never read off folder names, since a worktree can be made, or put on another branch, from a terminal.

use crate::project::{checkout, parse_repo_root, repo_root, worktree_root, worktrees_of};
use crate::utils::error::{Error, Result};
use crate::utils::git;
use serde::Serialize;
use std::path::{Path, PathBuf};

/// The branch a new one is cut from when the repo's settings and origin name none.
const FALLBACK_BRANCH: &str = "main";

/// A checkout as git lists it, its path with every link resolved.
#[derive(Default)]
struct Listed {
    path: PathBuf,
    branch: Option<String>,
    locked: bool,
}

impl Listed {
    fn is_there(&self) -> bool {
        self.path.join(".git").exists()
    }
}

/// Reads `git worktree list --porcelain -z`: fields separated by NUL, each worktree opening with its path.
fn parse(said: &str) -> Vec<Listed> {
    let mut listed: Vec<Listed> = vec![];
    for field in said.split('\0') {
        let (key, value) = field.split_once(' ').unwrap_or((field, ""));
        if key == "worktree" {
            listed.push(Listed {
                path: value.into(),
                ..Listed::default()
            });
        } else if let Some(one) = listed.last_mut() {
            match key {
                "branch" => one.branch = Some(value.trim_start_matches("refs/heads/").to_owned()),
                "locked" => one.locked = true,
                _ => {}
            }
        }
    }
    listed
}

fn listed(primary: &Path) -> Result<Vec<Listed>> {
    Ok(parse(&git::run(
        primary,
        &["worktree", "list", "--porcelain", "-z"],
    )?))
}

fn repository(project: &Path, repo: &str) -> Result<PathBuf> {
    let primary = checkout(project, repo)?;
    if git::is_repository(&primary) {
        Ok(primary)
    } else {
        Err(Error::Invalid(format!(
            "{repo} is a plain folder, with no git to branch."
        )))
    }
}

/// The folder a branch's checkout gets: directly in the repo's worktrees folder, each slash in its name a dash.
fn free_folder(project: &Path, repo: &str, branch: &str) -> Result<(String, PathBuf)> {
    let folder = branch.replace('/', "-");
    let dir = worktrees_of(project, repo).join(&folder);
    match std::fs::symlink_metadata(&dir) {
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => {
            Ok((worktree_root(repo, &folder), dir))
        }
        Err(e) => Err(e.into()),
        Ok(_) => Err(Error::Taken(format!(
            "The folder {} is already there.",
            dir.display()
        ))),
    }
}

/// The local branch of that name, or else origin's.
fn ref_of(primary: &Path, branch: &str) -> Option<String> {
    [
        format!("refs/heads/{branch}"),
        format!("refs/remotes/origin/{branch}"),
    ]
    .into_iter()
    .find(|name| git::has_ref(primary, name))
}

fn leading_branch(primary: &Path) -> String {
    git::run(
        primary,
        &[
            "symbolic-ref",
            "--quiet",
            "--short",
            "refs/remotes/origin/HEAD",
        ],
    )
    .map_or_else(
        |_| FALLBACK_BRANCH.to_owned(),
        |head| head.trim().trim_start_matches("origin/").to_owned(),
    )
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Checkout {
    pub root: String,
    pub dir: PathBuf,
    pub branch: Option<String>, // None when its HEAD is on no branch.
    pub locked: bool,
    pub outside: bool, // Made somewhere other than the repo's worktrees folder, so not brood's to remove.
}

impl Checkout {
    /// Its branch, or its folder's name when it is on none.
    pub fn name(&self) -> String {
        self.branch.clone().unwrap_or_else(|| {
            let folder = self.dir.file_name().unwrap_or_default();
            folder.to_string_lossy().into_owned()
        })
    }
}

/// Every checkout of a repository, its own first and the rest by name. One whose folder is gone is left out.
pub fn checkouts(project: &Path, repo: &str) -> Result<Vec<Checkout>> {
    let primary = repository(project, repo)?;
    let own_folder = worktrees_of(project, repo);
    let real_folder = std::fs::canonicalize(&own_folder).ok();
    let mut all = listed(&primary)?.into_iter();
    let own = Checkout {
        root: repo_root(repo),
        dir: primary,
        branch: all.next().and_then(|one| one.branch),
        locked: false,
        outside: false,
    };
    let mut others: Vec<Checkout> = all
        .filter(Listed::is_there)
        .map(|one| {
            let outside = real_folder.is_none() || one.path.parent() != real_folder.as_deref();
            let place = if outside {
                one.path.as_os_str()
            } else {
                one.path.file_name().unwrap_or_default()
            };
            Checkout {
                root: worktree_root(repo, &place.to_string_lossy()),
                dir: own_folder.join(place), // An absolute place stands for itself.
                branch: one.branch,
                locked: one.locked,
                outside,
            }
        })
        .collect();
    others.sort_by_cached_key(|one| (one.name().to_lowercase(), one.root.clone()));
    Ok(std::iter::once(own).chain(others).collect())
}

/// A branch, a checkout, or both.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Branch {
    pub name: String,
    pub root: Option<String>, // Its checkout's, and None for a branch with none.
    pub detached: bool,       // A checkout on no branch, named for its folder.
    pub locked: bool,
    pub outside: bool,
}

/// Every checkout, then every local branch that has none.
pub fn branches(project: &Path, repo: &str) -> Result<Vec<Branch>> {
    let checkouts = checkouts(project, repo)?;
    let heads = git::run(
        &repository(project, repo)?,
        &[
            "for-each-ref",
            "--sort=refname",
            "--format=%(refname:lstrip=2)",
            "refs/heads",
        ],
    )?;
    let bare: Vec<Branch> = heads
        .lines()
        .filter(|name| {
            !checkouts
                .iter()
                .any(|one| one.branch.as_deref() == Some(name))
        })
        .map(|name| Branch {
            name: name.to_owned(),
            root: None,
            detached: false,
            locked: false,
            outside: false,
        })
        .collect();
    Ok(checkouts
        .into_iter()
        .map(|one| Branch {
            name: one.name(),
            detached: one.branch.is_none(),
            root: Some(one.root),
            locked: one.locked,
            outside: one.outside,
        })
        .chain(bare)
        .collect())
}

/// Cuts a branch into a worktree of its own, and answers its root. It is cut from `from`, else from the branch origin leads with, else from main.
pub fn create(project: &Path, repo: &str, from: Option<&str>, name: &str) -> Result<String> {
    let primary = repository(project, repo)?;
    git::assert_branch_name(&primary, name)?;
    if git::has_ref(&primary, &format!("refs/heads/{name}")) {
        return Err(Error::Taken(format!("The branch {name} already exists.")));
    }
    let from = from.map_or_else(|| leading_branch(&primary), str::to_owned);
    let start = ref_of(&primary, &from).ok_or_else(|| {
        Error::Invalid(format!(
            "There is no branch {from} to cut a new branch from."
        ))
    })?;
    let (root, dir) = free_folder(project, repo, name)?;
    // Not tracking what it was cut from, where a push would otherwise go.
    git::run(
        &primary,
        &[
            "worktree",
            "add",
            "--no-track",
            "-b",
            name,
            &dir.to_string_lossy(),
            &start,
        ],
    )?;
    Ok(root)
}

/// The root of a branch's checkout, made when it has none: git checks a branch out only once. A branch only on origin is fetched, and tracked.
pub fn open(project: &Path, repo: &str, branch: &str) -> Result<String> {
    let found = checkouts(project, repo)?
        .into_iter()
        .find(|one| one.branch.as_deref() == Some(branch));
    if let Some(found) = found {
        return Ok(found.root);
    }
    let primary = repository(project, repo)?;
    git::assert_branch_name(&primary, branch)?;
    let is_local = git::has_ref(&primary, &format!("refs/heads/{branch}"));
    if !is_local {
        git::fetch(&primary, branch)?;
    }
    let start = ref_of(&primary, branch)
        .ok_or_else(|| Error::NotFound(format!("{repo} has no branch {branch}.")))?;
    let (root, dir) = free_folder(project, repo, branch)?;
    let is_gone = |one: &Listed| one.branch.as_deref() == Some(branch) && !one.is_there();
    if listed(&primary)?.iter().any(is_gone) {
        git::run(&primary, &["worktree", "prune"])?; // Git holds the branch for a folder deleted by hand.
    }
    let dir = dir.to_string_lossy();
    if is_local {
        git::run(&primary, &["worktree", "add", &dir, branch])?;
    } else {
        git::run(
            &primary,
            &["worktree", "add", "--track", "-b", branch, &dir, &start],
        )?;
    }
    Ok(root)
}

/// Takes a worktree off disk, keeping its branch, and answers the folder it was in. Nothing is forced: one with changes or a lock is refused in git's words.
pub fn remove(project: &Path, root: &str) -> Result<PathBuf> {
    let Some((repo, Some(_))) = parse_repo_root(root) else {
        return Err(Error::Invalid(format!(
            "{root} is not a worktree, so it is not removed."
        )));
    };
    let found = checkouts(project, repo)?
        .into_iter()
        .find(|one| one.root == root)
        .ok_or_else(|| Error::NotFound(format!("{root} is not a root of this project.")))?;
    if found.outside {
        return Err(Error::Invalid(format!(
            "{} was made outside the project, at {}, and is left where it is.",
            found.name(),
            found.dir.display()
        )));
    }
    git::run(
        &repository(project, repo)?,
        &["worktree", "remove", &found.dir.to_string_lossy()],
    )?;
    Ok(found.dir)
}
