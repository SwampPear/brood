use super::file::{read, Agent};
use super::log::{self, Outcome, Run};
use crate::events::{Event, Events};
use crate::inbox::Inbox;
use crate::terminal::{Departure, Opening, Shells, State};
use crate::utils::error::{Error, Result};
use crate::utils::time::now;
use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;
use std::path::Path;
use std::sync::{Arc, Mutex};
use std::time::Duration;
use tokio::sync::oneshot;
use tokio::time::Instant;
use uuid::Uuid;

/// The most bytes a hand-off's note holds: more belongs in a file that it names.
pub const NOTE_BYTES: usize = 8 * 1024;

const TEND_EVERY: Duration = Duration::from_millis(250);

#[derive(Debug, Clone, Copy)]
pub struct Limits {
    pub time: Duration,
    pub idle: Duration, // How long an agent that has worked may sit idle: an interactive one waits for more rather than exiting.
    pub start: Duration, // How long an agent has to start working before its run is taken to be stuck, as at a login or a question about trust.
}

impl Default for Limits {
    fn default() -> Limits {
        Limits {
            time: Duration::from_secs(60 * 60),
            idle: Duration::from_secs(5 * 60),
            start: Duration::from_secs(60),
        }
    }
}

/// What a run's agent says as it ends the run.
#[derive(Debug, Clone)]
pub struct HandOff {
    pub note: String,
    pub failed: bool,
}

/// What a step of an automation handed off to those after it.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Handoff {
    pub step: String,
    pub note: String,
}

/// Why an agent is run; the default is a run by hand.
#[derive(Debug, Clone, Default)]
pub struct Cause {
    pub started_by: Option<String>,
    pub handoffs: Vec<Handoff>,
}

struct Going {
    project: String,
    run: Run,
    ended: oneshot::Sender<Run>,
    handed_off: Option<HandOff>,
    timed_out: bool,
    stuck: bool,
}

/// Runs agents in shells no page asked for, and logs how each run went.
pub struct Runner {
    shells: Arc<Shells>,
    inbox: Arc<Inbox>,
    events: Arc<Events>,
    limits: Limits,
    going: Mutex<BTreeMap<String, Going>>, // By session, and held while the log is written, so a project being deleted is not written to.
}

/// How long a run has been going and idle, not counting while it waits on the person's answer.
struct Clocks {
    last: Instant,
    going: Duration,
    idle: Duration,
    worked: bool,
}

impl Clocks {
    fn tick(&mut self, now: Instant, state: State, asking: bool) {
        let passed = now - self.last;
        self.last = now;
        self.worked |= state == State::Working;
        if !asking {
            self.going += passed;
        }
        if self.worked && state == State::Idle && !asking {
            self.idle += passed;
        } else {
            self.idle = Duration::ZERO;
        }
    }
}

/// The end of an agent's task, which says what started its run and what it was handed, or None for a run by hand.
fn told_of(cause: &Cause) -> Option<String> {
    let started_by = cause.started_by.as_ref()?;
    let mut told = format!("## What started this run\n\n{started_by}");
    for Handoff { step, note } in &cause.handoffs {
        told += &format!("\n\n### What {step} handed off\n\n{note}");
    }
    Some(told)
}

fn finished(going: &Going, why: Departure) -> Run {
    let mut run = going.run.clone();
    run.ended_at = Some(now());
    run.outcome = Outcome::Ended;
    run.note = going.handed_off.as_ref().map(|said| said.note.clone());
    match (&going.handed_off, why) {
        (Some(said), _) if said.failed => {
            run.outcome = Outcome::Failed;
            run.error = Some("Its agent said it could not do the work.".into());
        }
        (Some(_), _) => {}
        _ if going.timed_out => run.outcome = Outcome::TimedOut,
        (None, Departure::Stopping) => run.outcome = Outcome::Interrupted,
        (None, Departure::Exited(code)) if code != 0 => {
            run.outcome = Outcome::Failed;
            run.error = Some(format!("The agent exited with status {code}."));
        }
        _ => {}
    }
    run
}

