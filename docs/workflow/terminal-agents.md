# Terminal Agents

A terminal agent is a coding agent, such as Claude Code or Codex, running in one of brood's tabs. brood starts it in the folder you are working in and hands it a brief, so it knows the project, the repos and where it stands before you type a word.

## Open an Agent

Click a checkout in the sidebar to choose where the agent works, then open the **+** menu in the tab strip and select an agent:

| Menu item | Agent |
|---|---|
| ***Terminal*** | A plain shell, with no agent. |
| ***Claude Code*** | Anthropic's Claude Code. |
| ***Muse Code*** | Muse. |
| ***Codex*** | OpenAI's Codex. |

brood opens the agent but does not install it: the agent's own command must already work in your terminal.

## The Brief

Every agent starts with a brief that tells it:

- Which profile and project are open, and which folder it stands in.
- The project's notes and each repo, with where it is marked.
- The project's skills and personas, when it has any.
- How to reach brood's own tools, and the other agents in the project.
- The git rules: never switch a repo's checkout, and cut new branches into their own [worktrees](worktrees.md).

## Change How an Agent Starts

Open ***Profile Settings → Terminal Agents***. Each agent's row shows the command that starts it, marked `Default` until you change it. Open the row's options and select ***Edit Command*** to write your own, or ***Reset to Default*** to go back. Commands belong to the open profile, so each profile can start its agents differently.

The default commands start each agent without its own permission prompts, with `--dangerously-skip-permissions` for Claude Code and `--yolo` for Muse and Codex. Edit the command to take that flag out if you want the agent to ask first.

A custom command reaches the other agents only if it still passes brood's tools on, through `$BROOD_MCP_CONFIG` or `$BROOD_MCP_URL`. The brief is in `$BROOD_BRIEF`.
