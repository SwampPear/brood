# Plan: agents, a2a and the inbox

**Status: done.** Port three things that build on each other: terminal agents that know where they stand and can message each other (a2a), an inbox where any of them can ask the person a question, and the project's own agents, which are markdown files brood can run. The old code is `old/backend/internal/{a2a,mcp,context,agent}`, `old/backend/internal/api/{a2a,agentroutes,context}.go` and `old/frontend/src/{components,hooks,utils}/{agents,inbox}`.

Two words are kept apart throughout. A **terminal agent** is a program a terminal opens as: Claude Code, Muse Code or Codex. An **agent** is a file in a project's `agents/` folder that says which terminal agent runs it and what it is told. One **run** is one shell started from that file.

## Where this starts

[`terminals-plan.md`](terminals-plan.md) comes first. Its steps 1 and 2 are committed (the events hub, and the shells in `a9bef94`), and step 3, terminal tabs, is being written in this worktree now. This plan details its step 4 (brief, broker, MCP), relies on its step 5 (agents in the New tab menu), and then covers what it left under "Later" for runs, `hand_off`, `ask_person` and the inbox.

Already in the new app: `Shells::nudge`, which types a line only into the right program once the person has stopped typing; a shell's `idle`, `working` and `waiting` states; `nudges` and `terminal_agent_commands` on a profile; and the inbox button and tab, which are stubs that always say nothing waits.

## Principles

- **Carry the behavior, not the shape.** The old parts were wired together with hooks and callbacks because each lived in its own package. Here the broker and the runner hold `Arc<Shells>` and ask it directly.
- **A shell is the one record of who an agent is.** Its project, its terminal agent and whether it is alive come from `Shells`. The broker keeps only what a shell does not know: the token, the number, the model and the mail.
- **The inbox does not wait for automations.** In the old app only an automation's step could ask the person, so without automations the inbox would stay empty. Here any terminal agent can ask.
- **Mail and questions live in memory.** They belong to a shell, and every shell ends with the daemon, so nothing on disk could outlive its reader. Only finished runs are written down.

## Decisions to confirm

1. **Any terminal agent can use `ask_person`, not only an automation's step.** Recommended, for the reason above. The brief tells an agent in an ordinary tab to use it only when it is blocked, since the person may be looking at that tab.
2. **An agent has a page of its own, drawn over its file.** The person asked for the old interface after the first build, which had only a bar over the editor. The sidebar lists the agents apart from the files, with New Agent on that list. The page edits the same text the editor would, through the same save, and changes only the lines it edits, so there are no routes to save an agent. Making, renaming and deleting one are general file routes (`POST` and `DELETE /api/doc`, `PUT /api/doc/move`). Show as text gives the whole file.
3. **brood stops editing `~/.claude.json`.** The old app marked the project as trusted there before each run, because Claude Code asks about trust in a folder it has not seen and an unwatched run would sit at that question. The file is Claude Code's own, and rewriting it can lose what a running Claude writes at the same moment. Recommended instead: a run that has not started working within a minute shows in the inbox, with a button that opens its terminal. It also covers a login prompt from any of the three programs. The cost: the first run in an untrusted folder needs one answer from the person.
4. **The two open decisions in the terminals plan**: drop the document tools from MCP, and drop the `/a2a/{token}/…` routes. This plan assumes both. If the routes stay, step 2 grows by one route for each tool.
5. **`rmcp` 3 as a new dependency**, for the MCP server, as the terminals plan recommends. No YAML library is added: both the agent files and the skills catalog need only flat `key: value` lines, which a small `utils/frontmatter.rs` reads. Automations will need real YAML, and the choice waits for them.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `a2a/broker.go`: names, send, inbox, the 500 cap, the 45 s wait | **Port** as `a2a/broker.rs` | The behavior is right, and the 45 s is below the 60 s at which an MCP client gives up. |
| `Card.Profile`, `Dir`, `TerminalAgent`, `RenameProfile`, the `Alive` hook | **Replace** by asking `Shells` | A shell already follows a project's rename. Nudges are read from the open profile. |
| `a2a/deliver.go`, one nudge per 30 s | **Port** as `a2a/nudging.rs` | A burst of mail becomes one line. The line keeps its wording, with no digit and no lone y or n, since it may land in a menu. |
| Mother, disputes, broadcast, rulings | **Not ported** | `730fa38` removed them from the old app on purpose. The brood installed on this machine still offers them, which is why running agents still see those tools. |
| `mcp/server.go` | **Port** `api`, the five `a2a_*` tools, `ask_person` and `hand_off` | `api` allows `GET /api/config`, `/api/projects` and `/api/terminal-agents`. |
| `context/context.go`, `catalog.go` | **Port** as `context/` | The text comes over with the dropped tools and routes taken out, and the sections on asking and handing off reworded for decision 1. |
| `agent/agent.go` | **Port** parsing and what makes a file unable to run | Write, create, rename and delete go with decision 2. |
| Decision agents, `BROOD_EVENT`, `handoffs`, the schedule check | **Later**, with automations | A run started by hand has no event and nothing before it. |
| `agent/runner.go`: timers and the `StateChanged`, `Exited`, `Told`, `Stop` callbacks | **Replace** with one task per run | The task waits on the shell's end, the time limit, the idle limit and what the agent says. Its clocks are local values, so there is nothing to lock or cancel. |
| `.brood/agents/runs.json`, the newest 200 | **Port** as `.brood/agents/run-log.json` | It is the only state here that outlives the daemon. The old app writes `runs.json` in its own form in the same projects, so past runs are not carried over. |
| `agent/trust.go` | **Drop** | Decision 3. |
| `TerminalWatch.tsx`, `Watch`, `Said` | **Replace** with an ordinary terminal tab on the run's shell | The person can then type into a run that is stuck. The cost: once a run has ended its screen is gone, and its note and error are what is left. |
| `inboxItemsOf` in the page, built from automation runs | **Replace** with `GET /api/inbox` | The daemon knows every question and every state. |
| `InboxView.tsx`, `InboxButton.tsx` | **Port** onto the new stubs | The count in the label, the dot and the answer box are as they were. |

