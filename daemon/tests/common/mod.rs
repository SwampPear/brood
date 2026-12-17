//! What more than one test file needs: real repositories, each in a temp folder, with a name and an email of its own and nothing read from the person's git config, and a stand-in for the decision model's host.
#![allow(dead_code)] // Each test file is a crate of its own, and takes only what it needs.

use axum::{routing::post, Json, Router};
use brood_daemon::models::{Change, Host, ModelChoice, Models};
use serde_json::{json, Value};
use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::sync::{Arc, Mutex, Once};

/// What the stand-in says a part is for, and how sure it is.
#[derive(Clone, Copy)]
pub enum Route {
    To(&'static str, f64),
    Refused,
    Never, // It does not answer.
}

/// Points the models at a host that answers of each part as its text is routed, and refuses any other. Answers what it hears.
pub async fn decision_host(models: &Models, routes: &[(&str, Route)]) -> Arc<Mutex<Vec<Value>>> {
    let heard: Arc<Mutex<Vec<Value>>> = Arc::default();
    let routes: BTreeMap<String, Route> = routes
        .iter()
        .map(|(part, route)| (part.to_string(), *route))
        .collect();
    let hearing = heard.clone();
    let answer = move |Json(asked): Json<Value>| async move {
        let part = asked["state"]["part"].as_str().unwrap_or_default();
        let route = routes.get(part).copied().unwrap_or(Route::Refused);
        hearing.lock().unwrap().push(asked);
        let answer = match route {
            Route::To(choice, sure) => {
                json!({"type": "choice", "choice": choice, "probabilities": {choice: sure}})
            }
            Route::Refused => json!({"type": "refusal"}),
            Route::Never => std::future::pending().await,
        };
        Json(json!({"answers": {"for": answer}}))
    };
    let host = Router::new().route("/decisions", post(answer));
    let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
    let base_url = format!("http://{}", listener.local_addr().unwrap());
    tokio::spawn(async move { axum::serve(listener, host).await });
    models
        .change(Change {
            decision: Some(ModelChoice {
                host: Host::Custom,
                model: "jev".into(),
            }),
            keys: [(Host::Custom, "sk-test".into())].into(),
            custom_base_url: Some(base_url),
            ..Change::default()
        })
        .unwrap();
    heard
}

/// Covers the git the daemon runs in this process as well as the tests' own.
fn leave_the_persons_config_alone() {
    static ONCE: Once = Once::new();
    ONCE.call_once(|| {
        std::env::set_var("GIT_CONFIG_GLOBAL", "/dev/null");
        std::env::set_var("GIT_CONFIG_NOSYSTEM", "1");
        for (name, value) in [
            ("GIT_AUTHOR_NAME", "Test"),
            ("GIT_AUTHOR_EMAIL", "test@example.com"),
            ("GIT_COMMITTER_NAME", "Test"),
            ("GIT_COMMITTER_EMAIL", "test@example.com"),
        ] {
            std::env::set_var(name, value);
        }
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
