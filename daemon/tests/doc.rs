use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use brood_daemon::api::{router, AppState};
use brood_daemon::config::Store;
use brood_daemon::file::{
    create_folder, create_text, delete_file, delete_folder, move_file, read_text, write_text,
    MAX_TEXT_BYTES,
};
use brood_daemon::utils::error::Error;
use http_body_util::BodyExt;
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
    let state = AppState::new(Store::open(config.path().join("config.json")).unwrap());
    let folder = project.path().to_string_lossy().into_owned();
    state
        .store
        .update(|c| {
            c.open_project = Some(folder);
            Ok(())
        })
        .unwrap();
    let app = router(state, vec![]);
    Setup {
        app,
        project,
        _config: config,
    }
}

async fn status_of(
    app: &axum::Router,
    request: axum::http::request::Builder,
    body: &'static str,
) -> StatusCode {
    let request = request
        .header(header::CONTENT_TYPE, "application/json")
        .body(Body::from(body))
        .unwrap();
    app.clone().oneshot(request).await.unwrap().status()
}

#[test]
fn a_file_is_made_with_its_folder_and_never_over_another() {
    let dir = tempfile::tempdir().unwrap();
    create_text(dir.path(), "a/n.md", "one").unwrap();
    assert!(matches!(
        create_text(dir.path(), "a/n.md", "two"),
        Err(Error::Taken(_))
    ));
    assert_eq!(read_text(dir.path(), "a/n.md").unwrap(), "one");
}

#[test]
fn a_folder_is_made_once_and_only_inside_its_root() {
    let dir = tempfile::tempdir().unwrap();
    create_folder(dir.path(), "a/b").unwrap();
    assert!(dir.path().join("a/b").is_dir());
    assert!(matches!(
        create_folder(dir.path(), "a/b"),
        Err(Error::Taken(_))
    ));
    assert!(create_folder(dir.path(), "../out").is_err());
    assert!(!dir.path().parent().unwrap().join("out").exists());
}

#[test]
fn a_file_moves_but_not_onto_another_and_may_change_only_its_case() {
    let dir = tempfile::tempdir().unwrap();
    create_text(dir.path(), "n.md", "one").unwrap();
    create_text(dir.path(), "taken.md", "two").unwrap();
    assert!(matches!(
        move_file(dir.path(), "n.md", "taken.md"),
        Err(Error::Taken(_))
    ));
    assert_eq!(read_text(dir.path(), "taken.md").unwrap(), "two");
    move_file(dir.path(), "n.md", "N.md").unwrap();
    move_file(dir.path(), "N.md", "a/m.md").unwrap();
    assert_eq!(read_text(dir.path(), "a/m.md").unwrap(), "one");
    assert!(move_file(dir.path(), "N.md", "again.md").is_err());
}

#[test]
fn a_deleted_file_is_gone_and_a_folder_is_not_deleted() {
    let dir = tempfile::tempdir().unwrap();
    create_text(dir.path(), "a/n.md", "one").unwrap();
    assert!(delete_file(dir.path(), "a").is_err());
    delete_file(dir.path(), "a/n.md").unwrap();
    assert!(matches!(
        delete_file(dir.path(), "a/n.md"),
        Err(Error::NotFound(_))
    ));
}

#[test]
fn a_deleted_folder_goes_with_everything_in_it_and_a_file_is_not_deleted_as_one() {
    let dir = tempfile::tempdir().unwrap();
    create_text(dir.path(), "a/b/n.md", "one").unwrap();
    assert!(matches!(
        delete_folder(dir.path(), "a/b/n.md", &[]),
        Err(Error::Invalid(_))
    ));
    delete_folder(dir.path(), "a", &[]).unwrap();
    assert!(!dir.path().join("a").exists());
    assert!(matches!(
        delete_folder(dir.path(), "a", &[]),
        Err(Error::NotFound(_))
    ));
}

#[test]
fn a_kept_folder_and_what_is_in_it_are_not_deleted() {
    let dir = tempfile::tempdir().unwrap();
    create_text(dir.path(), ".repos/site/README.md", "one").unwrap();
    for kept in [".repos", ".repos/site"] {
        assert!(matches!(
            delete_folder(dir.path(), kept, &[".repos"]),
            Err(Error::Invalid(_))
        ));
    }
    assert!(dir.path().join(".repos/site/README.md").exists());
}

