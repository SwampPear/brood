# Frontend

Read [README.md](README.md) first.

- `npm run typecheck`, `npm test` and `npm run fmt:check` are the checks.
- Tests go in `tests/`, mirroring the path of what they test under `src/`.
- Hooks go in `src/hooks/<domain>/`, one per file named for the hook (`core/useTimeout.ts` holds `useTimeout`), even when only one feature uses them. The domains mirror `src/components/`: `core/` for hooks any feature can use, then one folder per feature, and `workspace/` for app state. App state follows the same split: the hook that builds it and the hook that reads it live in `src/hooks/workspace/`, and the provider that shares it is a component in `src/components/workspace/`.
- `src/hooks/` holds hooks only: pure rules a hook applies go in `src/utils/` (the tree's move rules are in `src/utils/explorer/Moves.ts`), and a hook takes plain values and callbacks rather than importing a component's types.
- `src/components/core/` is the design system, grouped by kind: `dialog/` (Modal, Confirm, NamePrompt), `form/` (Button, Caption and Hint, EditableTitle, FormColumn, NameField, Switch, TextArea), `icon/` (Icon, Avatar), `menu/` (Menu, ContextMenu, Select) and `surface/` (the Panel and Row classes, and IconButton). A new core piece goes in the group it is a kind of; add a group only when none fits.
- `src/utils/` holds code with no React, one file per subject named for what it works on, in the same domain folders as `src/hooks/`: `core/` for what any feature can use (`Path.ts`, `Cx.ts`, `Stored.ts` for `localStorage`, the themes and opal hues in `Themes.ts`), then one folder per feature (`explorer/Tree.ts`, `explorer/Moves.ts`). A file goes in the folder of the feature whose rules it holds, even when other features import it; `core/` holds what belongs to no feature.
- `src/types/` holds shapes only, one file per subject: interfaces, unions, and the constants of a wire format (`PROJECT_ROOT`, the terminal close codes). A function that works on a shape goes in `src/utils/` (the root and ref helpers are in `src/utils/doc/Roots.ts`).
- A resizable panel takes its sizes from `src/utils/core/PanelSizes.ts` (initial, minimum, maximum, and what the main content keeps beside it) and its handle from `ResizeHandle` in `core/surface/`.
- `src/api/` is the one place that talks to the backend: `BroodApi.ts` holds a function per route, and `refusalOf` turns a 400, 404 or 409 into the server's own words as a `Refusal`.

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->
