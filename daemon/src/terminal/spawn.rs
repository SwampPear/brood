//! Starting a login shell in a pty.

use portable_pty::{native_pty_system, Child, CommandBuilder, MasterPty, PtySize};
use std::collections::BTreeMap;
use std::io::{Read, Write};
use std::path::PathBuf;
use std::sync::Mutex;

use crate::utils::error::{Error, Result};

const TERM: &str = "xterm-256color";

/// What TUIs that read COLORFGBG take the ground to be; one inherited from the terminal the daemon was started in would describe that terminal instead.
const LIGHT_GROUND: &str = "0;15";
const DARK_GROUND: &str = "15;0";

/// A daemon started from inside a Claude Code session hands these down, and a claude run in the shell would then think it is a nested child.
const INHERITED_SESSION: &[&str] = &[
    "CLAUDECODE",
    "CLAUDE_CODE_CHILD_SESSION",
    "CLAUDE_CODE_ENTRYPOINT",
    "CLAUDE_CODE_EXECPATH",
    "CLAUDE_CODE_SESSION_ID",
    "CLAUDE_EFFORT",
    "CLAUDE_PID",
];

fn pty_size(size: Size) -> PtySize {
    PtySize {
        cols: if size.cols == 0 { 80 } else { size.cols },
        rows: if size.rows == 0 { 24 } else { size.rows },
        ..PtySize::default()
    }
}

/// How large the terminal showing a shell is; a zero is a terminal that is not on show.
#[derive(Debug, Clone, Copy, Default)]
pub struct Size {
    pub cols: u16,
    pub rows: u16,
}

/// A new shell, as it is to be opened.
#[derive(Debug, Clone, Default)]
pub struct Opening {
    pub project: String, // The project's folder, which the shell is listed and ended with.
    pub dir: PathBuf,    // Where it starts: the folder of one of the project's roots.
    pub agent: Option<String>, // The terminal agent it opens as, which is also the only program a nudge is typed into.
    pub command: Option<String>, // Typed once the shell has drawn its prompt, so the shell is still there when the program exits and ^C and ^Z reach it as they would any other.
    pub dark: bool,
    pub env: BTreeMap<String, String>, // Over anything the shell would inherit under the same name.
}

/// A running shell's pty. Each half has a lock of its own, since a write waits for as long as the program does not read.
pub struct Pty {
    master: Mutex<Box<dyn MasterPty + Send>>,
    writer: Mutex<Box<dyn Write + Send>>,
    child: Mutex<Box<dyn Child + Send + Sync>>,
}

impl Pty {
    /// Starts the person's login shell, and answers it with what reads it.
    pub fn open(opening: &Opening, size: Size) -> Result<(Pty, Box<dyn Read + Send>)> {
        let failed = |e: &dyn std::fmt::Display| {
            Error::Io(std::io::Error::other(format!(
                "brood could not start a shell: {e}"
            )))
        };
        // The library would open a shell in the home folder instead.
        if !opening.dir.is_dir() {
            return Err(failed(&format!("{} is not there", opening.dir.display())));
        }
        let mut command = CommandBuilder::new_default_prog();
        command.cwd(&opening.dir);
        for name in INHERITED_SESSION {
            command.env_remove(name);
        }
        command.env("TERM", TERM);
        command.env(
            "COLORFGBG",
            if opening.dark {
                DARK_GROUND
            } else {
                LIGHT_GROUND
            },
        );
        for (name, value) in &opening.env {
            command.env(name, value);
        }
        // At the size it is shown at, since it draws its first prompt before a resize can arrive.
        let pair = native_pty_system()
            .openpty(pty_size(size))
            .map_err(|e| failed(&e))?;
        let reader = pair.master.try_clone_reader().map_err(|e| failed(&e))?;
        let writer = pair.master.take_writer().map_err(|e| failed(&e))?;
        let child = pair.slave.spawn_command(command).map_err(|e| failed(&e))?;
        let pty = Pty {
            master: Mutex::new(pair.master),
            writer: Mutex::new(writer),
            child: Mutex::new(child),
        };
        Ok((pty, reader))
    }

    /// Types into the shell. This blocks while the program is not reading; a write to a shell that has ended is dropped.
    pub fn write(&self, data: &str) {
        let _ = self.writer.lock().unwrap().write_all(data.as_bytes());
    }

    /// Ignores a zero, which a terminal that is hidden reports.
    pub fn resize(&self, size: Size) {
        if size.cols > 0 && size.rows > 0 {
            let _ = self.master.lock().unwrap().resize(pty_size(size));
        }
    }

    /// The process group that holds the terminal.
    pub fn foreground(&self) -> Option<i32> {
        self.master.lock().unwrap().process_group_leader()
    }

    /// Hangs up on the shell, and ends it if it does not go.
    pub fn kill(&self) {
        let _ = self.child.lock().unwrap().kill();
    }

    /// The code the shell exited with. Asked in turns rather than waited on, so the lock is free for a kill.
    pub fn exit_code(&self) -> u32 {
        loop {
            match self.child.lock().unwrap().try_wait() {
                Ok(Some(status)) => return status.exit_code(),
                Ok(None) => {}
                Err(_) => return 1,
            }
            std::thread::sleep(std::time::Duration::from_millis(10));
        }
    }
}
