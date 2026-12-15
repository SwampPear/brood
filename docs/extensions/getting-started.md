# Getting started with extensions

An extension is a folder of plain web files that brood shows in a tab. It holds a manifest, `brood.json`, and one or more HTML pages. It needs no build step and no change to brood's code. Its pages reach brood's notes and tabs through one small API, `brood`, imported from `/extensions.js`, and only as far as the person allows.

This guide installs a small extension from an empty folder, opens it, and shows the loop for changing it. For every field of `brood.json`, read [manifest.md](manifest.md). For every method of `brood`, read [sdk.md](sdk.md). For what a page can and cannot reach, read [permissions-and-sandbox.md](permissions-and-sandbox.md).

## Where an extension goes

An extension is a folder inside an `extensions` folder, in one of two places:

| Source | Folder | Seen by |
|---|---|---|
| `user` | `<user data dir>/extensions/<name>/` | every project |
| `project` | `<project folder>/extensions/<name>/` | that project only |

The user data directory is brood's settings folder, the one that holds its `config.json`:

| System | User data directory |
|---|---|
| macOS | `~/Library/Application Support/brood` |
| Linux | `$XDG_CONFIG_HOME/brood`, or `~/.config/brood` when `XDG_CONFIG_HOME` is not set |
| Windows | `%AppData%\brood` |

When the environment variable `BROOD_USER_DATA_DIR` is set, brood uses that folder instead; give it an absolute path. If it is set but empty, the server refuses to start with `BROOD_USER_DATA_DIR is set but empty`. `make dev` and `brood` do not set it, so every checkout shares the same folder unless you set it yourself.

Brood does not make either `extensions` folder for you. Create it the first time.

## How brood finds extensions

Brood reads both folders each time the app asks for the list of extensions; nothing is cached on the server. The app asks again when:

- the tab strip first shows, or a different project opens;
- any file under the open project's folder changes, which includes the project's own `extensions/` folder;
- an extension's tab opens, or the settings Extensions panel opens;
- you reload brood's window.

So a change to a project extension's `brood.json` shows up on its own. A change in the user folder does not raise an event: a new or changed user extension shows up the next time one of the other things happens, and reloading brood's window is the sure way.

When brood reads a folder:

