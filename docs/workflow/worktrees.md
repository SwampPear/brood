# Worktrees

Each branch you work on in brood gets a worktree: a checkout of its own, in its own folder, beside the repo's main checkout. Agents and terminals on different branches never share files, so several can work at once without stepping on each other.

## Checkouts

A repo in the sidebar lists its checkouts under it: the repo's own first, then one row per worktree, each named for its branch. Click a checkout to put it on show. The tab strip then shows that checkout's tabs, and new terminals and agents open in its folder. Each checkout also keeps its own bottom terminal, toggled with `⌘J`.

Worktrees live in `.brood/worktrees/<repo>/<branch>`, with each `/` in the branch name turned into `-`. The repo's own checkout stays in `.repos/<repo>`. brood asks git which checkouts exist, so a worktree you make in a terminal shows up too.

## Cut a Branch

Open the branch menu, between the tab strip and the profile menu, and select ***New Branch***. Name it, such as `feature/login`, and select ***Create Branch***. brood cuts the branch, makes its worktree and puts it on show.

A new branch is cut from the repo's default branch: the branch `origin/HEAD` points to, or `main` when there is none. It does not track the branch it was cut from.

## Switch Branches

The branch menu lists every checkout, then every local branch that has none. Select a branch with a checkout to put it on show. Select one without, and brood makes its worktree first. A branch that exists only on `origin` is fetched and tracked.

A repo that is a plain folder, with no git, has no branch menu.

## Delete a Worktree

Open the options on a worktree's row and select ***Delete Worktree***. brood removes the worktree's folder, closes its tabs and ends every terminal and agent running in it. The branch itself is kept, so you can open it again from the branch menu.

brood does not ask first, but git refuses to remove a worktree with uncommitted changes, and the sidebar shows why. The repo's own checkout cannot be deleted this way.
