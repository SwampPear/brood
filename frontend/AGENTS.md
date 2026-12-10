# Frontend

Read [README.md](README.md) first.

- `npm run typecheck`, `npm test` and `npm run fmt:check` are the checks.
- Tests go in `tests/`, mirroring the path of what they test under `src/`.
- Hooks go in `src/hooks/<domain>/`, one per file named for the hook (`core/useTimeout.ts` holds `useTimeout`), even when only one feature uses them. The domains mirror `src/components/`: `core/` for hooks any feature can use, then one folder per feature, and `workspace/` for app state. App state follows the same split: the hook that builds it and the hook that reads it live in `src/hooks/workspace/`, and the provider that shares it is a component in `src/components/workspace/`.
- `src/hooks/` holds hooks only: pure rules a hook applies go in `src/utils/` (the tree's move rules are in `src/utils/Moves.ts`), and a hook takes plain values and callbacks rather than importing a component's types.
- `src/components/core/` is the design system, grouped by kind: `dialog/` (Modal, Confirm, NamePrompt), `form/` (Button, EditableTitle, NameField, Switch, TextArea), `icon/` (Icon, Avatar), `menu/` (Menu, ContextMenu, Select) and `surface/` (the Panel and Row classes). A new core piece goes in the group it is a kind of; add a group only when none fits.
- `src/utils/` holds pure code with no React, one file per subject named for what it works on: helpers like `Path.ts` and `Cx.ts`, the tree operations and move rules (`Tree.ts`, `Moves.ts`), and constants like the opal hues (`Opal.ts`). Keep it flat until it grows past about a dozen files with clear feature-only members.
- A resizable panel takes its sizes from `src/utils/PanelSizes.ts` (initial, minimum, maximum, and what the main content keeps beside it) and its handle from `ResizeHandle` in `core/surface/`.
- `src/api/` is the one place that talks to the backend: `BroodApi.ts` holds a function per route, and `refusalOf` turns a 400, 404 or 409 into the server's own words as a `Refusal`.

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->
