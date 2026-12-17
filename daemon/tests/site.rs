use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use axum::response::Response;
use brood_daemon::api::{own_origins, router, AppState};
use brood_daemon::config::Store;
use http_body_util::BodyExt;
use std::path::Path;
use tower::ServiceExt;

fn write(dir: &Path, path: &str, text: &str) {
    let file = dir.join(path);
    std::fs::create_dir_all(file.parent().unwrap()).unwrap();
    std::fs::write(file, text).unwrap();
}

async fn send(dir: &Path, site: Option<&Path>, method: &str, path: &str) -> Response {
    let state = AppState {
        site_dir: site.map(Into::into),
        ..AppState::new(Store::open(dir.join("config.json")).unwrap())
    };
    let request = Request::builder().method(method).uri(path);
    router(state, vec![])
        .oneshot(request.body(Body::empty()).unwrap())
        .await
        .unwrap()
}

async fn text(response: Response) -> String {
    let body = response.into_body().collect().await.unwrap().to_bytes();
    String::from_utf8(body.to_vec()).unwrap()
}

#[tokio::test]
async fn the_site_is_served_beside_the_api() {
    let dir = tempfile::tempdir().unwrap();
    let site = dir.path().join("site");
    write(&site, "index.html", "home");
    write(&site, "_next/static/a.js", "script");
    for (path, kind, cache, body) in [
        ("/", "text/html; charset=utf-8", "no-cache", "home"),
        (
            "/_next/static/a.js",
            "text/javascript; charset=utf-8",
            "public, max-age=31536000, immutable",
            "script",
        ),
    ] {
        let response = send(dir.path(), Some(&site), "GET", path).await;
        assert_eq!(response.status(), StatusCode::OK, "{path}");
        assert_eq!(response.headers()[header::CONTENT_TYPE], kind);
        assert_eq!(response.headers()[header::CACHE_CONTROL], cache);
        assert_eq!(text(response).await, body);
    }
    let health = send(dir.path(), Some(&site), "GET", "/api/health").await;
    assert_eq!(text(health).await, r#"{"ok":true}"#);
}

#[tokio::test]
async fn what_the_site_does_not_hold_is_not_found() {
    let dir = tempfile::tempdir().unwrap();
    let site = dir.path().join("site");
    write(&site, "index.html", "home");
    for path in ["/nothing", "/api/nothing"] {
        let response = send(dir.path(), Some(&site), "GET", path).await;
        assert_eq!(response.status(), StatusCode::NOT_FOUND, "{path}");
    }
    let none = send(dir.path(), None, "GET", "/").await;
    assert_eq!(none.status(), StatusCode::NOT_FOUND);
    let posted = send(dir.path(), Some(&site), "POST", "/").await;
    assert_eq!(posted.status(), StatusCode::METHOD_NOT_ALLOWED);
}

#[tokio::test]
async fn a_path_that_leaves_the_site_is_refused() {
    let dir = tempfile::tempdir().unwrap();
    let site = dir.path().join("site");
    write(&site, "index.html", "home");
    write(dir.path(), "secret", "no");
    std::os::unix::fs::symlink(dir.path().join("secret"), site.join("link")).unwrap();
    for path in ["/../secret", "/..%2Fsecret", "//etc/hosts", "/link"] {
        let response = send(dir.path(), Some(&site), "GET", path).await;
        assert!(response.status().is_client_error(), "{path}");
    }
}

#[test]
fn the_daemons_own_origins_are_both_names_of_this_machine() {
    assert_eq!(
        own_origins(4242),
        ["http://127.0.0.1:4242", "http://localhost:4242"]
    );
}
