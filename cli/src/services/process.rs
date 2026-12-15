//! A started service in a process group of its own.

use super::Service;
use crate::Result;
use std::os::unix::process::CommandExt;
use std::process::{Child, Command};

/// A started service in a process group of its own. Dropping it stops the whole group, so no early return leaves one running.
pub struct Process {
    pub service: Service,
    child: Child,
    stopped: bool,
}

impl Process {
    pub fn start(service: Service, output: &std::fs::File) -> Result<Process> {
        let child = Command::new(service.command)
            .args(service.args)
            .current_dir(&service.dir)
            .envs(service.env.iter().map(|(k, v)| (k, v)))
            .stdout(output.try_clone()?)
            .stderr(output.try_clone()?)
            .process_group(0)
            .spawn()
            .map_err(|e| format!("{} would not start: {e}", service.name))?;
        Ok(Process {
            service,
            child,
            stopped: false,
        })
    }

    /// Whether the service answers its probe.
    pub fn ready(&self) -> bool {
        self.service.ready()
    }

    /// Whether the process has ended, and how.
    pub fn exited(&mut self) -> Option<String> {
        match self.child.try_wait() {
            Ok(Some(status)) => Some(status.to_string()),
            Ok(None) => None,
            Err(err) => Some(err.to_string()),
        }
    }

    /// Ends the whole process group, then reaps the process. Stopping twice does nothing the second time.
    pub fn stop(&mut self) {
        if self.stopped {
            return;
        }
        self.stopped = true;
        unsafe { libc::kill(-(self.child.id() as i32), libc::SIGTERM) }; // SAFETY: signalling a process group we created, which is not reaped until the wait below.
        let _ = self.child.wait();
    }
}

impl Drop for Process {
    fn drop(&mut self) {
        self.stop();
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::services::Probe;

    #[test]
    fn stopping_ends_the_whole_process_group() {
        let path = std::env::temp_dir().join(format!("brood-cli-test-{}.log", std::process::id()));
        let log = std::fs::File::create(&path).unwrap();
        let service = Service {
            name: "sleeper",
            dir: ".".into(),
            command: "sh",
            args: &["-c", "sleep 30 & wait"],
            env: vec![],
            port: 0,
            probe: Probe::Answers("/"),
        };
        let mut process = Process::start(service, &log).unwrap();
        process.stop();
        assert!(process.exited().is_some());
        let _ = std::fs::remove_file(path);
    }
}
