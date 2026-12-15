use brood_daemon::agent::{TriggerHooks, Triggers};
use brood_daemon::events::{Event, Events};
use brood_daemon::github::GitHub;
use brood_daemon::utils::error::{Error, Result};
use std::os::unix::fs::PermissionsExt;
use std::path::Path;
use std::sync::{Arc, Mutex};
use std::time::Duration;

/// Stands in for gh: does what `during` says, then answers each list from a file beside it.
const FAKE_GH: &str = r#"#!/bin/sh
here=$(dirname "$0")
echo "$*" >> "$here/asked"
if [ -f "$here/during" ]; then . "$here/during"; fi
for path; do :; done
list=${path%%\?*}
if [ -f "$here/${list##*/}.json" ]; then cat "$here/${list##*/}.json"; else echo '[]'; fi
"#;

const SIGNED_OUT: &str = "exit 4";
const REVIEWS: &str = "---\nterminalAgent: claude\nonPullRequest: o/r\n---\n\nReview it.\n";

type Refusal = fn() -> Error;

struct Setup {
    triggers: Triggers,
    events: Arc<Events>,
    hooks: Arc<TriggerHooks>,
    open: Arc<Mutex<Option<String>>>,
    started: Arc<Mutex<Vec<String>>>,
    refusal: Arc<Mutex<Option<Refusal>>>,
    gh: tempfile::TempDir,
    project: tempfile::TempDir,
}

impl Setup {
    fn new() -> Setup {
        let gh = tempfile::tempdir().unwrap();
        let program = gh.path().join("gh");
        std::fs::write(&program, FAKE_GH).unwrap();
        std::fs::set_permissions(&program, std::fs::Permissions::from_mode(0o755)).unwrap();
        let project = tempfile::tempdir().unwrap();
        let open = Arc::new(Mutex::new(Some(
            project.path().to_string_lossy().into_owned(),
        )));
        let started = Arc::new(Mutex::new(vec![]));
        let refusal = Arc::new(Mutex::new(None::<Refusal>));
        let events = Arc::new(Events::new());
        let (opened, starts, refuses) = (open.clone(), started.clone(), refusal.clone());
        let hooks = Arc::new(TriggerHooks {
            open_project: Box::new(move || opened.lock().unwrap().clone()),
            start: Box::new(move |_, agent, started_by| -> Result<()> {
                if let Some(refusal) = *refuses.lock().unwrap() {
                    return Err(refusal());
                }
                starts
                    .lock()
                    .unwrap()
                    .push(format!("{agent}: {started_by}"));
                Ok(())
            }),
        });
        let setup = Setup {
            triggers: Triggers::new(GitHub::new(program), events.clone()),
            events,
            hooks,
            open,
            started,
            refusal,
            gh,
            project,
        };
        setup.write("review", REVIEWS);
        setup
    }

    fn write(&self, agent: &str, text: &str) {
        let agents = self.project.path().join("agents");
        std::fs::create_dir_all(&agents).unwrap();
        std::fs::write(agents.join(format!("{agent}.md")), text).unwrap();
    }

    /// What GitHub lists, newest first.
    fn opened(&self, list: &str, numbers: &[u64]) {
        let listed: Vec<_> = numbers
            .iter()
            .map(|number| serde_json::json!({ "number": number, "title": "a title", "author_association": "OWNER" }))
            .collect();
        let file = self.gh.path().join(format!("{list}.json"));
        std::fs::write(file, serde_json::to_vec(&listed).unwrap()).unwrap();
    }

    fn during_a_poll(&self, script: &str) {
        std::fs::write(self.gh.path().join("during"), script).unwrap();
    }

    fn refuse(&self, refusal: Option<Refusal>) {
        *self.refusal.lock().unwrap() = refusal;
    }

    async fn look(&self) {
        self.triggers
            .poll(Duration::ZERO, &self.hooks)
            .await
            .unwrap();
        self.triggers.start_waiting(&self.hooks).await;
    }

    fn started(&self) -> Vec<String> {
        self.started.lock().unwrap().clone()
    }

    fn polls(&self) -> usize {
        std::fs::read_to_string(self.gh.path().join("asked"))
            .map_or(0, |asked| asked.lines().count())
    }

    fn notice(&self) -> Option<String> {
        let project = self.project.path().to_string_lossy();
        self.triggers.notice(&project, "review")
    }
}

fn pull(number: u64) -> String {
    format!("review: o/r#{number} — https://github.com/o/r/pull/{number}")
}

#[tokio::test]
async fn a_first_poll_starts_nothing_and_each_thing_opened_after_it_starts_a_run() {
    let setup = Setup::new();
    setup.opened("pulls", &[1]);
    setup.look().await;
    assert_eq!(setup.started(), Vec::<String>::new());
    setup.opened("pulls", &[3, 2, 1]);
    setup.look().await;
    assert_eq!(setup.started(), [pull(2)]);
    setup.look().await;
    setup.look().await;
    assert_eq!(setup.started(), [pull(2), pull(3)]);
}

