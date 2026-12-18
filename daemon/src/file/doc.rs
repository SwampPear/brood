//! One file of a root, read and written as text, confined to the root.

use crate::utils::error::{Error, Result};
use std::io::Write;
use std::path::{Component, Path, PathBuf};

/// Larger than this is refused rather than opened in an editor.
pub const MAX_TEXT_BYTES: u64 = 2 * 1024 * 1024;

fn assert_plain(path: &str) -> Result<()> {
    let plain = Path::new(path)
        .components()
        .all(|part| matches!(part, Component::Normal(_)));
    if path.is_empty() || !plain {
        return Err(Error::Invalid(format!(
            "{path} is not a path in this folder."
        )));
    }
    Ok(())
}

/// Where a file not there yet goes, with the folders it needs made; refused as `resolve` refuses.
fn resolve_new(dir: &Path, path: &str) -> Result<PathBuf> {
    assert_plain(path)?;
    let root = dir.canonicalize()?;
    let file = root.join(path);
    let folder = file.parent().unwrap_or(&root);
    // The nearest folder already there says where a link leads before anything is made through it.
    let there = folder.ancestors().find_map(|one| one.canonicalize().ok());
    if !there.is_some_and(|one| one.starts_with(&root)) {
        return Err(Error::Invalid(format!("{path} is outside this folder.")));
    }
    std::fs::create_dir_all(folder)?;
    Ok(file)
}

fn assert_fits(path: &str, text: &str) -> Result<()> {
    if text.len() as u64 > MAX_TEXT_BYTES {
        return Err(Error::Invalid(format!(
            "{path} would be too large to save."
        )));
    }
    Ok(())
}

/// The root and what `path` names inside it, with every link followed; refused as `resolve` refuses, whatever it is.
fn resolve_any(dir: &Path, path: &str) -> Result<(PathBuf, PathBuf)> {
    assert_plain(path)?;
    let root = dir.canonicalize()?;
    let there = match root.join(path).canonicalize() {
        Ok(there) => there,
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => {
            return Err(Error::NotFound(format!("{path} is not there.")))
        }
        Err(e) => return Err(e.into()),
    };
    if !there.starts_with(&root) {
        return Err(Error::Invalid(format!("{path} is outside this folder.")));
    }
    Ok((root, there))
}

/// The file `path` names inside `dir`, with every link followed; a path that is absolute, climbs with `..`, or ends outside `dir` by a link is refused.
pub fn resolve(dir: &Path, path: &str) -> Result<PathBuf> {
    let (_, file) = resolve_any(dir, path)?;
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
    assert_fits(path, text)?;
    let folder = file.parent().unwrap_or(dir);
    let mut temp = tempfile::NamedTempFile::new_in(folder)?;
    temp.write_all(text.as_bytes())?;
    temp.as_file()
        .set_permissions(file.metadata()?.permissions())?;
    temp.persist(&file).map_err(|e| Error::Io(e.error))?;
    Ok(())
}

/// Makes a file that is not there yet; a name taken is refused.
pub fn create_text(dir: &Path, path: &str, text: &str) -> Result<()> {
    assert_fits(path, text)?;
    let file = resolve_new(dir, path)?;
    match std::fs::File::create_new(&file) {
        Ok(mut made) => Ok(made.write_all(text.as_bytes())?),
        Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => {
            Err(Error::Taken(format!("{path} is taken.")))
        }
        Err(e) => Err(e.into()),
    }
}

/// Makes a folder that is not there yet, and the folders it goes in; a name taken is refused.
pub fn create_folder(dir: &Path, path: &str) -> Result<()> {
    let folder = resolve_new(dir, path)?;
    match std::fs::create_dir(&folder) {
        Ok(()) => Ok(()),
        Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => {
            Err(Error::Taken(format!("{path} is taken.")))
        }
        Err(e) => Err(e.into()),
    }
}

/// Moves a file within its root; a name another file has is refused.
pub fn move_file(dir: &Path, from: &str, to: &str) -> Result<()> {
    let file = resolve(dir, from)?;
    let target = resolve_new(dir, to)?;
    // On a disk that ignores case, a name that differs only in case finds the file itself.
    let itself = target.canonicalize().is_ok_and(|there| there == file);
    if target.symlink_metadata().is_ok() && !itself {
        return Err(Error::Taken(format!("{to} is taken.")));
    }
    Ok(std::fs::rename(dir.join(from), target)?)
}

fn is_link(named: &Path) -> Result<bool> {
    Ok(named.symlink_metadata()?.is_symlink())
}

/// Deletes a file. A link is deleted rather than what it leads to, a link to a folder too, since the tree shows one as a file.
pub fn delete_file(dir: &Path, path: &str) -> Result<()> {
    let named = dir.join(path);
    let (_, there) = resolve_any(dir, path)?;
    if !there.is_file() && !is_link(&named)? {
        return Err(Error::Invalid(format!("{path} is not a file.")));
    }
    Ok(std::fs::remove_file(named)?)
}

/// Deletes a folder and everything in it; a folder `kept` names, or one inside it, is refused. A link is deleted rather than what it leads to.
pub fn delete_folder(dir: &Path, path: &str, kept: &[&str]) -> Result<()> {
    let (root, folder) = resolve_any(dir, path)?;
    if !folder.is_dir() {
        return Err(Error::Invalid(format!("{path} is not a folder.")));
    }
    // Compared once canonical, so `.Repos` on a disk that ignores case is kept too.
    let is_kept = kept
        .iter()
        .filter_map(|one| root.join(one).canonicalize().ok())
        .any(|one| folder.starts_with(one));
    if is_kept {
        return Err(Error::Invalid(format!("{path} cannot be deleted here.")));
    }
    let named = dir.join(path);
    if is_link(&named)? {
        return Ok(std::fs::remove_file(named)?);
    }
    Ok(std::fs::remove_dir_all(named)?)
}
