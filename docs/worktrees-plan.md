# Plan: worktrees and the branch menu

**Status: steps 1 to 3 are built. The branch menu, step 4, is next.** Show every worktree of a repo in the sidebar, and put back the branch menu at the end of the tab strip: pick a branch to work in its checkout, or make a new one. The old code is `old/backend/internal/{worktree,utils/git}`, `old/backend/internal/app/branches.go`, `old/frontend/src/components/explorer/BranchMenu.tsx` and the checkout half of `old/frontend/src/utils/tabs/Tabs.ts`.

## Where this starts

- The file-tree and tabs plans left this for later, and no plan took it up. The terminals plan then opened every terminal in a repo's primary checkout, for the same reason.
- `daemon/src/project.rs` knows where worktrees are kept, moves them with a renamed project and deletes them with a repo. `config.json` has `open_worktrees` and each repo's `default_branch`. Nothing lists, opens, makes or removes a worktree.
- `project::roots` is where the tree, files, terminals and the watcher all learn what folders there are. A worktree that is a root there is read, edited and opened in a terminal with no further work in those routes.

## Principles

- **A worktree is a root.** Nothing is written for "a repo" and again for "a worktree".
- **Git is asked, never guessed at.** An agent makes worktrees from its terminal, so what exists comes from `git worktree list` and not from folder names or the config.
- **Nothing is forced.** Git refuses to remove a worktree with changes or a lock, and its words are shown.

## Decisions, each taken as recommended

1. **A worktree's root is named for its folder, not its branch**: `repo:brood:general-refactor`, or its absolute path for one made outside the project. Recommended. The old app named it for its branch, so switching branch inside a worktree orphaned its tabs, and much of the old `Tabs.ts` was there to cope. A folder does not change. The sidebar still shows the branch.
2. **The strip shows one checkout's tabs at a time**, as it did. Choosing a checkout brings back the tab last on show in it. The project's own notes, its agents, settings and the inbox show whichever checkout is chosen; in the old app the notes were filtered too. Recommended, since they belong to no branch.
3. **Sleeping worktrees wait for a plan of their own.** Recommended. Putting idle worktrees away, setting their ignored files aside and waking them is over 500 lines of the old backend, and the selector does not need it. The cost: a branch the old app put to sleep opens here without its set-aside files, such as a `.env`. They stay untouched in `.brood/asleep`.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `utils/git/worktree.go`, and `OriginHead`, `Refs`, `CheckBranchName`, `FetchFromOrigin` | **Port** into `daemon/src/utils/git.rs` | Git never prompts for a login there, and its failures are told in its own words. `project::relocated` uses it too. |
| `worktree.go`: list, create, open, remove | **Port** as `daemon/src/worktree.rs` | The rules are right: a slash becomes a dash in the folder, a branch is checked out once, and one made outside the project is not removed. |
| `OpenWorktrees` in the config | **Drop** the use of it | It only ordered the rows. They are in order of branch here. The field stays, since the old app reads the same file. |
| `lockRepo` | **Drop** | Git refuses the second of two that clash. |
| Each route answering the whole branch list | **Replace** with the root it made | The page reads the tree again when told to. |
| `watch/repo.go`, polling each checkout's git files every 200 ms | **Replace** with the watch already there | It is recursive, so it hears `.git/HEAD` and `.git/worktrees` change. |
| `rootByScope`, `activeByRoot`, `tabsShownIn` | **Port** | Decision 2. |
| `rootOnShow`'s strays and `withRepoTabsRenamed` | **Drop** | Decision 1. A tab whose file has gone is closed already. |
| `BranchMenu.tsx` | **Port** without its Sleep, Asleep and Set Aside sections | Decision 3. |
| Added, modified and ignored marks in the tree | **Later** | They are a feature of their own, for every checkout. |
| `RepoPanel.tsx`, `CreateRepoDialog.tsx`, choosing the default branch | **Later**, with repos | The default branch is read from the config meanwhile. |

## Daemon