/// An agent's line with its model and its task, which ends with what started the run: each where the line names its variable, else put after it as every terminal agent takes it. Muse's first message is its brief, so its task goes after that. The shell exits with the agent, and with its status.
pub fn command_for(
    line: &str,
    agent: &Agent,
    cause: &Cause,
    env: &mut BTreeMap<String, String>,
) -> String {
    let mut line = line.to_owned();
    let mut task = agent.instructions.clone();
    if let Some(told) = told_of(cause) {
        task += &format!("\n\n{told}");
    }
    if let Some(model) = &agent.model {
        env.insert("BROOD_MODEL".into(), model.clone());
        if !line.contains("BROOD_MODEL") {
            line += r#" --model "$BROOD_MODEL""#;
        }
    }
    env.insert("BROOD_TASK".into(), task.clone());
    if !line.contains("BROOD_TASK") {
        match env.get_mut("BROOD_BRIEF_MUSE") {
            Some(brief) if line.contains("BROOD_BRIEF_MUSE") => {
                *brief += &format!("\n\n## Your task\n\n{task}");
            }
            // Behind --, so a task that starts with a dash is not taken for an option.
            _ => line += r#" -- "$BROOD_TASK""#,
        }
    }
    line + "; exit"
}

impl Runner {
    pub fn new(
        shells: Arc<Shells>,
        inbox: Arc<Inbox>,
        events: Arc<Events>,
        limits: Limits,
    ) -> Arc<Runner> {
        Arc::new(Runner {
            shells,
            inbox,
            events,
            limits,
            going: Mutex::new(BTreeMap::new()),
        })
    }

    /// A project's runs, newest first.
    pub fn runs(&self, project: &str) -> Result<Vec<Run>> {
        let going = self.going.lock().unwrap();
        let mut runs = log::read(Path::new(project))?;
        for run in &mut runs {
            if run.outcome == Outcome::Running && !going.contains_key(&run.session) {
                run.outcome = Outcome::Interrupted;
            }
        }
        Ok(runs)
    }

    pub fn is_running(&self, project: &str, agent: &str) -> bool {
        let going = self.going.lock().unwrap();
        going
            .values()
            .any(|one| one.project == project && one.run.agent == agent)
    }

    /// The agent a session is a run of, if it is one.
    pub fn agent_of(&self, session: &str) -> Option<String> {
        let going = self.going.lock().unwrap();
        going.get(session).map(|one| one.run.agent.clone())
    }

    /// The project's runs that need somebody to look at their terminal, oldest first.
    pub fn stuck(&self, project: &str) -> Vec<Run> {
        let going = self.going.lock().unwrap();
        let mut runs: Vec<Run> = going
            .values()
            .filter(|one| one.project == project && one.stuck)
            .map(|one| one.run.clone())
            .collect();
        runs.sort_by_key(|run| run.started_at);
        runs
    }

    /// Runs an agent now, in the shell `opening_for` describes for its session, and answers what will say how the run ended. One that cannot start is logged as well as refused.
    pub fn run(
        self: &Arc<Self>,
        project: &str,
        name: &str,
        started_by: Option<String>,
        opening_for: impl FnOnce(&Agent, &str) -> Result<Opening>,
    ) -> Result<(Run, oneshot::Receiver<Run>)> {
        let agent = read(Path::new(project), name)?;
        if let Some(refusal) = agent.refusal() {
            return Err(Error::Invalid(refusal));
        }
        if agent.is_decision {
            return Err(Error::Invalid(format!("{name} is a decision, which runs only as a step of an automation, where it chooses among the steps after it.")));
        }
        let session = format!("agent-{}", Uuid::new_v4());
        let run = Run {
            agent: agent.name.clone(),
            session: session.clone(),
            terminal_agent: agent.terminal_agent.clone(),
            model: agent.model.clone(),
            started_at: now(),
            ended_at: None,
            outcome: Outcome::Running,
            error: None,
            note: None,
            started_by,
        };
        let (sender, receiver) = oneshot::channel();
        {
            let mut going = self.going.lock().unwrap();
            if going
                .values()
                .any(|one| one.project == project && one.run.agent == name)
            {
                return Err(Error::Taken(format!("{name} is already running.")));
            }
            log::write(Path::new(project), &run)?;
            going.insert(
                session.clone(),
                Going {
                    project: project.to_owned(),
                    run: run.clone(),
                    ended: sender,
                    handed_off: None,
                    timed_out: false,
                    stuck: false,
                },
            );
        }
        self.events.publish(Event::Agents);
        let started =
            opening_for(&agent, &session).and_then(|opening| self.shells.start(&session, opening));
        match started {
            Ok(ended) => {
                tokio::spawn(self.clone().follow(session, ended));
                Ok((run, receiver))
            }
            Err(refusal) => {
                self.end(&session, |going| Run {
                    ended_at: Some(now()),
                    outcome: Outcome::Failed,
                    error: Some(refusal.to_string()),
                    ..going.run.clone()
                });
                Err(refusal)
            }
        }
    }

