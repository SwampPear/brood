'use client'

import { Modal } from '@/components/core/Modal'
import type { ProjectSummary } from '@/types/Project'

interface ProjectPickerProps {
  projects: ProjectSummary[]
  activeName: string | null
  onOpen: (name: string) => void
  onClose: () => void
}

export function ProjectPicker({ projects, activeName, onOpen, onClose }: ProjectPickerProps) {
  return (
    <Modal title="Open project" size="small" onClose={onClose}>
      {projects.length === 0 ? (
        <p className="m-0 text-ink-soft">There are no projects yet.</p>
      ) : (
        <ul className="m-0 flex list-none flex-col gap-px p-0">
          {projects.map((project) => (
            <li key={project.name}>
              <button
                type="button"
                className="flex w-full cursor-pointer items-baseline gap-3 rounded-sm px-2 py-1.5 text-left font-semibold hover:bg-ink/6 aria-current:bg-ink/10"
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
