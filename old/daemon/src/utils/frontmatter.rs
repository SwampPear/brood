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

/// A file's frontmatter as it is written and the text under it, or None when it has none.
pub fn split(text: &str) -> Option<(&str, &str)> {
    let mut lines = text.split_inclusive('\n');
    let first = lines.next()?;
    if first.trim_end() != "---" {
        return None;
    }
    let mut read = first.len();
    for line in lines {
        if line.trim_end() == "---" {
            return Some((&text[first.len()..read], &text[read + line.len()..]));
        }
        read += line.len();
    }
    None
}

/// A file's frontmatter by its keys and the text under it, or None when it has none. Only flat keys are read: an indented line or a list's item belongs to the key above it and is passed over.
pub fn read(text: &str) -> Option<(BTreeMap<String, String>, &str)> {
    let (written, body) = split(text)?;
    let mut keys = BTreeMap::new();
    for line in written.lines() {
        if line.starts_with([' ', '\t', '-', '#']) {
            continue;
        }
        if let Some((key, value)) = line.split_once(':') {
            keys.insert(key.trim().to_owned(), unquoted(value.trim()).to_owned());
        }
    }
    Some((keys, body))
}
