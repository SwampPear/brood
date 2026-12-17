import type { FromShell, ShellOpening, ToShell } from '@/types/Terminal'
import { apiUrl, deleteJson } from '@/utils/core/Api'
import { openReconnectingSocket, type SocketHandlers } from '@/utils/core/ReconnectingSocket'

// The shells this page knows to be new or has been attached to. Any other was restored from a page before this one, so it is expected to be running still.
const seenHere = new Set<string>()

export function newSession(): string {
  const session = crypto.randomUUID()
  seenHere.add(session)
  return session
}

// Whether a shell is one this page should find running, asked once as it attaches.
export function isExpectedRunning(session: string): boolean {
  const expected = !seenHere.has(session)
  seenHere.add(session)
  return expected
}

export function connectShell(opening: () => ShellOpening, size: () => { cols: number; rows: number }, handlers: SocketHandlers<FromShell>) {
  return openReconnectingSocket<ToShell, FromShell>(() => {
    const { session, project, root, agent, resumeOnly = false, dark } = opening()
    const { cols, rows } = size()
    const query = new URLSearchParams({
      session,
      project,
      root,
      resume_only: String(resumeOnly),
      dark: String(dark),
      cols: String(cols),
      rows: String(rows),
      ...(agent && { agent }),
    })
    return `${apiUrl('/api/terminals/socket').replace(/^http/, 'ws')}?${query}`
  }, handlers)
}

// Its failure is already in the log bar, and the tab that asked is gone.
export function endShell(session: string) {
  deleteJson(`/api/terminals?session=${encodeURIComponent(session)}`).catch(() => {})
}
