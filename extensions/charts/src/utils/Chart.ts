import type { Chart, Line, LineEnd, Shape, ShapeKind, ShapeStyle } from '@/types/Chart'
import { GRID } from '@canvas/Model'
import { isRecord, messageOf } from '@/utils/Records'

export const EMPTY_CHART: Chart = { version: 1, shapes: [], lines: [] }

const SIZE_OF_KIND: Record<ShapeKind, { width: number; height: number }> = {
  process: { width: 160, height: 80 },
  terminator: { width: 160, height: 64 },
  decision: { width: 160, height: 96 },
  data: { width: 160, height: 80 },
  database: { width: 128, height: 96 },
  document: { width: 160, height: 96 },
  text: { width: 160, height: 48 },
  note: { width: 160, height: 160 },
}

const SIDES = ['top', 'right', 'bottom', 'left']
const LINE_KINDS = ['orthogonal', 'straight', 'curved']
const ARROWS = ['none', 'end', 'both']

const isOneOf = (value: unknown, allowed: readonly string[]) => typeof value === 'string' && allowed.includes(value)

function assertShape(shape: unknown, index: number) {
  const fault = shapeFaultOf(shape)
  if (fault) throw new Error(`Shape ${index + 1} ${fault}.`)
}

function shapeFaultOf(shape: unknown): string | null {
  if (!isRecord(shape)) return 'is not an object'
  if (typeof shape.id !== 'string' || shape.id === '') return 'has no id'
  if (!isOneOf(shape.kind, Object.keys(SIZE_OF_KIND))) return `has the kind ${JSON.stringify(shape.kind)}, which charts do not draw`
  if (!['x', 'y', 'width', 'height'].every((field) => Number.isFinite(shape[field]))) return 'needs x, y, width and height as numbers'
  if (typeof shape.text !== 'string') return 'has no text'
  if (!isRecord(shape.style)) return 'has no style'
  return null
}

function assertLine(line: unknown, index: number) {
  const fault = lineFaultOf(line)
  if (fault) throw new Error(`Line ${index + 1} ${fault}.`)
}

function lineFaultOf(line: unknown): string | null {
  if (!isRecord(line)) return 'is not an object'
  if (typeof line.id !== 'string' || line.id === '') return 'has no id'
  for (const end of ['from', 'to'] as const) {
    const at = line[end]
    if (!isRecord(at) || typeof at.shape !== 'string' || !isOneOf(at.side, SIDES)) return `needs a ${end} with a shape and a side`
  }
  if (!isOneOf(line.kind, LINE_KINDS)) return `has the kind ${JSON.stringify(line.kind)}, which charts do not draw`
  if (!isOneOf(line.arrows, ARROWS)) return `has the arrows ${JSON.stringify(line.arrows)}, which must be none, end or both`
  if (typeof line.text !== 'string') return 'has no text'
  if (!isRecord(line.style)) return 'has no style'
  return null
}

export function parseChart(text: string): Chart {
  if (text.trim() === '') return structuredClone(EMPTY_CHART)
  let parsed: unknown
  try {
    parsed = JSON.parse(text)
  } catch (error) {
    throw new Error(`This chart is not valid JSON: ${messageOf(error)}`)
  }
  if (!isRecord(parsed)) throw new Error('This chart is not a JSON object.')
  if (parsed.version !== 1) throw new Error(`This chart is version ${String(parsed.version)}; only version 1 opens.`)
  if (!Array.isArray(parsed.shapes) || !Array.isArray(parsed.lines)) throw new Error('This chart has no list of shapes or of lines.')
  parsed.shapes.forEach((shape, index) => assertShape(shape, index))
  parsed.lines.forEach((line, index) => assertLine(line, index))
  const chart = parsed as unknown as Chart
  const ids = new Set(chart.shapes.map((shape) => shape.id))
  const loose = chart.lines.find((line) => !ids.has(line.from.shape) || !ids.has(line.to.shape))
  if (loose) throw new Error(`The line "${loose.id}" joins a shape that is not there.`)
  return chart
}

const orderedStyle = (style: ShapeStyle): ShapeStyle => ({ fill: style.fill, stroke: style.stroke, dashed: style.dashed, textSize: style.textSize })

const orderedEnd = (end: LineEnd): LineEnd => ({ shape: end.shape, side: end.side })

const orderedShape = (shape: Shape): Shape => ({
  id: shape.id,
  kind: shape.kind,
  x: shape.x,
  y: shape.y,
  width: shape.width,
  height: shape.height,
  text: shape.text,
  style: orderedStyle(shape.style),
})

const orderedLine = (line: Line): Line => ({
  id: line.id,
  from: orderedEnd(line.from),
  to: orderedEnd(line.to),
  kind: line.kind,
  arrows: line.arrows,
  text: line.text,
  style: orderedStyle(line.style),
})

// Two-space JSON in the field order of types/Chart.ts, with a trailing newline, so a chart diffs line by line.
export function serializeChart(chart: Chart): string {
  return `${JSON.stringify({ version: chart.version, shapes: chart.shapes.map(orderedShape), lines: chart.lines.map(orderedLine) }, null, 2)}\n`
}

export const newId = () => crypto.randomUUID().replaceAll('-', '').slice(0, 8)

export const snap = (value: number) => Math.round(value / GRID) * GRID

const byId = <Item extends { id: string }>(items: Item[]) => new Map(items.map((item) => [item.id, item]))

export function insertShape(chart: Chart, kind: ShapeKind, at: { x: number; y: number }): Chart {
  const { width, height } = SIZE_OF_KIND[kind]
  const shape: Shape = { id: newId(), kind, x: snap(at.x - width / 2), y: snap(at.y - height / 2), width, height, text: '', style: {} }
  return { ...chart, shapes: [...chart.shapes, shape] }
}

export function updateShapes(chart: Chart, changed: Shape[]): Chart {
  const changedById = byId(changed)
  return { ...chart, shapes: chart.shapes.map((shape) => changedById.get(shape.id) ?? shape) }
}

// Also drops every line that touched a removed shape.
export function removeShapes(chart: Chart, ids: string[]): Chart {
  const removed = new Set(ids)
  return {
    ...chart,
    shapes: chart.shapes.filter((shape) => !removed.has(shape.id)),
    lines: chart.lines.filter((line) => !removed.has(line.from.shape) && !removed.has(line.to.shape)),
  }
}

export function insertLine(chart: Chart, line: Omit<Line, 'id'>): Chart {
  return { ...chart, lines: [...chart.lines, { id: newId(), ...line }] }
}

export function updateLines(chart: Chart, changed: Line[]): Chart {
  const changedById = byId(changed)
  return { ...chart, lines: chart.lines.map((line) => changedById.get(line.id) ?? line) }
}

export function removeLines(chart: Chart, ids: string[]): Chart {
  const removed = new Set(ids)
  return { ...chart, lines: chart.lines.filter((line) => !removed.has(line.id)) }
}

function partitionShapes(chart: Chart, ids: string[]) {
  const moving = new Set(ids)
  return {
    moved: chart.shapes.filter((shape) => moving.has(shape.id)),
    kept: chart.shapes.filter((shape) => !moving.has(shape.id)),
  }
}

export function bringToFront(chart: Chart, ids: string[]): Chart {
  const { moved, kept } = partitionShapes(chart, ids)
  return { ...chart, shapes: [...kept, ...moved] }
}

export function sendToBack(chart: Chart, ids: string[]): Chart {
  const { moved, kept } = partitionShapes(chart, ids)
  return { ...chart, shapes: [...moved, ...kept] }
}
