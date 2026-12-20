use super::decide::{decisions_of, Decision};
use super::file::{read, Kind, Node, Trigger};
use super::graph::{outcome_of, settle, Chosen, Start, StepOutcome, StepRun};
use super::log::{self, Run};
use crate::agent::{self, Cause, Outcome};
use crate::events::{Event, Events};
use crate::models::Models;
use crate::terminal::Shells;
use crate::utils::blocking::blocking;
use crate::utils::error::{Error, Result};
use crate::utils::time::now;
use std::collections::BTreeMap;
use std::path::Path;
use std::sync::{Arc, Mutex};
use tokio::sync::{oneshot, Notify};
use tokio::task::{AbortHandle, JoinSet};
use uuid::Uuid;

/// Runs a project's agent, and answers what will say how its run ended.
pub type StartAgent = Arc<
    dyn Fn(&str, &str, &Cause) -> Result<(agent::Run, oneshot::Receiver<agent::Run>)> + Send + Sync,
>;

/// The one trigger that starts a run, and what it saw.
#[derive(Debug, Clone)]
pub struct Firing {
    pub trigger: String,
    pub subject: Option<String>, // What the steps after the trigger are told: what was opened on GitHub, or what an automation that runs this one handed its step.
    pub started_by: Option<String>, // What was opened on GitHub, or the step of the automation that runs this one.
}

/// How a step that was started came out.
enum Done {
    Agent(Option<agent::Run>), // None for one nobody will say the end of.
    Decision(Result<Vec<Chosen>>),
    Automation { output: String, ended: Option<Run> }, // As with an agent's; `output` names the node what it hands back comes out of.
}

/// A run's nodes, and what its agents were as it started.
struct Plan {
    nodes: Vec<Node>,
    decisions: Vec<Decision>,
}

struct Going {
    project: String,
    run: Run,
    stop: Arc<Notify>,
    ended: Option<oneshot::Sender<Run>>, // Told how it ended, for the step of another automation that runs it.
}

/// Runs automations, each on a task of its own that starts its steps and waits for them, and logs how each run went.
pub struct Runner {
    agents: Arc<agent::Runner>,
    shells: Arc<Shells>,
    models: Arc<Models>,
    events: Arc<Events>,
    going: Mutex<BTreeMap<String, Going>>, // By the run's id, and held while the log is written, so a project being deleted is not written to.
}

/// Where a node stands as a run starts: a trigger has fired or is skipped, and a step waits.
fn first_step(node: &Node, fired: Option<&Firing>, at: u64) -> StepRun {
    if !matches!(node.kind, Kind::Trigger(_)) {
        return StepRun::new(&node.name, StepOutcome::Pending);
    }
    if fired.is_some_and(|fired| fired.trigger != node.name) {
        return StepRun::new(&node.name, StepOutcome::Skipped);
    }
    StepRun {
        started_at: Some(at),
        ended_at: Some(at),
        note: fired.and_then(|fired| fired.subject.clone()),
        ..StepRun::new(&node.name, StepOutcome::Ran(Outcome::Ended))
    }
}

fn change_step(run: &mut Run, name: &str, change: impl FnOnce(&mut StepRun)) {
    if let Some(step) = run.steps.iter_mut().find(|step| step.node == name) {
        change(step);
    }
}

fn fail(step: &mut StepRun, outcome: Outcome, error: Option<String>) {
    step.ended_at = Some(now());
    step.outcome = StepOutcome::Ran(outcome);
    step.error = error;
}

