<p align="center">
  <img src=".github/assets/brood-animated.svg" width="22%" alt="brood">
</p>

<h1 align="center">brood</h1>

```sh
npx @swamppear/brood
```

This needs a Mac and Node 18 or later. It starts brood on a port the system picks, prints its link and opens it.

## What it is

A brood project is a folder. Its notes are markdown files, and the code repositories they are about are checked out inside it. The files on disk are the source of truth: brood reads and writes them and holds no database of its own, so anything else that edits the folder, from your editor to an agent, shows up in brood as it happens.

## What you can do with it

### Work across repositories

- Start a repo as a plain folder, a fresh repository with a README, or a clone of a remote.
- Cut a branch and get a worktree for it, switch between checkouts from the branch menu, and delete a worktree when you are done. Each checkout keeps its own tabs.

### Run terminals and agents

- Open login shells in tabs.
- Open a terminal agent, such as Claude Code or Codex, in a tab of its own. It starts with a brief that tells it which project, repo and checkout it stands in.
- Agents in one project find and message each other through brood's own MCP tools, and ask you questions that land in your inbox.
- The inbox gathers what waits on you: questions agents asked, and runs whose terminal needs somebody.

### Automate

- Write an agent as a markdown file in `agents/`: its instructions, its terminal agent and its model. Run it from its page and read the note it hands off.
- Build an automation in `automations/` on a canvas: a trigger, then steps, each an agent told what the step before it handed off.
- Make a step a decision, and the run goes on only to the steps its decision model chose, each told its part.

### Make it yours

- Keep several profiles, each with its own name, colour and theme, and switch between them from the profile menu.
- Set a decision model and a reasoning model with your own key, saved where only you can read it.
- Rename or delete a project from its settings, and keep several projects to choose between.

## Making an extension

An extension is a folder of web files that brood shows in a tab in place of the editor, for the kinds of file it names. [`extensions/charts/`](extensions/charts/README.md), which draws a `.chart` file as a diagram, is the one to copy. Only extensions that ship with brood are loaded, so a new one lives in this repo.

1. Make a folder in `extensions/` with a `brood.json` that names it and the files it shows:

   ```json
   {
     "name": "kanban",
     "files": [{ "extensions": ["board"], "entry": "index.html" }],
     "settings": [{ "id": "compact", "default": false }]
   }
   ```

2. Give it a `package.json` with `build`, `typecheck`, `test` and `fmt:check` scripts, where `build` writes the page to `extensions/dist/<name>`.
3. Add its name to `names` in `extensions/Makefile`.
4. In the page, import `brood` from `/extensions.js` and work through it:

   ```js
   import { brood } from '/extensions.js'

   const { text } = await brood.file.read()
   render(text)
   brood.file.onChange(({ text }) => render(text))
   brood.onTheme(({ colors }) => paint(colors))
   await brood.file.write(nextText)
   ```

The page runs in a sandboxed frame with no storage and no access to the daemon: it reaches its file, the theme, its settings and the person's models only through `brood`. `brood.decide` and `brood.generate` ask the decision and reasoning models, at the person's cost, so call them only when the person asks. Run `make -C extensions build` and load the tab again to see a change. [`extensions/README.md`](extensions/README.md) holds the whole SDK.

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
