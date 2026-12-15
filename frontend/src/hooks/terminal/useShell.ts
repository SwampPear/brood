'use client'

import '@xterm/xterm/css/xterm.css'
import type { Terminal } from '@xterm/xterm'
import { useEffect, useRef, useState, type RefObject } from 'react'
import { SHELL_ENDED, SHELL_TAKEN, type ShellOpening } from '@/types/Terminal'
import type { Theme } from '@/types/Theme'
import { terminalPaintOf } from '@/utils/profile/Themes'
import { connectShell, isExpectedRunning } from '@/utils/terminal/Shells'

const FONT_FAMILY = "ui-monospace, 'SF Mono', Menlo, monospace"

const dim = (line: string) => `\r\n\x1b[2m— ${line} —\x1b[0m\r\n`

interface ShellOptions extends Omit<ShellOpening, 'dark'> {
  theme: Theme
  focused: boolean // Whether it is on show with the keyboard in it.
  onExit: () => void
}

// An xterm terminal in the host element, attached to a shell for as long as the session stays the same. Unmounting only lets go of the shell.
export function useShell(host: RefObject<HTMLDivElement | null>, options: ShellOptions) {
  const { session, theme, focused } = options
  const terminalRef = useRef<Terminal | null>(null)
  const [reconnecting, setReconnecting] = useState(false)
  const latest = useRef(options)
  latest.current = options

  useEffect(() => {
    const node = host.current
    if (!node) return
    let unmounted = false
    let dispose: (() => void) | null = null

    void (async () => {
      const [{ Terminal }, { FitAddon }] = await Promise.all([import('@xterm/xterm'), import('@xterm/addon-fit')])
      if (unmounted) return

      // A line height of 1, so box-drawing characters join up between rows.
      const terminal = new Terminal({
        theme: terminalPaintOf(latest.current.theme),
        fontFamily: FONT_FAMILY,
        fontSize: 12,
        lineHeight: 1,
        cursorBlink: true,
      })
      const fit = new FitAddon()
      terminal.loadAddon(fit)
      terminal.open(node)
      // Fitted before connecting: the shell draws its first prompt at the size its pty is made at.
      if (node.clientHeight) fit.fit()

      let expectedRunning = isExpectedRunning(session)
      const connection = connectShell(
        () => ({ ...latest.current, session, dark: latest.current.theme.scheme === 'dark' }),
        () => ({ cols: terminal.cols, rows: terminal.rows }),
        {
          onMessage(message) {
            if (message.type === 'output') terminal.write(message.data)
            else if (message.type === 'exit') ended()
            else {
              // What comes back is the whole of what the shell said, so what is on screen would be there twice.
              if (message.resumed) terminal.reset()
              else if (expectedRunning) terminal.write(dim('the shell this was attached to is gone; this is a new one'))
              expectedRunning = true
              resizeToHost()
            }
          },
          onLive: (live) => setReconnecting(!live),
          onClosedForGood(code, reason) {
            setReconnecting(false)
            if (code === SHELL_ENDED) ended()
            else if (code === SHELL_TAKEN) terminal.write(dim('this shell is open in another window now'))
            else terminal.write(dim(reason || 'brood could not open this shell'))
          },
        },
      )
      const ended = () => {
        connection.close()
        latest.current.onExit()
      }
      // A hidden terminal measures zero, which xterm reads as one column.
      const resizeToHost = () => {
        if (!node.clientHeight) return
        fit.fit()
        connection.send({ type: 'resize', cols: terminal.cols, rows: terminal.rows })
      }
      terminal.onData((data) => connection.send({ type: 'input', data }))
      const observer = new ResizeObserver(resizeToHost)
      observer.observe(node)
      terminalRef.current = terminal
      if (latest.current.focused) terminal.focus()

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
    if (terminalRef.current) terminalRef.current.options.theme = terminalPaintOf(theme)
  }, [theme])

  useEffect(() => {
    if (focused) terminalRef.current?.focus()
  }, [focused])

  return { reconnecting, focus: () => terminalRef.current?.focus() }
}
