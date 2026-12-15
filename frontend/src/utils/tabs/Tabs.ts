import { PROJECT_ROOT, type DocRef, type DocRoot, type DocTreeChange } from '@/types/Doc'
import type { TreeRoot } from '@/types/Tree'
import { isRepoRoot, isRoot, isRootRemovedBy, repoOf, repoRoot, sameRef, withRepoRenamed } from '@/utils/doc/Roots'
import type { DocTab, ExtensionTab, NamedTabKind, OpenTabs, SplitDirection, Tab, TabKindName, TabSide, TerminalTab } from '@/types/Tab'
import { isInsideFolder, rebasePath } from '@/utils/core/Path'
import { isRecord } from '@/utils/core/Records'
import { isProjectScope, withoutScopes, withScopeKeysRenamed } from '@/utils/core/Scopes'
import { parseStored } from '@/utils/core/Stored'
import { isPaneLayout, layoutOf, sessionsOf, withoutPane, withPaneSplit, withSplitRatio } from '@/utils/terminal/PaneLayout'

export const NO_TABS: OpenTabs = { tabsByScope: {}, activeByScope: {}, rootByScope: {}, activeByRoot: {} }

const TAB_KIND_NAMES: TabKindName[] = ['terminal', 'doc', 'agent', 'automation', 'inbox', 'extension']

const numberOf = (id: string) => Number(id.split(':')[1]) || 0

function nextIdOf(tabs: OpenTabs, kind: TabKindName): string {
  const kindIds = Object.values(tabs.tabsByScope)
    .flat()
    .filter((tab) => tab.kind === kind)
    .flatMap((tab) => (tab.kind === 'terminal' ? [tab.id, ...sessionsOf(layoutOf(tab))] : [tab.id]))
    .map(numberOf)
  return `${kind}:${Math.max(0, ...kindIds) + 1}`
}

// One count across every scope, since a terminal's id names a shell and the backend holds them all in one place.
export const nextTerminalId = (tabs: OpenTabs) => nextIdOf(tabs, 'terminal')

export const newTerminalTab = (tabs: OpenTabs, terminalAgent?: string, root?: DocRoot): Tab => ({
  kind: 'terminal',
  id: nextTerminalId(tabs),
  ...(terminalAgent && { agent: terminalAgent }),
  ...(root && { root }),
})

const terminalTabOf = (tabs: OpenTabs, scope: string, id: string) =>
  (tabs.tabsByScope[scope] ?? []).find((tab): tab is TerminalTab => tab.kind === 'terminal' && tab.id === id)

const withTabReplaced = (tabs: OpenTabs, scope: string, replacement: Tab): OpenTabs => ({
  ...tabs,
  tabsByScope: {
    ...tabs.tabsByScope,
    [scope]: (tabs.tabsByScope[scope] ?? []).map((tab) => (tab.id === replacement.id ? replacement : tab)),
  },
})

export function withTerminalSplit(tabs: OpenTabs, scope: string, id: string, session: string, direction: SplitDirection): OpenTabs {
  const tab = terminalTabOf(tabs, scope, id)
  if (!tab) return tabs
  return withTabReplaced(tabs, scope, { ...tab, layout: withPaneSplit(layoutOf(tab), session, direction, nextTerminalId(tabs)) })
}

export function withTerminalSplitResized(tabs: OpenTabs, scope: string, id: string, path: string, ratio: number): OpenTabs {
  const tab = terminalTabOf(tabs, scope, id)
  return tab ? withTabReplaced(tabs, scope, { ...tab, layout: withSplitRatio(layoutOf(tab), path, ratio) }) : tabs
}

// The last pane takes its tab with it. The agent goes with its own pane, and leaves a tab of plain shells.
export function withTerminalPaneClosed(tabs: OpenTabs, scope: string, id: string, session: string, knownRoots: DocRoot[] = []): OpenTabs {
  const tab = terminalTabOf(tabs, scope, id)
  if (!tab) return tabs
  const layout = withoutPane(layoutOf(tab), session)
  if (layout === null) return withTabsClosed(tabs, scope, [id], knownRoots)
  const { agent, ...rest } = tab
  return withTabReplaced(tabs, scope, { ...rest, ...(agent && session !== id && { agent }), layout })
}

