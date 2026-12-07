export type Tab = { kind: 'terminal'; id: string }

export type TabKindName = Tab['kind']

export interface OpenTabs {
  tabsByScope: Record<string, Tab[]>
  activeByScope: Record<string, string | null>
}
