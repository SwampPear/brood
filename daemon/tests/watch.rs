use brood_daemon::events::{Event, Events};
use brood_daemon::watch::Watcher;
use std::path::{Path, PathBuf};
use std::sync::Arc;
use std::time::Duration;
use tokio::sync::broadcast::{error::TryRecvError, Receiver};
use tokio::time::{sleep, timeout};

/// A project with a `site` repo, made before anything watches it; a folder is its real path, as a watch reports them.
fn project() -> (tempfile::TempDir, PathBuf) {
    let dir = tempfile::tempdir().unwrap();
    let project = std::fs::canonicalize(dir.path()).unwrap().join("handbook");
    let site = project.join(".repos/site");
    std::fs::create_dir_all(site.join("src")).unwrap();
    std::fs::write(site.join(".gitignore"), "dist/\n").unwrap();
    std::fs::create_dir_all(site.join("dist")).unwrap();
    std::fs::write(project.join("notes.md"), "x").unwrap();
    (dir, project)
}

/// Follows the project, and waits until what making it left behind has been heard.
async fn following(project: &Path) -> (Watcher, Receiver<Event>) {
    let events = Arc::new(Events::new());
    let mut heard = events.subscribe();
    let watcher = Watcher::new(events);
    watcher.follow(Some(project)).unwrap();
    assert_eq!(heard.recv().await.unwrap(), Event::Resync);
    sleep(Duration::from_millis(600)).await;
    while heard.try_recv().is_ok() {}
    (watcher, heard)
}

async fn next(heard: &mut Receiver<Event>) -> Event {
    timeout(Duration::from_secs(5), heard.recv())
        .await
        .expect("nothing was heard")
        .unwrap()
}

async fn hears_nothing(heard: &mut Receiver<Event>) {
    sleep(Duration::from_millis(700)).await;
    assert_eq!(heard.try_recv().unwrap_err(), TryRecvError::Empty);
}

fn tree(root: &str) -> Event {
    Event::Tree { root: root.into() }
}

#[tokio::test]
async fn a_burst_of_changes_in_a_repo_is_one_event_for_that_repo() {
    let (_dir, project) = project();
    let (_watcher, mut heard) = following(&project).await;
    for index in 0..5 {
        std::fs::write(project.join(format!(".repos/site/src/f{index}.rs")), "x").unwrap();
    }
    assert_eq!(next(&mut heard).await, tree("repo:site"));
    hears_nothing(&mut heard).await;
}

#[tokio::test]
async fn a_change_in_the_notes_and_one_in_a_repo_are_told_apart() {
    let (_dir, project) = project();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::write(project.join("plan.md"), "x").unwrap();
    assert_eq!(next(&mut heard).await, tree("project"));
    std::fs::write(project.join(".repos/site/main.rs"), "x").unwrap();
    assert_eq!(next(&mut heard).await, tree("repo:site"));
}

#[tokio::test]
async fn a_change_inside_an_ignored_folder_is_not_told() {
    let (_dir, project) = project();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::write(project.join(".repos/site/dist/bundle.js"), "x").unwrap();
    hears_nothing(&mut heard).await;
}

#[tokio::test]
async fn a_write_that_changes_no_name_is_not_told() {
    let (_dir, project) = project();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::write(project.join("notes.md"), "something else").unwrap();
    hears_nothing(&mut heard).await;
}

#[tokio::test]
async fn a_change_inside_git_is_not_told() {
    let (_dir, project) = project();
    std::fs::create_dir_all(project.join(".repos/site/.git")).unwrap();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::write(project.join(".repos/site/.git/HEAD"), "x").unwrap();
    hears_nothing(&mut heard).await;
}

#[tokio::test]
async fn a_repo_appearing_or_going_means_read_everything() {
    let (_dir, project) = project();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::create_dir_all(project.join(".repos/api")).unwrap();
    assert_eq!(next(&mut heard).await, Event::Resync);
}

#[tokio::test]
async fn following_another_project_leaves_the_first_unwatched_and_says_to_read_everything() {
    let (_first_dir, first) = project();
    let (_second_dir, second) = project();
    let (watcher, mut heard) = following(&first).await;
    watcher.follow(Some(&second)).unwrap();
    assert_eq!(next(&mut heard).await, Event::Resync);
    sleep(Duration::from_millis(600)).await;
    while heard.try_recv().is_ok() {}
    std::fs::write(first.join("plan.md"), "x").unwrap();
    hears_nothing(&mut heard).await;
    std::fs::write(second.join("plan.md"), "x").unwrap();
    assert_eq!(next(&mut heard).await, tree("project"));
}

#[tokio::test]
async fn following_nothing_stops_the_watch() {
    let (_dir, project) = project();
    let (watcher, mut heard) = following(&project).await;
    watcher.follow(None).unwrap();
    assert_eq!(next(&mut heard).await, Event::Resync);
    std::fs::write(project.join("plan.md"), "x").unwrap();
    hears_nothing(&mut heard).await;
}

#[cfg(unix)]
#[tokio::test]
async fn a_project_reached_through_a_link_is_watched_by_its_real_path() {
    let (dir, project) = project();
    let link = dir.path().join("link");
    std::os::unix::fs::symlink(&project, &link).unwrap();
    let (_watcher, mut heard) = following(&link).await;
    std::fs::write(project.join("plan.md"), "x").unwrap();
    assert_eq!(next(&mut heard).await, tree("project"));
}

#[tokio::test]
async fn a_folder_that_is_not_there_cannot_be_followed() {
    let watcher = Watcher::new(Arc::new(Events::new()));
    assert!(watcher.follow(Some(Path::new("/no/such/folder"))).is_err());
}

#[tokio::test]
async fn closing_resolves_the_closed_signal() {
    let events = Events::new();
    let mut closed = events.closed();
    events.close();
    timeout(Duration::from_secs(1), closed.wait_for(|closed| *closed))
        .await
        .unwrap()
        .unwrap();
}

#[tokio::test]
async fn a_write_to_an_agents_file_is_told_even_though_it_changes_no_name() {
    let (_dir, project) = project();
    std::fs::create_dir(project.join("agents")).unwrap();
    std::fs::write(project.join("agents/tidy.md"), "x").unwrap();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::write(project.join("agents/tidy.md"), "y").unwrap();
    assert_eq!(next(&mut heard).await, Event::Agents);
}
