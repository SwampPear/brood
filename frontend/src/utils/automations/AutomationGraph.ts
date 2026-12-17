import type { Point } from '@/canvas/Model'
import type { AutomationNode } from '@/types/Automation'

// Whole steps of the canvas's grid, as are the gaps, so a node laid out is on it.
export const NODE_WIDTH = 240
export const NODE_HEIGHT = 80
const COLUMN_GAP = 80
const ROW_GAP = 48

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

// Whether one node comes after another, directly or through others.
function comesAfter(nodes: AutomationNode[], later: string, earlier: string): boolean {
  const seen = new Set<string>()
  const pending = [later]
  for (let name = pending.pop(); name !== undefined; name = pending.pop()) {
    const before = nodes.find((node) => node.name === name)?.after ?? []
    if (before.includes(earlier)) return true
    pending.push(...before.filter((one) => !seen.has(one)))
    before.forEach((one) => seen.add(one))
  }
  return false
}

const followerOf = (nodes: AutomationNode[], name: string) => nodes.find((node) => node.after.includes(name))

// Why one node cannot come after another, or null when it can. These are the daemon's rules, so what is drawn can run: only a step whose agent is one of the decisions goes on to more than one.
export function linkRefusalOf(nodes: AutomationNode[], decisions: string[], from: string, to: string): string | null {
  const target = nodes.find((node) => node.name === to)
  if (target?.trigger) return 'A trigger starts an automation, so nothing comes before it.'
  if (from === to || comesAfter(nodes, from, to)) return `${to} would come after itself.`
  if (nodes.some((node) => node.name === from && node.agent !== null && decisions.includes(node.agent))) return null
  const follower = followerOf(nodes, from)
  return follower && follower.name !== to
    ? `${from} goes on to ${follower.name} already, and only a step that runs a decision goes on to more than one node.`
    : null
}

export function nameRefusalOf(nodes: AutomationNode[], current: string, name: string): string | null {
  if (name === '' || /[,\n]/.test(name)) return "A node's name is not empty and has no comma."
  return name !== current && nodes.some((node) => node.name === name) ? `Another node is named ${name}.` : null
}

export function unusedNodeName(nodes: AutomationNode[], base: string): string {
  const taken = new Set(nodes.map((node) => node.name))
  let name = base
  for (let n = 2; taken.has(name); n++) name = `${base} ${n}`
  return name
}
