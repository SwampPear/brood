//! The `key: value` lines a markdown file can open with, between two lines of `---`.

use std::collections::BTreeMap;

fn unquoted(value: &str) -> &str {
    for quote in ['"', '\''] {
        if let Some(inner) = value
            .strip_prefix(quote)
            .and_then(|rest| rest.strip_suffix(quote))
        {
            return inner;
        }
    }
    value
}

/// A file's frontmatter and the text under it, or None when it has none. Only flat keys are read: an indented line or a list's item belongs to the key above it and is passed over.
pub fn read(text: &str) -> Option<(BTreeMap<String, String>, &str)> {
    let mut lines = text.split_inclusive('\n');
    let first = lines.next()?;
    if first.trim_end() != "---" {
        return None;
    }
    let mut keys = BTreeMap::new();
    let mut read = first.len();
    for line in lines {
        read += line.len();
        if line.trim_end() == "---" {
            return Some((keys, &text[read..]));
        }
        if line.starts_with([' ', '\t', '-', '#']) {
            continue;
        }
        if let Some((key, value)) = line.split_once(':') {
            keys.insert(key.trim().to_owned(), unquoted(value.trim()).to_owned());
        }
    }
    None
}
