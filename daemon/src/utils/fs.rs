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

/// Reads a missing file or folder as None, so a caller can treat "not there" as an answer and still pass every other failure on.
pub fn if_present<T>(result: std::io::Result<T>) -> std::io::Result<Option<T>> {
    match result {
        Ok(value) => Ok(Some(value)),
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => Ok(None),
        Err(e) => Err(e),
    }
}

/// The name and the text of each markdown file directly in a folder, by name; none when there is no folder.
pub fn read_markdown_files(dir: &Path) -> Result<Vec<(String, String)>> {
    let Some(found) = if_present(std::fs::read_dir(dir))? else {
        return Ok(vec![]);
    };
    let mut files = vec![];
    for item in found {
        let path = item?.path();
        let (Some(name), Some("md")) = (
            path.file_stem().and_then(|stem| stem.to_str()),
            path.extension().and_then(|extension| extension.to_str()),
        ) else {
            continue;
        };
        if name.starts_with('.') || !path.is_file() {
            continue;
        }
        let text = String::from_utf8_lossy(&std::fs::read(&path)?).into_owned();
        files.push((name.to_owned(), text));
    }
    files.sort();
    Ok(files)
}
