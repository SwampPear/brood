//! A project's agents, each a markdown file in its agents folder that says which terminal agent runs it, what that is told and what on GitHub starts it, and the runs brood has made of them.

mod file;
mod log;
mod runner;
mod triggers;

pub use file::{list, parse, read, Agent, AGENTS_FOLDER};
pub use log::{Outcome, Run};
pub use runner::{command_for, Cause, HandOff, Handoff, Limits, Runner, NOTE_BYTES};
pub use triggers::{TriggerHooks, Triggers};
