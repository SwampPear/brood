//! Config is keyed per repo as <project folder>#<repo>; these keep those keys in step when a project or repo moves.

use std::collections::BTreeMap;

pub fn repo_key(project_dir: &str, repo: &str) -> String {
    format!("{project_dir}#{repo}")
}

pub(super) fn move_keys<T>(
    by_repo: &mut BTreeMap<String, T>,
    from_project_dir: &str,
    to_project_dir: &str,
) {
    let prefix = repo_key(from_project_dir, "");
    let keys: Vec<String> = by_repo
        .keys()
        .filter(|key| key.starts_with(&prefix))
        .cloned()
        .collect();
    for key in keys {
        let to = if to_project_dir.is_empty() {
            String::new()
        } else {
            repo_key(to_project_dir, &key[prefix.len()..])
        };
        rename_key(by_repo, &key, &to);
    }
}

pub(super) fn rename_key<T>(by_repo: &mut BTreeMap<String, T>, from_key: &str, to_key: &str) {
    let saved = by_repo.remove(from_key);
    if let (Some(saved), false) = (saved, to_key.is_empty()) {
        by_repo.insert(to_key.to_string(), saved);
    }
}
