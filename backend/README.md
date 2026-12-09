# backend

brood's server, in Go, on `127.0.0.1:4242` or `$BROOD_PORT`. Browsers may call it from the origins in `$BROOD_WEB_ORIGINS` (comma-separated), by default the site on port 3000. It answers only requests addressed to `localhost` or a loopback address, so a page whose name was pointed at 127.0.0.1 cannot reach it.

On start it sets up its user data directory, the way VS Code does: `brood/` in the OS's config directory (`~/Library/Application Support/brood` on macOS, `$XDG_CONFIG_HOME/brood` or `~/.config/brood` on Linux, `%AppData%\brood` on Windows), or `$BROOD_USER_DATA_DIR`. It holds `User/settings.json`, written as `{}` the first time and never overwritten, and `config.json`, the app's own state: which profile is in use and which project each profile has open, then which worktrees each repo shows and each repo's settings. Nothing in it lists profiles or projects: those are folders, read from disk. A `config.json` that will not parse is moved aside to `config.json.malformed`, reported, and the run starts from the defaults; one from before profiles were folders keeps only which profile is in use and what each repo saved.

The brood home is `$BROOD_HOME`, or `~/.brood` when unset, made on start. A profile is a folder in it holding `profile.json`, the profile's colour, theme and agent lines; its name is the folder's. A profile's projects are the folders in its own that hold `.repos/`, and a folder without it is neither listed nor opened. Every project route works on the profile in use, and refuses when there is none. A new project is made in the profile's folder with `.repos/` in it, and a folder already under that name is refused rather than adopted. A project's top level is its own notes, and each repo's primary checkout is `.repos/<name>/` itself. A repo kept the old way, its checkout in `.repos/<name>/local/` with branches' checkouts beside it, is moved into this layout when its project opens or the server starts on it, and git is told where each worktree went. Opening or creating a project makes `.brood/` in its folder, where brood keeps the project's context. Renaming a project renames its folder, and renaming a profile its folder with every project in it; git is told where each worktree went, and what was saved for each repo follows. Deleting a project removes its folder, and deleting a profile removes its folder with every project in it. Git runs through the `git` CLI, never prompting and with ssh in batch mode, and a commit is signed with the machine's own `user.name` and `user.email`. Names starting with a dot are hidden, and a name matches only its spelling on disk. Every branch with a folder is a git worktree in the project's `.brood/worktrees/<repo>/<branch>`, with a slash in its name made a dash, and deleting a repo takes its worktrees with it. Which worktrees there are and what each is on is always asked of git, so one made or switched in a terminal is listed as it stands, and one made anywhere else is listed but never removed.

## Routes

JSON in and out. A refusal is a 400, 404 or 409 with `{"error": "..."}`, worded to be shown as it is.

