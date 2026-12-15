use brood_daemon::config::*;
use serde_json::Value;
use std::collections::BTreeMap;
use std::path::Path;

fn write(file: &Path, body: &str) {
    std::fs::write(file, body).unwrap();
}

fn noop(_: &mut Config) -> brood_daemon::utils::error::Result<()> {
    Ok(())
}

#[test]
fn a_missing_file_is_a_first_run() {
    let dir = tempfile::tempdir().unwrap();
    let store = Store::open(dir.path().join("config.json")).unwrap();
    let held = store.config();
    assert!(
        store.set_aside.is_none()
            && held.profile.is_none()
            && held.open_project.is_none()
            && held.profiles.is_empty()
    );
}

#[test]
fn a_malformed_file_is_set_aside_before_anything_writes_over_it() {
    let dir = tempfile::tempdir().unwrap();
    let file = dir.path().join("config.json");
    write(&file, "{not json");
    let store = Store::open(&file).unwrap();
    assert!(store.config().profile.is_none());
    store.update(noop).unwrap();
    assert_eq!(
        std::fs::read_to_string(store.set_aside.as_ref().unwrap()).unwrap(),
        "{not json"
    );
}

#[test]
fn an_update_is_read_back_by_the_next_run() {
    let dir = tempfile::tempdir().unwrap();
    let file = dir.path().join("config.json");
    let store = Store::open(&file).unwrap();
    let project = "/somewhere/handbook";
    store
        .update(|next| {
            next.profile = Some("you".into());
            next.profiles = vec![Profile {
                name: "you".into(),
                color: "#c084fc".into(),
                theme: DEFAULT_THEME.into(),
                terminal_agent_commands: BTreeMap::from([("claude".into(), "claude".into())]),
                ..Default::default()
            }];
            next.open_project = Some(project.into());
            next.project_folders = vec![project.into(), "/elsewhere/diary".into()];
            Ok(())
        })
        .unwrap();
    let held = Store::open(&file).unwrap().config();
    assert_eq!(held.open_project.as_deref(), Some(project));
    assert_eq!(held.open_project_name().as_deref(), Some("handbook"));
    assert_eq!(held.project_folders[1], "/elsewhere/diary");
    assert_eq!(held.profiles[0].terminal_agent_commands["claude"], "claude");
    assert_eq!(held.project_folder("diary"), Some("/elsewhere/diary"));
}

#[test]
fn a_profile_saved_before_a_setting_existed_opens_on_its_default_and_forgets_terminal_agents_that_are_gone(
) {
    let you = Profile {
        name: "you".into(),
        color: "#c084fc".into(),
        ..Default::default()
    }
    .with_defaults();
    assert!(
        you.theme == DEFAULT_THEME
            && you.color == "#c084fc"
            && you.terminal_agent_commands.is_empty()
    );
    assert_eq!(you.sleep_after_days, Some(DEFAULT_SLEEP_AFTER_DAYS));
    let work = Profile {
        name: "work".into(),
        terminal_agent_commands: BTreeMap::from([
            ("muse".into(), "muse".into()),
            ("gone".into(), "x".into()),
        ]),
        ..Default::default()
    }
    .with_defaults();
    assert_eq!(
        work.terminal_agent_commands,
        BTreeMap::from([("muse".into(), "muse".into())])
    );
}

#[test]
fn every_terminal_agent_is_nudged_unless_the_profile_switched_it_off() {
    let saved = Profile {
        name: "you".into(),
        nudges: BTreeMap::from([
            ("codex".into(), true),
            ("muse".into(), false),
            ("gone".into(), false),
        ]),
        ..Default::default()
    }
    .with_defaults();
    assert_eq!(saved.nudges, BTreeMap::from([("muse".into(), false)]));
    assert!(saved.nudges_on("claude") && saved.nudges_on("codex") && !saved.nudges_on("muse"));
}

#[test]
fn a_config_from_before_projects_were_folders_keeps_its_profiles_and_no_projects() {
    let dir = tempfile::tempdir().unwrap();
    let file = dir.path().join("config.json");
    write(
        &file,
        r##"{"profile":"you","project":"vault","recentProjects":["vault"],"projects":[{"name":"vault","path":"/somewhere/vault"}],"profiles":[{"name":"you","color":"#c084fc"}],"openProjects":{"you":"vault"},"openWorktrees":{"/somewhere/vault#api":["feature"]}}"##,
    );
    let store = Store::open(&file).unwrap();
    let held = store.config();
    assert_eq!(held.profile.as_deref(), Some("you"));
    assert!(
        held.profiles.len() == 1 && held.open_project.is_none() && held.project_folders.is_empty()
    );
    assert_eq!(held.open_worktrees["/somewhere/vault#api"].len(), 1);
    store.update(noop).unwrap();
    let saved: Value = serde_json::from_str(&std::fs::read_to_string(&file).unwrap()).unwrap();
    for key in ["project", "recentProjects", "projects", "openProjects"] {
        assert!(
            saved.get(key).is_none(),
            "the saved file should not keep {key}: {saved}"
        );
    }
}

