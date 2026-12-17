use super::catalog::{personas, skills, Carried, PERSONAS_FOLDER, SKILLS_FOLDER};
use crate::project::{
    primary_roots, Root, CONTEXT_FOLDER, PROJECT_ROOT, REPOS_FOLDER, WORKTREES_FOLDER,
};
use crate::utils::error::Result;
use std::path::{Path, PathBuf};

const OPENING: &str = "You are running in a terminal inside brood, an app for reading and writing a folder of markdown. The .md files on disk are the source of truth, so edit the files directly rather than reaching for a database or an API. Someone may have the app open beside you, and its sidebar shows the project's files as they stand on disk.

Write each paragraph as one long line and leave the wrapping to the editor, which wraps to its own width. Never hard-wrap prose at a column width: the breaks land in the file as stray newlines. Take existing hard-wrapped paragraphs back to one line as you edit them.";

const TREES: &str = "The project is the notes. A repo is a code repository those notes are about, checked out inside the project; there are as many as the notes cover, and all of them are open at once. The sidebar shows the project's notes and every repo.";

const GIT: &str =
    "A repo's repository is yours, and git is how you read its history and commit in it.";

const AGENTS: &str = "## Agents

Brood may be running other agents in this project, each in a terminal of its own, and `a2a_agents` shows who they are, each named for the model it runs on. As you start, call `a2a_hello` with the model you run on, so your name holds it too. Use `a2a_send` to coordinate with one before you touch something it owns or is working on, and when you disagree with one, tell it rather than undo or overwrite its work. When a line starting `[brood a2a]` appears in your terminal, it is brood telling you there is mail: call `a2a_inbox`. If your nudges are off no line comes, so call `a2a_inbox` as well when you start a task, before you touch shared code, and when you finish a step.";

const ASKING_THE_PERSON: &str = "When you cannot go on without the person's say and they may not be watching this terminal, call `ask_person` with your question, then stop: it goes to their inbox in the app, and their answer comes as mail in your inbox.";

/// Stands in for how to answer in an agent's run: a question typed there would hold the run until its time limit.
const UNATTENDED: &str = "## Unattended

You are running one of the project's agents, and nobody is watching this terminal: nobody will answer a question typed here or confirm an action. Do the task with what you have. Leave out any step that needs the person's say and that you cannot ask for, such as one that is destructive, and end by saying what you did and what you left for them.";

const HANDING_OFF: &str = "When your work is done, call `hand_off` with a note of what you did and what whoever comes next needs. That ends your run at once. Say `failed` when you could not do the work. Without it the run waits until you have sat idle for five minutes. While a question of yours is in the person's inbox your run waits however long they take.";

const ANSWERING: &str = r#"## Answering

Shape every answer so the person can act on it.

- Lead with the next action: a command, path or snippet first, prose after if at all.
- Number multi-step work, one bounded action a step, in the fewest steps that work. With a task tool, keep one item per step and one in progress.
- Restate where things stand every turn: "Step 3 of 5 done: schema updated. Next: backfill the column."
- Show what now works in concrete terms, and end with one next action that takes under two minutes.
- Give time estimates in concrete units.
- State an error as its cause and fix, matter-of-factly.
- Finish one issue before raising another, and offer the second as a separate question at the end.
- Group long lists, rank them, and show at most five a group: this limits what is shown, never what is checked.
- No preamble, recap, closing pleasantry, empty hedge or idiom.

Break these when asked to explain (go long, with headers), before a destructive action (confirm first), after three "still broken" turns (name the assumption that may be wrong and ask one question), when the request is ambiguous (ask one short question), or when a rule would delete the answer itself (options asked for are the answer: two to four, ranked, the recommendation first).

Before sending, check that the first and last lines alone say what just happened and what to do next."#;

const HERE: &str = "## Here

Never commit or push in a repo unless you were asked to. Never edit brood's config.json by hand: the app is how it changes.";

/// What ends the brief for an agent given it as its first message, which would otherwise start working on the brief itself.
const FIRST_MESSAGE_CLOSING: &str = "That is the whole brief, given as your first message because this agent has no system prompt to hold it. Read it, say nothing about it, and wait for the person to tell you what they want.";

