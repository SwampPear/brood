//! How the agents in a project reach each other: each has a name, an inbox, and a line typed into its terminal when there is mail.

use crate::utils::error::{Error, Result};
use std::collections::{HashMap, VecDeque};
use std::path::Path;
use std::sync::{Arc, Mutex, MutexGuard};
use std::time::{Duration, Instant};
use tokio::sync::Notify;

const INBOX_HOLDS: usize = 500;

/// Under the 60 seconds an MCP client such as Codex gives a tool by default, since an inbox read is emptied before its answer is sent and a client that gave up first would lose it.
const LONGEST_WAIT: Duration = Duration::from_secs(45);

/// How long an agent goes between nudges, so a burst of mail becomes one line.
const NUDGE_EVERY: Duration = Duration::from_secs(30);

/// Holds no digit and no y or n alone, since it may land in a menu that takes those as answers.
const NUDGE: &str = "[brood a2a] There is mail for you. Read your inbox.";

/// Keeps a name short enough to read in a list, whatever an agent says.
const LONGEST_MODEL: usize = 40;

struct Mail {
    id: String,
    thread: String,
    from: String, // The sender's name as it was when it sent.
    to: String,
    text: String,
    at: Instant,
}

struct Card {
    session: String,
    agent: Option<String>,
    number: usize,
    model: Option<String>,
    inbox: VecDeque<Mail>,
    arrived: Arc<Notify>,
    nudged_at: Option<Instant>,
    nudge_waiting: bool,
    owed_an_answer: bool, // The person has answered it, and it stopped to wait for that, so it is nudged even with its nudges off.
}

#[derive(Default)]
struct Filed {
    by_token: HashMap<String, Card>,
    cards: usize,
    messages: usize,
}

type ProjectOf = Box<dyn Fn(&str) -> Option<String> + Send + Sync>;
type NudgesOn = Box<dyn Fn(&str) -> bool + Send + Sync>;
type Nudge = Box<dyn Fn(&str, &str, Box<dyn Fn() -> bool + Send>) + Send + Sync>;

/// How the broker reaches the rest of the daemon.
pub struct Hooks {
    pub project_of: ProjectOf, // The project a session's shell is in, or none once it has ended.
    pub nudges_on: NudgesOn,   // Whether a terminal agent's nudges are on.
    pub nudge: Nudge,          // Has a line typed into a session, if it is still wanted as it goes.
}

pub struct Broker {
    hooks: Hooks,
    nudge_every: Duration,
    filed: Mutex<Filed>, // Held only for moments, since every agent's tool call asks it who is calling.
}

/// The broker as one shell sees it, by the token it was born with.
#[derive(Clone)]
pub struct Seat {
    broker: Arc<Broker>,
    token: String,
}

/// A model as a name holds it: lower case, words joined by dashes, and nothing that would split a name or reach its number.
fn model_name(model: &str) -> String {
    let lower = model.to_lowercase();
    let words: Vec<_> = lower
        .split(|char: char| !(char.is_ascii_alphanumeric() || matches!(char, '.' | '-' | '_')))
        .filter(|word| !word.is_empty())
        .collect();
    let name = words.join("-");
    let name = name.trim_matches('-');
    name[..name.len().min(LONGEST_MODEL)]
        .trim_end_matches('-')
        .to_owned()
}

fn inbox_text(inbox: &VecDeque<Mail>) -> String {
    if inbox.is_empty() {
        return "Nothing new.".into();
    }
    inbox
        .iter()
        .map(|mail| {
            format!(
                "[message {}, thread {}, {}s ago] from {} to {}:\n{}",
                mail.id,
                mail.thread,
                mail.at.elapsed().as_secs(),
                mail.from,
                mail.to,
                mail.text
            )
        })
        .collect::<Vec<_>>()
        .join("\n\n")
}

impl Card {
    /// Both are plain words, so a name can be typed back.
    fn name(&self) -> String {
        let base = self.model.as_deref().or(self.agent.as_deref());
        format!("{}#{}", base.unwrap_or("shell"), self.number)
    }

    /// Whether `to` is this card's session or its name. The name may be the one it had before it said its model, so a name said early still reaches it.
    fn answers_to(&self, to: &str) -> bool {
        if to == self.session {
            return true;
        }
        let Some((base, number)) = to.split_once('#') else {
            return false;
        };
        let base = Some(model_name(base));
        number == self.number.to_string() && (base == self.model || base == self.agent)
    }
}

impl Broker {
    pub fn new(hooks: Hooks) -> Broker {
        Broker::nudging_every(NUDGE_EVERY, hooks)
    }

    pub fn nudging_every(nudge_every: Duration, hooks: Hooks) -> Broker {
        Broker {
            hooks,
            nudge_every,
            filed: Mutex::default(),
        }
    }