#[test]
fn a_config_whose_profile_is_not_listed_opens_with_no_profile() {
    let dir = tempfile::tempdir().unwrap();
    let file = dir.path().join("config.json");
    write(
        &file,
        r#"{"profile":"Michael","openProjects":{"Michael":"liquid"},"openWorktrees":{},"repos":{}}"#,
    );
    let held = Store::open(&file).unwrap().config();
    assert!(held.profile.is_none() && held.profiles.is_empty() && held.open_project.is_none());
}

#[test]
fn ensure_lays_out_an_empty_settings_file() {
    let dir = tempfile::tempdir().unwrap();
    let dir = dir.path().join("brood");
    let user_data = ensure_user_data_dir(&dir).unwrap();
    assert_eq!(user_data.settings_file(), dir.join("User/settings.json"));
    assert_eq!(user_data.config_file(), dir.join("config.json"));
    assert_eq!(
        std::fs::read_to_string(user_data.settings_file()).unwrap(),
        "{}\n"
    );
}

#[test]
fn ensure_leaves_existing_settings_alone() {
    let dir = tempfile::tempdir().unwrap();
    let first = ensure_user_data_dir(dir.path()).unwrap();
    write(&first.settings_file(), r#"{"theme":"dark"}"#);
    ensure_user_data_dir(dir.path()).unwrap();
    assert_eq!(
        std::fs::read_to_string(first.settings_file()).unwrap(),
        r#"{"theme":"dark"}"#
    );
}

#[test]
fn default_sits_in_the_user_config_dir() {
    let xdg = tempfile::tempdir().unwrap();
    let home = tempfile::tempdir().unwrap();
    std::env::set_var("XDG_CONFIG_HOME", xdg.path());
    std::env::set_var("HOME", home.path());
    let expected = if cfg!(target_os = "macos") {
        home.path().join("Library/Application Support")
    } else {
        xdg.path().to_path_buf()
    };
    std::env::remove_var("BROOD_USER_DATA_DIR");
    assert_eq!(default_user_data_dir().unwrap(), expected.join("brood"));
    std::env::set_var("BROOD_USER_DATA_DIR", home.path().join("scratch"));
    assert_eq!(
        default_user_data_dir().unwrap(),
        home.path().join("scratch")
    );
    std::env::remove_var("BROOD_USER_DATA_DIR");
}

#[test]
fn a_store_opens_in_a_user_data_dir() {
    let dir = tempfile::tempdir().unwrap();
    let user_data = ensure_user_data_dir(dir.path()).unwrap();
    let store = Store::open_in(&user_data).unwrap();
    store.update(noop).unwrap();
    assert!(user_data.config_file().exists());
}

#[test]
fn moving_a_project_carries_what_each_of_its_repos_saved_and_leaves_other_projects_alone() {
    let mut held = Config::default();
    held.open_worktrees
        .insert(repo_key("/old", "site"), vec!["main".into()]);
    held.repos.insert(
        repo_key("/old", "site"),
        RepoSettings {
            default_branch: "trunk".into(),
        },
    );
    held.repos.insert(
        repo_key("/older", "site"),
        RepoSettings {
            default_branch: "kept".into(),
        },
    );
    held.move_project_repos("/old", "/new");
    assert_eq!(held.open_worktrees[&repo_key("/new", "site")][0], "main");
    assert_eq!(
        held.repos[&repo_key("/new", "site")].default_branch,
        "trunk"
    );
    assert!(held.open_worktrees.len() == 1 && held.repos.len() == 2);
    assert_eq!(
        held.repos[&repo_key("/older", "site")].default_branch,
        "kept"
    );
    held.move_project_repos("/new", "");
    assert!(held.open_worktrees.is_empty() && held.repos.len() == 1);
}

#[test]
fn renaming_a_repo_carries_what_it_saved_and_an_empty_name_forgets_it() {
    let mut held = Config::default();
    held.open_worktrees
        .insert(repo_key("/project", "site"), vec!["main".into()]);
    held.repos.insert(
        repo_key("/project", "site"),
        RepoSettings {
            default_branch: "trunk".into(),
        },
    );
    held.rename_repo(&repo_key("/project", "site"), &repo_key("/project", "web"));
    assert_eq!(held.open_worktrees[&repo_key("/project", "web")][0], "main");
    assert_eq!(
        held.repos[&repo_key("/project", "web")].default_branch,
        "trunk"
    );
    assert!(held.open_worktrees.len() == 1 && held.repos.len() == 1);
    held.rename_repo(&repo_key("/project", "web"), "");
    assert!(held.open_worktrees.is_empty() && held.repos.is_empty());
}

#[test]
fn a_config_from_before_terminal_agent_keys_were_renamed_keeps_its_lines() {
    let dir = tempfile::tempdir().unwrap();
    let file = dir.path().join("config.json");
    write(
        &file,
        r#"{"profile":"you","profiles":[{"name":"you","agentCommands":{"codex":"codex --yolo"}}]}"#,
    );
    let store = Store::open(&file).unwrap();
    assert_eq!(
        store.config().profiles[0].terminal_agent_commands["codex"],
        "codex --yolo"
    );
    store.update(noop).unwrap();
    let body = std::fs::read_to_string(&file).unwrap();
    assert!(
        !body.contains(r#""agentCommands""#) && body.contains(r#""terminalAgentCommands""#),
        "{body}"
    );
}
