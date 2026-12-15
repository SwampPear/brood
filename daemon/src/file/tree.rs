use crate::project::{Root, PROJECT_ROOT};
use crate::utils::error::{Error, Result};
use ignore::WalkBuilder;
use serde::Serialize;
use std::collections::HashMap;
use std::path::Path;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
pub enum Kind {
    #[serde(rename = "file")]
    File,
    #[serde(rename = "dir")]
    Folder,
}

/// One file or folder; a folder holds its `children` and a file has none.
#[derive(Debug, Clone, PartialEq, Serialize)]
pub struct Entry {
    pub kind: Kind,
    pub path: String, // From the folder that was read, with slashes.
    pub name: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub children: Option<Vec<Entry>>,
}

pub struct ReadOptions<'a> {
    pub gitignore: bool, // Leaves out what the folder's .gitignore files name, as git does; it is no repo's own checkout that needs it, so a folder of notes does not.
    pub leave_out: &'a [&'a str], // Paths from the folder that are not shown, nor read.
}

/// Git's own folder and the file Finder leaves in each folder it opens; every other dot name is shown.
fn hidden_from_tree(name: &str) -> bool {
    name == ".git" || name == ".DS_Store"
}

/// Reads a folder whole: folders first, then by name without regard to case. A link is a file and is not followed. A folder that cannot be read fails the whole read.
pub fn read_tree(dir: &Path, options: &ReadOptions) -> Result<Vec<Entry>> {
    let leave_out: Vec<String> = options
        .leave_out
        .iter()
        .map(|path| path.to_string())
        .collect();
    let root = dir.to_path_buf();
    let walk = WalkBuilder::new(dir)
        .hidden(false)
        .ignore(false)
        .parents(false)
        .git_global(false)
        .git_ignore(options.gitignore)
        .git_exclude(options.gitignore)
        .require_git(false)
        .follow_links(false)
        .filter_entry(move |item| {
            let Ok(relative) = item.path().strip_prefix(&root) else {
                return true;
            };
            let shown = relative.to_string_lossy().replace('\\', "/");
            !hidden_from_tree(&item.file_name().to_string_lossy()) && !leave_out.contains(&shown)
        })
        .build();
    let mut folders: HashMap<String, Vec<Entry>> = HashMap::new();
    for item in walk {
        let item = item.map_err(|e| Error::Io(std::io::Error::other(e)))?;
        let Ok(relative) = item.path().strip_prefix(dir) else {
            continue;
        };
        let path = relative.to_string_lossy().replace('\\', "/");
        if path.is_empty() {
            continue;
        }
        let parent = path.rsplit_once('/').map_or("", |(parent, _)| parent);
        let is_folder = item.file_type().is_some_and(|kind| kind.is_dir());
        folders.entry(parent.to_string()).or_default().push(Entry {
            kind: if is_folder { Kind::Folder } else { Kind::File },
            name: item.file_name().to_string_lossy().into_owned(),
            path,
            children: None,
        });
    }
    Ok(assemble("", &mut folders))
}

fn assemble(folder: &str, folders: &mut HashMap<String, Vec<Entry>>) -> Vec<Entry> {
    let mut entries = folders.remove(folder).unwrap_or_default();
    for entry in &mut entries {
        if entry.kind == Kind::Folder {
            entry.children = Some(assemble(&entry.path, folders));
        }
    }
    entries.sort_by_cached_key(|entry| (entry.kind == Kind::File, entry.name.to_lowercase()));
    entries
}

/// A root's files: a repo's checkout is read as git would list it, the project's own notes with its repos and its context folder left out, since those are roots of their own.
pub fn read_root(root: &Root) -> Result<Vec<Entry>> {
    if root.name == PROJECT_ROOT {
        read_tree(
            &root.dir,
            &ReadOptions {
                gitignore: false,
                leave_out: &[crate::project::REPOS_FOLDER, crate::project::CONTEXT_FOLDER],
            },
        )
    } else {
        read_tree(
            &root.dir,
            &ReadOptions {
                gitignore: true,
                leave_out: &[],
            },
        )
    }
}
