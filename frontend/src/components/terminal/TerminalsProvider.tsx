'use client'

import type { ReactNode } from 'react'
import { useTabs } from '@/hooks/tabs/useTabs'
import { TerminalsContext } from '@/hooks/terminal/useTerminals'
import { useTerminalsState } from '@/hooks/terminal/useTerminalsState'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { PROJECT_ROOT } from '@/types/Doc'
import { terminalRootOf } from '@/utils/tabs/Tabs'

export function TerminalsProvider({ children }: { children: ReactNode }) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const terminals = useTerminalsState(
    workspace.scope,
    terminalRootOf(workspace.roots, tabs.root) ?? PROJECT_ROOT,
    workspace.scope !== null && workspace.rootsScope === workspace.scope,
    workspace.scopeChange,
    workspace.docChange,
    workspace.terminalAgents.map((terminalAgent) => terminalAgent.id),
  )
  return <TerminalsContext value={terminals}>{children}</TerminalsContext>
}
