import type { TerminalAgentId } from './Terminal'

export type PanelKind = 'shell' | TerminalAgentId

// A checkout's bottom terminal: a plain shell and any agents beside it, one of them on show. It is there only while it has a session.
export interface Panel {
  open: boolean
  root: string // Where its shells open.
  kind: PanelKind // The one on show.
  sessions: Partial<Record<PanelKind, string>>
}

export type Panels = Record<string, Record<string, Panel>> // Keyed by the project's folder, and then by the checkout's root.
