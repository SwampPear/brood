import { type CanvasModel, GRID, type LinkEnd, type Point } from '@/canvas/Model'
import type { Agent } from '@/types/Agent'
import type { AutomationNode, Trigger } from '@/types/Automation'
import { readNodes, readPlaces, withLink, withNodeRenamed, withNodes, withoutLink, withoutNodes, withPlaces } from './AutomationFile'
import { layoutOf, linkRefusalOf, nameRefusalOf, NODE_HEIGHT, NODE_WIDTH, unusedNodeName } from './AutomationGraph'

interface PlacedNode {
  node: AutomationNode
  at: Point
}

export const TRIGGER_OF_KIND: Record<string, Trigger> = {
  every: { kind: 'every', every: '1h' },
  manual: { kind: 'manual' },
  input: { kind: 'input' },
  pull_request: { kind: 'github', on: 'pull_request', repo: '' },
  issue: { kind: 'github', on: 'issue', repo: '' },
}

const linkId = (from: string, to: string) => JSON.stringify([from, to])

const snapped = (value: number) => Math.round(value / GRID) * GRID

const nodesOf = (text: string) => readNodes(text) ?? []

// The links between nodes that are there.
export function linksOf(nodes: AutomationNode[]): { id: string; from: string; to: string }[] {
  const names = new Set(nodes.map((node) => node.name))
  return nodes.flatMap((node) => node.after.filter((from) => names.has(from)).map((from) => ({ id: linkId(from, node.name), from, to: node.name })))
}

// Each node where it was moved to, or else where its links put it.
export function placedNodesOf(text: string): PlacedNode[] {
  const nodes = nodesOf(text)
  const places = { ...layoutOf(nodes), ...readPlaces(text) }
  return nodes.map((node) => ({ node, at: places[node.name] }))
}

// A link drawn from a node's left side leads into that node.
const inOrder = (from: LinkEnd, to: LinkEnd) => (from.side === 'left' ? [to.id, from.id] : [from.id, to.id])

// What a node added from the menu is, by the kind picked there.
function newNodeOf(kind: string, newAgent: string, newAutomation: string): Omit<AutomationNode, 'name' | 'after'> {
  const none = { trigger: null, agent: null, automation: null, output: false }
  const trigger = TRIGGER_OF_KIND[kind]
  if (trigger) return { ...none, trigger }
  if (kind === 'output') return { ...none, output: true }
  if (kind === 'automation') return { ...none, automation: newAutomation }
  return { ...none, agent: newAgent }
}

// An automation's file as the canvas changes it: its nodes are the boxes, known by their names, and what each comes after the links. A step added runs the first agent that is no decision, when there is one, or the first automation that runs as a step.
export function automationModel(agents: Pick<Agent, 'name' | 'isDecision'>[], automations: string[] = []): CanvasModel<string, PlacedNode[]> {
  const newAgent = (agents.find((agent) => !agent.isDecision) ?? agents[0])?.name ?? ''
  const decisions = agents.filter((agent) => agent.isDecision).map((agent) => agent.name)
  return {
    boxesOf: (text) => placedNodesOf(text).map(({ node, at }) => ({ id: node.name, ...at, width: NODE_WIDTH, height: NODE_HEIGHT })),
    linkIdsOf: (text) => linksOf(nodesOf(text)).map((link) => link.id),
    withMoves: (text, moves) => {
      const moved = moves.flatMap(({ id, x, y }) => (x === undefined || y === undefined ? [] : [[id, { x, y }]]))
      return withPlaces(text, { ...readPlaces(text), ...Object.fromEntries(moved) })
    },
    // A step picked from the menu comes after the node selected when it can, so a chain is built by adding one after another.
    withInserted: (text, { kind, at, dropped, selected }) => {
      const nodes = nodesOf(text)
      const made = newNodeOf(kind, newAgent, automations[0] ?? '')
      const name = unusedNodeName(nodes, made.trigger ? 'trigger' : made.output ? 'output' : 'step')
      const node = { name, after: [], ...made }
      const follows = made.trigger === null && !dropped && selected !== null && linkRefusalOf([...nodes, node], decisions, selected, name) === null
      const added = withNodes(text, [{ ...node, after: follows ? [selected] : [] }])
      const place = { x: snapped(at.x - NODE_WIDTH / 2), y: snapped(at.y - NODE_HEIGHT / 2) }
      return { document: dropped ? withPlaces(added, { ...readPlaces(added), [name]: place }) : added, selected: [name] }
    },
    withLink: (text, from, to) => {
      const [before, after] = inOrder(from, to)
      const nodes = nodesOf(text)
      const refusal = linkRefusalOf(nodes, decisions, before, after)
      if (refusal) throw new Error(refusal)
      const isThere = nodes.some((node) => node.name === after && node.after.includes(before))
      return { document: isThere ? text : withLink(text, before, after), selected: [linkId(before, after)] }
    },
    withText: (text, id, typed) => {
      const name = typed.trim()
      const nodes = nodesOf(text)
      if (!nodes.some((node) => node.name === id)) return { document: text, selected: [id] }
      const refusal = nameRefusalOf(nodes, id, name)
      if (refusal) throw new Error(refusal)
      return { document: name === id ? text : withNodeRenamed(text, id, name), selected: [name] }
    },
    without: (text, ids) => {
      const going = new Set(ids)
      const links = linksOf(nodesOf(text)).filter((link) => going.has(link.id))
      return withoutNodes(
        links.reduce((now, { from, to }) => withoutLink(now, from, to), text),
        ids,
      )
    },
    copyOf: (text, ids) => placedNodesOf(text).filter(({ node }) => ids.includes(node.name)),
    // Copies take names not taken, and keep only the links among them.
    withPasted: (text, copied, offset) => {
      const nodes = nodesOf(text)
      const names = new Map<string, string>()
      for (const { node } of copied) {
        const name = unusedNodeName(nodes, node.name)
        names.set(node.name, name)
        nodes.push({ ...node, name })
      }
      const nameOf = (name: string) => names.get(name) ?? name
      const added = copied.map(({ node }) => ({ ...node, name: nameOf(node.name), after: node.after.filter((one) => names.has(one)).map(nameOf) }))
      const places = Object.fromEntries(copied.map(({ node, at }) => [nameOf(node.name), { x: at.x + offset, y: at.y + offset }]))
      const pasted = withNodes(text, added)
      return { document: withPlaces(pasted, { ...readPlaces(pasted), ...places }), selected: added.map((node) => node.name) }
    },
  }
}
