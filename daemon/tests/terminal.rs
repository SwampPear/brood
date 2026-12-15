use brood_daemon::events::{Event, Events};
use brood_daemon::terminal::{
    is_terminal_report, Attached, Attention, Departure, Opening, Shells, Size, State,
};
use std::path::Path;
use std::sync::Arc;
use std::time::{Duration, Instant};
use tokio::time::{sleep, timeout};

const PATIENCE: Duration = Duration::from_secs(10);

struct Setup {
    shells: Arc<Shells>,
    events: Arc<Events>,
    dir: tempfile::TempDir,
}

impl Setup {
    fn new() -> Setup {
        let events = Arc::new(Events::new());
        Setup {
            shells: Shells::new(events.clone()),
            events,
            dir: tempfile::tempdir().unwrap(),
        }
    }

    /// A plain sh whose home is the test's own, so the person's startup files are not read.
    fn opening(&self) -> Opening {
        let dir = self.dir.path().to_path_buf();
        Opening {
            project: "p".into(),
            env: [
                ("SHELL".into(), "/bin/sh".into()),
                ("HOME".into(), dir.to_string_lossy().into_owned()),
                ("PS1".into(), "$ ".into()),
            ]
            .into(),
            dir,
            ..Opening::default()
        }
    }

    fn agent(&self, name: &str, command: &str) -> Opening {
        Opening {
            agent: Some(name.into()),
            command: Some(command.into()),
            ..self.opening()
        }
    }

    fn open(&self, session: &str, opening: Opening) -> Watching {
        Watching::new(
            self.shells
                .attach(session, Size::default(), Some(opening))
                .unwrap(),
        )
    }

    fn type_in(&self, session: &str, line: &str) {
        self.shells.write(session, &format!("{line}\n"));
    }

    fn state(&self, session: &str) -> Option<State> {
        self.shells
            .list()
            .into_iter()
            .find(|one| one.session == session)
            .map(|one| one.state)
    }

    async fn becomes(&self, session: &str, state: State) {
        let started = Instant::now();
        while self.state(session) != Some(state) {
            assert!(
                started.elapsed() < PATIENCE,
                "never {state:?}; it is {:?}",
                self.state(session)
            );
            sleep(Duration::from_millis(10)).await;
        }
    }

    /// A shell whose startup has printed and gone quiet, so what it writes next can count.
    async fn ready(&self, session: &str) -> Watching {
        let mut shell = self.open(session, self.opening());
        self.type_in(session, "echo ready-$((1+1))");
        shell.says("ready-2").await;
        sleep(Duration::from_millis(600)).await;
        shell
    }
}

impl Drop for Setup {
    fn drop(&mut self) {
        self.shells.close();
    }
}

struct Watching {
    attached: Attached,
    said: String,
}

impl Watching {
    fn new(attached: Attached) -> Watching {
        Watching {
            said: attached.missed.clone(),
            attached,
        }
    }

    async fn says(&mut self, want: &str) -> &str {
        let started = Instant::now();
        while !self.said.contains(want) {
            match timeout(PATIENCE, self.attached.output.recv()).await {
                Ok(Some(said)) => self.said.push_str(&said),
                _ => panic!("never said {want:?}; it said {:?}", self.said),
            }
            assert!(started.elapsed() < PATIENCE, "never said {want:?}");
        }
        &self.said
    }

    async fn listens_for(&mut self, span: Duration) -> &str {
        let _ = timeout(span, async {
            while let Some(said) = self.attached.output.recv().await {
                self.said.push_str(&said);
            }
        })
        .await;
        &self.said
    }

    async fn departure(mut self) -> Departure {
        self.listens_for(PATIENCE).await;
        timeout(PATIENCE, self.attached.departed)
            .await
            .unwrap()
            .unwrap()
    }
}

#[tokio::test]
async fn a_shell_opens_in_its_folder_and_answers_what_is_typed() {
    let setup = Setup::new();
    let mut shell = setup.open("tab", setup.opening());
    setup.type_in("tab", "touch made-here; echo typed-$((1+1))");
    shell.says("typed-2").await;
    assert!(setup.dir.path().join("made-here").exists());
}

