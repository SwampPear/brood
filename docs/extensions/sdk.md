# The SDK

An extension page reaches brood through one object, `brood`, which it imports from `/extensions.js`. Every method sends a message to the brood page around the extension's frame and returns a promise of brood's answer. This page lists every method, what it needs, what it answers and every way it fails. To set up an extension first, read [Getting started](getting-started.md) and [The manifest](manifest.md).

| Method | Permission | Resolves to |
|---|---|---|
| [`brood.context()`](#broodcontext) | none | `BroodContext` |
| [`brood.docs.list()`](#brooddocslist) | `docs:read` | `TreeRoot[]` |
| [`brood.docs.read(root, path)`](#brooddocsreadroot-path) | `docs:read` | `string` |
| [`brood.docs.write(root, path, text)`](#brooddocswriteroot-path-text) | `docs:write` | `undefined` |
| [`brood.tabs.openDoc(root, path)`](#broodtabsopendocroot-path) | `tabs` | `undefined` |
| [`brood.events.on('tree', handler)`](#broodeventsontree-handler) | `events` | `() => void`, a function that stops the handler |
| [`brood.settings.read()`](#broodsettingsread) | none | `Record<string, unknown>` |
| [`brood.decide({ state, questions })`](#brooddecide-state-questions-) | `decide` | `{ answers: Record<string, DecisionAnswer> }` |
| [`brood.generate({ instructions, state, schema })`](#broodgenerate-instructions-state-schema-) | `generate` | `{ value: unknown }` |

That is the whole SDK. [What the SDK does not offer](#what-the-sdk-does-not-offer) lists what is missing.

## Import it

Import `brood` in a module script. brood serves `/extensions.js` from the same server as the extension's own files, so the absolute path works from any page of any extension.

```html
<script type="module">
  import { brood } from '/extensions.js'

  const context = await brood.context()
</script>
```

The page must run inside a brood tab. A page opened on its own, outside a frame, has no brood to call, and every method rejects with:

> `This page is not in a brood tab, so it has no brood to call.`

## Roots and paths

### Roots

Every method that names a file takes a `root` first: the folder the path is read from. A root is a string in one of three forms.

| Root | Folder | Example |
|---|---|---|
| `project` | The project's own folder, where its notes are. | `'project'` |
| `repo:<name>` | The primary checkout of the repo `<name>`. | `'repo:website'` |
| `repo:<name>:<branch>` | The worktree of `<branch>` that is open beside the repo. | `'repo:website:fix-header'` |

`brood.docs.list()` answers every root the open project has, so take roots from there rather than building them. A `checkout` view gets the checkout it belongs to as `root` in `brood.context()`.

The bridge accepts any string that is `project` or starts with `repo:`. Anything else is refused before brood reads anything, with `<method> takes a root, "project" or "repo:<name>", as its first parameter, not <value>.`, where `<value>` is the value as JSON. A root of the right shape that names nothing is refused by the server:

| Root | Error |
|---|---|
| `repo:` (no name) | `A repo needs a name.` |
| `repo:<name>` for a repo the project does not have | `There is no repo named <name>.` |
| `repo:<name>:<branch>` for a branch with no worktree | `<name> has no checkout of <branch>.` |

### Paths

A path is relative to its root and uses forward slashes: `today.md`, `notes/2026/december.md`. It names a file, never a folder. It has no leading slash, no trailing slash, no empty segment (`a//b.md`), and no `.` or `..` segment. The server refuses a path that breaks these rules with `"<path>" is not a path inside the repo.` (the path in double quotes, and the word `repo` for every root, the project's included). Paths are matched against the disk as they are written; brood does not change their case.

Every read and write is confined to its root's folder. A symbolic link that points outside the root is refused, with an error from the operating system.

### Paths brood refuses

| Path | Read | Write | Why |
|---|---|---|---|
| Any segment that starts with a dot: `.env`, `.git/config`, `notes/.draft.md`, `../x.md` | Refused | Refused | A hidden file can be git's config or a secret. This also refuses `..`, so a path cannot climb out of its root. |
| `agents/...`, `automations/...`, `extensions/...` in the `project` root | Allowed | Refused | These are brood's own folders, and what is in them runs: an agent's instructions, an automation, another extension's page with that extension's grants. The check ignores case, so `Agents/x.md` is refused too. |
| The same folders in a `repo:` root | Allowed | Allowed | They are only brood's in the project's own folder. |

The errors are:

- `<method> cannot reach <path>: an extension reaches no file or folder whose name starts with a dot.`
- `<method> cannot change <path>: an extension changes nothing in the project's <folder> folder.`, where `<folder>` is `agents`, `automations` or `extensions`, in lower case.

`<method>` is `docs.read` or `docs.write`. The bridge refuses these paths before it asks the server, so nothing is read or written. `brood.tabs.openDoc()` does not apply either rule. [Permissions and the sandbox](permissions-and-sandbox.md) explains the security model behind them.

## How calls fail

Every method returns a promise. A failed call rejects with an `Error` whose `message` is brood's text, word for word. Catch it and show the message; the texts are written to be read by a person.

```js
try {
  await brood.docs.read('project', 'missing.md')
} catch (error) {
  console.log(error.message)
}
```

The failures every method shares:

| Cause | Error |
|---|---|
| The page is not in a brood tab. | `This page is not in a brood tab, so it has no brood to call.` |
| The method's permission is not in the extension's `brood.json`, so the person did not grant it. | `<method> needs the <permission> permission, which this extension was not granted.` |
| A parameter has the wrong type or form. | The method's own error, listed under each method below. |
| The server refused or failed. | The server's own message, listed under each method below. Any other server failure answers its error text as it is. |
| The server could not be reached. | The browser's fetch error, as the browser words it. |

`<method>` in these errors is the bridge's name for the call: `docs.list`, `docs.read`, `docs.write`, `tabs.openDoc`, or `events.subscribe` for `brood.events.on`.

**Grants.** The person grants an extension's permissions all at once, the first time one of its views opens in a project, and brood shows no page until they do. A granted view gets every permission its `brood.json` names, and no other. So in practice a refusal for a missing permission means the manifest does not ask for it: add it to `permissions`, and the person is asked again. A refused call does nothing at all.

**Unknown methods.** The `brood` object has only the methods on this page. A message posted to the bridge by hand with any other method name is answered with `brood has no method <name>.`

**Extra arguments** are ignored. A method reads only the arguments listed for it.

**Timeouts.** There are none. A call waits until brood answers. brood answers every call it receives from the page first loaded in the tab's frame. Do not navigate the frame to another page or reload it; to load a new version of the page, close the tab and open it again.

## `brood.context()`

```ts
brood.context(): Promise<BroodContext>
```

Tells the page where it is. Needs no permission.

```ts
interface BroodContext {
  project: string
  root: DocRoot | undefined
  theme: 'light' | 'dark'
  extension: string
  view: string
}

type DocRoot = 'project' | `repo:${string}`
```

| Field | Value |
|---|---|
| `project` | The name of the project the tab belongs to. Every read and write goes to this project, whatever the page sends. |
| `root` | For a view whose manifest says `"serves": "checkout"`: the repo or worktree root on show when the view opened, or the first repo root in the project's tree when the project root was on show. `undefined` for a `project` view, and for a `checkout` view in a project with no repo. |
| `theme` | `light` or `dark`: the scheme of the person's brood theme, as it is when the call is made. |
| `extension` | The extension's `name` from `brood.json`. |
| `view` | The view's `id` from `brood.json`. |

It never rejects, apart from the page not being in a brood tab.

brood sends no event when the theme changes. A later call to `brood.context()` answers the theme as it is then.

```js
const context = await brood.context()
document.documentElement.dataset.theme = context.theme
```

## `brood.docs.list()`

```ts
brood.docs.list(): Promise<TreeRoot[]>
```

Answers the files of every root of the open project. Needs `docs:read`. Takes no arguments.

```ts
interface TreeRoot {
  root: DocRoot
  entries: TreeEntry[]
  label?: string
  changes?: Record<string, GitChange>
  ignored?: string[]
  branch?: string
}

type TreeEntry = TreeFile | TreeDir

interface TreeFile {
  kind: 'file'
  path: string
  name: string
}

interface TreeDir {
  kind: 'dir'
  path: string
  name: string
  children: TreeEntry[]
}

type GitChange = 'added' | 'modified' | 'removed' | 'renamed' | 'conflicted'
```

| Field | Value |
|---|---|
| `root` | The root, in the form `docs.read` takes. |
| `entries` | The root's files and folders, folders first, each group sorted by name without regard to case. `path` is the full path from the root, ready for `docs.read`; `name` is its last segment. |
| `label` | A git repository's: the name brood heads the root with in its sidebar, the repo's name, followed by ` · <branch>` for a checkout that is not on the default branch. The project root has none, and neither has a repo folder that is not a git repository. |
| `changes` | A repo's: what git says the working tree did to each path. |
| `ignored` | A repo's: the files git ignores, which brood draws faintly. Folders git ignores are left out of `entries` entirely. |
| `branch` | A repo's: the branch its checkout is on, or `''` for a detached HEAD. Absent for a folder that is not a git repository. |

The list has the `project` root first, always, even when it holds no files. Then comes each repo, with its open worktrees beside it; a worktree of the default branch comes before its repo's own checkout.

What the list leaves out: each folder's `.git` and `.DS_Store`, and in the `project` root the `.repos` and `.brood` folders, since the repos are roots of their own. Every other file is listed, hidden files included, and the project root lists its `agents/`, `automations/` and `extensions/` folders. So the list can hold paths that `docs.read` or `docs.write` refuse: filter out any path with a segment that starts with a dot before you offer it to the person.

Errors: only the shared ones. A folder the server cannot read fails the call with the operating system's error.

```js
const roots = await brood.docs.list()
const project = roots.find((treeRoot) => treeRoot.root === 'project')
console.log(project.entries.map((entry) => entry.path))
```

## `brood.docs.read(root, path)`

```ts
brood.docs.read(root: DocRoot, path: string): Promise<string>
```

Answers a file's text. Needs `docs:read`.

| Argument | Type | Accepted values |
|---|---|---|
| `root` | `string` | A root, as in [Roots](#roots). |
| `path` | `string` | A path to a file in that root, as in [Paths](#paths). No segment may start with a dot. |

Resolves to the whole file as a string, exactly as it is on disk.

| Cause | Error |
|---|---|
| `root` is not a root. | `docs.read takes a root, "project" or "repo:<name>", as its first parameter, not <value>.` |
| `path` is not a string. | `docs.read takes the path as a string, not <value>.` |
| A segment of `path` starts with a dot. | `docs.read cannot reach <path>: an extension reaches no file or folder whose name starts with a dot.` |
| `path` breaks the path rules. | `"<path>" is not a path inside the repo.` |
| The root names no repo or worktree. | See [Roots](#roots). |
| There is no file at `path`. | `<path> is not here.` |
| `path` is a folder. | `<name> is a folder.` |
| `path` is a pipe, a device or another file that is not a regular one. | `<name> is not a file that can be opened as text.` |
| The file is larger than 4 MiB. | `<name> is too large to open.` |
| The file is not valid UTF-8, an image for example. | `<name> is not text.` |

`<name>` is the last segment of the path; `<path>` is the path as given. A read follows the same rules as brood's own editor.

```js
const text = await brood.docs.read('project', 'notes/today.md')
document.getElementById('note').textContent = text
```

## `brood.docs.write(root, path, text)`

```ts
brood.docs.write(root: DocRoot, path: string, text: string): Promise<void>
```

Replaces a file's text with `text`. Needs `docs:write`. Resolves to `undefined` once the file is on disk.

| Argument | Type | Accepted values |
|---|---|---|
| `root` | `string` | A root, as in [Roots](#roots). |
| `path` | `string` | A path to a file that exists in that root, as in [Paths](#paths). No segment may start with a dot, and in the `project` root the first segment may not be `agents`, `automations` or `extensions`. |
| `text` | `string` | The file's new text, whole. |

The write is atomic: brood writes the text to a hidden file beside the target and renames it over the target, so a reader never sees half a file and a failed write leaves the file as it was. The file keeps its permissions.

A write never creates a file. It refuses a path where no file is, so a write in flight when its file was moved or deleted cannot bring it back.

A write replaces the file with no check of what was there. If the person or an agent changes the file between your read and your write, your write wins and their change is lost. Read the file right before you write it, as in [Append to a note safely](recipes.md#append-to-a-note-safely).

brood sets no limit on `text`, but `docs.read` refuses a file larger than 4 MiB, so a larger write cannot be read back.

| Cause | Error |
|---|---|
| `root` is not a root. | `docs.write takes a root, "project" or "repo:<name>", as its first parameter, not <value>.` |
| `path` is not a string. | `docs.write takes the path as a string, not <value>.` |
| A segment of `path` starts with a dot. | `docs.write cannot reach <path>: an extension reaches no file or folder whose name starts with a dot.` |
| `path` is in the project's `agents`, `automations` or `extensions` folder. | `docs.write cannot change <path>: an extension changes nothing in the project's <folder> folder.` |
| `text` is not a string. | `docs.write takes the text as a string, not <value>.` |
| `path` breaks the path rules. | `"<path>" is not a path inside the repo.` |
| The root names no repo or worktree. | See [Roots](#roots). |
| There is no file at `path`. | `<path> is not here.` |
| `path` is a folder. | `<name> is a folder.` |
| `path` is a pipe, a device or another file that is not a regular one. | `<name> is not a file that can be opened as text.` |

The bridge checks the root, the path, the folder rule and the text in that order, and the first failure is the one reported.

```js
const text = await brood.docs.read('project', 'notes/today.md')
await brood.docs.write('project', 'notes/today.md', `${text}Done.\n`)
```

## `brood.tabs.openDoc(root, path)`

```ts
brood.tabs.openDoc(root: DocRoot, path: string): Promise<void>
```

Opens a file in a brood tab of the extension's project and shows it, or shows the tab already open on that file. Needs `tabs`. Resolves to `undefined`.

| Argument | Type | Accepted values |
|---|---|---|
| `root` | `string` | A root, as in [Roots](#roots). |
| `path` | `string` | A path in that root. |

brood checks only that `root` has the form of a root and that `path` is a string. It does not check that the file exists, and it does not apply the hidden-file or folder rules, since the extension sees nothing of the file: the tab is brood's own editor.

| Cause | Error |
|---|---|
| `root` is not a root. | `tabs.openDoc takes a root, "project" or "repo:<name>", as its first parameter, not <value>.` |
| `path` is not a string. | `tabs.openDoc takes the path as a string, not <value>.` |

```js
await brood.tabs.openDoc('project', 'notes/today.md')
```

## `brood.events.on('tree', handler)`

```ts
brood.events.on(type: 'tree', handler: (payload: TreeEvent) => void): Promise<() => void>

interface TreeEvent {
  root: DocRoot
}
```

Calls `handler` each time files change under a root of the open project. Needs `events`. Resolves, once brood has started sending events, to a function that stops this handler.

`tree` is the only event name. The event carries the root and nothing else: no path, no kind of change. Read what you show from that root again, with `docs.list` or `docs.read`.

brood sends a `tree` event for any change on disk under a root, whoever made it: the person in brood's editor, an agent, another program, or the extension itself. It does not send one for changes inside a `.git` folder, and in a repo it does not send one for changes inside a folder git ignores. brood waits a tenth of a second after the first change it hears in a root and sends one event for everything that changed in that time, so a burst of writes arrives as one event.

The page subscribes to brood once, however many handlers it adds. Each handler is kept until its stop function is called. Calling `on` again with the same function adds it once. A handler that throws stops the handlers after it from hearing that event, so catch errors inside your handler.

The stop function removes the handler; it does not stop brood from sending events to the page. brood stops when the tab's page goes away: when the tab closes, or when another project is opened.

| Cause | Error |
|---|---|
| `type` is not `'tree'`. | `brood sends "tree" events only, not <value>.` The SDK rejects this itself, without asking brood. |
| The extension has no `events` permission. | `events.subscribe needs the events permission, which this extension was not granted.` |

A failed subscription is forgotten, so a later `on` tries again.

```js
const stop = await brood.events.on('tree', (payload) => {
  if (payload.root === 'project') refresh()
})

stop()
```

## `brood.settings.read()`

```ts
brood.settings.read(): Promise<Record<string, unknown>>
```

Answers the extension's settings: one key for each setting its manifest declares (see [The manifest](manifest.md#settings)), holding what the person set in Settings, or the setting's `default` until they set it or when what was saved is no longer a value the setting takes. A key the manifest does not declare is never answered. Needs no permission, since the settings are the extension's own. Every page of the extension reads the same settings: its views and its file handlers. A page cannot change them: the person sets them in the form brood draws in Settings.

Brood keeps them on disk in its user data folder, not in the browser, so they last across reloads, browsers and the address brood is served from:

| Source | File |
|---|---|
| `builtin` | `<user data dir>/extension-settings/builtin/<name>.json` |
| `user` | `<user data dir>/extension-settings/user/<name>.json` |
| `project` | `<user data dir>/extension-settings/project/<project>/<name>.json` |

So a project's extension keeps settings for that project alone, and the person's own extension keeps one set for every project. A page reads them when it wants them: brood sends no event when they change. A page open in a tab is reloaded after the person leaves Settings, so reading once at load is enough.

| Cause | Error |
|---|---|
| The extension is not installed any more. | `There is no extension named <name>.` |
| The saved file is not a JSON object. | `The settings saved for <name>, in <file>, are not a JSON object.` |

```js
const settings = await brood.settings.read()
const units = settings.units
```

## `brood.decide({ state, questions })`

```ts
type DecisionQuestion =
  | { type: 'boolean'; instructions?: string; criteria?: { true?: string; false?: string } }
  | { type: 'choice'; instructions?: string; criteria: Record<string, string> }
  | { type: 'score'; instructions?: string; criteria: string[] }

type DecisionAnswer =
  | { type: 'boolean'; probability: number }
  | { type: 'choice'; choice: string; probabilities?: Record<string, number> }
  | { type: 'score'; score: number; probabilities?: Record<string, number> }
  | { type: 'refusal' }

brood.decide(decision: { state: unknown; questions: Record<string, DecisionQuestion> }): Promise<{ answers: Record<string, DecisionAnswer> }>
```

Asks a decision model typed questions about a state the page supplies, and answers each by its name. The model picks among what the page offers and writes no free text. The shapes are the AI SDK's: a `boolean` answers the probability of yes; a `choice` takes `criteria` from each option to its description and answers the option chosen; a `score` takes its levels lowest first and answers a number from 0 to one less than their count. `state` is text or any JSON value. A question the model declines, or does not answer, comes back as `{ type: 'refusal' }`, and the page decides what to do.

The page names no model, host or key. The person sets them in Settings, under Workflow, Models: the Decision Model's host (OpenRouter, the Vercel AI Gateway, or Other, a base URL laid out as OpenRouter's) and model id, Jev by default, and a key for each host. Brood keeps the keys in `<user data dir>/models.json`, which only its owner can read, sends the host's key with each call, and never hands it to a page. Each call costs the person whatever the host charges.

| Failure | Message |
|---|---|
| No key is set for the Decision Model's host. | `brood.decide needs a key for <host>, which is set in Settings, under Models.` |
| The state is over 32,000 bytes as JSON, where the model reads more slowly and less well. | `The state is <n> bytes, and brood.decide sends at most 32000.` |
| A choice offers more than 255 options. | `The choice question "<name>" offers <n> options, and a decision model takes at most 255.` |
| A question is of another type, or its criteria are not in its type's shape. | A message naming the question and the shape it takes. |
| The host refuses the call. | `The decision model answered <status>: <the host's message>` |
| The host does not answer within 20 seconds. | `The decision model could not be reached: <reason>` |

```js
const { answers } = await brood.decide({
  state: rows,
  questions: {
    found: { type: 'boolean', instructions: 'Does the drawing hold the object described?' },
    target: { type: 'choice', instructions: 'Which object is it?', criteria: { hole2: 'cylinder, cut, 6 mm across', slot: 'box, cut' } },
  },
})
if (answers.target.type === 'choice') select(answers.target.choice)
```

## `brood.generate({ instructions, state, schema })`

```ts
brood.generate(generation: { instructions: string; state?: unknown; schema: object }): Promise<{ value: unknown }>
```

Asks a reasoning model to write one JSON value in `schema`, a JSON Schema object, from `instructions` about `state`, and answers the value it wrote. Brood asks the host for structured output in the schema, in strict mode, but does not itself check the value against it: the page checks it against its own format before using it, and treats anything that does not fit as a failed call. A model asked for strict output takes a schema in which every object has `additionalProperties: false` and lists every property in `required`.

The person sets the Reasoning Model in Settings, under Workflow, Models, beside the Decision Model: a host and a model id, Claude Sonnet 5.5 on OpenRouter by default, using the same keys. A call can take a minute and costs far more than `brood.decide`, so a page asks for it on the person's word, not on every change.

| Failure | Message |
|---|---|
| No key is set for the Reasoning Model's host. | `brood.generate needs a key for <host>, which is set in Settings, under Models.` |
| No instructions, or a schema that is not a JSON object. | A message saying what it takes. |
| The state is over 200,000 bytes as JSON. | `The state is <n> bytes, and brood.generate sends at most 200000.` |
| The model ran out of room, at 16,000 tokens. | `The reasoning model stopped before it finished.` |
| The model wrote something that is not JSON. | `The reasoning model answered with something that is not JSON.` |
| The host refuses the call. | `The reasoning model answered <status>: <the host's message>` |
| The host does not answer within 120 seconds. | `The reasoning model could not be reached: <reason>` |

```js
const { value } = await brood.generate({
  instructions: 'Add four 6 mm holes on a 40 mm square, centred on the plate.',
  state: rows,
  schema: { type: 'object', properties: { holes: { type: 'array', items: hole } }, required: ['holes'], additionalProperties: false },
})
if (!fitsMyFormat(value)) throw new Error('The model wrote something this drawing cannot hold.')
```

## What the SDK does not offer

These are not in `brood` today. A page cannot do them another way either, since brood refuses requests from an extension page that do not go through the bridge; see [Permissions and the sandbox](permissions-and-sandbox.md).

- Creating, deleting, moving or renaming a file or folder. `docs.write` only changes a file that is already there.
- Reading or writing binary files such as images, or text files larger than 4 MiB.
- Searching the notes.
- Listing projects, or a repo's branches beyond the checkouts `docs.list` answers.
- Any event but `tree`: none for the theme, the active tab, the tab being shown or hidden, or terminals.
- Terminals, agents, a2a and automations.
- Storage that lasts across reloads beyond [`brood.settings`](#broodsettingsread). The sandbox has no `localStorage` and no cookies of brood's.
- Closing tabs, or opening anything but a file in a tab.
- A view that runs with no tab on show.
- Version checks or locks on a write.
