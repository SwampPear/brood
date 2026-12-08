# backend

brood's server, in Go, on `127.0.0.1:4242` or `$BROOD_PORT`. Browsers may call it from the origins in `$BROOD_WEB_ORIGINS` (comma-separated), by default the site on port 3000. It answers only requests addressed to `localhost` or a loopback address, so a page whose name was pointed at 127.0.0.1 cannot reach it.

On start it sets up its user data directory, the way VS Code does: `brood/` in the OS's config directory (`~/Library/Application Support/brood` on macOS, `$XDG_CONFIG_HOME/brood` or `~/.config/brood` on Linux, `%AppData%\brood` on Windows), or `$BROOD_USER_DATA_DIR`. It holds `User/settings.json`, written as `{}` the first time and never overwritten, and `config.json`, the app's own state: the profiles, which one is in use, which project is open, the projects opened most recently, the folders linked as projects, and which checkout each repo is open on. A `config.json` that will not parse is moved aside to `config.json.malformed`, reported, and the run starts from the defaults.

Projects live apart from that, in `~/.brood` or `$BROOD_HOME`: one folder per project. A project's top level is its own notes, and its repos are in `.repos/<name>/`, each one's files in its primary checkout `local/`. A home project from before `.repos`, whose top-level folders were its repos, has them moved to `.repos/<name>/local` the first time it is read. Each repository's worktrees are read before the move and repaired after it, wherever they landed, as is a moved folder that is a worktree of a repository elsewhere; a repair git refuses is reported on stderr, since the move is already done. Git runs through the `git` CLI, never prompting and with ssh in batch mode, and a commit is signed with the machine's own `user.name` and `user.email`. Names starting with a dot are hidden, and a name matches only its spelling on disk. Every project is its folder: deleting one removes the folder, and one whose folder is gone drops out of the list. Opening, creating or linking a project makes `.brood/` in its folder, where brood keeps the project's context. A project can also be a folder anywhere else, linked by its path in `config.json` and opened where it stands, whether opened as it is or made new in a chosen location, where a folder already under that name is refused rather than adopted: brood never creates or moves a linked folder, so renaming one changes only the name brood knows it by, but deleting one removes it from disk like any other. Every branch with a folder is a git worktree in the project's `.brood/worktrees/<repo>/<branch>`, with a slash in its name made a dash; one made beside `local` before that is still the repo's own, and deleting a repo takes its worktrees with it. A repo is open on one checkout at a time: its tree, its documents and the terminals opened from it use that one, and a checkout that goes away, however, leaves the repo on `local`. Which worktrees there are and what each is on is always asked of git, so one made or switched in a terminal is listed as it stands, and one made anywhere else is listed but never removed. Renaming a home project repairs every worktree in it the same way, after the rename is saved. A linked folder with a `.repos` is read like a home project; one without has its top-level folders as its repos and no notes of its own, and nothing in it is moved. A home folder under a linked project's name is shadowed by it. Open Project picks the folder with the system's own folder dialog: osascript on macOS, PowerShell on Windows, and zenity or else kdialog on Linux.

## Routes

JSON in and out. A refusal is a 400, 404 or 409 with `{"error": "..."}`, worded to be shown as it is.