- Each subfolder of `extensions/` is one extension, listed in name order, the user's first and then the open project's. With no project open, only the user's are listed, and there is no tab strip to open them from.
- A subfolder whose name starts with a dot is skipped, as is any plain file.
- A subfolder that is a symbolic link is skipped without a message. Put the real folder there, or link the whole user `extensions` folder instead, which brood does follow.
- If the project's `extensions` folder is itself a link, brood refuses the whole list, the user's extensions included, with `This project's extensions folder is a link, and brood reads a project's extensions only from a folder of its own.`
- A folder with no `brood.json`, or with one brood refuses, is still listed, with its error, its folder name as its title, and no views. It is left out of the New tab menu, the settings panel shows its error, and an open tab of it shows its title and the error. The other extensions are not affected. [manifest.md](manifest.md#errors) lists every error.
- The same name may be used in both places. Both are listed, as two separate extensions with separate grants.

## Build one from an empty folder

This walkthrough builds `word-count`: a page that lists the project's markdown notes with the number of words in each, opens a note when you click it, and counts again when the notes change. It installs into the user folder, so it shows in every project. The commands are for macOS; on Linux or Windows use the folder from the table above.

### 1. Make the folder

The folder's name must be exactly the `name` in its `brood.json`.

```sh
mkdir -p ~/Library/Application\ Support/brood/extensions/word-count
cd ~/Library/Application\ Support/brood/extensions/word-count
```

To make it a project extension instead, make `extensions/word-count/` at the top of the project's folder.

### 2. Write `brood.json`

```json
{
  "name": "word-count",
  "title": "Word count",
  "permissions": ["docs:read", "tabs", "events"],
  "views": [{ "id": "main", "title": "Word count", "icon": "file-text", "entry": "index.html", "serves": "project" }]
}
```

- `name` matches the folder.
- `title` is what the permission prompt and the settings panel call it.
- `permissions` asks for reading notes (`docs:read`), opening a note in a tab (`tabs`), and hearing when files change (`events`). Ask only for what the page calls: a call without its permission is refused.
- The one view opens `index.html` in a tab named `Word count`, with the `file-text` icon. `serves: project` keeps the tab on show whichever checkout is on show.

### 3. Write `index.html`

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <title>Word count</title>
    <style>
      :root {
        --background: #faf8f3;
        --text: #2b2a27;
        --muted: #77736b;
        --error: #b3261e;
      }
      :root[data-theme='dark'] {
        --background: #1c1b19;
        --text: #ebe7df;
        --muted: #a29d93;
        --error: #f2b8b5;
      }
      body {
        margin: 0;
        padding: 16px;
        background: var(--background);
        color: var(--text);
        font: 14px/1.5 system-ui, sans-serif;
      }
      h1 {
        margin: 0 0 8px;
        font-size: 16px;
      }
      table {
        border-collapse: collapse;
      }
      td {
        padding: 2px 16px 2px 0;
      }
      td:last-child {
        text-align: right;
        color: var(--muted);
      }
      button {
        font: inherit;
        color: inherit;
        background: none;
        border: 0;
        padding: 0;
        text-decoration: underline;
        cursor: pointer;
      }
      #error {
        color: var(--error);
      }
    </style>
  </head>
  <body>
    <h1>Word count</h1>
    <p id="total">Counting…</p>
    <table>
      <tbody id="notes"></tbody>
    </table>
    <p id="error" role="alert"></p>

    <script type="module">
      import { brood } from '/extensions.js'

      const PROJECT_ROOT = 'project'

      const notesBody = document.getElementById('notes')
      const total = document.getElementById('total')
      const errorMessage = document.getElementById('error')

      async function run(action) {
        errorMessage.textContent = ''
        try {
          await action()
        } catch (error) {
          errorMessage.textContent = error instanceof Error ? error.message : String(error)
        }
      }

      const isHidden = (path) => path.split('/').some((segment) => segment.startsWith('.'))

      function markdownPaths(entries) {
        return entries.flatMap((entry) => {
          if (entry.kind === 'dir') return markdownPaths(entry.children)
          return entry.path.endsWith('.md') && !isHidden(entry.path) ? [entry.path] : []
        })
      }

      const wordsIn = (text) => text.split(/\s+/).filter(Boolean).length

      async function countWords() {
        const roots = await brood.docs.list()
        const project = roots.find((treeRoot) => treeRoot.root === PROJECT_ROOT)
        const paths = project ? markdownPaths(project.entries) : []
        const notes = await Promise.all(
          paths.map(async (path) => ({ path, words: wordsIn(await brood.docs.read(PROJECT_ROOT, path)) })),
        )
        notesBody.replaceChildren(
          ...notes.map(({ path, words }) => {
            const open = document.createElement('button')
            open.type = 'button'
            open.textContent = path
            open.addEventListener('click', () => run(() => brood.tabs.openDoc(PROJECT_ROOT, path)))
            const nameCell = document.createElement('td')
            nameCell.append(open)
            const countCell = document.createElement('td')
            countCell.textContent = String(words)
            const row = document.createElement('tr')
            row.append(nameCell, countCell)
            return row
          }),
        )
        const sum = notes.reduce((running, note) => running + note.words, 0)
        total.textContent = `${sum} words in ${notes.length} notes.`
      }

      await run(async () => {
        const context = await brood.context()
        document.documentElement.dataset.theme = context.theme
        await countWords()
        await brood.events.on('tree', (payload) => {
          if (payload.root === PROJECT_ROOT) run(countWords)
        })
      })
    </script>
  </body>
