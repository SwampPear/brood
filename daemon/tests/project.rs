use brood_daemon::project::*;
use brood_daemon::utils::error::Error;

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
    let worktrees = project.join(WORKTREES_FOLDER).join("site");
    std::fs::create_dir_all(&worktrees).unwrap();
    delete_repo(project, "site").unwrap();
    assert!(!worktrees.exists() && repos(project).unwrap().is_empty());
}
