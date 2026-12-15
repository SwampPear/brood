use super::AppState;
use crate::events::Event;
use axum::{
    extract::State,
    response::sse::{Event as Frame, KeepAlive, Sse},
};
use futures_util::{Stream, StreamExt};
use std::convert::Infallible;
use std::time::Duration;
use tokio_stream::wrappers::{errors::BroadcastStreamRecvError, BroadcastStream};

/// Each change the daemon publishes, as `{"type":"tree","root":...}` or `{"type":"resync"}`, until the page goes away or the daemon stops. The page sends nothing.
pub async fn events(
    State(state): State<AppState>,
) -> Sse<impl Stream<Item = std::result::Result<Frame, Infallible>>> {
    let mut closed = state.events.closed();
    let stream = BroadcastStream::new(state.events.subscribe())
        .map(|heard| match heard {
            Ok(event) => event,
            Err(BroadcastStreamRecvError::Lagged(_)) => Event::Resync,
        })
        .take_until(async move {
            let _ = closed.wait_for(|closed| *closed).await;
        })
        .map(|event| Ok(Frame::default().json_data(event).unwrap_or_default()));
    Sse::new(stream).keep_alive(KeepAlive::new().interval(Duration::from_secs(15)))
}
