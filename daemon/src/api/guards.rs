//! Who may reach the daemon: it listens on loopback only, yet any page the person visits can send requests there.

use crate::utils::net::is_this_computer;
use axum::{
    extract::{Request, State},
    http::{header, uri::Authority, HeaderMap, HeaderValue, StatusCode},
    middleware::Next,
    response::{IntoResponse, Response},
    Json,
};
use serde_json::json;
use std::sync::Arc;

fn refusal(reason: &str) -> Response {
    (StatusCode::FORBIDDEN, Json(json!({ "error": reason }))).into_response()
}

/// No `Host` is let through: only a browser can be tricked here, and one always sends it.
fn names_this_computer(headers: &HeaderMap) -> bool {
    headers.get(header::HOST).is_none_or(|host| {
        host.to_str()
            .ok()
            .and_then(|host| host.parse::<Authority>().ok())
            .is_some_and(|authority| is_this_computer(authority.host()))
    })
}

/// Refuses a page whose own name was pointed at 127.0.0.1 after it loaded: same-origin rules would let it read every answer.
pub async fn only_this_computer(request: Request, next: Next) -> Response {
    if names_this_computer(request.headers()) {
        next.run(request).await
    } else {
        refusal("The daemon answers only to localhost.")
    }
}

/// Refuses a page on an origin not listed. CORS alone only hides the answer: a POST without a body is sent without asking, and its route would still run. An `<img>` sends no origin but says it is cross-site, and an agent's curl sends neither.
pub async fn only_known_pages(
    State(origins): State<Arc<Vec<HeaderValue>>>,
    request: Request,
    next: Next,
) -> Response {
    let headers = request.headers();
    let known = match headers.get(header::ORIGIN) {
        Some(origin) => origins.contains(origin),
        None => headers
            .get("sec-fetch-site")
            .is_none_or(|site| site != "cross-site"),
    };
    if known {
        next.run(request).await
    } else {
        refusal("This page cannot reach brood.")
    }
}

/// Also refuses a request that names no origin, which `only_known_pages` lets through: the terminal socket opens a shell, and only a page on a listed origin may.
pub async fn only_listed_origins(
    State(origins): State<Arc<Vec<HeaderValue>>>,
    request: Request,
    next: Next,
) -> Response {
    let listed = request
        .headers()
        .get(header::ORIGIN)
        .is_some_and(|origin| origins.contains(origin));
    if listed {
        next.run(request).await
    } else {
        refusal("This origin cannot open a terminal.")
    }
}
