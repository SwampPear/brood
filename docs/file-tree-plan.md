# Plan: the project file tree and the file watcher

Port the sidebar's file tree (read-only) and the watcher that keeps it live from `old/` into the refactor. Rename, create, move, delete, drag, branch menus, and opening a file in an editor are later ports; nothing here blocks them.

## Principles

- **Carry the behavior, not the shape.** The old code grew around a Go backend with one process per project. The daemon is one process for every project, so what fits is a smaller design that does the same visible things.
- **Subtract first.** Every old part is either ported, replaced by something smaller, or dropped on purpose. The lists below name each one.
- **Generalize at the seam.** One `Root` concept (the project's notes, each repo's checkout, later each worktree) is read, watched and drawn by the same code. Nothing is written for "the project" and again for "a repo".
- **One place for each rule.** The ignore rule lives in `read_tree` only; the watcher asks it, it does not copy it.
- **No placeholder survives.** The hardcoded `PROJECTS` list on the page is replaced by the daemon's real data in this port. `PROFILES` stays; it is another port.
- **Keep the refactor's conventions.** Daemon: one module per concern with `tests/<module>.rs`; errors through `utils::error`; a short doc comment per item. Frontend: one component per file under `components/<feature>/`, types in `types/`, helpers in `utils/<area>/`, hooks in `hooks/<area>/`, Tailwind tokens from `globals.css`, shared row and icon-button styles from `components/core/`. Prose and comments are one line per paragraph. Tests: Rust under `daemon/tests/`, e2e under `tests/<feature>/`.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `file/tree.go` `ReadTree`, `Entry`, sort, hidden names | **Port**, as `file::read_tree` | Folders first, case-insensitive; only `.git` and `.DS_Store` hidden (dotfiles such as `.gitignore` and `.env` stay); a symlink is a file and is not followed; an unreadable folder fails the read, as before. |
| Ignored folders left out of repo checkouts (`git status --ignored`) | **Replace** with the `ignore` crate, repo checkouts only | Same result in-process, no git subprocess. The notes folder is not ignore-filtered, as before; it only leaves out `.repos` and `.brood`. Ignored *files* were drawn faintly in the old tree; this slice leaves them out and says so. |
| `file/tree.go` `Create/Move/Remove/Open/Save/ReadImage/Flatten/Search`, `confined *os.Root` | **Later** | Not read-only. |
| `watch/ignored.go` | **Drop** | The watcher does not filter by ignore at all (see Watcher). |
| `watch/repo.go` (status poll) | **Drop** | Exists for status badges, which are not in this slice. |
| `watch/watch.go` per-checkout watches, 1s reconcile ticker | **Replace** with one recursive `notify` watcher, re-pointed by `follow(project)` at startup and when the open project changes | The ticker only existed so a watch noticed a project opened elsewhere. |
| `settling` timers | **Port the rule**: fire 100 ms after the first change in a burst, no reset | Ready-made debouncers reset on every event and starve under a steady stream. |
| `utils/fs/watch.go` FSEvents drop flags | **Port** via `notify`'s `need_rescan()` → `Event::Resync` | A dropped kernel event must re-read everything. |
| `watch.Hub` | **Replace** with `tokio::sync::broadcast` | `Lagged` is the old drop-the-slow-listener; the page reconnects and reads everything. |
| `Event` `slept`, `terminal`, `agents`, extension fields | **Drop** | An enum `Event { Tree{root}, Resync }`; the rest become variants later. |
| `api/events.go` WebSocket + hand-written origin check | **Replace** with SSE, and **delete** the check | `EventSource` is bound by CORS, so the one allowlist in the CORS layer covers it. WebSockets needed their own check because they bypass CORS. |
| `useWorkspaceState.ts` | **Drop**, port the tree slice: read numbering (drop stale answers), no re-read on first connect, re-read on `resync` and reconnect | |
| `Explorer.tsx`, `TreeRow.tsx` | **Port** the read-only core | Row, expand and collapse, icon, name, tag. |
| `WorkspaceTree.tsx` agents/automations split, `rootStatuses`, `Confirm`, `CreateRepoDialog` | **Later** | |
| `Files.ts`, with `extensionOf` and `isImagePath` from `utils/core/Path` | **Port** all three into `utils/file/Files.ts`; `.chart` maps to `workflow` | `Path` does not exist in the refactor yet. |