```
GET    /api/health
GET    /api/config                     {profile, project}
GET    /api/profiles                   {profiles: [{name, color, theme, agentCommands: {<agent>: line}, nudges: {<agent>: true}, mother: {agent, unlocked} | null}]}, holding only the lines a profile wrote and the agents it switched nudges on for, and never mother's passphrase or its hash
POST   /api/profiles        {name, color}   makes its folder in the home, on the sand theme, and switches to it, answers the config
PUT    /api/profiles        {from, name?, color?, theme?, agentCommands?: {<agent>: line}, nudges?: {<agent>: bool}, mother?: {agent?, passphrase?}}   changes what is given on the profile named from, an empty line putting that agent back on its default, a new name renaming its folder, answers the config; a passphrase of 12 characters or more is kept as a PBKDF2 hash in profile.json and in memory until the server stops, and mother is set up only with one
POST   /api/mother/unlock   {passphrase}    holds the open profile's mother passphrase again, as after a restart, once it matches the hash
POST   /api/profiles/open   {name}          answers the config
DELETE /api/profiles        ?name=          removes its folder with every project in it, opening the next profile if it was open, answers the config
GET    /api/projects                   {projects: [{name, path}]}
POST   /api/projects        {name}          makes the project's folder in the profile's and opens it, answers the config
POST   /api/projects/open   {name}          answers the config
PUT    /api/projects        {from, to}      renames its folder, answers the config
DELETE /api/projects        ?name=          removes its folder, opens the profile's first other project if it was open, answers the config
GET    /api/tree                       {roots: [{root: "project", entries}, {root: "repo:<name>", label, entries, changes?, ignored?}]} for the open project, each open worktree a root of its own, repo:<name>:<branch>, after its repo, the project's own notes first where it keeps any; a repository's tree carries branch, what its open checkout is on (empty when detached), changes, {path: "added" | "modified" | "removed" | "renamed" | "conflicted"}, and ignored, the files git ignores, and leaves out the folders git ignores
POST   /api/repos           {name, git?: "none" | "local" | "remote", remoteUrl?, branch?}   makes one with a README.md, answers its root: none (the default) is a plain folder, local a repository on branch main with the README as its first commit, remote a clone of branch (main by default), or a local one with remoteUrl as origin when the remote has no branches yet; refused, it leaves nothing behind
PUT    /api/repos           {from, to}      renames a repo: its folder in .repos and its worktrees in .brood/worktrees move to the new name, git is told where each worktree went, and its open worktrees stay open
GET    /api/repos/details   ?name=          {name, isRepository, remoteUrl?, defaultBranch?}: origin's URL, and the default branch: the one chosen, or else the one origin's HEAD names, or main
PUT    /api/repos/default-branch {name, branch}  chooses the default branch, one of the repo's local branches, which new branches are cut from and whose checkout leads the repo; an empty branch goes back to origin's
DELETE /api/repos           ?name=
GET    /api/doc             ?project=&root=&path=    {text}, from the named project whether or not it is open; refuses a folder, a file over 4 MB and one that is not UTF-8 text
PUT    /api/doc             {project, root, path, text}   replaces a file's text in the named project, keeping its mode; refuses one that is not there
GET    /api/branches        ?root=          {branches: [{name, folder, checkedOut, primary, outside, detached, locked, prunable, remoteOnly}], open}: checkouts first, the primary leading, then branches with none; open is the branches whose worktrees show beside the repo
POST   /api/branches        {root, name}    cuts a branch off the repo's default branch, local or else origin's, into a worktree in the project's .brood/worktrees, and opens it
POST   /api/branches/open   {root, name}    shows a branch's worktree beside the repo as root repo:<name>:<branch>, making it if new: fetched from origin first, and tracking it when only there
DELETE /api/branches        ?root=&name=    takes a worktree off disk and out of the tree and keeps its branch; never the primary checkout, and never a worktree with changes not committed
POST   /api/doc             {root, path, kind: "file" | "dir"}
POST   /api/doc/move        {root, from, to}
DELETE /api/doc             ?root=&path=    a folder goes with everything in it
GET    /api/agents                     {agents: [{id, defaultCommand}]}, the agents a terminal can open as, in the order they are offered
GET    /api/terminal        ?session=&project=&agent=&mother=&scheme=&cols=&rows=   a WebSocket onto a login shell, a new one opening in the named project's folder, told its ground is light or dark by scheme and, given an agent, typing the open profile's line for it or else its default once the shell's output has settled; mother=1 opens it as mother, the agent the profile chose, refused while mother is not set up, is locked or its agent runs a line the profile wrote
GET    /api/a2a/agents                 {agents: [{id, agent, profile, project, role, since}]}, the agents brood runs in the open project
GET    /api/a2a/disputes               {disputes: [{id, path, title, state, raisedBy, parties, about, positions, question?, ruling?, reasoning?, ruledBy?}]}, the open project's, newest first
DELETE /api/terminal        ?session=       ends the shell, answers {closed}
GET    /api/events                     a WebSocket sending {type: "tree", root} whenever something under a root changed on disk, whoever changed it
*      /mcp/<token>/<profile>/<project>   brood's MCP tools for one profile's project, over streamable HTTP, for the shell the token was made for
```

The open project is watched for the life of the server: its folder with FSEvents on macOS (cgo; a build without cgo, and Linux and Windows, fall back to fsnotify with a watch per folder), and each repo's git state by a 200 ms poll of its index, HEAD and refs, which catches a commit that touches no file in the tree. Changes to a root are sent 100 ms after the first, folding in the rest, so a burst is sent once and a steady stream every 100 ms. Git's own folder and the folders git ignores, asked of `git check-ignore` as each is met and asked again when that repo's `.gitignore` changes, are never reported as a change to the tree, and fsnotify never watches inside them; a folder fsnotify cannot watch, its limit reached, is said once on stderr. The watcher takes up what to watch every second, and at once after any request that changes something.

