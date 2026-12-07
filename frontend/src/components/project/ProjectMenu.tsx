'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/Confirm'
import { Icon } from '@/components/core/Icon'
import { Menu, type MenuSection } from '@/components/core/Menu'
import { ROW } from '@/components/core/Row'
import type { ProjectSummary } from '@/types/Project'
import { cx } from '@/utils/Cx'

interface ProjectMenuProps {
  projects: ProjectSummary[]
  activePath: string | null
  onSelect: (path: string) => void
  onAdd: () => void
  onDelete: (path: string) => void
}

export function ProjectMenu({ projects, activePath, onSelect, onAdd, onDelete }: ProjectMenuProps) {
  const [open, setOpen] = useState(false)
  // A second gesture on a row drills into what can be done to that project, in the same surface.
  const [drilledProject, setDrilledProject] = useState<ProjectSummary | null>(null)
  const [confirming, setConfirming] = useState<ProjectSummary | null>(null)

  const active = projects.find((project) => project.path === activePath) ?? null

  const close = () => {
    setOpen(false)
    setDrilledProject(null)
  }

  const projectActions = (project: ProjectSummary): MenuSection[] => [
    {
      heading: project.name,
      actions: [
        {
          id: 'delete',
          label: 'Delete project…',
          icon: 'close',
          danger: true,
          onSelect: () => {
            close()
            setConfirming(project)
          },
        },
      ],
    },
  ]

  const projectSection: MenuSection = {
    actions: projects.map((project) => ({
      id: project.path,
      label: project.name,
      selected: project.path === active?.path,
      onSelect: () => {
        close()
        if (project.path !== active?.path) onSelect(project.path)
      },
      onSecondClick: () => setDrilledProject(project),
    })),
  }

  const sections: MenuSection[] = drilledProject
    ? projectActions(drilledProject)
    : [...(projects.length > 0 ? [projectSection] : []), { actions: [{ id: 'add', label: 'New project…', icon: 'plus', onSelect: onAdd }] }]

  return (
    <div className="shrink-0 text-sm">
      <Menu
        label={drilledProject ? drilledProject.name : 'Projects'}
        sections={sections}
        anchorClass={cx(ROW, 'w-full text-left data-[state=open]:bg-ink/6 data-[state=open]:text-ink')}
        open={open}
        onOpenChange={(next) => {
          setOpen(next)
          if (!next) setDrilledProject(null)
        }}
      >
        <Icon name="book" size={14} className="shrink-0 text-opal-violet" />
        <span className="truncate">{active?.name ?? 'No project'}</span>
        <Icon name="chevrons-up-down" size={14} className="ml-auto shrink-0 text-ink/30" />
      </Menu>

      {confirming && (
        <Confirm
          title={`Delete ${confirming.name}?`}
          description={`${confirming.path} and everything in it are removed.`}
          confirmLabel="Delete Project"
          onConfirm={() => onDelete(confirming.path)}
          onClose={() => setConfirming(null)}
        >
          A project is a folder, so this is the folder going away, and every repo that was in it.
        </Confirm>
      )}
    </div>
  )
}
