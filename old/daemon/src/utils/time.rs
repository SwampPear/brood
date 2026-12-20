use std::time::{SystemTime, UNIX_EPOCH};

/// Milliseconds since 1970, as the logs and the pages count time.
pub fn now() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_or(0, |since| since.as_millis() as u64)
}
