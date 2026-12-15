// A file of the open project, or the profile's settings, shown in the strip and the pane under it. Other kinds join this union as they are ported.
export type Tab =
  | { kind: 'doc'; id: string; root: string; path: string }
  | { kind: 'settings'; id: 'settings' }
  | { kind: 'inbox'; id: 'inbox' }
  | { kind: 'project-settings'; id: 'project-settings' }

export interface OpenTabs {
  tabsByProject: Record<string, Tab[]> // Keyed by the project's folder.
  activeByProject: Record<string, string | null>
}

export type TabSide = 'before' | 'after'
