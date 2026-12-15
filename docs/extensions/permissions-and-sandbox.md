# Permissions and the sandbox

An extension page runs in a sandboxed iframe with the origin `null`. It cannot reach brood's routes, sockets, cookies or storage. It reaches the project only through the `brood` API, and only with the permissions the person allowed. This page says what each permission unlocks, how a grant is given and kept, what the sandbox removes, which paths stay out of reach, and what an allowed extension can still do.

Read it as an author before you rely on storage, the network or a path brood may refuse. Read it as a person before you click Allow. For the methods themselves, see [The SDK](sdk.md). For `brood.json`, see [The manifest](manifest.md).

## The permissions

There are seven. A manifest that asks for any other is refused with `brood.json asks for the permission "<name>", which brood does not have.`

| Permission | Methods it unlocks | What the person is told |
|---|---|---|
| `docs:read` | `brood.docs.list()`, `brood.docs.read(root, path)` | "Read every document in this project and its repos, apart from hidden files, and send what it reads anywhere." |
| `docs:write` | `brood.docs.write(root, path, text)` | "Change any document in this project and its repos, apart from hidden files and brood's agents, automations and extensions." |
| `tabs` | `brood.tabs.openDoc(root, path)` | "Open documents in tabs." |
| `events` | `brood.events.on('tree', handler)`, which sends the bridge method `events.subscribe` | "Know when files change." |
| `file` | `brood.file.read()`, `brood.file.write(text)`, `brood.file.imageUrl(link)`, in a view with `serves: "file"` | "Show each file of its kind you open in place of the editor, change it, read the images beside it, and send what it reads anywhere." |
| `decide` | `brood.decide({ state, questions })` | "Send what it chooses to a decision model, through the key you set in brood, at your cost." |
| `generate` | `brood.generate({ instructions, state, schema })` | "Send what it chooses to a reasoning model, which writes an answer, through the key you set in brood, at your cost." |
| none | `brood.context()`, `brood.settings.read()` | Not listed. |

A method called without its permission does nothing and rejects with `<method> needs the <permission> permission, which this extension was not granted.`, for example `docs.write needs the docs:write permission, which this extension was not granted.`

`docs:write` does not include `docs:read`. An extension that changes a file it first reads needs both.

## The grant

### When the person is asked

The person is asked the first time a view of the extension opens in a project, before the page exists: brood shows the question in the tab and creates no iframe, so no code of the extension runs until the person allows it. An extension whose `permissions` list is empty is never asked about; its page loads straight away.

### What the question shows

The tab shows the extension's `title`, then one of two lines, then the words for each permission it asks for (the table above), then an Allow button:

- For an extension of the person's own: "One of your own extensions. It asks to:"
- For an extension of the project: "An extension of the project `<project>`. It asks to:"

### Allow and refuse

Allow stores the grant and replaces the question with the page. There is no Refuse button. To refuse, close the tab or leave it: nothing is stored, the page never loads, and the person is asked again the next time the view opens.

Allowing grants every permission the manifest lists. There is no way to allow some and refuse others.

### Where a grant is kept

Grants live in the brood page's `localStorage` under the key `brood.extensionGrants`. The value is a JSON object from a grant key to the sorted list of permissions granted:

```json
{ "project:notes:hello": ["docs:read", "docs:write", "events", "tabs"] }
```

The grant key is `<source>:<project>:<name>`, where `<source>` is `user` or `project`. So:

- A grant is per project. The person's own extension, which shows in every project, is asked about in each project separately.
- A grant is per browser and per address brood is served from, since `localStorage` is.
- A grant names the extension by its folder name, not by its content. If the extension's files change, the grant still holds. If one extension is removed and another with the same name is installed in the same place, the new one inherits the grant.

### When the person is asked again

The page is shown only while every permission in the current `brood.json` is in the stored grant. The person is asked again when:

- the manifest now asks for a permission that was not granted;
- the view opens in another project;
- the grant was removed from `localStorage`, or brood is opened in another browser or at another address.

The person is not asked again when the manifest asks for fewer permissions. The page then gets only what the manifest lists now, and the stored grant keeps the rest: if a later manifest asks for a dropped permission again, it is granted without asking.

### Taking a grant back

Brood has no way to take a grant back yet. The Extensions section of Settings lists the installed extensions, but not their grants, and has no switch to turn one off. The only way is to remove the extension's key from `brood.extensionGrants` in the browser's developer tools, or to remove the whole key. Deleting the extension's folder does not remove its grant.

### Settings

An extension's settings (see [The manifest](manifest.md#settings)) are drawn by brood itself, behind the gear on its row in the Extensions section, and are not asked about. No page of the extension runs there, and no page of the extension can change them: a page only reads them, with `brood.settings.read()`. Brood saves only the settings the manifest declares, each with a value it can take.

## The sandbox

Brood shows a view as:

```html
<iframe sandbox="allow-scripts" title="<view title>" src="<brood>/extensions/<source>/.../<entry>"></iframe>
```

