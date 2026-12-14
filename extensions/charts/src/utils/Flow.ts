import type { Edge, EdgeChange, Node, NodeChange } from '@xyflow/react'
import type { Chart, Line, Shape, Side } from '@/types/Chart'
import { removeLines, removeShapes } from '@/utils/Chart'

export type ShapeFlowNode = Node<{ shape: Shape }, 'shape'>
export type LineFlowEdge = Edge<{ line: Line }, 'line'>

// `measured` is set because React Flow drops a node's handle bounds when a node handed to it has none, and a line cannot find the handles it joins without them.
const nodeOf = (shape: Shape, selected: Set<string>): ShapeFlowNode => ({
  id: shape.id,
  type: 'shape',
  position: { x: shape.x, y: shape.y },
  width: shape.width,
  height: shape.height,
  measured: { width: shape.width, height: shape.height },
  data: { shape },
  selected: selected.has(shape.id),
})

const edgeOf = (line: Line, selected: Set<string>): LineFlowEdge => ({
  id: line.id,
  type: 'line',
  source: line.from.shape,
  target: line.to.shape,
  sourceHandle: line.from.side,
  targetHandle: line.to.side,
  data: { line },
  selected: selected.has(line.id),
})

export function toFlow(chart: Chart, selected: Set<string>): { nodes: ShapeFlowNode[]; edges: LineFlowEdge[] } {
  return {
    nodes: chart.shapes.map((shape) => nodeOf(shape, selected)),
    edges: chart.lines.map((line) => edgeOf(line, selected)),
  }
}

const withShape = (chart: Chart, id: string, change: Partial<Shape>): Chart => ({
  ...chart,
  shapes: chart.shapes.map((shape) => (shape.id === id ? { ...shape, ...change } : shape)),
})

function withNodeChange(chart: Chart, change: NodeChange<ShapeFlowNode>): Chart {
  if (change.type === 'position' && change.position) return withShape(chart, change.id, { x: change.position.x, y: change.position.y })
  if (change.type === 'dimensions' && change.dimensions && change.resizing)
    return withShape(chart, change.id, { width: change.dimensions.width, height: change.dimensions.height })
  if (change.type === 'remove') return removeShapes(chart, [change.id])
  return chart
}

// Positions and sizes from a drag or resize; selection is kept apart from the chart, since it is not saved.
export function withNodeChanges(chart: Chart, changes: NodeChange<ShapeFlowNode>[]): Chart {
  return changes.reduce(withNodeChange, chart)
}

export function withEdgeChanges(chart: Chart, changes: EdgeChange<LineFlowEdge>[]): Chart {
  const removed = changes.filter((change) => change.type === 'remove').map((change) => change.id)
  return removed.length === 0 ? chart : removeLines(chart, removed)
}

// The side nearest the point where a line was dropped onto a shape's body.
export function nearestSide(shape: Shape, point: { x: number; y: number }): Side {
  const centreX = shape.x + shape.width / 2
  const centreY = shape.y + shape.height / 2
  const midpoints: [Side, number, number][] = [
    ['top', centreX, shape.y],
    ['right', shape.x + shape.width, centreY],
    ['bottom', centreX, shape.y + shape.height],
    ['left', shape.x, centreY],
  ]
  const distanceTo = ([, x, y]: [Side, number, number]) => Math.hypot(x - point.x, y - point.y)
  return midpoints.reduce((nearest, midpoint) => (distanceTo(midpoint) < distanceTo(nearest) ? midpoint : nearest))[0]
}
