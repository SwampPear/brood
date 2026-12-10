import {
  isRepoRoot,
  PROJECT_ROOT,
  repoOf,
  sameRef,
  withRepoRenamed,
  worktreeBranchOf,
  type DocRef,
  type DocRoot,
  type DocTreeChange,
} from '@/types/Doc'
import type { DocTab, OpenTabs, Tab, TabKindName } from '@/types/Tab'
import { isInsideFolder, rebasePath } from './Path'
import { isRecord } from './Records'
import { isProjectScope, withoutScopes, withScopeKeysRenamed } from './Scopes'
import { parseStored } from './Stored'

export const NO_TABS: OpenTabs = { tabsByScope: {}, activeByScope: {}, rootByScope: {}, activeByRoot: {} }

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

// A tab of no root is the project's own, as a project note's is.
export const tabRootOf = (tab: Tab): DocRoot => tab.root ?? PROJECT_ROOT

// Mother serves the whole project, so its tab is on show whichever checkout is, as is a terminal of no checkout: one in a project with no repo, or one saved before terminals had a checkout.
const servesEveryRoot = (tab: Tab) => tab.kind === 'terminal' && (tab.mother === true || tab.root === undefined)

export const tabsShownIn = (open: Tab[], root: DocRoot) => open.filter((tab) => servesEveryRoot(tab) || tabRootOf(tab) === root)

export function selectedRootOf(tabs: OpenTabs, scope: string): DocRoot {
  const active = (tabs.tabsByScope[scope] ?? []).find((tab) => tab.id === tabs.activeByScope[scope])
  return tabs.rootByScope[scope] ?? (active && !servesEveryRoot(active) ? tabRootOf(active) : PROJECT_ROOT)
}

// Putting a tab on show chooses its checkout too, and is remembered for coming back to that checkout.
function withActive(tabs: OpenTabs, scope: string, id: string | null): OpenTabs {
  const tab = (tabs.tabsByScope[scope] ?? []).find((one) => one.id === id)
  const activeByScope = { ...tabs.activeByScope, [scope]: id }
  if (!tab || servesEveryRoot(tab)) return { ...tabs, activeByScope }
  const root = tabRootOf(tab)
  return {
    ...tabs,
    activeByScope,
    rootByScope: { ...tabs.rootByScope, [scope]: root },
    activeByRoot: { ...tabs.activeByRoot, [scope]: { ...tabs.activeByRoot[scope], [root]: tab.id } },
  }
}

// Choosing a checkout puts back the tab last on show in it, else its last tab.
export function withRootSelected(tabs: OpenTabs, scope: string, root: DocRoot): OpenTabs {
  const own = (tabs.tabsByScope[scope] ?? []).filter((tab) => !servesEveryRoot(tab) && tabRootOf(tab) === root)
  const remembered = tabs.activeByRoot[scope]?.[root]
  const active = own.find((tab) => tab.id === remembered) ?? own.at(-1)
  return {
    ...tabs,
    rootByScope: { ...tabs.rootByScope, [scope]: root },
    activeByScope: { ...tabs.activeByScope, [scope]: active?.id ?? null },
  }
}

export function withDocsMoved(tabs: OpenTabs, scope: string, change: Extract<DocTreeChange, { kind: 'moved' }>): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const moved = open.map((tab) => (isDocTab(tab) && tab.root === change.root ? { ...tab, path: rebasePath(tab.path, change.from, change.to) } : tab))
  return { ...tabs, tabsByScope: { ...tabs.tabsByScope, [scope]: moved } }
}

export function withRepoTabsRenamed(tabs: OpenTabs, scope: string, change: Extract<DocTreeChange, { kind: 'repo-renamed' }>): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const renamed = open.map((tab) => (tab.root === undefined ? tab : { ...tab, root: withRepoRenamed(tab.root, change.from, change.to) }))
  const chosen = tabs.rootByScope[scope]
  const remembered = Object.entries(tabs.activeByRoot[scope] ?? {}).map(([root, id]) => [
    withRepoRenamed(root as DocRoot, change.from, change.to),
    id,
  ])
  return {
    ...tabs,
    tabsByScope: { ...tabs.tabsByScope, [scope]: renamed },
    rootByScope: chosen === undefined ? tabs.rootByScope : { ...tabs.rootByScope, [scope]: withRepoRenamed(chosen, change.from, change.to) },
    activeByRoot: { ...tabs.activeByRoot, [scope]: Object.fromEntries(remembered) },
  }
}

// A checkout that left the tree while its repo stayed, as one removed or slept from a terminal does, strands its tabs. A repo gone whole is left alone, since a rename shows in the tree before it reaches the tabs.
export function tabsStranded(open: Tab[], knownRoots: DocRoot[]): Tab[] {
  const knownRepos = new Set(knownRoots.filter(isRepoRoot).map(repoOf))
  return open.filter((tab) => {
    const root = tab.root
    return root !== undefined && worktreeBranchOf(root) !== undefined && knownRepos.has(repoOf(root)) && !knownRoots.includes(root)
  })
}

