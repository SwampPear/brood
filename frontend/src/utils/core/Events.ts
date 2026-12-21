import type { DaemonEvent } from '@/types/Event'
import { apiUrl } from '@/utils/core/Api'

type Listener = (event: DaemonEvent) => void

const listeners = new Set<Listener>()
let source: EventSource | null = null

function connect() {
  const connection = new EventSource(apiUrl('/api/events'))
  let opened = false
  // A connection that was lost and came back may have missed events, so it says `resync` when it does.
  connection.onopen = () => {
    if (opened) for (const listener of listeners) listener({ type: 'resync' })
    opened = true
  }
  connection.onmessage = (message) => {
    for (const listener of listeners) listener(JSON.parse(message.data))
  }
  return connection
}

// Follows what the daemon says changed, over one connection however many listen; it is closed with the last of them.
export function onDaemonEvent(listener: Listener) {
  listeners.add(listener)
  source ??= connect()
  return () => {
    listeners.delete(listener)
    if (listeners.size === 0) {
      source?.close()
      source = null
    }
  }
}
