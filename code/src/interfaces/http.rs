use crate::app::{App, Status};
use axum::{Json, Router, extract::State, routing::get};
use std::net::Ipv4Addr;
use tokio::net::TcpListener;

pub const DEFAULT_PORT: u16 = 4100;

async fn status(State(app): State<App>) -> Json<Status> {
    Json(app.status())
}

async fn wait_for_ctrl_c() {
    let _ = tokio::signal::ctrl_c().await;
}

pub fn router(app: App) -> Router {
    Router::new()
        .route("/api/status", get(status))
        .with_state(app)
}

pub async fn serve(app: App, port: u16) -> std::io::Result<()> {
    let listener = TcpListener::bind((Ipv4Addr::LOCALHOST, port)).await?;
    println!("brood is listening on http://{}", listener.local_addr()?);
    axum::serve(listener, router(app))
        .with_graceful_shutdown(wait_for_ctrl_c())
        .await
}
