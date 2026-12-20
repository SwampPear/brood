//! A program brood runs, the port it listens on, and how to tell it is up.

pub mod process;
pub mod stack;

use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
use std::path::PathBuf;
use std::time::Duration;

pub fn free_port() -> std::io::Result<u16> {
    Ok(TcpListener::bind("127.0.0.1:0")?.local_addr()?.port())
}

/// How to tell a service is up.
pub enum Probe {
    /// A GET of the path is answered 200.
    Healthy(&'static str),
    /// A GET of the path gets any HTTP answer.
    Answers(&'static str),
}

/// A program brood runs and the port it listens on.
pub struct Service {
    pub name: &'static str,
    pub dir: PathBuf,
    pub command: &'static str,
    pub args: &'static [&'static str],
    pub env: Vec<(&'static str, String)>,
    pub port: u16,
    pub probe: Probe,
}

impl Service {
    pub fn address(&self) -> String {
        format!("127.0.0.1:{}", self.port)
    }

    pub fn url(&self) -> String {
        format!("http://{}", self.address())
    }

    pub fn ready(&self) -> bool {
        match self.probe {
            Probe::Healthy(path) => status(&self.address(), path) == Some(200),
            Probe::Answers(path) => status(&self.address(), path).is_some(),
        }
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
        assert_eq!(status(&address, "/"), Some(200));
        assert_eq!(
            status(&format!("127.0.0.1:{}", free_port().unwrap()), "/"),
            None
        );
    }
}
