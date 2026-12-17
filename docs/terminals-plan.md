# Plan: terminals and terminal agents

**Status: built (a9bef94 to 300f276).** Port the old terminals into the refactor: a terminal tab runs a login shell that outlives the page, and Claude Code, Muse Code and Codex open as tabs of their own, told where they stand by a brief and able to reach each other through brood's MCP tools. Then the status dots, the bottom panel and split panes. The old code is `old/backend/internal/{terminal,a2a,mcp,context}`, `old/backend/internal/api/{terminal,context,a2a}.go` and `old/frontend/src/{components,hooks,utils}/terminal`.

## Principles

- **Same as the file-tree, tabs and editor plans.** Carry the behavior, not the shape; subtract first; one seam; no placeholder survives; one line per paragraph.
- **The daemon owns shells, the page owns tabs.** A shell ends when it exits, when its tab is closed, when its project is deleted, when the daemon stops, or when nobody has come back for it in 24 hours. Closing or reloading the page only detaches.
- **One process serves every project.** A shell remembers its project's folder, so nothing about it depends on which project is open.
- **An agent is offered only once its line works.** The default lines in `daemon/src/terminal/agent.rs` read `$BROOD_MCP_CONFIG` and `$BROOD_BRIEF`. Offered before those exist, `claude --mcp-config ""` is handed an empty config, so the brief and the MCP server land before the agents reach the menu.

## Decisions to confirm

