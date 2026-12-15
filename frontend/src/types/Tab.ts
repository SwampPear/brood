import type { TerminalAgentId } from './Terminal'

// A file of the open project, a shell in one of its roots, or a page of the app's own, shown in the strip and the pane under it. Other kinds join this union as they are ported.
export type Tab =
  | { kind: 'doc'; id: string; root: string; path: string }
  | { kind: 'terminal'; id: string; root: string; agent?: TerminalAgentId } // Its id is its shell's session; its root and agent are what a new shell opens as.
  | { kind: 'settings'; id: 'settings' }
  | { kind: 'inbox'; id: 'inbox' }
  | { kind: 'project-settings'; id: 'project-settings' }

export type TabOf<Kind extends Tab['kind']> = Extract<Tab, { kind: Kind }>

export interface OpenTabs {
  tabsByProject: Record<string, Tab[]> // Keyed by the project's folder.
  activeByProject: Record<string, string | null>
}

export type TabSide = 'before' | 'after'
