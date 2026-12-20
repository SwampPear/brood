use brood_daemon::file::*;
use std::path::Path;

fn write(dir: &Path, files: &[&str]) {
    for file in files {
        let path = dir.join(file);
        if file.ends_with('/') {
            std::fs::create_dir_all(path).unwrap();
        } else {
            std::fs::create_dir_all(path.parent().unwrap()).unwrap();
            std::fs::write(path, "x").unwrap();
        }
    }
}

const NOTES: ReadOptions = ReadOptions {
    gitignore: false,
    leave_out: &[],
};
const REPO: ReadOptions = ReadOptions {
    gitignore: true,
    leave_out: &[],
};

fn paths(entries: &[Entry], into: &mut Vec<String>) {
    for entry in entries {
        into.push(entry.path.clone());
        paths(entry.children.as_deref().unwrap_or(&[]), into);
    }
}

fn all(entries: &[Entry]) -> Vec<String> {
    let mut found = vec![];
    paths(entries, &mut found);
    found
}

#[test]
fn folders_come_first_then_names_without_regard_to_case() {
    let dir = tempfile::tempdir().unwrap();
    write(
        dir.path(),
        &["b.md", "A.md", "zeta/z.md", "alpha/a.md", "c.md"],
    );
    let top: Vec<_> = read_tree(dir.path(), &NOTES)
        .unwrap()
        .iter()
        .map(|e| e.name.clone())
        .collect();
    assert_eq!(top, ["alpha", "zeta", "A.md", "b.md", "c.md"]);
}

#[test]
fn a_folder_holds_its_children_and_a_file_holds_none() {
    let dir = tempfile::tempdir().unwrap();
    write(dir.path(), &["docs/a.md", "empty/"]);
    let entries = read_tree(dir.path(), &NOTES).unwrap();
    assert_eq!(entries[1].kind, Kind::Folder);
    assert_eq!(entries[1].children.as_ref().unwrap().len(), 0);
    let docs = &entries[0];
    assert_eq!(docs.path, "docs");
    assert_eq!(docs.children.as_ref().unwrap()[0].path, "docs/a.md");
    assert!(docs.children.as_ref().unwrap()[0].children.is_none());
}

#[test]
fn git_and_finder_files_are_hidden_and_every_other_dot_name_is_shown() {
    let dir = tempfile::tempdir().unwrap();
    write(
        dir.path(),
        &[
            ".git/HEAD",
            ".DS_Store",
            "sub/.DS_Store",
            ".gitignore",
            ".env",
            ".github/ci.yml",
        ],
    );
    assert_eq!(
        all(&read_tree(dir.path(), &NOTES).unwrap()),
        [".github", ".github/ci.yml", "sub", ".env", ".gitignore"]
    );
}

#[test]
fn a_repo_leaves_out_what_its_gitignore_names_and_does_not_read_inside() {
    let dir = tempfile::tempdir().unwrap();
    write(
        dir.path(),
        &[
            ".gitignore",
            "node_modules/pkg/index.js",
            "src/main.rs",
            "src/debug.log",
            "src/.gitignore",
        ],
    );
    std::fs::write(dir.path().join(".gitignore"), "node_modules/\n*.log\n").unwrap();
    std::fs::write(dir.path().join("src/.gitignore"), "main.rs\n").unwrap();
    assert_eq!(
        all(&read_tree(dir.path(), &REPO).unwrap()),
        ["src", "src/.gitignore", ".gitignore"]
    );
}

#[test]
fn notes_are_not_filtered_by_a_gitignore() {
    let dir = tempfile::tempdir().unwrap();
    write(dir.path(), &["a.log"]);
    std::fs::write(dir.path().join(".gitignore"), "*.log\n").unwrap();
    assert!(all(&read_tree(dir.path(), &NOTES).unwrap()).contains(&"a.log".to_string()));
}

#[test]
fn left_out_paths_are_not_shown_or_read() {
    let dir = tempfile::tempdir().unwrap();
    write(
        dir.path(),
        &[
            ".repos/site/a.rs",
            ".brood/x",
            "notes.md",
            "sub/.repos/keep.md",
        ],
    );
    let options = ReadOptions {
        gitignore: false,
        leave_out: &[".repos", ".brood"],
    };
    assert_eq!(
        all(&read_tree(dir.path(), &options).unwrap()),
        ["sub", "sub/.repos", "sub/.repos/keep.md", "notes.md"]
    );
}

#[cfg(unix)]
#[test]
fn a_link_is_a_file_and_is_not_followed() {
    let dir = tempfile::tempdir().unwrap();
    write(dir.path(), &["real/inner.md"]);
    std::os::unix::fs::symlink(dir.path().join("real"), dir.path().join("link")).unwrap();
    let entries = read_tree(dir.path(), &NOTES).unwrap();
    let link = entries.iter().find(|e| e.name == "link").unwrap();
    assert_eq!(link.kind, Kind::File);
    assert_eq!(all(&entries), ["real", "real/inner.md", "link"]);
}

#[cfg(unix)]
#[test]
fn a_folder_that_cannot_be_read_fails_the_whole_read() {
    use std::os::unix::fs::PermissionsExt;
    let dir = tempfile::tempdir().unwrap();
    write(dir.path(), &["locked/a.md"]);
    let locked = dir.path().join("locked");
    std::fs::set_permissions(&locked, std::fs::Permissions::from_mode(0o000)).unwrap();
    let result = read_tree(dir.path(), &NOTES);
    std::fs::set_permissions(&locked, std::fs::Permissions::from_mode(0o755)).unwrap();
    if std::fs::read_dir(&locked).is_ok() {
        return; // Running as a user the mode does not bind.
    }
    assert!(result.is_err());
}

#[test]
fn an_entry_serializes_without_children_when_it_is_a_file() {
    let dir = tempfile::tempdir().unwrap();
    write(dir.path(), &["a.md", "d/"]);
    let json = serde_json::to_value(read_tree(dir.path(), &NOTES).unwrap()).unwrap();
    assert_eq!(
        json[0],
        serde_json::json!({"kind": "dir", "path": "d", "name": "d", "children": []})
    );
    assert_eq!(
        json[1],
        serde_json::json!({"kind": "file", "path": "a.md", "name": "a.md"})
    );
}
