# Extensions

An extension is a folder of plain web files that brood shows in a tab. It needs no build step and no change to brood's code. Its pages reach brood's notes and tabs through one small API, `brood`, and only as far as the person allows.

## Where it goes

| Source | Folder | Seen by |
|---|---|---|
| `user` | `<user data dir>/extensions/<name>/` | every project |
| `project` | `<project>/extensions/<name>/` | that project only |

The user data directory is `~/Library/Application Support/brood` on macOS, `$XDG_CONFIG_HOME/brood` or `~/.config/brood` on Linux, `%AppData%\brood` on Windows, or `$BROOD_USER_DATA_DIR` when it is set.

Brood reads the folders on every request, so a new or edited extension shows up without a restart. A folder whose `brood.json` is missing or wrong is listed with its error and offers no views.

## Start from `hello`

1. Copy `extensions/hello/` into one of the two folders above, for example `cp -R extensions/hello ~/Library/Application\ Support/brood/extensions/word-count`.
2. Rename it: the folder's name and the `name` in its `brood.json` must be the same.
3. In brood, open "New tab" and pick its view. The first time, brood asks you to allow the permissions it names.
4. Edit `index.html`, then close the tab and open it again to see the change.

`hello` lists the project's notes, shows one, adds a line to it, opens it in a tab, and lists the notes again when they change. It uses every method below.

## The manifest

`brood.json`:

```json
{
  "name": "hello",
  "title": "Hello",
  "permissions": ["docs:read", "docs:write", "tabs", "events"],
  "views": [{ "id": "main", "title": "Hello", "icon": "file", "entry": "index.html", "serves": "project" }]
}
```

- `name`: the folder's name, exactly. It cannot be empty, hold a slash or a colon, or start with a dot.
- `title`: what brood calls the extension when it asks for permissions.
- `permissions`: the most the extension can ask for, from `docs:read`, `docs:write`, `tabs` and `events`. The person grants them the first time one of its views opens in a project, project by project, and is asked again if a later manifest asks for more.
- `views`: one or more pages, each shown in a tab of its own.
  - `id`: the view's name within the extension.
  - `title`: the tab's name.
  - `icon`: one of brood's own icon names, such as `file`, `file-text`, `notebook`, `book` or `bolt`. An unknown name is a manifest error.
  - `entry`: the page's file, relative to the extension's folder.
  - `serves`: `project` or `checkout`. A `project` view stays on show whichever checkout is, as the inbox does. A `checkout` view belongs to the checkout on show when it opened, as a terminal does.

## The SDK

Import it from `/extensions.js` in a module script:

```html
<script type="module">
  import { brood } from '/extensions.js'
</script>
```

Every method returns a promise. A method the extension has no grant for is refused with an error that names the permission, and nothing is partly done. A `root` is `project` for the project's own notes, `repo:<name>` for a repo, or `repo:<name>:<branch>` for a worktree open beside it.

### `brood.context()`

Needs no permission. Answers `{ project, root?, theme, extension, view }`: the open project, the view's checkout (for a `checkout` view only), `light` or `dark`, and the extension's own name and view.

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
- Its own files and `/extensions.js` load as usual. Any other request goes out as from any web page, with the origin `null`.
- Any sandboxed page can read an installed extension's files, so keep no secrets in them.

## Not there yet

- File handlers, so a view is the pane for a kind of file.
- `brood install` from npm, git or a path, and `brood extension new`.
- Terminals, agents, a2a and automations in `brood`.
- State a view keeps across a page reload.
- A settings page listing extensions and their grants, with a switch to turn one off.
- Extensions that run with no tab on show.
