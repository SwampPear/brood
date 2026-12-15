# How it works

An extension is a folder that the Go backend finds on disk and serves as static files, and that the React frontend shows in a sandboxed iframe inside a tab. The page calls `brood` from `/extensions.js`. Each call is a `postMessage` to the brood page around it, which checks the grant and answers with brood's own API. The page never talks to the backend's API itself.

This page is for contributors and for authors who want to know what happens under a call. For what an extension may do, see [Permissions and the sandbox](permissions-and-sandbox.md). For the API, see [The SDK](sdk.md).

## The layers

```text
 extension page  (iframe sandbox="allow-scripts", origin null)
   import { brood } from '/extensions.js'          backend/internal/extension/sdk.js
        |  postMessage {brood:1, id, method, params}          ^  {brood:1, id, result | error}
        v                                                     |  {brood:1, event:'tree', payload}
 brood page  (brood's own origin)
   ExtensionPane -> ExtensionView -> <iframe>      frontend/src/components/extensions/
   useExtensionBridge   checks the sender           frontend/src/hooks/extensions/
   answerOf / EXTENSION_METHODS   checks the grant  frontend/src/utils/extensions/ExtensionMethods.ts
   broodApi   fetch and WebSocket                   frontend/src/api/BroodApi.ts
        |  GET /api/tree, GET /api/doc, PUT /api/doc, WS /api/events
        v
 backend  (Go, 127.0.0.1:4242 by default)
   servingExtensionFiles  /extensions.js, /extensions/...   no origin check
   appRoutes  onlyLoopback -> onlyKnownOrigins -> allowOrigins -> refreshingWatches -> mux
   app.Docs -> file.OpenForEditor / file.SaveForEditor (os.Root)
        |
        v
 disk  <user data dir>/extensions/, <project>/extensions/, the project's notes and repos
```

## File map

| Path | What it holds |
|---|---|
| `backend/internal/extension/extension.go` | The manifest types, `Parse` and its checks, `List` of both sources, `Dir` to find one extension's folder, the refusal of a linked project `extensions` folder. |
| `backend/internal/extension/settings.go` | The setting types and their checks, `ReadSettings`, which fills each declared setting with its default where nothing fitting was saved, and `WriteSettings`, which saves only declared settings with values they take: each extension's settings, as JSON in `<user data dir>/extension-settings/`. |
| `backend/internal/extension/sdk.js` | The SDK that pages import: `brood`, the message sender and the answer listener. |
| `backend/internal/extension/sdk.go` | Embeds `sdk.js` into the binary as `extension.SDK`. |
| `backend/internal/api/extensions.go` | `GET /api/extensions`, `GET` and `PUT /api/extensions/settings`, and `servingExtensionFiles`, which serves `/extensions.js` and `/extensions/...` with the sandbox headers. |
| `backend/internal/api/routes.go` | `Routes`, which puts the extension files in front of the app's routes, and the doc and tree routes the bridge reaches. |
| `backend/internal/api/middleware.go` | `onlyLoopback`, `onlyKnownOrigins`, `allowOrigins`. |
| `backend/internal/api/events.go` | `GET /api/events`, the WebSocket the `tree` events come from. |
| `backend/internal/app/docs.go` | `Docs.Tree`, `Docs.OpenText`, `Docs.SaveText`, and how a root names a folder. |
| `backend/internal/file/tree.go` | `ReadTree`, `OpenForEditor`, `SaveForEditor`: the path checks and the reads and writes through `os.Root`. |
| `backend/cmd/server/main.go` | Where the user data directory and the web origins come from. |
| `frontend/src/types/Extension.ts` | `Extension`, `ExtensionView`, `ExtensionPermission`, `ExtensionSource`. |
| `frontend/src/types/Tab.ts` | The `extension` tab kind. |
| `frontend/src/hooks/extensions/useExtensions.ts` | Reads `GET /api/extensions` and reads it again on each change to the project's notes. |
| `frontend/src/hooks/extensions/useExtensionGrant.ts` | Reads and stores the grant for one extension in one project. |
| `frontend/src/hooks/extensions/useExtensionBridge.ts` | The brood side of `postMessage`: checks the sender, dispatches, forwards events. |
| `frontend/src/utils/extensions/ExtensionMethods.ts` | `EXTENSION_METHODS`, the path rules, `requestOf`, `answerOf`. |
| `frontend/src/utils/extensions/ExtensionGrants.ts` | `EXTENSION_GRANTS_KEY`, the grant key, `isGranted`, `withGrant`. |
| `frontend/src/components/extensions/ExtensionPane.tsx` | The tab's pane: finds the extension and view, or says why it cannot. |
| `frontend/src/components/extensions/ExtensionView.tsx` | Asks for the grant, then mounts the iframe and the bridge. |
| `frontend/src/components/extensions/ExtensionGrant.tsx` | The question the person answers, and the words for each permission. |
| `frontend/src/components/tabs/TabStrip.tsx` | The New tab menu, which offers each view of each healthy extension. |
| `frontend/src/components/tabs/TabKinds.tsx` | The `extension` tab kind's label, icon and pane. |
| `frontend/src/hooks/tabs/useTabsState.ts`, `frontend/src/utils/tabs/Tabs.ts` | `openExtension`, `withExtensionOpened`, which root a tab shows in, and reading tabs back from storage. |
| `frontend/src/components/settings/ExtensionsPanel.tsx` | The Extensions section of Settings, which lists what is installed and, from the gear on a row, opens that extension's settings. |
| `frontend/src/components/settings/ExtensionSettings.tsx` | The form brood draws from an extension's declared settings: a switch, a text field, a number field or a select for each, saved as it changes. |
| `extensions/hello/` | The example extension, used by the end-to-end test. |
| `backend/tests/extension/extension_test.go`, `backend/tests/api/extensions_test.go`, `backend/tests/api/origins_test.go` | Backend tests: listing, parsing, serving, the sandbox headers, climbing paths, links, the `null` origin. |
| `frontend/tests/{utils,hooks,components}/extensions/` | Frontend tests of the grants, the methods, the bridge, the pane and the view. |
| `e2e/tests/extensions/extensions.e2e.ts` | The end-to-end test, with a probe page that tries what no extension may do. |

