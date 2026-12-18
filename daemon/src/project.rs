//! How a project folder is laid out: a project is its own notes and a .repos folder holding each repo's primary checkout, .repos/<repo>; a branch's own checkouts are in .brood/worktrees/<repo>.

use crate::utils::error::{Error, Result};
use crate::utils::fs::if_present;
use crate::utils::git;
use crate::worktree::{checkouts, Checkout};
use std::path::{Path, PathBuf};

/// The name of the root that is the project's own notes; a repo's root is `repo:<name>`, and a worktree's `repo:<name>:<folder>`.
pub const PROJECT_ROOT: &str = "project";

const REPO_PREFIX: &str = "repo:";

/// A folder the sidebar shows files of: the project's notes, or one checkout of a repo.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Root {
    pub name: String,
    pub label: String,
    pub dir: PathBuf,
    pub branch: Option<String>, // What a repository's checkout is on, empty when that is no branch; None for a folder of no repository.
}

impl Root {
    fn of(checkout: Checkout) -> Root {
        Root {
            label: checkout.name(),
            name: checkout.root,
            dir: checkout.dir,
            branch: Some(checkout.branch.unwrap_or_default()),
        }
    }
}

pub fn repo_root(repo: &str) -> String {
    format!("{REPO_PREFIX}{repo}")
}

/// A worktree is named for its folder in the repo's worktrees folder, or for its whole path when it is anywhere else. Its branch can change under it.
pub fn worktree_root(repo: &str, folder: &str) -> String {
    format!("{REPO_PREFIX}{repo}:{folder}")
}

/// The repo a root is a checkout of, and the folder of a worktree's; None for the notes.
/// The folders a root leaves out of its files, and that cannot be deleted from it.
pub fn left_out_of(root: &str) -> &'static [&'static str] {
    if root == PROJECT_ROOT {
        &PROJECT_LEFT_OUT
    } else {
        &[]
    }
}

pub fn parse_repo_root(root: &str) -> Option<(&str, Option<&str>)> {
    let rest = root.strip_prefix(REPO_PREFIX)?;
    Some(match rest.split_once(':') {
        Some((repo, folder)) => (repo, Some(folder)),
        None => (rest, None),
    })
}

pub const REPOS_FOLDER: &str = ".repos";
pub const CONTEXT_FOLDER: &str = ".brood";
/// Left out of the project's own notes, since each holds roots of its own.
const PROJECT_LEFT_OUT: [&str; 2] = [REPOS_FOLDER, CONTEXT_FOLDER];
/// Inside the context folder, and each holds a folder for each repo.
pub const WORKTREES_FOLDER: &str = "worktrees";
pub const ASLEEP_FOLDER: &str = "asleep";

/// The folder holding a repo's worktrees: .brood/worktrees/<repo>.
pub fn worktrees_of(project: &Path, repo: &str) -> PathBuf {
    project
        .join(CONTEXT_FOLDER)
        .join(WORKTREES_FOLDER)
        .join(repo)
}

/// The folder holding a repo's sleeping worktrees: .brood/asleep/<repo>.
pub fn asleep_of(project: &Path, repo: &str) -> PathBuf {
    project.join(CONTEXT_FOLDER).join(ASLEEP_FOLDER).join(repo)
}

/// Refuses a name that cannot be a folder's of its own, or that brood would hide.
pub fn assert_name(what: &str, name: &str) -> Result<()> {
    if name.is_empty() {
        Err(Error::Invalid(format!("A {what} needs a name.")))
    } else if name.contains(['/', '\\']) {
        Err(Error::Invalid(format!(
            "A {what} name cannot hold a slash."
        )))
    } else if name.contains(':') {
        Err(Error::Invalid(format!(
            "A {what} name cannot hold a colon."
        )))
    } else if name.starts_with('.') {
        Err(Error::Invalid(format!(
            "A {what} name cannot start with a dot."
        )))
    } else {
        Ok(())
    }
}

