'use client'

import { Icon } from '@/components/core/icon/Icon'
import { Menu, type MenuBranch, type MenuSection } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { ROW_LAYOUT } from '@/components/core/surface/Row'
import type { ProjectSummary } from '@/types/Project'
import { cx } from '@/utils/Cx'

export type ProjectCommand = 'open' | 'new'

interface ProjectMenuProps {
  recentProjects: ProjectSummary[]
  activeName: string | null
  onSelect: (name: string) => void
  onCommand: (command: ProjectCommand) => void
  onSettings: () => void
}

export function ProjectMenu({ recentProjects, activeName, onSelect, onCommand, onSettings }: ProjectMenuProps) {
  const recent: MenuBranch = {
    id: 'recent',
    label: 'Recent',
    icon: 'clock',
    sections: [
      {
        actions: recentProjects.map((project) => ({
          id: project.name,
          label: project.name,
          selected: project.name === activeName,
          onSelect: () => project.name !== activeName && onSelect(project.name),
        })),
      },
    ],
  }

  const sections: MenuSection[] = [
    {
      actions: [
        ...(recentProjects.length > 0 ? [recent] : []),
        { id: 'open', label: 'Open Project', icon: 'folder-open', onSelect: () => onCommand('open') },
        { id: 'new', label: 'New Project', icon: 'plus', onSelect: () => onCommand('new') },
        ...(activeName === null ? [] : [{ id: 'settings', label: 'Settings', icon: 'settings' as const, onSelect: onSettings }]),
      ],
    },
  ]

  return (
    <div className={cx(ROW_LAYOUT, 'shrink-0 pr-[calc(0.4rem-3px)] text-sm')}>
      <Icon name="book" size={14} className="shrink-0 text-opal-violet" />
      <span className="truncate">{activeName ?? 'No project'}</span>
      <Menu label="Projects" sections={sections} align="end" anchorLabel="Projects" anchorClass={ICON_BUTTON_ANCHOR}>
        <Icon name="more" size={14} />
      </Menu>
    </div>
  )
}