## Discovery on disk

There are two sources, and the backend reads both folders again on every request. No list is cached.

| Source | Folder | Listed |
|---|---|---|
| `user` | `<user data dir>/extensions/<name>/` | In every project, and with no project open. |
| `project` | `<project>/extensions/<name>/` | Only while that project is open. |

The user data directory is `BROOD_USER_DATA_DIR` when it is set, or else `brood` in the system's config folder (Go's `os.UserConfigDir`): `~/Library/Application Support/brood` on macOS, `$XDG_CONFIG_HOME/brood` or `~/.config/brood` on Linux, `%AppData%\brood` on Windows.

`List` returns the user's extensions first, then the project's, each in the order the folder names sort. In each source:

- A missing `extensions` folder lists nothing.
- Only real folders count. A file, a link to a folder, and a folder whose name starts with a dot are skipped.
- A project's `extensions` folder that is itself a link fails the whole listing with `This project's extensions folder is a link, and brood reads a project's extensions only from a folder of its own.`

## Manifest parsing

`Parse` reads `brood.json` and stops at the first problem. A refused manifest does not hide the extension: it is listed with `title` set to its folder name, empty `permissions` and `views`, and the refusal in `error`. The checks, in order, with their errors:

| Check | Error |
|---|---|
| The file exists. | `The folder has no brood.json.` |
| It is JSON. | `brood.json is not JSON that parses: <Go's error>.` |
| `name` equals the folder's name. | `brood.json names the extension "<name>", but its folder is "<folder>": the two must match.` |
| `name` is a valid name. | `A extension needs a name.`, `A extension name cannot hold a slash.`, `A extension name cannot hold a colon.`, `A extension name cannot start with a dot.` |
| Each permission is known. | `brood.json asks for the permission "<p>", which brood does not have.` |
| There is at least one view. | `brood.json names no views.` |
| Each view has an `id`. | `brood.json has a view with no id.` |
| No two views share an `id`. | `brood.json has two views with the id "<id>".` |
| Each view has an `entry`. | `The view "<id>" has no entry.` |
| The `entry` is a relative path that stays in the folder. | `The view "<id>" has the entry "<entry>", which must be a path inside the extension's folder.` |
| `serves` is `project` or `checkout`. | `The view "<id>" serves "<serves>", which must be "project" or "checkout".` |

A missing `title` becomes the `name`, and a view's missing `title` becomes the extension's `title`. The `icon` is not checked: the frontend draws `file` in the tab and `puzzle` in Settings for a name it does not know. See [The manifest](manifest.md) for every field.

## HTTP routes

