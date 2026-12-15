use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use brood_daemon::api::{router, web_origins, AppState};
use brood_daemon::config::Store;
use brood_daemon::watch::Watcher;
use http_body_util::BodyExt;
use std::sync::Arc;
use tower::ServiceExt;

fn app(origins: &str) -> (axum::Router, tempfile::TempDir) {
    let dir = tempfile::tempdir().unwrap();
    let store = Arc::new(Store::open(dir.path().join("config.json")).unwrap());
    (
        router(
            AppState {
                store,
                watcher: Arc::new(Watcher::new()),
            },
            web_origins(origins),
        ),
        dir,
    )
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
async fn the_events_feed_carries_what_the_watcher_says_and_ends_when_it_closes() {
    use futures_util::StreamExt;
    let dir = tempfile::tempdir().unwrap();
    let store = Arc::new(Store::open(dir.path().join("config.json")).unwrap());
    let watcher = Arc::new(Watcher::new());
    let app = router(
        AppState {
            store,
            watcher: watcher.clone(),
        },
        web_origins(""),
    );
    let response = get(app, "/api/events", None).await;
    assert_eq!(
        response.headers()[header::CONTENT_TYPE],
        "text/event-stream"
    );
    let mut body = response.into_body().into_data_stream();
    watcher.follow(None).unwrap();
    let frame = tokio::time::timeout(std::time::Duration::from_secs(2), body.next())
        .await
        .unwrap()
        .unwrap()
        .unwrap();
    assert_eq!(&frame[..], b"data: {\"type\":\"resync\"}\n\n");
    watcher.close();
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
    let store = Arc::new(Store::open(dir.path().join("config.json")).unwrap());
    let app = router(
        AppState {
            store,
            watcher: Arc::new(Watcher::new()),
        },
        web_origins(""),
    );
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
