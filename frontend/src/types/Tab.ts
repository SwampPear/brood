import type { DocRef, DocRoot } from './Doc'

// A terminal with no agent is a plain shell. One opened from a root starts in its folder, a repo's open checkout; otherwise it starts in the project's.
export type Tab = { kind: 'terminal'; id: string; agent?: string; root?: DocRoot } | ({ kind: 'doc'; id: string } & DocRef)

export type DocTab = Extract<Tab, { kind: 'doc' }>

export type TabKindName = Tab['kind']

export interface OpenTabs {
  tabsByScope: Record<string, Tab[]>
  activeByScope: Record<string, string | null>
}
