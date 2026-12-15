//! Tells the page when a root's files change, so it reads them again.

mod watcher;

pub use watcher::{Event, Watcher};
