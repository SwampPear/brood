# Files and folders

Brood has no database. What it keeps is in three places: the project folder, the user data directory, and the browser's local storage. This page says what is in each, what writes it and when.

This page describes brood as of commit `6d1a6af` on `main`.

## A project folder

A project is any folder that holds a `.repos` folder. Its name is the folder's name.

```text
<project>/
├── .repos/
│   └── <repo>/                    a repo's primary checkout
├── .brood/
│   ├── agents/runs.json           log of agent runs
│   ├── automations/runs.json      log of automation runs
│   ├── worktrees/<repo>/<folder>/ a branch's own checkout
│   └── asleep/<repo>/<branch>/    what a sleeping worktree left behind
│       ├── sleep.json
│       └── files/
├── agents/<name>.md               one file for each agent
├── automations/<name>.md          one file for each automation
├── extensions/<name>/             the project's own extensions
├── .tools/.skills/                skills listed to agents
├── .personas/                     personas listed to agents
└── anything else                  the project's notes
```

Only `.repos` and `.brood` are always there in a project brood has opened. Each of the others appears when something first needs it. The sidebar leaves `.repos` and `.brood` out of the project's notes, and shows each repo and worktree as a root of its own.

| Path | Written when | Notes |
|---|---|---|
| `.repos/` | A project is created, or a repo is added where the folder is missing | Opening an existing folder as a project needs this folder to be there already. |
| `.repos/<repo>/` | A repo is created | A clone of a remote, or a folder started with a `README.md` holding `# <repo>`. With git on, that file is the first commit: `brood: create repo <repo>`. |
| `.brood/` | A project is created or opened, or is the open one when brood starts | |
| `.brood/agents/runs.json` | An agent's run starts or ends, or an agent is renamed | JSON, newest first, at most 200 runs. |
| `.brood/automations/runs.json` | An automation's run starts, moves on or ends, or an automation is renamed | JSON, newest first, at most 200 runs. A full log drops the oldest run that no schedule is counted from. |
| `agents/<name>.md` | An agent is saved in the app | YAML frontmatter, then the instructions. You can also write these by hand. |
| `automations/<name>.md` | An automation is saved in the app | YAML frontmatter holding the graph, then any notes. You can also write these by hand. |
| `extensions/`, `.tools/.skills/`, `.personas/` | Never by brood itself | Brood only reads them. A skill is a folder with a `SKILL.md`, and a persona a folder with a `PERSONA.md`. |
| Notes, and files in a repo | You edit in the app, an agent uses a document tool, or an extension with `docs:write` does | Brood changes only the file asked for. |

### Worktrees

A branch opened beside the primary checkout gets a git worktree in `.brood/worktrees/<repo>/`. Its folder is the branch's name with each `/` turned to `-`, so `feat/login` is in `feat-login`. Two branches whose names come to the same folder cannot both be checked out there: the second is refused.

Git, not the folder names, says which worktrees exist. One made elsewhere with `git worktree add` still shows in the sidebar, but brood does not remove it or put it to sleep.

### Sleeping worktrees

Putting a worktree to sleep removes its checkout and keeps its branch. Brood does this when asked, and by itself for a worktree with no activity for 14 days, or for the number of days the profile sets. A worktree with uncommitted changes, or with a terminal working in it, is never put to sleep.

Ignored files, such as `.env`, would be lost with the checkout, so brood first moves them to `.brood/asleep/<repo>/<branch>/files/`. Here the branch's name is URL-escaped: `feat/login` is `feat%2Flogin`. `sleep.json` records when it went to sleep.

Ignored files in these folders are not kept, since an install or a build makes them again: `node_modules`, `.next`, `dist`, `build`, `target`, `.venv`, `__pycache__`, `.turbo`, `coverage`. A worktree with more than 50 MB of other ignored files is not put to sleep.

Opening the branch makes the checkout again and moves the files back. A file the new checkout already holds is never written over: the kept copy stays in `files/` until you discard it.

## The user data directory

This holds what belongs to you rather than to one project. Set `BROOD_USER_DATA_DIR` to move it.

