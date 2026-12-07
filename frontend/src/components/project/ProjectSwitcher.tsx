'use client'

import { useState } from 'react'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { NewProject } from './NewProject'
import { ProjectMenu, type ProjectCommand } from './ProjectMenu'
import { ProjectPicker } from './ProjectPicker'
import { ProjectSettings } from './ProjectSettings'

export function ProjectSwitcher() {
  const workspace = useWorkspace()
  const [dialog, setDialog] = useState<ProjectCommand | null>(null)
  const activeName = workspace.active?.name ?? null
  const close = () => setDialog(null)

  return (
    <>
      <ProjectMenu recentProjects={workspace.recentProjects} activeName={activeName} onSelect={workspace.switchTo} onCommand={setDialog} />
      {dialog === 'settings' && activeName !== null && (
        <ProjectSettings
          name={activeName}
          onRename={(to) => workspace.renameProject(activeName, to)}
          onDelete={() => workspace.removeProject(activeName)}
          onClose={close}
        />
      )}
      {dialog === 'open' && <ProjectPicker projects={workspace.projects} activeName={activeName} onOpen={workspace.switchTo} onClose={close} />}
      {dialog === 'new' && <NewProject onCreate={workspace.createProject} onClose={close} />}
    </>
  )
}
