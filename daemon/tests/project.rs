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
