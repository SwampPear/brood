import type { DocRoot } from './Doc'
import type { ColorScheme } from './Theme'

export type TerminalClientMessage = { type: 'input'; data: string } | { type: 'resize'; cols: number; rows: number }

// `ready` comes first on every connection; `resumed` is false for a new shell, whether the first or one standing in for a shell that is gone.
export type TerminalServerMessage =
  | { type: 'ready'; session: string; resumed: boolean }
  | { type: 'output'; data: string }
  | { type: 'exit'; code: number }

// What a new shell is opened with, asked again on every reconnect since a shell that is gone is replaced by a new one.
export interface TerminalOpening {
  project: string
  root?: DocRoot
  terminalAgent?: string
  scheme: ColorScheme
}

export interface TerminalSize {
  cols: number
  rows: number
}

// What a shell is doing: working while it keeps writing, waiting from a bell or a notification until something is typed into it, else idle.
export type TerminalState = 'idle' | 'working' | 'waiting'

// A shell that ended is said to be gone, once.
export type TerminalChange = TerminalState | 'gone'

export interface TerminalStateOf {
  session: string
  state: TerminalState
}

// The close codes the server ends a socket with when reconnecting would not help.
export const TERMINAL_TAKEN = 4000
export const TERMINAL_ENDED = 4001
export const TERMINAL_REFUSED = 4004

// The agents and their default commands are the backend's; the page reads them from GET /api/terminal-agents.
export interface TerminalAgentInfo {
  id: string
  defaultCommand: string
  // The models an agent is offered for this terminal agent, each as its --model takes it.
  models: string[]
}