#[tokio::test]
async fn an_issue_starts_the_agent_that_names_it() {
    let setup = Setup::new();
    setup.write(
        "review",
        &REVIEWS.replace("---\n\n", "onIssue: o/other\n---\n\n"),
    );
    setup.look().await;
    setup.opened("issues", &[1]);
    setup.look().await;
    assert_eq!(
        setup.started(),
        ["review: o/other#1 — https://github.com/o/other/issues/1"]
    );
}

#[tokio::test]
async fn what_is_opened_while_its_agent_runs_waits_for_it() {
    let setup = Setup::new();
    setup.look().await;
    setup.opened("pulls", &[1]);
    setup.refuse(Some(|| Error::Taken("review is already running.".into())));
    setup.look().await;
    setup.look().await;
    setup.refuse(None);
    setup.look().await;
    setup.look().await;
    assert_eq!(setup.started(), [pull(1)]);
}

#[tokio::test]
async fn a_start_refused_for_any_other_reason_is_not_tried_again() {
    let setup = Setup::new();
    setup.look().await;
    setup.opened("pulls", &[2, 1]);
    setup.refuse(Some(|| Error::Invalid("It cannot start.".into())));
    setup.look().await;
    setup.refuse(None);
    setup.look().await;
    setup.look().await;
    assert_eq!(setup.started(), [pull(2)]);
}

#[tokio::test]
async fn what_came_while_polls_failed_starts_once_one_works_and_the_pages_are_told_of_each_change()
{
    let setup = Setup::new();
    setup.look().await;
    assert_eq!(setup.notice(), None);
    let mut told = setup.events.subscribe();
    setup.during_a_poll(SIGNED_OUT);
    setup.opened("pulls", &[1]);
    setup.look().await;
    setup.look().await;
    assert_eq!(
        setup.notice().unwrap(),
        "o/r is not being watched. Nobody is signed in to GitHub: run gh auth login in a terminal."
    );
    assert_eq!(told.try_recv(), Ok(Event::Agents));
    assert!(told.try_recv().is_err());

    setup.during_a_poll("");
    setup.look().await;
    assert_eq!(setup.notice(), None);
    assert_eq!(told.try_recv(), Ok(Event::Agents));
    assert_eq!(setup.started(), [pull(1)]);
}

#[tokio::test]
async fn a_trigger_removed_while_a_poll_is_out_starts_nothing() {
    let setup = Setup::new();
    setup.look().await;
    setup.opened("pulls", &[1]);
    let file = setup.project.path().join("agents/review.md");
    setup.during_a_poll(&format!("rm '{}'", file.display()));
    setup.look().await;
    setup.during_a_poll("");
    setup.write("review", REVIEWS);
    setup.look().await;
    assert_eq!(setup.started(), Vec::<String>::new());
}

#[tokio::test]
async fn only_agents_that_can_run_in_the_open_project_are_polled() {
    let setup = Setup::new();
    setup.write("review", "---\nterminalAgent: claude\nonIssue: o/r\n---\n");
    setup.write(
        "broken",
        "---\nterminalAgent: vim\nonIssue: o/r\n---\nTidy.",
    );
    setup.write("by-hand", "---\nterminalAgent: claude\n---\nTidy.");
    setup.look().await;
    assert_eq!(setup.polls(), 0);
    setup.write("review", REVIEWS);
    *setup.open.lock().unwrap() = None;
    setup.look().await;
    assert_eq!(setup.polls(), 0);
}

#[tokio::test]
async fn what_is_opened_while_another_project_is_open_starts_nothing() {
    let setup = Setup::new();
    setup.look().await;
    let other = tempfile::tempdir().unwrap();
    let mine = setup
        .open
        .lock()
        .unwrap()
        .replace(other.path().to_string_lossy().into_owned());
    setup.look().await;
    setup.opened("pulls", &[1]);
    *setup.open.lock().unwrap() = mine;
    setup.look().await;
    setup.look().await;
    assert_eq!(setup.started(), Vec::<String>::new());
}

#[tokio::test]
async fn a_trigger_is_polled_again_only_once_its_time_has_passed() {
    let setup = Setup::new();
    for _ in 0..3 {
        let hour = Duration::from_secs(60 * 60);
        setup.triggers.poll(hour, &setup.hooks).await.unwrap();
    }
    assert_eq!(setup.polls(), 1);
}

#[tokio::test]
async fn watching_stops_at_once_when_the_daemon_does_though_a_poll_is_out() {
    let setup = Setup::new();
    setup.during_a_poll("sleep 30");
    let Setup {
        triggers,
        events,
        hooks,
        gh,
        ..
    } = setup;
    let hooks = Arc::into_inner(hooks).unwrap();
    let watching = tokio::spawn(async move {
        triggers.watch(Duration::from_secs(1), hooks).await;
    });
    let asked: &Path = &gh.path().join("asked");
    while !asked.exists() {
        tokio::time::sleep(Duration::from_millis(20)).await;
    }
    events.close();
    tokio::time::timeout(Duration::from_secs(2), watching)
        .await
        .expect("it went on watching")
        .unwrap();
}
