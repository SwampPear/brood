//! What a shell has said, kept so a page coming back can be shown it.

const SCROLLBACK: usize = 256 * 1024;
/// A line longer than this is cut rather than dropped.
const LONGEST_LINE: usize = 4096;

#[derive(Default)]
pub struct Backlog {
    said: String,
}

impl Backlog {
    /// The last scrollback of what was said, cut on a line where it can be, so a replay does not open mid-line.
    fn tail(&self) -> &str {
        if self.said.len() <= SCROLLBACK {
            return &self.said;
        }
        let kept = &self.said[self.said.ceil_char_boundary(self.said.len() - SCROLLBACK)..];
        match kept.find('\n') {
            Some(line) if line <= LONGEST_LINE => &kept[line + 1..],
            _ => kept,
        }
    }

    pub fn push(&mut self, said: &str) {
        self.said.push_str(said);
        // Trimmed only at twice the size kept, so a flood does not move the whole of it on every read.
        if self.said.len() > 2 * SCROLLBACK {
            self.said = self.tail().to_owned();
        }
    }

    pub fn replay(&self) -> String {
        self.tail().to_owned()
    }
}

/// Takes the whole characters out of what was read, leaving a trailing incomplete one for the next read: a read ends wherever the kernel had bytes. Bytes that can begin nothing valid are replaced, so they cannot stall everything behind them.
pub fn take_characters(read: &mut Vec<u8>) -> String {
    let incomplete = read.utf8_chunks().last().map_or(0, |last| {
        let cut_short = std::str::from_utf8(last.invalid()).is_err_and(|e| e.error_len().is_none());
        if cut_short {
            last.invalid().len()
        } else {
            0
        }
    });
    let rest = read.split_off(read.len() - incomplete);
    let whole = std::mem::replace(read, rest);
    String::from_utf8_lossy(&whole).into_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_character_split_across_reads_arrives_whole() {
        let mut read = "a─".as_bytes()[..3].to_vec();
        assert_eq!(take_characters(&mut read), "a");
        read.push("─".as_bytes()[2]);
        assert_eq!(take_characters(&mut read), "─");
        assert!(read.is_empty());
    }

    #[test]
    fn a_byte_that_begins_nothing_does_not_wait() {
        let mut read = vec![b'a', 0xff];
        assert_eq!(take_characters(&mut read), "a\u{fffd}");
        assert!(read.is_empty());
    }

    #[test]
    fn a_long_backlog_is_cut_on_a_line() {
        let mut backlog = Backlog::default();
        for index in 0..60_000 {
            backlog.push(&format!("line {index}\n"));
        }
        let replay = backlog.replay();
        assert!(replay.len() <= SCROLLBACK);
        assert!(replay.starts_with("line "));
        assert!(replay.ends_with("line 59999\n"));
    }
}
