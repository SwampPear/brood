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

fn read_markdown_files_under(
    dir: &Path,
    prefix: &str,
    files: &mut Vec<(String, String)>,
) -> Result<()> {
    let Some(found) = if_present(std::fs::read_dir(dir))? else {
        return Ok(());
    };
    for item in found {
        let path = item?.path();
        let Some(file_name) = path.file_name().and_then(|name| name.to_str()) else {
            continue;
        };
        if file_name.starts_with('.') {
            continue;
        }
        if path.is_dir() {
            read_markdown_files_under(&path, &format!("{prefix}{file_name}/"), files)?;
            continue;
        }
        let (Some(stem), Some("md")) = (
            path.file_stem().and_then(|stem| stem.to_str()),
            path.extension().and_then(|extension| extension.to_str()),
        ) else {
            continue;
        };
        if !path.is_file() {
            continue;
        }
        let text = String::from_utf8_lossy(&std::fs::read(&path)?).into_owned();
        files.push((format!("{prefix}{stem}"), text));
    }
    Ok(())
}

/// The name and the text of each markdown file in a folder or the folders in it, by name: its path from the folder without `.md`, such as `ops/tidy`. None when there is no folder; a hidden file or folder is left out.
pub fn read_markdown_files(dir: &Path) -> Result<Vec<(String, String)>> {
    let mut files = vec![];
    read_markdown_files_under(dir, "", &mut files)?;
    files.sort();
    Ok(files)
}
