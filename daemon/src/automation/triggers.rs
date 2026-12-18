use super::file::{list, Automation, Kind, Trigger};
use super::log::Run;
use super::runner::Firing;
use crate::agent::Outcome;
use crate::events::{Event, Events};
use crate::github::{GitHub, Opened};
use crate::utils::blocking::blocking;
use crate::utils::error::{Error, Result};
use crate::utils::time::now;
use serde::Serialize;
use std::collections::{BTreeMap, VecDeque};
use std::path::Path;
use std::sync::{Arc, Mutex};
use std::time::Duration;
use tokio::time::Instant;

/// How often the automations are looked over between polls, so a trigger just written is polled, and what waits is started, soon after it can be.
const LOOK_EVERY: Duration = Duration::from_secs(5);

/// How early a schedule may start, so one written for each day does not drift later by the moments each start takes.
const SLACK: Duration = Duration::from_secs(30);

/// One thing on GitHub that starts an automation, as its file has it: a change to the trigger makes it another, with a first poll of its own.
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord)]
struct Watched {
    project: String,
    automation: String,
    node: String,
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

/// Runs a project's automation from the trigger that fired.
type Start = Box<dyn Fn(&str, &str, Firing) -> Result<()> + Send + Sync>;

/// A project's runs, newest first.
type Runs = Box<dyn Fn(&str) -> Result<Vec<Run>> + Send + Sync>;

type Places = BTreeMap<Watched, Place>;

/// The triggers that can fire, each with its automation and its node.
fn triggers_in(automations: &[Automation]) -> impl Iterator<Item = (&Automation, &str, &Trigger)> {
    automations
        .iter()
        .filter(|automation| automation.active && automation.problem.is_none())
        .flat_map(|automation| {
            automation.nodes.iter().filter_map(move |node| {
                let Kind::Trigger(trigger) = &node.kind else {
                    return None;
                };
                Some((automation, node.name.as_str(), trigger))
            })
        })
}

fn watched_in(project: &str, automations: &[Automation]) -> Vec<Watched> {
    triggers_in(automations)
        .filter_map(|(automation, node, trigger)| {
            let Trigger::GitHub { repo, on } = trigger else {
                return None;
            };
            Some(Watched {
                project: project.to_owned(),
                automation: automation.name.clone(),
                node: node.to_owned(),
                opened: *on,
                repo: repo.clone(),
            })
        })
        .collect()
}

/// How long after its last run a schedule of `every` starts its automation again.
fn wait_of(every: Duration) -> u64 {
    every.saturating_sub(SLACK).as_millis() as u64
}

/// When a schedule of `every` is due, counted from the last run GitHub did not start, so steady news does not put one off for good. One that has never run is due at `at`.
fn due_at(automation: &str, every: Duration, runs: &[Run], at: u64) -> u64 {
    runs.iter()
        .find(|run| run.automation == automation && run.started_by.is_none())
        .map_or(at, |run| run.started_at + wait_of(every))
}

/// The schedules whose time has come; any number of times missed is one.
fn due_in(automations: &[Automation], runs: &[Run], at: u64) -> Vec<(String, Firing)> {
    triggers_in(automations)
        .filter_map(|(automation, node, trigger)| {
            let Trigger::Every(every) = trigger else {
                return None;
            };
            let is_due = due_at(&automation.name, *every, runs, at) <= at;
            let firing = Firing {
                trigger: node.to_owned(),
                subject: None,
                started_by: None,
            };
            is_due.then(|| (automation.name.clone(), firing))
        })
        .collect()
}

/// What the first agent is told was opened: the number and the link alone, since a stranger could have written the rest.
fn subject(trigger: &Watched, number: u64) -> String {
    let repo = &trigger.repo;
    let page = match trigger.opened {
        Opened::PullRequest => "pull",
        Opened::Issue => "issues",
    };
    format!("{repo}#{number} — https://github.com/{repo}/{page}/{number}")
}

fn failures(places: &Places) -> Vec<(Watched, String)> {
    places
        .iter()
        .filter_map(|(trigger, place)| Some((trigger.clone(), place.failure.clone()?)))
        .collect()
}

/// What the triggers ask of the rest of the daemon.
pub struct TriggerHooks {
    pub open_project: Box<dyn Fn() -> Option<String> + Send + Sync>,
    pub runs: Runs,
    pub start: Start,
}

/// Starts the open project's active automations, by their schedules and on what is opened on GitHub.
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

