'use client'

import { Icon } from '@/components/icon/Icon'
import { ICON_BUTTON_ANCHOR } from '@/components/core/IconButton'
import { Menu } from '@/components/core/Menu'
import { ROW_LAYOUT } from '@/components/core/Row'
import type { MenuBranch, MenuSection } from '@/types/Menu'
import type { Project } from '@/types/Project'

interface ProjectMenuProps {
  projects: Project[]
  activeName: string | null
  onSelect: (name: string) => void
  onOpen: () => void
  onNew: () => void
  onSettings: () => void
}

// Every project folder brood has opened; projects belong to no profile.
export function ProjectMenu({ projects, activeName, onSelect, onOpen, onNew, onSettings }: ProjectMenuProps) {
  const select: MenuBranch = {
    id: 'select-project',
    label: 'Select Project',
    icon: 'book',
    sections: [
      ...(projects.length > 0
        ? [
            {
              actions: projects.map((project) => ({
                id: project.name,
                label: project.name,
                selected: project.name === activeName,
                onSelect: () => project.name !== activeName && onSelect(project.name),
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
      actions: [select, ...(activeName === null ? [] : [{ id: 'settings', label: 'Settings', icon: 'settings' as const, onSelect: onSettings }])],
    },
  ]

  return (
    <div className={`${ROW_LAYOUT} shrink-0 pr-[calc(0.4rem-3px)] text-sm`}>
      <Icon name="brood" size={14} className="shrink-0 text-accent" />
      <span className="truncate">{activeName ?? 'No project'}</span>
      <Menu label="Projects" sections={sections} align="end" anchorClass={`${ICON_BUTTON_ANCHOR} ml-auto`}>
        <Icon name="more" size={14} />
      </Menu>
    </div>
  )
}
