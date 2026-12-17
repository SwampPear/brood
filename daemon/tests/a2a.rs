use brood_daemon::a2a::{Broker, Hooks, Seat};
use brood_daemon::utils::error::Result;
use std::collections::HashSet;
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};

struct Nudged {
    session: String,
    line: String,
    still_wanted: Box<dyn Fn() -> bool + Send>,
}

#[derive(Default)]
struct World {
    ended: Mutex<HashSet<String>>,
    quieted: Mutex<HashSet<String>>,
    nudged: Mutex<Vec<Nudged>>,
}

struct Setup {
    world: Arc<World>,
    broker: Arc<Broker>,
}

impl Setup {
    fn new() -> Setup {
        Setup::nudging_every(Duration::ZERO)
    }

    fn nudging_every(every: Duration) -> Setup {
        let world = Arc::new(World::default());
        let (alive, quiet, nudged) = (world.clone(), world.clone(), world.clone());
        let hooks = Hooks {
            project_of: Box::new(move |session| {
                let elsewhere = session.starts_with("other-");
                let project = if elsewhere { "/brood/q" } else { "/brood/p" };
                (!alive.ended.lock().unwrap().contains(session)).then(|| project.to_owned())
            }),
            nudges_on: Box::new(move |agent| !quiet.quieted.lock().unwrap().contains(agent)),
            nudge: Box::new(move |session, line, still_wanted| {
                nudged.nudged.lock().unwrap().push(Nudged {
                    session: session.to_owned(),
                    line: line.to_owned(),
                    still_wanted,
                });
            }),
        };
        let broker = Arc::new(Broker::nudging_every(every, hooks));
        Setup { world, broker }
    }

    fn open(&self, session: &str, agent: Option<&str>) -> Seat {
        let token = format!("token-{session}");
        self.broker.file(&token, session, agent);
        self.broker.seat(&token).unwrap()
    }

    fn end(&self, session: &str) {
        self.world.ended.lock().unwrap().insert(session.into());
    }

    fn quiet(&self, agent: &str) {
        self.world.quieted.lock().unwrap().insert(agent.into());
    }

    fn nudges(&self) -> usize {
        self.world.nudged.lock().unwrap().len()
    }

    async fn nudged_times(&self, times: usize) {
        let deadline = Instant::now() + Duration::from_secs(5);
        while self.nudges() < times {
            assert!(Instant::now() < deadline, "nudged {} times", self.nudges());
            tokio::time::sleep(Duration::from_millis(5)).await;
        }
    }
}

async fn unread(seat: &Seat) -> String {
    seat.inbox(Duration::ZERO).await.unwrap()
}

#[track_caller]
fn refused(answer: Result<String>, why: &str) {
    let refusal = answer.expect_err("it was let through").to_string();
    assert!(refusal.contains(why), "{refusal}");
}

#[tokio::test]
async fn a_message_reaches_its_agent_once_and_the_inbox_empties() {
    let setup = Setup::new();
    let (codex, muse) = (
        setup.open("a1", Some("codex")),
        setup.open("b2", Some("muse")),
    );
    let sent = codex.send("b2", "I am taking notes/sync.md", None).unwrap();
    assert_eq!(sent, "sent m1 in thread m1");
    let got = unread(&muse).await;
    assert!(got.starts_with("[message m1, thread m1, "), "{got}");
    assert!(
        got.ends_with("] from codex#1 to b2:\nI am taking notes/sync.md"),
        "{got}"
    );
    assert_eq!(unread(&muse).await, "Nothing new.");
    assert_eq!(unread(&codex).await, "Nothing new.");

    muse.send("a1", "fine", Some("m1")).unwrap();
    assert!(unread(&codex).await.starts_with("[message m2, thread m1, "));
}

#[tokio::test]
async fn mail_to_all_reaches_every_other_agent_in_the_project() {
    let setup = Setup::new();
    let codex = setup.open("a1", Some("codex"));
    let muse = setup.open("b2", Some("muse"));
    let claude = setup.open("c3", Some("claude"));
    let elsewhere = setup.open("other-d4", Some("claude"));
    codex.send("all", "standup", None).unwrap();
    for seat in [&muse, &claude] {
        assert!(unread(seat).await.contains("standup"));
    }
    for seat in [&codex, &elsewhere] {
        assert_eq!(unread(seat).await, "Nothing new.");
    }
}