A new shell is born with brood's brief and where its tools are: `BROOD_BRIEF`, the same as a TOML string in `BROOD_BRIEF_TOML` for Codex, with a closing line for Muse in `BROOD_BRIEF_MUSE`, and `BROOD_MCP_URL` and `BROOD_MCP_CONFIG`. Each agent's default line hands these over the way that agent takes them. A shell running a default line is given the brief that names the MCP tools; a plain shell, or a line the profile wrote, is given the one that names the routes. The MCP URL names the shell's profile and project, so an agent's tools stay on its own project whichever profile or project the app opens later. Its token is made for that shell alone, so only shells the server opened can reach the tools, each only on its own profile and project, and the server knows which shell is calling; a request carrying an `Origin`, which every page sends, is refused. The tools are `list_tree`, `read_doc`, `search_docs`, `edit_doc`, `write_doc`, `move_doc` and `delete_doc` on that project's roots, its own notes and each repo's open checkout, `api` for the routes `internal/mcp/allowed.go` lists, and the `a2a_` tools.

A shell opened as an agent running its default line is one of the project's agents, and the `a2a_` tools let it reach the others: message one by its card id, mother or all, raise a dispute, and read its inbox. One agent per project is mother, opened with `mother=1`, handed the passphrase in `BROOD_MOTHER_PASSPHRASE`, and made mother by `a2a_claim_mother`; mother sees a copy of every message, rules on disputes and escalates to the person. A dispute is a markdown file in the project's `a2a/disputes/`, and the person rules on an escalated one by writing under its `## Ruling` heading, which the server picks up when the project's files change. Messages live in memory and die with the shells. An agent whose profile switched its nudges on is nudged when it has mail: a `[brood a2a]` line and a return typed into its terminal once its output has settled, the person has not typed for five seconds, and the agent rather than the shell holds the terminal, at most one every 30 seconds. A nudge cannot see a prompt the agent is showing, which is why nudges are off by default. A card that gives mother a wrong passphrase waits ten seconds before it may try again. Every shell's tools stay its own, but a plain shell or one running a line the profile wrote is not one of the agents.

A terminal socket sends `{type: "ready", session, resumed}` first, then `{type: "output", data}` and finally `{type: "exit", code}`, and takes `{type: "input", data}` and `{type: "resize", cols, rows}`. A shell is named by the client and outlives its socket: asking for the same session again resumes it and replays the last 256 KB it said. It ends when it exits, when its session is deleted, or after a day with nobody attached. A close code from 4000 up means do not reconnect: 4000 another socket took the shell, 4001 the shell was ended, 4004 there is no such project to open a new one in, or no such agent. Any other close is worth reconnecting after.

## Running it

```sh
make dev     # run the server
make build   # bin/brood-backend
make vet     # gofmt and go vet
make test    # go test ./...
```

## Layout

```
cmd/server/        The entry point
internal/a2a/      The agents' cards, messages and disputes, mother's role, and the nudges that tell an idle agent it has mail
internal/api/      The HTTP server and its routes
internal/app/      The workspace: the config and the folders of the brood home, kept in step
internal/apperr/   Refusals, by kind
internal/brief/    What an agent opened in a terminal is told about where it stands
internal/catalog/  The skills and personas a project carries
internal/config/   config.json, read and written
internal/git/      The git CLI: no prompts, batch-mode ssh, a timeout
internal/home/     The home's layout: profiles and projects as folders, .repos, .brood, and repos as folders
internal/mcp/      brood's MCP tools, and the routes the api tool may call
internal/settings/ The user data directory and the settings file in it
internal/terminal/ Login shells in ptys that outlive the sockets watching them
internal/tree/     A repo's files as the sidebar draws them, and changes to them
internal/watch/    The open project's files and git state, watched, and the changes sent to the page
internal/worktree/ A repo's branches and the worktrees they are checked out in
tests/             One folder per package under test
```
