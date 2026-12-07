export type TerminalClientMessage = { type: 'input'; data: string } | { type: 'resize'; cols: number; rows: number }

// `ready` comes first on every connection; `resumed` is false for a new shell, whether the first or one standing in for a shell that is gone.
export type TerminalServerMessage =
  | { type: 'ready'; session: string; resumed: boolean }
  | { type: 'output'; data: string }
  | { type: 'exit'; code: number }

export interface TerminalSize {
  cols: number
  rows: number
}

export interface SocketConnection<Send> {
  send: (message: Send) => void
  close: () => void
}
