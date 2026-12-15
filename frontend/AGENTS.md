# Frontend

Read [README.md](README.md) first.

- `npm run typecheck`, `npm test` and `npm run fmt:check` are the checks.
- Tests go in `tests/`, mirroring the path of what they test under `src/`.
- Hooks go in `src/hooks/<domain>/`, one per file named for the hook (`core/usePersistedState.ts` holds `usePersistedState`), even when only one feature uses them. The domains mirror `src/components/`: `core/` for hooks any feature can use, then one folder per feature. A hook takes plain values and callbacks rather than importing a component's types.
- `src/hooks/` holds hooks only: pure rules a hook applies go in `src/utils/`.
- `src/components/` holds one folder per feature, and the pieces any feature can use sit in `core/` (Container, Row, Menu, ContextMenu, OptionsMenu, IconButton), `dialog/`, `form/` and `icon/`. A new shared piece goes in the folder it is a kind of; add a folder only when none fits.
- `src/utils/` holds code with no React, one file per subject named for what it works on, in the same domain folders as `src/hooks/`: `core/` for what any feature can use (`Path.ts`, `Stored.ts` for `localStorage`, `Log.ts`), then one folder per feature (`explorer/Rows.ts`, `doc/DocSync.ts`). A file goes in the folder of the feature whose rules it holds, even when other features import it; `core/` holds what belongs to no feature.
- `src/canvas/` is what every diagram is drawn on, in the site and in `extensions/charts`, which bundles it. So it stands alone: it imports nothing from the rest of `src/`, by relative paths only, and is styled in `canvas.css` rather than Tailwind. What is particular to one kind of diagram goes in its `CanvasModel` and its nodes, outside the folder.
- `src/types/` holds shapes only, one file per subject: interfaces, unions, and the constants of a wire format. A function that works on a shape goes in `src/utils/`.
- `src/utils/core/Api.ts` is the one place that talks to the daemon: `getJson`, `postJson`, `putJson` and `deleteJson`, and a refusal the daemon words comes back as an error whose message is shown as is (`messageOf` in `Errors.ts`).

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->
