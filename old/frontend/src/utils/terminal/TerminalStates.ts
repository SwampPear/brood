import type { DocRoot } from '@/types/Doc'
import type { Tab } from '@/types/Tab'
import type { TerminalChange, TerminalState } from '@/types/Terminal'
import type { PanelSession } from '@/utils/terminal/PanelShells'
import { withoutKey } from '@/utils/core/Records'
import { layoutOf, sessionsOf } from '@/utils/terminal/PaneLayout'

export interface RootStatus {
  state: TerminalState
  label: string
}

// The state that most needs the person comes first, and a root shows it.
const BY_URGENCY: TerminalState[] = ['waiting', 'working', 'idle']

// A shell not heard from yet has said nothing, so it is idle.
export const stateOf = (states: Record<string, TerminalState>, session: string): TerminalState => states[session] ?? 'idle'

// A split tab shows the state of the pane that most needs the person.
export const mostUrgentOf = (states: Record<string, TerminalState>, sessions: string[]): TerminalState =>
  BY_URGENCY.find((state) => sessions.some((session) => stateOf(states, session) === state)) ?? 'idle'

export const withTerminalChange = (states: Record<string, TerminalState>, session: string, change: TerminalChange): Record<string, TerminalState> =>
  change === 'gone' ? withoutKey(states, session) : { ...states, [session]: change }

// What each root's terminals are doing, for the roots that have any open. A bottom panel's shell counts once it has been heard from, since a panel starts an agent only when it is picked.
export function rootStatuses(
  tabs: Tab[],
  states: Record<string, TerminalState>,
  panelSessions: PanelSession[],
): Partial<Record<DocRoot, RootStatus>> {
  const byRoot: Partial<Record<DocRoot, TerminalState[]>> = {}
  for (const tab of tabs) {
    if (tab.kind === 'terminal' && tab.root !== undefined)
      (byRoot[tab.root] ??= []).push(...sessionsOf(layoutOf(tab)).map((session) => stateOf(states, session)))
  }
  for (const { root, session } of panelSessions) {
    if (session in states) (byRoot[root] ??= []).push(states[session]!)
  }
  return Object.fromEntries(
    Object.entries(byRoot).map(([root, held]) => {
      const counts = BY_URGENCY.map((state) => [state, held!.filter((one) => one === state).length] as const).filter(([, count]) => count > 0)
      return [root, { state: counts[0][0], label: counts.map(([state, count]) => `${count} ${state}`).join(', ') }]
    }),
  )
}
