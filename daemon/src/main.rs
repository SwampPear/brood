//! The brood daemon: the one backend that runs locally on the machine.

use axum::{routing::get, Json, Router};
use serde_json::{json, Value};
use std::net::SocketAddr;

const DEFAULT_PORT: u16 = 4000;

fn port() -> Result<u16, String> {
    match std::env::var("BROOD_PORT") {
        Err(_) => Ok(DEFAULT_PORT),
        Ok(raw) => raw
            .parse::<u16>()
            .ok()
            .filter(|port| *port >= 1)
            .ok_or_else(|| format!("BROOD_PORT {raw:?} is not a port")),
    }
}

async fn health() -> Json<Value> {
    Json(json!({ "ok": true }))
}

async fn run() -> Result<(), String> {
    let port = port()?;
    let app = Router::new().route("/api/health", get(health));
    // Local only: never listen beyond loopback.
    let address = SocketAddr::from(([127, 0, 0, 1], port));
    let listener = tokio::net::TcpListener::bind(address)
        .await
        .map_err(|e| e.to_string())?;
    println!("brood daemon listening on {address}");
    axum::serve(listener, app)
        .with_graceful_shutdown(shutdown())
        .await
        .map_err(|e| e.to_string())
}

async fn shutdown() {
    let mut term = tokio::signal::unix::signal(tokio::signal::unix::SignalKind::terminate())
        .expect("SIGTERM handler");
    tokio::select! {
        _ = tokio::signal::ctrl_c() => {}
        _ = term.recv() => {}
    }
}

#[tokio::main]
async fn main() {
    if let Err(err) = run().await {
        eprintln!("daemon: {err}");
        std::process::exit(1);
    }
}