1. **`utils/git.rs`** runs git in a folder with `GIT_TERMINAL_PROMPT=0` and ssh in batch mode, and answers its output or a refusal in its words. A fetch has a 30-second limit, kept by a plain loop, since everything else here runs off the threads that answer requests and is not async.
2. **`worktree.rs`**: `checkouts(project, repo)`, `branches(project, repo)`, `create`, `open` and `remove`. One whose folder is gone is left out. A new branch is cut from the repo's chosen default branch, else the one origin leads with, else `main`.
3. **`project.rs`**: `Root` gains `branch: Option<String>`, none for the notes, a plain folder and a repo git cannot read, and empty for a checkout on no branch. A root's `label` is the repo's name, or for a worktree its branch, else its folder. `roots` puts each repo's worktrees after it. `root_dir` asks git only for a worktree's root, so saving a note runs no git. A repo git cannot read still shows its own checkout.
4. **The brief** goes on listing each repo once. An agent opened in a worktree already has that folder as where it stands.
5. **Routes**, in `api/branches.rs`:
   - `GET /api/branches?project=&repo=` answers each local branch and checkout: `{ name, root, detached, locked, outside }`, with `root` null for a branch with no checkout. Checkouts come first, the repo's own leading.
   - `POST /api/branches {project, repo, name}` makes a branch in a worktree of its own, and answers `{ root }`.
   - `POST /api/worktrees {project, repo, branch}` answers the root of a branch's checkout, making it when there is none.
   - `DELETE /api/worktrees?project=&root=` removes one and keeps its branch, then ends the shells that were opened in it.
6. **`GET /api/tree`** gives each root its `branch`.
7. **The watcher** matches a path to the root whose folder holds it, so `.brood/worktrees/<repo>/<folder>` is a root and the rest of `.brood` stays unheard. A change to a repo's `HEAD`, to which worktrees `.git/worktrees` holds or to the `HEAD` of one reads the roots again, as does a worktree's folder going or coming back by hand, and `Resync` is sent when they differ. A worktree outside the project gets a watch of its own, which goes when the worktree does.

## Frontend

1. **`types/Tree.ts`** gains `branch`, and **`types/Branch.ts`** is new. `utils/explorer/Roots.ts` holds `repoOf(root)`, `isWorktree(root)` and `checkoutOnShow`, which replaces `terminalRootOf`.
2. **`utils/explorer/Rows.ts`**: a repository's row holds a row for each checkout, named for its branch with the branch icon, its own checkout first. A plain folder stays one row. Only the checkout on show is ever open, since choosing one is how its row opens.
3. **The checkout on show.** `OpenTabs` gains `checkoutByProject` and `activeByCheckout`. Opening a file or terminal in a checkout chooses it, as does its row in the sidebar or the branch menu. One that has gone falls back to its repo's own, and a terminal left in it shows in every checkout, since its shell may still be running. Tabs saved before this read as they are.
4. **`components/explorer/BranchMenu.tsx`**, at the end of the strip, says what the checkout on show is on. It lists branches with a checkout, then those without, then New Branch. Choosing one opens and chooses it. New Branch asks for the name in a `Modal` and shows a refusal there.
5. **Delete Worktree** is on a worktree's row, with no confirmation, since git refuses one that holds changes.
6. **Terminals.** A new tab and the bottom terminal open in the checkout on show. Each checkout has a bottom terminal of its own, so `Panels` is kept by project and checkout.

## Order of work, one commit each

1. `utils/git.rs`, `worktree.rs`, and worktrees as roots, with the watcher. **Worktrees show in the sidebar, flat, and their files open.**
2. The routes.
3. The checkout on show: rows grouped by repo, the strip filtered, terminals opened there.
4. The branch menu, New Branch and Delete Worktree. **The selector is back here.**

Each is reviewed against `.agents/review.md` in a fresh session.

## Tests

- **`daemon/tests/worktree.rs`**, from `worktree_test.go`, on real repositories in a temp folder: a branch is cut into its own folder; a slash becomes a dash; a branch with a checkout answers that one; one only on origin is fetched and tracked; a taken branch, a taken folder and a bad name are refused; removing keeps the branch, and refuses the repo's own checkout, one with changes and one made outside; a detached one is named for its folder.
- **`daemon/tests/{project,watch,api,context}.rs`**: the roots and their order; a worktree made with git alone is told to the pages; a change in one is told as that root's; deleting one ends its shells; the brief names each repo once.
- **`frontend/tests/utils/`**: the rows, the strip for each checkout, and tabs saved by an earlier version.
- **`tests/explorer/branches.e2e.ts`**, from the old file of that name: a new branch gets a worktree and is chosen; one made in a terminal appears with no reload; choosing a checkout brings back its tabs; a terminal opens in the checkout on show; one with changes is not deleted and says why; a refused name makes nothing.
- **`tests/explorer/checkouts.e2e.ts`** has those of step 3: the rows, the strip and the terminals of each checkout. The existing tests keep their repos as plain folders, which stay one row, so none of them changed.

Run one end-to-end file at a time while working, and the whole suite once after step 4.

## Later

Sleeping worktrees; git's marks in the tree; repo settings, with the default branch and renaming; making a repo; branches that are only on origin in the menu; and running an agent in a worktree rather than the project's folder.
