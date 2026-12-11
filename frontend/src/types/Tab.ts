import type { DocRef, DocRoot } from './Doc'

// A terminal with no agent is a plain shell. It starts in its root's checkout, and in the project's folder when it has no root. Mother's terminal runs the agent the profile chose for it.
export type Tab =
  | { kind: 'terminal'; id: string; agent?: string; root?: DocRoot; mother?: boolean }
  | ({ kind: 'doc'; id: string } & DocRef)
  | { kind: 'automation'; id: string; name: string; root?: undefined }
  | { kind: 'procedure'; id: string; name: string; root?: undefined }
  | { kind: 'inbox'; id: string; root?: undefined }

export type DocTab = Extract<Tab, { kind: 'doc' }>

export type TabKindName = Tab['kind']

// A tab named for a file of the project's that it edits, rather than for a path.
export type NamedTabKind = 'automation' | 'procedure'

export interface OpenTabs {
  tabsByScope: Record<string, Tab[]>
  activeByScope: Record<string, string | null>
  // The checkout whose tabs each project's strip shows: the one last chosen.
  rootByScope: Record<string, DocRoot>
  // The tab last on show in each checkout of each project, to go back to.
  activeByRoot: Record<string, Record<string, string>>
}
