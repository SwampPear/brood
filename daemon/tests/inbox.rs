use brood_daemon::events::{Event, Events};
use brood_daemon::inbox::{Inbox, QUESTION_BYTES};
use brood_daemon::terminal::{Opening, Shells};
use brood_daemon::utils::error::Error;
use std::sync::Arc;

struct Setup {
    shells: Arc<Shells>,
    events: Arc<Events>,
    inbox: Inbox,
    _dir: tempfile::TempDir,
}

fn setup(sessions: &[&str]) -> Setup {
    let events = Arc::new(Events::new());
    let shells = Shells::new(events.clone());
    let dir = tempfile::tempdir().unwrap();
    for session in sessions {
        let opening = Opening {
            dir: dir.path().to_path_buf(),
            env: [("SHELL".into(), "/bin/sh".into())].into(),
            ..Opening::default()
        };
        shells.start(session, opening).unwrap();
    }
    Setup {
        inbox: Inbox::new(shells.clone(), events.clone()),
        shells,
        events,
        _dir: dir,
    }
}

impl Setup {
    fn questions(&self) -> Vec<String> {
        let open = self.inbox.open();
        open.into_iter().map(|one| one.question).collect()
    }
}

#[tokio::test]
async fn questions_are_kept_oldest_first_and_a_second_replaces_its_askers_first() {
    let setup = setup(&["a", "b"]);
    let mut feed = setup.events.subscribe();
    setup.inbox.ask("a", "claude#1", " One? ").unwrap();
    assert_eq!(feed.recv().await.unwrap(), Event::Inbox);
    setup.inbox.ask("b", "codex#2", "Two?").unwrap();
    assert_eq!(setup.questions(), ["One?", "Two?"]);
    setup.inbox.ask("a", "claude#1", "Three?").unwrap();
    assert_eq!(setup.questions(), ["Two?", "Three?"]);
    assert!(setup.inbox.is_asking("a"));
}

#[test]
fn a_question_that_says_nothing_or_too_much_is_refused() {
    let setup = setup(&["a"]);
    for question in ["  ", &"x".repeat(QUESTION_BYTES + 1)] {
        assert!(matches!(
            setup.inbox.ask("a", "claude#1", question),
            Err(Error::Invalid(_))
        ));
    }
    assert!(!setup.inbox.is_asking("a"));
}

#[test]
fn a_settled_question_goes_and_one_that_could_not_be_settled_stays() {
    let setup = setup(&["a"]);
    setup.inbox.ask("a", "claude#1", "One?").unwrap();
    let id = setup.inbox.open()[0].id.clone();
    let failed = setup
        .inbox
        .settle(&id, |_| Err(Error::NotFound("gone".into())));
    assert!(failed.is_err());
    assert_eq!(setup.questions(), ["One?"]);
    setup.inbox.settle(&id, |_| Ok(())).unwrap();
    assert_eq!(setup.questions(), [""; 0]);
    assert!(matches!(
        setup.inbox.settle(&id, |_| Ok(())),
        Err(Error::NotFound(_))
    ));
}

#[test]
fn an_answer_to_a_question_since_replaced_is_refused() {
    let setup = setup(&["a"]);
    setup.inbox.ask("a", "claude#1", "One?").unwrap();
    let stale = setup.inbox.open()[0].id.clone();
    setup.inbox.ask("a", "claude#1", "Two?").unwrap();
    let mut heard = false;
    assert!(setup
        .inbox
        .settle(&stale, |_| {
            heard = true;
            Ok(())
        })
        .is_err());
    assert!(!heard);
    assert_eq!(setup.questions(), ["Two?"]);
}

#[test]
fn a_question_goes_with_its_shell() {
    let setup = setup(&["a", "b"]);
    setup.inbox.ask("a", "claude#1", "One?").unwrap();
    setup.inbox.ask("b", "claude#2", "Two?").unwrap();
    setup.shells.finish("a");
    assert_eq!(setup.questions(), ["Two?"]);
}
