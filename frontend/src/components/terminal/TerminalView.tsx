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
    <div className="relative min-h-0 flex-1">
      {/* A click on the padding around xterm's surface should still reach the shell. */}
      <div className="absolute inset-0 px-inset py-1" ref={host} onMouseDown={shell.focus} />
      {shell.reconnecting && (
        <p className="absolute right-2 bottom-1 text-xs text-fg/50" role="status">
          reconnecting to the shell…
        </p>
      )}
    </div>
  )
}
