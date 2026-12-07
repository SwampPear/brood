import type { OpenTabs, Tab, TabKindName } from '@/types/Tab'
import { isAgentId } from './Agents'

export const NO_TABS: OpenTabs = { tabsByScope: {}, activeByScope: {} }

const TAB_KIND_NAMES: TabKindName[] = ['terminal']

const numberOf = (id: string) => Number(id.split(':')[1]) || 0

// One count across every scope, since a terminal's id names a shell and the backend holds them all in one place.
export function nextTerminalId(tabs: OpenTabs): string {
  const terminalIds = Object.values(tabs.tabsByScope)
    .flat()
    .filter((tab) => tab.kind === 'terminal')
    .map((tab) => numberOf(tab.id))
  return `terminal:${Math.max(0, ...terminalIds) + 1}`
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

export function withScopeRenamed(tabs: OpenTabs, from: string, to: string): OpenTabs {
  const { [from]: moving = [], ...otherTabs } = tabs.tabsByScope
  const { [from]: active = null, ...otherActive } = tabs.activeByScope
  return { tabsByScope: { ...otherTabs, [to]: moving }, activeByScope: { ...otherActive, [to]: active } }
}

export function withScopeRemoved(tabs: OpenTabs, scope: string): OpenTabs {
  const { [scope]: _removedTabs, ...tabsByScope } = tabs.tabsByScope
  const { [scope]: _removedActive, ...activeByScope } = tabs.activeByScope
  return { tabsByScope, activeByScope }
}

const isTab = (value: unknown): value is Tab =>
  typeof value === 'object' &&
  value !== null &&
  TAB_KIND_NAMES.includes((value as Tab).kind) &&
  typeof (value as Tab).id === 'string' &&
  ((value as Tab).agent === undefined || isAgentId((value as Tab).agent))

export function parseStoredTabs(stored: string | null): OpenTabs {
  try {
    const parsed = JSON.parse(stored ?? 'null') as Partial<OpenTabs> | null
    if (!parsed || typeof parsed.tabsByScope !== 'object' || typeof parsed.activeByScope !== 'object') return NO_TABS
    const tabsByScope = Object.fromEntries(
      Object.entries(parsed.tabsByScope ?? {}).map(([scope, open]) => [scope, Array.isArray(open) ? open.filter(isTab) : []]),
    )
    return { tabsByScope, activeByScope: parsed.activeByScope ?? {} }
  } catch {
    return NO_TABS
  }
}