/// Refuses a folder that is not a brood project: one is a folder of notes with its repos in .repos.
pub fn assert_project(project: &Path) -> Result<()> {
    match if_present(std::fs::metadata(project.join(REPOS_FOLDER)))? {
        Some(info) if info.is_dir() => Ok(()),
        _ => Err(Error::Invalid(format!(
            "{} is not a brood project: it has no {REPOS_FOLDER} folder.",
            project.display()
        ))),
    }
}

/// Makes a project's folder in `parent`, with its .repos, and answers it. A folder already there is refused rather than adopted.
pub fn create_project(parent: &Path, name: &str) -> Result<PathBuf> {
    assert_name("project", name)?;
    let dir = parent.join(name);
    match std::fs::create_dir(&dir) {
        Ok(()) => {}
        Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => {
            return Err(Error::Taken(format!("{name} already exists.")))
        }
        Err(e) => return Err(e.into()),
    }
    if let Err(e) = std::fs::create_dir(dir.join(REPOS_FOLDER)) {
        let _ = std::fs::remove_dir_all(&dir);
        return Err(e.into());
    }
    Ok(dir)
}

/// Gives a project the folder brood keeps its context in.
pub fn prepare(project: &Path) -> Result<()> {
    Ok(std::fs::create_dir_all(project.join(CONTEXT_FOLDER))?)
}

/// The name of every repo in the project, by its spelling on disk, which is the only spelling a name is matched against: a case-insensitive disk would otherwise answer to "FOO" for "Foo" and the config would keep both.
pub fn repos(project: &Path) -> Result<Vec<String>> {
    let Some(found) = if_present(std::fs::read_dir(project.join(REPOS_FOLDER)))? else {
        return Ok(vec![]);
    };
    let mut names = vec![];
    for item in found {
        let item = item?;
        let name = item.file_name().to_string_lossy().into_owned();
        if item.file_type()?.is_dir() && !name.starts_with('.') {
            names.push(name);
        }
    }
    names.sort();
    Ok(names)
}

/// The folder holding a repo's own files, unchecked: .repos/<name>.
pub fn primary_of(project: &Path, name: &str) -> PathBuf {
    project.join(REPOS_FOLDER).join(name)
}

/// The folder holding a repo's files, its primary checkout, refused when there is no such repo.
pub fn checkout(project: &Path, name: &str) -> Result<PathBuf> {
    assert_name("repo", name)?;
    if !repos(project)?.iter().any(|repo| repo == name) {
        return Err(Error::NotFound(format!("There is no repo named {name}.")));
    }
    Ok(primary_of(project, name))
}

/// Makes the repo's folder, empty, which is its primary checkout.
pub fn create_repo(project: &Path, name: &str) -> Result<PathBuf> {
    assert_name("repo", name)?;
    std::fs::create_dir_all(project.join(REPOS_FOLDER))?;
    let dir = primary_of(project, name);
    match std::fs::create_dir(&dir) {
        Ok(()) => Ok(dir),
        Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => {
            Err(Error::Taken(format!("{name} already exists.")))
        }
        Err(e) => Err(e.into()),
    }
}

/// How a new repo starts: a plain folder, a repository of its own, or a clone of a remote.
pub enum RepoStart<'a> {
    Plain,
    Local,
    Remote(&'a str),
}

/// A new repo's first contents: a remote's as they are, or else a README, in a first commit when it is a repository. A remote with no commits yet is started as a local one is, pointing at it.
fn fill_repo(dir: &Path, name: &str, start: &RepoStart) -> Result<()> {
    if let RepoStart::Remote(url) = start {
        git::run(dir, &["clone", "--quiet", "--", url, "."])?;
        if git::has_ref(dir, "HEAD") {
            return Ok(());
        }
    }
    std::fs::write(dir.join("README.md"), format!("# {name}\n"))?;
    if matches!(start, RepoStart::Plain) {
        return Ok(());
    }
    if !git::is_repository(dir) {
        git::run(dir, &["init", "--quiet", "--initial-branch=main"])?;
    }
    git::run(dir, &["add", "README.md"])?;
    let message = format!("brood: create repo {name}");
    git::run(dir, &["commit", "--quiet", "--message", &message])?;
    Ok(())
}

