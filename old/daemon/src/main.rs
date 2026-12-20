//! The brood daemon: the one backend that runs locally on the machine.

use brood_daemon::api::{
    local_url, own_origins, router, trigger_hooks, web_origins, AppState, DEFAULT_PORT,
};
use brood_daemon::config::Store;
use brood_daemon::utils::error::{Error, Result};
use std::net::SocketAddr;
use std::path::{Path, PathBuf};
use std::time::Duration;

const GITHUB_POLL_SECONDS: u64 = 60;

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

fn github_poll_every() -> Result<Duration> {
    let seconds = match std::env::var("BROOD_GITHUB_POLL_SECONDS") {
        Err(_) => GITHUB_POLL_SECONDS,
        Ok(raw) => raw
            .parse::<u64>()
            .ok()
            .filter(|seconds| *seconds >= 1)
            .ok_or_else(|| {
                Error::Invalid(format!(
                    "BROOD_GITHUB_POLL_SECONDS {raw:?} is not a number of seconds"
                ))
            })?,
    };
    Ok(Duration::from_secs(seconds))
}

fn site_dir() -> Result<Option<PathBuf>> {
    match std::env::var_os("BROOD_SITE_DIR").map(PathBuf::from) {
        Some(dir) if !dir.join("index.html").is_file() => Err(Error::Invalid(format!(
            "BROOD_SITE_DIR {dir:?} holds no built site"
        ))),
        dir => Ok(dir),
    }
}

async fn run() -> Result<()> {
    let port = port()?;
    let github_poll_every = github_poll_every()?;
    let state = AppState {
        url: local_url(port),
        extensions_dir: std::env::var_os("BROOD_EXTENSIONS_DIR").map(PathBuf::from),
        site_dir: site_dir()?,
        ..AppState::new(Store::open_default()?)
    };
    let store = &state.store;
    if let Some(aside) = &store.set_aside {
        eprintln!(
            "daemon: {} would not parse; it was moved to {} and the defaults are in use",
            store.file.display(),
            aside.display()
        );
    }
    let mut origins = web_origins(&std::env::var("BROOD_WEB_ORIGINS").unwrap_or_default());
    if state.site_dir.is_some() {
        origins.extend(own_origins(port));
    }
    if let Some(project) = store.config().open_project {
        if let Err(err) = state.watcher.follow(Some(Path::new(&project))) {
            eprintln!("daemon: {project} is not watched: {err}");
        }
    }
    let app = router(state.clone(), origins);
    let address = SocketAddr::from(([127, 0, 0, 1], port)); // Local only: never listen beyond loopback.
    let listener = tokio::net::TcpListener::bind(address).await?;
    println!("brood daemon listening on {address}");
    let (triggers, hooks) = (state.triggers.clone(), trigger_hooks(state.clone()));
    let watching = tokio::spawn(async move { triggers.watch(github_poll_every, hooks).await });
    axum::serve(listener, app)
        .with_graceful_shutdown(async move {
            shutdown().await;
            state.events.close(); // Ends each page's feed, which would otherwise hold the shutdown open.
            state.watcher.close();
            let _ = watching.await; // So no agent is started once the shells are closed.
            state.shells.close(); // A shell is in a session of its own, so it would be left running.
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
