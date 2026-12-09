import type { DocRef } from './Doc'

// A terminal with no agent is a plain shell, started in the project's folder.
export type Tab = { kind: 'terminal'; id: string; agent?: string } | ({ kind: 'doc'; id: string } & DocRef)

export type DocTab = Extract<Tab, { kind: 'doc' }>

export type TabKindName = Tab['kind']

export interface OpenTabs {
  tabsByScope: Record<string, Tab[]>
  activeByScope: Record<string, string | null>
}
