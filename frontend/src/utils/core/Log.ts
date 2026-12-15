export interface LogEntry {
  message: string
  at: number
}

const KEPT = 100
const listeners = new Set<() => void>()
let entries: readonly LogEntry[] = []

function set(next: readonly LogEntry[]) {
  entries = next
  for (const listener of listeners) listener()
}

export const logError = (message: string) => set([...entries, { message, at: Date.now() }].slice(-KEPT))

export const clearLog = () => set([])

export const readLog = () => entries

export function subscribeLog(listener: () => void) {
  listeners.add(listener)
  return () => void listeners.delete(listener)
}
