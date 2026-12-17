mod common;

use brood_daemon::project::*;
use brood_daemon::utils::error::Error;
use common::{add_worktree, git, project_with_a_repository};

#[test]
fn a_repo_name_cannot_hold_a_slash_a_colon_or_start_with_a_dot() {
    for bad in ["", "a/b", "a\\b", "a:b", ".hidden"] {
        assert!(
            matches!(assert_name("repo", bad), Err(Error::Invalid(_))),
            "{bad:?}"
        );
    }
    assert!(assert_name("repo", "site").is_ok());
}

#[test]
fn a_project_is_a_folder_with_a_repos_folder() {
    let dir = tempfile::tempdir().unwrap();
    assert!(assert_project(dir.path()).is_err());
    create_repo(dir.path(), "site").unwrap();
    assert!(assert_project(dir.path()).is_ok());
}

#[test]
fn repos_are_made_listed_found_and_deleted_with_their_worktrees() {
    let dir = tempfile::tempdir().unwrap();
    let project = dir.path();
    assert!(repos(project).unwrap().is_empty());
    create_repo(project, "site").unwrap();
    assert!(matches!(create_repo(project, "site"), Err(Error::Taken(_))));
    std::fs::create_dir_all(project.join(REPOS_FOLDER).join(".hidden")).unwrap();
    assert_eq!(repos(project).unwrap(), ["site"]);
    assert_eq!(
        checkout(project, "site").unwrap(),
        primary_of(project, "site")
    );
    assert!(matches!(checkout(project, "api"), Err(Error::NotFound(_))));
    let worktrees = worktrees_of(project, "site");
    std::fs::create_dir_all(&worktrees).unwrap();
    delete_repo(project, "site").unwrap();
    assert!(!worktrees.exists() && repos(project).unwrap().is_empty());
}

#[test]
fn the_roots_of_a_project_are_its_notes_then_each_repo() {
    let dir = tempfile::tempdir().unwrap();
    let project = dir.path().join("handbook");
    create_repo(&project, "site").unwrap();
    create_repo(&project, "api").unwrap();
    let roots = roots(&project).unwrap();
    let names: Vec<_> = roots
        .iter()
        .map(|root| (root.name.as_str(), root.label.as_str()))
        .collect();
    assert_eq!(
        names,
        [
            (PROJECT_ROOT, "handbook"),
            ("repo:api", "api"),
            ("repo:site", "site")
        ]
    );
    assert_eq!(roots[2].dir, primary_of(&project, "site"));
}

#[test]
fn a_project_is_made_in_its_parent_with_a_repos_folder_and_is_never_adopted() {
    let dir = tempfile::tempdir().unwrap();
    let made = create_project(dir.path(), "handbook").unwrap();
    assert_eq!(made, dir.path().join("handbook"));
    assert!(assert_project(&made).is_ok());
    assert!(matches!(
        create_project(dir.path(), "handbook"),
        Err(Error::Taken(_))
    ));
    assert!(matches!(
        create_project(dir.path(), "a/b"),
        Err(Error::Invalid(_))
    ));
    assert!(matches!(
        create_project(dir.path(), ""),
        Err(Error::Invalid(_))
    ));
}

#[test]
fn a_repos_worktrees_are_roots_after_it_ordered_by_branch_wherever_they_were_made() {
    let (dir, project) = project_with_a_repository();
    create_repo(&project, "api").unwrap();
    let outside = std::fs::canonicalize(dir.path()).unwrap().join("away");
    add_worktree(&project, "apple", &outside);
    let worktrees = worktrees_of(&project, "site");
    add_worktree(&project, "zebra", &worktrees.join("zebra"));
    add_worktree(&project, "feat/login", &worktrees.join("feat-login"));
    git(
        &worktrees.join("zebra"),
        &["checkout", "--quiet", "--detach"],
    );
    let roots = roots(&project).unwrap();
    let outside_root = format!("repo:site:{}", outside.display());
    let read: Vec<_> = roots
        .iter()
        .map(|root| {
            (
                root.name.as_str(),
                root.label.as_str(),
                root.branch.as_deref(),
            )
        })
        .collect();
    assert_eq!(
        read,
        [
            (PROJECT_ROOT, "handbook", None),
            ("repo:api", "api", None),
            ("repo:site", "site", Some("main")),
            (outside_root.as_str(), "apple", Some("apple")),
            ("repo:site:feat-login", "feat/login", Some("feat/login")),
            ("repo:site:zebra", "zebra", Some("")),
        ]
    );
    for root in &roots {
        assert_eq!(root_dir(&project, &root.name).unwrap(), root.dir);
    }
}

