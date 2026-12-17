mod common;

use brood_daemon::context::{as_first_message, as_toml_string, personas, skills, Brief, Surface};
use std::fs;
use std::path::{Path, PathBuf};

fn write(path: &Path, text: &str) {
    fs::create_dir_all(path.parent().unwrap()).unwrap();
    fs::write(path, text).unwrap();
}

/// A home folder with one project in it, which carries two repos, a skill and a persona.
fn project_in(home: &Path) -> PathBuf {
    let project = home.join("notes");
    for repo in ["app", "site"] {
        fs::create_dir_all(project.join(".repos").join(repo)).unwrap();
    }
    write(
        &project.join(".tools/.skills/hello/SKILL.md"),
        "---\nname: hello\ndescription: prove the skills folder works\n---\n",
    );
    write(
        &project.join(".personas/writer/PERSONA.md"),
        "---\ndescription: writes plainly\n---\n",
    );
    project
}

/// The brief as written for a person whose home is /Users/me.
fn written(home: &Path, surface: Surface, project: &Path, cwd: &Path) -> String {
    let url = "http://127.0.0.1:4000";
    let mut brief = Brief::of(surface, url, Some("me".into()), project, cwd).unwrap();
    brief.home = Some(home.to_path_buf());
    brief.write().replace(&*home.to_string_lossy(), "/Users/me")
}

#[test]
fn the_brief_reads_as_it_should() {
    let home = tempfile::tempdir().unwrap();
    let project = project_in(home.path());
    for (file, surface) in [("mcp.txt", Surface::Mcp), ("http.txt", Surface::Http)] {
        let golden = Path::new("tests/briefs").join(file);
        let got = written(home.path(), surface, &project, &project);
        assert_eq!(got, fs::read_to_string(golden).unwrap().trim_end());
    }
}

#[test]
fn the_brief_leaves_out_what_the_project_does_not_have() {
    let home = tempfile::tempdir().unwrap();
    let project = home.path().join("bare");
    fs::create_dir_all(&project).unwrap();
    let got = written(home.path(), Surface::Mcp, &project, &project);
    for absent in ["## Skills", "## Personas", "worktree add"] {
        assert!(!got.contains(absent), "{absent} is in {got}");
    }
}

#[test]
fn the_brief_marks_the_root_the_shell_is_in() {
    let home = tempfile::tempdir().unwrap();
    let project = project_in(home.path());
    let got = written(
        home.path(),
        Surface::Http,
        &project,
        &project.join(".repos/site"),
    );
    assert!(
        got.contains("~/notes/.repos/site   ← you are here"),
        "{got}"
    );
    assert_eq!(got.matches("you are here").count(), 1);
}

#[test]
fn the_brief_names_a_repo_once_however_many_worktrees_it_has() {
    let (_dir, project) = common::project_with_a_repository();
    let worktree = project.join(".brood/worktrees/site/feature");
    common::add_worktree(&project, "feature", &worktree);
    let got = written(&project, Surface::Mcp, &project, &worktree);
    assert_eq!(got.matches("\n  repo site").count(), 1, "{got}");
    assert!(
        got.contains("cwd      ~/.brood/worktrees/site/feature"),
        "{got}"
    );
}

#[test]
fn a_skill_holds_no_more_skills_and_a_persona_may_hold_more() {
    let dir = tempfile::tempdir().unwrap();
    let (skill, persona) = (
        dir.path().join(".tools/.skills"),
        dir.path().join(".personas"),
    );
    write(&skill.join("web/search/SKILL.md"), "no header");
    write(
        &skill.join("web/search/inner/SKILL.md"),
        "---\ndescription: part of search\n---\n",
    );
    write(&skill.join(".hidden/SKILL.md"), "");
    write(
        &persona.join("editor/PERSONA.md"),
        "---\r\ndescription: cuts\r\n---\r\n",
    );
    write(
        &persona.join("editor/strict/PERSONA.md"),
        "---\ndescription:\n---\n",
    );

    let named = |found: Vec<brood_daemon::context::Carried>| -> Vec<(String, String)> {
        found
            .into_iter()
            .map(|one| (one.name, one.description))
            .collect()
    };
    assert_eq!(
        named(skills(dir.path())),
        [(
            "web/search".into(),
            "no description — read its SKILL.md".into()
        )]
    );
    assert_eq!(
        named(personas(dir.path())),
        [
            ("editor".into(), "cuts".into()),
            (
                "editor/strict".into(),
                "no description — read its PERSONA.md".into()
            )
        ]
    );
}

#[test]
fn the_brief_in_toml_is_one_line_that_escapes_what_toml_refuses() {
    assert_eq!(
        as_toml_string("say \"hi\"\n\tto C:\\ \x7f ←"),
        r#""say \"hi\"\n\tto C:\\ \u007f ←""#
    );
}

#[test]
fn a_brief_given_as_a_first_message_says_to_wait() {
    let message = as_first_message("the brief");
    assert!(message.starts_with("the brief\n\n"));
    assert!(message.contains("wait for the person"));
}

#[test]
fn an_agents_run_is_told_nobody_is_watching_in_place_of_how_to_answer() {
    let home = tempfile::tempdir().unwrap();
    let project = project_in(home.path());
    for (surface, hands_off) in [(Surface::Mcp, true), (Surface::Http, false)] {
        let mut brief = Brief::of(surface, "", None, &project, &project).unwrap();
        brief.unattended = true;
        let got = brief.write();
        assert!(got.contains("## Unattended") && !got.contains("## Answering"));
        assert_eq!(got.contains("`hand_off`"), hands_off);
    }
}
