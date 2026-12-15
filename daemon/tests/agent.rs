use brood_daemon::agent::{
    command_for, list, parse, Agent, Cause, HandOff, Handoff, Limits, Outcome, Run, Runner,
    NOTE_BYTES,
};
use brood_daemon::events::Events;
use brood_daemon::inbox::Inbox;
use brood_daemon::terminal::{Opening, Shells};
use brood_daemon::utils::error::{Error, Result};
use std::collections::BTreeMap;
use std::path::Path;
use std::sync::Arc;
use std::time::{Duration, Instant};
use tokio::time::sleep;

const PATIENCE: Duration = Duration::from_secs(10);
const RUNNABLE: &str = "---\nterminalAgent: claude\n---\n\nTidy the notes.\n";
/// Writes as an agent's spinner does, long enough to be seen working.
const WORKS: &str = "for i in 1 2 3 4 5 6 7 8 9 10; do echo $i; sleep 0.1; done";

struct Setup {
    shells: Arc<Shells>,
    inbox: Arc<Inbox>,
    runner: Arc<Runner>,
    dir: tempfile::TempDir,
}

fn no_limits() -> Limits {
    Limits {
        time: PATIENCE * 10,
        idle: PATIENCE * 10,
        start: PATIENCE * 10,
    }
}

impl Setup {
    fn new(limits: Limits) -> Setup {
        let events = Arc::new(Events::new());
        let shells = Shells::new(events.clone());
        let inbox = Arc::new(Inbox::new(shells.clone(), events.clone()));
        let dir = tempfile::tempdir().unwrap();
        std::fs::create_dir(dir.path().join("agents")).unwrap();
        std::fs::write(dir.path().join("agents/tidy.md"), RUNNABLE).unwrap();
        Setup {
            runner: Runner::new(shells.clone(), inbox.clone(), events, limits),
            shells,
            inbox,
            dir,
        }
    }

    fn project(&self) -> &str {
        self.dir.path().to_str().unwrap()
    }

    fn run(&self, command: &str) -> Result<Run> {
        self.runner
            .run(self.project(), "tidy", None, |agent, _| {
                let home = self.dir.path().to_string_lossy().into_owned();
                Ok(Opening {
                    project: self.project().into(),
                    dir: self.dir.path().to_path_buf(),
                    agent: Some(agent.terminal_agent.clone()),
                    command: Some(format!("{command}; exit")),
                    env: [
                        ("SHELL".into(), "/bin/sh".into()),
                        ("HOME".into(), home),
                        ("PS1".into(), "$ ".into()),
                    ]
                    .into(),
                    ..Opening::default()
                })
            })
            .map(|(run, _)| run)
    }

    fn logged(&self) -> Run {
        self.runner.runs(self.project()).unwrap().remove(0)
    }

    async fn ended(&self) -> Run {
        self.until("the run never ended", || {
            self.logged().outcome != Outcome::Running
        })
        .await;
        self.logged()
    }

    async fn until(&self, otherwise: &str, done: impl Fn() -> bool) {
        let started = Instant::now();
        while !done() {
            assert!(started.elapsed() < PATIENCE, "{otherwise}");
            sleep(Duration::from_millis(20)).await;
        }
    }
}

fn said(note: &str, failed: bool) -> HandOff {
    HandOff {
        note: note.into(),
        failed,
    }
}

#[test]
fn a_file_says_which_terminal_agent_runs_it_and_what_that_is_told() {
    let agent = parse(
        "tidy",
        "---\nterminalAgent: claude\nmodel: \"opus\"\n---\n\nTidy.\n\n---\n\nAll of it.\n",
    );
    assert_eq!(
        agent,
        Agent {
            name: "tidy".into(),
            terminal_agent: "claude".into(),
            model: Some("opus".into()),
            on_pull_request: None,
            on_issue: None,
            instructions: "Tidy.\n\n---\n\nAll of it.".into(),
            problem: None,
        }
    );
}

#[test]
fn a_file_that_cannot_run_says_why() {
    for (text, why) in [
        ("Tidy.", "no frontmatter"),
        ("---\nterminalAgent: claude\n", "no frontmatter"),
        ("---\nterminalAgent: vim\n---\nTidy.", "\"vim\""),
        ("---\nmodel: opus\n---\nTidy.", "terminal agent"),
        (
            "---\nterminalAgent: claude\nmodel: a b\n---\nTidy.",
            "a space",
        ),
        (
            "---\nterminalAgent: claude\ntriggers:\n  - every: 1h\n---\nTidy.",
            "triggers",
        ),
        ("---\ntype: decision\n---\nChoose.", "type"),
    ] {
        let problem = parse("tidy", text).problem.expect(text);
        assert!(problem.contains(why), "{text:?} says {problem:?}");
    }
}