    fn filed(&self) -> MutexGuard<'_, Filed> {
        self.filed.lock().unwrap()
    }

    /// Gives a new shell its card, and its seat by the token. `agent` is none for a shell the other agents do not see. Cards whose shells have ended go, and so does one left from an earlier shell of the same session.
    pub fn file(&self, token: &str, session: &str, agent: Option<&str>) {
        let mut filed = self.filed();
        filed.by_token.retain(|_, card| {
            card.session != session && (self.hooks.project_of)(&card.session).is_some()
        });
        filed.cards += 1;
        let card = Card {
            session: session.to_owned(),
            agent: agent.map(str::to_owned),
            number: filed.cards,
            model: None,
            inbox: VecDeque::new(),
            arrived: Arc::default(),
            nudged_at: None,
            nudge_waiting: false,
            owed_an_answer: false,
        };
        filed.by_token.insert(token.to_owned(), card);
    }

    /// The seat a token names, while its shell lives.
    pub fn seat(self: &Arc<Self>, token: &str) -> Option<Seat> {
        let filed = self.filed();
        let card = filed.by_token.get(token)?;
        (self.hooks.project_of)(&card.session)?;
        Some(Seat {
            broker: self.clone(),
            token: token.to_owned(),
        })
    }

    /// The token of every agent in a project, oldest first.
    fn in_project(&self, filed: &Filed, project: &str) -> Vec<String> {
        let mut found: Vec<_> = filed
            .by_token
            .iter()
            .filter(|(_, card)| {
                card.agent.is_some()
                    && (self.hooks.project_of)(&card.session).as_deref() == Some(project)
            })
            .collect();
        found.sort_by_key(|(_, card)| card.number);
        found.into_iter().map(|(token, _)| token.clone()).collect()
    }

    fn deliver(self: &Arc<Self>, filed: &mut Filed, token: &str, mail: Mail) {
        let Some(card) = filed.by_token.get_mut(token) else {
            return;
        };
        card.inbox.push_back(mail);
        if card.inbox.len() > INBOX_HOLDS {
            card.inbox.pop_front();
        }
        card.arrived.notify_one();
        if card.nudge_waiting {
            return;
        }
        card.nudge_waiting = true;
        let wait = card.nudged_at.map_or(Duration::ZERO, |at| {
            self.nudge_every.saturating_sub(at.elapsed())
        });
        let (broker, token) = (self.clone(), token.to_owned());
        std::thread::spawn(move || {
            std::thread::sleep(wait);
            broker.nudge(&token);
        });
    }

    /// Has brood type a line into an agent's terminal, since an idle agent calls no tool and would never see its mail. The terminal types it only once the agent has gone quiet, which can be long after, so whether it is still wanted is asked again as it is typed.
    fn nudge(self: &Arc<Self>, token: &str) {
        let session = {
            let mut filed = self.filed();
            let Some(card) = filed.by_token.get_mut(token) else {
                return;
            };
            card.nudge_waiting = false;
            if card.inbox.is_empty() {
                return;
            }
            card.nudged_at = Some(Instant::now());
            card.session.clone()
        };
        if self.still_wanted(token) {
            let (broker, token) = (self.clone(), token.to_owned());
            let still_wanted = Box::new(move || broker.still_wanted(&token));
            (self.hooks.nudge)(&session, NUDGE, still_wanted);
        }
    }

    /// Puts the person's answer in the inbox of the agent that asked them.
    pub fn tell(self: &Arc<Self>, session: &str, text: &str) -> Result<()> {
        let mut filed = self.filed();
        let found = filed
            .by_token
            .iter_mut()
            .find(|(_, card)| card.session == session);
        let alive = (self.hooks.project_of)(session).is_some();
        let Some((token, card)) = found.filter(|_| alive) else {
            return Err(Error::NotFound("That agent's shell has ended.".into()));
        };
        card.owed_an_answer = true;
        let (token, to) = (token.clone(), card.name());
        filed.messages += 1;
        let id = format!("m{}", filed.messages);
        let mail = Mail {
            thread: id.clone(),
            id,
            from: "the person, answering you".into(),
            to,
            text: text.to_owned(),
            at: Instant::now(),
        };
        self.deliver(&mut filed, &token, mail);
        Ok(())
    }

    fn still_wanted(&self, token: &str) -> bool {
        let agent = match self.filed().by_token.get(token) {
            Some(card) if card.inbox.is_empty() => return false,
            Some(card) if card.owed_an_answer => return true,
            Some(card) => card.agent.clone(),
            None => return false,
        };
        agent.is_some_and(|agent| (self.hooks.nudges_on)(&agent))
    }
}

impl Seat {
    /// The project the caller is in, refused when its shell has ended or is not one of the agents.
    fn project(&self, filed: &Filed) -> Result<String> {
        let card = filed.by_token.get(&self.token);
        let project = card.and_then(|card| (self.broker.hooks.project_of)(&card.session));
        match (card, project) {
            (Some(card), Some(project)) if card.agent.is_some() => Ok(project),
            (Some(_), Some(_)) => Err(Error::Invalid("This shell is not one of brood's agents: only a terminal opened as an agent, on a line that connects brood's tools, can reach the others.".into())),
            _ => Err(Error::NotFound("This shell has ended.".into())),
        }
    }

