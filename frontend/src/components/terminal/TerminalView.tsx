'use client'

import { useRef } from 'react'
import { useProfiles } from '@/hooks/profile/useProfiles'
import { useShell } from '@/hooks/terminal/useShell'
import type { TerminalAgentId } from '@/types/Terminal'
import { themeOf } from '@/utils/profile/Themes'

interface TerminalViewProps {
  session: string
  project: string // Where a new shell opens if this one is gone.
  root: string
  agent?: TerminalAgentId
  resumeOnly?: boolean
  focused: boolean
  onExit: () => void
}

// One shell, kept attached while it is hidden.
export function TerminalView(props: TerminalViewProps) {
  const theme = themeOf(useProfiles().profile?.theme)
  const host = useRef<HTMLDivElement>(null)
  const shell = useShell(host, { ...props, theme })

  return (
    <div
      className="relative min-h-0 flex-1"
      onMouseDown={(event) => {
        if (event.target !== event.currentTarget) return
        event.preventDefault() // A click on the space around xterm would otherwise take the keyboard from the shell.
        shell.focus()
      }}
    >
      {/* Inset rather than padded: xterm fits its rows to this element's whole size, padding included. */}
      <div className="absolute inset-pad" ref={host} />
      {shell.reconnecting && (
        <p className="absolute right-2 bottom-1 text-xs text-fg/50" role="status">
          reconnecting to the shell…
        </p>
      )}
    </div>
  )
}
