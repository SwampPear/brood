//! One shell: what it has said, who is watching it, what it is doing, and what waits to be typed into it.

use super::ansi::{is_terminal_report, Attention};
use super::backlog::{take_characters, Backlog};
use super::spawn::{Opening, Pty, Size};
use crate::utils::error::Result;
use crate::utils::process::running_in_group;
use serde::Serialize;
use std::io::Read;
use std::path::{Path, PathBuf};
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant, SystemTime};
use tokio::sync::{mpsc, oneshot};

/// How long a new shell's output must stop before its prompt is taken to be up: startup files print in bursts, and a line typed between them can be taken by whatever runs next.
const PROMPT_SETTLES: Duration = Duration::from_millis(250);

/// A shell is working while it keeps writing: every agent animates a spinner as it works and writes nothing once idle, and one stray redraw is not work.
const WORKING_WITHIN: Duration = Duration::from_secs(2);
const WORKING_WRITES: usize = 4;
const ECHO_AFTER_INPUT: Duration = Duration::from_millis(300);

/// A nudge waits this long after the person's last keystroke, so it does not land in the middle of what they are typing.
const TYPING_PAUSE: Duration = Duration::from_secs(5);

/// The return goes this long after a nudge's text: sent together, a TUI can take the two as one paste and keep the return as a newline.
const ENTER_AFTER: Duration = Duration::from_millis(100);

/// How many reads a page may fall behind by before the shell waits for it, so a flood of output is not held in memory.
const READS_AHEAD: usize = 64;

type StillWanted = Box<dyn Fn() -> bool + Send>;

struct Nudge {
    line: String,
    still_wanted: StillWanted,
}

struct Watcher {
    id: u64,
    output: mpsc::Sender<String>,
    departed: oneshot::Sender<Departure>,
}

struct Live {
    ended: Option<oneshot::Sender<Departure>>, // Told how the shell ended, for a shell brood started itself.
    project: String,
    dir: PathBuf, // Where it was opened.
    backlog: Backlog,
    watcher: Option<Watcher>,
    watchers: u64,
    detached_at: Option<SystemTime>, // By the clock on the wall, which counts the hours a laptop is shut.
    command: Option<String>,
    nudge: Option<Nudge>,
    last_input: Option<Instant>, // When the person last typed.
    typed_at: Option<Instant>,   // When anything was last typed, by the person or by brood.
    last_write_at: Option<Instant>,
    settled: bool, // Startup files print in bursts that are not work, so writes count only once the output has first gone quiet.
    writes: Vec<Instant>,
    attention: Attention,
    called: bool, // Rung for the person, who has not typed since.
    state: State,
}

/// What a shell is doing: working, idle, or waiting on the person since it rang for them.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum State {
    Idle,
    Working,
    Waiting,
}

/// Why a watcher is let go: the shell went to another watcher, was ended on purpose, or exited with a code, or the daemon is stopping and a new one will answer.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Departure {
    Taken,
    Ended,
    Exited(u32),
    Stopping,
}

/// A shell handed to a watcher: what it had said already, then everything it says until `output` ends, and then why it did.
pub struct Attached {
    pub resumed: bool,
    pub missed: String,
    pub watcher: u64,
    pub output: mpsc::Receiver<String>,
    pub departed: oneshot::Receiver<Departure>,
}

pub struct Shell {
    pub session: String,
    pub agent: Option<String>,
    pty: Pty,
    live: Mutex<Live>,
}

fn within(since: Option<Instant>, now: Instant, span: Duration) -> bool {
    since.is_some_and(|at| now.duration_since(at) < span)
}

impl Live {
    fn judge(&mut self, now: Instant) -> State {
        self.writes
            .retain(|at| now.duration_since(*at) <= WORKING_WITHIN);
        if self.last_write_at.is_some() && !within(self.last_write_at, now, PROMPT_SETTLES) {
            self.settled = true;
        }
        if self.called {
            State::Waiting
        } else if self.writes.len() >= WORKING_WRITES {
            State::Working
        } else {
            State::Idle
        }
    }

