# charts

The extension that shows a `.chart` file as a diagram to draw on, in place of brood's editor: shapes from a library, lines between them, and a style bar, in the manner of Lucidchart's core editor. It ships with brood; [`../README.md`](../README.md) says what an extension is and what `brood` offers one.

It has a build: React and React Flow (`@xyflow/react`) are bundled by esbuild into `../dist/charts/`, the folder brood reads. Nothing in `../dist` is committed. The canvas under a chart is brood's own, `frontend/src/canvas`, which automations are drawn on too: selecting, moving, joining, the add button, the keys and undo are changed there, for both. A chart adds its shapes and lines, its style bar and its format. `@canvas/` names that folder, and the build gives it this package's React and React Flow.

## Running it

```sh
npm install
npm run build       # into ../dist/charts
npm run typecheck
npm test
npm run fmt:check
```

Its end-to-end tests are `tests/extensions/charts.e2e.ts`.

## Settings

Declared in `brood.json`. A chart takes the defaults until brood's settings can change them.

| Setting          | Default | Does                                                                      |
| ---------------- | ------- | ------------------------------------------------------------------------- |
| Show the grid    | on      | Dots behind the chart, one grid step apart                                |
| Snap to the grid | on      | A shape being moved lands on a grid step                                  |
| Alignment guides | on      | Lines show when a moved shape lines up with another, and it snaps to them |

## Layout

```
brood.json        The manifest: the file permission, and index.html as the page for .chart
index.html        The page, which loads the built main.js and main.css
build.mjs         The build: the page's bundle as modules
src/main.tsx      Reads the file and the theme from brood, and hands back each change
src/chart.css     The page, the shapes and lines, and the style bar
src/components/   The chart, a shape and its outline, a line, the shapes the add button offers, and the style bar
src/utils/        The chart format, what the canvas asks of it, React Flow's nodes and edges, the clipboard, and brood's SDK typed
src/types/        The shapes of a chart and of the theme
tests/            Unit tests, mirroring src/
```

## The `.chart` format

A chart is JSON, version 1, written with two-space indents, fields in a fixed order and a trailing newline, so it diffs line by line. Shapes are listed back to front. A line joins a side of one shape to a side of another. Styles name colour slots, never hex values, so a chart follows light and dark: the `opal-*` hues, and `ink` and `sand-*`, which `src/chart.css` takes from brood's theme. An empty file opens as an empty chart and stays empty on disk until something is drawn.

```json
{
  "version": 1,
  "shapes": [
    { "id": "a1b2c3d4", "kind": "terminator", "x": 0, "y": 0, "width": 160, "height": 64, "text": "Start", "style": {} },
    { "id": "e5f6a7b8", "kind": "decision", "x": 0, "y": 128, "width": 160, "height": 96, "text": "Ready?", "style": { "fill": "opal-violet" } }
  ],
  "lines": [
    {
      "id": "c9d0e1f2",
      "from": { "shape": "a1b2c3d4", "side": "bottom" },
      "to": { "shape": "e5f6a7b8", "side": "top" },
      "kind": "orthogonal",
      "arrows": "end",
      "text": "",
      "style": {}
    }
  ]
}
```

- `kind`: `process`, `terminator`, `decision`, `data`, `database`, `document`, `text` or `note`.
- `side`: `top`, `right`, `bottom` or `left`.
- A line's `kind`: `orthogonal`, `straight` or `curved`. Its `arrows`: `none`, `end` or `both`.
- `style`: `fill` and `stroke` name a colour slot, `dashed` is a boolean, `textSize` a number. Each may be left out.

A file that is not valid JSON, is another version, or has a line to a shape that is not there opens as its error and is never written over.

## What it copies from Lucidchart

- A floating "+" button at the top left whose menu holds the shapes: pick one to drop it in the middle of the view, or drag it to where it goes.
- A dot grid that shapes snap to. The wheel pans, a pinch or ctrl+wheel zooms, and space+drag pans. The view fits the chart when it opens.
- Click, shift+click, a marquee on empty canvas, or cmd+A to select. Drag to move, with alignment guides; the arrow keys nudge one grid step, ten with shift.
- Eight handles to resize, with shift keeping the ratio.
- A handle on each side to draw a line from. Dropping on a shape's body takes its nearest side.
- Double-click a shape or line to edit its text, or start typing with one shape selected. Escape ends.
- A style bar for fill and line colour, solid or dashed, text size, line kind and arrowheads.
- Copy, cut, paste, duplicate, delete, undo, redo, bring to front and send to back, with their usual keys. The clipboard lives in the page, since the sandbox cannot reach the system's.

Pages, layers, containers, groups, rotation, waypoints, images, export and comments are not there yet.
