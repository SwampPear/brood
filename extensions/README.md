# Extensions

An extension is a folder of web files that brood shows in a tab, either as a tab of its own or in place of the editor for a kind of file. It needs no build step and no change to brood's code. Its pages reach brood's notes and tabs through one small API, `brood`, and only as far as the person allows.

## Where it goes

| Source | Folder | Seen by |
|---|---|---|
| `builtin` | `<BROOD_BUILTIN_EXTENSIONS_DIR>/<name>/` | every project |
| `user` | `<user data dir>/extensions/<name>/` | every project |
| `project` | `<project>/extensions/<name>/` | that project only |

A `builtin` extension ships with brood and is never asked about: [`jupyter/`](jupyter/README.md) shows a notebook as its cells, and [`charts/`](charts/README.md) shows a `.chart` file as a diagram to draw on. `make dev`, `make e2e` and a release build each into a folder of its name under `extensions/dist/` and name `extensions/dist` to the backend.

The user data directory is `~/Library/Application Support/brood` on macOS, `$XDG_CONFIG_HOME/brood` or `~/.config/brood` on Linux, `%AppData%\brood` on Windows, or `$BROOD_USER_DATA_DIR` when it is set.

Brood reads the folders on every request and watches them, so a new or edited extension shows up without a restart, and every open page of an extension loads again when a file in its folder changes. That is a fresh load: a file tab keeps its text, but the page's own state, such as where it was scrolled, starts over. Under `make dev`, `jupyter` and `charts` rebuild on every change to their source, so their pages load again too. A folder whose `brood.json` is missing or wrong is listed with its error and offers no views.

## Start from `hello`

1. Copy `extensions/hello/` into one of the two folders above, for example `cp -R extensions/hello ~/Library/Application\ Support/brood/extensions/word-count`.
2. Rename it: the folder's name and the `name` in its `brood.json` must be the same.
3. In brood, open "New tab" and pick its view. The first time, brood asks you to allow the permissions it names.
4. Edit `index.html`: the tab loads it again as you save.

`hello` lists the project's notes, shows one, adds a line to it, opens it in a tab, and lists the notes again when they change. Its one setting, `line`, declared in its `brood.json`, sets the line it adds. It uses every method below but `brood.file`.

## The manifest

`brood.json`:

```json
{
  "name": "hello",
  "title": "Hello",
  "permissions": ["docs:read", "docs:write", "tabs", "events"],
  "views": [{ "id": "main", "title": "Hello", "icon": "file", "entry": "index.html", "serves": "project" }],
  "settings": [
    {
      "id": "line",
      "title": "Line to add",
      "description": "What Add a line writes at the end of the note.",
      "type": "string",
      "default": "Hello from an extension."
    }
  ]
}
```

