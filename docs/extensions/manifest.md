# The manifest: `brood.json`

Every extension folder holds a `brood.json` at its top. It names the extension, the permissions it may ask for, its views (the pages brood can open in tabs), and optionally the settings the person can set for it. Brood reads it each time it lists extensions (see [getting-started.md](getting-started.md#how-brood-finds-extensions)). If brood refuses it, the extension is listed with the error and offers no views.

```json
{
  "name": "word-count",
  "title": "Word count",
  "permissions": ["docs:read", "tabs", "events"],
  "views": [{ "id": "main", "title": "Word count", "icon": "file-text", "entry": "index.html", "serves": "project" }]
}
```

## Top-level fields

| Field | Type | Required | Default | Rules |
|---|---|---|---|---|
| `name` | string | yes | none | Exactly the extension folder's name. Cannot hold a colon, a slash or a backslash, or start with a dot. |
| `title` | string | no | the `name` | What the permission prompt, the settings panel and the New tab menu (when two views share a title) call the extension. |
| `permissions` | array of strings | no | `[]` | Each one of `docs:read`, `docs:write`, `tabs`, `events`, `file`, `decide`, `generate`. |
| `views` | array of view objects | yes | none | At least one. |
| `settings` | array of setting objects | no | none | Each one a value the person sets in Settings; brood draws the form. |

### `name`

The name ties the manifest to its folder: `extensions/word-count/brood.json` must say `"name": "word-count"`. An empty or missing name fails this check too, since no folder has an empty name. Brood skips a folder whose name starts with a dot before it reads the manifest, so a dot name gives no error; it is simply not listed.

### `title`

A missing or empty `title` becomes the `name`.

### `permissions`

The most the extension's pages may do. The person grants the whole list the first time one of the extension's views opens in a project, and is asked again in each other project, and again whenever the list asks for one the grant does not hold. A list that is missing or empty means the extension opens without a prompt and can call only `brood.context()`.

| Permission | What it allows | Line in the prompt |
|---|---|---|
| `docs:read` | `brood.docs.list()`, `brood.docs.read()` | Read every document in this project and its repos, apart from hidden files, and send what it reads anywhere. |
| `docs:write` | `brood.docs.write()` | Change any document in this project and its repos, apart from hidden files and brood's agents, automations and extensions. |
| `tabs` | `brood.tabs.openDoc()` | Open documents in tabs. |
| `events` | `brood.events.on('tree', handler)` | Know when files change. |
| `decide` | `brood.decide()` | Send what it chooses to a decision model, through the key you set in brood, at your cost. |
| `generate` | `brood.generate()` | Send what it chooses to a reasoning model, which writes an answer, through the key you set in brood, at your cost. |

`docs:write` does not include `docs:read`: a page that reads before it writes needs both. A call without its permission rejects with `<method> needs the <permission> permission, which this extension was not granted.`, for example `docs.write needs the docs:write permission, which this extension was not granted.` [sdk.md](sdk.md) documents each method, and [permissions-and-sandbox.md](permissions-and-sandbox.md) what each permission reaches.

### `settings`

The values the person sets for the extension. Brood draws them as a form of its own under the extension in the Extensions section of Settings, behind the gear on the extension's row; an extension ships no settings page. Each change is saved as it is made: a switch, a choice or a number at once, and a text field when Enter is pressed or the field is left. The extension's pages read the values with [`brood.settings.read()`](sdk.md#broodsettingsread). An extension with no `settings`, or an empty list, has no gear.

```json
{
  "name": "word-count",
  "views": [{ "id": "main", "entry": "index.html", "serves": "project" }],
  "settings": [
    { "id": "units", "title": "Units", "type": "choice", "options": [{ "value": "mm", "title": "Millimetres" }, { "value": "in", "title": "Inches" }], "default": "mm" },
    { "id": "grid", "title": "Show the grid", "description": "The grid behind the drawing.", "type": "boolean", "default": true },
    { "id": "reach", "title": "Pick reach", "type": "number", "min": 1, "max": 20, "default": 5 },
    { "id": "label", "title": "Label", "type": "string", "default": "" }
  ]
}
```

The form shows the settings in the order of the list.

| Field | Type | Required | Default | Rules |
|---|---|---|---|---|
| `id` | string | yes | none | The key the setting is read by. Unique in the list. |
| `title` | string | no | the `id` | The setting's name in the form. |
| `description` | string | no | none | A line under the title. |
| `type` | string | yes | none | One of `boolean` (a switch), `string` (a text field), `number` (a whole number between `min` and `max`) or `choice` (one of `options`). |
| `default` | JSON value | yes | none | A value the setting takes: `true` or `false`, a string, a whole number in range, or one of the options' values. |
| `options` | array of `{ "value", "title" }` | for `choice` | none | At least one. Each `value` a string, not empty, and unique; `title`, the words shown, defaults to the `value`. |
| `min`, `max` | numbers | for `number` | none | `min` no more than `max`. |

## View fields

Each entry of `views` is one page that opens in a tab of its own.

| Field | Type | Required | Default | Rules |
|---|---|---|---|---|
| `id` | string | yes | none | Not empty, and unique within the extension. |
| `title` | string | no | the extension's `title` | The tab's name, the New tab menu item, and the frame's title. |
| `icon` | string | no | none | One of brood's icon names below. Brood does not refuse an unknown name: it shows `file` instead. |
| `entry` | string | yes | none | The page's path, relative to the extension's folder, and inside it. |
| `serves` | string | yes | none | `project` or `checkout`. |

### `id`

The view's name within the extension. Brood keeps it in the tab, so it is how an open tab finds its view again after a reload. Renaming an `id` leaves an open tab of the old one saying `This extension is no longer installed.`

### `entry`

A path relative to the extension's folder, such as `index.html` or `pages/main.html`. A leading `./` is fine. An absolute path, or one that climbs out with `..`, is refused. Brood does not check that the file exists: a missing entry opens a tab whose page reads `{"error":"There is no such file."}`.

The page is served at `/extensions/user/<name>/<entry>` for a user extension, or `/extensions/project/<project>/<name>/<entry>` for a project's. Relative URLs in the page resolve inside the extension's folder.

### `icon`

The icon on the view's tab and its New tab menu item. The settings panel shows the first view's icon for the whole extension. A missing or unknown name falls back to `file` on the tab and in the menu, and to `puzzle` in the settings panel.

The valid names, from `frontend/src/components/core/icon/Icon.tsx`:

| | | | |
|---|---|---|---|
| `book` | `bolt` | `bot` | `branch` |
| `brood` | `caret-down` | `check` | `chevron-down` |
| `chevron-left` | `chevron-right` | `chevron-up` | `chevrons-up-down` |
| `claude` | `clock` | `close` | `codex` |
| `copy` | `ellipsis-vertical` | `file` | `file-text` |
| `folder-open` | `image` | `inbox` | `minus` |
| `moon` | `more` | `muse` | `notebook` |
| `pencil` | `play` | `plus` | `puzzle` |
| `rotate-ccw` | `settings` | `stop` | `terminal` |
| `trash` | `user` | `workflow` | |

`claude`, `codex`, `muse` and `brood` are brand marks, and `claude` and `muse` draw in a color of their own. For a general page, `file`, `file-text`, `notebook`, `book`, `bolt` and `puzzle` read best.

### `serves`

Where the view's tab belongs. A brood project holds its own notes and its repos, and each repo can have worktrees open beside it; each of these is a checkout, and the explorer shows one at a time.

| Value | The tab | `brood.context().root` |
|---|---|---|
| `project` | Belongs to the whole project, and stays on show whichever checkout is on show, as the inbox does. A project has at most one tab of the view. | absent |
| `checkout` | Belongs to the checkout on show when it opened: a repo (`repo:<name>`) or a worktree (`repo:<name>:<branch>`). When the project's own notes are on show, it takes the project's first repo. The tab shows only while its checkout is on show, as a terminal does, or whichever checkout is on show once its own has left the tree. Each checkout can have its own tab of the view. | that checkout's root |

In a project with no repo, a `checkout` view has no checkout to take, so it opens as a `project` view does and `root` is absent. `serves` decides where the tab shows and what `context()` reports; it does not limit what the page can read. A page granted `docs:read` can list and read every root either way.

## How views become tabs

Brood lists every view of every extension without an error in the New tab menu, in a section below the terminals. The user's extensions come first, then the open project's, each in folder name order, and each extension's views in the order of its `views` array.

Each view is its own menu item and opens its own tab. Picking one:

- opens a tab named for the view's `title`, with its `icon`, showing `entry` in a sandboxed frame;
- goes back to the view's tab instead if one is open already (for a `checkout` view, one open in the same checkout).

The tab keeps the title and icon it opened with, so a change to either shows only after you close the tab and open it again.

When two views in the menu share a title, brood adds the extension's title to each: `Main · Word count`. Give each view a title of its own.

All the views of one extension share its permissions and its grant: allowing one view allows them all in that project. Each view is still its own page, loaded in its own frame, so views do not share variables.

A view with more than one page is one entry page that links or loads the rest. Do not navigate the frame to another page: open a different view instead, or change the page in place.

## Errors

Brood checks the manifest in this order and reports the first problem it finds. The message shows in the settings Extensions panel, under the extension's title, and in any open tab of the extension. `<…>` marks a value brood fills in from the manifest.

| Problem | Error |
|---|---|
| The folder has no `brood.json` | `The folder has no brood.json.` |
| Not valid JSON | `brood.json is not JSON that parses: <parser message>.` |
| A field of the wrong type | `brood.json is not JSON that parses: json: cannot unmarshal <JSON type> into Go struct field <field> of type <Go type>.` |
| `name` differs from the folder, or is missing | `brood.json names the extension "<name>", but its folder is "<folder>": the two must match.` |
| `name` holds a colon | `A extension name cannot hold a colon.` |
| `name` holds a backslash | `A extension name cannot hold a slash.` |
| A permission brood does not have | `brood.json asks for the permission "<permission>", which brood does not have.` |
| `views` missing or empty | `brood.json names no views.` |
| A view with no `id` | `brood.json has a view with no id.` |
| Two views with one `id` | `brood.json has two views with the id "<id>".` |
| A view with no `entry` | `The view "<id>" has no entry.` |
| An `entry` that is absolute or climbs out | `The view "<id>" has the entry "<entry>", which must be a path inside the extension's folder.` |
| `serves` missing or not `project` or `checkout` | `The view "<id>" serves "<serves>", which must be "project" or "checkout".` |
| A setting with no `id` | `brood.json has a setting with no id.` |
| Two settings with one `id` | `brood.json has two settings with the id "<id>".` |
| A `type` brood does not have | `The setting "<id>" has the type "<type>", which must be one of "boolean", "string", "number" or "choice".` |
| A `number` with no `min` or `max`, or `min` above `max` | `The number setting "<id>" needs a min and a max, with min no more than max.` |
| A `choice` with no `options` | `The choice setting "<id>" has no options.` |
| An option with no `value`, or two of one `value` | `The choice setting "<id>" has an option with no value, or two with the value "<value>".` |
| No `default`, or one the setting cannot take | `The setting "<id>" has the default <default>, which is not a <type> it can take.` |

The views, then the settings, are checked one by one in array order, each field in the order of the table, so the first bad one is the one reported.

### What brood does not check

- `icon`: any string is taken, and an unknown one falls back as described above.
- That `entry` exists.
- A setting's `title`, `description` or option `title`: any string is taken.
- Fields brood does not know: they are ignored, so a misspelled optional field, such as `"titel"`, is silently dropped.
- Repeated permissions: `["tabs", "tabs"]` is taken, and the prompt shows the line twice.
- The case of field names: brood's JSON reader matches `"Name"` to `name`. Write them in lower case as shown.

## Examples

### A minimal manifest

Every required field and nothing else. Its title becomes `bare`, its view's title `bare`, it asks for no permissions, and its tab shows the `file` icon.

```json
{
  "name": "bare",
  "views": [{ "id": "main", "entry": "index.html", "serves": "project" }]
}
```

### Two views

A project-wide board and a page per checkout, sharing one grant.

```json
{
  "name": "tasks",
  "title": "Tasks",
  "permissions": ["docs:read", "docs:write", "events"],
  "views": [
    { "id": "board", "title": "Task board", "icon": "notebook", "entry": "board.html", "serves": "project" },
    { "id": "branch", "title": "Branch tasks", "icon": "branch", "entry": "pages/branch.html", "serves": "checkout" }
  ]
}
```

### Common mistakes

Each manifest below sits in a folder named `tasks`.

The folder was renamed but the manifest was not, as after copying `hello`:

```json
{ "name": "hello", "views": [{ "id": "main", "entry": "index.html", "serves": "project" }] }
```

`brood.json names the extension "hello", but its folder is "tasks": the two must match.`

A trailing comma:

```json
{ "name": "tasks", "views": [{ "id": "main", "entry": "index.html", "serves": "project" }], }
```

`brood.json is not JSON that parses: invalid character '}' looking for beginning of object key string.`

One permission given as a string instead of a list:

```json
{ "name": "tasks", "permissions": "docs:read", "views": [{ "id": "main", "entry": "index.html", "serves": "project" }] }
```

`brood.json is not JSON that parses: json: cannot unmarshal string into Go struct field Manifest.permissions of type []string.`

A permission brood does not have:

```json
{ "name": "tasks", "permissions": ["docs:read", "shell"], "views": [{ "id": "main", "entry": "index.html", "serves": "project" }] }
```

`brood.json asks for the permission "shell", which brood does not have.`

A single view given as an object instead of a list:

```json
{ "name": "tasks", "views": { "id": "main", "entry": "index.html", "serves": "project" } }
```

`brood.json is not JSON that parses: json: cannot unmarshal object into Go struct field Manifest.views of type []extension.View.`

`serves` left out:

```json
{ "name": "tasks", "views": [{ "id": "main", "entry": "index.html" }] }
```

`The view "main" serves "", which must be "project" or "checkout".`

An entry outside the folder:

```json
{ "name": "tasks", "views": [{ "id": "main", "entry": "../shared/index.html", "serves": "project" }] }
```

`The view "main" has the entry "../shared/index.html", which must be a path inside the extension's folder.`

Two views with one id:

```json
{
  "name": "tasks",
  "views": [
    { "id": "main", "entry": "a.html", "serves": "project" },
    { "id": "main", "entry": "b.html", "serves": "checkout" }
  ]
}
```

`brood.json has two views with the id "main".`
