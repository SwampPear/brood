mod common;

use brood_daemon::agent::{self, Agent, Cause, HandOff, Handoff, Limits, Outcome};
use brood_daemon::automation::{
    list, parse, settle, Automation, Chosen, Firing, Kind, Node, Run, Runner, StartAgent,
    StepOutcome, StepRun, Trigger,
};
use brood_daemon::events::Events;
use brood_daemon::github::Opened;
use brood_daemon::inbox::Inbox;
use brood_daemon::models::Models;
use brood_daemon::terminal::{Opening, Shells};
use brood_daemon::utils::error::{Error, Result};
use common::{decision_host, Route};
use std::collections::BTreeMap;
use std::path::Path;
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};
use tokio::time::sleep;
use StepOutcome::{NotChosen, Pending, Ran, Skipped};

const PATIENCE: Duration = Duration::from_secs(10);

const PR_REVIEW: &str = r#"---
active: true
nodes:
  review: {after: [trigger], agent: PR Review}
  fix: {after: [review], agent: PR Fix}
  recheck: {after: [fix], agent: PR Recheck}
  trigger: {trigger: {github: {"on": pull_request, repo: swamppear/brood}}}
---
"#;
const REFACTOR: &str = "---\nactive: true\nnodes:\n  trigger: {trigger: manual}\n  agent: {after: [trigger], agent: Refactor Suggestion}\n---\n";
const SUGGESTIONS: &str = "---
active: true
nodes:
  trigger: {trigger: manual}
  agent: {after: [trigger], agent: Suggestion Triage}
  agent 2: {after: [agent], agent: Suggestion Routing}
  agent 3: {after: [agent 2], agent: Suggestion Planning}
  agent 4: {after: [agent 2], agent: Suggestion Quick Request}
  agent 5: {after: [agent 3], agent: Suggestion Build}
---
";

fn agents(names: &[&str]) -> Vec<Agent> {
    names
        .iter()
        .map(|name| agent::parse(name, "---\nterminalAgent: claude\n---\nDo it."))
        .collect()
}

fn node(name: &str, after: &[&str], kind: Kind) -> Node {
    Node {
        name: name.into(),
        after: after.iter().map(|one| one.to_string()).collect(),
        kind,
    }
}

fn step(name: &str, after: &[&str]) -> Node {
    node(name, after, Kind::Agent(name.into()))
}

fn problem(text: &str) -> String {
    let parsed = parse("p", text, &agents(&["x"]));
    parsed.problem.unwrap_or_else(|| panic!("{text} can run"))
}

#[test]
fn a_file_reads_as_its_graph_in_its_order() {
    let known = agents(&["PR Review", "PR Fix", "PR Recheck"]);
    let on_pull_request = Trigger::GitHub {
        repo: "swamppear/brood".into(),
        on: Opened::PullRequest,
    };
    let runs = |name: &str| Kind::Agent(name.into());
    assert_eq!(
        parse("PR Review", PR_REVIEW, &known),
        Automation {
            name: "PR Review".into(),
            active: true,
            nodes: vec![
                node("review", &["trigger"], runs("PR Review")),
                node("fix", &["review"], runs("PR Fix")),
                node("recheck", &["fix"], runs("PR Recheck")),
                node("trigger", &[], Kind::Trigger(on_pull_request)),
            ],
            problem: None,
            runs_as_step: false,
        }
    );
    let refactor = parse("Refactor", REFACTOR, &agents(&["Refactor Suggestion"]));
    assert_eq!((refactor.problem, refactor.nodes.len()), (None, 2));
}

#[test]
fn where_the_page_puts_nodes_is_no_part_of_the_graph() {
    let known = agents(&["Refactor Suggestion"]);
    let moved = REFACTOR.replace("\n---\n", "\nlayout:\n  agent: [320, -16]\n---\n");
    assert_ne!(moved, REFACTOR);
    assert_eq!(
        parse("Refactor", &moved, &known),
        parse("Refactor", REFACTOR, &known)
    );
}

