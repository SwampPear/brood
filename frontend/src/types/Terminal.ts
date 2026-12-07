import type { AgentId } from './Agent'

export type TerminalClientMessage = { type: 'input'; data: string } | { type: 'resize'; cols: number; rows: number }

// `ready` comes first on every connection; `resumed` is false for a new shell, whether the first or one standing in for a shell that is gone.
export type TerminalServerMessage =
  | { type: 'ready'; session: string; resumed: boolean }
  | { type: 'output'; data: string }
  | { type: 'exit'; code: number }

// What a new shell is opened with, asked again on every reconnect since a shell that is gone is replaced by a new one.
export interface TerminalOpening {
  project: string
  agent?: AgentId
  scheme: 'light' | 'dark'
}

export interface TerminalSize {
  cols: number
  rows: number
}

// The close codes the server ends a socket with when reconnecting would not help.
export const TERMINAL_TAKEN = 4000
export const TERMINAL_ENDED = 4001
export const TERMINAL_REFUSED = 4004