#[tokio::test]
async fn detaching_leaves_the_shell_running_and_coming_back_replays_what_was_missed() {
    let setup = Setup::new();
    let mut first = setup.open("tab", setup.opening());
    setup.type_in("tab", "echo before-$((1+1))");
    first.says("before-2").await;
    setup.shells.detach("tab", first.attached.watcher);
    drop(first);
    setup.type_in("tab", "echo while-$((2+1))-away");
    sleep(Duration::from_millis(500)).await;
    let again = setup.shells.attach("tab", Size::default(), None).unwrap();
    assert!(again.resumed);
    assert!(again.missed.contains("before-2") && again.missed.contains("while-3-away"));
}

#[tokio::test]
async fn a_second_watcher_takes_the_shell_from_the_first() {
    let setup = Setup::new();
    let first = setup.open("tab", setup.opening());
    let mut second = setup.open("tab", setup.opening());
    let left = first.attached.watcher;
    assert_eq!(first.departure().await, Departure::Taken);
    setup.shells.detach("tab", left);
    setup.type_in("tab", "echo to-the-$((1+1))nd");
    second.says("to-the-2nd").await;
}

#[tokio::test]
async fn a_shell_that_cannot_start_says_why_and_is_not_kept() {
    let setup = Setup::new();
    let opening = Opening {
        dir: setup.dir.path().join("gone"),
        ..setup.opening()
    };
    let refused = setup.shells.attach("tab", Size::default(), Some(opening));
    assert!(refused
        .err()
        .unwrap()
        .to_string()
        .contains("could not start a shell"));
    assert!(setup.shells.list().is_empty());
}

#[tokio::test]
async fn finishing_ends_one_shell_and_answers_whether_there_was_one() {
    let setup = Setup::new();
    let shell = setup.open("tab", setup.opening());
    let _other = setup.open("other", setup.opening());
    assert!(setup.shells.finish("tab"));
    assert_eq!(shell.departure().await, Departure::Ended);
    assert!(!setup.shells.holds("tab") && setup.shells.holds("other"));
    assert!(!setup.shells.finish("tab"));
}

#[tokio::test]
async fn a_finished_shell_takes_what_it_was_running_with_it() {
    let setup = Setup::new();
    let mut shell = setup.open("tab", setup.opening());
    setup.type_in("tab", "sh -c 'echo pid-$$-; exec sleep 60'");
    sleep(Duration::from_millis(500)).await;
    let said = shell.listens_for(Duration::from_millis(500)).await;
    let pid = said
        .split("pid-")
        .filter_map(|rest| rest.split('-').next()?.parse::<u32>().ok())
        .last()
        .unwrap();
    let runs = || {
        std::process::Command::new("ps")
            .args(["-p", &pid.to_string()])
            .output()
            .unwrap()
            .status
            .success()
    };
    assert!(runs());
    setup.shells.finish("tab");
    let started = Instant::now();
    while runs() {
        assert!(started.elapsed() < PATIENCE, "{pid} is still running");
        sleep(Duration::from_millis(50)).await;
    }
}

#[tokio::test]
async fn a_shell_that_exits_says_its_code_and_is_forgotten() {
    let setup = Setup::new();
    let shell = setup.open("tab", setup.opening());
    setup.type_in("tab", "exit 3");
    assert_eq!(shell.departure().await, Departure::Exited(3));
    assert!(!setup.shells.holds("tab"));
}

#[tokio::test]
async fn only_shells_nobody_is_watching_are_reaped() {
    let setup = Setup::new();
    let left = setup.open("left", setup.opening());
    let _watched = setup.open("watched", setup.opening());
    setup.shells.detach("left", left.attached.watcher);
    setup.shells.reap(Duration::from_secs(60));
    assert!(setup.shells.holds("left"));
    setup.shells.reap(Duration::ZERO);
    assert!(!setup.shells.holds("left") && setup.shells.holds("watched"));
}

#[tokio::test]
async fn a_projects_shells_follow_its_rename_and_end_with_it() {
    let setup = Setup::new();
    let _ours = setup.open("ours", setup.opening());
    let other = Opening {
        project: "q".into(),
        ..setup.opening()
    };
    let _other = setup.open("other", other);
    setup.shells.project_moved("p", "renamed");
    setup.shells.finish_project("p");
    assert!(setup.shells.holds("ours"));
    setup.shells.finish_project("renamed");
    assert!(!setup.shells.holds("ours") && setup.shells.holds("other"));
}

#[tokio::test]
async fn stopping_lets_watchers_go_to_come_back() {
    let setup = Setup::new();
    let shell = setup.open("tab", setup.opening());
    setup.shells.close();
    assert_eq!(shell.departure().await, Departure::Stopping);
}