#[test]
fn only_markdown_directly_in_the_agents_folder_is_an_agent() {
    let project = tempfile::tempdir().unwrap();
    assert_eq!(list(project.path()).unwrap(), vec![]);
    let agents = project.path().join("agents");
    std::fs::create_dir_all(agents.join("deeper.md")).unwrap();
    for name in ["b.md", "a.md", ".hidden.md", "notes.txt", "deeper.md/c.md"] {
        std::fs::write(agents.join(name), RUNNABLE).unwrap();
    }
    let names: Vec<String> = list(project.path())
        .unwrap()
        .into_iter()
        .map(|agent| agent.name)
        .collect();
    assert_eq!(names, ["a", "b"]);
}

#[test]
fn the_model_and_the_task_go_where_the_line_names_them_else_after_it() {
    let agent = parse(
        "tidy",
        "---\nterminalAgent: claude\nmodel: opus\n---\n-x marks it",
    );
    let mut env = BTreeMap::new();
    assert_eq!(
        command_for("claude", &agent, &Cause::default(), &mut env),
        r#"claude --model "$BROOD_MODEL" -- "$BROOD_TASK"; exit"#
    );
    assert_eq!(env["BROOD_MODEL"], "opus");
    assert_eq!(env["BROOD_TASK"], "-x marks it");
    let own = r#"mine "$BROOD_TASK" "$BROOD_MODEL""#;
    assert_eq!(
        command_for(own, &agent, &Cause::default(), &mut env),
        format!("{own}; exit")
    );

    env.insert("BROOD_BRIEF_MUSE".into(), "the brief".into());
    assert_eq!(
        command_for(
            r#"muse "$BROOD_BRIEF_MUSE""#,
            &agent,
            &Cause::default(),
            &mut env
        ),
        r#"muse "$BROOD_BRIEF_MUSE" --model "$BROOD_MODEL"; exit"#
    );
    assert_eq!(
        env["BROOD_BRIEF_MUSE"],
        "the brief\n\n## Your task\n\n-x marks it"
    );
}

#[test]
fn a_file_names_the_repos_in_which_something_new_starts_its_agent() {
    let text = |repo: &str| format!("---\nterminalAgent: claude\nonIssue: {repo}\n---\nTidy.");
    let both = "---\nterminalAgent: claude\nonPullRequest: o/r\nonIssue: \"a-b/c.d_e\"\n---\nTidy.";
    let agent = parse("tidy", both);
    assert_eq!(agent.problem, None);
    assert_eq!(agent.on_pull_request.as_deref(), Some("o/r"));
    assert_eq!(agent.on_issue.as_deref(), Some("a-b/c.d_e"));
    let empty = parse("tidy", &text(""));
    assert_eq!((empty.on_issue, empty.problem), (None, None));
    for repo in [
        "r", "/r", "o/", "o/r/x", "o/r?x=y", "o/..", "o/.", "ö/r", "o/a b",
    ] {
        let problem = parse("tidy", &text(repo)).problem.expect(repo);
        assert!(problem.contains("onIssue"), "{repo} says {problem}");
    }
}

#[test]
fn the_task_ends_with_what_started_the_run() {
    let agent = parse("tidy", RUNNABLE);
    let mut env = BTreeMap::from([("BROOD_BRIEF_MUSE".to_owned(), "the brief".to_owned())]);
    let cause = Cause {
        started_by: Some("o/r#1".into()),
        ..Cause::default()
    };
    let task = "Tidy the notes.\n\n## What started this run\n\no/r#1";
    command_for("claude", &agent, &cause, &mut env);
    assert_eq!(env["BROOD_TASK"], task);
    command_for("muse $BROOD_BRIEF_MUSE", &agent, &cause, &mut env);
    assert_eq!(
        env["BROOD_BRIEF_MUSE"],
        format!("the brief\n\n## Your task\n\n{task}")
    );
}

#[test]
fn the_task_has_what_each_step_before_it_handed_off() {
    let handoff = |step: &str, note: &str| Handoff {
        step: step.into(),
        note: note.into(),
    };
    let cause = Cause {
        started_by: Some("PR Review, step fix, after review, lint".into()),
        handoffs: vec![handoff("review", "Two bugs."), handoff("lint", "Clean.")],
    };
    let mut env = BTreeMap::new();
    command_for("claude", &parse("tidy", RUNNABLE), &cause, &mut env);
    assert_eq!(
        env["BROOD_TASK"],
        "Tidy the notes.\n\n## What started this run\n\nPR Review, step fix, after review, lint\n\n### What review handed off\n\nTwo bugs.\n\n### What lint handed off\n\nClean."
    );
}

