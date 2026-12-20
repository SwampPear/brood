//! The processes running on the machine.

use std::path::Path;
use std::process::Command;

/// Whether a process started with these words runs `program`, which a launcher may run as its first argument, as node does, or hand to a binary of its own named for it, as muse does with muse-bin-<version>.
fn runs<'a>(words: impl Iterator<Item = &'a str>, program: &str) -> bool {
    words.take(2).any(|word| {
        let name = Path::new(word).file_name().unwrap_or_default();
        name.to_string_lossy()
            .strip_prefix(program)
            .is_some_and(|rest| rest.is_empty() || rest.starts_with('-'))
    })
}

/// Whether a process in this group runs `program`; no when processes cannot be listed.
pub fn running_in_group(group: i32, program: &str) -> bool {
    let Ok(listed) = Command::new("ps").args(["-axo", "pgid=,args="]).output() else {
        return false;
    };
    String::from_utf8_lossy(&listed.stdout).lines().any(|line| {
        let mut words = line.split_whitespace();
        words.next().and_then(|word| word.parse().ok()) == Some(group) && runs(words, program)
    })
}