## Daemon

1. **`context/`** writes the brief from the project, its repos, skills and personas, the tools, and whether anybody is watching. It also gives the TOML form for Codex and the first-message form for Muse.
2. **`a2a/`.** `Broker { shells, store, filed }`, where each filed shell has a token, session, number, model, inbox and `Notify`. `serve` in `api/terminals.rs` files a shell right after `attach` answers that it is new; the command is typed only once the prompt settles, so no agent can call before it is filed. A shell that has ended is dropped when next looked up.
3. **`mcp/`**, at `/mcp/{token}`, stateless and answering JSON. It refuses any request with an Origin and any token whose shell has ended. `AppState` gains the daemon's own URL, built from its port and never from a request's Host. A waiting `a2a_inbox` also ends when `events.closed()` fires, or it would hold a shutdown open for up to 45 s.
4. **`inbox/`.** `Question { id, session, asker, question, asked_at }`, one open question per shell; a second replaces the first. It goes when it is answered, when the person dismisses it, or when its shell ends.
   - `GET /api/inbox?project=` answers the project's questions, oldest first, then its runs that are stuck: `waiting`, or not yet working after a minute. An ordinary tab that is waiting is left out, because its own status dot says so and a finished Claude would otherwise fill the inbox.
   - `POST /api/inbox/answer {id, answer}` puts the answer in the agent's mail and nudges it even when its nudges are off, since it stopped to wait for this. An id that is no longer open is refused, so a stale page cannot answer a newer question.
   - `DELETE /api/inbox?id=` dismisses one, for a question the person answered in the terminal itself.
   - `Event` gains `Inbox`.
5. **`agent/`.** `file.rs` parses `agents/*.md`, and `runner.rs` runs one.
   - `Shells::start(session, opening)` opens a shell with no page and answers a receiver that says how it ended: exited with a code, ended, or the daemon stopping. The line typed is the profile's own, then `--model` and the task as its prompt, then `; exit`, so the shell ends with its agent and carries its status.
   - A run ends when its agent calls `hand_off`, exits, sits idle for five minutes after working, or reaches one hour. While a question is open both clocks stop. Outcomes are `running`, `ended`, `failed`, `timed out` and `interrupted`.
   - A run's shell is never reaped for having no watcher: a question can wait longer than the 24 hours a tab's shell gets.
   - An agent runs once at a time. A run logged as `running` by a daemon that has stopped is read as `interrupted`.
   - `GET /api/agents?project=` answers the agents and their runs, `POST /api/agents/run {project, name}` starts one, and stopping one is the existing `DELETE /api/terminals?session=`. `Event` gains `Agents`, which the watcher also publishes when a file in `agents/` is written, since the tree event only says which files there are.
