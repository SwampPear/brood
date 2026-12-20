use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use axum::response::Response;
use brood_daemon::api::{router, AppState};
use brood_daemon::config::Store;
use brood_daemon::extension::read_extensions;
use http_body_util::BodyExt;
use std::path::Path;
use tower::ServiceExt;

const CHARTS: &str = r#"{"name":"charts","title":"Charts","files":[{"extensions":["chart"],"entry":"index.html","icon":"workflow"}],"settings":[{"id":"grid","type":"boolean","default":true}]}"#;

fn write(dir: &Path, path: &str, text: &str) {
    let file = dir.join(path);
    std::fs::create_dir_all(file.parent().unwrap()).unwrap();
    std::fs::write(file, text).unwrap();
}

async fn get(dir: &Path, extensions: Option<&Path>, path: &str) -> Response {
    let state = AppState {
        extensions_dir: extensions.map(Into::into),
        ..AppState::new(Store::open(dir.join("config.json")).unwrap())
    };
    router(state, vec![])
        .oneshot(Request::get(path).body(Body::empty()).unwrap())
        .await
        .unwrap()
}

async fn text(response: Response) -> String {
    let body = response.into_body().collect().await.unwrap().to_bytes();
    String::from_utf8(body.to_vec()).unwrap()
}

#[tokio::test]
async fn the_extensions_are_listed_with_what_they_show() {
    let dir = tempfile::tempdir().unwrap();
    let extensions = dir.path().join("dist");
    write(&extensions, "charts/brood.json", CHARTS);
    let response = get(dir.path(), Some(&extensions), "/api/extensions").await;
    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(
        text(response).await,
        r#"[{"name":"charts","files":[{"extensions":["chart"],"entry":"index.html"}],"settings":[{"id":"grid","default":true}]}]"#
    );
}

#[tokio::test]
async fn with_no_folder_named_there_are_none() {
    let dir = tempfile::tempdir().unwrap();
    assert_eq!(
        text(get(dir.path(), None, "/api/extensions").await).await,
        "[]"
    );
    let file = get(dir.path(), None, "/extensions/charts/index.html").await;
    assert_eq!(file.status(), StatusCode::NOT_FOUND);
}

#[test]
fn a_wrong_manifest_is_refused_by_name() {
    for manifest in ["{", r#"{"name":"charts"}"#, &CHARTS.replace("charts", "x")] {
        let dir = tempfile::tempdir().unwrap();
        write(dir.path(), "charts/brood.json", manifest);
        let refusal = read_extensions(dir.path()).unwrap_err().to_string();
        assert!(refusal.contains("charts/brood.json"), "{refusal}");
    }
}

#[tokio::test]
async fn files_and_the_sdk_are_served_to_a_sandboxed_page() {
    let dir = tempfile::tempdir().unwrap();
    let extensions = dir.path().join("dist");
    write(&extensions, "charts/index.html", "<p>");
    write(&extensions, "charts/main.js", "1");
    for (path, kind) in [
        ("/extensions/charts/index.html", "text/html; charset=utf-8"),
        (
            "/extensions/charts/main.js",
            "text/javascript; charset=utf-8",
        ),
        ("/extensions.js", "text/javascript; charset=utf-8"),
    ] {
        let response = get(dir.path(), Some(&extensions), path).await;
        assert_eq!(response.status(), StatusCode::OK, "{path}");
        let headers = response.headers();
        assert_eq!(headers[header::CONTENT_TYPE], kind);
        assert_eq!(
            headers[header::CONTENT_SECURITY_POLICY],
            "sandbox allow-scripts"
        );
        assert_eq!(headers[header::ACCESS_CONTROL_ALLOW_ORIGIN], "null");
    }
}

#[tokio::test]
async fn a_path_that_leaves_the_extensions_is_refused() {
    let dir = tempfile::tempdir().unwrap();
    let extensions = dir.path().join("dist");
    write(&extensions, "charts/index.html", "<p>");
    write(dir.path(), "secret", "no");
    std::os::unix::fs::symlink(dir.path().join("secret"), extensions.join("charts/link")).unwrap();
    for path in [
        "/extensions/../secret",
        "/extensions/charts%2F..%2F..%2Fsecret",
        "/extensions/charts/link",
    ] {
        let response = get(dir.path(), Some(&extensions), path).await;
        assert!(response.status().is_client_error(), "{path}");
    }
}
