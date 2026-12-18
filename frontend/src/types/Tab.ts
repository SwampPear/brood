import type { TerminalAgentId } from './Terminal'

// A file of the open project, a shell in one of its roots, or a page of the app's own, shown in the strip and the pane under it. Other kinds join this union as they are ported.
export type Tab =
  | { kind: 'doc'; id: string; root: string; path: string }
  | { kind: 'terminal'; id: string; root: string; agent?: TerminalAgentId; layout?: PaneLayout; watching?: string } // Its id is its shell's session; its root and agent are what a new shell opens as. One that is watching a shell opened elsewhere, by the name it gives, neither opens nor ends it.
  | { kind: 'settings'; id: 'settings' }
  | { kind: 'inbox'; id: 'inbox' }
  | { kind: 'automations'; id: 'automations' }
  | { kind: 'project-settings'; id: 'project-settings' }

export type SplitDirection = 'right' | 'down'

// What a split terminal tab shows: one shell, by its session, or two sides with the first taking the ratio of the space. A tab never split has no layout, and its agent is the shell's that has the tab's id.
export type PaneLayout = string | { direction: SplitDirection; ratio: number; first: PaneLayout; second: PaneLayout }

export type TabOf<Kind extends Tab['kind']> = Extract<Tab, { kind: Kind }>

export interface OpenTabs {
  tabsByProject: Record<string, Tab[]> // Keyed by the project's folder.
  activeByProject: Record<string, string | null>
  checkoutByProject: Record<string, string> // The root of the checkout chosen last, absent until one is.
  activeByCheckout: Record<string, Record<string, string>> // By project and then root, the tab last on show in each checkout.
}

export type TabSide = 'before' | 'after'
