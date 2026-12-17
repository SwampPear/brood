//! A project's agents, each a markdown file in its agents folder that says which terminal agent runs it, or that the decision model answers it, and what that is told, and the runs brood has made of them.

mod file;
mod log;
mod runner;

pub use file::{list, parse, read, Agent, AGENTS_FOLDER};
pub use log::{Outcome, Run};
pub use runner::{command_for, Cause, HandOff, Handoff, Limits, Runner, NOTE_BYTES};
