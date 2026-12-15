use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use brood_daemon::api::{router, AppState};
use brood_daemon::config::Store;
use brood_daemon::file::{read_text, write_text, MAX_TEXT_BYTES};
use brood_daemon::watch::Watcher;
use http_body_util::BodyExt;
use std::sync::Arc;
use tower::ServiceExt;

#[test]
fn a_file_is_read_and_written_back() {
    let dir = tempfile::tempdir().unwrap();
    std::fs::create_dir(dir.path().join("a")).unwrap();
    std::fs::write(dir.path().join("a/n.md"), "one").unwrap();
    assert_eq!(read_text(dir.path(), "a/n.md").unwrap(), "one");
    write_text(dir.path(), "a/n.md", "two").unwrap();
    assert_eq!(read_text(dir.path(), "a/n.md").unwrap(), "two");
}

#[test]
fn a_write_leaves_no_temp_file_behind() {
    let dir = tempfile::tempdir().unwrap();
    std::fs::write(dir.path().join("n.md"), "one").unwrap();
    write_text(dir.path(), "n.md", "two").unwrap();
    let names: Vec<_> = std::fs::read_dir(dir.path())
        .unwrap()
        .map(|e| e.unwrap().file_name())
        .collect();
    assert_eq!(names, ["n.md"]);
}

#[test]
fn a_path_that_climbs_or_is_absolute_is_refused() {
    let dir = tempfile::tempdir().unwrap();
    let inner = dir.path().join("inner");
    std::fs::create_dir(&inner).unwrap();
    std::fs::write(dir.path().join("secret.md"), "s").unwrap();
    assert!(read_text(&inner, "../secret.md").is_err());
    assert!(read_text(&inner, dir.path().join("secret.md").to_str().unwrap()).is_err());
    assert!(write_text(&inner, "../secret.md", "x").is_err());
    assert_eq!(
        std::fs::read_to_string(dir.path().join("secret.md")).unwrap(),
        "s"
    );
}

#[cfg(unix)]
#[test]
fn a_link_out_of_the_folder_is_refused() {
    let dir = tempfile::tempdir().unwrap();
    let inner = dir.path().join("inner");
    std::fs::create_dir(&inner).unwrap();
    std::fs::write(dir.path().join("secret.md"), "s").unwrap();
    std::os::unix::fs::symlink(dir.path().join("secret.md"), inner.join("link.md")).unwrap();
    assert!(read_text(&inner, "link.md").is_err());
    assert!(write_text(&inner, "link.md", "x").is_err());
}

#[test]
fn a_missing_file_a_folder_and_non_text_are_refused() {
    let dir = tempfile::tempdir().unwrap();
    std::fs::create_dir(dir.path().join("d")).unwrap();
    std::fs::write(dir.path().join("b.bin"), [0xff, 0xfe, 0x00]).unwrap();
    assert!(read_text(dir.path(), "nope.md").is_err());
    assert!(read_text(dir.path(), "d").is_err());
    assert!(read_text(dir.path(), "b.bin")
        .unwrap_err()
        .to_string()
        .contains("not text"));
}

#[test]
fn a_file_too_large_is_refused() {
    let dir = tempfile::tempdir().unwrap();
    std::fs::write(
        dir.path().join("big.txt"),
        vec![b'a'; MAX_TEXT_BYTES as usize + 1],
    )
    .unwrap();
    assert!(read_text(dir.path(), "big.txt")
        .unwrap_err()
        .to_string()
        .contains("too large"));
}

struct Setup {
    app: axum::Router,
    project: tempfile::TempDir,
    _config: tempfile::TempDir,
}

fn setup() -> Setup {
    let config = tempfile::tempdir().unwrap();
    let project = tempfile::tempdir().unwrap();
    std::fs::create_dir(project.path().join(".repos")).unwrap();
    let store = Arc::new(Store::open(config.path().join("config.json")).unwrap());
    let folder = project.path().to_string_lossy().into_owned();
    store
        .update(|c| {
            c.open_project = Some(folder);
            Ok(())
        })
        .unwrap();
    let app = router(
        AppState {
            store,
            watcher: Arc::new(Watcher::new()),
        },
        vec![],
    );
    Setup {
        app,
        project,
        _config: config,
    }
}

#[tokio::test]
async fn the_routes_read_write_and_serve_an_image() {
    let s = setup();
    std::fs::write(s.project.path().join("n.md"), "one").unwrap();
    std::fs::write(s.project.path().join("p.png"), [1, 2, 3]).unwrap();

    let got = s
        .app
        .clone()
        .oneshot(
            Request::get("/api/doc?root=project&path=n.md")
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(got.status(), StatusCode::OK);
    let body = got.into_body().collect().await.unwrap().to_bytes();
    assert_eq!(&body[..], br#"{"text":"one"}"#);

    let put = Request::put("/api/doc")
        .header(header::CONTENT_TYPE, "application/json")
        .body(Body::from(
            r#"{"root":"project","path":"n.md","text":"two"}"#,
        ))
        .unwrap();
    assert_eq!(
        s.app.clone().oneshot(put).await.unwrap().status(),
        StatusCode::NO_CONTENT
    );
    assert_eq!(
        std::fs::read_to_string(s.project.path().join("n.md")).unwrap(),
        "two"
    );

    let image = s
        .app
        .clone()
        .oneshot(
            Request::get("/api/doc/image?root=project&path=p.png")
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(image.headers()[header::CONTENT_TYPE], "image/png");
    assert_eq!(
        &image.into_body().collect().await.unwrap().to_bytes()[..],
        [1, 2, 3]
    );

    let text_as_image = s
        .app
        .clone()
        .oneshot(
            Request::get("/api/doc/image?root=project&path=n.md")
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(text_as_image.status(), StatusCode::BAD_REQUEST);
    let unknown_root = s
        .app
        .oneshot(
            Request::get("/api/doc?root=repo:nope&path=n.md")
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(unknown_root.status(), StatusCode::NOT_FOUND);
}
