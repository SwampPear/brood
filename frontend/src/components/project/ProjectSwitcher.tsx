'use client'

import { useState } from 'react'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { ProjectMenu } from './ProjectMenu'
import { ProjectPicker } from './ProjectPicker'

export function ProjectSwitcher() {
  const workspace = useWorkspace()
  const [picking, setPicking] = useState(false)
  const activePath = workspace.active?.path ?? null

  return (
    <>
      <ProjectMenu
        projects={workspace.projects}
        activePath={activePath}
        onSelect={workspace.switchTo}
        onAdd={() => setPicking(true)}
        onDelete={workspace.removeProject}
      />
      {picking && (
        <ProjectPicker
          projects={workspace.projects}
          activePath={activePath}
          home={workspace.home}
          onOpen={workspace.switchTo}
          onCreate={workspace.createProject}
          onClose={() => setPicking(false)}
        />
      )}
    </>
  )
}