    /// Ends a run on its agent's word. The shell is ended a moment later, so the agent hears that this was taken.
    pub fn hand_off(&self, session: &str, said: HandOff) -> Result<()> {
        let note = said.note.trim();
        if note.is_empty() {
            return Err(Error::Invalid(
                "Say in note what you did and what whoever comes next needs.".into(),
            ));
        }
        if note.len() > NOTE_BYTES {
            return Err(Error::Invalid(format!("A note is at most {NOTE_BYTES} bytes and this one is {}: write the rest to a file and name it in the note.", note.len())));
        }
        let mut going = self.going.lock().unwrap();
        let one = going.get_mut(session).ok_or_else(|| {
            Error::NotFound("No agent's run started you, so there is nothing to hand off.".into())
        })?;
        if one.handed_off.is_some() {
            return Err(Error::Taken(
                "You have handed off already, and brood is closing this terminal.".into(),
            ));
        }
        one.handed_off = Some(HandOff {
            note: note.to_owned(),
            failed: said.failed,
        });
        Ok(())
    }

    pub fn project_moved(&self, from: &str, to: &str) {
        for one in self.going.lock().unwrap().values_mut() {
            if one.project == from {
                one.project = to.to_owned();
            }
        }
    }

    /// Lets a project's runs go unlogged, since its folder is being deleted.
    pub fn forget_project(&self, project: &str) {
        self.going
            .lock()
            .unwrap()
            .retain(|_, one| one.project != project);
    }

    async fn follow(self: Arc<Self>, session: String, mut ended: oneshot::Receiver<Departure>) {
        let mut clocks = Clocks {
            last: Instant::now(),
            going: Duration::ZERO,
            idle: Duration::ZERO,
            worked: false,
        };
        let mut ending = false;
        let why = loop {
            tokio::select! {
                why = &mut ended => break why.unwrap_or(Departure::Ended),
                _ = tokio::time::sleep(TEND_EVERY) => {}
            }
            if !ending && self.is_over(&session, &mut clocks) {
                ending = true;
                let (shells, session) = (self.shells.clone(), session.clone());
                // Off this thread, since a shell that ignores the hang-up is given a moment before it is killed.
                tokio::task::spawn_blocking(move || shells.finish(&session));
            }
        };
        self.end(&session, |going| finished(going, why));
    }

    /// Moves a run's clocks on, and answers whether it has to end.
    fn is_over(&self, session: &str, clocks: &mut Clocks) -> bool {
        let Some(state) = self.shells.state(session) else {
            return false;
        };
        let asking = self.inbox.is_asking(session);
        clocks.tick(Instant::now(), state, asking);
        let mut going = self.going.lock().unwrap();
        let Some(one) = going.get_mut(session) else {
            return false;
        };
        let never_started = !clocks.worked && clocks.going >= self.limits.start;
        let stuck = !asking && (state == State::Waiting || never_started);
        if std::mem::replace(&mut one.stuck, stuck) != stuck {
            self.events.publish(Event::Agents);
        }
        one.timed_out = clocks.going >= self.limits.time;
        one.handed_off.is_some() || one.timed_out || clocks.idle >= self.limits.idle
    }

    fn end(&self, session: &str, finish: impl FnOnce(&Going) -> Run) {
        let mut runs = self.going.lock().unwrap();
        let Some(going) = runs.remove(session) else {
            return;
        };
        let run = finish(&going);
        if let Err(failure) = log::write(Path::new(&going.project), &run) {
            eprintln!("daemon: the run {session} was not logged: {failure}");
        }
        self.events.publish(Event::Agents);
        let _ = going.ended.send(run); // Nobody waits for a run by hand.
    }
}