#[tokio::test]
async fn a_flood_of_output_arrives_whole() {
    let setup = Setup::new();
    let mut shell = setup.open("tab", setup.opening());
    setup.type_in(
        "tab",
        "awk 'BEGIN{s=\"────────────────\";for(i=0;i<4000;i++)print s}'; echo dr'awn'",
    );
    let said = shell.says("\r\ndrawn").await;
    assert!(!said.contains('\u{fffd}'));
    assert!(said.matches('─').count() >= 4000 * 16);
}

#[tokio::test]
async fn a_dark_shell_is_told_its_ground_is_dark() {
    let setup = Setup::new();
    let opening = Opening {
        dark: true,
        ..setup.opening()
    };
    let mut shell = setup.open("tab", opening);
    setup.type_in("tab", "echo \"[$COLORFGBG]\"");
    shell.says("[15;0]").await;
}

#[tokio::test]
async fn an_agent_runs_once_and_leaves_a_shell_behind_that_coming_back_does_not_restart() {
    let setup = Setup::new();
    let opening = || setup.agent("echo", "echo launched-$((40+2))");
    let mut first = setup.open("tab", opening());
    first.says("launched-42").await;
    setup.type_in("tab", "echo still-a-$((1+1))-shell");
    first.says("still-a-2-shell").await;
    let mut again = setup.open("tab", opening());
    assert!(again.attached.resumed);
    let said = again.listens_for(Duration::from_millis(600)).await;
    assert_eq!(said.matches("launched-42").count(), 1);
}

#[tokio::test]
async fn an_agents_line_waits_for_the_startup_files_to_finish_printing() {
    let setup = Setup::new();
    std::fs::write(
        setup.dir.path().join(".profile"),
        "echo startup-first\nsleep 0.1\necho startup-$((1+1))-done\n",
    )
    .unwrap();
    let mut shell = setup.open("tab", setup.agent("echo", "echo launched-$((40+2))"));
    let said = shell.says("launched-42").await;
    let finished = said.find("startup-2-done").expect("the startup file ran");
    assert!(said.find("echo launched").unwrap() > finished, "{said:?}");
}

/// A shell whose agent is cat, which holds the terminal and says back each line typed to it.
async fn cat_as_agent(setup: &Setup) -> Watching {
    let mut shell = setup.open("tab", setup.agent("cat", "cat"));
    shell.says("cat\r\n").await;
    sleep(Duration::from_millis(400)).await;
    shell
}

#[tokio::test]
async fn a_nudge_is_typed_into_the_agent_and_a_newer_one_replaces_it() {
    let setup = Setup::new();
    let mut shell = cat_as_agent(&setup).await;
    setup.shells.nudge("tab", "first-nudge", Box::new(|| true));
    setup.shells.nudge("tab", "second-nudge", Box::new(|| true));
    shell.says("second-nudge\r\nsecond-nudge").await;
    assert!(!shell.said.contains("first-nudge"));
}

#[tokio::test]
async fn a_nudge_is_not_typed_at_the_prompt_an_exited_agent_left() {
    let setup = Setup::new();
    let mut shell = setup.open("tab", setup.agent("echo", "echo launched-$((40+2))"));
    shell.says("launched-42").await;
    setup.shells.nudge("tab", "nudged", Box::new(|| true));
    assert!(!shell
        .listens_for(Duration::from_secs(1))
        .await
        .contains("nudged"));
}

#[tokio::test]
async fn a_nudge_is_not_typed_into_a_program_that_is_not_the_agent() {
    let setup = Setup::new();
    let mut shell = setup.open("tab", setup.agent("claude", "cat"));
    shell.says("cat\r\n").await;
    sleep(Duration::from_millis(400)).await;
    setup.shells.nudge("tab", "nudged", Box::new(|| true));
    assert!(!shell
        .listens_for(Duration::from_secs(1))
        .await
        .contains("nudged"));
}

#[tokio::test]
async fn a_nudge_no_longer_wanted_is_not_typed() {
    let setup = Setup::new();
    let mut shell = cat_as_agent(&setup).await;
    setup.shells.nudge("tab", "nudged", Box::new(|| false));
    assert!(!shell
        .listens_for(Duration::from_secs(1))
        .await
        .contains("nudged"));
}

