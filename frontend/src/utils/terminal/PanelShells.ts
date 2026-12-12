import { PROJECT_ROOT, type DocRoot } from '@/types/Doc'
import { isRoot, withRepoRenamed } from '@/utils/doc/Roots'
import { isRecord } from '@/utils/core/Records'
import { parseStored } from '@/utils/core/Stored'
import { isProjectScope } from '@/utils/core/Scopes'

// The bottom panel holds a plain shell and one of each agent, every one a shell of its own: 'shell' or an agent's id.
export type PanelKind = string

// A project has a panel for each checkout, as it has tabs for each. A project with no repository has one, filed under its own root.
export type ByCheckout<Value> = Record<string, Partial<Record<DocRoot, Value>>>

export const panelKindsOf = (terminalAgentIds: string[]): PanelKind[] => ['shell', ...terminalAgentIds]

export const newPanelShell = () => `panel:${crypto.randomUUID()}`

export const checkoutsOf = <Value>(record: ByCheckout<Value>, scope: string) => Object.entries(record[scope] ?? {}) as [DocRoot, Value][]

export const withCheckout = <Value>(record: ByCheckout<Value>, scope: string, root: DocRoot, value: Value): ByCheckout<Value> => ({
  ...record,
  [scope]: { ...record[scope], [root]: value },
})

export const withoutCheckouts = <Value>(record: ByCheckout<Value>, scope: string, roots: DocRoot[]): ByCheckout<Value> =>
  scope in record ? { ...record, [scope]: Object.fromEntries(checkoutsOf(record, scope).filter(([root]) => !roots.includes(root))) } : record

export const withCheckoutsRenamed = <Value>(record: ByCheckout<Value>, scope: string, from: string, to: string): ByCheckout<Value> =>
  scope in record
    ? { ...record, [scope]: Object.fromEntries(checkoutsOf(record, scope).map(([root, value]) => [withRepoRenamed(root, from, to), value])) }
    : record

// A panel saved before panels had a checkout is a bare name, filed under the project's own root: its shell runs in the project's folder.
export function parseStoredPanelShells(stored: string | null): ByCheckout<string> {
  const parsed = parseStored(stored)
  if (!isRecord(parsed)) return {}
  const byCheckout = (saved: unknown) => (typeof saved === 'string' ? { [PROJECT_ROOT]: saved } : isRecord(saved) ? saved : {})
  const panelsOf = (saved: unknown) =>
    Object.entries(byCheckout(saved)).filter((entry): entry is [DocRoot, string] => isRoot(entry[0]) && typeof entry[1] === 'string')
  return Object.fromEntries(
    Object.entries(parsed)
      .filter(([scope, saved]) => isProjectScope(scope) && panelsOf(saved).length > 0)
      .map(([scope, saved]) => [scope, Object.fromEntries(panelsOf(saved))]),
  )
}

// The plain shell keeps the panel's own name, so a panel saved before agents had a place in it comes back to the same shell.
export const panelShellOf = (panel: string, kind: PanelKind) => (kind === 'shell' ? panel : `${panel}:${kind}`)

export interface PanelSession {
  root: DocRoot
  session: string
}

// Every shell a project's panels could be running, by checkout. The project's own root is left out, since it has no row to show a state on.
export const panelSessionsOf = (panelShells: ByCheckout<string>, scope: string, kinds: PanelKind[]): PanelSession[] =>
  checkoutsOf(panelShells, scope)
    .filter(([root]) => root !== PROJECT_ROOT)
    .flatMap(([root, panel]) => kinds.map((kind) => ({ root, session: panelShellOf(panel, kind) })))
