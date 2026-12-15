use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use brood_daemon::api::{router, web_origins, AppState};
use brood_daemon::config::Store;
use http_body_util::BodyExt;
use std::sync::Arc;
use tower::ServiceExt;

fn app(origins: &str) -> (axum::Router, tempfile::TempDir) {
    let dir = tempfile::tempdir().unwrap();
    let store = Arc::new(Store::open(dir.path().join("config.json")).unwrap());
    (router(AppState { store }, web_origins(origins)), dir)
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