| System | Default |
|---|---|
| macOS | `~/Library/Application Support/brood` |
| Linux | `$XDG_CONFIG_HOME/brood`, or `~/.config/brood` |
| Windows | `%AppData%\brood` |

```text
brood/
├── config.json
├── config.json.malformed          only after a config.json that would not parse
├── models.json                    holds API keys
├── connectors.json                holds tokens
├── User/settings.json
├── extensions/<name>/             your own extensions
└── extension-settings/
    ├── builtin/<name>.json
    ├── user/<name>.json
    └── project/<project>/<name>.json
```

| Path | Holds | Written when |
|---|---|---|
| `config.json` | Profiles, the known project folders, which project and worktrees are open, and each repo's default branch | Any of those changes. Do not edit it by hand: a running brood keeps its own copy and writes over yours. |
| `config.json.malformed` | A `config.json` that would not parse | Brood starts and cannot parse `config.json`. It moves the file here and starts from the defaults. |
| `models.json` | The decision and reasoning models, and the API key for each host | You change Models in Settings. |
| `connectors.json` | Each connected service's token and account | You connect or disconnect a service in Settings. |
| `User/settings.json` | `{}` | Once, on the first start. Nothing reads it yet. |
| `extensions/` | Extensions available in every project | Never by brood: you put them here. |
| `extension-settings/` | The values you set for each extension | You change an extension's settings. A project's folder here is renamed or removed along with the project. |

`models.json` and `connectors.json` hold secrets in plain text. Brood writes them so that only your user account can read them. Do not commit or share them.

## The browser

The page keeps its layout in local storage, so it belongs to one browser and one address. Brood started on another port starts with none of it.

| Key | Holds |
|---|---|
| `brood.tabs` | Open tabs |
| `brood.sidebar.width`, `brood.terminal.height` | Panel sizes |
| `brood.terminal.panels`, `brood.shells` | Terminal panels, and the shells the page believes are running |
| `brood.unsaved` | Typing that has not reached the disk yet |
| `brood.extensionGrants` | The extensions you have allowed |

## Outside brood's own folders

- **Temporary files.** JSON is written to `.write-*.json` beside its target, and an editor save to `.<file>.<random>.saving`. Each is then renamed over the target, so nothing reads a half-written file. One left behind by a crash is safe to delete.
- **Git.** Creating repos, branches and worktrees changes the repo's own `.git`, as the same git commands would.
- **Claude Code's state file.** Only when `BROOD_CLAUDE_STATE_FILE` names it, brood marks a folder as trusted there before an agent's Claude starts in it.
- **The `brood` command's log.** The command built from `cli/` writes `brood-*.log` in the system's temporary folder on each start, and does not delete it. It also installs packages and builds extensions inside the brood repository. The npm launcher does neither.

Programs you or an agent run in a terminal write wherever they like. Brood does not track that.

## Only in memory

These are gone when brood stops: terminals and their output, messages between agents, and the place each connector trigger has read up to.

## What deleting removes

| Delete | Removes |
|---|---|
| A project | The whole project folder, with its notes, every repo and every worktree inside it, and its extension settings. Work that was not pushed is lost. |
| A repo | Its folders in `.repos`, `.brood/worktrees` and `.brood/asleep`. Work that was not pushed is lost. |
| A worktree | Its checkout. The branch stays, and git refuses if there are uncommitted changes. |

## Left by older versions

Current brood does not read `.brood/procedures/` in a project: automations were once called procedures, and their log is now `.brood/automations/runs.json`.

## In the code

| Subject | File |
|---|---|
| Project layout | `backend/internal/project/project.go` |
| Worktrees and sleep | `backend/internal/worktree/` |
| User data directory and `config.json` | `backend/internal/config/` |
| Agents, automations and their logs | `backend/internal/agent/`, `backend/internal/automation/` |
| Models, connectors, extension settings | `backend/internal/models/settings.go`, `backend/internal/connector/connector.go`, `backend/internal/extension/settings.go` |
| Document edits | `backend/internal/file/tree.go` |
| JSON and markdown writers | `backend/internal/utils/fs/` |