## Daemon

1. **`AppState` and the `api/` module (subtractive on `main.rs`).** One `AppState { store, events, watcher }` replaces `Arc<Store>` as router state, so later commits do not touch every handler. Routes move to `api/mod.rs` (router), `api/health.rs`, `api/config.rs`; `main.rs` keeps the port, startup and shutdown. Add one CORS layer (`tower-http`) allowing only the origins in `BROOD_WEB_ORIGINS`. Test: an allowed origin gets the header, another does not.
2. **`file/` module.** `file::read_tree(dir, skip: &dyn Fn(&Path) -> bool)`; `Entry { kind, path, name, children }` with the old JSON shape. Repo checkouts pass an `ignore`-based skip (`hidden(false)`, no `.ignore`/`.rgignore`, `parents(false)`, `require_git(false)`, nested `.gitignore` honored); the notes folder passes a skip for `.repos` and `.brood`. Tests in `tests/file.rs`: sort order, dotfiles and `.gitignore` shown, `.git` and `.DS_Store` hidden, a symlink shown as a file, an ignored folder not read, a nested `.gitignore`, an unreadable folder errors.
3. **Roots.** `project::roots(dir) -> Vec<Root>`, `Root { name, label, dir }`. `PROJECT_ROOT = "project"` and `repo_root(name) = "repo:<name>"` are defined once in `project.rs` and mirrored in `types/Tree.ts`. The wire shape carries `label` so the page does not parse root names.
4. **Routes.**
   - `GET /api/projects` → `{ open, projects: [{ name, folder }] }`. The folder is the id, since two projects can share a name (`Config::project_folder` matches by basename).
   - `PUT /api/projects/open` `{ folder }` → `project::assert_project`, `Store::update`, `watcher.follow`, answers the same body; a missing or non-project folder is an `Invalid` error.
   - `GET /api/tree` → `{ project: folder | null, roots: [{ root, label, entries }] }`. Returning the project lets the page drop an answer that no longer matches. An `open_project` whose folder is gone answers an error, not an empty tree.
5. **`watch/` module.** `Watcher` owns one recursive `notify` watcher and the broadcast sender. `follow(Option<PathBuf>)` canonicalizes the project and each root once (FSEvents reports `/private/...`), re-points the watch, and publishes `Event::Resync`. `run()` calls `follow` with the saved `open_project` at startup; a watch that fails to start is logged and returned as an error from `PUT` and `/api/tree`. A heard path is mapped to the longest-matching canonical root, dropped if under `.git` or `.brood`, and settled per root by the 100 ms rule. **No ignore filter:** on settle the watcher calls `read_tree` and publishes `Event::Tree { root }` only if the result differs from the last one, so ignore logic exists once, content-only writes cause no refetch, and a nested `.gitignore` can never disagree with the tree. `need_rescan()` publishes `Resync`. Tests in `tests/watch.rs`: a burst publishes once, an ignored folder publishes nothing, a content-only write publishes nothing, two roots are told apart, `follow` publishes `Resync`, startup follows the saved project, a project reached through a symlink works.
6. **`GET /api/events` (SSE).** Subscribes to the broadcast channel, writes `{"type":"tree","root":...}`, maps `Lagged` to `{"type":"resync"}`, keep-alive every 15 s. **Each stream ends when shutdown starts** (`take_until` on a signal `shutdown()` fires); without it graceful shutdown never finishes, the CLI's `child.wait()` hangs and every `daemon.restart()` in e2e costs 5 s. Test: the daemon exits on SIGTERM while a client is connected; CORS applies to the SSE response.

