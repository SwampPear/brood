# Recipes

Short, complete examples built on [the SDK](sdk.md). Each recipe names the permissions it needs; put them in the `permissions` of your `brood.json` (see [The manifest](manifest.md)). Each is a piece of `<body>` with its own module script: paste it into an `index.html` and it runs. The last section is a whole extension that combines them.

Every recipe shows errors on the page rather than in the console, the same way: `run` takes an async action, clears the last error, and shows the message of any error the action throws. brood's error messages are written for the person to read; [The SDK](sdk.md#how-calls-fail) lists them.

## Follow the app's theme

Needs no permission.

`brood.context()` answers `theme` as `light` or `dark`. Set it on the root element and let CSS pick the colours. brood sends no event when the theme changes, so a page picks up a new theme the next time it calls `brood.context()`.

```html
<style>
  :root {
    --background: #faf8f3;
    --text: #2b2a27;
  }
  :root[data-theme='dark'] {
    --background: #1c1b19;
    --text: #ebe7df;
  }
  body {
    margin: 0;
    padding: 16px;
    background: var(--background);
    color: var(--text);
    font: 14px/1.5 system-ui, sans-serif;
  }
</style>
<p id="where"></p>

<script type="module">
  import { brood } from '/extensions.js'

  const context = await brood.context()
  document.documentElement.dataset.theme = context.theme
  document.getElementById('where').textContent = `${context.extension}/${context.view} in ${context.project}`
</script>
```

## Render the notes tree

Needs `docs:read`.

`brood.docs.list()` answers every root's tree. This renders the `project` root as nested lists. It leaves out any file or folder whose name starts with a dot, since `docs.read` refuses those.

```html
<ul id="tree"></ul>
<p id="error" role="alert"></p>

<script type="module">
  import { brood } from '/extensions.js'

  const PROJECT_ROOT = 'project'

  const tree = document.getElementById('tree')
  const errorMessage = document.getElementById('error')

  async function run(action) {
    errorMessage.textContent = ''
    try {
      await action()
    } catch (error) {
      errorMessage.textContent = error instanceof Error ? error.message : String(error)
    }
  }

  function itemsOf(entries) {
    return entries
      .filter((entry) => !entry.name.startsWith('.'))
      .map((entry) => {
        const item = document.createElement('li')
        item.textContent = entry.name
        if (entry.kind === 'dir') {
          const children = document.createElement('ul')
          children.append(...itemsOf(entry.children))
          item.append(children)
        }
        return item
      })
  }

  await run(async () => {
    const roots = await brood.docs.list()
    const project = roots.find((treeRoot) => treeRoot.root === PROJECT_ROOT)
    tree.replaceChildren(...itemsOf(project.entries))
  })
</script>
```

To show a repo instead, find its root in `roots`: each repo is `repo:<name>`, and each worktree open beside it is `repo:<name>:<branch>`. A repo's `label` is the name brood's sidebar gives it.

## Read and show a note

Needs `docs:read`.

Lists the project's markdown files as buttons and shows the text of the one clicked. Set text with `textContent`, never `innerHTML`: a note's text is not the extension's to trust.

```html
<ul id="notes"></ul>
<pre id="note-text">Choose a note.</pre>
<p id="error" role="alert"></p>

<script type="module">
  import { brood } from '/extensions.js'

  const PROJECT_ROOT = 'project'

  const notesList = document.getElementById('notes')
  const noteText = document.getElementById('note-text')
  const errorMessage = document.getElementById('error')

  async function run(action) {
    errorMessage.textContent = ''
    try {
      await action()
    } catch (error) {
      errorMessage.textContent = error instanceof Error ? error.message : String(error)
    }
  }

  function markdownPaths(entries) {
    return entries.flatMap((entry) => {
      if (entry.name.startsWith('.')) return []
      if (entry.kind === 'dir') return markdownPaths(entry.children)
      return entry.path.endsWith('.md') ? [entry.path] : []
    })
  }

  async function showNote(path) {
    noteText.textContent = await brood.docs.read(PROJECT_ROOT, path)
  }

  await run(async () => {
    const roots = await brood.docs.list()
    const project = roots.find((treeRoot) => treeRoot.root === PROJECT_ROOT)
    notesList.replaceChildren(
      ...markdownPaths(project.entries).map((path) => {
        const button = document.createElement('button')
        button.type = 'button'
        button.textContent = path
        button.addEventListener('click', () => run(() => showNote(path)))
        const item = document.createElement('li')
        item.append(button)
        return item
      }),
    )
  })
</script>
```

A file that is not UTF-8 text, such as an image, fails with `<name> is not text.`, and one over 4 MiB with `<name> is too large to open.`; `run` shows either.

## Append to a note safely

Needs `docs:read` and `docs:write`.

`brood.docs.write()` replaces the whole file and does not check what was there. So read the file right before you write it, keep the gap between the two short, and change only the end. Add a line break first when the file does not end with one. The write is atomic, and it refuses a file that is not there, so it never creates a note by accident; a note moved or deleted meanwhile fails with `<path> is not here.`

