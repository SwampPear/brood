export type TerminalAgentId = 'claude' | 'muse' | 'codex'

// A program a terminal can open as, as the daemon lists it.
export interface TerminalAgent {
  id: TerminalAgentId
  defaultCommand: string
  models: string[] // Offered for an agent run on it, each as its --model takes it.
}

export type ShellState = 'waiting' | 'working' | 'idle' // Waiting is for the person: its program rang the bell and nobody has typed since.

export interface RunningShell {
  session: string
  state: ShellState
}

export type ToShell = { type: 'input'; data: string } | { type: 'resize'; cols: number; rows: number }

// `ready` comes first on every connection; `resumed` is false for a new shell, the first or one standing in for a shell that is gone.
export type FromShell = { type: 'ready'; resumed: boolean } | { type: 'output'; data: string } | { type: 'exit'; code: number }

// What a new shell is opened with; one already running is left as it is.
export interface ShellOpening {
  session: string
  project: string // The project's folder.
  root: string
  agent?: TerminalAgentId // Left out, the shell runs nothing of its own.
  resumeOnly?: boolean // Refused when the session has no shell, rather than given a new one.
  dark: boolean
}

// The close codes the daemon ends a socket with when coming back would not help. A refusal carries its reason.
export const SHELL_TAKEN = 4000
export const SHELL_ENDED = 4001
