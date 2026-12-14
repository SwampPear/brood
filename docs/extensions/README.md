# Extensions

An extension is a folder of plain web files that brood shows in a tab. It needs no build step and no change to brood's code. Its pages reach the project's notes and brood's tabs through one small API, `brood`, and only as far as the person allows.

These pages describe extensions as of commit `1ea90be` on the `extensions` branch: views in tabs, and the `docs:read`, `docs:write`, `tabs` and `events` permissions, along with settings declared in `brood.json` and `brood.settings.read`, added on the `extensions-settings` branch. File handlers, the `file` permission, `brood.file` and built-in extensions are not covered yet.

## Pages

| Page | Read it to |
|---|---|
| [Getting started](getting-started.md) | Build an extension from an empty folder, install it and open it in a tab. |
| [The manifest](manifest.md) | Look up a field of `brood.json`, its rules and the error each mistake gives. |
| [The SDK](sdk.md) | Look up a method of `brood`: its arguments, its answer, its permission and its errors. |
| [Recipes](recipes.md) | Paste a working snippet for a common task, or a whole single-file extension. |
| [Permissions and the sandbox](permissions-and-sandbox.md) | Know what an extension can and cannot do, as its author or as the person asked to allow it. |
| [How it works](how-it-works.md) | Follow a call from the page to the disk and back, find the code, or fix an extension that does not work. |

## In order

1. Read [Getting started](getting-started.md) and build the extension it walks through.
2. Keep [The manifest](manifest.md) and [The SDK](sdk.md) open while you write your own.
3. Read [Permissions and the sandbox](permissions-and-sandbox.md) before you rely on storage, the network or a path that brood may refuse.

## A working example

`extensions/hello/` in this repository is a complete extension that uses every method of `brood`. Copy it as a starting point.
