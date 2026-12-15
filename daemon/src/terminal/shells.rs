use super::shell::{Attached, Departure, Shell, State};
use super::spawn::{Opening, Size};
use crate::events::{Event, Events};
use crate::utils::error::{Error, Result};
use serde::Serialize;
use std::collections::BTreeMap;
use std::io::Read;
use std::path::Path;
use std::sync::{Arc, Mutex, Weak};
use std::time::{Duration, Instant};
use tokio::sync::oneshot;

/// Long enough to survive a laptop shut overnight.
const DETACHED_FOR: Duration = Duration::from_secs(24 * 60 * 60);

const TEND_EVERY: Duration = Duration::from_millis(100);

/// A running shell, as a page is told of it.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Listed {
    pub session: String,
    pub project: String,
    pub agent: Option<String>,
    pub state: State,
}

/// The shells the daemon is running, which outlive the pages watching them: a shell ends when it exits, when it, its project or its worktree is ended, when the daemon stops, or when nobody has come back for it in a day.
pub struct Shells {
    events: Arc<Events>,
    held: Mutex<BTreeMap<String, Arc<Shell>>>,
}

fn tend(shells: Weak<Shells>) {
    loop {
        std::thread::sleep(TEND_EVERY);
        let Some(shells) = shells.upgrade() else {
            return;
        };
        let now = Instant::now();
        let mut changed = false;
        for shell in shells.all() {
            changed |= shell.judge(now);
            shell.type_what_waits(now);
        }
        if changed {
            shells.events.publish(Event::Terminals);
        }
        shells.reap(DETACHED_FOR);
    }
}

impl Shells {
    pub fn new(events: Arc<Events>) -> Arc<Shells> {
        let shells = Arc::new(Shells {
            events,
            held: Mutex::new(BTreeMap::new()),
        });
        let tended = Arc::downgrade(&shells);
        std::thread::spawn(move || tend(tended));
        shells
    }

    fn all(&self) -> Vec<Arc<Shell>> {
        self.held.lock().unwrap().values().cloned().collect()
    }

    fn held(&self, session: &str) -> Option<Arc<Shell>> {
        self.held.lock().unwrap().get(session).cloned()
    }

    /// Takes a shell off the list and says so, unless it is off it already or another has taken its name since.
    fn forget(&self, shell: &Arc<Shell>) -> bool {
        let mut held = self.held.lock().unwrap();
        if !held
            .get(&shell.session)
            .is_some_and(|one| Arc::ptr_eq(one, shell))
        {
            return false;
        }
        held.remove(&shell.session);
        self.events.publish(Event::Terminals);
        true
    }

    /// The watcher is let go before the shell is killed, so it is not told of an exit.
    fn end(&self, shell: &Arc<Shell>, why: Departure) -> bool {
        if !self.forget(shell) {
            return false;
        }
        shell.let_go(why);
        shell.kill();
        true
    }

    fn end_all(&self, shells: Vec<Arc<Shell>>, why: Departure) {
        // Side by side, since a shell that ignores the hang-up is given a moment before it is killed.
        std::thread::scope(|scope| {
            for shell in &shells {
                scope.spawn(move || self.end(shell, why));
            }
        });
    }

    fn follow(self: &Arc<Self>, shell: Arc<Shell>, reader: Box<dyn Read + Send>) {
        let shells = Arc::downgrade(self);
        std::thread::spawn(move || {
            let code = shell.read_to_end(reader);
            if let Some(shells) = shells.upgrade() {
                shells.forget(&shell);
            }
            shell.let_go(Departure::Exited(code));
        });
    }

    /// The project a running shell is in.
    pub fn project_of(&self, session: &str) -> Option<String> {
        self.held(session).map(|shell| shell.project())
    }

    pub fn holds(&self, session: &str) -> bool {
        self.held(session).is_some()
    }

