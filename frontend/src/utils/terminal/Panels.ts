import type { Panel, PanelKind, Panels } from '@/types/Panel'
import { isRecord } from '@/utils/core/Records'
import { parseStored } from '@/utils/core/Stored'
import { isTerminalAgentId, TERMINAL_AGENT_IDS, TERMINAL_AGENT_LOOKS } from './TerminalAgents'

export const PANEL_KINDS: PanelKind[] = ['shell', ...TERMINAL_AGENT_IDS]

export const panelLookOf = (kind: PanelKind) => (kind === 'shell' ? { label: 'Shell', icon: 'terminal' as const } : TERMINAL_AGENT_LOOKS[kind])

const withPanel = (panels: Panels, project: string, root: string, panel: Panel): Panels => ({
  ...panels,
  [project]: { ...panels[project], [root]: panel },
})

// Shows or hides a checkout's panel, which starts with a plain shell.
export function withPanelToggled(panels: Panels, project: string, root: string, newSession: () => string): Panels {
  const panel = panels[project]?.[root]
  const toggled: Panel = panel ? { ...panel, open: !panel.open } : { open: true, root, kind: 'shell', sessions: { shell: newSession() } }
  return withPanel(panels, project, root, toggled)
}

// An agent starts when it is picked, not when the panel opens: nobody wants one started because they wanted a shell.
export function withKindPicked(panels: Panels, project: string, root: string, kind: PanelKind, newSession: () => string): Panels {
  const panel = panels[project]?.[root]
  if (!panel) return panels
  const sessions = { ...panel.sessions, [kind]: panel.sessions[kind] ?? newSession() }
  return withPanel(panels, project, root, { ...panel, kind, sessions })
}

// A checkout's panel is dropped with it when it is deleted, and a project with none left has no entry.
export function withCheckoutPanelDropped(panels: Panels, project: string, root: string): Panels {
  const { [root]: dropped, ...rest } = panels[project] ?? {}
  return Object.keys(rest).length === 0 ? withPanelMoved(panels, project, null) : { ...panels, [project]: rest }
}

// The panel goes with the last of its shells.
export function withPanelShellGone(panels: Panels, project: string, root: string, session: string): Panels {
  const panel = panels[project]?.[root]
  if (!panel) return panels
  const sessions = Object.fromEntries(Object.entries(panel.sessions).filter(([, one]) => one !== session)) as Panel['sessions']
  const left = PANEL_KINDS.filter((kind) => sessions[kind] !== undefined)
  if (left.length === 0) return withCheckoutPanelDropped(panels, project, root)
  return withPanel(panels, project, root, { ...panel, sessions, kind: left.includes(panel.kind) ? panel.kind : left[0] })
}

// A project's panels follow it to the folder it was renamed to, or are dropped with it when it is deleted.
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
  return Object.fromEntries(
    Object.entries(parsed).flatMap(([project, kept]) => {
      if (isPanel(kept)) return [[project, { [kept.root]: kept }]] // Saved when a project had one panel.
      const byRoot = isRecord(kept) ? Object.entries(kept).filter((entry): entry is [string, Panel] => isPanel(entry[1])) : []
      return byRoot.length > 0 ? [[project, Object.fromEntries(byRoot)]] : []
    }),
  )
}
