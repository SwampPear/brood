import type { OpenTabs, PaneLayout, Tab, TabSide } from '@/types/Tab'
import type { TerminalAgentId } from '@/types/Terminal'
import { PROJECT_ROOT, type TreeEntry, type TreeRoot } from '@/types/Tree'
import { isRecord } from '@/utils/core/Records'
import { parseStored } from '@/utils/core/Stored'
import { rowKey } from '@/utils/explorer/Rows'
import { isPaneLayout, layoutOf, sessionsOf } from '@/utils/terminal/PaneLayout'
import { isTerminalAgentId } from '@/utils/terminal/TerminalAgents'

export const NO_TABS: OpenTabs = { tabsByProject: {}, activeByProject: {} }

// A tab is its file, so one file never has two.
export const docTab = (root: string, path: string): Tab => ({ kind: 'doc', id: rowKey(root, path), root, path })

export const terminalTab = (session: string, root: string, agent?: TerminalAgentId): Tab => ({ kind: 'terminal', id: session, root, agent })

export const watchingTab = (session: string, watching: string): Tab => ({ kind: 'terminal', id: session, root: PROJECT_ROOT, watching })

// A terminal opens in the project's first repo, and only a project with none has nowhere but its own folder.
export const terminalRootOf = (roots: TreeRoot[]) => roots.find((tree) => tree.root.startsWith('repo:'))?.root ?? PROJECT_ROOT

const SINGLETON_KINDS = ['settings', 'inbox', 'project-settings'] as const

const singletonTab = (kind: (typeof SINGLETON_KINDS)[number]) => ({ kind, id: kind }) as Tab

// The settings and the inbox are the profile's and the project's rather than a file's, so there is one of each to a project's strip.
export const settingsTab = () => singletonTab('settings')

export const inboxTab = () => singletonTab('inbox')

export const projectSettingsTab = () => singletonTab('project-settings')

const tabsOf = (tabs: OpenTabs, project: string) => tabs.tabsByProject[project] ?? []

const withActive = (tabs: OpenTabs, project: string, id: string | null): OpenTabs => ({
  ...tabs,
  activeByProject: { ...tabs.activeByProject, [project]: id },
})

export function withTabOpened(tabs: OpenTabs, project: string, tab: Tab): OpenTabs {
  const open = tabsOf(tabs, project)
  const opened = open.some((one) => one.id === tab.id) ? tabs : { ...tabs, tabsByProject: { ...tabs.tabsByProject, [project]: [...open, tab] } }
  return withActive(opened, project, tab.id)
}

export const withTabPicked = (tabs: OpenTabs, project: string, id: string): OpenTabs =>
  tabsOf(tabs, project).some((tab) => tab.id === id) ? withActive(tabs, project, id) : tabs

// Placed beside another tab rather than at an index.
export function withTabMoved(tabs: OpenTabs, project: string, id: string, besideId: string, side: TabSide): OpenTabs {
  const open = tabsOf(tabs, project)
  const moving = open.find((tab) => tab.id === id)
  const rest = open.filter((tab) => tab.id !== id)
  const beside = rest.findIndex((tab) => tab.id === besideId)
  if (!moving || beside < 0) return tabs
  return { ...tabs, tabsByProject: { ...tabs.tabsByProject, [project]: rest.toSpliced(side === 'before' ? beside : beside + 1, 0, moving) } }
}

// The tab on show closing hands the strip to the one after it, else the one before it.
export function withTabsClosed(tabs: OpenTabs, project: string, closingIds: string[]): OpenTabs {
  const open = tabsOf(tabs, project)
  const rest = open.filter((tab) => !closingIds.includes(tab.id))
  const active = tabs.activeByProject[project] ?? null
  let next = active
  if (active !== null && closingIds.includes(active)) {
    const at = open.findIndex((tab) => tab.id === active)
    const remains = (tab: Tab) => !closingIds.includes(tab.id)
    next = (open.slice(at + 1).find(remains) ?? open.slice(0, at).findLast(remains))?.id ?? null
  }
  return withActive({ ...tabs, tabsByProject: { ...tabs.tabsByProject, [project]: rest } }, project, next)
}

