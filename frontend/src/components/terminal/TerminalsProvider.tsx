'use client'

import type { ReactNode } from 'react'
import { TerminalsContext } from '@/hooks/terminal/useTerminals'
import { useTerminalsState } from '@/hooks/terminal/useTerminalsState'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'

export function TerminalsProvider({ children }: { children: ReactNode }) {
  const workspace = useWorkspace()
  const terminals = useTerminalsState(
    workspace.profile?.name ?? null,
    workspace.scope,
    workspace.scopeChange,
    workspace.agents.map((agent) => agent.id),
  )
  return <TerminalsContext value={terminals}>{children}</TerminalsContext>
}