    /// The caller's session and name.
    pub fn caller(&self) -> Result<(String, String)> {
        let filed = self.broker.filed();
        self.project(&filed)?;
        let card = &filed.by_token[&self.token];
        Ok((card.session.clone(), card.name()))
    }

    pub fn whoami(&self) -> Result<String> {
        let filed = self.broker.filed();
        let project = self.project(&filed)?;
        let card = &filed.by_token[&self.token];
        let project = Path::new(&project).file_name().unwrap_or_default();
        let mut said = format!(
            "You are {} (card {}), in project {}.",
            card.name(),
            card.session,
            project.to_string_lossy()
        );
        if card.model.is_none() {
            said.push_str(
                "\nSay the model you run on with a2a_hello, so the others see it in your name.",
            );
        }
        Ok(said)
    }

    pub fn agents(&self) -> Result<String> {
        let filed = self.broker.filed();
        let project = self.project(&filed)?;
        let mut lines = vec!["name  id".to_owned()];
        for token in self.broker.in_project(&filed, &project) {
            let card = &filed.by_token[&token];
            let you = if token == self.token { "  (you)" } else { "" };
            lines.push(format!("{}  {}{you}", card.name(), card.session));
        }
        Ok(lines.join("\n"))
    }

    /// Records the model the caller runs on, which goes into its name.
    pub fn hello(&self, model: &str) -> Result<String> {
        let mut filed = self.broker.filed();
        self.project(&filed)?;
        let model = model_name(model);
        if model.is_empty() {
            return Err(Error::Invalid(
                "Say the model you run on, such as claude-opus-5-5.".into(),
            ));
        }
        let card = filed.by_token.get_mut(&self.token).expect("a live card");
        card.model = Some(model);
        Ok(format!("You are {}.", card.name()))
    }

    /// Hands a message to one agent, by its name or card id, or to all the others.
    pub fn send(&self, to: &str, text: &str, thread: Option<&str>) -> Result<String> {
        let mut filed = self.broker.filed();
        let project = self.project(&filed)?;
        if text.trim().is_empty() {
            return Err(Error::Invalid(
                "Say something: the message is empty.".into(),
            ));
        }
        let here = self.broker.in_project(&filed, &project);
        let recipients: Vec<String> = if to == "all" {
            here.into_iter().filter(|one| *one != self.token).collect()
        } else {
            match here.iter().find(|one| filed.by_token[*one].answers_to(to)) {
                Some(one) if *one == self.token => {
                    return Err(Error::Invalid("That is you.".into()))
                }
                Some(one) => vec![one.clone()],
                None => {
                    let names: Vec<_> = here.iter().map(|one| filed.by_token[one].name()).collect();
                    return Err(Error::NotFound(format!(
                        "There is no agent {to} in this project. Send to all, or to one of: {}",
                        names.join(", ")
                    )));
                }
            }
        };
        filed.messages += 1;
        let id = format!("m{}", filed.messages);
        let thread = thread
            .filter(|thread| !thread.is_empty())
            .unwrap_or(&id)
            .to_owned();
        let from = filed.by_token[&self.token].name();
        for recipient in recipients {
            let mail = Mail {
                id: id.clone(),
                thread: thread.clone(),
                from: from.clone(),
                to: to.to_owned(),
                text: text.to_owned(),
                at: Instant::now(),
            };
            self.broker.deliver(&mut filed, &recipient, mail);
        }
        Ok(format!("sent {id} in thread {thread}"))
    }

    /// Hands over what is unread and empties it, waiting up to `wait` for something when there is nothing.
    pub async fn inbox(&self, wait: Duration) -> Result<String> {
        let deadline = tokio::time::Instant::now() + wait.min(LONGEST_WAIT);
        loop {
            let (mail, arrived, agent) = {
                let mut filed = self.broker.filed();
                self.project(&filed)?;
                let card = filed.by_token.get_mut(&self.token).expect("a live card");
                card.owed_an_answer = false;
                (
                    std::mem::take(&mut card.inbox),
                    card.arrived.clone(),
                    card.agent.clone().unwrap_or_default(),
                )
            };
            if !mail.is_empty() || wait.is_zero() {
                return Ok(inbox_text(&mail));
            }
            if tokio::time::Instant::now() >= deadline {
                // How the next mail will come is asked as it answers, since the person can switch the nudges either way while the agent runs.
                let next = if (self.broker.hooks.nudges_on)(&agent) {
                    "Your nudges are on: brood types a line starting [brood a2a] into your terminal when mail comes, so you can stop until then."
                } else {
                    "Your nudges are off, so nothing will tell you when mail comes: wait on your inbox again."
                };
                return Ok(format!("{}\n{next}", inbox_text(&mail)));
            }
            let _ = tokio::time::timeout_at(deadline, arrived.notified()).await;
        }
    }
}
