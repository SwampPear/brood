import { sameRef, withRepoRenamed, type DocRef, type DocRoot, type DocTreeChange } from '@/types/Doc'
import type { DocTab, OpenTabs, Tab, TabKindName } from '@/types/Tab'
import { isInsideFolder, rebasePath } from './Path'
import { isRecord } from './Records'
import { isProjectScope, withoutScopes, withScopeKeysRenamed } from './Scopes'
import { parseStored } from './Stored'

export const NO_TABS: OpenTabs = { tabsByScope: {}, activeByScope: {} }

const TAB_KIND_NAMES: TabKindName[] = ['terminal', 'doc']

const numberOf = (id: string) => Number(id.split(':')[1]) || 0

function nextIdOf(tabs: OpenTabs, kind: TabKindName): string {
  const kindIds = Object.values(tabs.tabsByScope)
    .flat()
    .filter((tab) => tab.kind === kind)
    .map((tab) => numberOf(tab.id))
  return `${kind}:${Math.max(0, ...kindIds) + 1}`
}

// One count across every scope, since a terminal's id names a shell and the backend holds them all in one place.
export const nextTerminalId = (tabs: OpenTabs) => nextIdOf(tabs, 'terminal')

export const newTerminalTab = (tabs: OpenTabs, agent?: string, root?: DocRoot): Tab => ({
  kind: 'terminal',
  id: nextTerminalId(tabs),
  ...(agent && { agent }),
  ...(root && { root }),
})

const isDocTab = (tab: Tab): tab is DocTab => tab.kind === 'doc'

// A document's tab is numbered rather than named for its path, so a rename moves the open pane instead of remounting it.
export function withDocOpened(tabs: OpenTabs, scope: string, ref: DocRef): OpenTabs {
  const open = (tabs.tabsByScope[scope] ?? []).filter(isDocTab).find((tab) => sameRef(tab, ref))
  return withTabOpened(tabs, scope, open ?? { kind: 'doc', id: nextIdOf(tabs, 'doc'), root: ref.root, path: ref.path })
}

export function withDocsMoved(tabs: OpenTabs, scope: string, change: Extract<DocTreeChange, { kind: 'moved' }>): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const moved = open.map((tab) => (isDocTab(tab) && tab.root === change.root ? { ...tab, path: rebasePath(tab.path, change.from, change.to) } : tab))
  return { ...tabs, tabsByScope: { ...tabs.tabsByScope, [scope]: moved } }
}

export function withRepoTabsRenamed(tabs: OpenTabs, scope: string, change: Extract<DocTreeChange, { kind: 'repo-renamed' }>): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const renamed = open.map((tab) => (tab.root === undefined ? tab : { ...tab, root: withRepoRenamed(tab.root, change.from, change.to) }))
  return { ...tabs, tabsByScope: { ...tabs.tabsByScope, [scope]: renamed } }
}

// A terminal goes only with its whole root, since its shell is in the root's folder and not at any path inside it.
export function tabsRemoved(open: Tab[], change: Extract<DocTreeChange, { kind: 'removed' | 'roots-removed' }>): Tab[] {
  if (change.kind === 'roots-removed') return open.filter((tab) => tab.root !== undefined && change.roots.includes(tab.root))
  const { root, path } = change
  return open.filter((tab) => tab.root === root && (path === undefined || (isDocTab(tab) && (tab.path === path || isInsideFolder(tab.path, path)))))
}

export function withTabOpened(tabs: OpenTabs, scope: string, tab: Tab): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  return {
    tabsByScope: open.some((one) => one.id === tab.id) ? tabs.tabsByScope : { ...tabs.tabsByScope, [scope]: [...open, tab] },
    activeByScope: { ...tabs.activeByScope, [scope]: tab.id },
  }
}

export function withTabPicked(tabs: OpenTabs, scope: string, id: string): OpenTabs {
  return { ...tabs, activeByScope: { ...tabs.activeByScope, [scope]: id } }
}

export function withTabsClosed(tabs: OpenTabs, scope: string, closingIds: string[]): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const rest = open.filter((tab) => !closingIds.includes(tab.id))
  const active = tabs.activeByScope[scope] ?? null
  let nextActive = active
  if (active !== null && closingIds.includes(active)) {
    const at = open.findIndex((tab) => tab.id === active)
    const remains = (tab: Tab) => rest.includes(tab)
    nextActive = (open.slice(at + 1).find(remains) ?? open.slice(0, at).findLast(remains))?.id ?? null
  }
  return {
    tabsByScope: { ...tabs.tabsByScope, [scope]: rest },
    activeByScope: { ...tabs.activeByScope, [scope]: nextActive },
  }
}

export const withScopeRenamed = (tabs: OpenTabs, from: string, to: string): OpenTabs => ({
  tabsByScope: withScopeKeysRenamed(tabs.tabsByScope, from, to),
  activeByScope: withScopeKeysRenamed(tabs.activeByScope, from, to),
})

export const withScopesRemoved = (tabs: OpenTabs, scopes: string[]): OpenTabs => ({
  tabsByScope: withoutScopes(tabs.tabsByScope, scopes),
  activeByScope: withoutScopes(tabs.activeByScope, scopes),
})

function isTab(value: unknown): value is Tab {
  if (typeof value !== 'object' || value === null) return false
  const tab = value as Tab
  if (!TAB_KIND_NAMES.includes(tab.kind) || typeof tab.id !== 'string') return false
  if (tab.kind === 'doc') return typeof tab.root === 'string' && tab.root.startsWith('repo:') && typeof tab.path === 'string'
  return (
    (tab.agent === undefined || typeof tab.agent === 'string') &&
    (tab.root === undefined || typeof tab.root === 'string') &&
    (tab.mother === undefined || typeof tab.mother === 'boolean')
  )
}

export const motherTabOf = (open: Tab[]) => open.find((tab) => tab.kind === 'terminal' && tab.mother)

export function parseStoredTabs(stored: string | null): OpenTabs {
  const parsed = parseStored(stored)
  if (!isRecord(parsed) || !isRecord(parsed.tabsByScope) || !isRecord(parsed.activeByScope)) return NO_TABS
  const tabsByScope = Object.fromEntries(
    Object.entries(parsed.tabsByScope)
      .filter(([scope]) => isProjectScope(scope))
      .map(([scope, open]) => [scope, Array.isArray(open) ? open.filter(isTab) : []]),
  )
  const activeByScope = Object.fromEntries(Object.entries(parsed.activeByScope).filter(([scope]) => isProjectScope(scope)))
  return { tabsByScope, activeByScope: activeByScope as OpenTabs['activeByScope'] }
}