Crates: `ignore`, `notify`, `tower-http` (cors), `tokio-stream` (`sync`); tokio gains `sync` and `time`. No `ws`, no git subprocess.

## Frontend

1. **`utils/core/Api.ts`**: `apiUrl(path)` from `NEXT_PUBLIC_API_URL`, **throwing when it is unset**, and a typed `getJson`/`putJson`.
2. **`types/Tree.ts`**: `TreeEntry`, `TreeRoot` (with `label`), `PROJECT_ROOT`.
3. **`hooks/explorer/useTree.ts`** (about 50 lines): reads `/api/tree` with a read counter so a stale answer is dropped, opens an `EventSource`, re-reads on any `tree` event, on `resync`, and on reconnect but **not** on the first open. Returns `{ project, roots, error }`.
4. **`hooks/explorer/useProjects.ts`**: `/api/projects`, `open(folder)`; re-reads on `resync` and reconnect through the same event source (one shared `EventSource` in a small `hooks/core/useEvents.ts`, so there is one connection). Replaces `PROJECTS`; `page.tsx` passes the real list and `onSelect`.
5. **`components/explorer/Tree.tsx`, `TreeRow.tsx`.** `role="tree"`, `treeitem`, `aria-expanded`, `aria-selected`; the row builds on `ROW_LAYOUT`. Plain `useState` for open folders (no persistence). Selecting a file only highlights it; opening is the editor's port.
6. **`utils/file/Files.ts`** (`iconFor`, `displayName`, `fileTag`, `extensionOf`, `isImagePath`) with vitest tests.
7. **`page.tsx`**: the tree under the project row.

## CLI, Makefile and e2e wiring (commit 1)

- The CLI passes `BROOD_WEB_ORIGINS=http://127.0.0.1:<web port>` to the daemon.
- `tests/Makefile` builds the frontend with `NEXT_PUBLIC_API_URL=http://127.0.0.1:$$api`, since the value is inlined at build time and the e2e API port is random per run.
- `tests/fixtures/brood.ts` passes `BROOD_WEB_ORIGINS=http://127.0.0.1:${BROOD_E2E_WEB_PORT}` when it spawns the daemon.

## Order of work, one commit each

1. `AppState`, `api/` split, CORS, the CLI, Makefile and fixture wiring above. Rust tests.
2. `file/`, `project::roots`, the three routes. Rust tests.
3. Frontend without live updates: `Api.ts`, types, `useProjects`, `useTree` (fetch only), `Tree`, `TreeRow`, `Files.ts`, page wiring, vitest. e2e in `tests/explorer/`: roots and files of a seeded project; selecting a project switches the tree. **Update `tests/project/projectMenu.e2e.ts` and `tests/layout/home.e2e.ts`**, which assert the hardcoded `handbook` and `notes`.
4. `watch/` and `GET /api/events`, with the shutdown rule. Rust tests.
5. Live updates in the frontend: `useEvents`, `useTree` and `useProjects` subscribe. e2e (positive cases only): write, delete and rename a file on disk and the tree follows. "Ignored changes do not re-read" is tested in `tests/watch.rs`, not in a browser.

Run one e2e file while working and the full suite once at the end.

## Seeding e2e

`fixtures/helpers.ts` `seedProject(sandbox, { repos, files })` writes `<projects>/<name>/.repos/<repo>/…` and notes into the sandbox (the folder `realpath`ed, as the sandbox already is) and a `config.json` naming it, then the test calls `daemon.restart()`.

## Open questions

- Linux: a recursive `notify` watch on a project holding `.repos/*/node_modules` is cheap on macOS (FSEvents) and costly on Linux (inotify per directory). The plan assumes macOS first, as the old code did.
- The old tree drew ignored files faintly. This slice omits them; say if you want them back before commit 2.
- Same-origin proxying through Next `rewrites` would not remove the build-time API URL and buffers streams, so the plan keeps CORS.