6. **The socket takes `resume_only=true`.** Without it, a page that reattaches to a run that has just ended would open a new shell in its place.

## Frontend

1. **Inbox.** `useInbox` is `useJson` on `/api/inbox`, reloaded on `inbox`, `terminals`, `agents` and `resync`. `InboxButton` shows `Inbox, 2 waiting` and the dot. `InboxView` lists each item with who asks, the question, an answer box with Send, Dismiss, and a button that opens its terminal. A stuck run has only the button.
2. **`components/agents/`**: `AgentsTree.tsx` lists the agents over the files and makes new ones. `AgentView.tsx` is the page for a file directly in the project root's `agents/` folder: its name, Run or Stop, the file's problem if it has one, its instructions with the terminal agent and model under them, and the last run's outcome, time, and note or error. While a run is going, Open terminal shows it.
3. **A run's terminal tab** is the `terminal` kind with `watching` set to the agent's name, as is one opened from a question whose shell has no tab here. Closing it only detaches, while closing any other terminal tab still ends its shell.

## Order of work, one commit each

1. The brief: `context/` and `utils/frontmatter.rs`, put in each new shell's environment. A plain shell can read `$BROOD_BRIEF`.
2. The broker and `/mcp/{token}`, with nudges. **Two agents can message each other.**
3. Terminal agents in the New tab menu and in Profile Settings, which is step 5 of the terminals plan. **A2a is back here.**
4. Questions: `ask_person`, the inbox routes, and the inbox button and tab. **The inbox is back here.**
5. Agent files and the runner, with `hand_off`, `Shells::start` and the runs log, behind the routes.
6. The agent's page, the run's tab, and stuck runs in the inbox. **Agents are back here.**

Steps 1 to 3 belong to the terminals plan too, so one agent should own them. Steps 4 and 5 do not depend on each other. Each step is usable when it lands, so the work can stop after any of them.

## Tests

- **`daemon/tests/context.rs`**: the old golden briefs, less what was dropped; a path with a space or an apostrophe is quoted; the TOML form reads back as the brief.
- **`daemon/tests/a2a.rs`**, from `broker_test.go` and `deliver_test.go`: a message arrives once and the inbox empties; `all` reaches everyone else; an unknown name is refused with who is here; a name said before `a2a_hello` still reaches its agent; a burst is one nudge; nudges switched off stop one that is waiting; an answer nudges anyway.
- **`daemon/tests/mcp.rs`**: the tools listed are the ones the brief names; a page, a wrong token and an ended shell are refused; `api` refuses a route off its list; a waiting inbox does not delay shutdown.
- **`daemon/tests/inbox.rs`**: a second question replaces the first; a stale id is refused; a question goes with its shell.
- **`daemon/tests/agent.rs`**, from `agent_test.go`: each way a run ends and the outcome it logs; the clocks stop while a question is open; a second run is refused; a stopped daemon's run reads as interrupted. Limits are passed in, so tests use short ones.
- **End to end**, in `tests/terminal/`, `tests/inbox/` and `tests/agents/`: two agents message each other; a question shows in the inbox, and the answer reaches the agent and clears the mark; dismissing clears it; running an agent shows its note; a stuck run opens from the inbox; closing a run's tab leaves it running. The existing tests in `tests/inbox/inbox.e2e.ts` stay as they are.
- **No test starts a real agent.** Each seeds `terminalAgentCommands` with a harmless line that calls `$BROOD_MCP_URL` with curl. Run one end-to-end file at a time while working, and the whole suite once after step 3 and once after step 6.

## Later

Automations, with decision agents, triggers and handing notes from step to step; the inbox across every project rather than the open one; showing the person the mail between agents; keeping a run's screen after it ends; and making an agent's file from the app.
