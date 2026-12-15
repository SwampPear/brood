use super::error::Result;
use serde::Serialize;
use std::io::Write;
use std::path::Path;

/// Renames a temporary file over the target, so a reader never finds it half written.
pub fn write_json<T: Serialize>(file: &Path, value: &T) -> Result<()> {
    let mut body = serde_json::to_vec_pretty(value)?;
    body.push(b'\n');
    let dir = file.parent().unwrap_or_else(|| Path::new("."));
    std::fs::create_dir_all(dir)?;
    let mut temporary = tempfile::NamedTempFile::new_in(dir)?;
    temporary.write_all(&body)?;
    temporary.persist(file).map_err(|e| e.error)?;
    Ok(())
}