| Method and path | Origin check | Answers |
|---|---|---|
| `GET /api/extensions` | Yes, brood's own origins only | `200 {"extensions": [Listed, ...]}`. Each entry is `{source, name, title, permissions, views, baseUrl, error?}`; `baseUrl` is `/extensions/user/<name>/` or `/extensions/project/<project>/<name>/`. A linked project `extensions` folder answers `400` with its error. |
| `GET /api/extensions/settings?source=&name=` | Yes, brood's own origins only | `200 {"settings": {...}}`: every setting the manifest declares, as saved, or its `default` where nothing it can take was saved. A project extension's are the open project's. `404` for an extension that is not installed or a source brood does not have. |
| `PUT /api/extensions/settings` | Yes, brood's own origins only | Takes `{source, name, settings}` and saves each of `settings` over what was saved. `400` unless `settings` is a JSON object of settings the manifest declares, each with a value it can take. `200 {"ok": true}`. Only brood's Settings form calls it; no page of an extension can. |
| `GET /extensions.js` | No | The SDK as `text/javascript; charset=utf-8`, with `Last-Modified` set to when the server started. |
| `GET /extensions/user/{name}/{path...}` | No | The file at `path` in the user's extension `name`. |
| `GET /extensions/project/{project}/{name}/{path...}` | No | The file at `path` in the extension `name` of the project `project`, which may be any project brood knows, open or not. |
| Anything else under `/extensions/` | No | `404 {"error":"There is no such file."}` |

Every answer under `/extensions.js` and `/extensions/` carries `Content-Security-Policy: sandbox allow-scripts`, `Access-Control-Allow-Origin: null`, `X-Content-Type-Options: nosniff` and `Cache-Control: no-cache`, and answers only to a loopback `Host`. A path that `path.Clean` would change, such as one holding `..`, answers `404` before routing. A file is opened through `os.Root` on the extension's folder and served with `http.ServeContent`, so the `Content-Type` comes from the file name and range and conditional requests work. A file is served whenever its extension's folder exists, even if `brood.json` is refused.

The handler order, from `Routes` in `routes.go`:

```text
ServingSite (only when BROOD_SITE_DIR is set: the built frontend)
  servingExtensionFiles   /extensions.js and /extensions/...  ->  onlyLoopback -> sandbox headers -> files
  appRoutes               everything else  ->  onlyLoopback -> onlyKnownOrigins -> allowOrigins -> refreshingWatches -> mux
```

The extension files sit outside `onlyKnownOrigins` because a sandboxed page asks for them with `Origin: null`, which that check refuses.

## From a view to a tab

1. `useExtensions` calls `GET /api/extensions` when it mounts, when the open project changes, and each time the events socket says the project's own notes changed (a `tree` event for the `project` root). The New tab menu, each extension tab and the Extensions section of Settings each hold one.
2. The New tab menu in `TabStrip` offers one item per view of each extension that has no `error`. The item's label is the view's `title`, or `<view title> · <extension title>` when two views share a title.
3. Choosing it calls `tabs.openExtension(extension, view)`, which stores a tab `{kind: 'extension', id, source, extension, view, title, icon, root?}`. A `checkout` view takes the root on show if it is a repo or worktree, or else the first repo root brood knows, or none in a project with no repo; a `project` view takes no root. If the same view is already open with the same root, brood goes back to that tab.
4. A tab with no root shows whichever checkout is on show, as the inbox does. A tab with a root belongs to that checkout, as a terminal does.
5. The tab is saved with the other tabs and survives a reload. It keeps the `title` and `icon` it opened with, so the strip can name it before the list loads and after the extension is gone.
6. The `extension` entry in `TAB_KINDS` labels the tab with `title`, draws `icon` if brood has it and `file` if not, and renders `ExtensionPane`.

## ExtensionPane and ExtensionView

`ExtensionPane` renders nothing unless the tab's project is the open one, since the list, the tree and the events are the open project's. It then reads the list and finds the extension by `source` and `name`, and the view by `id`:

- While the list loads, it shows nothing, or the failure if the request failed.
- If the extension has an `error`, it shows the extension's title and the error.
- If the extension or the view is gone, it shows "This extension is no longer installed." and "It was looked for in `<folder>`."
- Otherwise it renders `ExtensionView`.

`ExtensionView` reads the grant with `useExtensionGrant`. The grant is `null` until `localStorage` has been read after the first render, and the view renders nothing until then, so an allowed view does not flash its question. Then:

