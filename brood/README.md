# brood

The brood binary. `make dev` runs it, `make vet` checks it, `make test` tests it.

## Layout

Each package in `src/` has one job, and imports only the packages below it in this list. The deeper a package sits, the less it knows about brood.

- `cli`: the command line. It serves the api and nothing else: what brood does is a route, never a command.
- `api`: the http routes, all declared in `api.go`. Each route calls one method of the app. It answers only a request that names this computer, and of the pages in a browser only those on an origin given to `serve --origins`. With `serve --site`, it serves the built site in that folder at every path outside `/api`, and answers the pages brood serves itself too. An agent reaches brood's tools at `/mcp/{token}`, an MCP server over HTTP, where each shell has a token of its own. No page can call it.
- `listeners`: the ways into brood. Each gives a `Listener`: where brood listens, and who each connection is from.
- `app`: what brood does. One file a feature, each a method on `App`.
- `lib`: what brood is built from.
  - `a2a`: how the agents in a project reach each other: each has a name, an inbox, and a line typed into its terminal when there is mail, a nudge, unless its user's open profile has its nudges off. A shell is one of the agents when the line it opened with takes brood's tools from `BROOD_MCP_URL` or `BROOD_MCP_CONFIG`.
  - `agents`: a project's agents, each a markdown file in `agents` among its notes, whose frontmatter names the terminal agent that runs it and may name a model, or says the decision model answers it, with what it is told under that, and the runs made of them, logged in `agents/run-log.json` in the project's context folder. A file that cannot run is still listed, with why. A page reads a project's agents and runs at `GET /api/agents` and runs one at `POST /api/agents/run`: in a shell of its own that nobody watches, on its terminal agent's line with its model and task, once at a time. A run ends when its agent exits or calls the `hand_off` tool with a note, when it has gone on for an hour, or when its agent has worked and then sat idle for five minutes; time spent waiting on the person's answer counts toward neither. One that rings for the person, or has not started working in a minute, is stuck, which the inbox says. A run logged as running that is not going went with a brood that stopped, and reads as interrupted.
  - `auth`: the keys that prove who a user is.
  - `brief`: what a new shell is told about where it stands, before anybody tells it anything else: the open profile, the project and its repos, the skills and personas the project carries, each a folder with a `SKILL.md` in `.tools/.skills` or a `PERSONA.md` in `.personas`, and how to reach brood. It is in the shell's `BROOD_BRIEF`, as a TOML string in `BROOD_BRIEF_TOML`, and as a first message in `BROOD_BRIEF_MUSE`. The shell of an agent's run is told that nobody watches it, in place of how to answer the person.
  - `events`: the one feed that tells every page what changed, whoever publishes to it. A page reads it at `GET /api/events`, and one too far behind is told to read everything.
  - `extensions`: the extensions, each a folder of web files in `extensions` in the data folder, and the SDK their pages reach brood with.
  - `github`: what was opened in a GitHub repo, a pull request or an issue, since the last time brood asked. It asks the `gh` command, so the login is the person's own, and answers only the numbers of those whose author has a say in the repo, never a word an author wrote. Nothing in brood asks it yet.
  - `inbox`: what the agents have asked the person, each with the `ask_person` tool, in place of the last question of the same shell. A question waits until the person answers it, which reaches its agent as mail, or dismisses it, or its shell ends. A page reads a project's questions at `GET /api/inbox`, with the runs of its agents that are stuck.
  - `models`: the two models the person sets, kept with their hosts' keys in `models.json` in the data folder, which its owner alone can read: a decision model answers typed questions, and a reasoning model writes JSON in a schema. Each is asked with a key that goes to its host and nowhere else, and that no page is shown.
  - `project`: how a project's folder is laid out, how one is made, moved and deleted, how a repo is started in one, how a repo's branches are listed, cut and checked out each in a worktree of its own, how its roots and their files are read, and how a file in a root is read and changed without leaving the root.
  - `state`: what brood remembers between runs: the config, kept in `config.json` in the data folder and read afresh each time, so what another program saved there is seen and kept.
  - `terminal`: the shells, each a login shell in a pty that outlives the pages watching it, what each has said and is doing, and the terminal agents, the programs a terminal can open as. A page reaches a shell over a WebSocket at `GET /api/terminals/socket`. A shell may also be started with no page, which says once how it ended. A nudge is typed into a shell only while its agent holds the terminal, once it is quiet and the person has stopped typing.
  - `users`: what a user is.
  - `utils`: helpers that know nothing about brood.
  - `watch`: the watch on the open project, which reads it again after each burst of changes on disk and tells the events which root's files changed and whether an agent's file did, or to read everything when the roots did.

Every test lives in `tests/` and runs the built binary or the api.

## Adding to it

- A feature: add a method on `App` in its own file in `app/`, then a route for it in `api/api.go`.
- A way in: add a file in `listeners/` with an `On…` function that returns a `Listener`, then start it in `cli/serve.go`.
