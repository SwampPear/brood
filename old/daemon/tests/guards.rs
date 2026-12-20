use axum::body::Body;
use axum::http::{Request, StatusCode};
use brood_daemon::api::{router, web_origins, AppState};
use brood_daemon::config::Store;
use tower::ServiceExt;

const SITE: &str = "http://127.0.0.1:3000";

async fn status(method: &str, path: &str, headers: &[(&str, &str)]) -> StatusCode {
    let dir = tempfile::tempdir().unwrap();
    let state = AppState::new(Store::open(dir.path().join("config.json")).unwrap());
    let mut request = Request::builder().method(method).uri(path);
    for (name, value) in headers {
        request = request.header(*name, *value);
    }
    let request = request.body(Body::empty()).unwrap();
    router(state, web_origins(SITE))
        .oneshot(request)
        .await
        .unwrap()
        .status()
}

#[tokio::test]
async fn only_names_of_this_computer_are_answered() {
    for host in [
        "127.0.0.1:4000",
        "localhost:4000",
        "localhost",
        "[::1]:4000",
    ] {
        let answered = status("GET", "/api/health", &[("host", host)]).await;
        assert_eq!(answered, StatusCode::OK, "{host}");
    }
    for host in [
        "evil.example:4000",
        "127.0.0.1.evil.example",
        "localhost.evil.example",
        "192.168.1.5:4000",
        "",
    ] {
        for path in ["/api/health", "/extensions.js", "/"] {
            let answered = status("GET", path, &[("host", host)]).await;
            assert_eq!(answered, StatusCode::FORBIDDEN, "{host} {path}");
        }
    }
}

#[tokio::test]
async fn a_page_elsewhere_runs_no_route() {
    for origin in ["http://evil.example", "null", "http://127.0.0.1:3001"] {
        for (method, path) in [("GET", "/api/config"), ("POST", "/api/folders/choose")] {
            let answered = status(method, path, &[("origin", origin)]).await;
            assert_eq!(answered, StatusCode::FORBIDDEN, "{origin} {path}");
        }
    }
    let image = status(
        "GET",
        "/api/doc/image?root=project&path=a.png",
        &[("sec-fetch-site", "cross-site")],
    );
    assert_eq!(image.await, StatusCode::FORBIDDEN);
}

#[tokio::test]
async fn the_site_and_an_agent_are_answered() {
    for headers in [
        &[("origin", SITE)][..],
        &[("origin", SITE), ("sec-fetch-site", "cross-site")],
        &[("sec-fetch-site", "same-site")],
        &[],
    ] {
        let answered = status("GET", "/api/config", headers).await;
        assert_eq!(answered, StatusCode::OK, "{headers:?}");
    }
}

#[tokio::test]
async fn a_sandboxed_page_still_loads_the_sdk() {
    let headers = [("origin", "null"), ("sec-fetch-site", "cross-site")];
    assert_eq!(
        status("GET", "/extensions.js", &headers).await,
        StatusCode::OK
    );
}
