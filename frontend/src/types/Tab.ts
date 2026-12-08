// A terminal with no agent is a plain shell.
export type Tab = { kind: 'terminal'; id: string; agent?: string }

export type TabKindName = Tab['kind']

export interface OpenTabs {
  tabsByScope: Record<string, Tab[]>
  activeByScope: Record<string, string | null>
}
