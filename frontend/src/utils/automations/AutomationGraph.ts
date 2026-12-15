import type { AutomationNode } from '@/types/Automation'

export interface Point {
  x: number
  y: number
}

export interface Bounds {
  x: number
  y: number
  width: number
  height: number
}

export const NODE_WIDTH = 248
export const NODE_HEIGHT = 72
const COLUMN_GAP = 80
const ROW_GAP = 32

// Each node's column is the longest chain of nodes before it, so every link runs left to right. A loop is cut where it closes, since a file can hold one.
function layersOf(nodes: AutomationNode[]): Map<string, number> {
  const byName = new Map(nodes.map((node) => [node.name, node]))
  const layers = new Map<string, number>()
  const visiting = new Set<string>()
  const layerOf = (name: string): number => {
    const known = layers.get(name)
    if (known !== undefined) return known
    if (visiting.has(name)) return -1
    visiting.add(name)
    const before = (byName.get(name)?.after ?? []).filter((after) => byName.has(after))
    const layer = Math.max(-1, ...before.map(layerOf)) + 1
    visiting.delete(name)
    layers.set(name, layer)
    return layer
  }
  nodes.forEach((node) => layerOf(node.name))
  return layers
}

// Where each node is drawn: in columns by layer, in the file's order down each column, each column centred on the tallest.
export function layoutOf(nodes: AutomationNode[]): Record<string, Point> {
  const layers = layersOf(nodes)
  const columns: string[][] = []
  for (const node of nodes) {
    const layer = layers.get(node.name) ?? 0
    ;(columns[layer] ??= []).push(node.name)
  }
  const tallest = Math.max(0, ...columns.map((column) => column?.length ?? 0))
  const placed: Record<string, Point> = {}
  columns.forEach((column, layer) => {
    const offset = ((tallest - column.length) * (NODE_HEIGHT + ROW_GAP)) / 2
    column.forEach((name, row) => {
      placed[name] = { x: layer * (NODE_WIDTH + COLUMN_GAP), y: offset + row * (NODE_HEIGHT + ROW_GAP) }
    })
  })
  return placed
}

export function boundsOf(placed: Point[]): Bounds {
  if (placed.length === 0) return { x: 0, y: 0, width: NODE_WIDTH, height: NODE_HEIGHT }
  const xs = placed.map((point) => point.x)
  const ys = placed.map((point) => point.y)
  const x = Math.min(...xs)
  const y = Math.min(...ys)
  return { x, y, width: Math.max(...xs) + NODE_WIDTH - x, height: Math.max(...ys) + NODE_HEIGHT - y }
}
