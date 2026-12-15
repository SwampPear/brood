//! The brood daemon: the one backend that runs locally on the machine.

use axum::{extract::State, routing::get, Json, Router};
use brood_daemon::config::{Config, Store};
use brood_daemon::utils::error::{Error, Result};
use serde_json::{json, Value};
use std::net::SocketAddr;
use std::sync::Arc;

const DEFAULT_PORT: u16 = 4000;

fn port() -> Result<u16> {
    match std::env::var("BROOD_PORT") {
        Err(_) => Ok(DEFAULT_PORT),
        Ok(raw) => raw
            .parse::<u16>()
            .ok()
            .filter(|port| *port >= 1)
            .ok_or_else(|| Error::Invalid(format!("BROOD_PORT {raw:?} is not a port"))),
    }
}

async fn health() -> Json<Value> {
    Json(json!({ "ok": true }))
}

async fn config(State(store): State<Arc<Store>>) -> Json<Config> {
    Json(store.config())
}

async fn run() -> Result<()> {
    let port = port()?;
    let store = Arc::new(Store::open_default()?);
    if let Some(aside) = &store.set_aside {
        eprintln!(
            "daemon: {} would not parse; it was moved to {} and the defaults are in use",
            store.file.display(),
            aside.display()
        );
    }
    let app = Router::new()
        .route("/api/health", get(health))
        .route("/api/config", get(config))
        .with_state(store);
    let address = SocketAddr::from(([127, 0, 0, 1], port)); // Local only: never listen beyond loopback.
    let listener = tokio::net::TcpListener::bind(address).await?;
    println!("brood daemon listening on {address}");
    axum::serve(listener, app)
        .with_graceful_shutdown(shutdown())
        .await?;
    Ok(())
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