// Lays out a terminal's panes anew. The last pane takes its tab with it, and an agent's goes with the agent, leaving a tab of plain shells.
export function withTerminalLaidOut(tabs: OpenTabs, project: string, id: string, change: (layout: PaneLayout) => PaneLayout | null): OpenTabs {
  const open = tabsOf(tabs, project)
  const tab = open.find((one) => one.id === id)
  if (tab?.kind !== 'terminal') return tabs
  const layout = change(layoutOf(tab))
  if (layout === null) return withTabsClosed(tabs, project, [id])
  const { agent, ...rest } = tab
  const laidOut: Tab = { ...rest, ...(agent && sessionsOf(layout).includes(id) && { agent }), layout }
  return { ...tabs, tabsByProject: { ...tabs.tabsByProject, [project]: open.map((one) => (one.id === id ? laidOut : one)) } }
}

// A project's tabs follow it to the folder it was renamed to, or are dropped with it when it is deleted.
export function withProjectMoved(tabs: OpenTabs, from: string, to: string | null): OpenTabs {
  const { [from]: moving = [], ...tabsByProject } = tabs.tabsByProject
  const { [from]: active = null, ...activeByProject } = tabs.activeByProject
  if (to === null) return { tabsByProject, activeByProject }
  return { tabsByProject: { ...tabsByProject, [to]: moving }, activeByProject: { ...activeByProject, [to]: active } }
}

// A renamed file's tab stays where it was, on the new name.
export function withFileMoved(tabs: OpenTabs, project: string, root: string, from: string, to: string): OpenTabs {
  const left = rowKey(root, from)
  const moved = docTab(root, to)
  const tabsByProject = { ...tabs.tabsByProject, [project]: tabsOf(tabs, project).map((tab) => (tab.id === left ? moved : tab)) }
  return tabs.activeByProject[project] === left ? withActive({ ...tabs, tabsByProject }, project, moved.id) : { ...tabs, tabsByProject }
}

function fileKeysOf(root: string, entries: TreeEntry[]): string[] {
  return entries.flatMap((entry) => (entry.kind === 'file' ? [rowKey(root, entry.path)] : fileKeysOf(root, entry.children ?? [])))
}

// Closes the tabs whose file the tree no longer has, which covers a delete, a rename and a move alike.
export function withTabsPruned(tabs: OpenTabs, project: string, roots: TreeRoot[]): OpenTabs {
  const files = new Set(roots.flatMap((tree) => fileKeysOf(tree.root, tree.entries)))
  const gone = tabsOf(tabs, project).filter((tab) => tab.kind === 'doc' && !files.has(tab.id))
  return gone.length === 0
    ? tabs
    : withTabsClosed(
        tabs,
        project,
        gone.map((tab) => tab.id),
      )
}

const isTab = (value: unknown): value is Tab =>
  isRecord(value) &&
  ((typeof value.id === 'string' &&
    typeof value.root === 'string' &&
    ((value.kind === 'terminal' &&
      (value.agent === undefined || isTerminalAgentId(value.agent)) &&
      (value.layout === undefined || isPaneLayout(value.layout)) &&
      ['undefined', 'string'].includes(typeof value.watching)) ||
      (value.kind === 'doc' && typeof value.path === 'string'))) ||
    SINGLETON_KINDS.some((kind) => value.kind === kind && value.id === kind))

export function parseStoredTabs(stored: string | null): OpenTabs {
  const parsed = parseStored(stored)
  if (!isRecord(parsed) || !isRecord(parsed.tabsByProject) || !isRecord(parsed.activeByProject)) return NO_TABS
  const tabsByProject = Object.fromEntries(
    Object.entries(parsed.tabsByProject).map(([project, open]) => [project, Array.isArray(open) ? open.filter(isTab) : []]),
  )
  const activeByProject = Object.fromEntries(
    Object.entries(parsed.activeByProject).map(([project, id]) => [
      project,
      typeof id === 'string' && tabsByProject[project]?.some((tab) => tab.id === id) ? id : null,
    ]),
  )
  return { tabsByProject, activeByProject }
}
