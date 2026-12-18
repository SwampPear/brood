//! The daemon's HTTP routes, one module per concern.

mod agents;
mod automations;
mod branches;
mod config;
mod doc;
mod events;
mod extensions;
mod folders;
mod guards;
mod health;
mod inbox;
mod mcp;
mod models;
mod profiles;
mod projects;
mod repos;
mod site;
mod terminals;
mod tree;

pub use automations::trigger_hooks;

use crate::a2a::{Broker, Hooks};
use crate::agent::{Limits, Runner};
use crate::automation;
use crate::config::Store;
use crate::events::Events;
use crate::github::GitHub;
use crate::inbox::Inbox;
use crate::models::Models;
use crate::terminal::Shells;
use crate::utils::blocking::blocking;
use crate::watch::Watcher;
use axum::{
    http::HeaderValue,
    middleware::{from_fn, from_fn_with_state},
    routing::{any, delete, get, post, put},
    Router,
};
use std::path::{Path, PathBuf};
use std::sync::Arc;
use tower_http::cors::{AllowOrigin, CorsLayer};

/// The port the daemon listens on when it is not told one.
pub const DEFAULT_PORT: u16 = 4000;

/// How the agents' broker reaches the shells and the open profile.
fn hooks(shells: &Arc<Shells>, store: &Arc<Store>) -> Hooks {
    let (asked, nudged, store) = (shells.clone(), shells.clone(), store.clone());
    Hooks {
        project_of: Box::new(move |session| asked.project_of(session)),
        nudges_on: Box::new(move |agent| {
            store
                .config()
                .profile_open()
                .is_none_or(|profile| profile.nudges_on(agent))
        }),
        nudge: Box::new(move |session, line, still_wanted| {
            nudged.nudge(session, line, still_wanted)
        }),
    }
}

fn content_type(path: &Path) -> &'static str {
    match path.extension().and_then(|extension| extension.to_str()) {
        Some("html") => "text/html; charset=utf-8",
        Some("js") => "text/javascript; charset=utf-8",
        Some("css") => "text/css; charset=utf-8",
        Some("txt") => "text/plain; charset=utf-8",
        Some("json") => "application/json",
        Some("svg") => "image/svg+xml",
        Some("png") => "image/png",
        Some("ico") => "image/x-icon",
        Some("woff2") => "font/woff2",
        Some("ttf") => "font/ttf",
        _ => "application/octet-stream",
    }
}

pub fn local_url(port: u16) -> String {
    format!("http://127.0.0.1:{port}")
}

/// What every route can reach.
#[derive(Clone)]
pub struct AppState {
    pub store: Arc<Store>,
    pub events: Arc<Events>,
    pub watcher: Arc<Watcher>,
    pub shells: Arc<Shells>,
    pub broker: Arc<Broker>,
    pub inbox: Arc<Inbox>,
    pub runner: Arc<Runner>,
    pub triggers: Arc<automation::Triggers>,
    pub automations: Arc<automation::Runner>,
    pub models: Arc<Models>,
    /// Where a shell reaches the daemon.
    pub url: String,
    pub extensions_dir: Option<PathBuf>, // Where the built extensions are.
    pub site_dir: Option<PathBuf>,       // Where the built site is, when the daemon serves it.
}

impl AppState {
    pub fn new(store: Store) -> AppState {
        let events = Arc::new(Events::new());
        let store = Arc::new(store);
        let shells = Shells::new(events.clone());
        let inbox = Arc::new(Inbox::new(shells.clone(), events.clone()));
        let runner = Runner::new(
            shells.clone(),
            inbox.clone(),
            events.clone(),
            Limits::default(),
        );
        // Set beside the config.
        let models = Arc::new(Models::new(store.file.parent().unwrap_or(Path::new(""))));
        AppState {
            triggers: Arc::new(automation::Triggers::new(GitHub::new("gh"), events.clone())),
            automations: automation::Runner::new(
                runner.clone(),
                shells.clone(),
                models.clone(),
                events.clone(),
            ),
            runner,
            models,
            inbox,
            broker: Arc::new(Broker::new(hooks(&shells, &store))),
            store,
            watcher: Arc::new(Watcher::new(events.clone())),
            shells,
            url: local_url(DEFAULT_PORT),
            events,
            extensions_dir: None,
            site_dir: None,
        }
    }
}