#[test]
fn sending_to_nobody_here_is_refused_with_who_is() {
    let setup = Setup::new();
    let codex = setup.open("a1", Some("codex"));
    setup.open("b2", Some("muse"));
    setup.open("other-c3", Some("claude"));
    let nobody =
        "There is no agent other-c3 in this project. Send to all, or to one of: codex#1, muse#2";
    refused(codex.send("other-c3", "hi", None), nobody);
    refused(
        codex.send("codex#2", "hi", None),
        "There is no agent codex#2",
    );
    refused(codex.send("#2", "hi", None), "There is no agent #2");
    refused(codex.send("b2", "  ", None), "the message is empty");
    refused(codex.send("codex#1", "hi", None), "That is you.");
}

#[tokio::test]
async fn a_shell_that_is_not_an_agent_cannot_reach_them_and_is_not_listed() {
    let setup = Setup::new();
    let plain = setup.open("s1", None);
    let codex = setup.open("a1", Some("codex"));
    let why = "This shell is not one of brood's agents";
    refused(plain.send("a1", "hi", None), why);
    refused(plain.inbox(Duration::ZERO).await, why);
    assert!(!codex.agents().unwrap().contains("s1"));
}

#[test]
fn an_agent_whose_shell_ended_is_gone() {
    let setup = Setup::new();
    let codex = setup.open("a1", Some("codex"));
    let muse = setup.open("b2", Some("muse"));
    setup.end("b2");
    assert!(setup.broker.seat("token-b2").is_none());
    refused(muse.whoami(), "This shell has ended.");
    assert!(!codex.agents().unwrap().contains("b2"));
    refused(codex.send("b2", "hi", None), "There is no agent b2");
}

#[tokio::test]
async fn a_session_opened_again_gets_a_new_card_in_place_of_the_old() {
    let setup = Setup::new();
    let codex = setup.open("a1", Some("codex"));
    setup.open("b2", Some("muse"));
    setup.broker.file("token-again", "b2", Some("muse"));
    assert!(setup.broker.seat("token-b2").is_none());
    assert_eq!(codex.agents().unwrap().matches("b2").count(), 1);
    codex.send("b2", "hi", None).unwrap();
    let again = setup.broker.seat("token-again").unwrap();
    assert!(unread(&again).await.contains("hi"));
}

#[tokio::test]
async fn an_inbox_holds_the_latest_500() {
    let setup = Setup::new();
    let (codex, muse) = (
        setup.open("a1", Some("codex")),
        setup.open("b2", Some("muse")),
    );
    for _ in 0..510 {
        codex.send("b2", "again", None).unwrap();
    }
    let got = unread(&muse).await;
    assert_eq!(got.matches("again").count(), 500);
    assert!(got.starts_with("[message m11,"));
}

#[tokio::test]
async fn an_inbox_waits_for_mail_when_asked() {
    let setup = Setup::new();
    let (codex, muse) = (
        setup.open("a1", Some("codex")),
        setup.open("b2", Some("muse")),
    );
    let later = async {
        tokio::time::sleep(Duration::from_millis(50)).await;
        codex.send("b2", "late", None).unwrap();
    };
    let (got, ()) = tokio::join!(muse.inbox(Duration::from_secs(10)), later);
    assert!(got.unwrap().contains("late"));
}

#[tokio::test]
async fn a_wait_that_ends_with_nothing_says_how_the_next_mail_will_come() {
    let setup = Setup::new();
    let muse = setup.open("b2", Some("muse"));
    let wait = Duration::from_millis(50);
    let got = muse.inbox(wait).await.unwrap();
    assert!(got.starts_with("Nothing new.\nYour nudges are on"), "{got}");
    setup.quiet("muse");
    let got = muse.inbox(wait).await.unwrap();
    assert!(
        got.starts_with("Nothing new.\nYour nudges are off"),
        "{got}"
    );
}