- Not granted: it renders `ExtensionGrant`, the question, and no iframe. Allow calls `grant`, which reads `brood.extensionGrants` again, adds this extension's key, and stores it.
- Granted: it renders `<iframe sandbox="allow-scripts" title={view.title} src={...}>`. The `src` is `broodApi.extensionFileUrl`, which is the backend's address, then `baseUrl`, then `entry`: for example `http://127.0.0.1:4242/extensions/project/notes/hello/index.html`. When the backend serves the frontend itself, the address is the page's own origin.

It also calls `useExtensionBridge(frame, granted ? extension.permissions : [], host)`, where `host` holds the project, the tab's root, the theme (`light` or `dark`, from the profile's theme), the extension's name, the view's id, `broodApi` and `tabs.openDoc`. The bridge reads the latest grant and host on each message, so a grant given while the tab is open takes effect at once.

## The bridge

The page and the brood page talk only by `postMessage`, and both post with the target origin `*`, since the page's origin is `null`. Every message carries `brood: 1`.

### Message shapes

| Message | Direction | Shape |
|---|---|---|
| Request | page to brood | `{brood: 1, id: number, method: string, params: unknown[]}` |
| Response | brood to page | `{brood: 1, id, result}` (for `docs.write`, `tabs.openDoc` and `events.subscribe`, `result` is `undefined`) |
| Error | brood to page | `{brood: 1, id, error: string}` |
| Event | brood to page | `{brood: 1, event: 'tree', payload: {root}}` |

The bridge methods are `context`, `docs.list`, `docs.read`, `docs.write`, `tabs.openDoc` and `events.subscribe`. The SDK maps `brood.context()` to `context`, `brood.docs.list()` to `docs.list`, and so on; `brood.events.on('tree', handler)` sends `events.subscribe` with `['tree']`.

### The page's side: `sdk.js`

`call(method, ...params)` numbers each request from 1, keeps its `resolve` and `reject` by `id`, and posts the request to `window.parent`. A page that is not in a frame gets `This page is not in a brood tab, so it has no brood to call.` at once.

One `message` listener takes only messages whose `source` is `window.parent` and that carry `brood: 1`. An event goes to every `tree` handler. An answer is matched by `id`: `error` rejects the call with `new Error(error)`, `result` resolves it. A message that matches no waiting call is dropped.

`brood.events.on` throws `brood sends "tree" events only, not "<type>".` for any other type. It sends `events.subscribe` once per page, however many handlers are added, and tries again on the next `on` if the first was refused. It answers a function that removes the handler.

### Brood's side: `useExtensionBridge`

The hook adds one `message` listener to the brood page's window when the view mounts and removes it when the view unmounts. For each message it:

1. Takes the iframe's current `contentWindow` and drops the message unless `event.source` is that window. The origin cannot be checked, since it is `null` for every sandboxed page; the window is what tells this frame from any other.
2. Drops the message unless `requestOf` finds the shape of a request: `brood === 1`, a numeric `id`, a string `method` and an array `params`.
3. Drops the message if the frame has loaded more than one page, so that a frame sent to another address does not inherit the grant. See the gap below.
4. Calls `answerOf` with the current grant and host, and posts the answer, `{brood: 1, ...answer}`, to the iframe's window.

A dropped message gets no answer, so its promise in the page never settles.

Known gap: the load counter in step 3 is attached to the iframe when the bridge mounts. `ExtensionView` mounts the bridge on its first render, when the grant has not been read yet and no iframe exists, so the counter is never attached and step 3 never drops anything. The unit test in `frontend/tests/hooks/extensions/useExtensionBridge.test.ts` passes because it hands the hook an iframe that exists from the start.

### Events

The first `events.subscribe` from a page opens a WebSocket from the brood page to `/api/events` with `broodApi.events`, one socket per subscribed view. Of what the socket sends, the bridge forwards only `{type: 'tree', root}`, as `{brood: 1, event: 'tree', payload: {root}}`, to the iframe. The backend sends a `tree` event when its watcher sees files change in the project's notes or in a repo or worktree, including a change the page made itself through `docs.write`. The event names the root, not the path. The socket closes when the view unmounts.

`events.subscribe` takes only `'tree'` and refuses anything else with `events.subscribe takes "tree", the one event brood sends, not "<type>".`

## ExtensionMethods

`answerOf(methods, granted, host, request)` does the dispatch:

1. It looks the method up with `Object.hasOwn`, so a name such as `toString` is not a method. An unknown name answers `brood has no method <name>.`
2. If the method names a permission and `granted` does not hold it, it answers `<name> needs the <permission> permission, which this extension was not granted.` and calls nothing.
3. It calls the method and answers its result, or the `message` of whatever it threw.

