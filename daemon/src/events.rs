//! What the daemon tells every page: one feed, whoever publishes to it.

use serde::Serialize;
use tokio::sync::{broadcast, watch};

const QUEUE: usize = 64;

/// What a page is told. It carries no paths: the page reads what changed whole.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(tag = "type", rename_all = "lowercase")]
pub enum Event {
    /// A root's files changed.
    Tree { root: String },
    /// A shell opened, ended, or is doing something else.
    Terminals,
    /// An agent's file changed, or a run of one started, ended, or is stuck.
    Agents,
    /// An automation's file changed, or a run of one moved on.
    Automations,
    /// A question to the person was asked, answered or dismissed.
    Inbox,
    /// Anything may have changed: read everything again.
    Resync,
}

pub struct Events {
    feed: broadcast::Sender<Event>,
    closing: watch::Sender<bool>,
}

impl Default for Events {
    fn default() -> Self {
        Events::new()
    }
}

impl Events {
    pub fn new() -> Events {
        Events {
            feed: broadcast::channel(QUEUE).0,
            closing: watch::channel(false).0,
        }
    }

    pub fn publish(&self, event: Event) {
        let _ = self.feed.send(event); // Refused only when no page is listening.
    }

    /// A page's feed of events. One too far behind to take another is told to read everything, since the event it missed may be one nothing says again.
    pub fn subscribe(&self) -> broadcast::Receiver<Event> {
        self.feed.subscribe()
    }

    /// Resolves once the feed is closed, so a page's connection can end rather than hold the daemon open.
    pub fn closed(&self) -> watch::Receiver<bool> {
        self.closing.subscribe()
    }

    pub fn close(&self) {
        self.closing.send_replace(true);
    }
}
