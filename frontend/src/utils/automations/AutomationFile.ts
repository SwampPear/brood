import { isCollection, isMap, isPair, isScalar, type Pair, parse, parseDocument, type YAMLMap } from 'yaml'
import type { AutomationNode, Trigger } from '@/types/Automation'
import type { Point } from '@/canvas/Model'
import { splitFrontmatter, valueOf, withKey, withKeys } from '@/utils/file/Frontmatter'

// Reads an automation's file, and answers its text with one change made. A change writes over only the part it is about, so every other line and comment is kept.

interface Splice {
  from: number
  to: number
  text: string
}

const textOf = (value: unknown) => (typeof value === 'string' ? value : '')

function triggerOf(written: unknown): Trigger | null {
  if (written === 'manual') return { kind: 'manual' }
  if (written === 'input') return { kind: 'input' }
  const { every, github } = (written ?? {}) as { every?: unknown; github?: { on?: unknown; repo?: unknown } }
  if (every !== undefined) return { kind: 'every', every: textOf(every) }
  return github ? { kind: 'github', on: textOf(github.on), repo: textOf(github.repo) } : null
}

const rangeOf = (node: unknown) => (node as { range: [number, number, number] }).range
const keyOf = (pair: Pair) => String(isScalar(pair.key) ? pair.key.value : pair.key)

function spliced(text: string, splices: Splice[]): string {
  return [...splices]
    .sort((one, other) => other.from - one.from)
    .reduce((now, { from, to, text: put }) => now.slice(0, from) + put + now.slice(to), text)
}

// A word as YAML, in quotes when it would read as anything else. Some readers take a bare on or yes as true.
function written(word: string): string {
  const reads = () => {
    try {
      const [value, map] = parse(`[${word}, {${word}: 1}]`) as [unknown, object]
      return value === word && Object.keys(map)[0] === word
    } catch {
      return false
    }
  }
  return /^(y|n|yes|no|on|off)$|[[\]{}]/i.test(word) || !reads() ? JSON.stringify(word) : word
}

const listOf = (words: string[]) => `[${words.map(written).join(', ')}]`

function writtenTrigger(trigger: Trigger): string {
  if (trigger.kind === 'manual' || trigger.kind === 'input') return trigger.kind
  if (trigger.kind === 'every') return `{every: ${written(trigger.every)}}`
  return `{github: {"on": ${written(trigger.on)}, repo: ${written(trigger.repo)}}}`
}

function writtenNode({ after, trigger, agent, automation, output }: AutomationNode): string {
  const fields = [
    after.length > 0 && `after: ${listOf(after)}`,
    trigger !== null && `trigger: ${writtenTrigger(trigger)}`,
    agent !== null && `agent: ${written(agent)}`,
    automation !== null && `automation: ${written(automation)}`,
    output && 'output: true',
  ]
  return `{${fields.filter(Boolean).join(', ')}}`
}

const pairIn = (map: unknown, key: string) => (isMap(map) ? (map.items as Pair[]).find((pair) => keyOf(pair) === key) : undefined)

const nodesIn = (keys: string) => pairIn(parseDocument(keys).contents, 'nodes')

const lineStart = (keys: string, at: number) => keys.lastIndexOf('\n', at - 1) + 1

// The whole lines a pair is on, up to the next pair or the comments over it.
function linesOf(keys: string, pair: Pair): { from: number; to: number } {
  const end = rangeOf(pair.value ?? pair.key)[1]
  const next = keys.indexOf('\n', keys[end - 1] === '\n' ? end - 1 : end)
  return { from: lineStart(keys, rangeOf(pair.key)[0]), to: next === -1 ? keys.length : next + 1 }
}

// Writes a pair's value after its key, whatever lines the old one was on.
function overValue(keys: string, pair: Pair, value: string): Splice {
  const [, keyEnd] = rangeOf(pair.key)
  if (pair.value === null || pair.value === undefined) return { from: keyEnd, to: keyEnd, text: `: ${value}` }
  const [from, end] = rangeOf(pair.value)
  const isBelow = keys.slice(keyEnd, from).includes('\n')
  return { from: isBelow ? keyEnd : from, to: from + keys.slice(from, end).trimEnd().length, text: isBelow ? `: ${value}` : value }
}