#[test]
fn a_run_logged_before_github_could_start_one_still_reads() {
    let setup = Setup::new(no_limits());
    let log = setup.dir.path().join(".brood/agents/run-log.json");
    std::fs::create_dir_all(log.parent().unwrap()).unwrap();
    let run = r#"[{"agent":"tidy","session":"s","terminalAgent":"claude","model":null,"startedAt":1,"endedAt":2,"outcome":"ended","error":null,"note":null}]"#;
    std::fs::write(log, run).unwrap();
    assert_eq!(setup.logged().started_by, None);
}

#[tokio::test]
async fn a_run_is_logged_as_it_starts_and_as_its_agent_exits() {
    let setup = Setup::new(no_limits());
    setup.run("sleep 0.5").unwrap();
    assert_eq!(setup.logged().outcome, Outcome::Running);
    assert_eq!(setup.logged().ended_at, None);
    let run = setup.ended().await;
    assert_eq!(
        (run.outcome, run.error, run.agent.as_str()),
        (Outcome::Ended, None, "tidy")
    );
    assert!(run.ended_at.unwrap() >= run.started_at);
}

#[tokio::test]
async fn an_agent_that_exits_with_an_error_fails_its_run() {
    let setup = Setup::new(no_limits());
    setup.run("(exit 3)").unwrap();
    let run = setup.ended().await;
    assert_eq!(run.outcome, Outcome::Failed);
    assert_eq!(
        run.error.as_deref(),
        Some("The agent exited with status 3.")
    );
}

#[tokio::test]
async fn an_agent_runs_once_at_a_time() {
    let setup = Setup::new(no_limits());
    setup.run("sleep 30").unwrap();
    assert!(matches!(setup.run("true"), Err(Error::Taken(_))));
    assert_eq!(setup.runner.runs(setup.project()).unwrap().len(), 1);
}

#[tokio::test]
async fn an_agent_that_cannot_run_is_refused_and_not_logged() {
    let setup = Setup::new(no_limits());
    std::fs::write(setup.dir.path().join("agents/tidy.md"), "Tidy.").unwrap();
    assert!(matches!(setup.run("true"), Err(Error::Invalid(_))));
    assert_eq!(setup.runner.runs(setup.project()).unwrap(), vec![]);
}

#[tokio::test]
async fn an_agent_not_written_yet_has_no_problem_but_is_not_run() {
    let setup = Setup::new(no_limits());
    let unwritten = "---\nterminalAgent: claude\n---\n";
    assert_eq!(parse("tidy", unwritten).problem, None);
    std::fs::write(setup.dir.path().join("agents/tidy.md"), unwritten).unwrap();
    let refused = setup.run("true").unwrap_err();
    assert_eq!(refused.to_string(), "tidy has no instructions.");
}

#[tokio::test]
async fn a_run_whose_shell_cannot_start_is_refused_and_logged_and_can_be_tried_again() {
    let setup = Setup::new(no_limits());
    let refused = setup
        .runner
        .run(setup.project(), "tidy", None, |_, _| {
            Err(Error::NotFound("nowhere to run".into()))
        })
        .unwrap_err();
    assert_eq!(refused.to_string(), "nowhere to run");
    let run = setup.logged();
    assert_eq!(run.outcome, Outcome::Failed);
    assert_eq!(run.error.as_deref(), Some("nowhere to run"));
    setup.run("true").unwrap();
}

#[tokio::test]
async fn handing_off_ends_the_run_with_its_note() {
    let setup = Setup::new(no_limits());
    let run = setup.run("sleep 30").unwrap();
    for refused in [" ", &"x".repeat(NOTE_BYTES + 1)] {
        assert!(setup
            .runner
            .hand_off(&run.session, said(refused, false))
            .is_err());
    }
    setup
        .runner
        .hand_off(&run.session, said(" tidied ", false))
        .unwrap();
    assert!(matches!(
        setup.runner.hand_off(&run.session, said("again", false)),
        Err(Error::Taken(_))
    ));
    let run = setup.ended().await;
    assert_eq!(
        (run.outcome, run.note.as_deref()),
        (Outcome::Ended, Some("tidied"))
    );
    assert!(!setup.shells.holds(&run.session));
    assert!(matches!(
        setup.runner.hand_off("somebody", said("done", false)),
        Err(Error::NotFound(_))
    ));
}