/// The daemon's routes an agent may read for the state the brief opened with, and what each tells it.
pub const STATE_ROUTES: &[(&str, &str)] = &[
    (
        "/api/config",
        "what is open: the profile, the project, the projects opened lately",
    ),
    ("/api/projects", "every project, and where its folder is"),
    (
        "/api/terminal-agents",
        "the agents a terminal opens as, and the line each runs by default",
    ),
];

/// How the one reading the brief reaches the app: over HTTP from a shell, or through brood's MCP tools, which also reach the other agents.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Surface {
    Http,
    Mcp,
}

/// What an agent opened in a terminal is told about where it stands, before anybody tells it anything else.
pub struct Brief {
    pub surface: Surface,
    pub url: String,           // The daemon's.
    pub home: Option<PathBuf>, // The person's home folder, written as ~ wherever a path is in it.
    pub profile: Option<String>,
    pub project: PathBuf,
    pub cwd: PathBuf,
    pub unattended: bool, // Whether it is for an agent's run, which nobody watches.
    roots: Vec<Root>,
    skills: Vec<Carried>,
    personas: Vec<Carried>,
}

fn table(rows: &[(String, String)]) -> String {
    let width = rows
        .iter()
        .map(|(name, _)| name.chars().count())
        .max()
        .unwrap_or(0);
    rows.iter()
        .map(|(name, said)| format!("  {name:width$}  {said}"))
        .collect::<Vec<_>>()
        .join("\n")
}

fn listed(carried: &[Carried]) -> String {
    let rows: Vec<_> = carried
        .iter()
        .map(|one| (one.name.clone(), one.description.clone()))
        .collect();
    table(&rows)
}

fn shell_quoted(path: &Path) -> String {
    format!("'{}'", path.to_string_lossy().replace('\'', r"'\''"))
}

impl Brief {
    /// The brief for a shell in `cwd`, with what the project holds read from disk.
    pub fn of(
        surface: Surface,
        url: &str,
        profile: Option<String>,
        project: &Path,
        cwd: &Path,
    ) -> Result<Brief> {
        Ok(Brief {
            surface,
            url: url.to_owned(),
            home: std::env::home_dir(),
            profile,
            project: project.to_path_buf(),
            cwd: cwd.to_path_buf(),
            unattended: false,
            roots: primary_roots(project)?,
            skills: skills(project),
            personas: personas(project),
        })
    }

    fn tilde(&self, path: &Path) -> String {
        match self
            .home
            .as_ref()
            .and_then(|home| path.strip_prefix(home).ok())
        {
            Some(inside) => Path::new("~").join(inside).to_string_lossy().into_owned(),
            None => path.to_string_lossy().into_owned(),
        }
    }

    fn place(&self) -> String {
        let name = self.project.file_name().unwrap_or_default();
        let project = format!("{} — {}", name.to_string_lossy(), self.tilde(&self.project));
        let profile = self.profile.clone().unwrap_or_else(|| "none yet".into());
        let rows = [
            ("profile".into(), profile),
            ("project".into(), project),
            ("cwd".into(), self.tilde(&self.cwd)),
        ];
        format!("## Where you are\n\n{}", table(&rows))
    }

    fn trees(&self) -> String {
        let rows: Vec<_> = self
            .roots
            .iter()
            .map(|root| {
                let name = if root.name == PROJECT_ROOT {
                    "project".into()
                } else {
                    format!("repo {}", root.label)
                };
                let here = if root.dir == self.cwd {
                    "   ← you are here"
                } else {
                    ""
                };
                (name, format!("{}{here}", self.tilde(&root.dir)))
            })
            .collect();
        format!("## The trees\n\n{}\n\n{TREES}", table(&rows))
    }