#[test]
fn a_root_names_only_a_folder_git_lists_as_its_repos_checkout() {
    let (dir, project) = project_with_a_repository();
    std::fs::create_dir_all(worktrees_of(&project, "site").join("stray")).unwrap();
    for name in [
        format!("repo:site:{}", dir.path().display()),
        format!("repo:site:{}", primary_of(&project, "site").display()),
        "repo:site:/etc".into(),
        "repo:site:..".into(),
        "repo:site:stray".into(),
        "repo:site:".into(),
        "repo:gone:stray".into(),
        "site".into(),
    ] {
        assert!(root_dir(&project, &name).is_err(), "{name}");
    }
}

#[test]
fn a_repo_git_cannot_read_is_still_a_root() {
    let dir = tempfile::tempdir().unwrap();
    create_repo(dir.path(), "site").unwrap();
    std::fs::create_dir(primary_of(dir.path(), "site").join(".git")).unwrap();
    let roots = roots(dir.path()).unwrap();
    assert_eq!(roots.len(), 2);
    assert_eq!(
        (roots[1].name.as_str(), roots[1].branch.as_deref()),
        ("repo:site", None)
    );
}

#[cfg(unix)]
#[test]
fn a_project_reached_through_a_link_names_its_worktrees_by_their_folder() {
    let (dir, project) = project_with_a_repository();
    add_worktree(
        &project,
        "feature",
        &worktrees_of(&project, "site").join("feature"),
    );
    let link = dir.path().join("link");
    std::os::unix::fs::symlink(&project, &link).unwrap();
    let roots = roots(&link).unwrap();
    assert_eq!(roots[2].name, "repo:site:feature");
    assert_eq!(roots[2].dir, worktrees_of(&link, "site").join("feature"));
}

#[test]
fn a_projects_worktrees_follow_it_to_a_new_folder() {
    let (_dir, project) = project_with_a_repository();
    add_worktree(
        &project,
        "feature",
        &worktrees_of(&project, "site").join("feature"),
    );
    let moved = project.with_file_name("manual");
    std::fs::rename(&project, &moved).unwrap();
    relocated(&moved).unwrap();
    assert_eq!(
        root_dir(&moved, "repo:site:feature").unwrap(),
        worktrees_of(&moved, "site").join("feature")
    );
}

#[test]
fn a_repo_starts_plain_new_or_cloned_and_one_that_fails_is_taken_away() {
    let dir = tempfile::tempdir().unwrap();
    let project = std::fs::canonicalize(dir.path()).unwrap();
    let subjects = |name: &str| git(&primary_of(&project, name), &["log", "--format=%s"]);
    git(&project, &["--version"]); // Sets up the test's git identity before the daemon's first commit.

    start_repo(&project, "notes", &RepoStart::Plain).unwrap();
    let readme = std::fs::read_to_string(primary_of(&project, "notes").join("README.md")).unwrap();
    assert_eq!(readme, "# notes\n");
    assert!(!primary_of(&project, "notes").join(".git").exists());

    start_repo(&project, "api", &RepoStart::Local).unwrap();
    assert_eq!(subjects("api"), "brood: create repo api");

    let remote = primary_of(&project, "api").to_string_lossy().into_owned();
    start_repo(&project, "copy", &RepoStart::Remote(&remote)).unwrap();
    assert_eq!(subjects("copy"), "brood: create repo api");

    let empty = dir.path().join("empty.git");
    std::fs::create_dir(&empty).unwrap();
    git(&empty, &["init", "--quiet", "--bare"]);
    start_repo(
        &project,
        "fresh",
        &RepoStart::Remote(&empty.to_string_lossy()),
    )
    .unwrap();
    assert_eq!(subjects("fresh"), "brood: create repo fresh");

    assert!(start_repo(&project, "broken", &RepoStart::Remote("/nowhere")).is_err());
    assert!(!primary_of(&project, "broken").exists());
    assert!(matches!(
        start_repo(&project, "api", &RepoStart::Plain),
        Err(Error::Taken(_))
    ));
    assert_eq!(subjects("api"), "brood: create repo api");
}