```html
<button type="button" id="append">Add a line to today.md</button>
<p id="error" role="alert"></p>

<script type="module">
  import { brood } from '/extensions.js'

  const PROJECT_ROOT = 'project'
  const NOTE_PATH = 'today.md'

  const appendButton = document.getElementById('append')
  const errorMessage = document.getElementById('error')

  async function run(action) {
    errorMessage.textContent = ''
    try {
      await action()
    } catch (error) {
      errorMessage.textContent = error instanceof Error ? error.message : String(error)
    }
  }

  async function appendLine(root, path, line) {
    const text = await brood.docs.read(root, path)
    const separator = text === '' || text.endsWith('\n') ? '' : '\n'
    await brood.docs.write(root, path, `${text}${separator}${line}\n`)
  }

  appendButton.addEventListener('click', () =>
    run(() => appendLine(PROJECT_ROOT, NOTE_PATH, `- ${new Date().toLocaleTimeString()}`)),
  )
</script>
```

The SDK cannot create a file. Make `today.md` in brood first, or point `NOTE_PATH` at a note that exists. A write into the project's `agents/`, `automations/` or `extensions/` folder, or to any path with a segment that starts with a dot, is refused.

## Open a note in a tab

Needs `tabs`.

`brood.tabs.openDoc()` opens the file in brood's own editor, or shows the tab already open on it. brood does not check that the file exists first.

```html
<button type="button" id="open">Open today.md</button>
<p id="error" role="alert"></p>

<script type="module">
  import { brood } from '/extensions.js'

  const PROJECT_ROOT = 'project'
  const NOTE_PATH = 'today.md'

  const openButton = document.getElementById('open')
  const errorMessage = document.getElementById('error')

  async function run(action) {
    errorMessage.textContent = ''
    try {
      await action()
    } catch (error) {
      errorMessage.textContent = error instanceof Error ? error.message : String(error)
    }
  }

  openButton.addEventListener('click', () => run(() => brood.tabs.openDoc(PROJECT_ROOT, NOTE_PATH)))
</script>
```

## Refresh on file changes, and stop listening

Needs `docs:read` and `events`.

`brood.events.on('tree', handler)` calls `handler({ root })` whenever files change under a root, and resolves to a function that stops it. The event names the root only, so read again what you show from that root. Catch errors inside the handler: one that throws keeps later handlers from hearing that event, which `run` takes care of here.

```html
<p>Files in the project: <span id="count">…</span></p>
<button type="button" id="stop">Stop listening</button>
<p id="error" role="alert"></p>

<script type="module">
  import { brood } from '/extensions.js'

  const PROJECT_ROOT = 'project'

  const count = document.getElementById('count')
  const stopButton = document.getElementById('stop')
  const errorMessage = document.getElementById('error')

  async function run(action) {
    errorMessage.textContent = ''
    try {
      await action()
    } catch (error) {
      errorMessage.textContent = error instanceof Error ? error.message : String(error)
    }
  }

  function countFiles(entries) {
    return entries.reduce((total, entry) => total + (entry.kind === 'dir' ? countFiles(entry.children) : 1), 0)
  }

  async function showCount() {
    const roots = await brood.docs.list()
    const project = roots.find((treeRoot) => treeRoot.root === PROJECT_ROOT)
    count.textContent = String(countFiles(project.entries))
  }

  await run(async () => {
    await showCount()
    const stop = await brood.events.on('tree', (payload) => {
      if (payload.root === PROJECT_ROOT) run(showCount)
    })
    stopButton.addEventListener('click', () => {
      stop()
      stopButton.disabled = true
    })
  })
</script>
```

The count includes every file `docs.list` answers, hidden ones too.

## Give an extension settings

Needs no permission.

Declare each setting in `brood.json`, and brood draws them as a form behind the gear on the extension's row in Settings, saving each change as it is made. The extension ships no settings page. [The manifest](manifest.md#settings) lists every field.

```json
{
  "name": "drawing",
  "views": [{ "id": "main", "entry": "index.html", "serves": "project" }],
  "settings": [
    {
      "id": "units",
      "title": "Units",
      "description": "The units new drawings measure in.",
      "type": "choice",
      "options": [
        { "value": "mm", "title": "Millimetres" },
        { "value": "in", "title": "Inches" }
      ],
      "default": "mm"
    }
  ]
}
```

In a page, read the setting where it is used. Every declared setting is answered, with its `default` until the person changes it:

```js
const { units } = await brood.settings.read()
```

## A whole extension: Jot

Jot lists the project's notes, shows the one picked, adds a timestamped line to it, opens it in a tab, follows the theme, and lists the notes again when they change. It is two files in a folder named `jot`; [Getting started](getting-started.md) says where to put the folder.

`jot/brood.json`:

```json
{
  "name": "jot",
  "title": "Jot",
  "permissions": ["docs:read", "docs:write", "tabs", "events"],
  "views": [{ "id": "main", "title": "Jot", "icon": "notebook", "entry": "index.html", "serves": "project" }]
}
```