fn finish(step: &mut StepRun, done: Done) {
    match done {
        Done::Agent(None) => fail(step, Outcome::Interrupted, None),
        Done::Agent(Some(ended)) => {
            step.ended_at = ended.ended_at;
            step.outcome = StepOutcome::Ran(ended.outcome);
            step.error = ended.error;
            step.note = ended.note;
        }
        Done::Decision(Err(refusal)) => fail(step, Outcome::Failed, Some(refusal.to_string())),
        Done::Decision(Ok(chose)) => {
            step.ended_at = Some(now());
            step.outcome = StepOutcome::Ran(Outcome::Ended);
            step.chose = Some(chose);
        }
        Done::Automation { ended: None, .. } => fail(step, Outcome::Interrupted, None),
        Done::Automation {
            output,
            ended: Some(ended),
        } => {
            let out = ended.steps.iter().find(|one| one.node == output);
            let is_out = out.is_some_and(|out| out.outcome == StepOutcome::Ran(Outcome::Ended));
            step.ended_at = ended.ended_at;
            step.outcome = StepOutcome::Ran(ended.outcome);
            step.error = ended.steps.iter().find_map(|one| one.error.clone());
            if ended.outcome == Outcome::Ended && !is_out {
                step.outcome = StepOutcome::Ran(Outcome::Failed);
                step.error = Some(format!(
                    "{} ended without reaching its output.",
                    ended.automation
                ));
            }
            step.note = out.and_then(|out| out.note.clone());
        }
    }
}

/// What a step that runs an automation hands it: the notes handed to the step.
fn handed_on(cause: &Cause) -> Option<String> {
    let notes: Vec<&str> = cause.handoffs.iter().map(|one| one.note.as_str()).collect();
    (!notes.is_empty()).then(|| notes.join("\n\n"))
}

impl Runner {
    pub fn new(
        agents: Arc<agent::Runner>,
        shells: Arc<Shells>,
        models: Arc<Models>,
        events: Arc<Events>,
    ) -> Arc<Runner> {
        Arc::new(Runner {
            agents,
            shells,
            models,
            events,
            going: Mutex::new(BTreeMap::new()),
        })
    }

    /// A project's runs, newest first.
    pub fn runs(&self, project: &str) -> Result<Vec<Run>> {
        let going = self.going.lock().unwrap();
        let is_left = |run: &Run| run.outcome == Outcome::Running && !going.contains_key(&run.id);
        Ok(log::read(Path::new(project))?
            .into_iter()
            .map(|run| {
                if is_left(&run) {
                    run.interrupted()
                } else {
                    run
                }
            })
            .collect())
    }

    /// Runs an automation now from the trigger that fired, or from all of them when somebody runs it by hand. What was opened on GitHub does not come round again, so it is refused as taken while the first agent it would run is busy, rather than started to fail.
    pub fn run(
        self: &Arc<Self>,
        project: &str,
        name: &str,
        fired: Option<Firing>,
        start_agent: StartAgent,
    ) -> Result<Run> {
        self.begin(project, name, fired, None, start_agent)
    }

    /// Starts a run; `ended` is told how it ended, and is held before the run can end, so a run that ends at once still tells it.
    fn begin(
        self: &Arc<Self>,
        project: &str,
        name: &str,
        fired: Option<Firing>,
        ended: Option<oneshot::Sender<Run>>,
        start_agent: StartAgent,
    ) -> Result<Run> {
        let automation = read(Path::new(project), name)?;
        if let Some(problem) = automation.problem {
            return Err(Error::Invalid(problem));
        }
        let decisions = decisions_of(name, &automation.nodes, &agent::list(Path::new(project))?);
        if let Some(Firing {
            trigger,
            subject: Some(_),
            ..
        }) = &fired
        {
            for node in &automation.nodes {
                let Kind::Agent(agent) = &node.kind else {
                    continue;
                };
                if node.after.contains(trigger) && self.agents.is_running(project, agent) {
                    return Err(Error::Taken(format!("{agent} is already running.")));
                }
            }
        }
        let started_at = now();
        let steps = automation.nodes.iter();
        let run = Run {
            automation: name.to_owned(),
            id: format!("automation-{}", Uuid::new_v4()),
            started_at,
            ended_at: None,
            outcome: Outcome::Running,
            steps: steps
                .map(|node| first_step(node, fired.as_ref(), started_at))
                .collect(),
            started_by: fired.and_then(|fired| fired.started_by),
        };
        let stop = Arc::new(Notify::new());
        {
            let mut going = self.going.lock().unwrap();
            if going
                .values()
                .any(|one| one.project == project && one.run.automation == name)
            {
                return Err(Error::Taken(format!("{name} is already running.")));
            }
            log::write(Path::new(project), &run)?;
            going.insert(
                run.id.clone(),
                Going {
                    project: project.to_owned(),
                    run: run.clone(),
                    stop: stop.clone(),
                    ended,
                },
            );
        }
        self.events.publish(Event::Automations);
        let id = run.id.clone();
        let plan = Plan {
            nodes: automation.nodes,
            decisions,
        };
        tokio::spawn(self.clone().follow(id, plan, stop, start_agent));
        Ok(run)
    }

