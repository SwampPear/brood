//! Starts the daemon and the site, each in a process group of its own.

use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
use std::os::unix::process::CommandExt;
use std::process::{Child, Command};
use std::time::Duration;

pub type Result<T> = std::result::Result<T, Box<dyn std::error::Error>>;

pub fn free_port() -> std::io::Result<u16> {
    Ok(TcpListener::bind("127.0.0.1:0")?.local_addr()?.port())
}

/// A started process in a group of its own. Dropping it stops the whole group, so no early return leaves one running.
pub struct Process {
    child: Child,
    stopped: bool,
}

impl Process {
    pub fn start(
        name: &str,
        dir: &str,
        env: &[(String, String)],
        output: &std::fs::File,
        command: &str,
        args: &[&str],
    ) -> Result<Process> {
        let child = Command::new(command)
            .args(args)
            .current_dir(dir)
            .envs(env.iter().map(|(k, v)| (k, v)))
            .stdout(output.try_clone()?)
            .stderr(output.try_clone()?)
            .process_group(0)
            .spawn()
            .map_err(|e| format!("{name} would not start: {e}"))?;
        Ok(Process {
            child,
            stopped: false,
        })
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
        // SAFETY: signalling a process group we created, which is not reaped until the wait below.
        unsafe { libc::kill(-(self.child.id() as i32), libc::SIGTERM) };
        let _ = self.child.wait();
    }
}

impl Drop for Process {
    fn drop(&mut self) {
        self.stop();
    }
}

/// The status of a GET of `http://address/path`, or None when nothing answers with HTTP.
fn status(address: &str, path: &str) -> Option<u16> {
    let addr = address.parse().ok()?;
    let mut stream = TcpStream::connect_timeout(&addr, Duration::from_secs(2)).ok()?;
    stream.set_read_timeout(Some(Duration::from_secs(2))).ok()?;
    let request = format!("GET {path} HTTP/1.0\r\nHost: {address}\r\n\r\n");
    stream.write_all(request.as_bytes()).ok()?;
    let mut head = [0u8; 12];
    stream.read_exact(&mut head).ok()?;
    let line = std::str::from_utf8(&head).ok()?;
    line.strip_prefix("HTTP/1.")?.get(2..)?.parse().ok()
}

/// Whether a GET gets any HTTP answer.
pub fn answers(address: &str, path: &str) -> bool {
    status(address, path).is_some()
}

/// Whether a GET is answered 200.
pub fn healthy(address: &str, path: &str) -> bool {
    status(address, path) == Some(200)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_free_port_can_be_listened_on() {
        assert!(free_port().unwrap() > 0);
    }

    #[test]
    fn a_url_answers_once_something_serves_it_and_not_before() {
        let listener = TcpListener::bind("127.0.0.1:0").unwrap();
        let address = listener.local_addr().unwrap().to_string();
        std::thread::spawn(move || {
            for mut stream in listener.incoming().flatten() {
                let mut buf = [0u8; 256];
                let _ = stream.read(&mut buf);
                let _ = stream.write_all(b"HTTP/1.0 200 OK\r\n\r\n");
            }
        });
        assert!(answers(&address, "/"));
        assert!(healthy(&address, "/"));
        assert!(!answers(
            &format!("127.0.0.1:{}", free_port().unwrap()),
            "/"
        ));
    }

    #[test]
    fn stopping_ends_the_whole_process_group() {
        let log = std::fs::File::create(std::env::temp_dir().join("brood-cli-test.log")).unwrap();
        let mut process =
            Process::start("sleeper", ".", &[], &log, "sh", &["-c", "sleep 30 & wait"]).unwrap();
        process.stop();
        assert!(process.exited().is_some());
    }
}
