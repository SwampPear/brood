'use client'

import { Icon } from '@/components/icon/Icon'
import { ICON_BUTTON_ANCHOR } from '@/components/core/IconButton'
import { Menu } from '@/components/core/Menu'
import { ROW_LAYOUT } from '@/components/core/Row'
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
      actions: [select, ...(activeFolder === null ? [] : [{ id: 'settings', label: 'Settings', icon: 'settings' as const, onSelect: onSettings }])],
    },
  ]

  return (
    <div className={`${ROW_LAYOUT} shrink-0 pr-[calc(0.4rem-3px)] text-sm`}>
      <Icon name="brood" size={14} className="shrink-0 text-accent" />
      <span className="truncate">{projects.find((project) => project.folder === activeFolder)?.name ?? 'No project'}</span>
      <Menu label="Projects" sections={sections} align="end" anchorClass={`${ICON_BUTTON_ANCHOR} ml-auto`}>
        <Icon name="more" size={14} />
      </Menu>
    </div>
  )
}
