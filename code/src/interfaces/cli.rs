use super::http::{self, DEFAULT_PORT};
use crate::app::{App, Status};

const USAGE: &str = "usage: brood <command> [--port <port>]

commands:
  serve            run brood, reachable over http at /api
  status           print the running brood's status
  help             print this";

enum Command {
    Serve,
    Status,
    Help,
}

fn parse(arguments: impl IntoIterator<Item = String>) -> Result<(Command, u16), String> {
    let mut port = DEFAULT_PORT;
    let mut words = Vec::new();
    let mut arguments = arguments.into_iter();
    while let Some(argument) = arguments.next() {
        if argument == "--port" {
            let raw = arguments.next().ok_or("--port needs a port")?;
            port = raw
                .parse()
                .map_err(|_| format!("--port {raw:?} is not a port"))?;
        } else {
            words.push(argument);
        }
    }
    let command = match words.iter().map(String::as_str).collect::<Vec<_>>()[..] {
        ["serve"] => Command::Serve,
        ["status"] => Command::Status,
        [] | ["help"] | ["--help"] | ["-h"] => Command::Help,
        _ => return Err(format!("unknown command: {}\n\n{USAGE}", words.join(" "))),
    };
    Ok((command, port))
}

async fn print_status(port: u16) -> Result<(), String> {
    let failed = |error: reqwest::Error| {
        if error.is_connect() {
            format!("brood is not running on port {port}: start it with `brood serve`")
        } else {
            format!("brood on port {port} failed to answer: {error}")
        }
    };
    let status: Status = reqwest::get(format!("http://127.0.0.1:{port}/api/status"))
        .await
        .and_then(reqwest::Response::error_for_status)
        .map_err(failed)?
        .json()
        .await
        .map_err(failed)?;
    println!("{} up {}s", status.version, status.uptime_seconds);
    Ok(())
}

pub async fn run(arguments: impl IntoIterator<Item = String>) -> Result<(), String> {
    let (command, port) = parse(arguments)?;
    match command {
        Command::Serve => http::serve(App::default(), port)
            .await
            .map_err(|error| format!("brood could not serve on port {port}: {error}")),
        Command::Status => print_status(port).await,
        Command::Help => {
            println!("{USAGE}");
            Ok(())
        }
    }
}
