use super::http::{self, DEFAULT_PORT};
use crate::app::{App, Status};
use clap::{Parser, Subcommand};

#[derive(Parser)]
#[command(name = "brood", version)]
struct Cli {
    #[command(subcommand)]
    command: Command,
    #[arg(long, global = true, default_value_t = DEFAULT_PORT)]
    port: u16,
}

#[derive(Subcommand)]
enum Command {
    /// Run brood, reachable over http at /api
    Serve,
    /// Print the running brood's status
    Status,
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

pub async fn run() -> Result<(), String> {
    let Cli { command, port } = Cli::parse();
    match command {
        Command::Serve => http::serve(App::default(), port)
            .await
            .map_err(|error| format!("brood could not serve on port {port}: {error}")),
        Command::Status => print_status(port).await,
    }
}