    /// Counts a write as work unless it echoes what was just typed. A ring makes the shell wait on the person, unless it answers a key, as a shell rings on a completion that found nothing.
    fn heard(&mut self, said: &str, now: Instant) {
        let answers_typing = within(self.typed_at, now, ECHO_AFTER_INPUT);
        self.last_write_at = Some(now);
        if self.settled && !answers_typing {
            self.writes.push(now);
        }
        if self.attention.scan(said.as_bytes()) && !answers_typing {
            self.called = true;
        }
        self.backlog.push(said);
    }

    fn quiet(&self, now: Instant) -> bool {
        self.last_write_at.is_some()
            && !within(self.last_write_at, now, PROMPT_SETTLES)
            && !within(self.typed_at, now, PROMPT_SETTLES)
    }
}

impl Shell {
    pub fn open(
        session: &str,
        opening: Opening,
        size: Size,
    ) -> Result<(Shell, Box<dyn Read + Send>)> {
        let (pty, reader) = Pty::open(&opening, size)?;
        let shell = Shell {
            session: session.to_owned(),
            agent: opening.agent,
            pty,
            live: Mutex::new(Live {
                ended: None,
                project: opening.project,
                dir: opening.dir,
                backlog: Backlog::default(),
                watcher: None,
                watchers: 0,
                detached_at: None,
                command: opening.command,
                nudge: None,
                last_input: None,
                typed_at: None,
                last_write_at: None,
                settled: false,
                writes: vec![],
                attention: Attention::default(),
                called: false,
                state: State::Idle,
            }),
        };
        Ok((shell, reader))
    }

    /// Makes the caller the shell's only watcher; whoever watched it before is told it was taken. The backlog is read and the watcher put in place under one lock, so nothing is missed between them or said twice.
    pub fn attach(&self, resumed: bool) -> Attached {
        let (output, receiver) = mpsc::channel(READS_AHEAD);
        let (departed, told) = oneshot::channel();
        let mut live = self.live.lock().unwrap();
        live.watchers += 1;
        live.detached_at = None;
        let id = live.watchers;
        let previous = live.watcher.replace(Watcher {
            id,
            output,
            departed,
        });
        if let Some(previous) = previous {
            let _ = previous.departed.send(Departure::Taken);
        }
        Attached {
            resumed,
            missed: live.backlog.replay(),
            watcher: id,
            output: receiver,
            departed: told,
        }
    }

    /// Has the caller told how the shell ends. Such a shell is the caller's to end, and is never left waiting for a watcher.
    pub fn follow_end(&self) -> oneshot::Receiver<Departure> {
        let (ended, told) = oneshot::channel();
        self.live.lock().unwrap().ended = Some(ended);
        told
    }

    /// Lets a watcher go if it still watches, and starts the wait for somebody to come back for the shell.
    pub fn detach(&self, watcher: u64) {
        let mut live = self.live.lock().unwrap();
        if live.watcher.as_ref().is_some_and(|one| one.id == watcher) {
            live.watcher = None;
            if live.ended.is_none() {
                live.detached_at = Some(SystemTime::now());
            }
        }
    }

    /// Types what the person did. What the terminal sends on its own, a reply to a query, a focus change or the mouse, is passed on but is not the person typing.
    pub fn write(&self, data: &str) {
        if !is_terminal_report(data) {
            let now = Some(Instant::now());
            let mut live = self.live.lock().unwrap();
            live.typed_at = now;
            live.last_input = now;
            live.called = false;
        }
        self.pty.write(data);
    }

    pub fn resize(&self, size: Size) {
        self.pty.resize(size);
    }

    /// Leaves a line to be typed into the shell's agent once its output has settled and the person has stopped typing; a newer line replaces one still waiting.
    pub fn nudge(&self, line: &str, still_wanted: StillWanted) {
        self.live.lock().unwrap().nudge = Some(Nudge {
            line: line.to_owned(),
            still_wanted,
        });
    }

