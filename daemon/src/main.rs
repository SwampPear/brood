//! The brood daemon: the one backend that runs locally on the machine.

use brood_daemon::api::{router, web_origins, AppState};
use brood_daemon::config::Store;
use brood_daemon::utils::error::{Error, Result};
use brood_daemon::watch::Watcher;
use std::net::SocketAddr;
use std::path::Path;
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
    let origins = web_origins(&std::env::var("BROOD_WEB_ORIGINS").unwrap_or_default());
    let watcher = Arc::new(Watcher::new());
    if let Some(project) = store.config().open_project {
        if let Err(err) = watcher.follow(Some(Path::new(&project))) {
            eprintln!("daemon: {project} is not watched: {err}");
        }
    }
    let app = router(
        AppState {
            store,
            watcher: watcher.clone(),
        },
        origins,
    );
    let address = SocketAddr::from(([127, 0, 0, 1], port)); // Local only: never listen beyond loopback.
    let listener = tokio::net::TcpListener::bind(address).await?;
    println!("brood daemon listening on {address}");
    axum::serve(listener, app)
        .with_graceful_shutdown(async move {
            shutdown().await;
            watcher.close(); // Ends each page's feed, which would otherwise hold the shutdown open.
        })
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
