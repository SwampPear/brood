'use client'

import { useState } from 'react'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { ROW, SELECTABLE_ROW } from '@/components/core/surface/Row'
import { useNamedTabs } from '@/hooks/tabs/useNamedTabs'
import type { NamedTabKind } from '@/types/Tab'
import { cx } from '@/utils/core/Cx'
import { untitledFileName } from '@/utils/core/FileNames'

interface NamedFile {
  name: string
  inactive?: boolean
}

interface NamedFileFolderProps {
  label: string
  newFileLabel: string
  icon: IconName
  kind: NamedTabKind
  files: NamedFile[]
}

// A folder of the project's named files, shown above its notes: a row for each, opened in a tab as a note is.
export function NamedFileFolder({ label, newFileLabel, icon, kind, files }: NamedFileFolderProps) {
  const namedTabs = useNamedTabs(kind)
  const [expanded, setExpanded] = useState(false)

  const openUntitled = () => {
    setExpanded(true)
    namedTabs.open(untitledFileName([...files.map((one) => one.name), ...namedTabs.names]))
  }

  const sections: MenuSection<MenuAction>[] = [{ actions: [{ id: `new-${kind}`, label: newFileLabel, icon: 'plus', onSelect: openUntitled }] }]

  return (
    <nav className="flex flex-col gap-inset text-sm select-none" aria-label={label}>
      <ContextMenu label={label} sections={sections}>
        <div
          className={cx(ROW, 'group pr-[calc(0.4rem-3px)]')}
          role="button"
          aria-label={label}
          tabIndex={0}
          aria-expanded={expanded}
          onClick={() => setExpanded(!expanded)}
          onKeyDown={(event) => event.key === 'Enter' && setExpanded(!expanded)}
        >
          <Icon name={icon} size={14} className="shrink-0" />
          <span className="min-w-0 truncate">{label}</span>
          {/* The row behind would open or shut the folder on the same press. */}
          <span className="ml-auto flex" onClick={(event) => event.stopPropagation()}>
            <Menu label={label} sections={sections} align="end" anchorLabel={`Options for ${label}`} anchorClass={ICON_BUTTON_ANCHOR}>
              <Icon name="more" size={14} />
            </Menu>
          </span>
        </div>
      </ContextMenu>
      {expanded && files.length > 0 && (
        <ul className="m-0 flex list-none flex-col gap-inset p-0" role="listbox" aria-label={label}>
          {files.map((one) => (
            <li
              key={one.name}
              className={cx(SELECTABLE_ROW, 'pl-[calc(0.4rem+0.85rem)]')}
              role="option"
              tabIndex={0}
              aria-label={one.name}
              aria-selected={one.name === namedTabs.shownName}
              onClick={() => namedTabs.open(one.name)}
              onKeyDown={(event) => event.key === 'Enter' && namedTabs.open(one.name)}
            >
              <Icon name={icon} size={14} className={cx('shrink-0', one.inactive && 'opacity-40')} />
              <span className="min-w-0 truncate">{one.name}</span>
            </li>
          ))}
        </ul>
      )}
    </nav>
  )
}