function withField(keys: string, node: Pair, field: string, value: string): Splice {
  const there = pairIn(node.value, field)
  if (there) return overValue(keys, there, value)
  if (!isMap(node.value) || node.value.items.length === 0) return overValue(keys, node, `{${field}: ${value}}`)
  const [start] = rangeOf(node.value)
  if (node.value.flow) return { from: start + 1, to: start + 1, text: `${field}: ${value}, ` }
  return { from: start, to: start, text: `${field}: ${value}\n${' '.repeat(start - lineStart(keys, start))}` }
}

const edited = (text: string, edit: (keys: string) => string) => {
  const next = edit(splitFrontmatter(text).keys)
  return next === splitFrontmatter(text).keys ? text : withKeys(text, next)
}

// Makes changes to the nodes named that are in the file.
const editedNodes = (text: string, edit: (keys: string, nodes: Pair[]) => Splice[]) =>
  edited(text, (keys) => {
    const nodes = nodesIn(keys)?.value
    return isMap(nodes) ? spliced(keys, edit(keys, nodes.items as Pair[])) : keys
  })

const nodeOf = (name: string, value: unknown): AutomationNode => {
  const { after, trigger, agent, automation, output } = (value ?? {}) as Record<string, unknown>
  return {
    name,
    after: Array.isArray(after) ? after.map(String) : [],
    trigger: triggerOf(trigger),
    agent: typeof agent === 'string' ? agent : null,
    automation: typeof automation === 'string' ? automation : null,
    output: output === true,
  }
}

// An automation's nodes in its file's order, or null when the file does not read as nodes. A key written twice reads as the last, as the daemon reads it, but two nodes of one name do not read.
export function readNodes(text: string): AutomationNode[] | null {
  const read = parseDocument(splitFrontmatter(text).keys, { uniqueKeys: false })
  if (read.errors.length > 0) return null
  const nodes = read.get('nodes')
  if (nodes === undefined || nodes === null) return []
  if (!isMap(nodes)) return null
  const names = nodes.items.map(keyOf)
  if (new Set(names).size < names.length) return null
  return nodes.items.map((pair) => nodeOf(keyOf(pair), isMap(pair.value) ? pair.value.toJS(read) : null))
}

export const isActive = (text: string) => valueOf(splitFrontmatter(text).keys, 'active') === 'true'

export const withActive = (text: string, active: boolean) => withKeys(text, withKey(splitFrontmatter(text).keys, 'active', String(active)))

// Adds nodes on lines of their own after those there. Nodes all on one line are first given a line each.
export function withNodes(text: string, added: AutomationNode[]): string {
  if (added.length === 0) return text
  return edited(text, (keys) => {
    const nodes = nodesIn(keys)
    const map = nodes?.value as YAMLMap | null | undefined
    const linesFor = (some: AutomationNode[], indent: string) => some.map((node) => `${indent}${written(node.name)}: ${writtenNode(node)}\n`).join('')
    if (!nodes) return `${keys}nodes:\n${linesFor(added, '  ')}`
    if (isMap(map) && !map.flow && map.items.length > 0) {
      const last = linesOf(keys, map.items[map.items.length - 1] as Pair).to
      const first = rangeOf(map.items[0].key)[0]
      const put = linesFor(added, keys.slice(lineStart(keys, first), first))
      return spliced(keys, [{ from: last, to: last, text: keys[last - 1] === '\n' ? put : `\n${put}` }])
    }
    const there = readNodes(text) ?? []
    return spliced(keys, [{ ...linesOf(keys, nodes), text: `nodes:\n${linesFor([...there, ...added], '  ')}` }])
  })
}

export const withoutLink = (text: string, from: string, to: string) =>
  editedNodes(text, (keys, nodes) =>
    nodes.filter((node) => keyOf(node) === to).map((node) => withField(keys, node, 'after', listOf(afterOf(node).filter((after) => after !== from)))),
  )

export const withLink = (text: string, from: string, to: string) =>
  editedNodes(text, (keys, nodes) =>
    nodes.filter((node) => keyOf(node) === to).map((node) => withField(keys, node, 'after', listOf([...afterOf(node), from]))),
  )

