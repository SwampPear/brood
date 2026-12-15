//! The escape sequences that pass between a terminal and the program it runs.

use regex::Regex;
use std::sync::LazyLock;

/// The start of an OSC payload is enough to tell a notification from a title or a progress report.
const OSC_KEPT: usize = 16;

/// What a terminal sends without a key being pressed: focus changes, mouse reports, and its answers to a program's queries (cursor position, device attributes, modes, colours, capabilities).
static TERMINAL_REPORT: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(concat!(
        r"^(?:",
        r"\x1b\[[IO]",
        r"|\x1b\[<\d+;\d+;\d+[Mm]",
        r"|\x1b\[M[\x20-\u{ff}]{3}",
        r"|\x1b\[\d+;\d+R",
        r"|\x1b\[[?>][\d;]*c",
        r"|\x1b\[\?[\d;]*\$y",
        r"|\x1b\[\?\d*u",
        r"|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)",
        r"|\x1bP[^\x1b]*\x1b\\",
        r")+$"
    ))
    .expect("a valid pattern")
});

#[derive(Default)]
enum Escape {
    #[default]
    Plain,
    Begun,
    Osc,
    OscEnding,
}

/// ConEmu numbers its own OSC 9 extensions, progress (9;4) and the working folder (9;9) among them; a notification is text.
fn is_conemu_code(text: &[u8]) -> bool {
    let digits = text.iter().take_while(|char| char.is_ascii_digit()).count();
    digits > 0 && matches!(text.get(digits), None | Some(b';'))
}

/// Finds where a program asks for the person: a bell, or an OSC 9 or OSC 777 notification. A bell that ends an OSC is its terminator. It reads a stream in pieces, so a sequence may span reads.
#[derive(Default)]
pub struct Attention {
    escape: Escape,
    payload: Vec<u8>,
}

impl Attention {
    fn end_osc(&mut self) -> bool {
        self.escape = Escape::Plain;
        match self.payload.strip_prefix(b"9;") {
            Some(text) => !is_conemu_code(text),
            None => self.payload.starts_with(b"777;notify"),
        }
    }

    /// Reads the next piece of the stream and answers whether it asked for the person.
    pub fn scan(&mut self, data: &[u8]) -> bool {
        let mut called = false;
        for &char in data {
            match (&self.escape, char) {
                (Escape::Plain, 0x1b) => self.escape = Escape::Begun,
                (Escape::Plain, 0x07) => called = true,
                (Escape::Plain, _) => {}
                (Escape::Begun, b']') => {
                    self.escape = Escape::Osc;
                    self.payload.clear();
                }
                (Escape::Begun, _) => self.escape = Escape::Plain,
                (Escape::Osc, 0x07) => called |= self.end_osc(),
                (Escape::Osc, 0x1b) => self.escape = Escape::OscEnding,
                (Escape::Osc, _) if self.payload.len() < OSC_KEPT => self.payload.push(char),
                (Escape::Osc, _) => {}
                (Escape::OscEnding, b'\\') => called |= self.end_osc(),
                (Escape::OscEnding, _) => self.escape = Escape::Plain,
            }
        }
        called
    }
}

/// Whether data is only what a terminal sends on its own, never a key.
pub fn is_terminal_report(data: &str) -> bool {
    TERMINAL_REPORT.is_match(data)
}
