'use client'

import '@xterm/xterm/css/xterm.css'
import { useEffect, useRef } from 'react'
import { broodApi } from '@/api/BroodApi'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { TERMINAL_ENDED, TERMINAL_TAKEN } from '@/types/Terminal'
import { SAND, terminalThemeOf, themeOf } from '@/utils/core/Themes'
import { dim, FONT_FAMILY } from './TerminalSession'

interface TerminalWatchProps {
  session: string
  label: string
  active: boolean
}

// A shell somebody else runs, such as an agent's terminal agent, shown as it works and never typed into. What it said stays on show once it has ended.
export function TerminalWatch({ session, label, active }: TerminalWatchProps) {
  const theme = themeOf(useWorkspace().profile?.theme ?? SAND.id)
  const host = useRef<HTMLDivElement>(null)
  const paint = useRef<((colors: ReturnType<typeof terminalThemeOf>) => void) | null>(null)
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

      const terminal = new Terminal({
        theme: terminalThemeOf(themeNow.current),
        fontFamily: FONT_FAMILY,
        fontSize: 12,
        lineHeight: 1,
        disableStdin: true,
        cursorBlink: false,
      })
      const fit = new FitAddon()
      terminal.loadAddon(fit)
      terminal.open(node)
      if (node.clientWidth && node.clientHeight) fit.fit()

      // A hidden terminal measures zero, which xterm reads as one column.
      const resize = () => {
        if (!node.clientHeight) return
        fit.fit()
        connection.send({ type: 'resize', cols: terminal.cols, rows: terminal.rows })
      }
      const ended = () => {
        connection.close()
        terminal.write(dim('this terminal agent has finished'))
      }
      const connection = broodApi.watchTerminal(session, () => ({ cols: terminal.cols, rows: terminal.rows }), {
        onMessage(message) {
          if (message.type === 'exit') ended()
          else if (message.type === 'ready') resize()
          else terminal.write(message.data)
        },
        onLive: () => {},
        onClosedForGood(code, reason) {
          if (code === TERMINAL_ENDED) terminal.write(dim('this terminal agent has finished'))
          else if (code === TERMINAL_TAKEN) terminal.write(dim('this terminal agent is being watched in another window now'))
          else terminal.write(dim(reason || 'brood could not show this terminal agent'))
        },
      })

      const observer = new ResizeObserver(resize)
      observer.observe(node)
      paint.current = (colors) => {
        terminal.options.theme = colors
      }

      dispose = () => {
        observer.disconnect()
        connection.close()
        terminal.dispose()
        paint.current = null
      }
    })()

    return () => {
      unmounted = true
      dispose?.()
    }
  }, [session])

  useEffect(() => {
    paint.current?.(terminalThemeOf(theme))
  }, [theme])

  return (
    <div className="relative min-h-0 flex-1" hidden={!active} role="tabpanel" aria-label={label}>
      <div className="absolute inset-0 px-inset py-1" ref={host} />
    </div>
  )
}
