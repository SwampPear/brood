//! What a project carries for its agents: skills, which are workflows, and personas, which are voices.

use regex::Regex;
use std::path::Path;
use std::sync::LazyLock;

pub const SKILLS_FOLDER: &str = ".tools/.skills";
pub const PERSONAS_FOLDER: &str = ".personas";

static FRONTMATTER: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(?s)\A---\r?\n(.*?)\r?\n---").expect("a valid pattern"));

/// A skill or a persona, by its folder and what its file says of it.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Carried {
    pub name: String,
    pub description: String,
}

fn description_in(text: &str) -> Option<&str> {
    FRONTMATTER
        .captures(text)?
        .get(1)?
        .as_str()
        .lines()
        .filter_map(|line| line.strip_prefix("description:"))
        .map(str::trim)
        .find(|said| !said.is_empty())
}

/// Every folder under `dir` that holds a `marker` file. A skill's own folders are its scripts and references, so the walk stops at one; a persona may hold more personas.
fn scan(dir: &Path, prefix: &str, marker: &str, inside_found: bool, found: &mut Vec<Carried>) {
    let Ok(items) = std::fs::read_dir(dir) else {
        return;
    };
    for item in items.flatten() {
        let folder = item.file_name().to_string_lossy().into_owned();
        if folder.starts_with('.') || !item.file_type().is_ok_and(|kind| kind.is_dir()) {
            continue;
        }
        let name = format!("{prefix}{folder}");
        let text = std::fs::read_to_string(item.path().join(marker)).ok();
        if let Some(text) = &text {
            found.push(Carried {
                name: name.clone(),
                description: description_in(text).map_or_else(
                    || format!("no description — read its {marker}"),
                    str::to_owned,
                ),
            });
        }
        if text.is_none() || inside_found {
            scan(
                &item.path(),
                &format!("{name}/"),
                marker,
                inside_found,
                found,
            );
        }
    }
}

fn carried(dir: &Path, marker: &str, inside_found: bool) -> Vec<Carried> {
    let mut found = vec![];
    scan(dir, "", marker, inside_found, &mut found);
    found.sort_by(|a, b| a.name.cmp(&b.name));
    found
}

pub fn skills(project: &Path) -> Vec<Carried> {
    carried(&project.join(SKILLS_FOLDER), "SKILL.md", false)
}

pub fn personas(project: &Path) -> Vec<Carried> {
    carried(&project.join(PERSONAS_FOLDER), "PERSONA.md", true)
}