#[tokio::test]
async fn an_agent_that_says_it_failed_fails_its_run_and_keeps_its_note() {
    let setup = Setup::new(no_limits());
    let run = setup.run("sleep 30").unwrap();
    setup
        .runner
        .hand_off(&run.session, said("no access", true))
        .unwrap();
    let run = setup.ended().await;
    assert_eq!(
        (run.outcome, run.note.as_deref()),
        (Outcome::Failed, Some("no access"))
    );
}

#[tokio::test]
async fn a_run_past_its_time_limit_is_ended() {
    let setup = Setup::new(Limits {
        time: Duration::from_millis(500),
        ..no_limits()
    });
    setup.run("sleep 30").unwrap();
    assert_eq!(setup.ended().await.outcome, Outcome::TimedOut);
}

#[tokio::test]
async fn a_run_ends_once_its_agent_has_worked_and_then_sat_idle() {
    let setup = Setup::new(Limits {
        idle: Duration::from_millis(300),
        ..no_limits()
    });
    setup.run(&format!("{WORKS}; sleep 30")).unwrap();
    assert_eq!(setup.ended().await.outcome, Outcome::Ended);
}

#[tokio::test]
async fn a_run_waiting_on_the_persons_answer_is_neither_idle_nor_out_of_time() {
    let setup = Setup::new(Limits {
        time: Duration::from_secs(1),
        idle: Duration::from_millis(300),
        ..no_limits()
    });
    let run = setup.run("sleep 30").unwrap();
    setup
        .inbox
        .ask(&run.session, "claude#1", "Drop it?")
        .unwrap();
    sleep(Duration::from_secs(2)).await;
    assert_eq!(setup.logged().outcome, Outcome::Running);
    assert!(setup.runner.stuck(setup.project()).is_empty());
    let question = setup.inbox.open().remove(0);
    setup.inbox.settle(&question.id, |_| Ok(())).unwrap();
    assert_eq!(setup.ended().await.outcome, Outcome::TimedOut);
}

#[tokio::test]
async fn a_run_that_does_not_start_working_or_rings_for_the_person_is_stuck() {
    let setup = Setup::new(Limits {
        start: Duration::from_millis(300),
        ..no_limits()
    });
    let run = setup.run("sleep 30").unwrap();
    setup
        .until("the silent run was never stuck", || {
            !setup.runner.stuck(setup.project()).is_empty()
        })
        .await;
    assert_eq!(setup.runner.stuck(setup.project())[0].session, run.session);
    assert!(setup.runner.stuck("another").is_empty());

    let setup = Setup::new(no_limits());
    setup.run(r"sleep 0.6; printf '\a'; sleep 30").unwrap();
    setup
        .until("the run that rang was never stuck", || {
            !setup.runner.stuck(setup.project()).is_empty()
        })
        .await;
}

#[tokio::test]
async fn a_run_left_by_a_daemon_that_stopped_is_interrupted() {
    let setup = Setup::new(no_limits());
    setup.run("sleep 30").unwrap();
    let events = Arc::new(Events::new());
    let next = Runner::new(
        setup.shells.clone(),
        setup.inbox.clone(),
        events,
        no_limits(),
    );
    assert_eq!(
        next.runs(setup.project()).unwrap()[0].outcome,
        Outcome::Interrupted
    );
    setup.shells.close();
    assert_eq!(setup.ended().await.outcome, Outcome::Interrupted);
}

#[tokio::test]
async fn a_runs_shell_is_kept_when_whoever_watched_it_leaves() {
    let setup = Setup::new(no_limits());
    let run = setup.run("sleep 30").unwrap();
    let watching = setup
        .shells
        .attach(&run.session, Default::default(), None)
        .unwrap();
    setup.shells.detach(&run.session, watching.watcher);
    setup.shells.reap(Duration::ZERO);
    assert!(setup.shells.holds(&run.session));
}

#[tokio::test]
async fn a_run_is_logged_where_its_project_went_and_not_at_all_once_that_is_deleted() {
    let setup = Setup::new(no_limits());
    let moved = tempfile::tempdir().unwrap();
    let to = moved.path().to_str().unwrap();
    let run = setup.run("sleep 30").unwrap();
    setup.runner.project_moved(setup.project(), to);
    setup.shells.finish(&run.session);
    setup
        .until("the run was never logged in its new folder", || {
            !setup.runner.runs(to).unwrap().is_empty()
        })
        .await;

    std::fs::remove_dir_all(setup.dir.path().join(".brood")).unwrap();
    let run = setup.run("sleep 30").unwrap();
    setup.runner.forget_project(setup.project());
    std::fs::remove_dir_all(setup.dir.path().join(".brood")).unwrap();
    setup.shells.finish(&run.session);
    sleep(Duration::from_millis(500)).await;
    assert!(!Path::new(setup.project()).join(".brood").exists());
}
