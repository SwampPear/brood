use crate::agent::AGENTS_FOLDER;
use crate::automation::AUTOMATIONS_FOLDER;
use crate::events::{Event, Events};
use crate::file::{read_root, Entry};
use crate::project::{
    parse_repo_root, roots, Root, CONTEXT_FOLDER, PROJECT_ROOT, REPOS_FOLDER, WORKTREES_FOLDER,
};
use crate::utils::error::{Error, Result};
use notify::{Event as Heard, EventKind, RecommendedWatcher, RecursiveMode, Watcher as _};
use std::collections::{BTreeMap, HashMap};
use std::path::{Path, PathBuf};
use std::sync::mpsc::{channel, Receiver, RecvTimeoutError, Sender};
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};

/// How long after the first change of a burst a root is read again. The wait does not start over with each change, so a steady stream still gets through.
const SETTLE: Duration = Duration::from_millis(100);

/// What the settling thread is sent.
enum Told {
    Heard(Heard),
    Stop,
}

/// What a burst of changes is to have read again. The roots come first, since a page told of those reads every tree.
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord)]
enum Due {
    Roots,
    /// An agent's file: what it says matters, where a tree is only which files there are.
    Agents,
    /// An automation's file, which matters as an agent's does.
    Automations,
    Tree(String),
}

/// What a heard path is a change to.
enum Meaning {
    Everything,
    Reads(Vec<Due>),
}

/// The one watch on the open project; dropping it ends the settling thread, and with it the watches on what is outside the project.
struct Following {
    _watch: RecommendedWatcher,
    sender: Sender<Told>,
}

impl Drop for Following {
    fn drop(&mut self) {
        let _ = self.sender.send(Told::Stop);
    }
}

fn into_error(e: notify::Error) -> Error {
    Error::Io(std::io::Error::other(e))
}

fn watch_folder(dir: &Path, sender: Sender<Told>) -> Result<RecommendedWatcher> {
    let mut watch = notify::recommended_watcher(move |result: notify::Result<Heard>| {
        if let Ok(event) = result {
            if !matches!(event.kind, EventKind::Access(_)) {
                let _ = sender.send(Told::Heard(event));
            }
        }
    })
    .map_err(into_error)?;
    watch
        .watch(dir, RecursiveMode::Recursive)
        .map_err(into_error)?;
    Ok(watch)
}

fn parts_after(dir: &Path, path: &Path) -> Vec<String> {
    let inside = path.strip_prefix(dir).unwrap_or(path);
    inside
        .iter()
        .map(|part| part.to_string_lossy().into_owned())
        .collect()
}

/// Whether a path in a repository's .git says which checkouts it has or what one is on. Git writes the rest of .git all the time, and none of it changes the roots.
fn names_a_checkout(in_git: &[&str]) -> bool {
    matches!(
        in_git,
        [] | ["HEAD" | "worktrees"]
            | ["worktrees", _]
            | ["worktrees", _, "HEAD" | "gitdir" | "locked"]
    )
}

/// The thread that takes what the watches hear, and what it last read to compare with.
struct Settling {
    project: PathBuf,
    roots: Vec<Root>,
    known: HashMap<String, Option<Vec<Entry>>>,
    due: BTreeMap<Due, Instant>,
    outside: HashMap<PathBuf, RecommendedWatcher>, // The worktrees the project's own watch does not reach.
    sender: Sender<Told>,
    events: Arc<Events>,
}

impl Settling {
    fn meaning(&self, path: &Path) -> Meaning {
        let nothing = Meaning::Reads(vec![]);
        // The deepest, since a repo can hold a worktree of its own.
        let root = self
            .roots
            .iter()
            .filter(|root| root.name != PROJECT_ROOT && path.starts_with(&root.dir))
            .max_by_key(|root| root.dir.components().count());
        if let Some(root) = root {
            let inside = parts_after(&root.dir, path);
            let inside: Vec<_> = inside.iter().map(String::as_str).collect();
            let is_primary = matches!(parse_repo_root(&root.name), Some((_, None)));
            return match inside.as_slice() {
                [] if is_primary => Meaning::Everything,
                [] => Meaning::Reads(vec![Due::Roots]),
                [".git", in_git @ ..] if names_a_checkout(in_git) => {
                    Meaning::Reads(vec![Due::Roots])
                }
                inside if inside.contains(&".git") => nothing,
                _ => Meaning::Reads(vec![Due::Tree(root.name.clone())]),
            };
        }
        if !path.starts_with(&self.project) {
            return nothing;
        }
        let inside = parts_after(&self.project, path);
        let inside: Vec<_> = inside.iter().map(String::as_str).collect();
        match inside.as_slice() {
            [REPOS_FOLDER, ..] => Meaning::Everything,
            // A worktree's folder deleted or put back by hand, which git does not hear of.
            [CONTEXT_FOLDER, WORKTREES_FOLDER]
            | [CONTEXT_FOLDER, WORKTREES_FOLDER, _]
            | [CONTEXT_FOLDER, WORKTREES_FOLDER, _, _] => Meaning::Reads(vec![Due::Roots]),
            [CONTEXT_FOLDER, ..] => nothing,
            [AGENTS_FOLDER, ..] => {
                Meaning::Reads(vec![Due::Agents, Due::Tree(PROJECT_ROOT.to_owned())])
            }
            [AUTOMATIONS_FOLDER, ..] => {
                Meaning::Reads(vec![Due::Automations, Due::Tree(PROJECT_ROOT.to_owned())])
            }
            _ => Meaning::Reads(vec![Due::Tree(PROJECT_ROOT.to_owned())]),
        }
    }

