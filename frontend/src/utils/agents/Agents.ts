import type { IconName } from '@/components/icon/Icon'
import type { AgentRun } from '@/types/Agent'
import { PROJECT_ROOT, type TreeEntry, type TreeRoot } from '@/types/Tree'

const AGENTS_FOLDER = 'agents'
const AGENT_FILE = /^agents\/([^/.][^/]*)\.md$/

export const AGENT_ICON: IconName = 'bolt'

// The agent a file of the project is, or null for any other file.
export const agentNameOf = (root: string, path: string) => (root === PROJECT_ROOT ? (AGENT_FILE.exec(path)?.[1] ?? null) : null)

// The file an agent of that name is kept in. A name no file can have is refused.
export function agentPathOf(name: string): string {
  if (/[/\\:]/.test(name) || name.startsWith('.')) throw new Error(`${name} cannot name an agent: use no slash, colon or leading dot.`)
  return `${AGENTS_FOLDER}/${name}.md`
}

const isAgentFile = (entry: TreeEntry) => entry.kind === 'file' && AGENT_FILE.test(entry.path)

const agentsFolderIn = (tree: TreeRoot) => (tree.root === PROJECT_ROOT ? tree.entries.find((entry) => entry.path === AGENTS_FOLDER) : undefined)

// The project's agents as a tree of their own, which the sidebar shows apart from its files.
export const agentTreeOf = (roots: TreeRoot[]): TreeRoot => ({
  root: PROJECT_ROOT,
  label: 'Agents',
  branch: null,
  entries: roots.flatMap((tree) => agentsFolderIn(tree)?.children?.filter(isAgentFile) ?? []),
})

// A root without its agents, nor their folder unless it holds something else.
export function withoutAgents(tree: TreeRoot): TreeRoot {
  const folder = agentsFolderIn(tree)
  if (!folder) return tree
  const others = folder.children?.filter((entry) => !isAgentFile(entry)) ?? []
  return {
    ...tree,
    entries: tree.entries.flatMap((entry) => (entry !== folder ? [entry] : others.length > 0 ? [{ ...folder, children: others }] : [])),
  }
}

// The first free name for a new agent. Names are compared without their case, which a disk may ignore.
export function untitledName(taken: string[]): string {
  const lowered = taken.map((name) => name.toLowerCase())
  let name = 'Untitled'
  for (let n = 2; lowered.includes(name.toLowerCase()); n++) name = `Untitled ${n}`
  return name
}

const MINUTE = 60_000

function lasted(milliseconds: number): string {
  if (milliseconds < MINUTE) return `${Math.round(milliseconds / 1000)}s`
  return `${Math.round(milliseconds / MINUTE)}m`
}

// How a run went, in a line.
export function runSummary(run: AgentRun): string {
  const started = new Date(run.startedAt).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' })
  if (run.endedAt === null) return `${run.outcome}, started ${started}`
  return `${run.outcome}, started ${started}, after ${lasted(run.endedAt - run.startedAt)}`
}
