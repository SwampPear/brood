'use client'

import { useState } from 'react'
import { Failure } from '@/components/form/Failure'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useProjects } from '@/hooks/explorer/useProjects'
import { NewProjectDialog } from './NewProjectDialog'
import { ProjectMenu } from './ProjectMenu'

export function ProjectSwitcher() {
  const projects = useProjects()
  const tabs = useTabs()
  const { failure, attempt } = useAttempt()
  const [naming, setNaming] = useState(false)

  return (
    <>
      <ProjectMenu
        projects={projects.projects}
        activeFolder={projects.open}
        onSelect={(folder) => void attempt(() => projects.openProject(folder))}
        onOpen={() =>
          void attempt(async () => {
            const chosen = await projects.chooseFolder()
            if (chosen !== null) await projects.openProject(chosen)
          })
        }
        onNew={() => setNaming(true)}
        onSettings={tabs.openProjectSettings}
      />
      <Failure message={failure ?? projects.error} className="px-[0.4rem] text-xs" />
      {naming && <NewProjectDialog onSubmit={projects.createProject} onChooseFolder={projects.chooseFolder} onClose={() => setNaming(false)} />}
    </>
  )
}
