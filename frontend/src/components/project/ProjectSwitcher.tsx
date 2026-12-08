'use client'

import { useRouter } from 'next/navigation'
import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { ProjectMenu } from './ProjectMenu'

export function ProjectSwitcher() {
  const workspace = useWorkspace()
  const router = useRouter()
  const [naming, setNaming] = useState(false)

  return (
    <>
      <ProjectMenu
        recentProjects={workspace.recentProjects}
        activeName={workspace.active?.name ?? null}
        onSelect={workspace.switchTo}
        onCommand={(command) => (command === 'open' ? workspace.openFolder() : setNaming(true))}
        onSettings={() => router.push('/settings?section=project')}
      />
      {naming && (
        <NamePrompt
          title="New Project"
          confirmLabel="Create Project"
          placeholder="handbook"
          onSubmit={workspace.createProject}
          onClose={() => setNaming(false)}
        />
      )}
    </>
  )
}