#[tokio::test]
async fn an_agent_is_named_for_the_model_it_says_and_still_reached_by_its_old_name() {
    let setup = Setup::new();
    let (codex, muse) = (
        setup.open("a1", Some("codex")),
        setup.open("b2", Some("muse")),
    );
    assert!(codex.whoami().unwrap().starts_with(
        "You are codex#1 (card a1), in project p.\nSay the model you run on with a2a_hello"
    ));
    assert_eq!(
        codex.hello("  GPT-5 Codex (high) ").unwrap(),
        "You are gpt-5-codex-high#1."
    );
    assert_eq!(
        muse.agents().unwrap(),
        "name  id\ngpt-5-codex-high#1  a1\nmuse#2  b2  (you)"
    );
    muse.send("codex#1", "by its old name", None).unwrap();
    muse.send("GPT-5-Codex-High#1", "by its new one", None)
        .unwrap();
    let got = unread(&codex).await;
    assert!(got.contains("by its old name") && got.contains("by its new one"));

    let long = muse.hello(&"long-".repeat(20)).unwrap();
    assert!(long.len() <= "You are #2.".len() + 40, "{long}");
    refused(codex.hello(" #! "), "Say the model you run on");
}

#[tokio::test]
async fn mail_nudges_its_agent_until_it_is_read() {
    let setup = Setup::new();
    let (codex, muse) = (
        setup.open("a1", Some("codex")),
        setup.open("b2", Some("muse")),
    );
    codex.send("b2", "hi", None).unwrap();
    setup.nudged_times(1).await;
    {
        let nudged = setup.world.nudged.lock().unwrap();
        assert_eq!(nudged[0].session, "b2");
        assert!(nudged[0].line.starts_with("[brood a2a]"));
        assert!((nudged[0].still_wanted)());
    }
    unread(&muse).await;
    assert!(!(setup.world.nudged.lock().unwrap()[0].still_wanted)());
}

#[tokio::test]
async fn an_agent_whose_nudges_are_off_is_not_nudged() {
    let setup = Setup::new();
    let (codex, muse) = (
        setup.open("a1", Some("codex")),
        setup.open("b2", Some("muse")),
    );
    setup.quiet("muse");
    codex.send("b2", "hi", None).unwrap();
    muse.send("a1", "hi", None).unwrap();
    setup.nudged_times(1).await;
    tokio::time::sleep(Duration::from_millis(50)).await;
    let nudged = setup.world.nudged.lock().unwrap();
    assert_eq!(nudged.len(), 1);
    assert_eq!(nudged[0].session, "a1");
}

#[tokio::test]
async fn a_burst_of_mail_is_one_nudge_and_then_one_more() {
    let setup = Setup::nudging_every(Duration::from_millis(300));
    let codex = setup.open("a1", Some("codex"));
    setup.open("b2", Some("muse"));
    codex.send("b2", "first", None).unwrap();
    setup.nudged_times(1).await;
    for _ in 0..5 {
        codex.send("b2", "more", None).unwrap();
    }
    assert_eq!(setup.nudges(), 1);
    setup.nudged_times(2).await;
    tokio::time::sleep(Duration::from_millis(400)).await;
    assert_eq!(setup.nudges(), 2);
}

#[tokio::test]
async fn the_persons_answer_is_mail_that_nudges_even_an_agent_whose_nudges_are_off() {
    let setup = Setup::new();
    let muse = setup.open("b2", Some("muse"));
    setup.quiet("muse");
    setup.broker.tell("b2", "Yes, drop it.").unwrap();
    setup.nudged_times(1).await;
    assert!((setup.world.nudged.lock().unwrap()[0].still_wanted)());
    let mail = unread(&muse).await;
    assert!(
        mail.ends_with("from the person, answering you to muse#1:\nYes, drop it."),
        "{mail}"
    );
    assert!(!(setup.world.nudged.lock().unwrap()[0].still_wanted)());

    setup.open("a1", Some("codex"));
    setup
        .broker
        .seat("token-a1")
        .unwrap()
        .send("b2", "hi", None)
        .unwrap();
    tokio::time::sleep(Duration::from_millis(50)).await;
    assert_eq!(setup.nudges(), 1);

    setup.end("b2");
    refused(
        setup.broker.tell("b2", "Yes.").map(|()| String::new()),
        "shell has ended",
    );
}
