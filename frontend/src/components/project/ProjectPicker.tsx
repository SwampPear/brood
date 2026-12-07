'use client'

import { Modal } from '@/components/core/dialog/Modal'
import { ROW } from '@/components/core/surface/Row'
import type { ProjectSummary } from '@/types/Project'
import { cx } from '@/utils/Cx'

interface ProjectPickerProps {
  projects: ProjectSummary[]
  activeName: string | null
  onOpen: (name: string) => void
  onClose: () => void
}

export function ProjectPicker({ projects, activeName, onOpen, onClose }: ProjectPickerProps) {
  return (
    <Modal title="Open Project" size="small" onClose={onClose}>
      {projects.length === 0 ? (
        <p className="m-0 text-ink-soft">There are no projects yet.</p>
      ) : (
        <ul className="m-0 flex list-none flex-col gap-inset p-0">
          {projects.map((project) => (
            <li key={project.name}>
              <button
                type="button"
                className={cx(ROW, 'w-full text-left text-sm aria-current:bg-ink/10 aria-current:text-ink')}
                aria-current={project.name === activeName}
                onClick={() => {
                  if (project.name !== activeName) onOpen(project.name)
                  onClose()
                }}
              >
                {project.name}
              </button>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  )
}
