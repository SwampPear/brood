//! The file the services write to, and how a failure points at it.

pub mod screen;
pub mod watch;

use std::fs::File;
use std::path::PathBuf;

pub struct Log {
    pub file: File,
    pub path: PathBuf,
}

impl Log {
    pub fn create() -> std::io::Result<Log> {
        let path = std::env::temp_dir().join(format!("brood-{}.log", std::process::id()));
        Ok(Log {
            file: File::create(&path)?,
            path,
        })
    }

    /// The cause, where the whole log is, and the log's last lines.
    pub fn failed(&self, cause: &str) -> String {
        let mut message = format!("{cause} (the whole log is in {})", self.path.display());
        if let Ok(text) = std::fs::read_to_string(&self.path) {
            let lines: Vec<&str> = text.trim_end().lines().collect();
            message.push_str("\n\n");
            message.push_str(&lines[lines.len().saturating_sub(40)..].join("\n"));
        }
        message
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::io::Write;

    #[test]
    fn a_failure_names_the_log_and_shows_its_last_lines() {
        let mut log = Log::create().unwrap();
        for n in 0..100 {
            writeln!(log.file, "line {n}").unwrap();
        }
        let message = log.failed("it broke");
        assert!(message.starts_with("it broke (the whole log is in "));
        assert!(message.ends_with("line 99"));
        assert!(!message.contains("line 59\n"));
        assert!(message.contains("line 60\n"));
        let _ = std::fs::remove_file(&log.path);
    }
}