#[test]
fn only_a_decision_is_followed_by_two() {
    let mut known = agents(&[
        "Suggestion Triage",
        "Suggestion Routing",
        "Suggestion Planning",
        "Suggestion Quick Request",
        "Suggestion Build",
    ]);
    let suggestions = parse("Suggestions", SUGGESTIONS, &known);
    assert_eq!(suggestions.nodes.len(), 6);
    let problem = suggestions.problem.unwrap();
    assert!(
        problem.contains(r#""agent 2" is followed by "agent 3" and "agent 4""#),
        "{problem}"
    );
    known[1] = agent::parse("Suggestion Routing", "---\ntype: decision\n---\nRoute it.");
    assert_eq!(parse("Suggestions", SUGGESTIONS, &known).problem, None);
}

#[test]
fn a_schedule_is_written_as_a_duration() {
    for (written, seconds) in [("1m", 60), ("1h30m", 5400), ("1.5h", 5400), ("24h", 86400)] {
        let text = format!("---\nnodes:\n  a: {{trigger: {{every: {written}}}}}\n---\n");
        let every = Duration::from_secs(seconds);
        assert_eq!(
            parse("p", &text, &[]).nodes,
            [node("a", &[], Kind::Trigger(Trigger::Every(every)))],
            "{written}"
        );
    }
}

#[test]
fn a_file_with_no_nodes_yet_has_no_problem_and_is_not_active() {
    for text in ["---\n---\n", "---\nnodes:\n---\n", "---\nnodes: {}\n---\n"] {
        let read = parse("p", text, &[]);
        assert_eq!((read.problem, read.active), (None, false), "{text}");
    }
}

#[test]
fn a_file_that_cannot_run_says_why() {
    let nodes = |written: &str| format!("---\nnodes:\n  {written}\n---\n");
    for (written, why) in [
        (
            "a: {after: [ghost], agent: x}",
            "\"ghost\", which is no node",
        ),
        ("a: {after: [a], agent: x}", "a → a"),
        (
            "a: {after: [c], agent: x}\n  b: {after: [a], agent: x}\n  c: {after: [b], agent: x}",
            "a → c → b → a",
        ),
        ("a: {trigger: manual, agent: x}", "not one thing"),
        ("a: {after: []}", "not one thing"),
        ("a:", "not one thing"),
        (
            "a: {trigger: manual}\n  b: {after: [a], trigger: {every: 1h}}",
            "comes after none",
        ),
        ("a: {trigger: {every: 10s}}", "a minute or more"),
        ("a: {trigger: {every: soon}}", "a minute or more"),
        ("a: {trigger: {every: 5é}}", "a minute or more"),
        ("a: {trigger: {hourly: true}}", "hourly"),
        (
            "a: {trigger: {github: {on: issue, repo: o/r/x}}}",
            "owner/name",
        ),
        ("a: {trigger: {github: {on: push, repo: o/r}}}", "push"),
        ("a: {agnet: x}", "agnet"),
        ("a: {trigger: manual}\n  a: {agent: x}", "Two nodes"),
        ("a,b: {agent: x}", "a comma"),
        ("a: {agent: nobody}", "no agent of that name"),
    ] {
        let problem = problem(&nodes(written));
        assert!(problem.contains(why), "{written:?} says {problem:?}");
    }
    assert!(problem("just words").contains("no frontmatter"));
    let not_a_map = problem("---\nactive: true\nnodes: [a]\n---\n");
    assert!(not_a_map.contains("line 3"), "{not_a_map}");
}

#[test]
fn a_step_whose_agent_cannot_run_is_a_problem_with_the_automation() {
    let text = "---\nnodes:\n  a: {agent: x}\n---\n";
    for (file, why) in [
        ("---\nterminalAgent: vim\n---\nDo it.", "\"vim\""),
        ("---\nterminalAgent: claude\n---\n", "no instructions"),
    ] {
        let problem = parse("p", text, &[agent::parse("x", file)]).problem;
        assert!(
            problem.as_ref().is_some_and(|one| one.contains(why)),
            "{problem:?}"
        );
    }
}

fn steps(outcomes: &[(&str, StepOutcome)]) -> Vec<StepRun> {
    outcomes
        .iter()
        .map(|(name, outcome)| StepRun::new(name, *outcome))
        .collect()
}

fn outcomes_of(steps: &[StepRun]) -> Vec<StepOutcome> {
    steps.iter().map(|step| step.outcome).collect()
}

#[test]
fn a_step_after_two_waits_for_both_and_is_told_what_each_handed_off() {
    let nodes = [
        step("left", &[]),
        step("right", &[]),
        step("join", &["left", "right"]),
    ];
    let ended = Ran(Outcome::Ended);
    let mut run = steps(&[("left", Pending), ("right", Pending), ("join", Pending)]);
    let ready = settle("p", &nodes, &mut run);
    let names: Vec<&str> = ready.iter().map(|one| one.step.as_str()).collect();
    assert_eq!(names, ["left", "right"]);
    run[0].outcome = ended;
    run[0].note = Some("from left".into());
    assert!(settle("p", &nodes, &mut run).is_empty());
    assert_eq!(run[2].outcome, Pending);
    run[1].outcome = ended;
    let join = settle("p", &nodes, &mut run).remove(0);
    let started_by = join.cause.started_by.as_deref();
    assert_eq!(started_by, Some("p, step join, after left, right"));
    assert_eq!(join.cause.handoffs.len(), 1);
    assert_eq!(join.cause.handoffs[0].note, "from left");
}

#[test]
fn a_failed_step_skips_what_follows_it_and_not_a_branch_apart() {
    let nodes = [
        step("broken", &[]),
        step("next", &["broken"]),
        step("further", &["next"]),
        step("apart", &[]),
        step("after apart", &["apart"]),
    ];
    let mut run = steps(&[
        ("broken", Ran(Outcome::TimedOut)),
        ("next", Pending),
        ("further", Pending),
        ("apart", Ran(Outcome::Running)),
        ("after apart", Pending),
    ]);
    assert!(settle("p", &nodes, &mut run).is_empty());
    assert_eq!(outcomes_of(&run)[1..3], [Skipped, Skipped]);
    run[3].outcome = Ran(Outcome::Ended);
    assert_eq!(settle("p", &nodes, &mut run)[0].step, "after apart");
}

#[test]
fn a_decision_goes_on_only_to_what_it_chose_and_hands_that_its_share() {
    let nodes = [
        step("triage", &[]),
        step("route", &["triage"]),
        step("quick", &["route"]),
        step("plan", &["route"]),
        step("build", &["plan"]),
        step("report", &["quick", "build", "triage"]),
    ];
    let ended = Ran(Outcome::Ended);
    let mut run = steps(&[
        ("triage", ended),
        ("route", ended),
        ("quick", Pending),
        ("plan", Pending),
        ("build", Pending),
        ("report", Pending),
    ]);
    run[0].note = Some("all of it".into());
    let share = Handoff {
        step: "triage".into(),
        note: "a typo".into(),
    };
    run[1].chose = Some(vec![Chosen {
        step: "quick".into(),
        handed: vec![share.clone()],
    }]);
    let ready = settle("p", &nodes, &mut run);
    assert_eq!(ready.len(), 1);
    assert_eq!(ready[0].cause.handoffs, [share]);
    assert_eq!(
        outcomes_of(&run)[2..],
        [Ran(Outcome::Running), NotChosen, NotChosen, Pending]
    );
    run[2].outcome = ended;
    let report = settle("p", &nodes, &mut run).remove(0);
    let started_by = report.cause.started_by.as_deref();
    assert_eq!(started_by, Some("p, step report, after quick, triage"));
    assert_eq!(report.cause.handoffs[0].note, "all of it");
}

/// What each agent was run with, and the shell line it is to run as.
#[derive(Default)]
struct Scripts {
    lines: BTreeMap<String, String>,
    told: Vec<(String, Cause)>,
}

struct Setup {
    events: Arc<Events>,
    shells: Arc<Shells>,
    agents: Arc<agent::Runner>,
    runner: Arc<Runner>,
    scripts: Arc<Mutex<Scripts>>,
    models: Arc<Models>,
    dir: tempfile::TempDir,
}

impl Setup {
    fn new(nodes: &str) -> Setup {
        let events = Arc::new(Events::new());
        let shells = Shells::new(events.clone());
        let inbox = Arc::new(Inbox::new(shells.clone(), events.clone()));
        let dir = tempfile::tempdir().unwrap();
        std::fs::create_dir(dir.path().join("agents")).unwrap();
        std::fs::create_dir(dir.path().join("automations")).unwrap();
        for name in ["one", "two", "three"] {
            let file = dir.path().join(format!("agents/{name}.md"));
            std::fs::write(file, "---\nterminalAgent: claude\n---\nDo it.").unwrap();
        }
        let file = format!("---\nnodes:\n{nodes}---\n");
        std::fs::write(dir.path().join("automations/p.md"), file).unwrap();
        let agents = agent::Runner::new(shells.clone(), inbox, events.clone(), Limits::default());
        let router = "---\ntype: decision\n---\nRoute it.";
        std::fs::write(dir.path().join("agents/router.md"), router).unwrap();
        let models = Arc::new(Models::new(dir.path()));
        Setup {
            runner: Runner::new(
                agents.clone(),
                shells.clone(),
                models.clone(),
                events.clone(),
            ),
            models,
            agents,
            events,
            scripts: Arc::default(),
            shells,
            dir,
        }
    }

    fn project(&self) -> &str {
        self.dir.path().to_str().unwrap()
    }

    fn script(&self, agent: &str, line: &str) {
        let mut scripts = self.scripts.lock().unwrap();
        scripts.lines.insert(agent.into(), line.into());
    }

    fn start_agent(&self) -> StartAgent {
        let (agents, scripts) = (self.agents.clone(), self.scripts.clone());
        Arc::new(move |project, name, cause| {
            let line = {
                let mut scripts = scripts.lock().unwrap();
                scripts.told.push((name.into(), cause.clone()));
                scripts.lines.get(name).cloned()
            };
            let line = line.ok_or_else(|| Error::NotFound("nowhere to run".into()))?;
            agents.run(project, name, cause.started_by.clone(), |_, _| {
                Ok(Opening {
                    project: project.into(),
                    dir: project.into(),
                    command: Some(format!("{line}; exit")),
                    env: [
                        ("SHELL".into(), "/bin/sh".into()),
                        ("HOME".into(), project.into()),
                    ]
                    .into(),
                    ..Opening::default()
                })
            })
        })
    }

    fn run(&self, fired: Option<Firing>) -> Result<Run> {
        self.runner
            .run(self.project(), "p", fired, self.start_agent())
    }

    fn logged(&self) -> Run {
        self.runner.runs(self.project()).unwrap().remove(0)
    }

    fn told(&self) -> Vec<(String, Cause)> {
        self.scripts.lock().unwrap().told.clone()
    }

    async fn until(&self, otherwise: &str, done: impl Fn() -> bool) {
        let started = Instant::now();
        while !done() {
            assert!(
                started.elapsed() < PATIENCE,
                "{otherwise}: {:?}",
                self.logged()
            );
            sleep(Duration::from_millis(20)).await;
        }
    }

    async fn ended(&self) -> Run {
        self.until("the run never ended", || {
            self.logged().outcome != Outcome::Running
        })
        .await;
        self.logged()
    }

    /// The session of a step's agent, once it has one.
    async fn session_of(&self, index: usize) -> String {
        self.until("the step never started", || {
            self.logged().steps[index].session.is_some()
        })
        .await;
        self.logged().steps[index].session.clone().unwrap()
    }
}

const CHAIN: &str = "  go: {trigger: manual}
  first: {after: [go], agent: one}
  second: {after: [first], agent: two}
";

#[tokio::test]
async fn steps_run_one_after_another_each_told_what_the_one_before_handed_off() {
    let setup = Setup::new(CHAIN);
    setup.script("one", "sleep 30");
    setup.script("two", "true");
    let run = setup.run(None).unwrap();
    assert_eq!(run.outcome, Outcome::Running);
    assert!(matches!(setup.run(None), Err(Error::Taken(_))));
    let note = HandOff {
        note: "two bugs".into(),
        failed: false,
    };
    let session = setup.session_of(1).await;
    setup.agents.hand_off(&session, note).unwrap();
    let run = setup.ended().await;
    assert_eq!(run.outcome, Outcome::Ended);
    assert!(run.ended_at.is_some());
    assert_eq!(outcomes_of(&run.steps), [Ran(Outcome::Ended); 3]);
    let told = setup.told();
    assert_eq!(
        told[0].1.started_by.as_deref(),
        Some("p, step first, after go")
    );
    assert!(told[0].1.handoffs.is_empty());
    assert_eq!(told[1].1.handoffs[0].step, "first");
    assert_eq!(told[1].1.handoffs[0].note, "two bugs");
    assert_eq!(setup.runner.runs(setup.project()).unwrap().len(), 1);
    setup.run(None).unwrap();
}

#[tokio::test]
async fn a_step_that_fails_or_cannot_start_skips_those_after_it() {
    for line in [Some("(exit 3)"), None] {
        let setup = Setup::new(CHAIN);
        if let Some(line) = line {
            setup.script("one", line);
        }
        setup.run(None).unwrap();
        let run = setup.ended().await;
        assert_eq!(run.outcome, Outcome::Failed);
        assert_eq!(
            outcomes_of(&run.steps)[1..],
            [Ran(Outcome::Failed), Skipped]
        );
        let error = run.steps[1].error.clone().unwrap();
        let why = line.map_or("nowhere to run", |_| "status 3");
        assert!(error.contains(why), "{error}");
        assert_eq!(setup.told().len(), 1);
    }
}

#[tokio::test]
async fn two_steps_that_run_one_agent_at_once_clash() {
    let setup = Setup::new("  a: {agent: one}\n  b: {agent: one}\n");
    setup.script("one", "sleep 0.5");
    setup.run(None).unwrap();
    let run = setup.ended().await;
    assert_eq!(
        outcomes_of(&run.steps),
        [Ran(Outcome::Ended), Ran(Outcome::Failed)]
    );
    assert_eq!(
        run.steps[1].error.as_deref(),
        Some("one is already running.")
    );
}

#[tokio::test]
async fn only_the_branch_of_the_trigger_that_fired_runs_and_its_first_step_is_told_what_was_opened()
{
    let setup = Setup::new(
        "  issues: {trigger: {github: {on: issue, repo: o/r}}}
  daily: {trigger: {every: 24h}}
  first: {after: [issues], agent: one}
  other: {after: [daily], agent: two}
",
    );
    setup.script("one", "true");
    setup.script("two", "true");
    let fired = Firing {
        trigger: "issues".into(),
        subject: Some("o/r#7".into()),
        started_by: Some("o/r#7".into()),
    };
    setup.run(Some(fired)).unwrap();
    let run = setup.ended().await;
    assert_eq!(run.started_by.as_deref(), Some("o/r#7"));
    let ended = Ran(Outcome::Ended);
    assert_eq!(outcomes_of(&run.steps), [ended, Skipped, ended, Skipped]);
    assert_eq!(setup.told()[0].1.handoffs[0].note, "o/r#7");
}

#[tokio::test]
async fn stopping_a_run_ends_the_shell_of_the_step_going_and_skips_the_rest() {
    let setup = Setup::new(CHAIN);
    setup.script("one", "sleep 30");
    setup.script("two", "true");
    setup.run(None).unwrap();
    let session = setup.session_of(1).await;
    setup.runner.stop(setup.project(), "p").unwrap();
    let run = setup.ended().await;
    assert_eq!(run.steps[2].outcome, Skipped);
    assert!(!setup.shells.holds(&session));
    assert_eq!(setup.told().len(), 1);
    let refused = setup.runner.stop(setup.project(), "p");
    assert!(matches!(refused, Err(Error::NotFound(_))));
}

#[tokio::test]
async fn a_run_left_by_a_daemon_that_stopped_is_interrupted() {
    let setup = Setup::new(CHAIN);
    setup.script("one", "sleep 30");
    setup.run(None).unwrap();
    setup.session_of(1).await;
    let next = Runner::new(
        setup.agents.clone(),
        setup.shells.clone(),
        setup.models.clone(),
        Arc::new(Events::new()),
    );
    let left = next.runs(setup.project()).unwrap().remove(0);
    assert_eq!(left.outcome, Outcome::Interrupted);
    assert_eq!(
        outcomes_of(&left.steps)[1..],
        [Ran(Outcome::Interrupted), Skipped]
    );
    let last_known = left.steps[1].started_at;
    assert!(last_known.is_some());
    assert_eq!(left.ended_at, last_known);
    assert_eq!(left.steps[1].ended_at, last_known);
    setup.shells.close();
    assert_eq!(
        setup.ended().await,
        Run {
            ended_at: setup.logged().ended_at,
            steps: setup.logged().steps,
            ..left
        }
    );
}

#[tokio::test]
async fn an_automation_that_cannot_run_is_refused_and_not_logged() {
    let setup = Setup::new("  a: {agent: nobody}\n");
    assert!(matches!(setup.run(None), Err(Error::Invalid(_))));
    assert_eq!(setup.runner.runs(setup.project()).unwrap(), vec![]);
    let nobody = setup
        .runner
        .run(setup.project(), "missing", None, setup.start_agent());
    assert!(matches!(nobody, Err(Error::NotFound(_))));
    assert_eq!(list(setup.dir.path()).unwrap()[0].name, "p");
}

#[tokio::test]
async fn the_last_fifty_runs_of_each_automation_are_kept() {
    let setup = Setup::new("  go: {trigger: manual}\n");
    let automations = setup.dir.path().join("automations");
    std::fs::copy(automations.join("p.md"), automations.join("other.md")).unwrap();
    let other = setup
        .runner
        .run(setup.project(), "other", None, setup.start_agent());
    other.unwrap();
    for _ in 0..52 {
        setup.run(None).unwrap();
        setup.ended().await;
    }
    let runs = setup.runner.runs(setup.project()).unwrap();
    let of = |name: &str| runs.iter().filter(|run| run.automation == name).count();
    assert_eq!((of("p"), of("other")), (50, 1));
}

#[tokio::test]
async fn a_run_is_logged_where_its_project_went_and_not_at_all_once_that_is_deleted() {
    let setup = Setup::new(CHAIN);
    setup.script("one", "sleep 30");
    setup.run(None).unwrap();
    let session = setup.session_of(1).await;
    let moved = tempfile::tempdir().unwrap();
    let to = moved.path().to_str().unwrap();
    setup.agents.project_moved(setup.project(), to);
    setup.runner.project_moved(setup.project(), to);
    setup.shells.finish(&session);
    let is_logged = || !setup.runner.runs(to).unwrap().is_empty();
    setup.until("it was never logged there", is_logged).await;
    sleep(Duration::from_millis(500)).await;

    std::fs::remove_dir_all(setup.dir.path().join(".brood")).unwrap();
    setup.run(None).unwrap();
    let session = setup.session_of(1).await;
    setup.runner.forget_project(setup.project());
    setup.agents.forget_project(setup.project());
    std::fs::remove_dir_all(setup.dir.path().join(".brood")).unwrap();
    setup.shells.finish(&session);
    sleep(Duration::from_millis(500)).await;
    assert!(!Path::new(setup.project()).join(".brood").exists());
}

#[tokio::test]
async fn what_was_opened_waits_for_the_agent_of_its_first_step_and_a_run_by_hand_does_not() {
    let setup = Setup::new(CHAIN);
    setup.script("one", "sleep 30");
    let by_hand = (setup.start_agent())(setup.project(), "one", &Cause::default());
    by_hand.unwrap();
    let fired = |subject: Option<&str>| {
        Some(Firing {
            trigger: "go".into(),
            subject: subject.map(str::to_owned),
            started_by: subject.map(str::to_owned),
        })
    };
    let refused = setup.run(fired(Some("o/r#1"))).unwrap_err();
    assert!(matches!(refused, Error::Taken(_)), "{refused}");
    assert!(setup.runner.runs(setup.project()).unwrap().is_empty());
    setup.run(fired(None)).unwrap();
    assert_eq!(setup.ended().await.outcome, Outcome::Failed);
}

#[tokio::test]
async fn no_step_starts_once_the_daemon_is_stopping() {
    let setup = Setup::new(CHAIN);
    setup.script("one", "sleep 30");
    setup.script("two", "true");
    setup.run(None).unwrap();
    let session = setup.session_of(1).await;
    setup.events.close();
    let note = HandOff {
        note: "done".into(),
        failed: false,
    };
    setup.agents.hand_off(&session, note).unwrap();
    let is_gone = || !setup.shells.holds(&session);
    setup.until("the step never ended", is_gone).await;
    sleep(Duration::from_millis(300)).await;
    assert_eq!(setup.told().len(), 1);
}

const SPLIT: &str = "  triage: {agent: one}
  route: {after: [triage], agent: router}
  quick: {after: [route], agent: two}
  plan: {after: [route], agent: three}
";

impl Setup {
    /// Runs SPLIT as far as its decision, which is handed this note.
    async fn decide_on(&self, note: &str) {
        self.script("one", "sleep 30");
        self.script("two", "true");
        self.script("three", "true");
        self.run(None).unwrap();
        let session = self.session_of(0).await;
        let note = HandOff {
            note: note.into(),
            failed: false,
        };
        self.agents.hand_off(&session, note).unwrap();
    }
}

#[tokio::test]
async fn a_run_goes_on_to_the_step_its_decision_chose_and_logs_what_that_was_handed() {
    let setup = Setup::new(SPLIT);
    let heard = decision_host(&setup.models, &[("A typo.", Route::To("1. quick", 0.9))]).await;
    setup.decide_on("A typo.").await;
    let run = setup.ended().await;
    let ended = Ran(Outcome::Ended);
    assert_eq!(outcomes_of(&run.steps), [ended, ended, ended, NotChosen]);
    assert_eq!(run.outcome, Outcome::Ended);
    let chose = run.steps[1].chose.as_ref().unwrap();
    assert_eq!((chose.len(), chose[0].step.as_str()), (1, "quick"));
    assert_eq!(chose[0].handed[0].note, "A typo.");
    assert_eq!(setup.told().last().unwrap().1.handoffs[0].step, "triage");
    assert_eq!(heard.lock().unwrap().len(), 1);
}

#[tokio::test]
async fn a_decision_that_cannot_be_asked_fails_and_skips_those_after_it() {
    let setup = Setup::new(SPLIT);
    setup.decide_on("A typo.").await;
    let run = setup.ended().await;
    assert_eq!(
        outcomes_of(&run.steps)[1..],
        [Ran(Outcome::Failed), Skipped, Skipped]
    );
    let error = run.steps[1].error.as_ref().unwrap();
    assert!(error.contains("needs a key"), "{error}");
}

#[tokio::test]
async fn stopping_a_run_drops_the_decision_being_asked() {
    let setup = Setup::new(SPLIT);
    let heard = decision_host(&setup.models, &[("A typo.", Route::Never)]).await;
    setup.decide_on("A typo.").await;
    let is_asked = || !heard.lock().unwrap().is_empty();
    setup.until("the model was never asked", is_asked).await;
    setup.runner.stop(setup.project(), "p").unwrap();
    let run = setup.ended().await;
    assert_eq!(
        outcomes_of(&run.steps)[1..],
        [Ran(Outcome::Interrupted), Skipped, Skipped]
    );
}

#[tokio::test]
async fn a_decision_is_not_run_by_hand() {
    let setup = Setup::new(SPLIT);
    let refusal = setup
        .agents
        .run(setup.project(), "router", None, |_, _| unreachable!())
        .unwrap_err();
    assert!(refusal.to_string().contains("only as a step"), "{refusal}");
}

fn write_automation(setup: &Setup, name: &str, nodes: &str) {
    let file = setup.dir.path().join(format!("automations/{name}.md"));
    std::fs::create_dir_all(file.parent().unwrap()).unwrap();
    std::fs::write(file, format!("---\nnodes:\n{nodes}---\n")).unwrap();
}

fn problem_of(setup: &Setup, name: &str) -> Option<String> {
    let automations = list(setup.dir.path()).unwrap();
    let automation = automations.into_iter().find(|one| one.name == name);
    automation.unwrap().problem
}

fn logged_of(setup: &Setup, name: &str) -> Option<Run> {
    let runs = setup.runner.runs(setup.project()).unwrap();
    runs.into_iter().find(|run| run.automation == name)
}

async fn ended_of(setup: &Setup, name: &str) -> Run {
    let is_over = || logged_of(setup, name).is_some_and(|run| run.outcome != Outcome::Running);
    setup.until("the run never ended", is_over).await;
    logged_of(setup, name).unwrap()
}

const NESTING: &str = "  go: {trigger: manual}
  first: {after: [go], agent: one}
  nest: {after: [first], automation: ops/inner}
  last: {after: [nest], agent: three}
";

const INNER: &str = "  daily: {trigger: {every: 24h}}
  in: {trigger: input}
  work: {after: [in], agent: two}
  out: {after: [work], output: true}
";

#[tokio::test]
async fn an_automation_runs_as_a_step_only_through_one_input_and_one_output_and_never_itself() {
    let setup = Setup::new(NESTING);
    write_automation(&setup, "ops/inner", INNER);
    assert_eq!(problem_of(&setup, "p"), None);
    let listed = list(setup.dir.path()).unwrap();
    assert!(listed
        .iter()
        .any(|one| one.name == "ops/inner" && one.runs_as_step));
    assert!(listed
        .iter()
        .any(|one| one.name == "p" && !one.runs_as_step));

    let refused = [
        ("  in: {trigger: input}\n  work: {after: [in], agent: two}\n", "an input and no output"),
        ("  work: {agent: two}\n  out: {after: [work], output: true}\n", "an output and no input"),
        ("  in: {trigger: input}\n  in 2: {trigger: input}\n  out: {after: [in], output: true}\n", "more than one input"),
        ("  in: {trigger: input}\n  out: {after: [in], output: true}\n  out 2: {output: true}\n", "more than one output"),
        ("  in: {trigger: input}\n  go: {trigger: manual}\n  work: {after: [go], agent: two}\n  out: {after: [work], output: true}\n", "not reached from its input"),
        ("  in: {trigger: input}\n  out: {after: [in], output: true}\n  more: {after: [out], agent: two}\n", "comes after the output"),
    ];
    for (nodes, why) in refused {
        write_automation(&setup, "ops/inner", nodes);
        assert!(
            problem_of(&setup, "ops/inner").unwrap().contains(why),
            "{why}"
        );
        assert!(
            problem_of(&setup, "p")
                .unwrap()
                .contains("no input and output"),
            "{why}"
        );
    }

    std::fs::remove_file(setup.dir.path().join("automations/ops/inner.md")).unwrap();
    assert!(problem_of(&setup, "p")
        .unwrap()
        .contains("no automation of that name"));

    write_automation(&setup, "ops/inner", "  in: {trigger: input}\n  gone: {after: [in], automation: missing}\n  out: {after: [gone], output: true}\n");
    let listed = list(setup.dir.path()).unwrap();
    let inner = listed.iter().find(|one| one.name == "ops/inner").unwrap();
    assert!(inner
        .problem
        .as_ref()
        .unwrap()
        .contains("no automation of that name"));
    assert!(!inner.runs_as_step);
    assert!(problem_of(&setup, "p")
        .unwrap()
        .contains("no input and output"));

    write_automation(&setup, "ops/inner", "  in: {trigger: input}\n  back: {after: [in], automation: p}\n  out: {after: [back], output: true}\n");
    write_automation(&setup, "p", "  in: {trigger: input}\n  nest: {after: [in], automation: ops/inner}\n  out: {after: [nest], output: true}\n");
    assert_eq!(
        problem_of(&setup, "p").unwrap(),
        "It runs itself: p → ops/inner → p."
    );

    write_automation(&setup, "ops/inner", INNER);
    write_automation(&setup, "routed", "  go: {trigger: manual}\n  route: {after: [go], agent: router}\n  nest: {after: [route], automation: ops/inner}\n");
    assert!(problem_of(&setup, "routed")
        .unwrap()
        .contains("a decision goes on only to steps that run agents"));
    write_automation(&setup, "routed", "  in: {trigger: input}\n  route: {after: [in], agent: router}\n  out: {after: [route], output: true}\n");
    assert_eq!(problem_of(&setup, "routed"), None);
}

const ROUTED_INNER: &str = "  in: {trigger: input}
  route: {after: [in], agent: router}
  work: {after: [route], agent: two}
  out: {after: [route], output: true}
";

#[tokio::test]
async fn a_decision_that_goes_on_to_a_branch_that_never_reaches_the_output_fails_the_step_that_ran_it(
) {
    let setup = Setup::new(NESTING);
    write_automation(&setup, "ops/inner", ROUTED_INNER);
    decision_host(&setup.models, &[("two bugs", Route::To("1. work", 0.9))]).await;
    setup.script("one", "sleep 30");
    setup.script("two", "true");
    setup.run(None).unwrap();
    let first = setup.session_of(1).await;
    let handed = HandOff {
        note: "two bugs".into(),
        failed: false,
    };
    setup.agents.hand_off(&first, handed).unwrap();
    let inner = ended_of(&setup, "ops/inner").await;
    assert_eq!(outcomes_of(&inner.steps)[3], NotChosen);
    let run = ended_of(&setup, "p").await;
    assert_eq!(run.steps[2].outcome, Ran(Outcome::Failed));
    let error = run.steps[2].error.as_deref().unwrap();
    assert_eq!(error, "ops/inner ended without reaching its output.");
}

#[tokio::test]
async fn a_decision_can_go_on_to_the_output_and_hand_back_its_part() {
    let setup = Setup::new(NESTING);
    write_automation(&setup, "ops/inner", ROUTED_INNER);
    let heard = decision_host(&setup.models, &[("two bugs", Route::To("2. out", 0.9))]).await;
    setup.script("one", "sleep 30");
    setup.script("three", "true");
    setup.run(None).unwrap();
    let first = setup.session_of(1).await;
    let handed = HandOff {
        note: "two bugs".into(),
        failed: false,
    };
    setup.agents.hand_off(&first, handed).unwrap();
    let inner = ended_of(&setup, "ops/inner").await;
    let ended = Ran(Outcome::Ended);
    assert_eq!(outcomes_of(&inner.steps), [ended, ended, NotChosen, ended]);
    assert_eq!(inner.steps[3].note.as_deref(), Some("two bugs"));
    let run = ended_of(&setup, "p").await;
    assert_eq!(outcomes_of(&run.steps), [ended; 4]);
    let (last, cause) = setup.told().pop().unwrap();
    assert_eq!(
        (last.as_str(), cause.handoffs[0].note.as_str()),
        ("three", "two bugs")
    );
    let criteria = &heard.lock().unwrap()[0]["questions"]["for"]["criteria"];
    assert_eq!(
        criteria["2. out"],
        "The output \"out\", where the run ends and hands what it is given back to the automation that runs this one."
    );
}

#[tokio::test]
async fn a_step_that_runs_an_automation_going_straight_to_its_output_ends_as_it_did() {
    let setup = Setup::new(NESTING);
    write_automation(
        &setup,
        "ops/inner",
        "  in: {trigger: input}\n  out: {after: [in], output: true}\n",
    );
    for agent in ["one", "three"] {
        setup.script(agent, "true");
    }
    setup.run(None).unwrap();
    let run = ended_of(&setup, "p").await;
    assert_eq!(outcomes_of(&run.steps), [Ran(Outcome::Ended); 4]);
}

#[tokio::test]
async fn a_step_runs_an_automation_from_its_input_and_is_handed_back_what_reaches_its_output() {
    let setup = Setup::new(NESTING);
    write_automation(&setup, "ops/inner", INNER);
    for agent in ["one", "two"] {
        setup.script(agent, "sleep 30");
    }
    setup.script("three", "true");
    setup.run(None).unwrap();
    let first = setup.session_of(1).await;
    let handed = |note: &str| HandOff {
        note: note.into(),
        failed: false,
    };
    setup.agents.hand_off(&first, handed("two bugs")).unwrap();
    let is_working =
        || logged_of(&setup, "ops/inner").is_some_and(|run| run.steps[2].session.is_some());
    setup
        .until("the inner automation never started its step", is_working)
        .await;
    let inner = logged_of(&setup, "ops/inner").unwrap();
    assert_eq!(
        inner.started_by.as_deref(),
        Some("p, step nest, after first")
    );
    assert_eq!(
        outcomes_of(&inner.steps)[..2],
        [Skipped, Ran(Outcome::Ended)]
    );
    setup
        .agents
        .hand_off(inner.steps[2].session.as_ref().unwrap(), handed("fixed"))
        .unwrap();

    let run = ended_of(&setup, "p").await;
    assert_eq!(outcomes_of(&run.steps), [Ran(Outcome::Ended); 4]);
    assert_eq!(run.steps[2].note.as_deref(), Some("fixed"));
    let told = setup.told();
    let told_to = |agent: &str| told.iter().find(|one| one.0 == agent).unwrap().1.clone();
    assert_eq!(told_to("two").handoffs[0].note, "two bugs");
    assert_eq!(told_to("three").handoffs[0].step, "nest");
    assert_eq!(told_to("three").handoffs[0].note, "fixed");
}

#[tokio::test]
async fn stopping_a_run_stops_the_automation_its_step_runs() {
    let setup =
        Setup::new("  go: {trigger: manual}\n  nest: {after: [go], automation: ops/inner}\n");
    write_automation(&setup, "ops/inner", INNER);
    setup.script("two", "sleep 30");
    setup.run(None).unwrap();
    let is_working =
        || logged_of(&setup, "ops/inner").is_some_and(|run| run.steps[2].session.is_some());
    setup
        .until("the inner automation never started its step", is_working)
        .await;
    let session = logged_of(&setup, "ops/inner").unwrap().steps[2]
        .session
        .clone()
        .unwrap();
    setup.runner.stop(setup.project(), "p").unwrap();
    ended_of(&setup, "p").await;
    assert_ne!(
        logged_of(&setup, "ops/inner").unwrap().outcome,
        Outcome::Running
    );
    assert!(!setup.shells.holds(&session));
}
