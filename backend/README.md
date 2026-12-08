# backend

brood's server, in Go, on `127.0.0.1:4242` or `$BROOD_PORT`. Browsers may call it from the origins in `$BROOD_WEB_ORIGINS` (comma-separated), by default the site on port 3000. It answers only requests addressed to `localhost` or a loopback address, so a page whose name was pointed at 127.0.0.1 cannot reach it.

On start it sets up its user data directory, the way VS Code does: `brood/` in the OS's config directory (`~/Library/Application Support/brood` on macOS, `$XDG_CONFIG_HOME/brood` or `~/.config/brood` on Linux, `%AppData%\brood` on Windows), or `$BROOD_USER_DATA_DIR`. It holds `User/settings.json`, written as `{}` the first time and never overwritten, and `config.json`, the app's own state: the profiles, which one is in use, which project is open, the projects opened most recently, every project and the folder it stands in, and which worktrees each repo shows. A `config.json` that will not parse is moved aside to `config.json.malformed`, reported, and the run starts from the defaults. A config from before project paths were saved imports the folders in `$BROOD_HOME`, or `~/.brood` when unset, on first start after upgrading.

A project is a folder anywhere on disk, named in `config.json` with its path; there is no projects folder of brood's own. A new project is made in a location you choose, with `.repos/` in it, and a folder already under that name is refused rather than adopted. Opening a folder adds it as a project where it stands, named after it; a folder inside a project, or one holding a project, is refused. A project's top level is its own notes, and its repos are in `.repos/<name>/`, each one's files in its primary checkout `local/`; a folder without `.repos` has its top-level folders as its repos and no notes of its own, and nothing in it is moved. Opening or creating a project makes `.brood/` in its folder, where brood keeps the project's context. Renaming a project changes only the name brood knows it by, never its folder; deleting one removes its folder from disk, and one whose folder is gone drops out of the list. Git runs through the `git` CLI, never prompting and with ssh in batch mode, and a commit is signed with the machine's own `user.name` and `user.email`. Names starting with a dot are hidden, and a name matches only its spelling on disk. Every branch with a folder is a git worktree in the project's `.brood/worktrees/<repo>/<branch>`, with a slash in its name made a dash; one made beside `local` before that is still the repo's own, and deleting a repo takes its worktrees with it. Which worktrees there are and what each is on is always asked of git, so one made or switched in a terminal is listed as it stands, and one made anywhere else is listed but never removed. Open Project picks the folder with the system's own folder dialog, started in the user's home folder: osascript on macOS, PowerShell on Windows, and zenity or else kdialog on Linux.

## Routes

JSON in and out. A refusal is a 400, 404 or 409 with `{"error": "..."}`, worded to be shown as it is.

```
GET    /api/health
GET    /api/config                     {profile, project, recentProjects}
GET    /api/profiles                   {profiles: [{name, color, theme, agentCommands: {<agent>: line}}]}, holding only the lines a profile wrote
POST   /api/profiles        {name, color}   makes one on the sand theme and switches to it, answers the config
PUT    /api/profiles        {from, name?, color?, theme?, agentCommands?: {<agent>: line}}   changes what is given on the profile named from, an empty line putting that agent back on its default, answers the config
POST   /api/profiles/open   {name}          answers the config
DELETE /api/profiles        ?name=          forgets the profile, opening the next if it was open, and leaves every project, answers the config
GET    /api/projects                   {projects: [{name, path}]}
POST   /api/projects        {name, parent}  makes the project's folder in parent and opens it, answers the config
POST   /api/projects/open   {name}          answers the config
POST   /api/projects/link   {path}          opens the folder as a project named after it, adding it unless it is already one; refuses a folder inside a project or holding one; answers the config
POST   /api/folders/choose             {path | null}, from the system's folder dialog started in the user's home folder; null when cancelled
PUT    /api/projects        {from, to}      renames, answers the config
DELETE /api/projects        ?name=          removes its folder, opens the next recent one if it was open, answers the config
GET    /api/tree                       {roots: [{root: "project", entries}, {root: "repo:<name>", label, entries, changes?, ignored?}]} for the open project, each open worktree a root of its own, repo:<name>:<branch>, after its repo, the project's own notes first where it keeps any; a repository's tree carries branch, what its open checkout is on (empty when detached), changes, {path: "added" | "modified" | "removed" | "renamed" | "conflicted"}, and ignored, the files git ignores, and leaves out the folders git ignores
POST   /api/repos           {name, git?: "none" | "local" | "remote", remoteUrl?, branch?}   makes one with a README.md, answers its root: none (the default) is a plain folder, local a repository on branch main with the README as its first commit, remote a clone of branch (main by default), or a local one with remoteUrl as origin when the remote has no branches yet; refused, it leaves nothing behind
DELETE /api/repos           ?name=
GET    /api/doc             ?project=&root=&path=    {text}, from the named project whether or not it is open; refuses a folder, a file over 4 MB and one that is not UTF-8 text
PUT    /api/doc             {project, root, path, text}   replaces a file's text in the named project, keeping its mode; refuses one that is not there
GET    /api/branches        ?root=          {branches: [{name, folder, checkedOut, primary, outside, detached, locked, prunable, remoteOnly}], open}: checkouts first, local leading, then branches with none; open is the branches whose worktrees show beside the repo
POST   /api/branches        {root, name}    cuts a branch off the checkout the root names, into a worktree in the project's .brood/worktrees, and opens it
POST   /api/branches/open   {root, name}    shows a branch's worktree beside the repo as root repo:<name>:<branch>, making it if new: fetched from origin first, and tracking it when only there
DELETE /api/branches        ?root=&name=&deleteBranch=  takes a worktree off disk and out of the tree and keeps its branch, or with deleteBranch=true deletes the branch too, with commits only on it (git branch -D); never the primary checkout, and never a worktree with changes not committed
POST   /api/doc             {root, path, kind: "file" | "dir"}
POST   /api/doc/move        {root, from, to}
DELETE /api/doc             ?root=&path=    a folder goes with everything in it
GET    /api/agents                     {agents: [{id, defaultCommand}]}, the agents a terminal can open as, in the order they are offered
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
internal/app/      The workspace: the config and the project folders it names, kept in step
internal/apperr/   Refusals, by kind
internal/brief/    What an agent opened in a terminal is told about where it stands
internal/catalog/  The skills and personas a project carries
internal/chooser/  The system's own folder dialog
internal/config/   config.json, read and written
internal/git/      The git CLI: no prompts, batch-mode ssh, a timeout
internal/home/     A project folder's layout: .repos, .brood, and repos as folders
internal/mcp/      brood's MCP tools, and the routes the api tool may call
internal/settings/ The user data directory and the settings file in it
internal/terminal/ Login shells in ptys that outlive the sockets watching them
internal/tree/     A repo's files as the sidebar draws them, and changes to them
internal/watch/    The open project's files and git state, watched, and the changes sent to the page
internal/worktree/ A repo's branches and the worktrees they are checked out in
tests/             One folder per package under test
```
