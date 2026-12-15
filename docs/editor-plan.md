# Plan: the editor in the doc tab

**Status: built.** What differs from the plan below: the file-sync logic is a plain class, `utils/doc/DocSync.ts`, tested in vitest without a DOM, and `useDocText` only wires it to React; the editor is painted from the open profile's theme (`defineTheme` in `utils/editor/Monaco.ts`), since the profile themes had landed; `TabKind.Pane` gains a `shown` prop; the image route sends `Content-Security-Policy: sandbox`; Monaco loads `editor.api` plus `basic-languages` only, as `old/` did. 7 daemon tests in `daemon/tests/doc.rs`, 6 vitest tests in `frontend/tests/utils/docsync.test.ts`, 5 e2e tests in `tests/doc/doc.e2e.ts`. I read "the vscode style editor" as the Monaco editor that `old/` shows a file in; it is not the terminal. If you meant the terminal panel (xterm, `daemon/src/terminal`), say so and this plan changes.

Port the old doc view into the refactor: a `doc` tab shows its file in Monaco (VS Code's editor) with syntax colors, instead of only naming it (`TabKinds.tsx` today). Text files are viewed and edited, and saved back to disk; images are shown. The terminals, extension file handlers (notebooks, charts), themes and the unsaved-text stash are later ports.

## Principles

- **Same as the file-tree and tabs plans.** Carry the behavior, not the shape; subtract first; one seam; no placeholder survives; one line per paragraph.
- **The daemon is the truth about files.** The page keeps a draft only until the daemon has it. Reading and writing go through two routes confined to a root, the same confinement `read_tree` uses.
- **The doc pane is the seam.** `TabKinds.doc.Pane` becomes `DocView`; nothing else in the strip, panes or tree changes.
- **Monaco loads on first use.** It is large, so it is imported dynamically the first time a doc pane mounts and never on the page's first paint.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `components/editor/Editor.tsx` | **Port**, trimmed | Create the editor once, dispose on unmount; text that did not come from typing goes in as an edit so undo and the caret survive; language follows the path. |
| `editor/monaco/Monaco.ts`, `Options.ts`, `Languages.ts` | **Port** into `utils/editor/` | Loader, options, `languageForPath`. |
| `editor/monaco/Highlighter.ts` and `@shikijs/monaco` | **Later**, start with Monaco's built-in Monarch colors | Shiki adds two dependencies and a grammar loader for color fidelity only. Add it when the built-in colors are judged too poor. |
| `core/Themes.ts` (`THEMES`, `editorPaintOf`) | **Replace** with one theme defined from the `globals.css` tokens (`surface`, `fg`, `accent`) | The refactor has one palette; a theme list is a later port with the settings. |
| `components/doc/DocView.tsx` | **Port** as text or image by `isImagePath` (already in `utils/file/Files.ts`) | The extension branches (`useExtensions`, `FileHandlerOffer`, `ExtensionFileView`) are **Later**. |
| `components/doc/ImageView.tsx` | **Port** | Loaded afresh each time the tab is shown, so an image an agent rewrote is current. |
| `hooks/doc/useDocText.ts` (200 lines) | **Replace** with a smaller `useDocText` | Keep: save 500 ms after typing stops, one save in flight, re-read every second while shown and on focus, typing not yet saved always beats disk, a save on `pagehide`. Drop: the `unsavedTextOf` stash across tab closes and `NOT_RESTORED`; a failed save keeps the text and shows a `Failure`, and closing the tab while it is unsaved is the same loss the old code only softened. |
| `useAutosave`, `useFileDraft` | **Drop** | They serve the named-file forms (agents, connectors), not docs. |
| Backend `Open/Save/ReadImage` (`file/tree.go`) | **Port** as daemon `file::read_text`, `write_text`, and an image route | Listed below. |
| `hooks/core/useParentSize`, minimap, sticky scroll | **Drop** | `automaticLayout: true` does the resize; minimap and sticky scroll are off. |

## Daemon

1. **`file::read_text(root, path)`** and **`write_text(root, path, text)`** in `file/doc.rs`, confined to the root the way `read_tree` is: a path with `..`, an absolute path or a symlink out of the root is refused. A file over 2 MiB, or whose bytes are not UTF-8, is refused with a message, not opened. A write goes to a sibling temp file and is renamed over the target, so a crash leaves no half file (the old `TestSaveForEditorLeavesNoSavingFileBehind`).
2. **Routes** in `api/doc.rs`, registered in `api/mod.rs`: `GET /api/doc?root=&path=` answers `{ text }`; `PUT /api/doc` with `{ root, path, text }` answers 204; `GET /api/doc/image?root=&path=` streams the bytes with a content type from the extension (for `<img src>`, so it needs no JSON). All three resolve `root` through `project::roots` for the open project.
3. **No new event.** The write changes a file, and the watcher already sends `tree{root}`; the page re-reads on its one-second follow, not on events, so a write from an agent shows without new plumbing.
4. **Tests** in `daemon/tests/doc.rs`: read, write, round trip, `..` refused, symlink out refused, too large refused, non-UTF-8 refused, no temp file left, image content type.

## Frontend

1. **Dependency:** `monaco-editor` (as `old/` pins it). Next needs it loaded client-side only: `utils/editor/Monaco.ts` does `import('monaco-editor')` inside a function and caches the promise; the worker setup is ported from `old/` as it is.
2. **`utils/core/Api.ts`:** `readDoc(root, path)`, `writeDoc(root, path, text, keepalive)`, and `docImageUrl(root, path)`. `keepalive` is for the `pagehide` save.
3. **`utils/editor/`**: `Monaco.ts` (loader and the one theme from the tokens), `Options.ts`, `Languages.ts` (`languageForPath`, with the plain fallback).
4. **`hooks/doc/useDocText.ts`**: `(root, path, shown) → { text, failure, change }`, as in the table. The read numbering the tree uses (drop a stale answer) applies to the follow read.
5. **`components/editor/Editor.tsx`**, **`components/doc/DocView.tsx`**, **`ImageView.tsx`**: ported. `DocView` shows `Failure` above the editor and nothing until the first read lands, so an empty editor never flashes over a file that has text.
6. **`TabKinds.tsx`:** `doc.Pane` becomes `DocView`. A tab is mounted once and hidden, so the editor and its undo stack survive a pick (the `TabPanes` rule); `shown` is whether the tab is active, which gates the follow read.
7. **Closing a tab with unsaved text** saves first, in the hook's unmount.

## Order of work (each step ends green and committable)

1. Daemon: `file/doc.rs`, routes, `daemon/tests/doc.rs`. About 1 hour.
2. Frontend: `Api.ts` methods, `useDocText` and its vitest (stale read dropped, one save in flight, unsaved typing beats disk). About 1 hour.
3. Frontend: Monaco loader, `Editor`, `DocView`, `ImageView`, wire `TabKinds`. About 1.5 hours.
4. e2e in `tests/doc/doc.e2e.ts`, one file, run alone while working, the full `make e2e` once at the end: opening a note shows its text; typing saves to disk after a pause; a file rewritten on disk appears without a click; an image tab shows an `img`; a refused write shows the failure and keeps the text; switching tabs keeps the caret.

## Risks and open questions

- **Next and Monaco workers.** Monaco's web workers are the usual snag under the Next bundler; `old/` already solved it, so copy that setup first and check `next build`, not only `next dev`.
- **Markdown.** Notes are the main file type here. This plan opens `.md` as plain Monaco text. A rendered or live-preview markdown view is a separate decision, not part of this port.
- **Conflicting writes.** Typing wins over disk, as before: an agent's write during a pending save is overwritten by the save. Surfacing that (the old "changed elsewhere" warning) is a later port.
