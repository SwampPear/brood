import { AGENT_IDS, type AgentId } from '@/types/Agent'

// The bottom panel holds a plain shell and one of each agent, every one a shell of its own.
export type PanelKind = 'shell' | AgentId

export const PANEL_KINDS: PanelKind[] = ['shell', ...AGENT_IDS]

export const newPanelShell = () => `panel:${crypto.randomUUID()}`

export function parseStoredPanelShells(stored: string | null): Record<string, string> {
  try {
    const parsed: unknown = JSON.parse(stored ?? 'null')
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return {}
    return Object.fromEntries(Object.entries(parsed).filter((entry): entry is [string, string] => typeof entry[1] === 'string'))
  } catch {
    return {}
  }
}

// The plain shell keeps the panel's own name, so a panel saved before agents had a place in it comes back to the same shell.
export const panelShellOf = (panel: string, kind: PanelKind) => (kind === 'shell' ? panel : `${panel}:${kind}`)
