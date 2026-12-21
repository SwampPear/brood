# Building an Extension

An extension is a folder of web files that brood shows in a tab in place of the editor, for the kinds of file it names. brood loads only the extensions that ship with it, so a new one is built in the [brood repo](https://github.com/swamppear/brood), in its `extensions/` folder. `extensions/charts/` is the one to copy.

## Make the Folder

1. Make a folder in `extensions/`, named for the extension, with a `brood.json`:

   ```json
   {
     "name": "kanban",
     "files": [{ "extensions": ["board"], "entry": "index.html" }],
     "settings": [{ "id": "compact", "default": false }]
   }
   ```

2. Give it a `package.json` with `build`, `typecheck`, `test` and `fmt:check` scripts, where `build` writes the page to `extensions/dist/<name>`.
3. Add its name to `names` in `extensions/Makefile`.

## The Manifest

| Field | What it does |
|---|---|
| `name` | The extension's name. It must match its folder's name. |
| `files` | The kinds of file it shows. Each lists its file extensions, in lower case with no dot, and the `entry` page that shows them, relative to the folder. |
| `settings` | Optional. Each setting's `id` and `default` value. |

brood ignores any other field. A `brood.json` brood cannot read, or whose `name` is not its folder's, stops every extension from loading.

## Write the Page

Import `brood` from `/extensions.js` and work through it:

```js
import { brood } from '/extensions.js'

const { text } = await brood.file.read()
render(text)
brood.file.onChange(({ text }) => render(text))
brood.onTheme(({ colors }) => paint(colors))
await brood.file.write(nextText)
```

[The SDK](sdk.md) lists every method.

## The Sandbox

The page runs in a sandboxed frame with no storage and no access to brood's daemon. It reaches its file, the theme, its settings and the person's models only through `brood`, and only the file its tab has open. Load the page's own scripts and styles by relative path from its folder.

## Build and Reload

Run the build, then close the file's tab and open it again:

```command
make -C extensions build
```

`make -C extensions test` runs each extension's typecheck, tests and format check.
