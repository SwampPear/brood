# extensions

An extension is a folder of web files that brood shows in a doc tab in place of the editor, for the kinds of file it names. The ones here ship with brood:

- [`charts/`](charts/README.md) shows a `.chart` file as a diagram to draw on.

Only extensions that ship with brood are supported. The app before the rewrite, which was never released with them, also had a notebook extension, extensions of a person's own or of a project, with the permissions they ask for, tabs of their own, and settings a person can change; that code is in git at `2a394e1`.

## Running it

```sh
make build   # each extension into dist/<name>
make test    # typecheck, unit tests and formatting of each
```

brood shows the extensions in `extensions` in its data folder, beside `config.json`, each in a folder of its name: copy `dist/<name>` there. A change to an extension's source shows after `make build`, a new copy and a new load of its tab. To add one, give it a `package.json` with those scripts and add its name to the `Makefile`.

## The manifest

`brood.json`, of which brood reads:

- `name`: the folder's name, exactly.
- `files`: what it shows, each with the file `extensions` it takes (lower case, no dot) and the `entry` page, a path from the extension's folder.
- `settings`: each with an `id` and a `default`.

## The SDK

A page imports `brood` from `/extensions.js`, which is `brood/src/lib/extensions/sdk.js`:

- `brood.context()` answers `{ theme, colors }`: `light` or `dark`, and the theme's colours by slot (`surface`, `fg`, `accent` and the rest of `frontend/src/types/Theme.ts`).
- `brood.onTheme(handler)` calls `handler({ theme, colors })` when the theme changes.
- `brood.settings.read()` answers each setting's default by its `id`.
- `brood.file.read()` answers `{ root, path, text }`, the file the tab is on.
- `brood.file.write(text)` hands brood the file's new text, which it saves a moment after the last one.
- `brood.file.onChange(handler)` calls `handler({ text })` when the file was changed on disk by something else.
- `brood.decide({ state, questions })` asks the decision model about `state`, which is text or any JSON of at most 32,000 bytes, and answers `{ answers }`, one for each question by its name. It has 20 seconds.
- `brood.generate({ instructions, state, schema })` has the reasoning model write one JSON value in a JSON schema, about a `state` of at most 200,000 bytes, and answers `{ value }`. It has 120 seconds.

`onTheme` and `onChange` answer a function that stops them; the rest answer a promise.

### Asking a model

A question is one of three types, and takes `instructions` that say what is asked:

- `boolean`: `criteria` may say what `true` and `false` mean. Its answer is `{ type: 'boolean', probability }`, the probability of yes.
- `choice`: `criteria` maps each option, at most 255, to what it means. Its answer is `{ type: 'choice', choice, probabilities }`.
- `score`: `criteria` lists the levels, lowest first. Its answer is `{ type: 'score', score, probabilities }`.

Any of them can be answered `{ type: 'refusal' }`, so check `type` first. `choice` and `value` are the model's word: check that the choice is one you offered and that the value fits the schema before you use either.

Both models are the person's, set in Profile Settings under Models, and each call is at their cost, so make one only when they ask for it. With no key set the promise is rejected with words that say where to set one. A page never sees the key.

## The sandbox

A page runs in a sandboxed frame whose origin is `null`, so it has no storage, cannot call brood's routes, and reaches the file only through `brood`. The other half of the bridge is `frontend/src/hooks/extensions/useExtensionBridge.ts`.