`allow-scripts` is the only flag, and the iframe has no `allow` attribute. The page's origin is therefore `null`, an opaque origin of its own, and the browser removes:

| Removed | Because |
|---|---|
| Cookies, `localStorage`, `sessionStorage`, IndexedDB | No `allow-same-origin`. Reading `localStorage` throws a `SecurityError`. |
| Access to brood's page and its DOM | The page is cross-origin to brood. It talks to brood only by `postMessage`. |
| Brood's HTTP routes and sockets | Brood refuses the `null` origin. See below. |
| Forms, popups, new windows, navigating the brood page, `alert`/`confirm`/`prompt`, downloads, pointer lock | The matching `allow-*` flags are absent. |
| Camera, microphone, geolocation and the other features a browser gates on Permissions Policy | The iframe delegates none. |

Brood also serves every extension file with `Content-Security-Policy: sandbox allow-scripts`, so a file opened on its own in a browser tab is sandboxed the same way.

Without `allow-forms`, a form does not submit, and its `submit` event never fires. Save on a button's `click` instead.

What the sandbox does not remove: scripts run, module scripts load, and the page can make network requests to anywhere. See [What an allowed extension can still do](#what-an-allowed-extension-can-still-do).

## What the backend refuses for a `null` origin

Every route of brood's app, `/api/...`, `/a2a/...` and `/mcp/...`, sits behind an origin check. A request whose `Origin` header is set and is not one of brood's own web origins is refused before the route runs:

```text
403 {"error":"This page cannot reach brood."}
```

A sandboxed page sends `Origin: null`, so a `fetch` or `XMLHttpRequest` from it to brood's API is refused. The answer carries no `Access-Control-Allow-Origin` header, so the page cannot read even the refusal: the browser rejects the `fetch` with a network error (`TypeError: Failed to fetch` in Chromium). A POST sent as `text/plain`, which a browser sends without asking first, is refused the same way and does not run.

The WebSocket routes check the origin again on their own: `/api/events` answers `This origin cannot follow changes.` and `/api/terminal` answers `This origin cannot open a terminal.`

Every server route, extension files included, also answers only to a `Host` of `localhost` or a loopback address, and refuses any other with `403 {"error":"This server answers only to localhost."}`. This stops a page on another site that points its own name at `127.0.0.1`.

## Which files a page can load

A page can load two kinds of file from brood, and nothing else:

| Route | What it serves |
|---|---|
| `GET /extensions.js` | The SDK, built into the brood backend. Import it as `import { brood } from '/extensions.js'` in a module script. |
| `GET /extensions/user/<name>/<path>` | A file of the person's own extension `<name>`. |
| `GET /extensions/project/<project>/<name>/<path>` | A file of the extension `<name>` of the project `<project>`. Any project brood knows works, not only the open one. |

These routes sit in front of the origin check, since a sandboxed page asks for them with the origin `null`. Every answer under `/extensions.js` and `/extensions/`, found or not, carries:

| Header | Value | Why |
|---|---|---|
| `Content-Security-Policy` | `sandbox allow-scripts` | The file is sandboxed even when opened on its own. |
| `Access-Control-Allow-Origin` | `null` | A module script is fetched in CORS mode, so a `null`-origin page needs this to import `/extensions.js` or its own modules, and to `fetch` its own files. |
| `X-Content-Type-Options` | `nosniff` | The browser trusts the `Content-Type`, which brood sets from the file name. |
| `Cache-Control` | `no-cache` | The browser checks for a newer file every time, so an edit shows when the tab opens again. |

A file is served only when it is a regular file inside the extension's folder. A path holding `..`, `.` or an empty segment, a folder, a missing file and a link that points outside the folder all answer `404 {"error":"There is no such file."}`. Brood opens the file through `os.Root` on the extension's folder, so neither a path nor a link can climb out of it. A path ending in `/` is not served either: a view's `entry` must name a file, such as `index.html`.

A project's `extensions` folder that is a link is refused: brood lists none of that project's extensions, and the listing fails with `This project's extensions folder is a link, and brood reads a project's extensions only from a folder of its own.` A project can come from somebody else, and a link would have brood serve whatever it points at. The person's own `extensions` folder may be a link.

## Paths an extension can never reach

The bridge checks every path before it calls the backend, and the backend checks it again. The bridge's checks are the ones below. They apply only to `docs.read` and `docs.write`; `docs.list` lists every root, and `tabs.openDoc` opens any path in a tab for the person to see without handing its text to the page.

| Path | `docs.read` | `docs.write` | Why | Error |
|---|---|---|---|---|
| Any segment starting with `.`, such as `.env`, `.git/config`, `notes/.secret.md` or `..` | refused | refused | A hidden file can be git's config, which git runs commands from, or a secret. | `docs.read cannot reach .env: an extension reaches no file or folder whose name starts with a dot.` |
| `agents/...` at the top of the project root | allowed | refused | An agent's instructions are run. | `docs.write cannot change agents/a.md: an extension changes nothing in the project's agents folder.` |
| `automations/...` at the top of the project root | allowed | refused | An automation is run. | `... in the project's automations folder.` |
| `extensions/...` at the top of the project root | allowed | refused | Another extension's page runs with that extension's grants. | `... in the project's extensions folder.` |

The folder check ignores case, since the disk may not tell `Agents` from `agents`. It applies only to the `project` root: a repo's own `agents/` or `extensions/` folder can be changed.

The backend adds its own rules, which apply to brood's editor as well:

| Rule | Error |
|---|---|
| A path must be relative and clean: no leading `/`, no empty segment, no trailing `/`. | `"/notes/a.md" is not a path inside the repo.` |
| A path cannot leave its root, through `..` or through a link. | Refused by `os.Root`. |
| `docs.write` replaces a file that exists and never creates one. | `notes/new.md is not here.` |
| A folder, a pipe or a device is not text. | `notes is a folder.` or `<name> is not a file that can be opened as text.` |
| `docs.read` opens UTF-8 text of at most 4 MiB. | `<name> is not text.` or `<name> is too large to open.` |
| The root must be `project`, `repo:<name>` or `repo:<name>:<branch>`. | `docs.read takes a root, "project" or "repo:<name>", as its first parameter, not "x".` |

The project's `.repos` and `.brood` folders are out of reach under the `project` root, since they start with a dot. A repo and each of its worktrees are reached as roots of their own.

## What an allowed extension can still do

These hold by design or because the sandbox does not cover them. A person should know them before clicking Allow.

- **Send anything it reads anywhere.** The page's network is its own: `fetch`, `WebSocket`, an `<img>` or a `<script>` from any address. Brood sets no `connect-src` or other fetch rule. With `docs:read`, every non-hidden file of the project and its repos can leave the machine. The permission's words say so.
- **Change code that runs later.** With `docs:write`, an extension can change any existing non-hidden file in the project's notes and in every repo and worktree: source code, `package.json`, a `Makefile`, a repo's own `agents/` folder, or an `AGENTS.md` or `CLAUDE.md` that a coding agent in one of brood's terminals reads and follows. Brood's folder rules protect only the project's own `agents/`, `automations/` and `extensions/`. Treat a write grant as trust in the extension's author.
- **Read brood's own folders.** With `docs:read`, an extension can read the project's agents, automations and other extensions' files.
- **See the names of hidden files.** `docs.list` returns the tree brood's sidebar shows, which leaves out only `.git` and `.DS_Store`. A `.env` is listed by name, though its text cannot be read.
- **Read any extension's files.** Every file under `/extensions/` is served to the `null` origin, so one extension's page can `fetch` another's files by name. So can a sandboxed page on any site the person visits, since the browser runs on the same machine. Keep no secrets in an extension's folder.
- **Keep its grant when its code changes.** A grant names the extension, not its content. A project's extension that someone else updates keeps the grant the person gave the old one.
- **Draw anything in its tab.** The sandbox does not stop a page from drawing a form that looks like brood's and asking for a password.
- **Use the machine.** A page can run a loop that keeps a CPU busy, or call `brood` as often as it likes.
- **Follow a link that is already there.** The dot rule reads the path as given. A link with an ordinary name that points at a hidden file in the same root, such as `env-copy` pointing at `.env`, is followed. An extension cannot make such a link, but one already on disk is not refused.
- **Show the person a file it cannot read.** `tabs.openDoc` checks no path rule, so an extension with `tabs` can open a hidden file in a brood tab. The person sees it; the page does not.

## Threat model

Brood treats an extension page as untrusted code and the person's Allow as the only source of its power.

The design protects against:

- a page calling brood's HTTP routes, WebSockets, MCP tools or a2a routes directly, and reading their answers;
- a page reading brood's cookies, storage or page, or opening windows and navigating brood away;
- a page using a permission it was not granted, or a grant given in one project being used in another;
- a page reading hidden files such as `.env` and `.git/config`, or changing them, or changing the project's agents, automations and extensions;
- a path or link that climbs out of a root or out of an extension's folder;
- a project whose `extensions` folder is a link serving files from elsewhere;
- a site that points its own name at `127.0.0.1` reaching the server.

It does not protect against:

- an allowed extension sending what it reads anywhere on the network;
- an allowed extension changing code, build files or agent instructions in the project's notes or repos, which runs later when a person or an agent runs it;
- an extension's files being read by other extensions or by sandboxed pages on other sites;
- an extension changing its code, or being replaced by one of the same name, after it was allowed;
- a page that misleads the person with what it draws in its tab;
- a page that sends its frame to another address, at present. The bridge is meant to answer only the page first loaded, but in the current code that check never switches on. See [The bridge](how-it-works.md#the-bridge) in How it works.

A grant cannot be taken back from inside brood yet. Allow only extensions whose author you trust with what their permissions say.
