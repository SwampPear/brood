import type { Chart } from '@/types/Chart'
import { newId } from '@/utils/Chart'

export type Copied = Pick<Chart, 'shapes' | 'lines'>

// Copies the shapes, and only the lines whose two ends are both among them.
export function copyOf(chart: Chart, ids: string[]): Copied {
  const copying = new Set(ids)
  return structuredClone({
    shapes: chart.shapes.filter((shape) => copying.has(shape.id)),
    lines: chart.lines.filter((line) => copying.has(line.from.shape) && copying.has(line.to.shape)),
  })
}

// Fresh ids, offset by one grid step per paste.
export function pasted(chart: Chart, copied: Copied, offset: number): { chart: Chart; ids: string[] } {
  const freshIdOf = new Map(copied.shapes.map((shape) => [shape.id, newId()]))
  const freshId = (id: string) => {
    const fresh = freshIdOf.get(id)
    if (!fresh) throw new Error(`A copied line joins the shape "${id}", which was not copied.`)
    return fresh
  }
  const shapes = copied.shapes.map((shape) => ({ ...structuredClone(shape), id: freshId(shape.id), x: shape.x + offset, y: shape.y + offset }))
  const lines = copied.lines.map((line) => ({
    ...structuredClone(line),
    id: newId(),
    from: { ...line.from, shape: freshId(line.from.shape) },
    to: { ...line.to, shape: freshId(line.to.shape) },
  }))
  return { chart: { ...chart, shapes: [...chart.shapes, ...shapes], lines: [...chart.lines, ...lines] }, ids: shapes.map((shape) => shape.id) }
}
