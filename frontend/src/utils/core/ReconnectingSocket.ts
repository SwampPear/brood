// Quick at first, since the usual case is a machine that just woke beside a daemon that never went away.
const BACKOFF_MS = [200, 500, 1000, 2000, 5000]

export interface SocketConnection<Send> {
  send: (message: Send) => void
  close: () => void
}

export interface SocketHandlers<Receive> {
  onMessage: (message: Receive) => void
  onLive: (live: boolean) => void
  onClosedForGood: (code: number, reason: string) => void
}

// The application's own close codes, which the daemon sends to say that coming back would not help.
const isFinalClose = (code: number) => code >= 4000 && code < 5000

// A socket that reopens whenever it closes, until `close` is called or the daemon closes it for good. The url is asked for on each attempt, so a reconnect can carry what changed since.
export function openReconnectingSocket<Send, Receive>(url: () => string, handlers: SocketHandlers<Receive>): SocketConnection<Send> {
  let socket: WebSocket | null = null
  let attempts = 0
  let closed = false
  let hasOpened = false
  let timer: ReturnType<typeof setTimeout> | null = null
  // Held only until the first open: input typed while disconnected must not run minutes later into whatever is on screen then.
  const beforeFirstOpen: string[] = []

  const connect = () => {
    timer = null
    const live = new WebSocket(url())
    socket = live
    live.addEventListener('message', (event) => socket === live && handlers.onMessage(JSON.parse(String(event.data))))
    live.addEventListener('open', () => {
      if (socket !== live) return
      attempts = 0
      hasOpened = true
      for (const message of beforeFirstOpen.splice(0)) live.send(message)
      handlers.onLive(true)
    })
    // A connection that fails is closed as well, so the one event covers both.
    live.addEventListener('close', (event) => {
      if (closed || socket !== live) return
      socket = null
      if (isFinalClose(event.code)) {
        closed = true
        handlers.onClosedForGood(event.code, event.reason)
        return
      }
      handlers.onLive(false)
      timer ??= setTimeout(connect, BACKOFF_MS[Math.min(attempts++, BACKOFF_MS.length - 1)])
    })
  }
  connect()

  return {
    send(message) {
      const encoded = JSON.stringify(message)
      if (socket?.readyState === WebSocket.OPEN) socket.send(encoded)
      else if (!hasOpened) beforeFirstOpen.push(encoded)
    },
    close() {
      closed = true
      if (timer) clearTimeout(timer)
      socket?.close()
      socket = null
    },
  }
}