| Method | Permission | What it does |
|---|---|---|
| `context` | none | Answers `{project, root, theme, extension, view}` from the host. `root` is set only for a `checkout` view. |
| `docs.list` | `docs:read` | `broodApi.tree()`, which is `GET /api/tree`: every root of the open project as `[{root, entries, label?, changes?, ignored?, branch?}]`. The `project` root is always first. |
| `docs.read` | `docs:read` | Checks the root and the path, then `broodApi.readDoc(host.project, root, path)`, which is `GET /api/doc?project=&root=&path=`. |
| `docs.write` | `docs:write` | Checks the root, the path (with the folder rule) and that `text` is a string, then `broodApi.writeDoc(host.project, root, path, text)`, which is `PUT /api/doc`. |
| `tabs.openDoc` | `tabs` | Checks the root and that the path is a string, then `host.openDoc({root, path})`, which opens or goes back to the doc's tab. |
| `events.subscribe` | `events` | Checks the type is `'tree'`, then starts forwarding events. |
| `settings.read` | none | `broodApi.extensionSettings(host.source, host.extension)`, which is `GET /api/extensions/settings`. |

The project comes from the host, never from the page: a page cannot name another project. The checks:

- `rootOf`: the root must be `project` or start with `repo:`, or it answers `<method> takes a root, "project" or "repo:<name>", as its first parameter, not <value>.`
- `textOf`: a path or text must be a string, or it answers `<method> takes the <path|text> as a string, not <value>.`
- `pathOf`: no segment of the path may start with `.`, or it answers `<method> cannot reach <path>: an extension reaches no file or folder whose name starts with a dot.` For `docs.write` under the `project` root, the first segment, lower-cased, may not be `agents`, `automations` or `extensions`, or it answers `<method> cannot change <path>: an extension changes nothing in the project's <folder> folder.`

A refusal from the backend (status `400`, `404` or `409`) becomes an `ApiRefusal` whose message is the backend's `error`, and the page receives that text.

## One call, from page to disk and back

`await brood.docs.read('project', 'notes/today.md')` in a page with `docs:read` granted:

1. **SDK.** `call('docs.read', 'project', 'notes/today.md')` stores a waiting promise under, say, `id` 3 and posts `{brood: 1, id: 3, method: 'docs.read', params: ['project', 'notes/today.md']}` to `window.parent` with the target `*`.
2. **Bridge.** The brood page's listener sees that `event.source` is the iframe's window and that the data is a request, and calls `answerOf`.
3. **Grant.** `docs.read` exists and needs `docs:read`, which the granted list holds.
4. **Checks.** `rootOf` accepts `project`; `pathOf` finds no segment starting with a dot.
5. **API call.** `broodApi.readDoc('notes', 'project', 'notes/today.md')` sends `GET /api/doc?project=notes&root=project&path=notes%2Ftoday.md` from the brood page, with brood's own origin.
6. **Backend middleware.** `onlyLoopback` accepts the host, `onlyKnownOrigins` accepts brood's origin, and `allowOrigins` adds `Access-Control-Allow-Origin` for it.
7. **Route.** `GET /api/doc` calls `workspace.DocsOf('notes')`, then `docs.OpenText('project', 'notes/today.md')`, which maps the root to the project's folder.
8. **Disk.** `file.OpenForEditor` checks the path with `fs.ValidPath`, opens an `os.Root` on the folder, stats the file, requires a regular file of at most 4 MiB, reads it, and requires valid UTF-8.
9. **Answer.** The route writes `200 {"text": "..."}`. `broodApi` returns the text.
10. **Bridge.** `answerOf` returns `{id: 3, result: '...'}`, and the bridge posts `{brood: 1, id: 3, result: '...'}` to the iframe's window.
11. **SDK.** The page's listener sees the message is from `window.parent`, finds `id` 3 waiting, and resolves the promise with the text.

If step 3 failed, step 10 would carry `{brood: 1, id: 3, error: 'docs.read needs the docs:read permission, which this extension was not granted.'}` and nothing after step 3 would run. If the file were missing, step 9 would be `404 {"error":"notes/today.md is not here."}` and the page's promise would reject with that text.

## Troubleshooting

### The extension does not appear in New tab