    /// Hands the caller the shell that session names, or opens a new one when there is none; `opening` may be left out only for a shell that is running.
    pub fn attach(
        self: &Arc<Self>,
        session: &str,
        size: Size,
        opening: Option<Opening>,
    ) -> Result<Attached> {
        let mut held = self.held.lock().unwrap();
        if let Some(shell) = held.get(session) {
            return Ok(shell.attach(true));
        }
        let opening = opening.ok_or_else(|| Error::NotFound("This shell has ended.".into()))?;
        let (shell, reader) = Shell::open(session, opening, size)?;
        let shell = Arc::new(shell);
        held.insert(session.to_owned(), shell.clone());
        let attached = shell.attach(false);
        self.follow(shell, reader);
        self.events.publish(Event::Terminals);
        Ok(attached)
    }

    /// Opens a shell no page asked for, and answers what will say how it ended.
    pub fn start(
        self: &Arc<Self>,
        session: &str,
        opening: Opening,
    ) -> Result<oneshot::Receiver<Departure>> {
        let mut held = self.held.lock().unwrap();
        if held.contains_key(session) {
            return Err(Error::Taken(format!("{session} is already running.")));
        }
        let (shell, reader) = Shell::open(session, opening, Size::default())?;
        let shell = Arc::new(shell);
        let ended = shell.follow_end();
        held.insert(session.to_owned(), shell.clone());
        self.follow(shell, reader);
        self.events.publish(Event::Terminals);
        Ok(ended)
    }

    pub fn detach(&self, session: &str, watcher: u64) {
        if let Some(shell) = self.held(session) {
            shell.detach(watcher);
        }
    }

    /// Types into a shell, and waits for as long as its program does not read.
    pub fn write(&self, session: &str, data: &str) {
        if let Some(shell) = self.held(session) {
            shell.write(data);
        }
    }

    pub fn resize(&self, session: &str, size: Size) {
        if let Some(shell) = self.held(session) {
            shell.resize(size);
        }
    }

    /// Has a line typed into the shell's agent when it will not interrupt, and only if `still_wanted` says so as it goes.
    pub fn nudge(&self, session: &str, line: &str, still_wanted: Box<dyn Fn() -> bool + Send>) {
        if let Some(shell) = self.held(session) {
            shell.nudge(line, still_wanted);
        }
    }

    /// What a shell is doing, or None once it has ended.
    pub fn state(&self, session: &str) -> Option<State> {
        self.held(session).map(|shell| shell.state())
    }

    pub fn list(&self) -> Vec<Listed> {
        self.all()
            .iter()
            .map(|shell| Listed {
                session: shell.session.clone(),
                project: shell.project(),
                agent: shell.agent.clone(),
                state: shell.state(),
            })
            .collect()
    }

    /// Ends a shell somebody is done with, and answers whether there was one: it may have exited a moment before.
    pub fn finish(&self, session: &str) -> bool {
        self.held(session)
            .is_some_and(|shell| self.end(&shell, Departure::Ended))
    }

    pub fn finish_project(&self, project: &str) {
        let mut shells = self.all();
        shells.retain(|shell| shell.project() == project);
        self.end_all(shells, Departure::Ended);
    }

    /// Ends every shell opened in a folder that is gone.
    pub fn finish_in(&self, dir: &Path) {
        let mut shells = self.all();
        shells.retain(|shell| shell.was_opened_in(dir));
        self.end_all(shells, Departure::Ended);
    }

    pub fn project_moved(&self, from: &str, to: &str) {
        for shell in self.all() {
            if shell.project() == from {
                shell.moved_to(to);
            }
        }
    }

    /// Ends every shell that has been without a watcher for this long.
    pub fn reap(&self, detached_for: Duration) {
        let mut shells = self.all();
        shells.retain(|shell| shell.left_for(detached_for));
        self.end_all(shells, Departure::Ended);
    }

    /// Ends every shell because the daemon is stopping, so each page comes back to the next one.
    pub fn close(&self) {
        self.end_all(self.all(), Departure::Stopping);
    }
}
