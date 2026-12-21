import type { CanvasModel } from '@canvas/Model'
import type { Chart, ShapeKind } from '@/types/Chart'
import { insertLine, insertShape, removeLines, removeShapes, updateLines, updateShapes } from '@/utils/Chart'
import { type Copied, copyOf, pasted } from '@/utils/Clipboard'

const withTextIn = <Item extends { id: string; text: string }>(items: Item[], id: string, text: string) =>
  items.filter((item) => item.id === id && item.text !== text).map((item) => ({ ...item, text }))

// A chart as the canvas changes it: its shapes are the boxes, and its lines the links.
export const CHART_MODEL: CanvasModel<Chart, Copied> = {
  boxesOf: (chart) => chart.shapes,
  linkIdsOf: (chart) => chart.lines.map((line) => line.id),
  withMoves: (chart, moves) => {
    const moveOf = new Map(moves.map((move) => [move.id, move]))
    return updateShapes(
      chart,
      chart.shapes.filter((shape) => moveOf.has(shape.id)).map((shape) => ({ ...shape, ...moveOf.get(shape.id) })),
    )
  },
  withInserted: (chart, { kind, at }) => {
    const document = insertShape(chart, kind as ShapeKind, at)
    return { document, selected: [document.shapes[document.shapes.length - 1].id] }
  },
  withLink: (chart, from, to) => {
    const document = insertLine(chart, {
      from: { shape: from.id, side: from.side },
      to: { shape: to.id, side: to.side },
      kind: 'orthogonal',
      arrows: 'end',
      text: '',
      style: {},
    })
    return { document, selected: [document.lines[document.lines.length - 1].id] }
  },
  withText: (chart, id, text) => ({
    document: updateLines(updateShapes(chart, withTextIn(chart.shapes, id, text)), withTextIn(chart.lines, id, text)),
    selected: [id],
  }),
  without: (chart, ids) => removeLines(removeShapes(chart, ids), ids),
  copyOf,
  withPasted: (chart, copied, offset) => {
    const { chart: document, ids } = pasted(chart, copied, offset)
    return { document, selected: ids }
  },
}
