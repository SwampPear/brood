'use client'

import { Icon } from '@/components/icon/Icon'
import { OptionsMenu } from '@/components/core/OptionsMenu'
import { Row } from '@/components/core/Row'
import type { MenuBranch } from '@/types/Menu'
import type { Project } from '@/types/Project'
import { menuOf, section } from '@/utils/core/Menus'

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
    sections: menuOf(
      section(
        ...projects.map((project) => ({
          id: project.folder,
          label: project.name,
          selected: project.folder === activeFolder,
          onSelect: () => project.folder !== activeFolder && onSelect(project.folder),
        })),
      ),
      section(
        { id: 'open-project', label: 'Open Project', icon: 'folder-open', onSelect: onOpen },
        { id: 'new-project', label: 'New Project', icon: 'plus', onSelect: onNew },
      ),
    ),
  }

  const sections = menuOf(
    section(select, activeFolder !== null && { id: 'settings', label: 'Project Settings', icon: 'settings', onSelect: onSettings }),
  )

  return (
    <Row className="shrink-0 pr-pad-icon">
      <Icon name="brood" size={14} className="shrink-0 text-accent" />
      <span className="truncate">{projects.find((project) => project.folder === activeFolder)?.name ?? 'No project'}</span>
      <OptionsMenu label="Projects" sections={sections} />
    </Row>
  )
}
