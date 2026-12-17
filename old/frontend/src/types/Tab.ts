import type { DocRef, DocRoot } from './Doc'
import type { ExtensionSource } from './Extension'

// A terminal with no agent is a plain shell. One never split has no layout, and its shell has the tab's id; the agent is that shell's alone. It starts in its root's checkout, and in the project's folder when it has no root.
// An extension's view carries the title and icon it had when it opened, so the strip can name it before the list of extensions has loaded and after its extension has gone.
export type Tab =
  | { kind: 'terminal'; id: string; agent?: string; root?: DocRoot; layout?: PaneLayout }
  | ({ kind: 'doc'; id: string } & DocRef)
  | { kind: 'agent'; id: string; name: string; root?: undefined }
  | { kind: 'automation'; id: string; name: string; root?: undefined }
  | { kind: 'inbox'; id: string; root?: undefined }
  | { kind: 'extension'; id: string; source: ExtensionSource; extension: string; view: string; title: string; icon: string; root?: DocRoot }

export type TerminalTab = Extract<Tab, { kind: 'terminal' }>

export type SplitDirection = 'right' | 'down'

// What a split terminal tab shows: one shell, by its session, or two sides with the first taking the ratio of the space.
export type PaneLayout = string | { direction: SplitDirection; ratio: number; first: PaneLayout; second: PaneLayout }

export type DocTab = Extract<Tab, { kind: 'doc' }>

export type ExtensionTab = Extract<Tab, { kind: 'extension' }>

export type TabKindName = Tab['kind']

// A tab named for a file of the project's that it edits, rather than for a path.
export type NamedTabKind = 'agent' | 'automation'

export interface OpenTabs {
  tabsByScope: Record<string, Tab[]>
  activeByScope: Record<string, string | null>
  // The checkout whose tabs each project's strip shows: the one last chosen.
  rootByScope: Record<string, DocRoot>
  // The tab last on show in each checkout of each project, to go back to.
  activeByRoot: Record<string, Record<string, string>>
}

export type TabSide = 'before' | 'after'
