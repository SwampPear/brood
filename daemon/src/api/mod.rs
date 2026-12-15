//! The daemon's HTTP routes, one module per concern.

mod config;
mod doc;
mod events;
mod folders;
mod health;
mod profiles;
mod projects;
mod tree;

use crate::config::Store;
use crate::events::Events;
use crate::watch::Watcher;
use axum::{
    http::HeaderValue,
    routing::{delete, get, post, put},
    Router,
};
use std::sync::Arc;
use tower_http::cors::{AllowOrigin, CorsLayer};

/// What every route can reach.
#[derive(Clone)]
pub struct AppState {
    pub store: Arc<Store>,
    pub events: Arc<Events>,
    pub watcher: Arc<Watcher>,
}

impl AppState {
    pub fn new(store: Store) -> AppState {
        let events = Arc::new(Events::new());
        AppState {
            store: Arc::new(store),
            watcher: Arc::new(Watcher::new(events.clone())),
            events,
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

/// Every route, answering only a page on one of `origins`: the site and the daemon listen on ports of their own, so a page can reach the daemon only through CORS.
pub fn router(state: AppState, origins: Vec<HeaderValue>) -> Router {
    Router::new()
        .route("/api/health", get(health::health))
        .route("/api/config", get(config::config))
        .route("/api/profiles/{name}", put(profiles::update))
        .route("/api/projects", get(projects::list))
        .route("/api/projects", post(projects::create))
        .route("/api/projects", delete(projects::delete))
        .route("/api/projects/open", put(projects::open))
        .route("/api/projects/rename", put(projects::rename))
        .route("/api/folders/choose", post(folders::choose))
        .route("/api/tree", get(tree::tree))
        .route("/api/doc", get(doc::read))
        .route("/api/doc", put(doc::write))
        .route("/api/doc/image", get(doc::image))
        .route("/api/events", get(events::events))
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
        .with_state(state)
}