/// The origins named in `BROOD_WEB_ORIGINS`, comma separated; a name that is not a header value is left out.
pub fn web_origins(raw: &str) -> Vec<HeaderValue> {
    raw.split(',')
        .filter_map(|origin| HeaderValue::from_str(origin.trim()).ok())
        .filter(|origin| !origin.is_empty())
        .collect()
}

/// The daemon's own origins, for the site it serves itself: a person may type either name.
pub fn own_origins(port: u16) -> Vec<HeaderValue> {
    web_origins(&format!("{},http://localhost:{port}", local_url(port)))
}

/// Every route, answering only a page on one of `origins`: a site on a port of its own can reach the daemon only through CORS, and one the daemon serves is listed for its terminal socket.
pub fn router(state: AppState, origins: Vec<HeaderValue>) -> Router {
    let listed = Arc::new(origins.clone());
    let terminal_socket = get(terminals::socket).layer(from_fn_with_state(
        listed.clone(),
        guards::only_listed_origins,
    ));
    Router::new()
        .route("/api/health", get(health::health))
        .route("/api/config", get(config::config))
        // Not under `/api/profiles/`, where it would hide a profile of the same name.
        .route("/api/profile", put(profiles::open))
        .route("/api/profiles", post(profiles::create))
        .route("/api/profiles/{name}", put(profiles::update))
        .route("/api/projects", get(projects::list))
        .route("/api/projects", post(projects::create))
        .route("/api/projects", delete(projects::delete))
        .route("/api/projects/open", put(projects::open))
        .route("/api/projects/rename", put(projects::rename))
        .route("/api/folders/choose", post(folders::choose))
        .route("/api/tree", get(tree::tree))
        .route("/api/repos", post(repos::create))
        .route("/api/branches", get(branches::list))
        .route("/api/branches", post(branches::create))
        .route("/api/worktrees", post(branches::open))
        .route("/api/worktrees", delete(branches::remove))
        .route("/api/doc", get(doc::read))
        .route("/api/doc", put(doc::write))
        .route("/api/doc", post(doc::create))
        .route("/api/doc", delete(doc::delete))
        .route("/api/doc/move", put(doc::relocate))
        .route("/api/doc/folder", post(doc::create_folder_at))
        .route("/api/doc/folder", delete(doc::delete_folder_at))
        .route("/api/doc/image", get(doc::image))
        .route("/api/terminals", get(terminals::list))
        .route("/api/terminals", delete(terminals::finish))
        .route("/api/terminals/socket", terminal_socket)
        .route("/api/terminal-agents", get(terminals::agents))
        .route("/api/agents", get(agents::list))
        .route("/api/agents/run", post(agents::run))
        .route("/api/automations", get(automations::list))
        .route("/api/automations/run", post(automations::run))
        .route("/api/automations/run", delete(automations::stop))
        .route("/api/models/settings", get(models::settings))
        .route("/api/models/settings", put(models::change))
        .route("/api/decide", post(models::decide))
        .route("/api/generate", post(models::generate))
        .route("/api/inbox", get(inbox::list))
        .route("/api/inbox", delete(inbox::dismiss))
        .route("/api/inbox/answer", post(inbox::answer))
        .route("/mcp/{token}", any(mcp::serve))
        .route("/api/events", get(events::events))
        .route("/api/extensions", get(extensions::list))
        .layer(
            CorsLayer::new()
                .allow_origin(AllowOrigin::list(origins))
                .allow_methods([
                    axum::http::Method::GET,
                    axum::http::Method::PUT,
                    axum::http::Method::POST,
                    axum::http::Method::DELETE,
                ])
                .allow_headers([axum::http::header::CONTENT_TYPE]),
        )
        .layer(from_fn_with_state(listed, guards::only_known_pages))
        // After the layers above, which would refuse a sandboxed page: these answer one themselves.
        .route("/extensions.js", get(extensions::sdk))
        .route("/extensions/{*path}", get(extensions::file))
        .fallback_service(get(site::file).with_state(state.clone()))
        .layer(from_fn(guards::only_this_computer))
        .with_state(state)
}