#[tokio::test]
async fn a_nudge_waits_for_the_person_to_stop_typing() {
    let setup = Setup::new();
    let mut shell = cat_as_agent(&setup).await;
    let typed = Instant::now();
    setup.type_in("tab", "by-hand");
    setup.shells.nudge("tab", "nudged", Box::new(|| true));
    shell.says("nudged").await;
    assert!(typed.elapsed() > Duration::from_millis(4500));
}

#[tokio::test]
async fn an_agent_whose_launcher_hands_off_to_its_own_binary_is_nudged() {
    use std::os::unix::fs::{symlink, PermissionsExt};
    let setup = Setup::new();
    let launcher = setup.dir.path().join("agentx");
    std::fs::write(
        &launcher,
        "#!/bin/sh\nexec \"$(dirname \"$0\")/agentx-bin-1.0\" \"$@\"\n",
    )
    .unwrap();
    std::fs::set_permissions(&launcher, std::fs::Permissions::from_mode(0o755)).unwrap();
    symlink(
        Path::new("/bin/cat"),
        setup.dir.path().join("agentx-bin-1.0"),
    )
    .unwrap();
    let line = launcher.to_string_lossy().into_owned();
    let mut shell = setup.open("tab", setup.agent("agentx", &line));
    shell.says("agentx\r\n").await;
    sleep(Duration::from_millis(500)).await;
    setup.shells.nudge("tab", "nudged", Box::new(|| true));
    shell.says("nudged\r\nnudged").await;
}

#[tokio::test]
async fn a_shell_is_working_while_it_keeps_writing_and_the_pages_are_told() {
    let setup = Setup::new();
    let mut shell = setup.ready("tab").await;
    let mut heard = setup.events.subscribe();
    tokio::spawn(async move { while shell.attached.output.recv().await.is_some() {} });
    setup.type_in("tab", "while :; do echo spinning; sleep 0.1; done");
    setup.becomes("tab", State::Working).await;
    assert_eq!(heard.recv().await.unwrap(), Event::Terminals);
    setup.shells.write("tab", "\x03");
    setup.becomes("tab", State::Idle).await;
}

#[tokio::test]
async fn what_a_shell_prints_as_it_starts_is_not_work() {
    let setup = Setup::new();
    std::fs::write(
        setup.dir.path().join(".profile"),
        "for i in 1 2 3 4 5 6 7 8; do echo starting; sleep 0.05; done\n",
    )
    .unwrap();
    let mut shell = setup.open("tab", setup.opening());
    for _ in 0..80 {
        assert_ne!(setup.state("tab"), Some(State::Working));
        sleep(Duration::from_millis(10)).await;
    }
    shell.says("starting").await;
}

#[tokio::test]
async fn a_shell_that_rings_waits_on_the_person_until_they_type() {
    let setup = Setup::new();
    let _shell = setup.ready("tab").await;
    setup.type_in("tab", "sleep 0.5; printf 'needs you\\007\\n'");
    setup.becomes("tab", State::Waiting).await;
    setup.shells.write("tab", "\x1b[I\x1b[O");
    sleep(Duration::from_millis(400)).await;
    assert_eq!(setup.state("tab"), Some(State::Waiting));
    setup.type_in("tab", "");
    setup.becomes("tab", State::Idle).await;
}

#[tokio::test]
async fn a_bell_answering_a_key_is_not_a_call() {
    let setup = Setup::new();
    let _shell = setup.ready("tab").await;
    setup.type_in("tab", "printf 'no match\\007\\n'");
    sleep(Duration::from_millis(600)).await;
    assert_ne!(setup.state("tab"), Some(State::Waiting));
}

#[test]
fn attention_tells_a_call_from_a_report() {
    let called = |pieces: &[&str]| {
        let mut attention = Attention::default();
        pieces.iter().any(|piece| attention.scan(piece.as_bytes()))
    };
    assert!(called(&["\x07"]));
    assert!(called(&["\x1b]9;needs", " you\x07"]));
    assert!(called(&["\x1b]777;notify;a;b\x1b\\"]));
    assert!(!called(&["\x1b]0;a title\x07"]));
    assert!(!called(&["\x1b]9;4;1;50\x07"]));
}

#[test]
fn a_report_is_told_from_a_key() {
    for report in [
        "\x1b[I",
        "\x1b[12;40R",
        "\x1b[<0;1;2M",
        "\x1b]11;rgb:0/0/0\x07",
    ] {
        assert!(is_terminal_report(report), "{report:?}");
    }
    for key in ["a", "\r", "\x1b[A", "\x1b[Ia"] {
        assert!(!is_terminal_report(key), "{key:?}");
    }
}
