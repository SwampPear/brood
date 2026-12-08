'use client'

import { useRouter } from 'next/navigation'
import { useState } from 'react'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { NewProjectDialog } from './NewProjectDialog'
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
        onOpen={workspace.openFolder}
        onNew={() => setNaming(true)}
        onSettings={() => router.push('/settings?section=project')}
      />
      {naming && <NewProjectDialog onSubmit={workspace.createProject} onChooseFolder={workspace.chooseFolder} onClose={() => setNaming(false)} />}
    </>
  )
}
