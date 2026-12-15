'use client'

import { useState } from 'react'
import { Failure } from '@/components/form/Failure'
import type { useProjects } from '@/hooks/explorer/useProjects'
import { messageOf } from '@/utils/core/Errors'
import { NewProjectDialog } from './NewProjectDialog'
import { ProjectMenu } from './ProjectMenu'

interface ProjectSwitcherProps {
  projects: ReturnType<typeof useProjects>
  onOpened: () => void // A different project is open, so what was read of the last one is out of date.
}

export function ProjectSwitcher({ projects, onOpened }: ProjectSwitcherProps) {
  const [naming, setNaming] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)

  async function attempt(work: () => Promise<unknown>) {
    setFailure(null)
    try {
      await work()
      onOpened()
    } catch (error) {
      setFailure(messageOf(error))
    }
  }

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
        onSettings={() => {}}
      />
      <Failure message={failure} className="px-[0.4rem] text-xs" />
      {naming && (
        <NewProjectDialog
          onSubmit={async (name, parent) => {
            await projects.createProject(name, parent)
            onOpened()
            return null
          }}
          onChooseFolder={projects.chooseFolder}
          onClose={() => setNaming(false)}
        />
      )}
    </>
  )
}