1. **Dependencies.** Daemon: `portable-pty` 0.9 (wezterm's; it has spawn at a size, resize, and `process_group_leader`, which nudges need), axum's `ws` feature, `rmcp` 3 (the official Rust MCP SDK, needs Rust 1.88), and `regex`. Frontend: `@xterm/xterm` ^6 and `@xterm/addon-fit` ^0.11, as `old/` pins them. The alternative to `rmcp` is a hand-written JSON-RPC handler; the SDK is recommended because it tracks the protocol's versions for us.
2. **Drop the seven document tools from MCP** (`list_tree`, `read_doc`, `search_docs`, `edit_doc`, `write_doc`, `move_doc`, `delete_doc`). Recommended: every terminal agent has a shell and file tools of its own, the brief already tells it to edit the files directly, and the watcher shows the change either way. Keeping them means porting search, move and delete into the daemon first. `api` and the `a2a_*` tools stay.
3. **Drop the `/a2a/{token}/…` HTTP routes**, which served agents on a command line the profile wrote. The old rule gave the MCP brief only to a line identical to the default, so adding `--model opus` lost the tools. Recommended: a line that names `BROOD_MCP_` gets the MCP brief, and one that does not gets the plain brief and is not among the agents. The cost: a custom line with no MCP can no longer send or receive messages.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `terminal/shells.go`, `shell.go`, `spawn.go` | **Port** as `terminal/shells.rs`, `shell.rs`, `spawn.rs` | The behavior is right: login shell, `TERM`, `COLORFGBG` from the theme, Claude Code's own session variables removed, 256 KB of scrollback replayed, one watcher at a time. |
| The `Watcher` interface and the pane's `holding`/`held` buffer | **Replace** with a bounded channel per attachment | Attaching takes the backlog and installs the sender under one lock, so later output queues behind the replay by itself. Bounded, so a flood such as `yes` slows the shell rather than filling memory. The reader never sends while holding the lock. |
| A timer per shell for typing once settled, for nudges and for judging | **Replace** with one 100 ms tick over all shells | One loop types what has settled, judges states and reaps. |
| `backlog.go`, `utils/ansi` | **Port** as `terminal/backlog.rs`, `terminal/ansi.rs` | Splitting a character across reads, telling a bell from an OSC terminator, and telling a key from a terminal's own report are all still needed. |
| `utils/process` (`List`, `Runs`, `RunningInGroup`) | **Port** with nudges, as `utils/process.rs` | A nudge must land in the agent, never at the shell's prompt, where it would run as a command. |
| `WorkingFolders` (`lsof`) | **Later** | Only worktree sleep asks for it. |
| `Start`, `Watch`, `Said`, `ended`, `TerminalWatch.tsx` | **Later** | They serve the project's own agents and automations, which run with no page. |
| `{type:"terminal", session, state}` events | **Replace** with `{type:"terminals"}` | The page reads `GET /api/terminals` again, as it does for the tree. `useJson` covers it with no new reducer. |
| `context/context.go`, `catalog.go` | **Port** as `context/` | The brief: profile, project, repos, skills, personas, routes, the other agents, how to answer. Leave out `Unattended`, `hand_off` and `ask_person`. |
| `a2a/broker.go`, `deliver.go`, `nudge.go` | **Port** as `a2a/`, `terminal/nudge.rs` | Agents, messages, inbox and nudges. |
| `mcp/server.go` | **Port** `api` and the five `a2a_*` tools | See decision 2. `hand_off` and `ask_person` are **Later**, with runs. |
| Project name in the MCP URL | **Drop**: `/mcp/{token}` | The token already names the shell, which knows its project. A rename no longer breaks a running agent's URL. |
| Terminal ids counted in the page (`terminal:3`) | **Replace** with `crypto.randomUUID()` | Two browsers counting apart would both reach for `terminal:3`, and one would take the other's shell. |
| `KnownShells.ts` (localStorage) | **Replace** with a set held by the page | A session this page did not open itself was restored, so a new shell in its place is worth saying. |
| `TerminalSession.tsx`, `useXterm.ts`, `ReconnectingSocket.ts` | **Port** | Reconnecting with backoff, and dropping input typed while disconnected. |
| `TerminalsProvider`, `useTerminalsState` | **Replace** with a small `useBottomPanel` | Most of it followed renames and removals, which the daemon and `projectMoved` now cover. |
| `TerminalPanes.tsx`, `PaneLayout.ts` | **Port**, last | Splits are self-contained. |
| `TerminalAgentsPanel.tsx` | **Port** into Profile Settings | Edit a line, reset it, turn nudges on or off. |

## Daemon

1. **`events.rs`: the hub moves out of `Watcher`.** The broadcast sender and the closing signal become `Events { publish, subscribe, close }`, held in `AppState` and handed to both the watcher and the shells. `Event` gains `Terminals`. `/api/events` reads the hub, and nothing else about it changes.
2. **`terminal/`.** `Shells` holds `session → Arc<Shell>`; each shell has its project folder, pty, backlog, watcher and state. A thread per shell reads the pty, as the watcher already uses a thread for its blocking work. Methods: `attach`, `write`, `resize`, `detach`, `finish`, `states`, `nudge`, `project_moved`, `finish_project`, `close`. A shell that cannot start is still attached to and says why.
3. **Routes** in `api/terminal.rs`:
   - `GET /api/terminals/socket?session&project&root&agent&cols&rows&scheme` upgrades to a WebSocket. Frames and close codes stay as they were: `ready`, `output`, `exit`; `input`, `resize`; 4000 taken, 4001 ended, 4004 refused.
   - `GET /api/terminals` answers each session, its project and its state.
   - `DELETE /api/terminals?session=` ends one, and answers whether there was one.
   - `GET /api/terminal-agents` answers `AGENTS`.
4. **The Origin is checked by hand on the socket.** CORS does not cover WebSockets, so without this any web page the person visits could open a shell on their machine. The handler refuses an Origin that is missing or not in `$BROOD_WEB_ORIGINS`, before it upgrades.
5. **Only known projects.** `project` must be in `config.project_folders` and `root` one of its roots. A shell already running is reattached whatever became of either.
6. **Projects.** `rename` calls `shells.project_moved(from, to)`. `delete` calls `finish_project(folder)` before the folder is removed.
7. **Shutdown.** `main.rs` closes the shells with the hub, so no shell is left behind. The socket closes with 1001, and the page comes back to the new daemon.
8. **Profiles.** `PUT /api/profiles/{name}` takes `terminalAgentCommands` and `nudges`, merged by agent id; an empty line means the default, and an unknown agent is refused. The fields are already in `config/types.rs`.
9. **`context/`, `a2a/`, `mcp/`.** Opening a shell makes a token and sets `BROOD_BRIEF`, `BROOD_BRIEF_TOML`, `BROOD_BRIEF_MUSE`, `BROOD_MCP_URL` and `BROOD_MCP_CONFIG`. `/mcp/{token}` is stateless and answers JSON; it refuses any request with an Origin, and a token whose shell has ended. The MCP URL is built from the daemon's own port, never from the request's Host.

## Frontend

1. **`types/Terminal.ts`**, and `Tab` gains `{ kind: 'terminal'; id; root; agent?; layout? }` (`layout` arrives with splits). `parseStoredTabs` accepts it, and pruning already leaves every kind but `doc` alone.
2. **`utils/core/ReconnectingSocket.ts`**, **`utils/terminal/Terminals.ts`** (the socket's url, `endShell`), **`hooks/terminal/useXterm.ts`**, **`components/terminal/TerminalView.tsx`**. xterm is imported on first use, as Monaco is, and painted from the open profile's theme.
3. **`TabKinds.terminal`** is the one new entry; its `Pane` uses the existing `shown` prop. `useTabsState.close` ends the shell of each terminal tab it closes. A shell that exits closes its own tab.
4. **The New tab button** joins `TabStrip` after the tabs: Terminal, then each agent with its label and icon (`claude`, `muse` and `codex` are already in `Icon.tsx`). A new terminal opens in the project's first repo, or in the project's folder when it has none, which is the old rule until the branch menu returns to choose a checkout.
5. **`StatusDot`** on a terminal's tab: waiting, working or idle. `useTerminals` is `useJson('/api/terminals', ['terminals', 'resync'])`.
6. **Profile Settings** gains a Terminal Agents section.
7. **The bottom panel** (⌘J): one per project, a plain shell and each agent on a button, its height kept, and its shells attached while it is hidden. It sits between `TabPanes` and `LogBar`.
8. **Splits**: ⌘D to the right, ⌘⇧D below, each divider draggable, and the last pane to go takes the tab. The panel and the splits share one ported `ResizeHandle`.

## Order of work, one commit each

1. The `Events` hub moves out of `Watcher`. No change anyone can see; the existing tests hold it.
2. The daemon's shells, the socket, the list and the delete, with project rename, delete and shutdown.
3. Terminal tabs and the New tab button, with Terminal alone in it. **Terminals are back here.**
4. The brief, the broker and `/mcp/{token}`, with nudges.
5. Agents in the New tab menu, and their lines and nudges in Profile Settings. **Terminal agents are back here.**
6. Status dots.
7. The bottom panel.
8. Split panes.

Commits 1 to 5 are the port that was asked for; 6 to 8 finish the old behavior and can each wait. Start once the editor work now uncommitted in this worktree is committed: both touch `package.json`, `TabKinds.tsx`, `Tabs.ts` and `useTabsState.ts`.

## Tests

- **`daemon/tests/terminal.rs`**, from `old/backend/tests/terminal/shells_test.go`: answers typing; replays what was missed; a second watcher takes the shell; a split character arrives whole; Claude Code's session variables do not reach a shell; a line is typed once, after startup output settles; only an unwatched shell is reaped; a bell means waiting until somebody types; a nudge waits for typing to stop, and never goes to the shell's prompt or to another program.
- **`daemon/tests/api.rs`**: the socket refuses a missing or foreign Origin, an unknown project, an unknown root and an unknown agent; rename keeps a shell; delete ends it.
- **`daemon/tests/{context,a2a,mcp}.rs`**: the brief against the old golden files, less what was dropped; messages, names and inbox; a page and an ended token refused; a customised line that names `BROOD_MCP_` still gets the tools.
- **vitest**: stored terminal tabs parse and survive pruning; the pane layout rules, ported with splits.
- **e2e** in `tests/terminal/`, ported by name from `old/e2e/tests/terminal/`: a shell runs in the project; a reload comes back to the same shell; closing a tab ends its shell; a theme change repaints; an agent opens once in its own tab; two agents message each other; then the dots, the panel and the splits with their commits.
- **No test may start a real agent.** The fixture sets `SHELL=/bin/zsh` and an empty `ZDOTDIR`, so the person's own shell files are not read, and agent tests seed `terminalAgentCommands` with harmless lines.
- One e2e file at a time while working, and the whole suite once after commit 5, since this is a new feature.

## Later

The project's own agents and their runs, automations, `hand_off` and `ask_person`, watching a shell brood started, worktree sleep, and choosing a checkout for a new terminal.