    fn skills(&self) -> Option<String> {
        (!self.skills.is_empty()).then(|| {
            format!(
                "## Skills\n\nReusable workflows this project carries, filed under {}, one folder per skill with its scripts beside a SKILL.md. The line here is only the trigger: read a skill's SKILL.md in full before running it, and take what it needs, credentials and endpoints, from the environment, never from a file.\n\n{}",
                self.tilde(&self.project.join(SKILLS_FOLDER)),
                listed(&self.skills)
            )
        })
    }

    fn personas(&self) -> Option<String> {
        (!self.personas.is_empty()).then(|| {
            format!(
                "## Personas\n\nThe voices this project carries, for an agent to wear, each a PERSONA.md under {}:\n\n{}",
                self.tilde(&self.project.join(PERSONAS_FOLDER)),
                listed(&self.personas)
            )
        })
    }

    fn asking(&self) -> String {
        match self.surface {
            Surface::Mcp => {
                let routes: Vec<_> = STATE_ROUTES
                    .iter()
                    .map(|(route, _)| format!("`{route}`"))
                    .collect();
                format!(
                    "## Asking the app\n\nBrood's own tools reach you over MCP, as the server named `brood`. Its `api` tool reads the state above once it has gone stale under you, from one of these routes: {}. Read and write documents on disk, in the repos and in the notes alike; the sidebar shows what is there as it changes.",
                    routes.join(", ")
                )
            }
            Surface::Http => {
                let rows: Vec<_> = STATE_ROUTES
                    .iter()
                    .map(|(route, tells)| (format!("GET {route}"), (*tells).to_owned()))
                    .collect();
                format!(
                    "## Asking the app\n\nRead and write documents on disk, in the repos and in the notes alike; the sidebar shows what is there as it changes.\n\nThe app's daemon is at {url}: loopback, JSON, and a failure comes back as {{\"error\": \"...\"}}. It tells you the state above once that has gone stale under you.\n\n{}\n\n  curl -s '{url}/api/config'",
                    table(&rows),
                    url = self.url
                )
            }
        }
    }

    fn branching(&self) -> Option<String> {
        if self.roots.iter().all(|root| root.name == PROJECT_ROOT) {
            return None;
        }
        let worktrees = self.project.join(CONTEXT_FOLDER).join(WORKTREES_FOLDER);
        Some(format!(
            "{GIT}\n\nNever switch a repo's checkout onto another branch, with git checkout or git switch: the person has it open. A new branch gets a worktree of its own, and you work in that worktree from then on. Its folder is the branch's name with each slash a dash, directly in {}/<repo>.\n\n  git -C {} worktree add -b <branch> {}",
            self.tilde(&worktrees),
            shell_quoted(&self.project.join(REPOS_FOLDER).join("<repo>")),
            shell_quoted(&worktrees.join("<repo>/<folder>"))
        ))
    }

    fn answering(&self) -> String {
        match (self.unattended, self.surface) {
            (false, _) => ANSWERING.to_owned(),
            (true, Surface::Http) => UNATTENDED.to_owned(),
            (true, Surface::Mcp) => format!("{UNATTENDED}\n\n{HANDING_OFF}"),
        }
    }

    pub fn write(&self) -> String {
        [
            Some(OPENING.to_owned()),
            Some(self.place()),
            Some(self.trees()),
            self.skills(),
            self.personas(),
            Some(self.asking()),
            self.branching(),
            (self.surface == Surface::Mcp).then(|| format!("{AGENTS}\n\n{ASKING_THE_PERSON}")),
            Some(self.answering()),
            Some(HERE.to_owned()),
        ]
        .into_iter()
        .flatten()
        .collect::<Vec<_>>()
        .join("\n\n")
    }
}

/// The brief as a first message, for an agent with no system prompt to put it in.
pub fn as_first_message(brief: &str) -> String {
    format!("{brief}\n\n{FIRST_MESSAGE_CLOSING}")
}

/// The brief as a TOML basic string, for Codex's -c flag, which parses its value as TOML. JSON's string escapes are a subset of TOML's, so a JSON string is one, once DEL, which JSON leaves bare and TOML refuses, is escaped too.
pub fn as_toml_string(brief: &str) -> String {
    serde_json::Value::from(brief)
        .to_string()
        .replace('\x7f', "\\u007f")
}
