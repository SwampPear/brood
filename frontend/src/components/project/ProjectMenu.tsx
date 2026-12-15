'use client'

import { Icon } from '@/components/icon/Icon'
import { OptionsMenu } from '@/components/core/OptionsMenu'
import { Row } from '@/components/core/Row'
import type { MenuBranch, MenuSection } from '@/types/Menu'
import type { Project } from '@/types/Project'

interface ProjectMenuProps {
  projects: Project[]
  activeFolder: string | null
  onSelect: (folder: string) => void
  onOpen: () => void
  onNew: () => void
  onSettings: () => void
}

// Every project folder brood has opened; projects belong to no profile.
export function ProjectMenu({ projects, activeFolder, onSelect, onOpen, onNew, onSettings }: ProjectMenuProps) {
  const select: MenuBranch = {
    id: 'select-project',
    label: 'Select Project',
    icon: 'book',
    sections: [
      ...(projects.length > 0
        ? [
            {
              actions: projects.map((project) => ({
                id: project.folder,
                label: project.name,
                selected: project.folder === activeFolder,
                onSelect: () => project.folder !== activeFolder && onSelect(project.folder),
              })),
            },
          ]
        : []),
      {
        actions: [
          { id: 'open-project', label: 'Open Project', icon: 'folder-open' as const, onSelect: onOpen },
          { id: 'new-project', label: 'New Project', icon: 'plus' as const, onSelect: onNew },
        ],
      },
    ],
  }

  const sections: MenuSection[] = [
    {
      actions: [
        select,
        ...(activeFolder === null ? [] : [{ id: 'settings', label: 'Project Settings', icon: 'settings' as const, onSelect: onSettings }]),
      ],
    },
  ]

  return (
    <Row className="shrink-0 pr-[calc(0.4rem-3px)]">
      <Icon name="brood" size={14} className="shrink-0 text-accent" />
      <span className="truncate">{projects.find((project) => project.folder === activeFolder)?.name ?? 'No project'}</span>
      <OptionsMenu label="Projects" sections={sections} />
    </Row>
  )
}
