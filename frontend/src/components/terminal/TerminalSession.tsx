'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { useXterm } from '@/hooks/terminal/useXterm'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRoot } from '@/types/Doc'
import { TERMINAL_ENDED, TERMINAL_TAKEN } from '@/types/Terminal'
import { isShellExpected, forgetShell, rememberShell } from '@/utils/terminal/KnownShells'

// One shell, kept attached while it is hidden: unmounting lets go of the socket, and only closing its tab ends the shell.
interface TerminalSessionProps {
  name: string
  // Where a new shell opens if this one is gone.
  project: string
  root?: DocRoot
  // Started in a new shell; a shell already running is left as it is.
  terminalAgent?: string
  active: boolean
  // Whether it has the keyboard while it is active, as one of the panes of a split tab does.
  focused?: boolean
  onExit: () => void
}

export const dim = (line: string) => `\r\n\x1b[2m— ${line} —\x1b[0m\r\n`

export function TerminalSession({ name, project, root, terminalAgent, active, focused = true, onExit }: TerminalSessionProps) {
  const theme = useWorkspace().theme
  const host = useRef<HTMLDivElement>(null)
  const [reconnecting, setReconnecting] = useState(false)
  const exited = useRef(onExit)
  exited.current = onExit
  const opening = useRef({ project, root, terminalAgent, scheme: theme.scheme })
  opening.current = { project, root, terminalAgent, scheme: theme.scheme }

  const terminalRef = useXterm(host, {
    session: name,
    theme,
    acceptsInput: true,
    takesFocus: focused,
    connect(terminal, resizeToHost) {
      let expecting = isShellExpected(name)
      rememberShell(name)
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
              resizeToHost()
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
      return connection
    },
  })

  useEffect(() => {
    if (active && focused) terminalRef.current?.focus()
  }, [active, focused])

  return (
    <div className="relative min-h-0 flex-1" hidden={!active}>
      {/* A click on the padding around xterm's surface should still reach the shell. */}
      <div className="absolute inset-0 px-inset py-1" ref={host} onMouseDown={() => terminalRef.current?.focus()} />
      {reconnecting && (
        <p className="absolute right-2 bottom-1 m-0 text-xs text-ink/50" role="status">
          reconnecting to the shell…
        </p>
      )}
    </div>
  )
}