export const withAgent = (text: string, name: string, agent: string) =>
  editedNodes(text, (keys, nodes) => nodes.filter((node) => keyOf(node) === name).map((node) => withField(keys, node, 'agent', written(agent))))

export const withAutomation = (text: string, name: string, automation: string) =>
  editedNodes(text, (keys, nodes) =>
    nodes.filter((node) => keyOf(node) === name).map((node) => withField(keys, node, 'automation', written(automation))),
  )

export const withTrigger = (text: string, name: string, trigger: Trigger) =>
  editedNodes(text, (keys, nodes) =>
    nodes.filter((node) => keyOf(node) === name).map((node) => withField(keys, node, 'trigger', writtenTrigger(trigger))),
  )

function afterOf(node: Pair): string[] {
  const after = pairIn(node.value, 'after')?.value
  return isCollection(after) ? after.items.map((one) => String(isScalar(one) ? one.value : isPair(one) ? one.key : one)) : []
}

// Removes nodes, their lines, and what the nodes after them waited for.
export function withoutNodes(text: string, names: string[]): string {
  const going = new Set(names)
  const nodes = readNodes(text) ?? []
  if (!nodes.some((node) => going.has(node.name))) return text
  const links = nodes
    .filter((node) => !going.has(node.name))
    .flatMap((node) => node.after.filter((from) => going.has(from)).map((from) => [from, node.name]))
  const unlinked = links.reduce((now, [from, to]) => withoutLink(now, from, to), text)
  const left = edited(unlinked, (keys) => {
    const pair = nodesIn(keys)
    const map = pair?.value
    if (!pair || !isMap(map)) return keys
    const staying = nodes.filter((node) => !going.has(node.name))
    if (staying.length === 0) return spliced(keys, [{ ...linesOf(keys, pair), text: 'nodes: {}\n' }])
    if (map.flow) {
      const kept = (readNodes(unlinked) ?? []).filter((node) => !going.has(node.name)).map((node) => `${written(node.name)}: ${writtenNode(node)}`)
      return spliced(keys, [overValue(keys, pair, `{${kept.join(', ')}}`)])
    }
    return spliced(
      keys,
      (map.items as Pair[]).filter((one) => going.has(keyOf(one))).map((one) => ({ ...linesOf(keys, one), text: '' })),
    )
  })
  return withPlaces(left, Object.fromEntries(Object.entries(readPlaces(left)).filter(([name]) => !going.has(name))))
}

// A renamed node's links and its place follow it.
export function withNodeRenamed(text: string, from: string, to: string): string {
  const renamed = editedNodes(text, (keys, nodes) =>
    nodes.flatMap((node) => {
      const [start, end] = rangeOf(node.key)
      const own = keyOf(node) === from ? [{ from: start, to: end, text: written(to) }] : []
      if (!afterOf(node).includes(from)) return own
      return [...own, withField(keys, node, 'after', listOf(afterOf(node).map((after) => (after === from ? to : after))))]
    }),
  )
  return withPlaces(renamed, Object.fromEntries(Object.entries(readPlaces(renamed)).map(([name, at]) => [name === from ? to : name, at])))
}

// Where nodes were moved to on the page, by name. The daemon does not read it.
export function readPlaces(text: string): Record<string, Point> {
  const read = parseDocument(splitFrontmatter(text).keys)
  const places = read.errors.length > 0 ? null : (read.toJS() as { layout?: unknown } | null)?.layout
  const isPlace = (at: unknown): at is [number, number] => Array.isArray(at) && at.length === 2 && at.every(Number.isFinite)
  return Object.fromEntries(
    Object.entries(places ?? {})
      .filter(([, at]) => isPlace(at))
      .map(([name, [x, y]]) => [name, { x, y }]),
  )
}

export const withPlaces = (text: string, places: Record<string, Point>) =>
  edited(text, (keys) => {
    if (JSON.stringify(places) === JSON.stringify(readPlaces(text))) return keys
    const there = pairIn(parseDocument(keys).contents, 'layout')
    const lines = Object.entries(places).map(([name, { x, y }]) => `  ${written(name)}: [${x}, ${y}]\n`)
    const put = lines.length === 0 ? '' : `layout:\n${lines.join('')}`
    return there ? spliced(keys, [{ ...linesOf(keys, there), text: put }]) : keys + put
  })
