'use client'

import { Icon } from '@/components/core/icon/Icon'
import { Menu, type MenuBranch, type MenuSection } from '@/components/core/menu/Menu'
import { ROW_LAYOUT } from '@/components/core/surface/Row'
import type { ProjectSummary } from '@/types/Project'
import { cx } from '@/utils/Cx'

export type ProjectCommand = 'settings' | 'open' | 'new'

interface ProjectMenuProps {
  recentProjects: ProjectSummary[]
  activeName: string | null
  onSelect: (name: string) => void
  onCommand: (command: ProjectCommand) => void
}

export function ProjectMenu({ recentProjects, activeName, onSelect, onCommand }: ProjectMenuProps) {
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
        { id: 'settings', label: 'Settings', icon: 'settings', disabled: activeName === null, onSelect: () => onCommand('settings') },
        ...(recentProjects.length > 0 ? [recent] : []),
        { id: 'open', label: 'Open project', icon: 'folder-open', onSelect: () => onCommand('open') },
        { id: 'new', label: 'New project', icon: 'plus', onSelect: () => onCommand('new') },
      ],
    },
  ]

  return (
    <div className={cx(ROW_LAYOUT, 'shrink-0 pr-[calc(0.4rem-3px)] text-sm')}>
      <Icon name="book" size={14} className="shrink-0 text-opal-violet" />
      <span className="truncate">{activeName ?? 'No project'}</span>
      <Menu
        label="Projects"
        sections={sections}
        align="end"
        anchorLabel="Projects"
        anchorClass="ml-auto grid size-5 shrink-0 cursor-default place-items-center rounded-sm text-ink/30 hover:bg-ink/6 hover:text-ink/60 data-[state=open]:bg-ink/6 data-[state=open]:text-ink/60"
      >
        <Icon name="more" size={14} />
      </Menu>
    </div>
  )
}
