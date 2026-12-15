use crate::file::{read_root, Entry};
use crate::project::{roots, Root, CONTEXT_FOLDER, PROJECT_ROOT, REPOS_FOLDER};
use crate::utils::error::{Error, Result};
use notify::{Event as Heard, EventKind, RecommendedWatcher, RecursiveMode, Watcher as _};
use serde::Serialize;
use std::collections::HashMap;
use std::path::{Component, Path};
use std::sync::mpsc::{channel, RecvTimeoutError, Sender};
use std::sync::Mutex;
use std::time::{Duration, Instant};
use tokio::sync::{broadcast, watch};

/// How long after the first change of a burst a root is read again. The wait does not start over with each change, so a steady stream still gets through.
const SETTLE: Duration = Duration::from_millis(100);
const QUEUE: usize = 64;

/// What the page is told. It carries no paths: the page reads a root whole.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(tag = "type", rename_all = "lowercase")]
pub enum Event {
    /// A root's files changed.
    Tree { root: String },
    /// Anything may have changed: read everything again.
    Resync,
}

/// Something the watch heard, as the settling thread takes it.
enum Heard_ {
    Changed(String),
    Everything,
}

/// The one watch on the open project; dropping it ends the settling thread with it.
struct Following {
    _watch: RecommendedWatcher,
}

pub struct Watcher {
    events: broadcast::Sender<Event>,
    closing: watch::Sender<bool>,
    following: Mutex<Option<Following>>,
}

impl Default for Watcher {
    fn default() -> Self {
        Watcher::new()
    }
}

impl Watcher {
    pub fn new() -> Watcher {
        Watcher {
            events: broadcast::channel(QUEUE).0,
            closing: watch::channel(false).0,
            following: Mutex::new(None),
        }
    }

    /// A page's feed of events. One too far behind to take another is told to read everything, since the event it missed may be one nothing says again.
    pub fn subscribe(&self) -> broadcast::Receiver<Event> {
        self.events.subscribe()
    }

    /// Resolves once the watcher is closed, so a page's feed can end rather than hold the daemon open.
    pub fn closed(&self) -> watch::Receiver<bool> {
        self.closing.subscribe()
    }

    pub fn close(&self) {
        self.closing.send_replace(true);
        *self.following.lock().unwrap() = None;
    }

    /// Watches this project folder instead of the one watched until now, or none, and tells the pages to read everything.
    pub fn follow(&self, project: Option<&Path>) -> Result<()> {
        let mut following = self.following.lock().unwrap();
        *following = None;
        if let Some(project) = project {
            *following = Some(self.watch(project)?);
        }
        let _ = self.events.send(Event::Resync);
        Ok(())
    }

    fn watch(&self, project: &Path) -> Result<Following> {
        // Heard paths are the real ones (/private/tmp for /tmp), so the roots are matched by theirs.
        let project = std::fs::canonicalize(project)?;
        let roots: Vec<Root> = roots(&project)?;
        let (sender, heard) = channel();
        let mut watch = notify::recommended_watcher(move |result: notify::Result<Heard>| {
            if let Ok(event) = result {
                tell(&sender, &project, &event);
            }
        })
        .map_err(into_error)?;
        watch
            .watch(
                roots.first().map_or(Path::new("."), |root| &root.dir),
                RecursiveMode::Recursive,
            )
            .map_err(into_error)?;
        let events = self.events.clone();
        std::thread::spawn(move || settle(roots, heard, events));
        Ok(Following { _watch: watch })
    }
}

fn into_error(e: notify::Error) -> Error {
    Error::Io(std::io::Error::other(e))
}

/// Says what a heard change is a change to: a root, or everything.
fn tell(sender: &Sender<Heard_>, project: &Path, event: &Heard) {
    if matches!(event.kind, EventKind::Access(_)) {
        return;
    }
    if event.need_rescan() {
        let _ = sender.send(Heard_::Everything);
        return;
    }
    for path in &event.paths {
        let Ok(relative) = path.strip_prefix(project) else {
            continue;
        };
        let mut parts = relative.components().filter_map(|part| match part {
            Component::Normal(name) => Some(name.to_string_lossy().into_owned()),
            _ => None,
        });
        let first = parts.next();
        let heard = match first.as_deref() {
            Some(CONTEXT_FOLDER) => continue,
            Some(REPOS_FOLDER) => match parts.next() {
                // A repo's own folder appearing or going changes the roots; anything inside one is that repo's.
                Some(repo) if parts.clone().next().is_some() => {
                    Heard_::Changed(crate::project::repo_root(&repo))
                }
                _ => Heard_::Everything,
            },
            _ => Heard_::Changed(PROJECT_ROOT.to_string()),
        };
        if let Heard_::Changed(root) = &heard {
            if root != PROJECT_ROOT && relative.components().any(|part| part.as_os_str() == ".git")
            {
                continue;
            }
        }
        let _ = sender.send(heard);
    }
}

/// Reads a root again once its burst of changes has settled, and tells the pages only if what it read is not what they have.
fn settle(
    roots: Vec<Root>,
    heard: std::sync::mpsc::Receiver<Heard_>,
    events: broadcast::Sender<Event>,
) {
    let read = |root: &Root| read_root(root).ok();
    let mut known: HashMap<String, Option<Vec<Entry>>> = roots
        .iter()
        .map(|root| (root.name.clone(), read(root)))
        .collect();
    let mut due: HashMap<String, Instant> = HashMap::new();
    loop {
        let now = Instant::now();
        let next = due.values().min().copied();
        let message = match next {
            Some(at) => heard.recv_timeout(at.saturating_duration_since(now)),
            None => heard.recv().map_err(|_| RecvTimeoutError::Disconnected),
        };
        match message {
            Ok(Heard_::Changed(root)) => {
                due.entry(root).or_insert(now + SETTLE);
            }
            Ok(Heard_::Everything) => {
                let _ = events.send(Event::Resync);
                due.clear();
                known = roots
                    .iter()
                    .map(|root| (root.name.clone(), read(root)))
                    .collect();
            }
            Err(RecvTimeoutError::Timeout) => {}
            Err(RecvTimeoutError::Disconnected) => return,
        }
        let now = Instant::now();
        let ready: Vec<String> = due
            .iter()
            .filter(|(_, at)| **at <= now)
            .map(|(root, _)| root.clone())
            .collect();
        for name in ready {
            due.remove(&name);
            let Some(root) = roots.iter().find(|root| root.name == name) else {
                continue;
            };
            let now_read = read(root);
            if known.get(&name) != Some(&now_read) {
                known.insert(name.clone(), now_read);
                let _ = events.send(Event::Tree { root: name });
            }
        }
    }
}
