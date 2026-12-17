'use client'

import type { ReactNode } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'

export function ProfileGate({ children }: { children: ReactNode }) {
  const workspace = useWorkspace()

  if (!workspace.loaded) return workspace.failure && <p className="m-auto p-gutter text-xs text-ink/60">Brood could not start: {workspace.failure}</p>
  if (workspace.profiles.length === 0)
    return (
      <NamePrompt
        title="Welcome to Brood"
        description="Create a profile to work under. Profiles store terminal agent context, keys, and config."
        confirmLabel="Create Profile"
        placeholder="you"
        onSubmit={workspace.createProfile}
      />
    )
  return children
}
