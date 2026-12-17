import type { AutomationNode, AutomationNodeKind } from '@/types/Automation'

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

// Each node's column is the longest chain of nodes before it, so every link runs left to right. A loop in a draft not yet saved is cut where it closes.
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

// Whether one node comes after another, directly or through others.
export function comesAfter(nodes: AutomationNode[], later: string, earlier: string): boolean {
  const byName = new Map(nodes.map((node) => [node.name, node]))
  const seen = new Set<string>()
  const pending = [...(byName.get(later)?.after ?? [])]
  while (pending.length > 0) {
    const name = pending.pop() as string
    if (name === earlier) return true
    if (seen.has(name)) continue
    seen.add(name)
    pending.push(...(byName.get(name)?.after ?? []))
  }
  return false
}

// Whether a node is a step whose agent is a decision, given the names of the project's decision agents.
export const isDecisionStep = (node: AutomationNode, decisionAgents: string[]): boolean =>
  node.agent !== undefined && decisionAgents.includes(node.agent)

// Whether another node may come after the one named: a decision step goes on to any number, and any other node to one.
export const takesAnotherFollower = (nodes: AutomationNode[], name: string, decisionAgents: string[]): boolean =>
  nodes.some((node) => node.name === name && isDecisionStep(node, decisionAgents)) || !nodes.some((node) => node.after.includes(name))

// Why a link from one node to another cannot be drawn, or null when it can: a trigger comes after nothing, no node may come after itself, even through others, and only a step that runs a decision agent goes on to more than one node.
export function linkRefusalOf(nodes: AutomationNode[], from: string, to: string, decisionAgents: string[]): string | null {
  const target = nodes.find((node) => node.name === to)
  if (!target) return `There is no node named ${to}.`
  if (target.trigger) return 'A trigger starts an automation, so nothing comes before it.'
  if (from === to || comesAfter(nodes, from, to)) return `${to} would come after itself.`
  if (!target.after.includes(from) && !takesAnotherFollower(nodes, from, decisionAgents))
    return `Only a step that runs a decision agent goes on to more than one node: put one after ${from}.`
  return null
}

export function nameRefusalOf(nodes: AutomationNode[], current: string, name: string): string | null {
  if (name.trim() === '' || name.includes(',')) return 'Name it with no comma.'
  if (name !== current && nodes.some((node) => node.name === name)) return `${name} is taken.`
  return null
}

export const withLink = (nodes: AutomationNode[], from: string, to: string): AutomationNode[] =>
  nodes.map((node) => (node.name === to && !node.after.includes(from) ? { ...node, after: [...node.after, from] } : node))

export const withoutLink = (nodes: AutomationNode[], from: string, to: string): AutomationNode[] =>
  nodes.map((node) => (node.name === to ? { ...node, after: node.after.filter((after) => after !== from) } : node))

export const withoutNode = (nodes: AutomationNode[], name: string): AutomationNode[] =>
  nodes.filter((node) => node.name !== name).map((node) => ({ ...node, after: node.after.filter((after) => after !== name) }))

// A renamed node's links follow it.
export const withNodeRenamed = (nodes: AutomationNode[], from: string, to: string): AutomationNode[] =>
  nodes.map((node) => ({
    ...node,
    name: node.name === from ? to : node.name,
    after: node.after.map((after) => (after === from ? to : after)),
  }))

export function unusedNodeName(nodes: AutomationNode[], base: string): string {
  const taken = new Set(nodes.map((node) => node.name))
  let name = base
  for (let n = 2; taken.has(name); n++) name = `${base} ${n}`
  return name
}

export const nodeKindOf = (node: AutomationNode): AutomationNodeKind | null => (node.trigger ? 'trigger' : node.agent !== undefined ? 'agent' : null)
