# Lessons

Reusable lessons learned from past changes live here. When a rule disagrees with the codebase or a change teaches something reusable, log it here with the lesson and the change that taught it.

- **A React Flow node built afresh on each render carries `measured`.** React Flow keeps a node's handle bounds only when the node handed to it has `measured`, so a controlled diagram that rebuilds its nodes from its own state, as `extensions/charts/src/utils/Flow.ts` does, must set `measured: { width, height }` or no edge finds its handles and none is drawn. Taught by the charts extension.
- **A level SVG line is hidden to the browser.** A horizontal or vertical path has a box of no height or width, which a visibility assertion reads as hidden. An e2e test that checks a line is on show places its shapes so the line bends. Taught by `e2e/tests/charts/charts.e2e.ts`.
- **A form in an extension page never submits.** Brood frames a page with `sandbox="allow-scripts"` and no `allow-forms`, so the browser blocks the submission before the `submit` event fires and a handler on it never runs. An extension page acts on a button's `click`. Taught by the first settings page of the `extensions-settings` branch, which saved on `submit`.
