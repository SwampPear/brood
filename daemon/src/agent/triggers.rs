use super::file::{list, Agent};
use crate::events::{Event, Events};
use crate::github::{GitHub, Opened};
use crate::utils::blocking::blocking;
use crate::utils::error::{Error, Result};
use std::collections::{BTreeMap, VecDeque};
use std::path::Path;
use std::sync::{Arc, Mutex};
use std::time::Duration;
use tokio::time::Instant;

/// How often the agents are looked over between polls, so a trigger just written is polled, and what waits is started, soon after it can be.
const LOOK_EVERY: Duration = Duration::from_secs(5);

/// One thing that starts an agent, as its file has it: a change to the file makes it another, with a first poll of its own.
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord)]
struct Trigger {
    project: String,
    agent: String,
    opened: Opened,
    repo: String,
}

#[derive(Clone, Default)]
struct Place {
    highest: Option<u64>,   // None until a poll has worked.
    waiting: VecDeque<u64>, // What was opened and has started no run yet, oldest first.
    polled_at: Option<Instant>,
    failure: Option<String>, // Why the latest poll failed.
}

/// Runs a project's agent, told what started it.
type Start = Box<dyn Fn(&str, &str, String) -> Result<()> + Send + Sync>;

type Places = BTreeMap<Trigger, Place>;

fn triggers_of(project: &str, agent: Agent) -> Vec<Trigger> {
    if agent.problem.is_some() || agent.instructions.is_empty() {
        return vec![];
    }
    [
        (Opened::PullRequest, agent.on_pull_request),
        (Opened::Issue, agent.on_issue),
    ]
    .into_iter()
    .filter_map(|(opened, repo)| {
        Some(Trigger {
            project: project.to_owned(),
            agent: agent.name.clone(),
            opened,
            repo: repo?,
        })
    })
    .collect()
}

/// What an agent is told started it: the number and the link alone, since a stranger could have written the rest.
fn subject(trigger: &Trigger, number: u64) -> String {
    let repo = &trigger.repo;
    let page = match trigger.opened {
        Opened::PullRequest => "pull",
        Opened::Issue => "issues",
    };
    format!("{repo}#{number} — https://github.com/{repo}/{page}/{number}")
}

fn failures(places: &Places) -> Vec<(Trigger, String)> {
    places
        .iter()
        .filter_map(|(trigger, place)| Some((trigger.clone(), place.failure.clone()?)))
        .collect()
}

/// What the triggers ask of the rest of the daemon.
pub struct TriggerHooks {
    pub open_project: Box<dyn Fn() -> Option<String> + Send + Sync>,
    pub start: Start,
}

/// Starts the open project's agents on what is opened on GitHub.
pub struct Triggers {
    github: GitHub,
    events: Arc<Events>,
    places: Mutex<Places>, // In memory alone, so what is opened while brood is off starts nothing.
}

impl Triggers {
    pub fn new(github: GitHub, events: Arc<Events>) -> Triggers {
        Triggers {
            github,
            events,
            places: Mutex::new(Places::new()),
        }
    }

    /// Why an agent's latest poll failed, of the first of its triggers that did.
    pub fn notice(&self, project: &str, agent: &str) -> Option<String> {
        let places = self.places.lock().unwrap();
        places.iter().find_map(|(trigger, place)| {
            let failure = place.failure.as_ref()?;
            (trigger.project == project && trigger.agent == agent)
                .then(|| format!("{} is not being watched. {failure}", trigger.repo))
        })
    }