</html>
```

What the page does with `brood`:

- `brood.context()` needs no permission. Its `theme` is `light` or `dark`, so the page can match brood.
- `brood.docs.list()` answers every root's tree, `[{ root, entries, label? }]`. The page keeps the `project` root and walks its entries, where a file is `{ kind: 'file', path, name }` and a folder is `{ kind: 'dir', path, name, children }`.
- The list can hold files whose path has a segment starting with a dot, such as `.github/notes.md`, but `brood.docs.read` refuses every such path. The page skips them, so one hidden note does not fail the whole count.
- `brood.docs.read('project', path)` answers the note's text.
- `brood.tabs.openDoc('project', path)` opens the note in a tab of brood's, or goes back to the tab already showing it.
- `brood.events.on('tree', handler)` calls the handler with `{ root }` each time a root's files change, and answers a function that stops it.

Every method returns a promise, and a refused call rejects with an `Error` whose message says why. The `run` helper shows that message on the page. [sdk.md](sdk.md) covers each method in full.

The page must be a module script (`type="module"`) to import from `/extensions.js`. Its own files load by relative path from the extension's folder, so a `style.css` or `app.js` beside `index.html` works as you would expect.

## Open it in brood

1. Open a project. Extensions open in a project's tab strip, so with no project open there is nowhere to show one.
2. Open the New tab menu: the `+` button just after the open tabs, labeled `New tab`. Brood lists every view of every extension that has no error, below the terminals. Pick `Word count`.
3. The first time, the tab asks before it shows the page. It names the extension and where it comes from (`One of your own extensions.` for a user extension, `An extension of the project <project>.` for a project's), then lists what it asks to do, one line per permission:

| Permission | Line in the prompt |
|---|---|
| `docs:read` | Read every document in this project and its repos, apart from hidden files, and send what it reads anywhere. |
| `docs:write` | Change any document in this project and its repos, apart from hidden files and brood's agents, automations and extensions. |
| `tabs` | Open documents in tabs. |
| `events` | Know when files change. |

4. Click `Allow`. The page loads in the tab.

The grant is kept in the browser's local storage, per extension and per project: a user extension asks again in each project it opens in. It also asks again whenever its `brood.json` asks for a permission the grant does not hold. An extension that asks for no permissions opens without the prompt. There is no control in the app to take a grant back yet.

Opening the same view again goes back to its tab rather than opening a second one. The tab stays open across a reload of brood's window, and is not asked again.

## Edit and reload

Brood sends extension files with `Cache-Control: no-cache`, so a fresh load always gets what is on disk.

| You changed | To see it |
|---|---|
| A page, script or style | Close the extension's tab and open it again from the New tab menu, or reload brood's window. Switching to another tab and back does not reload it: a tab that is not on show keeps its page. |
| `brood.json` of a project extension | Nothing: brood hears the change and lists the extensions again. A manifest that stops parsing shows its error in the open tab, and the page comes back once the error is fixed. |
| `brood.json` of a user extension | Reload brood's window, since brood hears no change in the user folder. |
| A view's `title` or `icon` | Close the tab and open it again. A tab keeps the title and icon it opened with. |
| `permissions`, asking for more | The tab asks again before it shows the page. |

Reload from brood, not from inside the page: do not call `location.reload()` or navigate the frame to refresh it.

To debug a page, open the browser's developer tools and pick the extension's frame in the console. Opened outside brood, in a browser tab of its own, every `brood` call rejects with `This page is not in a brood tab, so it has no brood to call.`

To turn an extension off without deleting it, rename its folder to start with a dot, such as `.word-count`. Brood skips it. An open tab of it then says `This extension is no longer installed.` and where brood looked for it.

## See it in settings

Open the Profiles menu, pick `Settings`, then `Extensions` under `Extensions`. The address `/settings?section=extensions` opens it directly.

The panel lists the same extensions the New tab menu draws from: yours, then the open project's. Each row shows:

- the extension's `title`;
- under it, its views' titles joined with commas, or its error when brood refused its `brood.json`;
- the first view's icon, or the `puzzle` icon when the extension has no views or the first view's icon is not one of brood's;
- a gear, when its `brood.json` declares [`settings`](manifest.md#settings); it shows the form brood draws from them in the panel, and the arrow beside the extension's title goes back to the list.

With none installed it says `No extensions are installed.` The panel does not show grants, and has no switch to turn one off.

## Start from `hello` instead

The repo ships a fuller example in `extensions/hello/`. It lists the project's notes, shows one, adds a line to it, opens it in a tab, and lists the notes again when they change, so it calls every method of `brood`.

1. Copy it into one of the two folders, under the name you want:

   ```sh
   cp -R extensions/hello ~/Library/Application\ Support/brood/extensions/my-extension
   ```

2. Set `"name": "my-extension"` in the copy's `brood.json`. Until the name matches the folder, brood lists it with the error `brood.json names the extension "hello", but its folder is "my-extension": the two must match.`
3. Change `title` and the view's `title`, then open it from the New tab menu.

Copied as `hello` with no changes, it works as it is.

## Next

- [manifest.md](manifest.md): every field of `brood.json`, the icon names, and every error.
- [sdk.md](sdk.md): every method of `brood`.
- [permissions-and-sandbox.md](permissions-and-sandbox.md): what each permission allows, and what a sandboxed page can reach.
- [how-it-works.md](how-it-works.md): how brood serves and talks to a page, and what to check when one does not work.
