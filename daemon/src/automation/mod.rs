//! A project's automations, each a markdown file in its automations folder whose frontmatter is a graph of triggers and the agents they run, the decisions that choose where a run goes on to, and the runs brood has made of them.

mod decide;
mod file;
mod graph;
mod log;
mod runner;
mod triggers;

pub use decide::{Decision, Runs, StepOption};
pub use file::{list, parse, read, Automation, Kind, Node, Trigger, AUTOMATIONS_FOLDER};
pub use graph::{settle, Chosen, StepOutcome, StepRun};
pub use log::Run;
pub use runner::{Firing, Runner, StartAgent};
pub use triggers::{schedule_of, Schedule, TriggerHooks, Triggers};
