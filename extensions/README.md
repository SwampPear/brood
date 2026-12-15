# extensions

An extension is a folder of web files that brood shows in a doc tab in place of the editor, for the kinds of file it names. The ones here ship with brood:

- [`charts/`](charts/README.md) shows a `.chart` file as a diagram to draw on.

Only these are ported from `old/extensions` so far. Extensions of a person's own or of a project, with the permissions they ask for, tabs of their own, and settings a person can change, are still in `old/`.

## Running it

```sh
make build   # each extension into dist/<name>
make test    # typecheck, unit tests and formatting of each
```

`brood` and `make -C tests test` build them first and hand `dist` to the daemon as `$BROOD_EXTENSIONS_DIR`. A change to an extension's source shows after `make build` and a new load of its tab. To add one, give it a `package.json` with those scripts and add its name to the `Makefile`.

## The manifest

`brood.json`, of which brood reads:

- `name`: the folder's name, exactly.
- `files`: what it shows, each with the file `extensions` it takes (lower case, no dot) and the `entry` page, a path from the extension's folder.
- `settings`: each with an `id` and a `default`.

## The SDK

A page imports `brood` from `/extensions.js`, which is `daemon/src/extension/sdk.js`:

- `brood.context()` answers `{ theme, colors }`: `light` or `dark`, and the theme's colours by slot (`surface`, `fg`, `accent` and the rest of `frontend/src/types/Theme.ts`).
- `brood.onTheme(handler)` calls `handler({ theme, colors })` when the theme changes.
- `brood.settings.read()` answers each setting's default by its `id`.
- `brood.file.read()` answers `{ root, path, text }`, the file the tab is on.
- `brood.file.write(text)` hands brood the file's new text, which it saves a moment after the last one.
- `brood.file.onChange(handler)` calls `handler({ text })` when the file was changed on disk by something else.

`onTheme` and `onChange` answer a function that stops them; the rest answer a promise.

## The sandbox

A page runs in a sandboxed frame whose origin is `null`, so it has no storage, cannot call the daemon's routes, and reaches the file only through `brood`. The other half of the bridge is `frontend/src/hooks/extensions/useExtensionBridge.ts`.
