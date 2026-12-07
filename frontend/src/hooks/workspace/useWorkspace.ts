'use client'

import { createContext, useContext } from 'react'
import type { useWorkspaceState } from './useWorkspaceState'

export type Workspace = ReturnType<typeof useWorkspaceState>

export const WorkspaceContext = createContext<Workspace | null>(null)

export function useWorkspace(): Workspace {
  const workspace = useContext(WorkspaceContext)
  if (!workspace) throw new Error('useWorkspace needs a WorkspaceProvider above it')
  return workspace
}