| Cause | Fix |
|---|---|
| No project is open. The tab strip, and its New tab button, show only in a project. | Open a project. |
| The folder is in the wrong place. | Put it at `<user data dir>/extensions/<name>/` or `<project>/extensions/<name>/`. Check the user data directory against [Discovery on disk](#discovery-on-disk). |
| The extension folder is a link, or its name starts with a dot. Brood skips both. | Copy the folder in rather than linking it, and give it a name with no leading dot. |
| Its `brood.json` is refused. A refused extension offers no views. | Open the Extensions section of Settings, which shows the error in place of the views, and fix it. |
| It is a project extension of another project. | Open that project, or move it to the user folder. |
| The project's `extensions` folder is a link. Brood then lists no extension at all, the user's included, and the list fails with `This project's extensions folder is a link, and brood reads a project's extensions only from a folder of its own.` | Make it a real folder. |
| The list has not been read since the change. The New tab menu reads it again only when the project changes or the project's own notes change. A change in the user data folder does neither. | Reload brood's page. |

### The manifest error shows

The tab and the Extensions section of Settings show the error from [Manifest parsing](#manifest-parsing). Fix `brood.json` as the error says. The most common are `brood.json names the extension "<name>", but its folder is "<folder>": the two must match.`, `brood.json is not JSON that parses: ...` and `The view "<id>" serves "", which must be "project" or "checkout".`, since `serves` has no default. A project extension's tab updates on its own once the file is fixed. A user extension's updates when its tab is closed and opened again, and its views return to the New tab menu when brood's page is reloaded.

### A call is refused with a permission error

`<method> needs the <permission> permission, which this extension was not granted.` means the manifest does not list that permission: the bridge grants exactly what `brood.json` lists, and only once the person allowed it. Add the permission to `permissions`. The next time the view mounts, the person is asked again, and the call works once they allow it. `docs:write` does not include `docs:read`.

### A write is refused

| Error | Cause and fix |
|---|---|
| `docs.write cannot reach <path>: an extension reaches no file or folder whose name starts with a dot.` | The path has a hidden segment. Extensions cannot write there. |
| `docs.write cannot change <path>: an extension changes nothing in the project's <folder> folder.` | The path is in the project's `agents`, `automations` or `extensions`. Extensions cannot write there. |
| `<path> is not here.` | `docs.write` replaces a file and never creates one. Ask the person to create the file first. |
| `<name> is a folder.` | The path names a folder. |
| `"<path>" is not a path inside the repo.` | The path starts with `/`, ends with `/`, or has an empty segment. Use a clean relative path such as `notes/today.md`. |
| `docs.write takes a root, "project" or "repo:<name>", as its first parameter, not <value>.` | The arguments are in the wrong order or the root is misspelled. The order is `(root, path, text)`. |
| `docs.write takes the text as a string, not <value>.` | Pass a string. |

### The page is blank

| Cause | Fix |
|---|---|
| The tab's project is not the open one, or the list or the grant is still loading. | Open the project; wait for the list. |
| A script failed. A module that imports `brood` must be `<script type="module">`, and the import must be the absolute `/extensions.js`. A relative `./extensions.js` resolves inside the extension's folder and is not found. | Open the browser's developer tools, pick the iframe's context in the console, and read the error. |
| The page calls `alert`, `confirm` or `prompt`, which the sandbox blocks. | Show the message in the page. |
| The page reads `localStorage` at load and stops on the error. | See below. |

An `entry` that names no file does not leave the page blank: the iframe shows `{"error":"There is no such file."}`. Check the `entry` path against the folder.

### An edit does not show

Brood does not reload an open extension page when its files change. Close the tab and open it again: the files are served with `Cache-Control: no-cache`, so the browser fetches the new ones. A change to `brood.json`, such as a new view, shows after the list is read again (see the last row of the first table). A change the page writes to a doc shows in brood's editor on its own. For the page to see changes made elsewhere, subscribe with `brood.events.on('tree', ...)` and read again when it fires.

### `localStorage` throws

The iframe has no `allow-same-origin`, so the page's origin is `null` and the browser throws a `SecurityError` on `localStorage`, `sessionStorage`, IndexedDB and `document.cookie`. This is by design and brood has no storage for extensions yet. Keep state in memory for the life of the tab, or in a project file the person created, read with `brood.docs.read` and saved with `brood.docs.write`.

### A fetch to brood's API fails

A `fetch` from the page to `/api/...` is refused with `403 {"error":"This page cannot reach brood."}`, and since the answer has no CORS header the page sees only a network error such as `TypeError: Failed to fetch`. The sandbox's `null` origin is not one of brood's origins, and this is by design. Use `brood` from `/extensions.js` instead. If the method you need is not there, it is not available to extensions yet.
