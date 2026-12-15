//! One file of a root, read and written as text, confined to the root.

use crate::utils::error::{Error, Result};
use std::io::Write;
use std::path::{Component, Path, PathBuf};

/// Larger than this is refused rather than opened in an editor.
pub const MAX_TEXT_BYTES: u64 = 2 * 1024 * 1024;

/// The file `path` names inside `dir`, with every link followed; a path that is absolute, climbs with `..`, or ends outside `dir` by a link is refused.
pub fn resolve(dir: &Path, path: &str) -> Result<PathBuf> {
    let relative = Path::new(path);
    let plain = relative
        .components()
        .all(|part| matches!(part, Component::Normal(_)));
    if path.is_empty() || !plain {
        return Err(Error::Invalid(format!(
            "{path} is not a path in this folder."
        )));
    }
    let root = dir.canonicalize()?;
    let file = match root.join(relative).canonicalize() {
        Ok(file) => file,
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => {
            return Err(Error::NotFound(format!("{path} is not there.")))
        }
        Err(e) => return Err(e.into()),
    };
    if !file.starts_with(&root) {
        return Err(Error::Invalid(format!("{path} is outside this folder.")));
    }
    if !file.is_file() {
        return Err(Error::Invalid(format!("{path} is not a file.")));
    }
    Ok(file)
}

/// A file's text; one too large, or not UTF-8, is refused.
pub fn read_text(dir: &Path, path: &str) -> Result<String> {
    let file = resolve(dir, path)?;
    if file.metadata()?.len() > MAX_TEXT_BYTES {
        return Err(Error::Invalid(format!(
            "{path} is too large to open: the limit is {} MiB.",
            MAX_TEXT_BYTES / 1024 / 1024
        )));
    }
    String::from_utf8(std::fs::read(file)?)
        .map_err(|_| Error::Invalid(format!("{path} is not text.")))
}

/// Replaces a file's text: written beside it and renamed over it, so a crash leaves the old text and no half file.
pub fn write_text(dir: &Path, path: &str, text: &str) -> Result<()> {
    let file = resolve(dir, path)?;
    if text.len() as u64 > MAX_TEXT_BYTES {
        return Err(Error::Invalid(format!(
            "{path} would be too large to save."
        )));
    }
    let folder = file.parent().unwrap_or(dir);
    let mut temp = tempfile::NamedTempFile::new_in(folder)?;
    temp.write_all(text.as_bytes())?;
    temp.as_file()
        .set_permissions(file.metadata()?.permissions())?;
    temp.persist(&file).map_err(|e| Error::Io(e.error))?;
    Ok(())
}