- `name`: the folder's name, exactly. It cannot be empty, hold a slash or a colon, or start with a dot.
- `title`: what brood calls the extension when it asks for permissions.
- `permissions`: the most the extension can ask for, from `docs:read`, `docs:write`, `tabs`, `events`, `file`, `decide` and `generate`, the last two of which call the decision and reasoning models set in Settings, Models (see [`brood.decide`](../docs/extensions/sdk.md#brooddecide-state-questions-) and [`brood.generate`](../docs/extensions/sdk.md#broodgenerate-instructions-state-schema-)). The person grants them the first time one of its views opens in a project, project by project, and is asked again if a later manifest asks for more.
- `settings`: optional, the values the person sets for the extension. Brood draws them as a form behind the gear on the extension's row in Settings, Extensions, and saves each change; the extension ships no settings page. Each has an `id`, a `title`, an optional `description`, a `default`, and a `type`: `boolean`, `string`, `number` (a whole number, with `min` and `max`) or `choice` (with `options`, each `{ "value", "title" }`).
- `views`: pages, each shown in a tab of its own from "New tab". An extension needs a view or a file handler.
  - `id`: the view's name within the extension.
  - `title`: the tab's name.
  - `icon`: one of brood's own icon names, such as `file`, `file-text`, `notebook`, `book` or `bolt`. An unknown name is a manifest error.
  - `entry`: the page's file, relative to the extension's folder.
  - `serves`: `project` or `checkout`. A `project` view stays on show whichever checkout is, as the inbox does. A `checkout` view belongs to the checkout on show when it opened, as a terminal does.

## File handlers

`files` in `brood.json` names the kinds of file the extension shows in place of brood's editor:

```json
{
  "name": "jupyter",
  "title": "Jupyter",
  "permissions": ["file"],
  "files": [{ "extensions": ["ipynb"], "entry": "index.html", "icon": "notebook" }]
}
```

- `extensions`: the file extensions it claims, lower case with no dot. A file's own extension is matched whatever its case.
- `entry`: the page, relative to the extension's folder. It opens in the file's tab, in a frame titled with the file's name.
- `icon`: one of brood's icon names, shown for the extension in settings.
- A file handler needs the `file` permission, and a manifest with `files` and without it is an error.

When two extensions claim a kind of file, the project's has it over the user's, and the user's over a builtin one. Until the person allows the extension, the file opens as text under a bar that offers it.

The tab still owns the file: brood saves what the page hands back, one save at a time, and reads the file again when it changes on disk. The page reaches it through `brood.file`.

## The SDK

Import it from `/extensions.js` in a module script:

```html
<script type="module">
  import { brood } from '/extensions.js'
</script>
```

Every method returns a promise. A method the extension has no grant for is refused with an error that names the permission, and nothing is partly done. A `root` is `project` for the project's own notes, `repo:<name>` for a repo, or `repo:<name>:<branch>` for a worktree open beside it.

### `brood.context()`

Needs no permission. Answers `{ project, root?, theme, colors, extension, view }`: the open project, the view's checkout (for a `checkout` view or a file handler), `light` or `dark`, the theme's colours by slot (`sand-50` to `sand-600`, `ink`, `ink-soft`, `ink-faint`, the `opal-*` hues and `danger`), and the extension's own name and view, which for a file handler is its entry.

```js
const context = await brood.context()
document.documentElement.dataset.theme = context.theme
```

### `brood.docs.list()`

Needs `docs:read`. Answers every root's tree: `[{ root, entries, label? }]`, where an entry is `{ kind: 'file', path, name }` or `{ kind: 'dir', path, name, children }`. The project's root is left out when it holds no notes.

```js
const roots = await brood.docs.list()
const project = roots.find((treeRoot) => treeRoot.root === 'project')
```

### `brood.docs.read(root, path)`

Needs `docs:read`. Answers the file's text. It refuses a path with a file or folder whose name starts with a dot, such as `.env` or `.git/config`.

```js
const text = await brood.docs.read('project', 'notes/today.md')
console.log(text)
```

### `brood.docs.write(root, path, text)`

Needs `docs:write`. Replaces the file's text. It refuses a file that is not there, a path with a file or folder whose name starts with a dot, and anything in the project's `agents/`, `automations/` and `extensions/`.

```js
const text = await brood.docs.read('project', 'notes/today.md')
await brood.docs.write('project', 'notes/today.md', `${text}\nDone.\n`)
```

### `brood.file.read()`

Needs `file`, and a page opened by a file handler. Answers `{ root, path, text }`: the file the tab is on.

```js
const file = await brood.file.read()
document.querySelector('textarea').value = file.text
```

### `brood.file.write(text)`

Needs `file`. Hands brood the file's new text, which it saves a moment after the last one.

```js
await brood.file.write(document.querySelector('textarea').value)
```

### `brood.file.onChange(handler)`

Needs `file`. Calls `handler({ text })` when the file holds a text the page was not handed and did not write, which is one written on disk, and answers a function that stops it. While typing is waiting to be saved, the typing wins and nothing is sent.

```js
const stop = await brood.file.onChange(({ text }) => show(text))
stop()
```

### `brood.file.imageUrl(link)`

Needs `file`. Answers a `data:` URL for an image linked by a path from the file, such as `images/plot.png`, and the link as written when it is a URL of its own. It refuses a path with a file or folder whose name starts with a dot.

```js
image.src = await brood.file.imageUrl('images/plot.png')
```

### `brood.settings.read()`

Needs no permission. Answers each setting the manifest declares, as the person set it, or its `default` until they do. Every page of the extension reads the same settings, and none can change them. Brood keeps them in its user data folder, under `extension-settings/user/<name>.json` for yours and a builtin's (`builtin/<name>.json`), and `extension-settings/project/<project>/<name>.json` for a project's, so they last across reloads.

```js
const { line } = await brood.settings.read()
```

### `brood.tabs.openDoc(root, path)`

Needs `tabs`. Opens the file in a tab of brood's, or goes back to the tab already showing it.

```js
await brood.tabs.openDoc('project', 'notes/today.md')
```

### `brood.events.on('tree', handler)`

Needs `events`. Calls `handler({ root })` whenever a root's files change, and answers a function that stops it.

```js
const stop = await brood.events.on('tree', (payload) => refresh(payload.root))
stop()
```

## The sandbox

A page runs in a sandboxed iframe, and its origin is `null`. So:

- It has no cookies or storage of brood's, and `localStorage` is not there for it either.
- It cannot call brood's routes or sockets: brood refuses the `null` origin. Everything goes through `brood`.
- A form does not submit, and its `submit` event never fires: save on a button's `click`.
- It cannot start a worker from an address, its own files included: fetch the script and start it from a blob, as `jupyter/src/utils/Monaco.ts` does.
- A frame inside it has an origin of its own, so the page cannot read into one: `jupyter/src/components/CellOutput.tsx` has the frame post its height instead.
- Its own files and `/extensions.js` load as usual. Any other request goes out as from any web page, with the origin `null`.
- Any sandboxed page can read an installed extension's files, so keep no secrets in them.

## Not there yet

- A file's icon in the tree taken from its handler.
- A page told when the theme changes while it is open.
- `brood install` from npm, git or a path, and `brood extension new`.
- Terminals, agents, a2a and automations in `brood`.
- State a view keeps across a page reload.
- Extensions' grants in Settings, with a switch to turn one off.
- Extensions that run with no tab on show.