    /// Why an automation's latest poll failed, of the first of its triggers that did.
    pub fn notice(&self, project: &str, automation: &str) -> Option<String> {
        let places = self.places.lock().unwrap();
        places.iter().find_map(|(trigger, place)| {
            let failure = place.failure.as_ref()?;
            (trigger.project == project && trigger.automation == automation)
                .then(|| format!("{} is not being watched. {failure}", trigger.repo))
        })
    }

    /// Starts each automation whose schedule is due. One running already is passed over, and is due still at the next look.
    pub async fn start_due(&self, hooks: &Arc<TriggerHooks>) -> Result<()> {
        let hooks = hooks.clone();
        blocking(move || {
            let Some(project) = (hooks.open_project)() else {
                return Ok(());
            };
            let automations = list(Path::new(&project))?;
            let runs = (hooks.runs)(&project)?;
            for (automation, firing) in due_in(&automations, &runs, now()) {
                match (hooks.start)(&project, &automation, firing) {
                    Err(Error::Taken(_)) => {}
                    other => other?,
                }
            }
            Ok(())
        })
        .await
    }

    /// Asks GitHub what is new for each trigger not polled for `poll_every`. A trigger's first poll only marks its place, and one that fails leaves it where it was.
    pub async fn poll(&self, poll_every: Duration, hooks: &Arc<TriggerHooks>) -> Result<()> {
        self.arm(hooks).await?;
        let due: Vec<(Watched, Option<u64>)> = {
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

    /// Starts a run on the first thing that waits for each trigger. One whose automation or first agent is running already goes on waiting; any other refusal lets it go, since the same would come of every try.
    pub async fn start_waiting(&self, hooks: &Arc<TriggerHooks>) {
        let first: Vec<(Watched, u64)> = {
            let places = self.places.lock().unwrap();
            places
                .iter()
                .filter_map(|(trigger, place)| Some((trigger.clone(), *place.waiting.front()?)))
                .collect()
        };
        for (trigger, number) in first {
            let (hooks, starting) = (hooks.clone(), trigger.clone());
            let started = blocking(move || {
                let opened = subject(&starting, number);
                let firing = Firing {
                    trigger: starting.node.clone(),
                    subject: Some(opened.clone()),
                    started_by: Some(opened),
                };
                (hooks.start)(&starting.project, &starting.automation, firing)
            })
            .await;
            match started {
                Err(Error::Taken(_)) => continue,
                Err(refusal) => eprintln!(
                    "daemon: {} was not started on {}: {refusal}",
                    trigger.automation,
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

    /// Starts what is due, then polls and starts what was opened, until the daemon is closing. Schedules go first, so steady news does not keep one waiting. A start under way is seen through, so no shell opens after the rest are closed.
    pub async fn watch(&self, poll_every: Duration, hooks: TriggerHooks) {
        let hooks = Arc::new(hooks);
        let mut closing = self.events.closed();
        let mut last_failure = None;
        loop {
            let started = self.start_due(&hooks).await;
            let polled = tokio::select! {
                polled = self.poll(poll_every, &hooks) => polled,
                _ = closing.wait_for(|closed| *closed) => return,
            };
            let failure = started.and(polled).err().map(|failure| failure.to_string());
            if failure != last_failure {
                if let Some(failure) = &failure {
                    eprintln!("daemon: the automations' triggers did not all work: {failure}");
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
            Ok(watched_in(&project, &list(Path::new(&project))?))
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
            self.events.publish(Event::Automations);
        }
    }
}

/// When an automation's schedules start it next, and how long after each start the one after comes.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Schedule {
    pub next_due_at: u64, // Milliseconds since 1970; `at` for one overdue, which starts within moments.
    pub every_ms: u64,
}

/// The shortest of an automation's schedules, since each counts from the same last run; None for one no schedule starts, that is not active or cannot run, or that is running, which a schedule waits for.
pub fn schedule_of(automation: &Automation, runs: &[Run], at: u64) -> Option<Schedule> {
    let is_running = runs
        .iter()
        .any(|run| run.automation == automation.name && run.outcome == Outcome::Running);
    if is_running {
        return None;
    }
    let every = triggers_in(std::slice::from_ref(automation))
        .filter_map(|(_, _, trigger)| match trigger {
            Trigger::Every(every) => Some(*every),
            _ => None,
        })
        .min()?;
    Some(Schedule {
        next_due_at: due_at(&automation.name, every, runs, at).max(at),
        every_ms: wait_of(every),
    })
}
