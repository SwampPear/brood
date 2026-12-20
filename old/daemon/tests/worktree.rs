mod common;

use brood_daemon::project::{checkout, primary_of, worktrees_of};
use brood_daemon::utils::error::{Error, Result};
use brood_daemon::worktree::*;
use common::{add_worktree, git, project_with_a_repository, repository};
use std::path::Path;

fn refusal<T: std::fmt::Debug>(result: Result<T>) -> String {
    result.unwrap_err().to_string()
}

fn names(project: &Path) -> Vec<String> {
    let checkouts = checkouts(project, "site").unwrap();
    checkouts.iter().map(Checkout::name).collect()
}

#[test]
fn a_branch_is_cut_into_a_folder_of_its_own_with_each_slash_a_dash() {
    let (_dir, project) = project_with_a_repository();
    let root = create(&project, "site", None, "feat/login").unwrap();
    assert_eq!(root, "repo:site:feat-login");
    let folder = project.join(".brood/worktrees/site/feat-login");
    assert_eq!(git(&folder, &["branch", "--show-current"]), "feat/login");
    assert!(folder.join("readme.md").exists());
}

#[test]
fn a_branch_is_cut_from_the_one_named_else_from_the_one_origin_leads_with() {
    let (dir, project) = project_with_a_repository();
    let origin = dir.path().join("origin");
    repository(&origin);
    git(&origin, &["checkout", "--quiet", "-b", "trunk"]);
    std::fs::write(origin.join("trunk.md"), "x").unwrap();
    git(&origin, &["add", "."]);
    git(&origin, &["commit", "--quiet", "--message=trunk"]);
    let site = primary_of(&project, "site");
    git(
        &site,
        &["remote", "add", "origin", &origin.to_string_lossy()],
    );
    git(&site, &["fetch", "--quiet", "origin"]);
    git(&site, &["remote", "set-head", "origin", "trunk"]);

    create(&project, "site", None, "from-trunk").unwrap();
    create(&project, "site", Some("main"), "from-main").unwrap();
    let worktrees = worktrees_of(&project, "site");
    assert!(worktrees.join("from-trunk/trunk.md").exists());
    assert!(!worktrees.join("from-main/trunk.md").exists());
    assert_eq!(
        git(
            &site,
            &[
                "for-each-ref",
                "--format=%(upstream)",
                "refs/heads/from-trunk"
            ]
        ),
        ""
    );
    assert_eq!(
        refusal(create(&project, "site", Some("gone"), "another")),
        "There is no branch gone to cut a new branch from."
    );
}

#[test]
fn a_taken_branch_a_taken_folder_and_a_bad_name_are_refused() {
    let (_dir, project) = project_with_a_repository();
    create(&project, "site", None, "feat/login").unwrap();
    assert!(matches!(
        create(&project, "site", None, "feat/login"),
        Err(Error::Taken(_))
    ));
    assert!(matches!(
        create(&project, "site", None, "feat-login"),
        Err(Error::Taken(_))
    ));
    for bad in ["", "-d", "--force", "bad..name", "a b", "@{-1}", "a:b"] {
        assert!(
            matches!(create(&project, "site", None, bad), Err(Error::Invalid(_))),
            "{bad:?}"
        );
        assert!(
            matches!(open(&project, "site", bad), Err(Error::Invalid(_))),
            "{bad:?}"
        );
    }
    assert_eq!(names(&project), ["main", "feat/login"]);
}

#[test]
fn a_plain_folder_has_nothing_to_branch() {
    let dir = tempfile::tempdir().unwrap();
    std::fs::create_dir_all(dir.path().join(".repos/papers")).unwrap();
    assert_eq!(
        refusal(branches(dir.path(), "papers")),
        "papers is a plain folder, with no git to branch."
    );
    assert!(matches!(
        create(dir.path(), "papers", None, "draft"),
        Err(Error::Invalid(_))
    ));
}

#[test]
fn opening_a_branch_answers_its_checkout_or_makes_one() {
    let (_dir, project) = project_with_a_repository();
    git(&primary_of(&project, "site"), &["branch", "idle"]);
    assert_eq!(open(&project, "site", "main").unwrap(), "repo:site");
    assert_eq!(open(&project, "site", "idle").unwrap(), "repo:site:idle");
    assert_eq!(open(&project, "site", "idle").unwrap(), "repo:site:idle");
    assert!(matches!(
        open(&project, "site", "nowhere"),
        Err(Error::NotFound(_))
    ));
}