    fn hear(&mut self, event: &Heard, now: Instant) {
        if event.need_rescan() {
            return self.read_everything();
        }
        for path in &event.paths {
            match self.meaning(path) {
                Meaning::Everything => self.read_everything(),
                Meaning::Reads(reads) => {
                    for due in reads {
                        self.due.entry(due).or_insert(now + SETTLE);
                    }
                }
            }
        }
    }

    /// Takes the roots as they now are, and answers whether they had changed. A project that cannot be read keeps the ones it had.
    fn read_roots(&mut self) -> bool {
        match roots(&self.project) {
            Ok(roots) if roots != self.roots => {
                self.roots = roots;
                true
            }
            _ => false,
        }
    }

    /// Watches each worktree outside the project, and lets go of those that are gone. One that cannot be watched is still shown.
    fn watch_outside(&mut self) {
        let dirs: Vec<_> = self
            .roots
            .iter()
            .map(|root| &root.dir)
            .filter(|dir| !dir.starts_with(&self.project))
            .collect();
        self.outside.retain(|dir, _| dirs.contains(&dir));
        for dir in dirs {
            if !self.outside.contains_key(dir) {
                if let Ok(watch) = watch_folder(dir, self.sender.clone()) {
                    self.outside.insert(dir.clone(), watch);
                }
            }
        }
    }

    fn read_trees(&mut self) {
        self.due
            .retain(|due, _| matches!(due, Due::Agents | Due::Automations));
        self.known = self
            .roots
            .iter()
            .map(|root| (root.name.clone(), read_root(root).ok()))
            .collect();
    }

    fn read_everything(&mut self) {
        self.read_roots();
        self.watch_outside();
        self.read_trees();
        self.events.publish(Event::Resync);
    }

    /// Reads again what a burst of changes was to, and tells the pages only if what it read is not what they have.
    fn read(&mut self, due: Due) {
        match due {
            Due::Agents => self.events.publish(Event::Agents),
            Due::Automations => self.events.publish(Event::Automations),
            Due::Roots => {
                if self.read_roots() {
                    self.watch_outside();
                    self.read_trees();
                    self.events.publish(Event::Resync);
                }
            }
            Due::Tree(name) => {
                let Some(root) = self.roots.iter().find(|root| root.name == name) else {
                    return;
                };
                let read = read_root(root).ok();
                if self.known.get(&name) != Some(&read) {
                    self.known.insert(name.clone(), read);
                    self.events.publish(Event::Tree { root: name });
                }
            }
        }
    }

    fn run(mut self, told: Receiver<Told>) {
        self.watch_outside();
        self.read_trees();
        loop {
            let message = match self.due.values().min() {
                Some(at) => told.recv_timeout(at.saturating_duration_since(Instant::now())),
                None => told.recv().map_err(|_| RecvTimeoutError::Disconnected),
            };
            match message {
                Ok(Told::Heard(event)) => self.hear(&event, Instant::now()),
                Ok(Told::Stop) | Err(RecvTimeoutError::Disconnected) => return,
                Err(RecvTimeoutError::Timeout) => {}
            }
            let now = Instant::now();
            let ready: Vec<Due> = self
                .due
                .iter()
                .filter(|(_, at)| **at <= now)
                .map(|(due, _)| due.clone())
                .collect();
            for due in ready {
                if self.due.remove(&due).is_some() {
                    self.read(due);
                }
            }
        }
    }
}

pub struct Watcher {
    events: Arc<Events>,
    following: Mutex<Option<Following>>,
}

impl Watcher {
    pub fn new(events: Arc<Events>) -> Watcher {
        Watcher {
            events,
            following: Mutex::new(None),
        }
    }

    pub fn close(&self) {
        *self.following.lock().unwrap() = None;
    }

    /// Watches this project folder instead of the one watched until now, or none, and tells the pages to read everything.
    pub fn follow(&self, project: Option<&Path>) -> Result<()> {
        let mut following = self.following.lock().unwrap();
        *following = None;
        if let Some(project) = project {
            *following = Some(self.watch(project)?);
        }
        self.events.publish(Event::Resync);
        Ok(())
    }

    fn watch(&self, project: &Path) -> Result<Following> {
        // Heard paths are the real ones (/private/tmp for /tmp), so the roots are matched by theirs.
        let project = std::fs::canonicalize(project)?;
        let (sender, told) = channel();
        let watch = watch_folder(&project, sender.clone())?;
        let settling = Settling {
            roots: roots(&project)?,
            project,
            known: HashMap::new(),
            due: BTreeMap::new(),
            outside: HashMap::new(),
            sender: sender.clone(),
            events: self.events.clone(),
        };
        std::thread::spawn(move || settling.run(told));
        Ok(Following {
            _watch: watch,
            sender,
        })
    }
}
