# jupyter

The extension that shows a Jupyter notebook (`.ipynb`, nbformat 4) as its cells and their outputs in place of brood's editor. It ships with brood as a `builtin` extension; [`../README.md`](../README.md) says what an extension is and what `brood` offers one.

Unlike `hello`, it has a build: React, Monaco, Shiki, marked and DOMPurify are bundled by esbuild into `../dist/jupyter/`, the folder brood reads. Nothing in `../dist` is committed.

## Running it

```sh
npm install
npm run build       # into ../dist/jupyter
npm run typecheck
npm test
npm run fmt:check
```

From the repo root, `make dev` and `make e2e` build it first, and `make test` runs its checks. Its end-to-end tests are `e2e/tests/notebook/notebook.e2e.ts`.

## Settings

Declared in `brood.json`, and set in brood under Settings, Extensions, with the gear on the Jupyter row. A notebook takes them when its tab next opens.

| Setting               | Default | Does                                          |
| --------------------- | ------- | --------------------------------------------- |
| Wrap long lines       | on      | Code wraps at the edge of its cell            |
| Line numbers in cells | off     | Numbers the lines of each cell                |
| Tab size              | 2       | Spaces a tab stands for in the editor: 1 to 8 |

## Layout

```
brood.json        The manifest: the file permission, and index.html as the page for .ipynb
index.html        The page, which loads the built main.js and main.css
build.mjs         The build: the page's bundle as modules, and Monaco's worker as one classic script
src/main.tsx      Reads the file and the theme from brood, and hands back what is typed
src/components/   The notebook, a cell, its outputs, rendered markdown, and the Monaco editor
src/utils/        The notebook format, markdown, ANSI colours, the Shiki highlighter, Monaco, and brood's SDK typed
src/types/        The shapes of a notebook and of the theme
tests/            Unit tests, mirroring src/
```

## What a notebook cannot do here

A notebook is untrusted. Markdown is sanitized before it is shown, with styles and form fields removed. An HTML output is shown in a frame of its own whose one permitted script reports the frame's height, named by a nonce the output cannot know. No cell is run: brood shows the outputs the file holds.