    /// Runs an automation as a step of another, from its input, and answers its output's name and what will say how its run ended.
    fn run_nested(
        self: &Arc<Self>,
        project: &str,
        name: &str,
        cause: &Cause,
        start_agent: StartAgent,
    ) -> Result<(String, oneshot::Receiver<Run>)> {
        let automation = read(Path::new(project), name)?;
        let named = |kind: Kind| {
            let node = automation.nodes.iter().find(|node| node.kind == kind);
            node.map(|node| node.name.clone()).ok_or_else(|| {
                Error::Invalid(format!(
                    "{name} has no input and output to run as a step by."
                ))
            })
        };
        let (input, output) = (named(Kind::Trigger(Trigger::Input))?, named(Kind::Output)?);
        let fired = Firing {
            trigger: input,
            subject: handed_on(cause),
            started_by: cause.started_by.clone(),
        };
        let (tell, ended) = oneshot::channel();
        self.begin(project, name, Some(fired), Some(tell), start_agent)?;
        Ok((output, ended))
    }

    /// Ends a run: its steps not started are skipped, and the shells of those going are ended.
    pub fn stop(&self, project: &str, name: &str) -> Result<()> {
        let going = self.going.lock().unwrap();
        let one = going
            .values()
            .find(|one| one.project == project && one.run.automation == name)
            .ok_or_else(|| Error::NotFound(format!("{name} is not running.")))?;
        one.stop.notify_one();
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

    async fn follow(
        self: Arc<Self>,
        id: String,
        plan: Plan,
        stop: Arc<Notify>,
        start_agent: StartAgent,
    ) {
        let mut going: JoinSet<(String, Done)> = JoinSet::new();
        let mut asking = vec![];
        let closing = self.events.closed();
        while let Some(ready) = self.advance(&id, &plan.nodes) {
            if *closing.borrow() {
                return; // So no shell opens after the rest are closed.
            }
            let has_started = !ready.is_empty();
            for start in ready {
                let decision = plan.decisions.iter().find(|one| one.step == start.step);
                if let Some(decision) = decision.cloned() {
                    let models = self.models.clone();
                    asking.push(going.spawn(async move {
                        let chose = decision.decide(&models, &start.cause.handoffs).await;
                        (start.step, Done::Decision(chose))
                    }));
                    continue;
                }
                if let Kind::Automation(nested) = &start.runs {
                    let Some(ended) = self.start_nested(&id, &start, nested, &start_agent).await
                    else {
                        continue;
                    };
                    let (output, ended) = ended;
                    going.spawn(async move {
                        let ended = ended.await.ok();
                        (start.step, Done::Automation { output, ended })
                    });
                    continue;
                }
                let Some(ended) = self.start(&id, &start, &start_agent).await else {
                    continue;
                };
                going.spawn(async move { (start.step, Done::Agent(ended.await.ok())) });
            }
            if has_started {
                continue; // One that could not start settles those after it.
            }
            tokio::select! {
                biased;
                _ = stop.notified() => {
                    asking.iter().for_each(AbortHandle::abort);
                    self.end_steps(&id, &plan);
                }
                Some(joined) = going.join_next() => {
                    let Ok((step, done)) = joined else {
                        continue; // A decision dropped, which the stop has ended.
                    };
                    self.change(&id, |run| {
                        change_step(run, &step, |step| {
                            if !step.is_over() {
                                finish(step, done);
                            }
                        });
                    });
                }
            }
        }
    }

    /// Settles a run and answers the steps made ready, or None once the run is over.
    fn advance(&self, id: &str, nodes: &[Node]) -> Option<Vec<Start>> {
        let mut ready = None;
        self.change(id, |run| {
            let starts = settle(&run.automation, nodes, &mut run.steps);
            if run.steps.iter().all(StepRun::is_over) {
                run.ended_at = Some(now());
                run.outcome = outcome_of(&run.steps);
            } else {
                ready = Some(starts);
            }
        });
        ready
    }

    /// Starts the automation a step runs. One that cannot start fails its step.
    async fn start_nested(
        self: &Arc<Self>,
        id: &str,
        start: &Start,
        nested: &str,
        start_agent: &StartAgent,
    ) -> Option<(String, oneshot::Receiver<Run>)> {
        let project = self.going.lock().unwrap().get(id)?.project.clone();
        let (this, nested, cause, start_agent) = (
            self.clone(),
            nested.to_owned(),
            start.cause.clone(),
            start_agent.clone(),
        );
        let started =
            blocking(move || this.run_nested(&project, &nested, &cause, start_agent)).await;
        let mut going = None;
        self.change(id, |run| {
            change_step(run, &start.step, |step| match started {
                Ok(ended) => going = Some(ended),
                Err(refusal) => fail(step, Outcome::Failed, Some(refusal.to_string())),
            });
        });
        going
    }

    /// Starts a step's agent. One that cannot start fails its step.
    async fn start(
        &self,
        id: &str,
        start: &Start,
        start_agent: &StartAgent,
    ) -> Option<oneshot::Receiver<agent::Run>> {
        let project = self.going.lock().unwrap().get(id)?.project.clone();
        let Kind::Agent(agent) = &start.runs else {
            return None;
        };
        let (agent, cause, start_agent) = (agent.clone(), start.cause.clone(), start_agent.clone());
        let started = blocking(move || start_agent(&project, &agent, &cause)).await;
        let mut going = None;
        self.change(id, |run| {
            change_step(run, &start.step, |step| match started {
                Ok((run, ended)) => {
                    step.session = Some(run.session);
                    going = Some(ended);
                }
                Err(refusal) => fail(step, Outcome::Failed, Some(refusal.to_string())),
            });
        });
        going
    }

    fn end_steps(&self, id: &str, plan: &Plan) {
        let mut sessions = vec![];
        let mut nested = vec![];
        let nested_of = |step: &StepRun| {
            plan.nodes.iter().find_map(|node| match &node.kind {
                Kind::Automation(name) if node.name == step.node => Some(name.clone()),
                _ => None,
            })
        };
        self.change(id, |run| {
            for step in &mut run.steps {
                match step.outcome {
                    StepOutcome::Pending => step.outcome = StepOutcome::Skipped,
                    StepOutcome::Ran(Outcome::Running)
                        if plan.decisions.iter().any(|one| one.step == step.node) =>
                    {
                        let why = "It was stopped before the decision model answered.";
                        fail(step, Outcome::Interrupted, Some(why.into()));
                    }
                    StepOutcome::Ran(Outcome::Running) => {
                        sessions.extend(step.session.clone());
                        nested.extend(nested_of(step));
                    }
                    _ => {}
                }
            }
        });
        let project = self
            .going
            .lock()
            .unwrap()
            .get(id)
            .map(|one| one.project.clone());
        for name in nested {
            // One that ended as it was stopped has nothing left to stop.
            let _ = project.as_ref().map(|project| self.stop(project, &name));
        }
        for session in sessions {
            let shells = self.shells.clone();
            // Off this thread, since a shell that ignores the hang-up is given a moment before it is killed.
            tokio::task::spawn_blocking(move || shells.finish(&session));
        }
    }

    /// Changes a run still going, logs it, and lets it go once it is over.
    fn change(&self, id: &str, work: impl FnOnce(&mut Run)) {
        let mut going = self.going.lock().unwrap();
        let Some(one) = going.get_mut(id) else {
            return;
        };
        let before = one.run.clone();
        work(&mut one.run);
        if one.run == before {
            return;
        }
        if let Err(failure) = log::write(Path::new(&one.project), &one.run) {
            eprintln!("daemon: the run {id} was not logged: {failure}");
        }
        if one.run.outcome != Outcome::Running {
            if let Some(tell) = one.ended.take() {
                let _ = tell.send(one.run.clone()); // A run that ran it and was dropped is not waiting.
            }
            going.remove(id);
        }
        self.events.publish(Event::Automations);
    }
}