#[test]
fn a_branch_whose_folder_was_deleted_by_hand_is_opened_again() {
    let (_dir, project) = project_with_a_repository();
    create(&project, "site", None, "feature").unwrap();
    let folder = worktrees_of(&project, "site").join("feature");
    std::fs::remove_dir_all(&folder).unwrap();
    assert_eq!(names(&project), ["main"]);
    assert_eq!(
        open(&project, "site", "feature").unwrap(),
        "repo:site:feature"
    );
    assert!(folder.join("readme.md").exists());
}

#[test]
fn a_branch_only_on_origin_is_fetched_and_tracked() {
    let (dir, project) = project_with_a_repository();
    let origin = dir.path().join("origin");
    repository(&origin);
    git(&origin, &["branch", "theirs"]);
    let site = primary_of(&project, "site");
    git(
        &site,
        &["remote", "add", "origin", &origin.to_string_lossy()],
    );
    assert_eq!(
        open(&project, "site", "theirs").unwrap(),
        "repo:site:theirs"
    );
    let folder = worktrees_of(&project, "site").join("theirs");
    assert_eq!(
        git(&folder, &["rev-parse", "--abbrev-ref", "@{upstream}"]),
        "origin/theirs"
    );
}

#[test]
fn branches_are_the_checkouts_and_then_the_local_branches_with_none() {
    let (dir, project) = project_with_a_repository();
    let site = primary_of(&project, "site");
    git(&site, &["branch", "idle"]);
    create(&project, "site", None, "feature").unwrap();
    let outside = std::fs::canonicalize(dir.path()).unwrap().join("far");
    add_worktree(&project, "far", &outside);
    git(
        &site,
        &["worktree", "lock", "../../.brood/worktrees/site/feature"],
    );
    let branch = |name: &str, root: Option<String>| Branch {
        name: name.into(),
        root,
        detached: false,
        locked: name == "feature",
        outside: name == "far",
    };
    assert_eq!(
        branches(&project, "site").unwrap(),
        [
            branch("main", Some("repo:site".into())),
            branch("far", Some(format!("repo:site:{}", outside.display()))),
            branch("feature", Some("repo:site:feature".into())),
            branch("idle", None),
        ]
    );
}

#[test]
fn a_detached_checkout_is_named_for_its_folder() {
    let (_dir, project) = project_with_a_repository();
    let folder = worktrees_of(&project, "site").join("review");
    git(
        &primary_of(&project, "site"),
        &[
            "worktree",
            "add",
            "--quiet",
            "--detach",
            &folder.to_string_lossy(),
        ],
    );
    let found = branches(&project, "site").unwrap().remove(1);
    assert_eq!(found.name, "review");
    assert_eq!(found.root.as_deref(), Some("repo:site:review"));
    assert!(found.detached);
}

#[test]
fn removing_takes_the_folder_and_keeps_the_branch() {
    let (_dir, project) = project_with_a_repository();
    let root = create(&project, "site", None, "feature").unwrap();
    let folder = remove(&project, &root).unwrap();
    assert_eq!(folder, worktrees_of(&project, "site").join("feature"));
    assert!(!folder.exists());
    let branches = branches(&project, "site").unwrap();
    assert!(branches
        .iter()
        .any(|one| one.name == "feature" && one.root.is_none()));
}

#[test]
fn a_repos_own_checkout_one_with_changes_a_locked_one_and_one_outside_are_not_removed() {
    let (dir, project) = project_with_a_repository();
    for root in ["repo:site", "project"] {
        assert!(matches!(remove(&project, root), Err(Error::Invalid(_))));
    }
    assert!(matches!(
        remove(&project, "repo:site:nowhere"),
        Err(Error::NotFound(_))
    ));

    let root = create(&project, "site", None, "feature").unwrap();
    let folder = worktrees_of(&project, "site").join("feature");
    std::fs::write(folder.join("draft.md"), "draft").unwrap();
    assert!(refusal(remove(&project, &root)).contains("untracked"));
    assert!(folder.join("draft.md").exists());
    std::fs::remove_file(folder.join("draft.md")).unwrap();
    git(&folder, &["worktree", "lock", "."]);
    assert!(refusal(remove(&project, &root)).contains("locked"));

    let outside = std::fs::canonicalize(dir.path()).unwrap().join("far");
    add_worktree(&project, "far", &outside);
    let root = format!("repo:site:{}", outside.display());
    assert!(refusal(remove(&project, &root)).contains("made outside the project"));
    assert!(folder.exists() && outside.exists());
    assert!(checkout(&project, "site").unwrap().exists());
}
