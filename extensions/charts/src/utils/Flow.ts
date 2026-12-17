import type { Edge, Node } from '@xyflow/react'
import type { Chart, Line, Shape } from '@/types/Chart'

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

const nameOf = (shapes: Shape[], id: string) => shapes.find((shape) => shape.id === id)?.text.trim() || id

const edgeOf = (shapes: Shape[], line: Line, selected: Set<string>): LineFlowEdge => ({
  id: line.id,
  type: 'line',
  source: line.from.shape,
  target: line.to.shape,
  sourceHandle: line.from.side,
  targetHandle: line.to.side,
  data: { line },
  ariaLabel: `Line from ${nameOf(shapes, line.from.shape)} to ${nameOf(shapes, line.to.shape)}`,
  selected: selected.has(line.id),
})

export function toFlow(chart: Chart, selected: Set<string>): { nodes: ShapeFlowNode[]; edges: LineFlowEdge[] } {
  return {
    nodes: chart.shapes.map((shape) => nodeOf(shape, selected)),
    edges: chart.lines.map((line) => edgeOf(chart.shapes, line, selected)),
  }
}
