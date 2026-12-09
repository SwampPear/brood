import { isRecord } from './Records'
import { parseStored } from './Stored'
import { isProjectScope } from './Scopes'

// The bottom panel holds a plain shell and one of each agent, every one a shell of its own: 'shell' or an agent's id.
export type PanelKind = string

export const panelKindsOf = (agentIds: string[]): PanelKind[] => ['shell', ...agentIds]

export const newPanelShell = () => `panel:${crypto.randomUUID()}`

export function parseStoredPanelShells(stored: string | null): Record<string, string> {
  const parsed = parseStored(stored)
  if (!isRecord(parsed)) return {}
  return Object.fromEntries(
    Object.entries(parsed).filter((entry): entry is [string, string] => isProjectScope(entry[0]) && typeof entry[1] === 'string'),
  )
}

// The plain shell keeps the panel's own name, so a panel saved before agents had a place in it comes back to the same shell.
export const panelShellOf = (panel: string, kind: PanelKind) => (kind === 'shell' ? panel : `${panel}:${kind}`)
