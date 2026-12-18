use brood_daemon::agent::Outcome;
use brood_daemon::automation::{parse, schedule_of, Run, Schedule, TriggerHooks, Triggers};
use brood_daemon::events::{Event, Events};
use brood_daemon::github::GitHub;
use brood_daemon::utils::error::{Error, Result};
use brood_daemon::utils::time::now;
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
const REVIEWS: &str = "{github: {on: pull_request, repo: o/r}}";

type Refusal = fn() -> Error;

struct Setup {
    triggers: Triggers,
    events: Arc<Events>,
    hooks: Arc<TriggerHooks>,
    open: Arc<Mutex<Option<String>>>,
    started: Arc<Mutex<Vec<String>>>,
    refusal: Arc<Mutex<Option<Refusal>>>,
    runs: Arc<Mutex<Vec<Run>>>,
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
        let runs = Arc::new(Mutex::new(vec![]));
        let logged = runs.clone();
        let events = Arc::new(Events::new());
        let (opened, starts, refuses) = (open.clone(), started.clone(), refusal.clone());
        let hooks = Arc::new(TriggerHooks {
            open_project: Box::new(move || opened.lock().unwrap().clone()),
            runs: Box::new(move |_| Ok(logged.lock().unwrap().clone())),
            start: Box::new(move |_, automation, fired| -> Result<()> {
                if let Some(refusal) = *refuses.lock().unwrap() {
                    return Err(refusal());
                }
                starts.lock().unwrap().push(format!(
                    "{automation}: {}",
                    fired.subject.unwrap_or(fired.trigger)
                ));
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
            runs,
            gh,
            project,
        };
        setup.write("review", REVIEWS);
        setup
    }

    /// An active automation that the trigger written starts.
    fn write(&self, automation: &str, trigger: &str) {
        self.write_file(
            automation,
            &format!("---\nactive: true\nnodes:\n  go: {{trigger: {trigger}}}\n  step: {{after: [go], agent: worker}}\n---\n"),
        );
    }

    fn write_file(&self, automation: &str, text: &str) {
        for (folder, name, text) in [
            ("agents", "worker", "---\nterminalAgent: claude\n---\nWork."),
            ("automations", automation, text),
        ] {
            let folder = self.project.path().join(folder);
            std::fs::create_dir_all(&folder).unwrap();
            std::fs::write(folder.join(format!("{name}.md")), text).unwrap();
        }
    }

    /// Logs a run that started this long ago, as the newest.
    fn ran(&self, automation: &str, ago: Duration, started_by: Option<&str>) {
        let run = Run {
            automation: automation.into(),
            id: "a run".into(),
            started_at: now() - ago.as_millis() as u64,
            ended_at: None,
            outcome: Outcome::Ended,
            started_by: started_by.map(str::to_owned),
            steps: vec![],
        };
        self.runs.lock().unwrap().insert(0, run);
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
async fn an_issue_starts_the_automation_that_names_it() {
    let setup = Setup::new();
    setup.write("review", "{github: {on: issue, repo: o/other}}");
    setup.look().await;
    setup.opened("issues", &[1]);
    setup.look().await;
    assert_eq!(
        setup.started(),
        ["review: o/other#1 — https://github.com/o/other/issues/1"]
    );
}

#[tokio::test]
async fn what_is_opened_while_its_automation_runs_waits_for_it() {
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
    assert_eq!(told.try_recv(), Ok(Event::Automations));
    assert!(told.try_recv().is_err());

    setup.during_a_poll("");
    setup.look().await;
    assert_eq!(setup.notice(), None);
    assert_eq!(told.try_recv(), Ok(Event::Automations));
    assert_eq!(setup.started(), [pull(1)]);
}

#[tokio::test]
async fn a_trigger_removed_while_a_poll_is_out_starts_nothing() {
    let setup = Setup::new();
    setup.look().await;
    setup.opened("pulls", &[1]);
    let file = setup.project.path().join("automations/review.md");
    setup.during_a_poll(&format!("rm '{}'", file.display()));
    setup.look().await;
    setup.during_a_poll("");
    setup.write("review", REVIEWS);
    setup.look().await;
    assert_eq!(setup.started(), Vec::<String>::new());
}

#[tokio::test]
async fn only_active_automations_that_can_run_in_the_open_project_are_polled() {
    let setup = Setup::new();
    setup.write_file(
        "review",
        "---\nnodes:\n  go: {trigger: {github: {on: issue, repo: o/r}}}\n---\n",
    );
    setup.write_file("broken", "---\nactive: true\nnodes:\n  go: {trigger: {github: {on: issue, repo: o/r}}}\n  step: {after: [go], agent: nobody}\n---\n");
    setup.write("by-hand", "manual");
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

const HOUR: Duration = Duration::from_secs(60 * 60);

async fn due(setup: &Setup) -> Vec<String> {
    setup.started.lock().unwrap().clear();
    setup.triggers.start_due(&setup.hooks).await.unwrap();
    setup.started()
}

#[tokio::test]
async fn a_schedule_is_due_its_interval_after_the_last_run_github_did_not_start() {
    let setup = Setup::new();
    setup.write("tidy", "{every: 1h}");
    assert_eq!(due(&setup).await, ["tidy: go"]);
    setup.ran("tidy", HOUR * 3, None);
    assert_eq!(due(&setup).await, ["tidy: go"]);
    setup.ran("tidy", HOUR / 2, Some("o/r#1"));
    assert_eq!(due(&setup).await, ["tidy: go"]);
    setup.ran("review", HOUR / 2, None);
    assert_eq!(due(&setup).await, ["tidy: go"]);
    setup.ran("tidy", HOUR - Duration::from_secs(40), None);
    assert!(due(&setup).await.is_empty());
    setup.runs.lock().unwrap().remove(0);
    setup.ran("tidy", HOUR - Duration::from_secs(20), None);
    assert_eq!(due(&setup).await, ["tidy: go"]);
}

#[tokio::test]
async fn a_schedule_is_passed_over_while_its_automation_runs_or_is_not_active() {
    let setup = Setup::new();
    setup.write("tidy", "{every: 1h}");
    setup.refuse(Some(|| Error::Taken("tidy is already running.".into())));
    assert!(due(&setup).await.is_empty());
    setup.refuse(None);
    assert_eq!(due(&setup).await, ["tidy: go"]);
    setup.write_file("tidy", "---\nnodes:\n  go: {trigger: {every: 1h}}\n---\n");
    assert!(due(&setup).await.is_empty());
}

#[tokio::test]
async fn a_schedule_goes_before_what_waits_from_github() {
    let setup = Setup::new();
    setup.write("tidy", "{every: 1h}");
    setup.look().await;
    setup.opened("pulls", &[1]);
    setup
        .triggers
        .poll(Duration::ZERO, &setup.hooks)
        .await
        .unwrap();
    let started = setup.started.clone();
    let Setup {
        triggers,
        events,
        hooks,
        gh: _gh,
        project: _project,
        ..
    } = setup;
    let hooks = Arc::into_inner(hooks).unwrap();
    let watching = tokio::spawn(async move { triggers.watch(HOUR, hooks).await });
    while started.lock().unwrap().len() < 2 {
        tokio::time::sleep(Duration::from_millis(20)).await;
    }
    events.close();
    watching.await.unwrap();
    assert_eq!(
        started.lock().unwrap()[..2],
        ["tidy: go".to_owned(), pull(1)]
    );
}

fn run_of(automation: &str, started_at: u64, outcome: Outcome, started_by: Option<&str>) -> Run {
    Run {
        automation: automation.into(),
        id: "a run".into(),
        started_at,
        ended_at: None,
        outcome,
        started_by: started_by.map(str::to_owned),
        steps: vec![],
    }
}

#[test]
fn a_schedule_is_next_due_as_it_will_start_and_not_while_its_automation_runs() {
    let every = |interval: &str| {
        let text = format!("---\nactive: true\nnodes:\n  go: {{trigger: {{every: {interval}}}}}\n  more: {{trigger: {{every: 2h}}}}\n---\n");
        parse("tidy", &text, &[])
    };
    let at = 10 * HOUR.as_millis() as u64;
    let wait = (HOUR - Duration::from_secs(30)).as_millis() as u64;
    let hourly = every("1h");
    let schedule = |runs: &[Run]| schedule_of(&hourly, runs, at);
    assert_eq!(
        schedule(&[]),
        Some(Schedule {
            next_due_at: at,
            every_ms: wait
        })
    );
    let last = at - HOUR.as_millis() as u64 / 2;
    let ran = [
        run_of("tidy", last, Outcome::Ended, None),
        run_of("tidy", at - 1, Outcome::Ended, Some("o/r#1")),
    ];
    assert_eq!(
        schedule(&[ran[1].clone(), ran[0].clone()])
            .unwrap()
            .next_due_at,
        last + wait
    );
    assert_eq!(
        schedule(&[run_of("tidy", last, Outcome::Running, None)]),
        None
    );
    let resting = parse(
        "tidy",
        "---\nnodes:\n  go: {trigger: {every: 1h}}\n---\n",
        &[],
    );
    assert_eq!(schedule_of(&resting, &[], at), None);
}
