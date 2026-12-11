'use client'

import '@xterm/xterm/css/xterm.css'
import { useEffect, useRef, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRoot } from '@/types/Doc'
import { TERMINAL_ENDED, TERMINAL_TAKEN } from '@/types/Terminal'
import { isShellExpected, forgetShell, rememberShell } from '@/utils/KnownShells'
import { SAND, terminalThemeOf, themeOf } from '@/utils/Themes'

export const FONT_FAMILY = "ui-monospace, 'SF Mono', Menlo, monospace"

interface TerminalHandle {
  fit: () => void
  focus: () => void
  paint: (theme: ReturnType<typeof terminalThemeOf>) => void
}

// One shell, kept attached while it is hidden: unmounting lets go of the socket, and only closing its tab ends the shell.
interface TerminalSessionProps {
  name: string
  // Where a new shell opens if this one is gone.
  project: string
  root?: DocRoot
  // Started in a new shell; a shell already running is left as it is.
  terminalAgent?: string
  mother?: boolean
  active: boolean
  onExit: () => void
}

export const dim = (line: string) => `\r\n\x1b[2m— ${line} —\x1b[0m\r\n`

export function TerminalSession({ name, project, root, terminalAgent, mother, active, onExit }: TerminalSessionProps) {
  const theme = themeOf(useWorkspace().profile?.theme ?? SAND.id)
  const host = useRef<HTMLDivElement>(null)
  const handle = useRef<TerminalHandle | null>(null)
  const [reconnecting, setReconnecting] = useState(false)
  const exited = useRef(onExit)
  exited.current = onExit
  const opening = useRef({ project, root, terminalAgent, mother, scheme: theme.scheme })
  opening.current = { project, root, terminalAgent, mother, scheme: theme.scheme }
  const themeNow = useRef(theme)
  themeNow.current = theme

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
        theme: terminalThemeOf(themeNow.current),
        fontFamily: FONT_FAMILY,
        fontSize: 12,
        lineHeight: 1,
        cursorBlink: true,
      })
      const fit = new FitAddon()
      terminal.loadAddon(fit)
      terminal.open(node)
      // Fitted before connecting: the shell draws its first prompt at the size the pty is made at.
      if (node.clientWidth && node.clientHeight) fit.fit()

      let expecting = isShellExpected(name)
      rememberShell(name)
      // A hidden terminal measures zero, which xterm reads as one column.
      const resize = () => {
        if (!node.clientHeight) return
        fit.fit()
        connection.send({ type: 'resize', cols: terminal.cols, rows: terminal.rows })
      }

      const ended = () => {
        forgetShell(name)
        connection.close()
        exited.current()
      }
      const connection = broodApi.terminal(
        name,
        () => opening.current,
        () => ({ cols: terminal.cols, rows: terminal.rows }),
        {
          onMessage(message) {
            if (message.type === 'exit') ended()
            else if (message.type === 'ready') {
              if (expecting && !message.resumed) terminal.write(dim('the shell this was attached to is gone; this is a new one'))
              expecting = true
              resize()
            } else terminal.write(message.data)
          },
          onLive: (live) => setReconnecting(!live),
          onClosedForGood(code, reason) {
            setReconnecting(false)
            if (code === TERMINAL_ENDED) ended()
            else if (code === TERMINAL_TAKEN) terminal.write(dim('this shell is open in another window now'))
            else terminal.write(dim(reason || 'brood could not open this shell'))
          },
        },
      )
      terminal.onData((data) => connection.send({ type: 'input', data }))

      const observer = new ResizeObserver(resize)
      observer.observe(node)
      handle.current = {
        fit: resize,
        focus: () => terminal.focus(),
        paint: (colors) => {
          terminal.options.theme = colors
        },
      }
      if (node.clientHeight) terminal.focus()

      dispose = () => {
        observer.disconnect()
        connection.close()
        terminal.dispose()
        handle.current = null
      }
    })()

    return () => {
      unmounted = true
      dispose?.()
    }
  }, [name])

  useEffect(() => {
    if (active) handle.current?.focus()
  }, [active])

  useEffect(() => {
    handle.current?.paint(terminalThemeOf(theme))
  }, [theme])

  return (
    <div className="relative min-h-0 flex-1" hidden={!active}>
      {/* A click on the padding around xterm's surface should still reach the shell. */}
      <div className="absolute inset-0 px-2 py-1" ref={host} onMouseDown={() => handle.current?.focus()} />
      {reconnecting && (
        <p className="absolute right-2 bottom-1 m-0 text-xs text-ink/50" role="status">
          reconnecting to the shell…
        </p>
      )}
    </div>
  )
}