`jot/index.html`:

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <title>Jot</title>
    <style>
      :root {
        --background: #faf8f3;
        --text: #2b2a27;
        --muted: #77736b;
        --border: #e2ddd2;
        --accent: #8a6d3b;
        --error: #b3261e;
      }
      :root[data-theme='dark'] {
        --background: #1c1b19;
        --text: #ebe7df;
        --muted: #a29d93;
        --border: #3a3833;
        --accent: #d4b77e;
        --error: #f2b8b5;
      }
      body {
        margin: 0;
        padding: 16px;
        display: grid;
        grid-template-columns: minmax(160px, 240px) 1fr;
        gap: 16px;
        background: var(--background);
        color: var(--text);
        font: 14px/1.5 system-ui, sans-serif;
      }
      ul {
        margin: 0;
        padding: 0;
        list-style: none;
      }
      button {
        font: inherit;
        color: inherit;
        background: none;
        border: 1px solid var(--border);
        border-radius: 6px;
        padding: 4px 8px;
        cursor: pointer;
      }
      button:disabled {
        color: var(--muted);
        cursor: default;
      }
      #notes button {
        width: 100%;
        margin-bottom: 4px;
        text-align: left;
        border-color: transparent;
      }
      #notes button[aria-current='true'] {
        border-color: var(--accent);
      }
      pre {
        margin: 8px 0 0;
        padding: 8px;
        min-height: 4em;
        border: 1px solid var(--border);
        border-radius: 6px;
        white-space: pre-wrap;
      }
      #error {
        grid-column: 1 / -1;
        margin: 0;
        color: var(--error);
      }
      .muted {
        color: var(--muted);
      }
    </style>
  </head>
  <body>
    <nav aria-label="Notes">
      <ul id="notes"></ul>
      <p id="no-notes" class="muted" hidden>No notes in this project yet.</p>
    </nav>
    <section aria-label="Note">
      <button type="button" id="jot" disabled>Jot the time</button>
      <button type="button" id="open-in-tab" disabled>Open in a tab</button>
      <pre id="note-text" class="muted">Choose a note.</pre>
    </section>
    <p id="error" role="alert"></p>

    <script type="module">
      import { brood } from '/extensions.js'

      const PROJECT_ROOT = 'project'

      const notesList = document.getElementById('notes')
      const noNotes = document.getElementById('no-notes')
      const noteText = document.getElementById('note-text')
      const jotButton = document.getElementById('jot')
      const openInTabButton = document.getElementById('open-in-tab')
      const errorMessage = document.getElementById('error')

      let notePathOnShow = null

      async function run(action) {
        errorMessage.textContent = ''
        try {
          await action()
        } catch (error) {
          errorMessage.textContent = error instanceof Error ? error.message : String(error)
        }
      }

      function markdownPaths(entries) {
        return entries.flatMap((entry) => {
          if (entry.name.startsWith('.')) return []
          if (entry.kind === 'dir') return markdownPaths(entry.children)
          return entry.path.endsWith('.md') ? [entry.path] : []
        })
      }

      async function listNotes() {
        const roots = await brood.docs.list()
        const project = roots.find((treeRoot) => treeRoot.root === PROJECT_ROOT)
        const paths = markdownPaths(project.entries)
        notesList.replaceChildren(
          ...paths.map((path) => {
            const button = document.createElement('button')
            button.type = 'button'
            button.textContent = path
            button.setAttribute('aria-current', String(path === notePathOnShow))
            button.addEventListener('click', () => run(() => showNote(path)))
            const item = document.createElement('li')
            item.append(button)
            return item
          }),
        )
        noNotes.hidden = paths.length > 0
      }

      async function showNote(path) {
        const text = await brood.docs.read(PROJECT_ROOT, path)
        notePathOnShow = path
        noteText.textContent = text
        noteText.classList.remove('muted')
        jotButton.disabled = false
        openInTabButton.disabled = false
        for (const button of notesList.querySelectorAll('button')) {
          button.setAttribute('aria-current', String(button.textContent === path))
        }
      }

      async function jot() {
        const path = notePathOnShow
        const text = await brood.docs.read(PROJECT_ROOT, path)
        const separator = text === '' || text.endsWith('\n') ? '' : '\n'
        await brood.docs.write(PROJECT_ROOT, path, `${text}${separator}- ${new Date().toLocaleString()}\n`)
        await showNote(path)
      }

      jotButton.addEventListener('click', () => run(jot))
      openInTabButton.addEventListener('click', () => run(() => brood.tabs.openDoc(PROJECT_ROOT, notePathOnShow)))

      await run(async () => {
        const context = await brood.context()
        document.documentElement.dataset.theme = context.theme
        await listNotes()
        await brood.events.on('tree', (payload) => {
          if (payload.root === PROJECT_ROOT) run(listNotes)
        })
      })
    </script>
  </body>
</html>
```

When the note on show is moved or deleted, the next "Jot the time" fails with `<path> is not here.` and the list no longer offers it. A tree event does not refresh the note on show, only the list: pick the note again to see a change made elsewhere.
