'use client'

import { useRef } from 'react'
import { broodApi } from '@/api/BroodApi'
import { useXterm } from '@/hooks/terminal/useXterm'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { TERMINAL_ENDED, TERMINAL_TAKEN } from '@/types/Terminal'
import { dim } from './TerminalSession'

interface TerminalWatchProps {
  session: string
  label: string
  active: boolean
}

// A shell somebody else runs, such as an agent's terminal agent, shown as it works and never typed into. What it said stays on show once it has ended.
export function TerminalWatch({ session, label, active }: TerminalWatchProps) {
  const theme = useWorkspace().theme
  const host = useRef<HTMLDivElement>(null)

  useXterm(host, {
    session,
    theme,
    acceptsInput: false,
    takesFocus: false,
    connect(terminal, resizeToHost) {
      const ended = () => {
        connection.close()
        terminal.write(dim('this terminal agent has finished'))
      }
      const connection = broodApi.watchTerminal(session, () => ({ cols: terminal.cols, rows: terminal.rows }), {
        onMessage(message) {
          if (message.type === 'exit') ended()
          else if (message.type === 'ready') resizeToHost()
          else terminal.write(message.data)
        },
        onLive: () => {},
        onClosedForGood(code, reason) {
          if (code === TERMINAL_ENDED) terminal.write(dim('this terminal agent has finished'))
          else if (code === TERMINAL_TAKEN) terminal.write(dim('this terminal agent is being watched in another window now'))
          else terminal.write(dim(reason || 'brood could not show this terminal agent'))
        },
      })
      return connection
    },
  })

  return (
    <div className="relative min-h-0 flex-1" hidden={!active} role="tabpanel" aria-label={label}>
      <div className="absolute inset-0 px-inset py-1" ref={host} />
    </div>
  )
}