#[cfg(unix)]
#[test]
fn nothing_is_made_moved_or_deleted_outside_the_folder() {
    let dir = tempfile::tempdir().unwrap();
    let inner = dir.path().join("inner");
    let outer = dir.path().join("outer");
    std::fs::create_dir(&inner).unwrap();
    std::fs::create_dir(&outer).unwrap();
    std::fs::write(outer.join("s.md"), "s").unwrap();
    std::fs::write(inner.join("n.md"), "n").unwrap();
    std::os::unix::fs::symlink(&outer, inner.join("link")).unwrap();
    for out in ["../outer/new.md", "link/new.md", "link/deep/new.md"] {
        assert!(create_text(&inner, out, "x").is_err(), "{out} was made");
        assert!(move_file(&inner, "n.md", out).is_err(), "moved to {out}");
    }
    assert!(delete_file(&inner, "link/s.md").is_err());
    assert!(delete_folder(&inner, "../outer", &[]).is_err());
    assert_eq!(std::fs::read_dir(&outer).unwrap().count(), 1);
}

#[cfg(unix)]
#[test]
fn a_deleted_link_to_a_folder_leaves_what_it_leads_to() {
    let dir = tempfile::tempdir().unwrap();
    let folder = dir.path().join("folder");
    std::fs::create_dir_all(folder.join("inside")).unwrap();
    std::fs::write(folder.join("inside/s.md"), "s").unwrap();
    std::os::unix::fs::symlink(folder.join("inside"), folder.join("link")).unwrap();
    delete_folder(&folder, "link", &[]).unwrap();
    assert!(folder.join("link").symlink_metadata().is_err());
    assert!(folder.join("inside/s.md").exists());
}

#[cfg(unix)]
#[test]
fn a_deleted_link_to_a_folder_shown_as_a_file_leaves_what_it_leads_to() {
    let dir = tempfile::tempdir().unwrap();
    create_text(dir.path(), "inside/s.md", "s").unwrap();
    std::os::unix::fs::symlink(dir.path().join("inside"), dir.path().join("link")).unwrap();
    delete_file(dir.path(), "link").unwrap();
    assert!(dir.path().join("link").symlink_metadata().is_err());
    assert!(dir.path().join("inside/s.md").exists());
}

#[tokio::test]
async fn the_routes_make_move_and_delete_a_file() {
    let s = setup();
    let send = |request, body| status_of(&s.app, request, body);
    let made = r#"{"root":"project","path":"a/n.md","text":"one"}"#;
    assert_eq!(
        send(Request::post("/api/doc"), made).await,
        StatusCode::NO_CONTENT
    );
    assert_eq!(
        send(Request::post("/api/doc"), made).await,
        StatusCode::CONFLICT
    );
    let moved = r#"{"root":"project","from":"a/n.md","to":"a/m.md"}"#;
    assert_eq!(
        send(Request::put("/api/doc/move"), moved).await,
        StatusCode::NO_CONTENT
    );
    let file = s.project.path().join("a/m.md");
    assert_eq!(std::fs::read_to_string(&file).unwrap(), "one");
    let gone = Request::delete("/api/doc?root=project&path=a/m.md");
    assert_eq!(send(gone, "").await, StatusCode::NO_CONTENT);
    assert!(!file.exists());
}

#[tokio::test]
async fn the_routes_make_and_delete_a_folder_but_not_the_repos_folder() {
    let s = setup();
    let send = |request, body| status_of(&s.app, request, body);
    let made = r#"{"root":"project","path":"a/b"}"#;
    assert_eq!(
        send(Request::post("/api/doc/folder"), made).await,
        StatusCode::NO_CONTENT
    );
    let gone = Request::delete("/api/doc/folder?root=project&path=a");
    assert_eq!(send(gone, "").await, StatusCode::NO_CONTENT);
    assert!(!s.project.path().join("a").exists());
    std::fs::create_dir_all(s.project.path().join(".repos/site")).unwrap();
    let kept = Request::delete("/api/doc/folder?root=project&path=.repos");
    assert_eq!(send(kept, "").await, StatusCode::BAD_REQUEST);
    assert!(s.project.path().join(".repos/site").exists());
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
