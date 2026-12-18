<p align="center">
  <img src=".github/assets/brood-animated.svg" width="22%" alt="brood">
</p>

<h1 align="center">brood</h1>

<p align="center">A folder of markdown and the code repositories it is about, side by side, in your browser, with your terminal agents working beside you.</p>

```sh
npx @swamppear/brood
```

This needs a Mac and Node 18 or later. It starts brood on a port the system picks, prints its link and opens it.

## What it is

A brood project is a folder. Its notes are markdown files, and the code repositories they are about are checked out inside it. The files on disk are the source of truth: brood reads and writes them and holds no database of its own, so anything else that edits the folder, from your editor to an agent, shows up in brood as it happens.

## What you can do with it

### Write notes

- Open any file from the tree in a tab: notes in a markdown editor, images as images, and charts as a canvas.
- Typing saves to disk after a pause, and a file changed on disk by something else shows its new text without a click.
- Make files and folders with a right click, and see files made, renamed or removed elsewhere appear in the tree at once.
- Drag tabs to reorder them, close others or those to the right, and find them all again after a reload. Each project keeps its own.

### Work across repositories

- Keep every repo the notes cover open at once, each as a root of its own in the tree, which leaves out what its `.gitignore` names.
- Start a repo as a plain folder, a fresh repository with a README, or a clone of a remote.
- Cut a branch and get a worktree for it, switch between checkouts from the branch menu, and delete a worktree when you are done. Each checkout keeps its own tabs and its own bottom terminal.

### Run terminals and agents

- Open login shells in tabs, split them with ⌘D and ⌘⇧D, and keep a bottom terminal on ⌘J. Shells outlive the page: a reload brings every pane back to the same shell.
- Open a terminal agent, such as Claude Code or Codex, in a tab of its own. It starts with a brief that tells it which project, repo and checkout it stands in.
- Agents in one project find and message each other through brood's own MCP tools, and ask you questions that land in your inbox.
- The inbox gathers what waits on you: questions agents asked, and runs whose terminal needs somebody.

### Automate

- Write an agent as a markdown file in `agents/`: its instructions, its terminal agent and its model. Run it from its page and read the note it hands off.
- Build an automation in `automations/` on a canvas: a trigger, then steps, each an agent told what the step before it handed off.
- Trigger one on a schedule, or when a pull request or issue is opened in a GitHub repo, through the `gh` CLI under your own login.
- Make a step a decision, and the run goes on only to the steps its model chose, each told its part.

### Draw

- Open a `.chart` file as a diagram: drag shapes from the library, join them with lines, type into them, and undo. Every change is written to the file, and a change on disk redraws it.
- Extensions show a kind of file in place of the editor, and can ask the models you set in Profile Settings, with the key brood keeps and never shows them.

### Make it yours

- Keep several profiles, each with its own name, colour and theme, and switch between them from the profile menu.
- Set a decision model and a reasoning model with your own key, saved where only you can read it.
- Rename or delete a project from its settings, and keep several projects to choose between.

## Working on it

This needs Rust and Node 24 or later.

```sh
make -C cli install   # `brood`, which runs this checkout's daemon and site
make test             # every package's checks but the end-to-end suite
make e2e              # the end-to-end suite
make package          # the npm packages, built and tried out
```

- [`daemon/`](daemon/README.md): the Rust backend.
- [`frontend/`](frontend/README.md): the site, in Next.js.
- [`cli/`](cli/README.md): the `brood` command that runs a checkout.
- [`extensions/`](extensions/README.md): pages brood shows in place of the editor, such as charts.
- [`tests/`](tests/README.md): the end-to-end suite.
- [`release/`](release/README.md): the npm packages, and how a push to `release` publishes them.

[MIT](LICENSE)