```
GET    /api/health
GET    /api/config                     {profile, project, recentProjects}
GET    /api/profiles                   {profiles: [{name, color, theme, agentCommands: {<agent>: line}}]}, holding only the lines a profile wrote
POST   /api/profiles        {name, color}   makes one on the sand theme and switches to it, answers the config
PUT    /api/profiles        {from, name?, color?, theme?, agentCommands?: {<agent>: line}}   changes what is given on the profile named from, an empty line putting that agent back on its default, answers the config
POST   /api/profiles/open   {name}          answers the config
DELETE /api/profiles        ?name=          forgets the profile and opens the next, then removes every project folder in the home, answers the config
GET    /api/projects                   {projects: [{name, path, linked}]}
POST   /api/projects        {name}          makes one and opens it, answers the config
POST   /api/projects/open   {name}          answers the config
POST   /api/projects/link   {path}          opens the folder as a project named after it, linking it unless it is already linked or a project in the home; refuses the home, a folder holding it and one inside a home project; answers the config
POST   /api/folders/choose             {path | null}, from the system's folder dialog started in the home; null when cancelled
PUT    /api/projects        {from, to}      renames, answers the config
DELETE /api/projects        ?name=          removes its folder, a linked one's where it stands, opens the next recent one if it was open, answers the config
GET    /api/tree                       {roots: [{root: "project", entries}, {root: "repo:<name>", label, entries, changes?, ignored?}]} for the open project, the project's own notes first where it keeps any; a repository's tree carries branch, what its open checkout is on (empty when detached), changes, {path: "added" | "modified" | "removed" | "renamed" | "conflicted"}, and ignored, the files git ignores, and leaves out the folders git ignores
POST   /api/repos           {name, git?: "none" | "local" | "remote", remoteUrl?, branch?}   makes one with a README.md, answers its root: none (the default) is a plain folder, local a repository on branch main with the README as its first commit, remote a clone of branch (main by default), or a local one with remoteUrl as origin when the remote has no branches yet; refused, it leaves nothing behind
DELETE /api/repos           ?name=
GET    /api/doc             ?project=&root=&path=    {text}, from the named project whether or not it is open; refuses a folder, a file over 4 MB and one that is not UTF-8 text
PUT    /api/doc             {project, root, path, text}   replaces a file's text in the named project, keeping its mode; refuses one that is not there
GET    /api/branches        ?root=          {branches: [{name, folder, checkedOut, primary, outside, detached, locked, prunable, remoteOnly}], active}: checkouts first, local leading, then branches with none
POST   /api/branches        {root, name}    cuts a branch off the one the repo is open on, into a checkout of its own; the repo stays where it was
POST   /api/branches/open   {root, name}    opens the repo on a branch's checkout, making it if new: fetched from origin first, and tracking it when only there
DELETE /api/branches        ?root=&name=    takes a checkout off disk and keeps its branch; never local or one made outside, and never with --force
POST   /api/doc             {root, path, kind: "file" | "dir"}
POST   /api/doc/move        {root, from, to}
DELETE /api/doc             ?root=&path=    a folder goes with everything in it
GET    /api/agents                     {agents: [{id, defaultCommand}]}, the agents a terminal can open as, in the order they are offered
DELETE /api/data                       forgets every profile and project, then removes the project folders, answers the config
GET    /api/terminal        ?session=&project=&root=&agent=&scheme=&cols=&rows=   a WebSocket onto a login shell, a new one opening in the folder of root if given, a repo's open checkout, or else the named project's folder, told its ground is light or dark by scheme and, given an agent, typing the open profile's line for it or else its default once the shell's output has settled
DELETE /api/terminal        ?session=       ends the shell, answers {closed}
GET    /api/events                     a WebSocket sending {type: "tree", root} whenever something under a root changed on disk, whoever changed it
*      /mcp/<token>/<project>          brood's MCP tools for one project, over streamable HTTP, for the agents brood launches
```

The open project is watched for the life of the server: its folder with FSEvents on macOS (cgo; a build without cgo, and Linux and Windows, fall back to fsnotify with a watch per folder), and each repo's git state by a 200 ms poll of its index, HEAD and refs, which catches a commit that touches no file in the tree. Changes to a root are sent 100 ms after the first, folding in the rest, so a burst is sent once and a steady stream every 100 ms. Git's own folder and the folders git ignores, asked of `git check-ignore` as each is met and asked again when that repo's `.gitignore` changes, are never reported as a change to the tree, and fsnotify never watches inside them; a folder fsnotify cannot watch, its limit reached, is said once on stderr. The watcher takes up what to watch every second, and at once after any request that changes something.

A new shell is born with brood's brief and where its tools are: `BROOD_BRIEF`, the same as a TOML string in `BROOD_BRIEF_TOML` for Codex, with a closing line for Muse in `BROOD_BRIEF_MUSE`, and `BROOD_MCP_URL` and `BROOD_MCP_CONFIG`. Each agent's default line hands these over the way that agent takes them. A shell running a default line is given the brief that names the MCP tools; a plain shell, or a line the profile wrote, is given the one that names the routes. The MCP URL names the shell's project, so an agent's tools stay on its own project whichever one the app opens later. Its token is made fresh each time the server starts, so only shells it opened can reach the tools, and a request carrying an `Origin`, which every page sends, is refused. The tools are `list_tree`, `read_doc`, `search_docs`, `edit_doc`, `write_doc`, `move_doc` and `delete_doc` on that project's roots, its own notes and each repo's open checkout, and `api` for the routes `internal/mcp/allowed.go` lists.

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
internal/api/      The HTTP server and its routes
internal/app/      The workspace: the projects home and the config, kept in step
internal/apperr/   Refusals, by kind
internal/brief/    What an agent opened in a terminal is told about where it stands
internal/catalog/  The skills and personas a project carries
internal/chooser/  The system's own folder dialog
internal/config/   config.json, read and written
internal/git/      The git CLI: no prompts, batch-mode ssh, a timeout
internal/home/     Projects and repos as folders, and the .repos layout
internal/mcp/      brood's MCP tools, and the routes the api tool may call
internal/settings/ The user data directory and the settings file in it
internal/terminal/ Login shells in ptys that outlive the sockets watching them
internal/tree/     A repo's files as the sidebar draws them, and changes to them
internal/watch/    The open project's files and git state, watched, and the changes sent to the page
internal/worktree/ A repo's branches and the worktrees they are checked out in
tests/             One folder per package under test
```
