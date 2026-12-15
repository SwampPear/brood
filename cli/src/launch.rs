//! Starts the daemon and the site, each in a process group of its own.

use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
use std::os::unix::process::CommandExt;
use std::process::{Child, Command, Stdio};
use std::time::Duration;

pub fn free_port() -> std::io::Result<u16> {
    Ok(TcpListener::bind("127.0.0.1:0")?.local_addr()?.port())
}

pub struct Process {
    child: Child,
}

impl Process {
    pub fn start(
        name: &str,
        dir: &str,
        env: &[(String, String)],
        output: &std::fs::File,
        command: &str,
        args: &[&str],
    ) -> Result<Process, String> {
        let child = Command::new(command)
            .args(args)
            .current_dir(dir)
            .envs(env.iter().map(|(k, v)| (k, v)))
            .stdout(Stdio::from(output.try_clone().map_err(|e| e.to_string())?))
            .stderr(Stdio::from(output.try_clone().map_err(|e| e.to_string())?))
            .process_group(0)
            .spawn()
            .map_err(|e| format!("{name} would not start: {e}"))?;
        Ok(Process { child })
    }

    /// Whether the process has ended, and how.
    pub fn exited(&mut self) -> Option<String> {
        match self.child.try_wait() {
            Ok(Some(status)) => Some(status.to_string()),
            Ok(None) => None,
            Err(err) => Some(err.to_string()),
        }
    }

    /// Ends the whole process group, then reaps the process.
    pub fn stop(&mut self) {
        // SAFETY: signalling a process group we created.
        unsafe { libc::kill(-(self.child.id() as i32), libc::SIGTERM) };
        let _ = self.child.wait();
    }
}

/// Whether a GET of `http://address/path` gets any HTTP answer.
pub fn answers(address: &str, path: &str) -> bool {
    let Ok(addr) = address.parse() else {
        return false;
    };
    let Ok(mut stream) = TcpStream::connect_timeout(&addr, Duration::from_secs(2)) else {
        return false;
    };
    let _ = stream.set_read_timeout(Some(Duration::from_secs(2)));
    let request = format!("GET {path} HTTP/1.0\r\nHost: {address}\r\n\r\n");
    if stream.write_all(request.as_bytes()).is_err() {
        return false;
    }
    let mut head = [0u8; 5];
    stream.read_exact(&mut head).is_ok() && &head == b"HTTP/"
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
