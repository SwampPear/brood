# daemon

The one brood backend that runs locally on the machine, written in Rust. It ports over most of the old backend (`old/backend`), but as a single process serving every project instead of one backend per project.

- `src/main.rs`: the entry point. Listens on `127.0.0.1:$BROOD_PORT` (default 4000) and starts the router.
- `src/api/`: the routes, one module per concern (`health.rs`, `config.rs`), and `mod.rs` with `AppState` and the router. Only pages on the origins in `$BROOD_WEB_ORIGINS` (comma separated) may reach it, through CORS.
- `src/config/`: the app's own state in the user data directory: `types.rs` (profiles, repo settings, the `<project>#<repo>` keys), `store.rs` (loading, migrating and saving config.json), `user_data.rs` (the user data folder).
- `src/events.rs`: the one feed every page listens to (`GET /api/events`, server-sent events), whoever publishes to it.
- `src/file/`: a root's files as a sorted tree (`read_tree`, `read_root`), and one of them read, written, made, moved or deleted (`doc.rs`).
- `src/watch/`: one recursive watch on the open project, and one on each worktree outside it, settled per root, that tells the events feed a root changed. The roots are read again when git makes, moves or removes a worktree or puts a checkout on another branch.
- `src/extension/`: the extensions in `$BROOD_EXTENSIONS_DIR`, their manifests, and `sdk.js`, which their pages import. [`../extensions/README.md`](../extensions/README.md) says what one is.
- `src/project.rs`: how a project folder is laid out, and its roots: the notes, each repo's own checkout (`repo:<name>`), and each of its worktrees (`repo:<name>:<folder>`, or its absolute path for one made outside the project).
- `src/worktree.rs`: a repo's branches and the worktrees they are checked out in, asked of git each time: listed, made, opened and removed.
- `src/terminal/`: login shells in ptys that outlive the pages watching them (`shells.rs` holds them, `shell.rs` is one, `spawn.rs` starts it), and the terminal agents one can open as (`agent.rs`). `GET /api/terminals/socket` attaches a page to one.
- `src/context/`: the brief a shell is born with, which tells an agent where it stands (`brief.rs`), and the skills and personas the project carries (`catalog.rs`). It is in the shell's `BROOD_BRIEF`, as a TOML string in `BROOD_BRIEF_TOML` and as a first message in `BROOD_BRIEF_MUSE`.
- `src/a2a.rs`: how the agents in a project reach each other: names, inboxes and nudges. An agent is one of them when its line takes brood's tools from `BROOD_MCP_URL` or `BROOD_MCP_CONFIG`.
- `src/api/mcp.rs`: those tools, as an MCP server at `/mcp/{token}`, where each shell has a token of its own. No page can call it.
- `src/agent/`: a project's agents, each a markdown file in its `agents/` folder (`file.rs`), and the runs made of them: one task follows each run's shell to its end (`runner.rs`), and `.brood/agents/run-log.json` keeps the last 200 (`log.rs`). `POST /api/agents/run` starts one, and so does a new pull request or issue in the repo its file names as `onPullRequest` or `onIssue` (`triggers.rs`): the open project's are polled every `$BROOD_GITHUB_POLL_SECONDS` (default 60), and where each poll left off is kept in memory, so what was opened before the first starts nothing.
- `src/github.rs`: what was opened in a GitHub repo, asked of the `gh` CLI under the person's own login. Only what an owner, member or collaborator opened counts, and nothing they wrote is read.
- `src/inbox/`: the questions agents have asked the person with `ask_person`, kept in memory until they are answered, dismissed, or their shell ends. `GET /api/inbox` adds the runs whose terminal needs somebody.
- `src/utils/`: `blocking.rs` (work that waits, off the threads that answer requests), `error.rs` (a refusal worth showing the person who asked), `fs.rs` (atomic JSON writes), `frontmatter.rs` (the `key: value` lines a markdown file opens with), `git.rs` (git, which never prompts and whose refusals are told in its words) and `process.rs` (what is running on the machine).
- `tests/`: one file per module under test, and `common/` with the real repositories some of them make.

`make dev` runs it, `make build` writes `target/release/brood-daemon`, `make vet` and `make test` check it.