// The checkout whose branch the strip offers: the one chosen, else the project's first.
export function branchRootOf(roots: TreeRoot[], chosen: DocRoot): TreeRoot | undefined {
  const repos = roots.filter((tree) => tree.branch !== undefined)
  return repos.find((tree) => tree.root === chosen) ?? repos[0]
}

// A terminal belongs to a checkout: the one chosen, else the one whose branch the strip offers. Only a project with no repository has nowhere but its own folder.
export const terminalRootOf = (roots: TreeRoot[], chosen: DocRoot): DocRoot | undefined =>
  isRepoRoot(chosen) ? chosen : branchRootOf(roots, chosen)?.root

const isDocTab = (tab: Tab): tab is DocTab => tab.kind === 'doc'

// A document's tab is numbered rather than named for its path, so a rename moves the open pane instead of remounting it.
export function withDocOpened(tabs: OpenTabs, scope: string, ref: DocRef): OpenTabs {
  const open = (tabs.tabsByScope[scope] ?? []).filter(isDocTab).find((tab) => sameRef(tab, ref))
  return withTabOpened(tabs, scope, open ?? { kind: 'doc', id: nextIdOf(tabs, 'doc'), root: ref.root, path: ref.path })
}

const isNamedTab = (tab: Tab, kind: NamedTabKind, name: string) => tab.kind === kind && tab.name === name

// An agent or automation open already is gone back to, as a document is.
export function withNamedTabOpened(tabs: OpenTabs, scope: string, kind: NamedTabKind, name: string): OpenTabs {
  const open = (tabs.tabsByScope[scope] ?? []).find((tab) => isNamedTab(tab, kind, name))
  return withTabOpened(tabs, scope, open ?? { kind, id: nextIdOf(tabs, kind), name })
}

// A renamed agent's or automation's tab follows it, keeping its place and anything drafted in it.
export const withNamedTabRenamed = (tabs: OpenTabs, scope: string, kind: NamedTabKind, from: string, to: string): OpenTabs => ({
  ...tabs,
  tabsByScope: {
    ...tabs.tabsByScope,
    [scope]: (tabs.tabsByScope[scope] ?? []).map((tab) => (isNamedTab(tab, kind, from) ? { ...tab, name: to } : tab)),
  },
})

// A project has one inbox, gone back to when it is open already.
export function withInboxOpened(tabs: OpenTabs, scope: string): OpenTabs {
  const open = (tabs.tabsByScope[scope] ?? []).find((tab) => tab.kind === 'inbox')
  return withTabOpened(tabs, scope, open ?? { kind: 'inbox', id: nextIdOf(tabs, 'inbox') })
}

const isSameView = (tab: Tab, opening: Omit<ExtensionTab, 'id'>) =>
  tab.kind === 'extension' &&
  tab.source === opening.source &&
  tab.extension === opening.extension &&
  tab.view === opening.view &&
  tab.root === opening.root

// An extension's view open already is gone back to, in its own checkout for a view that serves one.
export function withExtensionOpened(tabs: OpenTabs, scope: string, opening: Omit<ExtensionTab, 'id'>): OpenTabs {
  const open = (tabs.tabsByScope[scope] ?? []).find((tab) => isSameView(tab, opening))
  return withTabOpened(tabs, scope, open ?? { ...opening, id: nextIdOf(tabs, 'extension') })
}

export const withAgentOpened = (tabs: OpenTabs, scope: string, name: string) => withNamedTabOpened(tabs, scope, 'agent', name)

export const withAgentRenamed = (tabs: OpenTabs, scope: string, from: string, to: string) => withNamedTabRenamed(tabs, scope, 'agent', from, to)

