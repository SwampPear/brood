'use client'

import type { ReactNode } from 'react'
import { WorkspaceContext } from '@/hooks/workspace/useWorkspace'
import { useWorkspaceState } from '@/hooks/workspace/useWorkspaceState'

export function WorkspaceProvider({ children }: { children: ReactNode }) {
  return <WorkspaceContext value={useWorkspaceState()}>{children}</WorkspaceContext>
}