/// Makes a repo and fills it; one that cannot be filled is taken away again.
pub fn start_repo(project: &Path, name: &str, start: &RepoStart) -> Result<PathBuf> {
    if let RepoStart::Remote(url) = start {
        if url.is_empty() || url.starts_with('-') {
            return Err(Error::Invalid(
                "A repo cloned from a remote needs its URL, which cannot start with a dash.".into(),
            ));
        }
    }
    let dir = create_repo(project, name)?;
    if let Err(e) = fill_repo(&dir, name, start) {
        let _ = std::fs::remove_dir_all(&dir);
        return Err(e);
    }
    Ok(dir)
}

/// Takes a repo's folder in .repos and its worktrees and sleeping worktrees in .brood with it.
pub fn delete_repo(project: &Path, name: &str) -> Result<()> {
    let dir = checkout(project, name)?;
    std::fs::remove_dir_all(dir)?;
    for folder in [worktrees_of(project, name), asleep_of(project, name)] {
        if_present(std::fs::remove_dir_all(folder))?;
    }
    Ok(())
}

/// The project's notes and then each repo's own checkout, with nothing asked of git.
pub fn primary_roots(project: &Path) -> Result<Vec<Root>> {
    let mut roots = vec![Root {
        name: PROJECT_ROOT.into(),
        label: project
            .file_name()
            .map_or_else(String::new, |name| name.to_string_lossy().into_owned()),
        dir: project.to_path_buf(),
        branch: None,
    }];
    for repo in repos(project)? {
        roots.push(Root {
            name: repo_root(&repo),
            dir: primary_of(project, &repo),
            label: repo,
            branch: None,
        });
    }
    Ok(roots)
}

/// The roots of a project: its notes first, and then each repo's own checkout with its worktrees after it. A repo git cannot read shows its own checkout alone.
pub fn roots(project: &Path) -> Result<Vec<Root>> {
    let mut roots = vec![];
    for mut root in primary_roots(project)? {
        let repo = root.label.clone();
        let is_repository = root.name != PROJECT_ROOT && git::is_repository(&root.dir);
        let read = is_repository
            .then(|| checkouts(project, &repo).ok())
            .flatten();
        let mut all = read.unwrap_or_default().into_iter().map(Root::of);
        if let Some(own) = all.next() {
            root.branch = own.branch;
        }
        roots.push(root);
        roots.extend(all);
    }
    Ok(roots)
}

/// The folder of one root of a project. A worktree's is one git lists as a checkout of its repo, so a root cannot name just any folder.
pub fn root_dir(project: &Path, name: &str) -> Result<PathBuf> {
    let missing = || Error::NotFound(format!("{name} is not a root of this project."));
    if let Some((repo, Some(_))) = parse_repo_root(name) {
        return checkouts(project, repo)?
            .into_iter()
            .find(|one| one.root == name)
            .map(|one| one.dir)
            .ok_or_else(missing);
    }
    primary_roots(project)?
        .into_iter()
        .find(|root| root.name == name)
        .map(|root| root.dir)
        .ok_or_else(missing)
}

/// Tells git where a project's checkouts went after its folder was moved: a branch's worktree keeps the primary checkout's path and the primary keeps the worktree's, so each repo is repaired from its primary with the worktrees now beside the project. A repo that is not under git has nothing to repair.
pub fn relocated(project: &Path) -> Result<()> {
    for repo in repos(project)? {
        let primary = primary_of(project, &repo);
        if !primary.join(".git").exists() {
            continue;
        }
        let Some(found) = if_present(std::fs::read_dir(worktrees_of(project, &repo)))? else {
            continue;
        };
        let mut moved = vec![];
        for item in found {
            let item = item?;
            if item.file_type()?.is_dir() {
                moved.push(item.path());
            }
        }
        let moved: Vec<_> = moved.iter().map(|path| path.to_string_lossy()).collect();
        let mut repair = vec!["worktree", "repair"];
        repair.extend(moved.iter().map(AsRef::as_ref));
        git::run(&primary, &repair).map_err(|refusal| {
            Error::Io(std::io::Error::other(format!(
                "git could not follow {repo}'s worktrees to their new folder: {refusal}"
            )))
        })?;
    }
    Ok(())
}
