use serde::{Deserialize, Serialize};
use std::time::Instant;

#[derive(Serialize, Deserialize)]
pub struct Status {
    pub version: String,
    pub uptime_seconds: u64,
}

#[derive(Clone)]
pub struct App {
    started_at: Instant,
}

impl Default for App {
    fn default() -> Self {
        Self {
            started_at: Instant::now(),
        }
    }
}

impl App {
    pub fn status(&self) -> Status {
        Status {
            version: env!("CARGO_PKG_VERSION").into(),
            uptime_seconds: self.started_at.elapsed().as_secs(),
        }
    }
}
