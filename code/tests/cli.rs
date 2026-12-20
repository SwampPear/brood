use std::net::TcpListener;
use std::process::{Child, Command, Output};
use std::thread::sleep;
use std::time::Duration;

const BINARY: &str = env!("CARGO_BIN_EXE_brood");

struct Server(Child);

impl Drop for Server {
    fn drop(&mut self) {
        let _ = self.0.kill();
        let _ = self.0.wait();
    }
}

fn free_port() -> u16 {
    TcpListener::bind("127.0.0.1:0")
        .unwrap()
        .local_addr()
        .unwrap()
        .port()
}

fn brood(arguments: &[&str]) -> Output {
    Command::new(BINARY).args(arguments).output().unwrap()
}

fn serve(port: &str) -> Server {
    let server = Server(
        Command::new(BINARY)
            .args(["serve", "--port", port])
            .spawn()
            .unwrap(),
    );
    for _ in 0..100 {
        if brood(&["status", "--port", port]).status.success() {
            return server;
        }
        sleep(Duration::from_millis(50));
    }
    panic!("brood did not start on port {port}");
}

fn stdout(output: &Output) -> String {
    String::from_utf8_lossy(&output.stdout).trim().to_string()
}

#[test]
fn status_reaches_a_running_brood() {
    let port = free_port().to_string();
    let _server = serve(&port);

    let status = brood(&["status", "--port", &port]);
    assert!(status.status.success());
    assert!(stdout(&status).starts_with(&format!("{} up ", env!("CARGO_PKG_VERSION"))));
}

#[test]
fn status_says_how_to_start_brood_when_it_is_not_running() {
    let port = free_port().to_string();
    let output = brood(&["status", "--port", &port]);
    assert!(!output.status.success());
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("start it with `brood serve`"), "{stderr}");
}

#[test]
fn an_unknown_command_prints_usage() {
    let output = brood(&["fly"]);
    assert!(!output.status.success());
    assert!(String::from_utf8_lossy(&output.stderr).contains("Usage: brood"));
}
