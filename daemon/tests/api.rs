mod common;

use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use brood_daemon::api::{router, web_origins, AppState};
use brood_daemon::config::Store;
use http_body_util::BodyExt;
use tower::ServiceExt;

fn app(origins: &str) -> (axum::Router, tempfile::TempDir) {
    let dir = tempfile::tempdir().unwrap();
    let state = AppState::new(Store::open(dir.path().join("config.json")).unwrap());
    (router(state, web_origins(origins)), dir)
}

async fn get(app: axum::Router, path: &str, origin: Option<&str>) -> axum::response::Response {
    let mut request = Request::get(path);
    if let Some(origin) = origin {
        request = request.header(header::ORIGIN, origin);
    }
    app.oneshot(request.body(Body::empty()).unwrap())
        .await
        .unwrap()
}

#[tokio::test]
async fn health_says_the_daemon_is_up() {
    let (app, _dir) = app("");
    let response = get(app, "/api/health", None).await;
    assert_eq!(response.status(), StatusCode::OK);
    let body = response.into_body().collect().await.unwrap().to_bytes();
    assert_eq!(&body[..], br#"{"ok":true}"#);
}

#[tokio::test]
async fn config_is_served_as_it_is_held() {
    let (app, _dir) = app("");
    let response = get(app, "/api/config", None).await;
    let body = response.into_body().collect().await.unwrap().to_bytes();
    let config: serde_json::Value = serde_json::from_slice(&body).unwrap();
    assert_eq!(config["profiles"], serde_json::json!([]));
}

#[tokio::test]
async fn a_listed_origin_is_allowed_and_another_is_not() {
    let (app, _dir) = app("http://127.0.0.1:3000, http://localhost:3000");
    let allowed = get(app.clone(), "/api/health", Some("http://localhost:3000")).await;
    assert_eq!(
        allowed.headers()[header::ACCESS_CONTROL_ALLOW_ORIGIN],
        "http://localhost:3000"
    );
    let other = get(app, "/api/health", Some("http://evil.example")).await;
    assert!(other
        .headers()
        .get(header::ACCESS_CONTROL_ALLOW_ORIGIN)
        .is_none());
}

#[tokio::test]
async fn with_no_origins_listed_none_is_allowed() {
    let (app, _dir) = app("");
    let response = get(app, "/api/health", Some("http://127.0.0.1:3000")).await;
    assert!(response
        .headers()
        .get(header::ACCESS_CONTROL_ALLOW_ORIGIN)
        .is_none());
}

#[test]
fn web_origins_leaves_out_blanks() {
    assert_eq!(web_origins("a, ,b,").len(), 2);
    assert!(web_origins("").is_empty());
}

fn project_folder(dir: &std::path::Path, name: &str) -> String {
    let project = dir.join(name);
    std::fs::create_dir_all(project.join(".repos/site/src")).unwrap();
    std::fs::write(project.join("notes.md"), "x").unwrap();
    std::fs::write(project.join(".repos/site/src/main.rs"), "x").unwrap();
    project.to_string_lossy().into_owned()
}

async fn send(
    app: axum::Router,
    method: &str,
    path: &str,
    body: Option<serde_json::Value>,
) -> (StatusCode, serde_json::Value) {
    let request = Request::builder()
        .method(method)
        .uri(path)
        .header(header::CONTENT_TYPE, "application/json");
    let request = request
        .body(body.map_or_else(Body::empty, |body| Body::from(body.to_string())))
        .unwrap();
    let response = app.oneshot(request).await.unwrap();
    let status = response.status();
    let bytes = response.into_body().collect().await.unwrap().to_bytes();
    (
        status,
        serde_json::from_slice(&bytes).unwrap_or(serde_json::Value::Null),
    )
}

#[tokio::test]
async fn with_no_project_open_the_tree_is_empty() {
    let (app, _dir) = app("");
    let (status, body) = send(app.clone(), "GET", "/api/projects", None).await;
    assert_eq!(
        (status, body),
        (
            StatusCode::OK,
            serde_json::json!({"open": null, "projects": []})
        )
    );
    let (_, tree) = send(app, "GET", "/api/tree", None).await;
    assert_eq!(tree, serde_json::json!({"project": null, "roots": []}));
}

#[tokio::test]
async fn opening_a_project_lists_it_first_and_reads_its_roots() {
    let (app, dir) = app("");
    let first = project_folder(dir.path(), "handbook");
    let second = project_folder(dir.path(), "notes");
    send(
        app.clone(),
        "PUT",
        "/api/projects/open",
        Some(serde_json::json!({"folder": first})),
    )
    .await;
    let (status, body) = send(
        app.clone(),
        "PUT",
        "/api/projects/open",
        Some(serde_json::json!({"folder": second})),
    )
    .await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(body["open"], second);
    assert_eq!(
        body["projects"][0],
        serde_json::json!({"name": "notes", "folder": second})
    );
    assert_eq!(body["projects"][1]["name"], "handbook");
    let (_, tree) = send(app, "GET", "/api/tree", None).await;
    assert_eq!(tree["project"], second);
    assert_eq!(tree["roots"][0]["root"], "project");
    assert_eq!(tree["roots"][0]["label"], "notes");
    let notes: Vec<_> = tree["roots"][0]["entries"]
        .as_array()
        .unwrap()
        .iter()
        .map(|e| e["name"].clone())
        .collect();
    assert_eq!(notes, [serde_json::json!("notes.md")]);
    assert_eq!(tree["roots"][1]["root"], "repo:site");
    assert_eq!(
        tree["roots"][1]["entries"][0]["children"][0]["path"],
        "src/main.rs"
    );
}

#[tokio::test]
async fn reopening_a_project_does_not_list_it_twice() {
    let (app, dir) = app("");
    let folder = project_folder(dir.path(), "handbook");
    for _ in 0..2 {
        send(
            app.clone(),
            "PUT",
            "/api/projects/open",
            Some(serde_json::json!({"folder": folder})),
        )
        .await;
    }
    let (_, body) = send(app, "GET", "/api/projects", None).await;
    assert_eq!(body["projects"].as_array().unwrap().len(), 1);
}

#[tokio::test]
async fn a_folder_that_is_not_a_project_or_not_absolute_is_refused() {
    let (app, dir) = app("");
    let plain = dir.path().join("plain");
    std::fs::create_dir_all(&plain).unwrap();
    for folder in [
        plain.to_string_lossy().into_owned(),
        "relative/path".to_string(),
        "/no/such/folder".to_string(),
    ] {
        let (status, body) = send(
            app.clone(),
            "PUT",
            "/api/projects/open",
            Some(serde_json::json!({"folder": folder})),
        )
        .await;
        assert_eq!(status, StatusCode::BAD_REQUEST, "{folder}");
        assert!(body["error"].is_string());
    }
    let (_, body) = send(app, "GET", "/api/projects", None).await;
    assert_eq!(body["open"], serde_json::Value::Null);
}

#[tokio::test]
async fn an_open_project_whose_folder_is_gone_is_an_error_not_an_empty_tree() {
    let (app, dir) = app("");
    let folder = project_folder(dir.path(), "handbook");
    send(
        app.clone(),
        "PUT",
        "/api/projects/open",
        Some(serde_json::json!({"folder": folder})),
    )
    .await;
    std::fs::remove_dir_all(&folder).unwrap();
    let (status, _) = send(app, "GET", "/api/tree", None).await;
    assert_eq!(status, StatusCode::BAD_REQUEST);
}

#[tokio::test]
async fn the_events_feed_carries_what_the_daemon_publishes_and_ends_when_it_closes() {
    use futures_util::StreamExt;
    let dir = tempfile::tempdir().unwrap();
    let state = AppState::new(Store::open(dir.path().join("config.json")).unwrap());
    let app = router(state.clone(), web_origins(""));
    let response = get(app, "/api/events", None).await;
    assert_eq!(
        response.headers()[header::CONTENT_TYPE],
        "text/event-stream"
    );
    let mut body = response.into_body().into_data_stream();
    state.watcher.follow(None).unwrap();
    let frame = tokio::time::timeout(std::time::Duration::from_secs(2), body.next())
        .await
        .unwrap()
        .unwrap()
        .unwrap();
    assert_eq!(&frame[..], b"data: {\"type\":\"resync\"}\n\n");
    state.events.close();
    let ended = tokio::time::timeout(std::time::Duration::from_secs(2), body.next())
        .await
        .unwrap();
    assert!(ended.is_none());
}

#[tokio::test]
async fn the_events_feed_answers_a_listed_origin() {
    let (app, _dir) = app("http://localhost:3000");
    let response = get(app, "/api/events", Some("http://localhost:3000")).await;
    assert_eq!(
        response.headers()[header::ACCESS_CONTROL_ALLOW_ORIGIN],
        "http://localhost:3000"
    );
}

#[tokio::test]
async fn a_project_is_made_in_a_folder_and_opened() {
    let (app, dir) = app("");
    let parent = dir.path().join("projects");
    std::fs::create_dir_all(&parent).unwrap();
    let (status, body) = send(
        app.clone(),
        "POST",
        "/api/projects",
        Some(serde_json::json!({"name": "handbook", "parent": parent})),
    )
    .await;
    assert_eq!(status, StatusCode::OK);
    let made = std::fs::canonicalize(&parent).unwrap().join("handbook");
    assert_eq!(body["open"], made.to_string_lossy().as_ref());
    assert!(made.join(".repos").is_dir());
    let (_, tree) = send(app, "GET", "/api/tree", None).await;
    assert_eq!(tree["roots"][0]["label"], "handbook");
}

#[tokio::test]
async fn a_project_that_cannot_be_made_is_refused_and_leaves_nothing_open() {
    let (app, dir) = app("");
    let parent = dir.path().join("projects");
    std::fs::create_dir_all(parent.join("taken")).unwrap();
    let cases = [
        (
            serde_json::json!({"name": "taken", "parent": parent}),
            StatusCode::CONFLICT,
        ),
        (
            serde_json::json!({"name": "a/b", "parent": parent}),
            StatusCode::BAD_REQUEST,
        ),
        (
            serde_json::json!({"name": "", "parent": parent}),
            StatusCode::BAD_REQUEST,
        ),
        (
            serde_json::json!({"name": "x", "parent": "relative"}),
            StatusCode::BAD_REQUEST,
        ),
        (
            serde_json::json!({"name": "x", "parent": dir.path().join("none")}),
            StatusCode::NOT_FOUND,
        ),
    ];
    for (body, expected) in cases {
        let (status, answer) = send(app.clone(), "POST", "/api/projects", Some(body.clone())).await;
        assert_eq!(status, expected, "{body}");
        assert!(answer["error"].is_string());
    }
    let (_, projects) = send(app, "GET", "/api/projects", None).await;
    assert_eq!(projects["open"], serde_json::Value::Null);
    assert!(!parent.join("taken/.repos").exists());
}

/// The daemon with a project open whose `site` repo is a repository.
async fn app_with_a_repository() -> (axum::Router, AppState, tempfile::TempDir, String) {
    let (dir, project) = common::project_with_a_repository();
    let state = AppState::new(Store::open(dir.path().join("config.json")).unwrap());
    let app = router(state.clone(), vec![]);
    let project = project.to_string_lossy().into_owned();
    opened(&app, &project).await;
    (app, state, dir, project)
}

#[tokio::test]
async fn the_tree_says_what_each_checkout_is_on() {
    let (app, _state, _dir, project) = app_with_a_repository().await;
    let worktree = std::path::Path::new(&project).join(".brood/worktrees/site/feat-login");
    common::add_worktree(project.as_ref(), "feat/login", &worktree);
    std::fs::write(worktree.join("draft.md"), "draft").unwrap();
    let (_, tree) = send(app.clone(), "GET", "/api/tree", None).await;
    let said: Vec<_> = tree["roots"]
        .as_array()
        .unwrap()
        .iter()
        .map(|root| serde_json::json!([root["root"], root["label"], root["branch"]]))
        .collect();
    assert_eq!(
        said,
        [
            serde_json::json!(["project", "handbook", null]),
            serde_json::json!(["repo:site", "site", "main"]),
            serde_json::json!(["repo:site:feat-login", "feat/login", "feat/login"]),
        ]
    );
    assert_eq!(tree["roots"][2]["entries"][0]["name"], "draft.md");
    let doc = "/api/doc?root=repo:site:feat-login&path=draft.md";
    let (status, text) = send(app.clone(), "GET", doc, None).await;
    assert_eq!((status, &text["text"]), (StatusCode::OK, &"draft".into()));
    let (status, _) = send(app, "GET", "/api/doc?root=repo:site:/etc&path=hosts", None).await;
    assert_eq!(status, StatusCode::NOT_FOUND);
}

#[tokio::test]
async fn a_branch_is_made_listed_opened_and_its_worktree_removed() {
    let (app, state, _dir, project) = app_with_a_repository().await;
    common::git(
        &std::path::Path::new(&project).join(".repos/site"),
        &["branch", "idle"],
    );
    let of = encoded(&project);
    let body = serde_json::json!({ "project": project, "repo": "site", "name": "feat/login" });
    let (status, made) = send(app.clone(), "POST", "/api/branches", Some(body.clone())).await;
    assert_eq!(
        (status, made),
        (
            StatusCode::OK,
            serde_json::json!({ "root": "repo:site:feat-login" })
        )
    );
    let (status, refused) = send(app.clone(), "POST", "/api/branches", Some(body)).await;
    assert_eq!(status, StatusCode::CONFLICT);
    assert_eq!(refused["error"], "The branch feat/login already exists.");

    let listing = format!("/api/branches?project={of}&repo=site");
    let (_, branches) = send(app.clone(), "GET", &listing, None).await;
    let branch = |name: &str, root: Option<&str>| serde_json::json!({ "name": name, "root": root, "detached": false, "locked": false, "outside": false });
    assert_eq!(
        branches,
        serde_json::json!([
            branch("main", Some("repo:site")),
            branch("feat/login", Some("repo:site:feat-login")),
            branch("idle", None),
        ])
    );

    for (name, root) in [("main", "repo:site"), ("idle", "repo:site:idle")] {
        let body = serde_json::json!({ "project": project, "repo": "site", "branch": name });
        let (status, opened) = send(app.clone(), "POST", "/api/worktrees", Some(body)).await;
        assert_eq!(
            (status, opened),
            (StatusCode::OK, serde_json::json!({ "root": root }))
        );
    }

    let key = format!("{project}#site");
    state
        .store
        .update(|config| {
            config.repos.entry(key).or_default().default_branch = "gone".into();
            Ok(())
        })
        .unwrap();
    let body = serde_json::json!({ "project": project, "repo": "site", "name": "another" });
    let (status, refused) = send(app.clone(), "POST", "/api/branches", Some(body)).await;
    assert_eq!(status, StatusCode::BAD_REQUEST);
    assert_eq!(
        refused["error"],
        "There is no branch gone to cut a new branch from."
    );

    let removal = format!("/api/worktrees?project={of}&root=repo:site:idle");
    let (status, _) = send(app.clone(), "DELETE", &removal, None).await;
    assert_eq!(status, StatusCode::NO_CONTENT);
    let (status, _) = send(app.clone(), "DELETE", &removal, None).await;
    assert_eq!(status, StatusCode::NOT_FOUND);
    let (_, branches) = send(app.clone(), "GET", &listing, None).await;
    assert_eq!(branches[2], branch("idle", None));
    let (status, _) = send(app, "GET", "/api/branches?project=/nowhere&repo=site", None).await;
    assert_eq!(status, StatusCode::NOT_FOUND);
}

fn app_with_profiles() -> (axum::Router, tempfile::TempDir) {
    let dir = tempfile::tempdir().unwrap();
    std::fs::write(
        dir.path().join("config.json"),
        serde_json::json!({
            "profile": "Personal",
            "profiles": [
                {"name": "Personal", "color": "#818cf8"},
                {"name": "Work", "color": "#34d399"}
            ]
        })
        .to_string(),
    )
    .unwrap();
    let state = AppState::new(Store::open(dir.path().join("config.json")).unwrap());
    let app = router(state, web_origins(""));
    (app, dir)
}

#[tokio::test]
async fn a_profile_renamed_stays_the_open_one_and_is_saved() {
    let (app, dir) = app_with_profiles();
    let (status, body) = send(
        app.clone(),
        "PUT",
        "/api/profiles/Personal",
        Some(serde_json::json!({"name": " Home ", "color": "#22D3EE"})),
    )
    .await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(body["profile"], "Home");
    assert_eq!(body["profiles"][0]["name"], "Home");
    assert_eq!(body["profiles"][0]["color"], "#22D3EE");
    let saved = std::fs::read_to_string(dir.path().join("config.json")).unwrap();
    assert!(saved.contains("\"Home\"") && !saved.contains("\"Personal\""));
}

#[tokio::test]
async fn a_taken_name_a_bad_name_a_bad_colour_and_a_missing_profile_change_nothing() {
    let (app, _dir) = app_with_profiles();
    for (path, body, expected) in [
        (
            "/api/profiles/Personal",
            serde_json::json!({"name": "Work"}),
            StatusCode::CONFLICT,
        ),
        (
            "/api/profiles/Personal",
            serde_json::json!({"name": "a/b"}),
            StatusCode::BAD_REQUEST,
        ),
        (
            "/api/profiles/Personal",
            serde_json::json!({"name": "  "}),
            StatusCode::BAD_REQUEST,
        ),
        (
            "/api/profiles/Personal",
            serde_json::json!({"color": "purple"}),
            StatusCode::BAD_REQUEST,
        ),
        (
            "/api/profiles/Nobody",
            serde_json::json!({"name": "x"}),
            StatusCode::NOT_FOUND,
        ),
    ] {
        let (status, answer) = send(app.clone(), "PUT", path, Some(body)).await;
        assert_eq!(status, expected, "{path}: {answer}");
        assert!(answer["error"].is_string());
    }
    let (_, config) = send(app, "GET", "/api/config", None).await;
    assert_eq!(config["profile"], "Personal");
    assert_eq!(config["profiles"][0]["color"], "#818cf8");
}

#[tokio::test]
async fn a_profile_is_made_with_its_defaults_opened_and_saved() {
    let (app, dir) = app("");
    let make = |name| {
        let body = serde_json::json!({"name": name, "color": "#c084fc"});
        send(app.clone(), "POST", "/api/profiles", Some(body))
    };
    let (status, body) = make(" you ").await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(body["profile"], "you");
    assert_eq!(body["profiles"][0]["theme"], "sand");
    assert_eq!(make("you").await.0, StatusCode::CONFLICT);
    assert_eq!(make("a/b").await.0, StatusCode::BAD_REQUEST);
    let saved = Store::open(dir.path().join("config.json")).unwrap();
    assert_eq!(saved.config().profiles.len(), 1);
    assert_eq!(saved.config().profile.as_deref(), Some("you"));
}

#[tokio::test]
async fn a_profile_opened_is_saved_and_a_missing_one_changes_nothing() {
    let (app, dir) = app_with_profiles();
    let open = |name| {
        send(
            app.clone(),
            "PUT",
            "/api/profile",
            Some(serde_json::json!({"name": name})),
        )
    };
    let (status, body) = open("Work").await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(body["profile"], "Work");
    let (status, body) = open("Nobody").await;
    assert_eq!(status, StatusCode::NOT_FOUND);
    assert!(body["error"].is_string());
    let saved = Store::open(dir.path().join("config.json")).unwrap();
    assert_eq!(saved.config().profile.as_deref(), Some("Work"));
}

#[tokio::test]
async fn renaming_another_profile_keeps_the_open_one() {
    let (app, _dir) = app_with_profiles();
    let (_, body) = send(
        app,
        "PUT",
        "/api/profiles/Work",
        Some(serde_json::json!({"name": "Job"})),
    )
    .await;
    assert_eq!(body["profile"], "Personal");
    assert_eq!(body["profiles"][1]["name"], "Job");
}

#[tokio::test]
async fn an_agents_line_and_nudges_are_changed_alone_and_put_back() {
    let (app, _dir) = app_with_profiles();
    let change = |body| send(app.clone(), "PUT", "/api/profiles/Personal", Some(body));
    change(serde_json::json!({"terminalAgentCommands": {"claude": " claude -c "}, "nudges": {"codex": false}})).await;
    let (status, body) =
        change(serde_json::json!({"terminalAgentCommands": {"muse": "muse"}})).await;
    assert_eq!(status, StatusCode::OK);
    let profile = &body["profiles"][0];
    assert_eq!(
        profile["terminalAgentCommands"],
        serde_json::json!({"claude": "claude -c", "muse": "muse"})
    );
    assert_eq!(profile["nudges"], serde_json::json!({"codex": false}));

    let (_, body) = change(
        serde_json::json!({"terminalAgentCommands": {"claude": ""}, "nudges": {"codex": true}}),
    )
    .await;
    let profile = &body["profiles"][0];
    assert_eq!(
        profile["terminalAgentCommands"],
        serde_json::json!({"muse": "muse"})
    );
    assert_eq!(profile["nudges"], serde_json::json!({}));
    for unknown in [
        serde_json::json!({"terminalAgentCommands": {"nobody": "x"}}),
        serde_json::json!({"nudges": {"nobody": false}}),
    ] {
        assert_eq!(change(unknown).await.0, StatusCode::BAD_REQUEST);
    }
}

async fn opened(app: &axum::Router, folder: &str) {
    let (status, _) = send(
        app.clone(),
        "PUT",
        "/api/projects/open",
        Some(serde_json::json!({"folder": folder})),
    )
    .await;
    assert_eq!(status, StatusCode::OK);
}

fn encoded(folder: &str) -> String {
    folder.replace('/', "%2F")
}

#[tokio::test]
async fn a_project_renamed_keeps_its_place_stays_open_and_its_folder_moves() {
    let (app, dir) = app("");
    let handbook = project_folder(dir.path(), "handbook");
    let diary = project_folder(dir.path(), "diary");
    opened(&app, &diary).await;
    opened(&app, &handbook).await;
    let (status, body) = send(
        app.clone(),
        "PUT",
        "/api/projects/rename",
        Some(serde_json::json!({"folder": handbook, "name": " manual "})),
    )
    .await;
    let manual = dir.path().join("manual");
    assert_eq!(status, StatusCode::OK, "{body}");
    assert_eq!(body["open"], manual.to_string_lossy().as_ref());
    assert_eq!(body["projects"][0]["name"], "manual");
    assert_eq!(body["projects"][1]["name"], "diary");
    assert!(manual.join("notes.md").exists() && !dir.path().join("handbook").exists());
    let (_, tree) = send(app, "GET", "/api/tree", None).await;
    assert_eq!(tree["project"], manual.to_string_lossy().as_ref());
}

#[tokio::test]
async fn a_rename_to_a_taken_or_bad_name_or_of_an_unknown_project_changes_nothing() {
    let (app, dir) = app("");
    let handbook = project_folder(dir.path(), "handbook");
    project_folder(dir.path(), "diary");
    opened(&app, &handbook).await;
    for (folder, name, expected) in [
        (handbook.as_str(), "diary", StatusCode::CONFLICT),
        (handbook.as_str(), "a/b", StatusCode::BAD_REQUEST),
        (handbook.as_str(), "  ", StatusCode::BAD_REQUEST),
        ("/nowhere/else", "x", StatusCode::NOT_FOUND),
    ] {
        let (status, answer) = send(
            app.clone(),
            "PUT",
            "/api/projects/rename",
            Some(serde_json::json!({"folder": folder, "name": name})),
        )
        .await;
        assert_eq!(status, expected, "{name}: {answer}");
        assert!(answer["error"].is_string());
    }
    let (_, projects) = send(app, "GET", "/api/projects", None).await;
    assert_eq!(projects["open"], handbook.as_str());
    assert!(dir.path().join("handbook").exists());
}

#[tokio::test]
async fn deleting_the_open_project_takes_its_folder_and_opens_the_next() {
    let (app, dir) = app("");
    let handbook = project_folder(dir.path(), "handbook");
    let diary = project_folder(dir.path(), "diary");
    opened(&app, &diary).await;
    opened(&app, &handbook).await;
    let (status, body) = send(
        app.clone(),
        "DELETE",
        &format!("/api/projects?folder={}", encoded(&handbook)),
        None,
    )
    .await;
    assert_eq!(status, StatusCode::OK, "{body}");
    assert!(!dir.path().join("handbook").exists());
    assert_eq!(body["open"], diary.as_str());
    assert_eq!(body["projects"].as_array().unwrap().len(), 1);

    let (_, last) = send(
        app,
        "DELETE",
        &format!("/api/projects?folder={}", encoded(&diary)),
        None,
    )
    .await;
    assert_eq!(last, serde_json::json!({"open": null, "projects": []}));
}

#[tokio::test]
async fn a_project_whose_folder_is_already_gone_is_forgotten_and_an_unknown_one_is_refused() {
    let (app, dir) = app("");
    let handbook = project_folder(dir.path(), "handbook");
    let diary = project_folder(dir.path(), "diary");
    opened(&app, &handbook).await;
    opened(&app, &diary).await;
    std::fs::remove_dir_all(&handbook).unwrap();
    let (status, body) = send(
        app.clone(),
        "DELETE",
        &format!("/api/projects?folder={}", encoded(&handbook)),
        None,
    )
    .await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(body["open"], diary.as_str());
    assert_eq!(body["projects"].as_array().unwrap().len(), 1);
    let (status, _) = send(app, "DELETE", "/api/projects?folder=%2Fnowhere", None).await;
    assert_eq!(status, StatusCode::NOT_FOUND);
}

mod terminals {
    use super::*;
    use futures_util::{SinkExt, StreamExt};
    use tokio_tungstenite::tungstenite::{client::IntoClientRequest, Error, Message};
    use tokio_tungstenite::{connect_async, MaybeTlsStream, WebSocketStream};

    const ORIGIN: &str = "http://localhost:3000";

    type Socket = WebSocketStream<MaybeTlsStream<tokio::net::TcpStream>>;

    /// A daemon listening on a port of its own, since a socket cannot be opened on a router alone.
    struct Served {
        state: AppState,
        app: axum::Router,
        address: std::net::SocketAddr,
        dir: tempfile::TempDir,
        project: String,
    }

    impl Drop for Served {
        fn drop(&mut self) {
            self.state.shells.close();
        }
    }

    async fn served() -> Served {
        let dir = tempfile::tempdir().unwrap();
        let state = AppState::new(Store::open(dir.path().join("config.json")).unwrap());
        let app = router(state.clone(), web_origins(ORIGIN));
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
        let address = listener.local_addr().unwrap();
        let serving = app.clone();
        tokio::spawn(async move { axum::serve(listener, serving).await.unwrap() });
        let project = project_folder(dir.path(), "handbook");
        open_project(&app, &project).await;
        Served {
            state,
            app,
            address,
            dir,
            project,
        }
    }

    async fn open_project(app: &axum::Router, folder: &str) {
        let body = serde_json::json!({ "folder": folder });
        let (status, _) = send(app.clone(), "PUT", "/api/projects/open", Some(body)).await;
        assert_eq!(status, StatusCode::OK);
    }

    impl Served {
        async fn connect(&self, query: &str, origin: Option<&str>) -> Result<Socket, Error> {
            let url = format!("ws://{}/api/terminals/socket?{query}", self.address);
            let mut request = url.into_client_request().unwrap();
            if let Some(origin) = origin {
                request
                    .headers_mut()
                    .insert(header::ORIGIN, origin.parse().unwrap());
            }
            connect_async(request).await.map(|(socket, _)| socket)
        }

        async fn open(&self, session: &str, more: &str) -> Socket {
            let query = format!("session={session}&project={}{more}", self.project);
            self.connect(&query, Some(ORIGIN)).await.unwrap()
        }
    }

    async fn type_in(socket: &mut Socket, line: &str) {
        let frame = serde_json::json!({ "type": "input", "data": format!("{line}\n") });
        socket.send(Message::text(frame.to_string())).await.unwrap();
    }

    /// Reads the socket until a shell says `want`, and answers the frames on the way.
    async fn until_said(socket: &mut Socket, want: &str) -> Vec<serde_json::Value> {
        let mut frames = vec![];
        let mut said = String::new();
        while !said.contains(want) {
            let next = tokio::time::timeout(std::time::Duration::from_secs(15), socket.next())
                .await
                .unwrap_or_else(|_| panic!("never said {want:?}; it said {said:?}"));
            let Some(Ok(Message::Text(text))) = next else {
                panic!("closed before it said {want:?}: {next:?}");
            };
            let frame: serde_json::Value = serde_json::from_str(&text).unwrap();
            said.push_str(frame["data"].as_str().unwrap_or(""));
            frames.push(frame);
        }
        frames
    }

    async fn close_of(socket: &mut Socket) -> (u16, String) {
        loop {
            let next = tokio::time::timeout(std::time::Duration::from_secs(15), socket.next())
                .await
                .expect("the socket was not closed");
            match next {
                Some(Ok(Message::Close(Some(frame)))) => {
                    return (frame.code.into(), frame.reason.to_string())
                }
                Some(Ok(_)) => {}
                other => panic!("no close frame: {other:?}"),
            }
        }
    }

    #[tokio::test]
    async fn only_a_listed_origin_opens_a_shell() {
        let served = served().await;
        let query = format!("session=s&project={}", served.project);
        for origin in [None, Some("http://evil.example"), Some("null")] {
            match served.connect(&query, origin).await {
                Err(Error::Http(response)) => assert_eq!(response.status(), StatusCode::FORBIDDEN),
                other => panic!("{origin:?} was let in: {}", other.is_ok()),
            }
        }
        assert!(served.state.shells.list().is_empty());
    }

    #[tokio::test]
    async fn a_shell_opens_in_the_root_it_names_and_is_come_back_to() {
        let served = served().await;
        let mut socket = served.open("s", "&root=repo:site").await;
        type_in(&mut socket, "touch made-here; echo typed-$((1+1))").await;
        let frames = until_said(&mut socket, "typed-2").await;
        assert_eq!(
            frames[0],
            serde_json::json!({ "type": "ready", "resumed": false })
        );
        assert!(served
            .dir
            .path()
            .join("handbook/.repos/site/made-here")
            .exists());
        socket.close(None).await.unwrap();

        let mut again = served.open("s", "").await;
        let frames = until_said(&mut again, "typed-2").await;
        assert_eq!(
            frames[0],
            serde_json::json!({ "type": "ready", "resumed": true })
        );
    }

    #[tokio::test]
    async fn a_new_shell_needs_a_project_a_root_and_an_agent_that_are_there() {
        let served = served().await;
        for (query, why) in [
            ("session=s&project=/nowhere".to_string(), "no project"),
            (
                format!("session=s&project={}&root=repo:none", served.project),
                "not a root",
            ),
            (
                format!("session=s&project={}&agent=nobody", served.project),
                "no terminal agent",
            ),
        ] {
            let mut socket = served.connect(&query, Some(ORIGIN)).await.unwrap();
            let (code, reason) = close_of(&mut socket).await;
            assert_eq!(code, 4004);
            assert!(reason.contains(why), "{reason}");
        }
    }

    #[tokio::test]
    async fn a_refusal_too_long_for_a_close_frame_still_says_not_to_come_back() {
        let served = served().await;
        let query = format!("session=s&project=/{}", "long".repeat(80));
        let mut socket = served.connect(&query, Some(ORIGIN)).await.unwrap();
        assert_eq!(close_of(&mut socket).await.0, 4004);
    }

    #[tokio::test]
    async fn a_second_socket_takes_the_shell_and_the_first_is_told() {
        let served = served().await;
        let mut first = served.open("s", "").await;
        until_said(&mut first, "").await;
        let _second = served.open("s", "").await;
        assert_eq!(close_of(&mut first).await.0, 4000);
    }

    #[tokio::test]
    async fn ending_a_terminal_is_told_to_its_page_and_answers_whether_there_was_one() {
        let served = served().await;
        let mut socket = served.open("s", "").await;
        type_in(&mut socket, "echo up-$((1+1))").await;
        until_said(&mut socket, "up-2").await;
        let (_, listed) = send(served.app.clone(), "GET", "/api/terminals", None).await;
        assert_eq!(listed[0]["session"], "s");
        assert_eq!(listed[0]["project"], served.project);
        let path = "/api/terminals?session=s";
        let (_, body) = send(served.app.clone(), "DELETE", path, None).await;
        assert_eq!(body, serde_json::json!({ "closed": true }));
        assert_eq!(close_of(&mut socket).await.0, 4001);
        let (_, body) = send(served.app.clone(), "DELETE", path, None).await;
        assert_eq!(body, serde_json::json!({ "closed": false }));
    }

    #[tokio::test]
    async fn a_shell_that_exits_says_its_code() {
        let served = served().await;
        let mut socket = served.open("s", "").await;
        type_in(&mut socket, "exit 3").await;
        let mut last = serde_json::Value::Null;
        while let Some(Ok(Message::Text(text))) = socket.next().await {
            last = serde_json::from_str(&text).unwrap();
        }
        assert_eq!(last, serde_json::json!({ "type": "exit", "code": 3 }));
    }

    #[tokio::test]
    async fn a_shell_follows_its_projects_rename_and_ends_when_it_is_deleted() {
        let served = served().await;
        let mut socket = served.open("s", "").await;
        type_in(&mut socket, "echo up-$((1+1))").await;
        until_said(&mut socket, "up-2").await;
        let body = serde_json::json!({ "folder": served.project, "name": "renamed" });
        let (status, _) = send(
            served.app.clone(),
            "PUT",
            "/api/projects/rename",
            Some(body),
        )
        .await;
        assert_eq!(status, StatusCode::OK);
        let renamed = served.project.replace("handbook", "renamed");
        assert_eq!(served.state.shells.list()[0].project, renamed);
        let path = format!("/api/projects?folder={renamed}");
        let (status, _) = send(served.app.clone(), "DELETE", &path, None).await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(close_of(&mut socket).await.0, 4001);
    }

    #[tokio::test]
    async fn removing_a_worktree_ends_the_shells_in_it_and_a_refusal_ends_none() {
        let served = served().await;
        let project = std::path::Path::new(&served.project);
        common::repository(&project.join(".repos/site"));
        let worktree = project.join(".brood/worktrees/site/feature");
        common::add_worktree(project, "feature", &worktree);
        let mut inside = served.open("inside", "&root=repo:site:feature").await;
        type_in(&mut inside, "touch made-here; echo up-$((1+1))").await;
        until_said(&mut inside, "up-2").await;
        let mut beside = served.open("beside", "&root=repo:site").await;
        type_in(&mut beside, "echo up-$((1+1))").await;
        until_said(&mut beside, "up-2").await;
        let body = serde_json::json!({ "folder": served.project, "name": "renamed" });
        let (status, _) = send(
            served.app.clone(),
            "PUT",
            "/api/projects/rename",
            Some(body),
        )
        .await;
        assert_eq!(status, StatusCode::OK);

        let renamed = served.project.replace("handbook", "renamed");
        let removal = format!("/api/worktrees?project={renamed}&root=repo:site:feature");
        let (status, refused) = send(served.app.clone(), "DELETE", &removal, None).await;
        assert_eq!(status, StatusCode::BAD_REQUEST);
        assert!(refused["error"].as_str().unwrap().contains("untracked"));
        assert_eq!(served.state.shells.list().len(), 2);

        let worktree = std::path::Path::new(&renamed).join(".brood/worktrees/site/feature");
        std::fs::remove_file(worktree.join("made-here")).unwrap();
        let (status, _) = send(served.app.clone(), "DELETE", &removal, None).await;
        assert_eq!(status, StatusCode::NO_CONTENT);
        assert_eq!(close_of(&mut inside).await.0, 4001);
        assert!(!worktree.exists());
        let left = served.state.shells.list();
        assert_eq!((left.len(), left[0].session.as_str()), (1, "beside"));
    }

    /// A shell opened as Claude on a line that tells the test what it was born with. No test starts a real agent.
    async fn open_as_agent(served: &Served, session: &str, line: &str) -> Socket {
        served
            .state
            .store
            .update(|config| {
                let commands = [("claude".to_owned(), line.to_owned())].into();
                config.profiles = vec![brood_daemon::config::Profile {
                    name: "me".into(),
                    terminal_agent_commands: commands,
                    ..Default::default()
                }];
                config.profile = Some("me".into());
                Ok(())
            })
            .unwrap();
        served.open(session, "&agent=claude").await
    }

    /// Opens an agent and answers where its tools are, as its own shell was told.
    async fn tools_of(served: &Served, session: &str) -> String {
        let line = "echo \"at[$BROOD_MCP_URL]\"";
        let mut socket = open_as_agent(served, session, line).await;
        let frames = until_said(&mut socket, "at[http").await;
        let mut said: String = frames
            .iter()
            .filter_map(|frame| frame["data"].as_str())
            .collect();
        while !said.rsplit("at[http").next().unwrap().contains(']') {
            let Some(Ok(Message::Text(text))) = socket.next().await else {
                panic!("closed after {said:?}");
            };
            let frame: serde_json::Value = serde_json::from_str(&text).unwrap();
            said.push_str(frame["data"].as_str().unwrap_or(""));
        }
        let url = said
            .rsplit("at[")
            .next()
            .unwrap()
            .split(']')
            .next()
            .unwrap();
        url.strip_prefix("http://127.0.0.1:4000")
            .unwrap()
            .to_owned()
    }

    async fn ask(
        app: &axum::Router,
        path: &str,
        origin: Option<&str>,
        method: &str,
        params: serde_json::Value,
    ) -> (StatusCode, serde_json::Value) {
        let body =
            serde_json::json!({ "jsonrpc": "2.0", "id": 1, "method": method, "params": params });
        let mut request = Request::builder()
            .method("POST")
            .uri(path)
            .header(header::HOST, "127.0.0.1:4000")
            .header(header::CONTENT_TYPE, "application/json")
            .header(header::ACCEPT, "application/json, text/event-stream");
        if let Some(origin) = origin {
            request = request.header(header::ORIGIN, origin);
        }
        let request = request.body(Body::from(body.to_string())).unwrap();
        let response = app.clone().oneshot(request).await.unwrap();
        let status = response.status();
        let bytes = response.into_body().collect().await.unwrap().to_bytes();
        (status, serde_json::from_slice(&bytes).unwrap_or_default())
    }

    /// What a tool answered, and whether it refused.
    async fn call(
        app: &axum::Router,
        path: &str,
        tool: &str,
        arguments: serde_json::Value,
    ) -> (String, bool) {
        let params = serde_json::json!({ "name": tool, "arguments": arguments });
        let (status, answer) = ask(app, path, None, "tools/call", params).await;
        assert_eq!(status, StatusCode::OK, "{answer}");
        let result = &answer["result"];
        (
            result["content"][0]["text"].as_str().unwrap().to_owned(),
            result["isError"] == true,
        )
    }

    #[tokio::test]
    async fn an_agent_is_born_with_the_brief_and_a_line_without_the_tools_gets_the_plain_one() {
        let served = served().await;
        let line =
            "echo \"$BROOD_MCP_CONFIG\" | cut -c1-30; echo \"$BROOD_BRIEF\" | grep -c a2a_hello";
        let mut socket = open_as_agent(&served, "connected", line).await;
        until_said(&mut socket, "{\"mcpServers\":{\"brood\":{\"type").await;
        until_said(&mut socket, "1\r\n").await;

        let line = "echo \"$BROOD_BRIEF\" | grep -o 'curl -s .*api/config'";
        let mut socket = open_as_agent(&served, "plain", line).await;
        until_said(&mut socket, "curl -s 'http://127.0.0.1:4000/api/config").await;
    }

    #[tokio::test]
    async fn agents_reach_each_other_through_their_tools() {
        let served = served().await;
        let first = tools_of(&served, "a1").await;
        let second = tools_of(&served, "b2").await;
        let hello = serde_json::json!({ "model": "Opus 5" });
        assert_eq!(
            call(&served.app, &first, "a2a_hello", hello).await,
            ("You are opus-5#1.".into(), false)
        );
        let sending = serde_json::json!({ "to": "b2", "text": "taking the README" });
        call(&served.app, &first, "a2a_send", sending).await;
        let (mail, _) = call(&served.app, &second, "a2a_inbox", serde_json::json!({})).await;
        assert!(
            mail.contains("from opus-5#1 to b2:\ntaking the README"),
            "{mail}"
        );

        let nobody = serde_json::json!({ "to": "zz", "text": "hi" });
        let (why, refused) = call(&served.app, &first, "a2a_send", nobody).await;
        assert!(refused && why.contains("There is no agent zz"), "{why}");
    }

    #[tokio::test]
    async fn the_tools_are_the_eight_and_api_reads_only_the_state_routes() {
        let served = served().await;
        let tools = tools_of(&served, "a1").await;
        let (_, answer) = ask(
            &served.app,
            &tools,
            None,
            "tools/list",
            serde_json::json!({}),
        )
        .await;
        let mut names: Vec<_> = answer["result"]["tools"]
            .as_array()
            .unwrap()
            .iter()
            .map(|tool| tool["name"].as_str().unwrap())
            .collect();
        names.sort_unstable();
        assert_eq!(
            names,
            [
                "a2a_agents",
                "a2a_hello",
                "a2a_inbox",
                "a2a_send",
                "a2a_whoami",
                "api",
                "ask_person",
                "hand_off"
            ]
        );
        for route in ["/api/config", "/api/projects", "/api/terminal-agents"] {
            let (said, refused) = call(
                &served.app,
                &tools,
                "api",
                serde_json::json!({ "route": route }),
            )
            .await;
            let (_, want) = send(served.app.clone(), "GET", route, None).await;
            assert!(!refused);
            assert_eq!(
                serde_json::from_str::<serde_json::Value>(&said).unwrap(),
                want
            );
        }
        let other = serde_json::json!({ "route": "/api/health" });
        assert!(call(&served.app, &tools, "api", other).await.1);
    }

    #[tokio::test]
    async fn no_page_reaches_the_tools_and_an_ended_shells_are_gone() {
        let served = served().await;
        let tools = tools_of(&served, "a1").await;
        let list = |path: String, origin| {
            let app = served.app.clone();
            async move {
                ask(&app, &path, origin, "tools/list", serde_json::json!({}))
                    .await
                    .0
            }
        };
        assert_eq!(list(tools.clone(), None).await, StatusCode::OK);
        assert_eq!(
            list(tools.clone(), Some(ORIGIN)).await,
            StatusCode::FORBIDDEN
        );
        assert_eq!(list("/mcp/none".into(), None).await, StatusCode::NOT_FOUND);
        assert!(served.state.shells.finish("a1"));
        assert_eq!(list(tools, None).await, StatusCode::NOT_FOUND);
    }

    async fn waiting(served: &Served) -> serde_json::Value {
        let path = format!("/api/inbox?project={}", served.project);
        send(served.app.clone(), "GET", &path, None).await.1
    }

    #[tokio::test]
    async fn an_agents_question_waits_in_its_projects_inbox_and_the_answer_is_its_mail() {
        let served = served().await;
        let tools = tools_of(&served, "a1").await;
        let asking = serde_json::json!({ "question": "Drop the old table?" });
        let (_, refused) = call(&served.app, &tools, "ask_person", asking).await;
        assert!(!refused);

        let question = waiting(&served).await["questions"][0].clone();
        assert_eq!(question["question"], "Drop the old table?");
        assert_eq!(question["asker"], "claude#1");
        assert_eq!(question["session"], "a1");

        let other = project_folder(served.dir.path(), "other");
        open_project(&served.app, &other).await;
        let path = format!("/api/inbox?project={other}");
        let (_, elsewhere) = send(served.app.clone(), "GET", &path, None).await;
        assert_eq!(elsewhere["questions"], serde_json::json!([]));

        let answer = |text: &str| {
            let body = serde_json::json!({ "id": question["id"], "answer": text });
            send(served.app.clone(), "POST", "/api/inbox/answer", Some(body))
        };
        assert_eq!(answer(" ").await.0, StatusCode::BAD_REQUEST);
        assert_eq!(answer("Yes, drop it.").await.0, StatusCode::OK);
        assert_eq!(waiting(&served).await["questions"], serde_json::json!([]));
        assert_eq!(answer("Again.").await.0, StatusCode::NOT_FOUND);

        let (mail, _) = call(&served.app, &tools, "a2a_inbox", serde_json::json!({})).await;
        assert!(
            mail.ends_with("from the person, answering you to claude#1:\nYes, drop it."),
            "{mail}"
        );
    }

    #[tokio::test]
    async fn a_question_dismissed_goes_with_no_mail() {
        let served = served().await;
        let tools = tools_of(&served, "a1").await;
        let asking = serde_json::json!({ "question": "Which one?" });
        call(&served.app, &tools, "ask_person", asking).await;
        let id = waiting(&served).await["questions"][0]["id"].clone();
        let path = format!("/api/inbox?id={}", id.as_str().unwrap());
        let (status, _) = send(served.app.clone(), "DELETE", &path, None).await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(waiting(&served).await["questions"], serde_json::json!([]));
        let (mail, _) = call(&served.app, &tools, "a2a_inbox", serde_json::json!({})).await;
        assert_eq!(mail, "Nothing new.");
    }

    #[tokio::test]
    async fn an_agent_waiting_on_its_inbox_is_let_go_as_the_daemon_stops() {
        let served = served().await;
        let tools = tools_of(&served, "a1").await;
        let events = served.state.events.clone();
        tokio::spawn(async move {
            tokio::time::sleep(std::time::Duration::from_millis(200)).await;
            events.close();
        });
        let wait = serde_json::json!({ "wait_seconds": 45 });
        let answered = tokio::time::timeout(
            std::time::Duration::from_secs(5),
            call(&served.app, &tools, "a2a_inbox", wait),
        );
        let (said, refused) = answered.await.expect("it held on");
        assert!(refused && said.contains("stopping"), "{said}");
    }

    async fn agents_of(served: &Served) -> serde_json::Value {
        let path = format!("/api/agents?project={}", served.project);
        send(served.app.clone(), "GET", &path, None).await.1
    }

    async fn run_agent(served: &Served, name: &str) -> (StatusCode, serde_json::Value) {
        let body = serde_json::json!({ "project": served.project, "name": name });
        send(served.app.clone(), "POST", "/api/agents/run", Some(body)).await
    }

    #[tokio::test]
    async fn an_agent_is_run_with_its_task_and_hands_off_with_its_tools() {
        let served = served().await;
        let agents = std::path::Path::new(&served.project).join("agents");
        std::fs::create_dir(&agents).unwrap();
        let file = "---\nterminalAgent: claude\nmodel: opus\n---\n\nTidy the notes.\n";
        std::fs::write(agents.join("tidy.md"), file).unwrap();
        std::fs::write(agents.join("broken.md"), "Tidy.").unwrap();

        // Opened only for the line it leaves in the profile.
        let line = "echo \"$BROOD_MODEL: $BROOD_TASK\" > told.txt; echo \"$BROOD_BRIEF\" > brief.txt; echo \"$BROOD_MCP_URL\" > url.part; mv url.part url.txt; sleep 60";
        open_as_agent(&served, "s1", "true").await;
        served
            .state
            .store
            .update(|config| {
                let commands = &mut config.profiles[0].terminal_agent_commands;
                commands.insert("claude".into(), line.into());
                Ok(())
            })
            .unwrap();

        assert_eq!(
            run_agent(&served, "broken").await.0,
            StatusCode::BAD_REQUEST
        );
        assert_eq!(run_agent(&served, "nobody").await.0, StatusCode::NOT_FOUND);
        let (status, run) = run_agent(&served, "tidy").await;
        assert_eq!(status, StatusCode::OK, "{run}");
        assert_eq!(run_agent(&served, "tidy").await.0, StatusCode::CONFLICT);

        let project = std::path::Path::new(&served.project);
        let started = std::time::Instant::now();
        while !project.join("url.txt").exists() {
            assert!(started.elapsed().as_secs() < 15, "it never ran");
            tokio::time::sleep(std::time::Duration::from_millis(50)).await;
        }
        let read = |name: &str| std::fs::read_to_string(project.join(name)).unwrap();
        assert_eq!(read("told.txt"), "opus: Tidy the notes.\n");
        let brief = read("brief.txt");
        assert!(brief.contains("## Unattended") && !brief.contains("## Answering"));

        let tools = read("url.txt");
        let tools = tools
            .trim()
            .strip_prefix("http://127.0.0.1:4000")
            .unwrap()
            .to_owned();
        let asking = serde_json::json!({ "question": "Which notes?" });
        call(&served.app, &tools, "ask_person", asking).await;
        assert_eq!(waiting(&served).await["questions"][0]["asker"], "tidy");
        let note = serde_json::json!({ "note": "tidied" });
        let (_, refused) = call(&served.app, &tools, "hand_off", note).await;
        assert!(!refused);
        while agents_of(&served).await["runs"][0]["outcome"] == "running" {
            assert!(started.elapsed().as_secs() < 30, "it never ended");
            tokio::time::sleep(std::time::Duration::from_millis(50)).await;
        }
        let said = agents_of(&served).await;
        assert_eq!(said["runs"][0]["outcome"], "ended");
        assert_eq!(said["runs"][0]["note"], "tidied");
        assert_eq!(said["agents"][0]["name"], "broken");
        assert_eq!(said["agents"][1]["problem"], serde_json::Value::Null);

        let query = format!("{}&resume_only=true", run["session"].as_str().unwrap());
        let mut socket = served.open(&query, "").await;
        assert_eq!(
            close_of(&mut socket).await,
            (4004, "This shell has ended.".into())
        );
    }

    async fn automations_of(served: &Served) -> serde_json::Value {
        let path = format!("/api/automations?project={}", served.project);
        send(served.app.clone(), "GET", &path, None).await.1
    }

    #[tokio::test]
    async fn an_automation_runs_its_agents_and_hands_each_what_the_one_before_said() {
        let served = served().await;
        let project = std::path::Path::new(&served.project);
        for folder in ["agents", "automations"] {
            std::fs::create_dir(project.join(folder)).unwrap();
        }
        for (name, task) in [("review", "Review."), ("fix", "Fix.")] {
            let file = format!("---\nterminalAgent: claude\n---\n\n{task}\n");
            std::fs::write(project.join(format!("agents/{name}.md")), file).unwrap();
        }
        let chain = "---\nnodes:\n  go: {trigger: manual}\n  first: {after: [go], agent: review}\n  second: {after: [first], agent: fix}\n---\n";
        std::fs::write(project.join("automations/chain.md"), chain).unwrap();
        std::fs::write(project.join("automations/broken.md"), "x").unwrap();
        open_as_agent(&served, "s1", "true").await; // Opened only for the line it leaves in the profile.
        let line = "case \"$BROOD_TASK\" in Review*) name=review;; *) name=fix;; esac; echo \"$BROOD_TASK\" > $name.txt; echo \"$BROOD_MCP_URL\" > $name.part; mv $name.part $name.url; sleep 60";
        let set_line = |config: &mut brood_daemon::config::Config| {
            let commands = &mut config.profiles[0].terminal_agent_commands;
            commands.insert("claude".into(), line.into());
            Ok(())
        };
        served.state.store.update(set_line).unwrap();

        let ask = |method: &'static str, name: &str| {
            let (path, body) = match method {
                "POST" => {
                    let body = serde_json::json!({ "project": served.project, "name": name });
                    ("/api/automations/run".to_owned(), Some(body))
                }
                _ => (
                    format!(
                        "/api/automations/run?project={}&name={name}",
                        served.project
                    ),
                    None,
                ),
            };
            let app = served.app.clone();
            async move { send(app, method, &path, body).await.0 }
        };
        assert_eq!(ask("POST", "broken").await, StatusCode::BAD_REQUEST);
        assert_eq!(ask("POST", "nobody").await, StatusCode::NOT_FOUND);
        assert_eq!(ask("DELETE", "chain").await, StatusCode::NOT_FOUND);
        assert_eq!(ask("POST", "chain").await, StatusCode::OK);
        assert_eq!(ask("POST", "chain").await, StatusCode::CONFLICT);

        let started = std::time::Instant::now();
        let patience = std::time::Duration::from_millis(50);
        let tools_once_up = async |name: &str| {
            let url = project.join(format!("{name}.url"));
            while !url.exists() {
                assert!(started.elapsed().as_secs() < 20, "{name} never ran");
                tokio::time::sleep(patience).await;
            }
            let url = std::fs::read_to_string(url).unwrap();
            let tools = url.trim().strip_prefix("http://127.0.0.1:4000");
            tools.unwrap().to_owned()
        };
        let tools = tools_once_up("review").await;
        let note = serde_json::json!({ "note": "two bugs" });
        assert!(!call(&served.app, &tools, "hand_off", note).await.1);
        tools_once_up("fix").await;
        assert_eq!(
            std::fs::read_to_string(project.join("fix.txt")).unwrap(),
            "Fix.\n\n## What started this run\n\nchain, step second, after first\n\n### What first handed off\n\ntwo bugs\n"
        );
        assert_eq!(ask("DELETE", "chain").await, StatusCode::OK);
        while automations_of(&served).await["runs"][0]["outcome"] == "running" {
            assert!(started.elapsed().as_secs() < 30, "it never stopped");
            tokio::time::sleep(patience).await;
        }
        let said = automations_of(&served).await;
        assert_eq!(said["automations"][0]["name"], "broken");
        assert!(said["automations"][0]["problem"].is_string());
        assert_eq!(said["automations"][1]["active"], false);
        assert_eq!(said["runs"][0]["steps"][1]["note"], "two bugs");
        assert_eq!(said["runs"][0]["steps"][1]["outcome"], "ended");
    }

    #[tokio::test]
    async fn an_automation_started_by_github_tells_its_first_agent_and_the_page_by_what() {
        let served = served().await;
        let project = std::path::Path::new(&served.project);
        for (file, text) in [
            ("agents/tidy.md", "---\nterminalAgent: claude\n---\nTidy."),
            (
                "automations/triage.md",
                "---\nactive: true\nnodes:\n  new: {trigger: {github: {on: issue, repo: o/r}}}\n  first: {after: [new], agent: tidy}\n---\n",
            ),
        ] {
            let file = project.join(file);
            std::fs::create_dir_all(file.parent().unwrap()).unwrap();
            std::fs::write(file, text).unwrap();
        }
        open_as_agent(&served, "s1", "true").await; // Opened only for the line it leaves in the profile.
        let set_line = |config: &mut brood_daemon::config::Config| {
            let commands = &mut config.profiles[0].terminal_agent_commands;
            commands.insert("claude".into(), "echo \"$BROOD_TASK\" > told.txt".into());
            Ok(())
        };
        served.state.store.update(set_line).unwrap();
        let hooks = brood_daemon::api::trigger_hooks(served.state.clone());
        let fired = brood_daemon::automation::Firing {
            trigger: "new".into(),
            subject: Some("o/r#1".into()),
        };
        (hooks.start)(&served.project, "triage", fired).unwrap();
        let started = std::time::Instant::now();
        while automations_of(&served).await["runs"][0]["outcome"] == "running" {
            assert!(started.elapsed().as_secs() < 20, "it never ended");
            tokio::time::sleep(std::time::Duration::from_millis(50)).await;
        }
        let told = std::fs::read_to_string(project.join("told.txt")).unwrap();
        assert_eq!(told, "Tidy.\n\n## What started this run\n\ntriage, step first, after new\n\n### What new handed off\n\no/r#1\n");
        let said = automations_of(&served).await;
        assert_eq!(said["runs"][0]["startedBy"], "o/r#1");
        assert_eq!(said["automations"][0]["notice"], serde_json::Value::Null);
        assert_eq!((hooks.runs)(&served.project).unwrap().len(), 1);
    }

    #[tokio::test]
    async fn an_agent_in_an_ordinary_terminal_has_no_run_to_hand_off() {
        let served = served().await;
        let tools = tools_of(&served, "a1").await;
        let note = serde_json::json!({ "note": "done" });
        let (why, refused) = call(&served.app, &tools, "hand_off", note).await;
        assert!(refused && why.contains("nothing to hand off"), "{why}");
    }
}
