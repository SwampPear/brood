'use client'

import type { ReactNode } from 'react'
import { useAppliedTheme } from '@/hooks/workspace/useAppliedTheme'
import { WorkspaceContext } from '@/hooks/workspace/useWorkspace'
import { useWorkspaceState } from '@/hooks/workspace/useWorkspaceState'

export function WorkspaceProvider({ children }: { children: ReactNode }) {
  const workspace = useWorkspaceState()
  useAppliedTheme(workspace.profile?.theme ?? null)
  return <WorkspaceContext value={workspace}>{children}</WorkspaceContext>
}