    /// Asks GitHub what is new for each trigger not polled for `poll_every`. A trigger's first poll only marks its place, and one that fails leaves it where it was.
    pub async fn poll(&self, poll_every: Duration, hooks: &Arc<TriggerHooks>) -> Result<()> {
        self.arm(hooks).await?;
        let due: Vec<(Trigger, Option<u64>)> = {
            let places = self.places.lock().unwrap();
            places
                .iter()
                .filter(|(_, place)| place.polled_at.is_none_or(|at| at.elapsed() >= poll_every))
                .map(|(trigger, place)| (trigger.clone(), place.highest))
                .collect()
        };
        if due.is_empty() {
            return Ok(());
        }
        for (trigger, highest) in due {
            let polled_at = Instant::now();
            let answer = self
                .github
                .opened_since(&trigger.repo, trigger.opened, highest)
                .await;
            self.change(|places| {
                let Some(place) = places.get_mut(&trigger) else {
                    return;
                };
                place.polled_at = Some(polled_at);
                place.failure = answer.as_ref().err().map(Error::to_string);
                if let Ok(news) = answer {
                    place.highest = Some(news.highest);
                    place.waiting.extend(news.numbers);
                }
            });
        }
        self.arm(hooks).await // A poll can take a while, in which a trigger may have gone.
    }

    /// Starts a run on the first thing that waits for each trigger. One whose agent is running already goes on waiting; any other refusal lets it go, since the same would come of every try.
    pub async fn start_waiting(&self, hooks: &Arc<TriggerHooks>) {
        let first: Vec<(Trigger, u64)> = {
            let places = self.places.lock().unwrap();
            places
                .iter()
                .filter_map(|(trigger, place)| Some((trigger.clone(), *place.waiting.front()?)))
                .collect()
        };
        for (trigger, number) in first {
            let (hooks, starting) = (hooks.clone(), trigger.clone());
            let started = blocking(move || {
                let started_by = subject(&starting, number);
                (hooks.start)(&starting.project, &starting.agent, started_by)
            })
            .await;
            match started {
                Err(Error::Taken(_)) => continue,
                Err(refusal) => eprintln!(
                    "daemon: {} was not started on {}: {refusal}",
                    trigger.agent,
                    subject(&trigger, number)
                ),
                Ok(()) => {}
            }
            self.change(|places| {
                if let Some(place) = places.get_mut(&trigger) {
                    place.waiting.pop_front();
                }
            });
        }
    }

    /// Polls and starts until the daemon is closing. A start under way is seen through, so no shell opens after the rest are closed.
    pub async fn watch(&self, poll_every: Duration, hooks: TriggerHooks) {
        let hooks = Arc::new(hooks);
        let mut closing = self.events.closed();
        let mut last_failure = None;
        loop {
            let polled = tokio::select! {
                polled = self.poll(poll_every, &hooks) => polled,
                _ = closing.wait_for(|closed| *closed) => return,
            };
            let failure = polled.err().map(|failure| failure.to_string());
            if failure != last_failure {
                if let Some(failure) = &failure {
                    eprintln!("daemon: the agents' triggers were not read: {failure}");
                }
                last_failure = failure;
            }
            if last_failure.is_none() {
                self.start_waiting(&hooks).await;
            }
            tokio::select! {
                _ = tokio::time::sleep(poll_every.min(LOOK_EVERY)) => {}
                _ = closing.wait_for(|closed| *closed) => return,
            }
        }
    }

    /// Keeps the places of the triggers the open project has now, and makes one for each that is new.
    async fn arm(&self, hooks: &Arc<TriggerHooks>) -> Result<()> {
        let hooks = hooks.clone();
        let armed = blocking(move || {
            let Some(project) = (hooks.open_project)() else {
                return Ok(vec![]);
            };
            let agents = list(Path::new(&project))?;
            Ok(agents
                .into_iter()
                .flat_map(|agent| triggers_of(&project, agent))
                .collect())
        })
        .await?;
        self.change(|places| {
            let mut known = std::mem::take(places);
            *places = armed
                .into_iter()
                .map(|trigger| {
                    let place = known.remove(&trigger).unwrap_or_default();
                    (trigger, place)
                })
                .collect();
        });
        Ok(())
    }

    /// Changes the places, and tells the pages when that changes what is failing.
    fn change(&self, work: impl FnOnce(&mut Places)) {
        let mut places = self.places.lock().unwrap();
        let before = failures(&places);
        work(&mut places);
        if failures(&places) != before {
            self.events.publish(Event::Agents);
        }
    }
}