    pub fn state(&self) -> State {
        self.live.lock().unwrap().state
    }

    pub fn project(&self) -> String {
        self.live.lock().unwrap().project.clone()
    }

    pub fn was_opened_in(&self, dir: &Path) -> bool {
        self.live.lock().unwrap().dir.starts_with(dir)
    }

    pub fn moved_to(&self, project: &str) {
        let mut live = self.live.lock().unwrap();
        if let Ok(inside) = live.dir.strip_prefix(&live.project) {
            live.dir = Path::new(project).join(inside);
        }
        live.project = project.to_owned();
    }

    pub fn left_for(&self, span: Duration) -> bool {
        let left = self.live.lock().unwrap().detached_at;
        left.is_some_and(|at| at.elapsed().is_ok_and(|gone| gone >= span))
    }

    /// Judges what the shell is doing, and answers whether that changed.
    pub fn judge(&self, now: Instant) -> bool {
        let mut live = self.live.lock().unwrap();
        let state = live.judge(now);
        std::mem::replace(&mut live.state, state) != state
    }

    /// Types what is waiting once the output has settled: the line the shell opens with, then a nudge. Each is typed from a thread of its own, since a write waits on the program.
    pub fn type_what_waits(self: &Arc<Self>, now: Instant) {
        let mut live = self.live.lock().unwrap();
        if !live.quiet(now) {
            return;
        }
        if let Some(command) = live.command.take() {
            live.typed_at = Some(now);
            let shell = self.clone();
            std::thread::spawn(move || shell.pty.write(&format!("{command}\r")));
        } else if !within(live.last_input, now, TYPING_PAUSE) {
            if let Some(nudge) = live.nudge.take() {
                let shell = self.clone();
                std::thread::spawn(move || shell.type_nudge(nudge));
            }
        }
    }

    /// An agent that has exited leaves the shell's prompt, or whatever the person ran next, holding the terminal, where the line would run as a command.
    fn type_nudge(&self, nudge: Nudge) {
        let in_front = self.agent.as_deref().is_some_and(|agent| {
            self.pty
                .foreground()
                .is_some_and(|group| running_in_group(group, agent))
        });
        if !in_front || !(nudge.still_wanted)() {
            return;
        }
        {
            // It sets the agent to work as the person's typing does, so it ends a wait on them too.
            let mut live = self.live.lock().unwrap();
            live.typed_at = Some(Instant::now());
            live.called = false;
        }
        self.pty.write(&nudge.line);
        std::thread::sleep(ENTER_AFTER);
        self.pty.write("\r");
    }

    /// Reads the shell until it ends, and answers the code it exited with.
    pub fn read_to_end(&self, mut reader: Box<dyn Read + Send>) -> u32 {
        let mut buffer = [0; 32 * 1024];
        let mut read = vec![];
        while let Ok(length @ 1..) = reader.read(&mut buffer) {
            read.extend_from_slice(&buffer[..length]);
            let said = take_characters(&mut read);
            if said.is_empty() {
                continue;
            }
            let output = {
                let mut live = self.live.lock().unwrap();
                live.heard(&said, Instant::now());
                live.watcher.as_ref().map(|watcher| watcher.output.clone())
            };
            // Sent with the lock let go, since this waits for a page that is behind.
            if let Some(output) = output {
                let _ = output.blocking_send(said);
            }
        }
        self.pty.exit_code()
    }

    /// Tells whoever is watching, and whoever follows its end, why the shell is going.
    pub fn let_go(&self, why: Departure) {
        let (watcher, ended) = {
            let mut live = self.live.lock().unwrap();
            (live.watcher.take(), live.ended.take())
        };
        if let Some(ended) = ended {
            let _ = ended.send(why);
        }
        if let Some(watcher) = watcher {
            let _ = watcher.departed.send(why);
        }
    }

    pub fn kill(&self) {
        self.pty.kill();
    }
}
