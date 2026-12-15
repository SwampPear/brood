//! The extensions brood ships with: each a folder of web files under one directory, with a brood.json that says what it shows.

use crate::utils::error::{Error, Result};
use serde::{Deserialize, Serialize};
use serde_json::Value;
use std::path::Path;

const MANIFEST_FILE: &str = "brood.json";

/// What an extension's page imports to reach brood, served at `/extensions.js`.
pub const SDK: &str = include_str!("sdk.js");

/// A page shown in place of brood's editor for every file with one of its extensions.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct FileHandler {
    pub extensions: Vec<String>, // Lower case, with no dot.
    pub entry: String,           // From the extension's folder.
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Setting {
    pub id: String,
    pub default: Value,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Extension {
    pub name: String, // Its folder's name too, which is where its files are served from.
    pub files: Vec<FileHandler>,
    #[serde(default)]
    pub settings: Vec<Setting>,
}

fn read_extension(folder: &Path) -> Result<Extension> {
    let manifest = folder.join(MANIFEST_FILE);
    let refused = |why: String| Error::Invalid(format!("{}: {why}", manifest.display()));
    let extension: Extension =
        serde_json::from_slice(&std::fs::read(&manifest).map_err(|e| refused(e.to_string()))?)
            .map_err(|e| refused(e.to_string()))?;
    if folder.file_name() != Some(extension.name.as_ref()) {
        return Err(refused(format!(
            "it is named {:?}, which is not its folder's name.",
            extension.name
        )));
    }
    Ok(extension)
}

/// Every extension in `dir`, by name. One whose manifest is missing or wrong fails the whole read, since they are all brood's own.
pub fn read_extensions(dir: &Path) -> Result<Vec<Extension>> {
    let mut extensions = vec![];
    for item in std::fs::read_dir(dir)? {
        let item = item?;
        if item.file_type()?.is_dir() {
            extensions.push(read_extension(&item.path())?);
        }
    }
    extensions.sort_by(|one, other| one.name.cmp(&other.name));
    Ok(extensions)
}
