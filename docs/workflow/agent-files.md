# Agent Files

An agent file is a markdown file in the project's `agents/` folder that describes a job: which terminal agent does it, and what it is told. Run it from its page, and brood starts the agent in a terminal of its own, lets it work, and keeps the note it hands back.

## Create an Agent

Select **+** beside ***Agents*** in the sidebar. brood makes `agents/Untitled.md` and opens it. An agent is named for its path in `agents/`, so `agents/nightly/review.md` is `nightly/review`.

```md
---
terminalAgent: claude
model: opus
---

Read the open issues in the site repo and write a summary to notes/issues.md.
```

| Field | What it does |
|---|---|
| `terminalAgent` | The agent that does the work: `claude`, `muse` or `codex`. |
| `model` | Optional. The model it runs on, for agents that offer a choice. |

Everything after the frontmatter is the agent's instructions. You can also set both fields from the agent's page, in the ***Terminal Agent*** and ***Model*** menus.

![The Issue Triage agent's page, with its instructions and its Claude Code and opus menus](../images/agent-files.png)

## Run an Agent

Open the agent and select ***Run***. brood starts it in the project folder, using the open profile's command for its terminal agent, and hands it the instructions as its task. While it runs, select ***Open terminal*** to watch it, or ***Stop*** to end it.

The agent works unattended. When it finishes, it hands off a note saying what it did and what comes next, and its terminal closes. The agent's page shows its last run: how it ended, when it started, how long it took, and the note.

## Limits

- An agent runs once at a time.
- A run ends after an hour, or after five minutes idle once it has started working.
- A run that has not started within a minute is listed in your [inbox](agents-working-together.md), since it is usually waiting at a prompt in its terminal.
- Time spent waiting on your answer does not count.

brood keeps the latest 200 runs in `.brood/agents/run-log.json`.
