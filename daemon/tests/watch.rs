mod common;

use brood_daemon::events::{Event, Events};
use brood_daemon::watch::Watcher;
use common::{add_worktree, git, project_with_a_repository};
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

#[tokio::test]
async fn a_write_to_an_automations_file_is_told_even_though_it_changes_no_name() {
    let (_dir, project) = project();
    std::fs::create_dir(project.join("automations")).unwrap();
    std::fs::write(project.join("automations/tidy.md"), "x").unwrap();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::write(project.join("automations/tidy.md"), "y").unwrap();
    assert_eq!(next(&mut heard).await, Event::Automations);
}

/// Waits out what a change set off, and answers what was told of it.
async fn told(heard: &mut Receiver<Event>) -> Vec<Event> {
    let mut told = vec![next(heard).await];
    while let Ok(event) = timeout(Duration::from_millis(700), heard.recv()).await {
        told.push(event.unwrap());
    }
    told
}

#[tokio::test]
async fn a_worktree_made_with_git_alone_is_told_and_then_a_change_in_it_is_its_own() {
    let (_dir, project) = project_with_a_repository();
    let (_watcher, mut heard) = following(&project).await;
    let worktree = project.join(".brood/worktrees/site/feature");
    add_worktree(&project, "feature", &worktree);
    assert!(told(&mut heard).await.contains(&Event::Resync));
    std::fs::write(worktree.join("draft.md"), "x").unwrap();
    assert_eq!(told(&mut heard).await, [tree("repo:site:feature")]);
}

#[tokio::test]
async fn a_checkout_put_on_another_branch_means_read_everything_and_a_commit_does_not() {
    let (_dir, project) = project_with_a_repository();
    let worktree = project.join(".brood/worktrees/site/feature");
    add_worktree(&project, "feature", &worktree);
    let (_watcher, mut heard) = following(&project).await;
    for checkout in [&project.join(".repos/site"), &worktree] {
        std::fs::write(checkout.join("readme.md"), "changed").unwrap();
        git(checkout, &["commit", "--quiet", "--all", "--message=more"]);
        git(checkout, &["status"]);
        hears_nothing(&mut heard).await;
        git(checkout, &["checkout", "--quiet", "--detach"]);
        assert_eq!(told(&mut heard).await, [Event::Resync]);
    }
}

#[tokio::test]
async fn a_worktree_that_goes_is_told_whether_git_or_a_hand_took_it() {
    let (_dir, project) = project_with_a_repository();
    let worktrees = project.join(".brood/worktrees/site");
    for branch in ["first", "second"] {
        add_worktree(&project, branch, &worktrees.join(branch));
    }
    let (_watcher, mut heard) = following(&project).await;
    let first = worktrees.join("first");
    git(
        &project.join(".repos/site"),
        &["worktree", "remove", &first.to_string_lossy()],
    );
    assert!(told(&mut heard).await.contains(&Event::Resync));
    std::fs::remove_dir_all(worktrees.join("second")).unwrap();
    assert!(told(&mut heard).await.contains(&Event::Resync));
}

#[tokio::test]
async fn a_worktree_outside_the_project_is_watched_from_when_it_is_made_until_it_goes() {
    let (dir, project) = project_with_a_repository();
    let (_watcher, mut heard) = following(&project).await;
    let outside = std::fs::canonicalize(dir.path()).unwrap().join("away");
    add_worktree(&project, "away", &outside);
    assert!(told(&mut heard).await.contains(&Event::Resync));
    std::fs::write(outside.join("draft.md"), "x").unwrap();
    let root = format!("repo:site:{}", outside.display());
    assert_eq!(told(&mut heard).await, [tree(&root)]);
    std::fs::remove_file(outside.join("draft.md")).unwrap();
    assert_eq!(told(&mut heard).await, [tree(&root)]);
    git(
        &project.join(".repos/site"),
        &["worktree", "remove", &outside.to_string_lossy()],
    );
    assert!(told(&mut heard).await.contains(&Event::Resync));
    std::fs::create_dir(&outside).unwrap();
    std::fs::write(outside.join("draft.md"), "x").unwrap();
    hears_nothing(&mut heard).await;
}

#[tokio::test]
async fn the_rest_of_the_context_folder_is_not_told() {
    let (_dir, project) = project_with_a_repository();
    std::fs::create_dir_all(project.join(".brood/asleep")).unwrap();
    let (_watcher, mut heard) = following(&project).await;
    std::fs::write(project.join(".brood/asleep/site"), "x").unwrap();
    hears_nothing(&mut heard).await;
}