// A tab of no root is the project's own, as a project note's is.
const tabRootOf = (tab: Tab): DocRoot => tab.root ?? PROJECT_ROOT

// The agents, the automations, the inbox and an extension's view of the project serve the whole project, so their tabs are on show whichever checkout is, as is a terminal of no checkout: one in a project with no repo, or one saved before terminals had a checkout.
const servesEveryRoot = (tab: Tab) =>
  tab.kind === 'agent' ||
  tab.kind === 'automation' ||
  tab.kind === 'inbox' ||
  (tab.kind === 'extension' && tab.root === undefined) ||
  (tab.kind === 'terminal' && tab.root === undefined)

// A tab whose checkout the tree no longer shows, as one removed, renamed or detached from a terminal, is on show whichever checkout is, so it can still be reached and closed. Nothing is closed for it: a checkout can leave the tree for a moment, and closing a terminal ends its shell.
export const tabsShownIn = (open: Tab[], root: DocRoot, knownRoots: DocRoot[] = []) =>
  open.filter((tab) => servesEveryRoot(tab) || tabRootOf(tab) === root || !isKnown(tabRootOf(tab), knownRoots))

export function selectedRootOf(tabs: OpenTabs, scope: string): DocRoot {
  const active = (tabs.tabsByScope[scope] ?? []).find((tab) => tab.id === tabs.activeByScope[scope])
  return tabs.rootByScope[scope] ?? (active && !servesEveryRoot(active) ? tabRootOf(active) : PROJECT_ROOT)
}

const isKnown = (root: DocRoot, knownRoots: DocRoot[]) => knownRoots.length === 0 || knownRoots.includes(root)

// The checkout whose tabs are on show: the one chosen, or, once the tree no longer has it, its repo's own checkout, else the project's first.
export function rootOnShow(tabs: OpenTabs, scope: string, knownRoots: DocRoot[]): DocRoot {
  const chosen = selectedRootOf(tabs, scope)
  if (isKnown(chosen, knownRoots)) return chosen
  const primary = isRepoRoot(chosen) ? repoRoot(repoOf(chosen)) : PROJECT_ROOT
  return knownRoots.includes(primary) ? primary : (knownRoots.find(isRepoRoot) ?? PROJECT_ROOT)
}

// Putting a tab on show chooses its checkout too, and is remembered for coming back to that checkout. A tab whose checkout has left the tree chooses it all the same, so the strip shows its repo's own checkout meanwhile and the tab's own once the checkout is back.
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

// A terminal goes only with its whole root, since its shell is in the root's folder and not at any path inside it.
export function tabsRemoved(open: Tab[], change: Extract<DocTreeChange, { kind: 'removed' | 'roots-removed' }>): Tab[] {
  const insideRemoved = (tab: Tab) =>
    change.kind === 'removed' &&
    change.path !== undefined &&
    isDocTab(tab) &&
    tab.root === change.root &&
    (tab.path === change.path || isInsideFolder(tab.path, change.path))
  return open.filter((tab) => (tab.root !== undefined && isRootRemovedBy(change, tab.root)) || insideRemoved(tab))
}

export function withTabOpened(tabs: OpenTabs, scope: string, tab: Tab): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const tabsByScope = open.some((one) => one.id === tab.id) ? tabs.tabsByScope : { ...tabs.tabsByScope, [scope]: [...open, tab] }
  return withActive({ ...tabs, tabsByScope }, scope, tab.id)
}

export const withTabPicked = (tabs: OpenTabs, scope: string, id: string): OpenTabs => withActive(tabs, scope, id)

// Placed beside another tab rather than at an index, since the strip leaves out the tabs of other checkouts.
export function withTabMoved(tabs: OpenTabs, scope: string, id: string, besideId: string, side: TabSide): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const moving = open.find((tab) => tab.id === id)
  const rest = open.filter((tab) => tab.id !== id)
  const beside = rest.findIndex((tab) => tab.id === besideId)
  if (!moving || beside < 0) return tabs
  const at = side === 'before' ? beside : beside + 1
  return { ...tabs, tabsByScope: { ...tabs.tabsByScope, [scope]: rest.toSpliced(at, 0, moving) } }
}

