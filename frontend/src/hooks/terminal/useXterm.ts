'use client'

import '@xterm/xterm/css/xterm.css'
import type { Terminal } from '@xterm/xterm'
import { useEffect, useRef, type RefObject } from 'react'
import type { SocketConnection } from '@/api/ReconnectingSocket'
import type { TerminalClientMessage } from '@/types/Terminal'
import type { Theme } from '@/types/Theme'
import { terminalThemeOf } from '@/utils/core/Themes'

const FONT_FAMILY = "ui-monospace, 'SF Mono', Menlo, monospace"

interface XtermOptions {
  session: string
  theme: Theme
  acceptsInput: boolean
  // Whether it takes the keyboard once it has opened on show.
  takesFocus: boolean
  connect: (terminal: Terminal, resizeToHost: () => void) => SocketConnection<TerminalClientMessage>
}

// An xterm terminal in the host element, attached to the socket connect opens, for as long as the session stays the same.
export function useXterm(host: RefObject<HTMLDivElement | null>, { session, theme, acceptsInput, takesFocus, connect }: XtermOptions) {
  const terminalRef = useRef<Terminal | null>(null)
  const latest = useRef({ theme, acceptsInput, takesFocus, connect })
  latest.current = { theme, acceptsInput, takesFocus, connect }

  useEffect(() => {
    const node = host.current
    if (!node) return
    let unmounted = false
    let dispose: (() => void) | null = null

    void (async () => {
      const [{ Terminal }, { FitAddon }] = await Promise.all([import('@xterm/xterm'), import('@xterm/addon-fit')])
      if (unmounted) return

      const { theme: themeNow, acceptsInput: takesInput, connect: connectNow } = latest.current
      // A line height of 1, so box-drawing characters join up between rows.
      const terminal = new Terminal({
        theme: terminalThemeOf(themeNow),
        fontFamily: FONT_FAMILY,
        fontSize: 12,
        lineHeight: 1,
        disableStdin: !takesInput,
        cursorBlink: takesInput,
      })
      const fit = new FitAddon()
      terminal.loadAddon(fit)
      terminal.open(node)
      // Fitted before connecting: the shell draws its first prompt at the size the pty is made at.
      if (node.clientWidth && node.clientHeight) fit.fit()

      // A hidden terminal measures zero, which xterm reads as one column.
      const resizeToHost = () => {
        if (!node.clientHeight) return
        fit.fit()
        connection.send({ type: 'resize', cols: terminal.cols, rows: terminal.rows })
      }
      const connection = connectNow(terminal, resizeToHost)
      if (takesInput) terminal.onData((data) => connection.send({ type: 'input', data }))

      const observer = new ResizeObserver(resizeToHost)
      observer.observe(node)
      terminalRef.current = terminal
      if (latest.current.takesFocus && node.clientHeight) terminal.focus()

      dispose = () => {
        observer.disconnect()
        connection.close()
        terminal.dispose()
        terminalRef.current = null
      }
    })()

    return () => {
      unmounted = true
      dispose?.()
    }
  }, [session])

  useEffect(() => {
    if (terminalRef.current) terminalRef.current.options.theme = terminalThemeOf(theme)
  }, [theme])

  return terminalRef
}
