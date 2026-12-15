//! Login shells in ptys that outlive the pages watching them, and the agents one can open as.

mod agent;
mod ansi;
mod backlog;
mod shell;
mod shells;
mod spawn;

pub use agent::*;
pub use ansi::{is_terminal_report, Attention};
pub use shell::{Attached, Departure, State};
pub use shells::{Listed, Shells};
pub use spawn::{Opening, Size};