// Closing stranded tabs hands a strip whose checkout went to the project's first, with that checkout's tab put back on show.
export function withStrandedClosed(tabs: OpenTabs, scope: string, stranded: Tab[], knownRoots: DocRoot[]): OpenTabs {
  const closed = withTabsClosed(
    tabs,
    scope,
    stranded.map((tab) => tab.id),
  )
  if (knownRoots.includes(selectedRootOf(closed, scope))) return closed
  return withRootSelected(closed, scope, knownRoots.find(isRepoRoot) ?? PROJECT_ROOT)
}

// A terminal goes only with its whole root, since its shell is in the root's folder and not at any path inside it.
export function tabsRemoved(open: Tab[], change: Extract<DocTreeChange, { kind: 'removed' | 'roots-removed' }>): Tab[] {
  if (change.kind === 'roots-removed') return open.filter((tab) => tab.root !== undefined && change.roots.includes(tab.root))
  const { root, path } = change
  return open.filter((tab) => tab.root === root && (path === undefined || (isDocTab(tab) && (tab.path === path || isInsideFolder(tab.path, path)))))
}

export function withTabOpened(tabs: OpenTabs, scope: string, tab: Tab): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const tabsByScope = open.some((one) => one.id === tab.id) ? tabs.tabsByScope : { ...tabs.tabsByScope, [scope]: [...open, tab] }
  return withActive({ ...tabs, tabsByScope }, scope, tab.id)
}

export const withTabPicked = (tabs: OpenTabs, scope: string, id: string): OpenTabs => withActive(tabs, scope, id)

export function withTabsClosed(tabs: OpenTabs, scope: string, closingIds: string[]): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const rest = open.filter((tab) => !closingIds.includes(tab.id))
  const active = tabs.activeByScope[scope] ?? null
  let nextActive = active
  if (active !== null && closingIds.includes(active)) {
    const shown = tabsShownIn(open, selectedRootOf(tabs, scope))
    const at = shown.findIndex((tab) => tab.id === active)
    const remains = (tab: Tab) => rest.includes(tab)
    nextActive = (shown.slice(at + 1).find(remains) ?? shown.slice(0, Math.max(at, 0)).findLast(remains))?.id ?? null
  }
  const remembered = Object.entries(tabs.activeByRoot[scope] ?? {}).filter(([, id]) => !closingIds.includes(id))
  return {
    ...tabs,
    tabsByScope: { ...tabs.tabsByScope, [scope]: rest },
    activeByScope: { ...tabs.activeByScope, [scope]: nextActive },
    activeByRoot: { ...tabs.activeByRoot, [scope]: Object.fromEntries(remembered) },
  }
}

export const withScopeRenamed = (tabs: OpenTabs, from: string, to: string): OpenTabs => ({
  tabsByScope: withScopeKeysRenamed(tabs.tabsByScope, from, to),
  activeByScope: withScopeKeysRenamed(tabs.activeByScope, from, to),
  rootByScope: withScopeKeysRenamed(tabs.rootByScope, from, to),
  activeByRoot: withScopeKeysRenamed(tabs.activeByRoot, from, to),
})

export const withScopesRemoved = (tabs: OpenTabs, scopes: string[]): OpenTabs => ({
  tabsByScope: withoutScopes(tabs.tabsByScope, scopes),
  activeByScope: withoutScopes(tabs.activeByScope, scopes),
  rootByScope: withoutScopes(tabs.rootByScope, scopes),
  activeByRoot: withoutScopes(tabs.activeByRoot, scopes),
})

const isRoot = (value: unknown): value is DocRoot => typeof value === 'string' && (value === PROJECT_ROOT || isRepoRoot(value as DocRoot))

function isTab(value: unknown): value is Tab {
  if (typeof value !== 'object' || value === null) return false
  const tab = value as Tab
  if (!TAB_KIND_NAMES.includes(tab.kind) || typeof tab.id !== 'string') return false
  if (tab.kind === 'doc') return isRoot(tab.root) && typeof tab.path === 'string'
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
  const byProject = (record: unknown) => (isRecord(record) ? Object.entries(record).filter(([scope]) => isProjectScope(scope)) : [])
  const activeByScope = Object.fromEntries(byProject(parsed.activeByScope))
  const rootByScope = Object.fromEntries(byProject(parsed.rootByScope).filter((entry): entry is [string, DocRoot] => isRoot(entry[1])))
  const activeByRoot = Object.fromEntries(
    byProject(parsed.activeByRoot)
      .filter(([, byRoot]) => isRecord(byRoot))
      .map(([scope, byRoot]) => [
        scope,
        Object.fromEntries(Object.entries(byRoot as object).filter(([root, id]) => isRoot(root) && typeof id === 'string')),
      ]),
  )
  return { tabsByScope, activeByScope: activeByScope as OpenTabs['activeByScope'], rootByScope, activeByRoot }
}
