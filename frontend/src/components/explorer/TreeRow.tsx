import type { ComponentProps } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { Icon, type IconName } from '@/components/icon/Icon'
import { Row as RowLine } from '@/components/core/Row'
import type { MenuSection } from '@/types/Menu'
import type { Row } from '@/utils/explorer/Rows'
import { displayName, iconFor } from '@/utils/file/Files'
import { NameField } from './NameField'

const INDENT = 0.85 // rem per level

// How a row is renamed: a double click starts it, and a new file or folder starts so.
export interface Renaming {
  value: string // What is typed over.
  active: boolean
  onStart: () => void
  onRename: (name: string) => Promise<unknown>
  onDone: () => void
}

interface TreeRowProps {
  row: Row
  selected: boolean
  icon?: IconName | null // A file's, in place of the one for its kind, or none.
  groupIcon?: IconName // The icon for the whole tree.
  dimmed?: boolean // Drawn as there but not in use.
  menu?: MenuSection[] // Opened on it by a right click.
  drag?: ComponentProps<'div'> // How it is dragged and dropped on.
  renaming?: Renaming | null // None for a row whose name is not the person's to change here.
  onActivate: () => void
}

export function TreeRow({
  row,
  selected,
  icon = iconFor(row.name),
  groupIcon,
  dimmed = false,

  menu,
  drag,
  renaming = null,
  onActivate,
}: TreeRowProps) {
  const folder = row.kind !== 'file'
  const label = row.kind === 'file' ? displayName(row.name) : row.name
  const line = (
    <RowLine
      {...drag}
      draggable={drag?.draggable && !renaming?.active}
      interactive
      className="data-drop-target:bg-accent/15 data-drop-target:text-fg"
      role="treeitem"
      aria-label={label}
      tabIndex={0}
      aria-level={row.depth + 1}
      aria-expanded={folder ? row.open : undefined}
      aria-selected={selected}
      style={{ paddingLeft: `calc(0.4rem + ${row.depth * INDENT}rem)` }}
      onClick={onActivate}
      onDoubleClick={renaming?.onStart}
      onKeyDown={(event) => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault()
          onActivate()
        }
      }}
    >
      {row.kind === 'group' && groupIcon ? (
        <Icon name={groupIcon} size={12} className="shrink-0" />
      ) : row.kind === 'checkout' ? (
        <Icon name="branch" size={12} className="shrink-0 text-fg/40" />
      ) : folder ? (
        <Icon name={row.open ? 'chevron-down' : 'chevron-right'} size={12} className="shrink-0 text-fg/40" />
      ) : icon !== null ? (
        <Icon name={icon} size={12} className="shrink-0" />
      ) : null}
      {renaming?.active ? (
        <NameField value={renaming.value} label={`Rename ${label}`} onRename={renaming.onRename} onDone={renaming.onDone} />
      ) : (
        <span className={`min-w-0 truncate ${dimmed ? 'opacity-50' : ''}`}>{label}</span>
      )}
    </RowLine>
  )
  return menu ? (
    <ContextMenu label={label} sections={menu}>
      {line}
    </ContextMenu>
  ) : (
    line
  )
}
