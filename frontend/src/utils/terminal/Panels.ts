import type { Panel, PanelKind, Panels } from '@/types/Panel'
import { isRecord } from '@/utils/core/Records'
import { parseStored } from '@/utils/core/Stored'
import { isTerminalAgentId, TERMINAL_AGENT_IDS, TERMINAL_AGENT_LOOKS } from './TerminalAgents'

export const PANEL_KINDS: PanelKind[] = ['shell', ...TERMINAL_AGENT_IDS]

export const panelLookOf = (kind: PanelKind) => (kind === 'shell' ? { label: 'Shell', icon: 'terminal' as const } : TERMINAL_AGENT_LOOKS[kind])

// Shows or hides a project's panel, which starts with a plain shell.
export function withPanelToggled(panels: Panels, project: string, root: string, newSession: () => string): Panels {
  const panel = panels[project]
  const toggled: Panel = panel ? { ...panel, open: !panel.open } : { open: true, root, kind: 'shell', sessions: { shell: newSession() } }
  return { ...panels, [project]: toggled }
}

// An agent starts when it is picked, not when the panel opens: nobody wants one started because they wanted a shell.
export function withKindPicked(panels: Panels, project: string, kind: PanelKind, newSession: () => string): Panels {
  const panel = panels[project]
  if (!panel) return panels
  const sessions = { ...panel.sessions, [kind]: panel.sessions[kind] ?? newSession() }
  return { ...panels, [project]: { ...panel, kind, sessions } }
}

// The panel goes with the last of its shells.
export function withPanelShellGone(panels: Panels, project: string, session: string): Panels {
  const panel = panels[project]
  if (!panel) return panels
  const sessions = Object.fromEntries(Object.entries(panel.sessions).filter(([, one]) => one !== session)) as Panel['sessions']
  const left = PANEL_KINDS.filter((kind) => sessions[kind] !== undefined)
  if (left.length === 0) return withPanelMoved(panels, project, null)
  return { ...panels, [project]: { ...panel, sessions, kind: left.includes(panel.kind) ? panel.kind : left[0] } }
}

// A project's panel follows it to the folder it was renamed to, or is dropped with it when it is deleted.
export function withPanelMoved(panels: Panels, from: string, to: string | null): Panels {
  const { [from]: moving, ...rest } = panels
  return to === null || !moving ? rest : { ...rest, [to]: moving }
}

const isKind = (value: unknown): value is PanelKind => value === 'shell' || isTerminalAgentId(value)

const isPanel = (value: unknown): value is Panel =>
  isRecord(value) &&
  typeof value.open === 'boolean' &&
  typeof value.root === 'string' &&
  isRecord(value.sessions) &&
  Object.entries(value.sessions).every(([kind, session]) => isKind(kind) && typeof session === 'string') &&
  isKind(value.kind) &&
  value.kind in value.sessions

export function parseStoredPanels(stored: string | null): Panels {
  const parsed = parseStored(stored)
  if (!isRecord(parsed)) return {}
  return Object.fromEntries(Object.entries(parsed).filter((entry): entry is [string, Panel] => isPanel(entry[1])))
}