// The tab on show closing hands the strip to the next tab on show beside it, one of the checkout's own before a stray one. When its checkout has gone, the strip moves to the checkout on show in its place, with the tab last on show there. The checkout chosen is then the tab on show's, as picking it would make it, else the one on show.
export function withTabsClosed(tabs: OpenTabs, scope: string, closingIds: string[], knownRoots: DocRoot[] = []): OpenTabs {
  const open = tabs.tabsByScope[scope] ?? []
  const rest = open.filter((tab) => !closingIds.includes(tab.id))
  const remains = (id: string | undefined) => id !== undefined && rest.some((tab) => tab.id === id)
  const root = rootOnShow(tabs, scope, knownRoots)
  const moved = root !== selectedRootOf(tabs, scope)
  const active = tabs.activeByScope[scope] ?? null
  let nextActive = active
  if (active !== null && closingIds.includes(active)) {
    const shown = tabsShownIn(open, root, knownRoots)
    const at = shown.findIndex((tab) => tab.id === active)
    const after = at < 0 ? [] : shown.slice(at + 1)
    const before = at < 0 ? shown : shown.slice(0, at)
    const own = (tab: Tab) => remains(tab.id) && (servesEveryRoot(tab) || tabRootOf(tab) === root)
    const stray = (tab: Tab) => remains(tab.id)
    const beside = after.find(own) ?? before.findLast(own) ?? after.find(stray) ?? before.findLast(stray)
    const remembered = tabs.activeByRoot[scope]?.[root]
    nextActive = (moved && remains(remembered) ? remembered : beside?.id) ?? null
  }
  const remembered = Object.entries(tabs.activeByRoot[scope] ?? {}).filter(([, id]) => !closingIds.includes(id))
  const onShow = rest.find((tab) => tab.id === nextActive)
  return {
    ...tabs,
    tabsByScope: { ...tabs.tabsByScope, [scope]: rest },
    activeByScope: { ...tabs.activeByScope, [scope]: nextActive },
    rootByScope: { ...tabs.rootByScope, [scope]: onShow && !servesEveryRoot(onShow) ? tabRootOf(onShow) : root },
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

function isTab(value: unknown): value is Tab {
  if (!isRecord(value)) return false
  const tab = value as unknown as Tab
  if (!TAB_KIND_NAMES.includes(tab.kind) || typeof tab.id !== 'string') return false
  if (tab.kind === 'doc') return isRoot(tab.root) && typeof tab.path === 'string'
  if (tab.kind === 'agent' || tab.kind === 'automation') return typeof tab.name === 'string'
  if (tab.kind === 'inbox') return true
  if (tab.kind === 'extension')
    return (
      (tab.source === 'user' || tab.source === 'project') &&
      typeof tab.extension === 'string' &&
      typeof tab.view === 'string' &&
      typeof tab.title === 'string' &&
      typeof tab.icon === 'string' &&
      (tab.root === undefined || isRoot(tab.root))
    )
  return (
    (tab.agent === undefined || typeof tab.agent === 'string') &&
    (tab.root === undefined || typeof tab.root === 'string') &&
    (tab.layout === undefined || isPaneLayout(tab.layout))
  )
}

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
  const rootByScope: Record<string, DocRoot> = Object.fromEntries(
    byProject(parsed.rootByScope).filter((entry): entry is [string, DocRoot] => isRoot(entry[1])),
  )
  // Tabs saved before a checkout was chosen take the active tab's, else the last tab's that has one.
  for (const [scope, open] of Object.entries(tabsByScope)) {
    const own = open.filter((tab) => !servesEveryRoot(tab))
    const chosen = own.find((tab) => tab.id === activeByScope[scope]) ?? own.at(-1)
    if (rootByScope[scope] === undefined && chosen) rootByScope[scope] = tabRootOf(chosen)
  }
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
