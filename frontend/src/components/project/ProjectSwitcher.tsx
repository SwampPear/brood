'use client'

import { useRouter } from 'next/navigation'
import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { ProjectMenu, type ProjectCommand } from './ProjectMenu'
import { ProjectPicker } from './ProjectPicker'

export function ProjectSwitcher() {
  const workspace = useWorkspace()
  const router = useRouter()
  const [dialog, setDialog] = useState<ProjectCommand | null>(null)
  const activeName = workspace.active?.name ?? null
  const close = () => setDialog(null)

  return (
    <>
      <ProjectMenu
        recentProjects={workspace.recentProjects}
        activeName={activeName}
        onSelect={workspace.switchTo}
        onCommand={setDialog}
        onSettings={() => router.push('/settings?section=project')}
      />
      {dialog === 'open' && <ProjectPicker projects={workspace.projects} activeName={activeName} onOpen={workspace.switchTo} onClose={close} />}
      {dialog === 'new' && (
        <NamePrompt title="New Project" confirmLabel="Create Project" placeholder="handbook" onSubmit={workspace.createProject} onClose={close} />
      )}
    </>
  )
}
