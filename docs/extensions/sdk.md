# The SDK

A page talks to brood through `brood`, imported from `/extensions.js`. Every method returns a promise, and a call brood refuses rejects with an `Error` that says why. Opened outside brood, every call rejects with `This page is not in a brood tab, so it has no brood to call.`

```js
import { brood } from '/extensions.js'
```

## The File

| Method | What it does |
|---|---|
| `brood.file.read()` | Answers the tab's file as `{ root, path, text }`. |
| `brood.file.write(text)` | Saves new text to the file, after a short pause so quick edits save once. Takes a string only. |
| `brood.file.onChange(handler)` | Calls `handler` with `{ text }` when something else changes the file on disk. Answers a function that stops it. |

A change that arrives before the page listens is handed to its first `onChange` handler, so the page never writes stale text over it.

## The Theme

| Method | What it does |
|---|---|
| `brood.context()` | Answers `{ theme, colors }`: `theme` is `light` or `dark`, and `colors` are the profile theme's colours by name. |
| `brood.onTheme(handler)` | Calls `handler` with `{ theme, colors }` when the theme changes. Answers a function that stops it. |

## Settings

| Method | What it does |
|---|---|
| `brood.settings.read()` | Answers the extension's settings as `{ id: value }`. For now these are the defaults in its `brood.json`. |

## Models

These ask the person's models, set in ***Profile Settings → Models***, at the person's cost, so call them only when the person asks.

| Method | What it does |
|---|---|
| `brood.decide({ state, questions })` | Asks the decision model one or more questions about `state`, and answers `{ answers }`. |
| `brood.generate({ instructions, state, schema })` | Asks the reasoning model to write a value that fits `schema`, and answers `{ value }`. |

A decision's question is a `boolean`, a `choice` of up to 255 options or a `score`, each with `instructions` or `criteria`. Its answer is a probability, a choice or a score, each with its probabilities, or a `refusal`.

| Limit | `decide` | `generate` |
|---|---|---|
| Size of `state` | 32,000 bytes | 200,000 bytes |
| Time to answer | 20 seconds | 120 seconds |

`generate` does not check its answer against `schema`, so check it in the page before you use it.
