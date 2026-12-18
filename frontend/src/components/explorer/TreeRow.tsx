import type { ComponentProps, ReactNode } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { Icon, type IconName } from '@/components/icon/Icon'
import { Row as RowLine } from '@/components/core/Row'
import type { MenuSection } from '@/types/Menu'
import type { Row } from '@/utils/explorer/Rows'
import { displayName, iconFor } from '@/utils/file/Files'

const INDENT = 0.85 // rem per level

interface TreeRowProps {
  row: Row
  selected: boolean
  icon?: IconName // A file's, in place of the one for its kind.
  dimmed?: boolean // Drawn as there but not in use.
  action?: ReactNode // At the row's end.
  menu?: MenuSection[] // Opened on it by a right click.
  drag?: ComponentProps<'div'> // How it is dragged and dropped on.
  onActivate: () => void
  onToggle?: () => void // A folder's, when a click on the row does something else: its chevron opens and closes it.
}

export function TreeRow({ row, selected, icon = iconFor(row.name), dimmed = false, action, menu, drag, onActivate, onToggle }: TreeRowProps) {
  const folder = row.kind !== 'file'
  const label = row.kind === 'file' ? displayName(row.name) : row.name
  const line = (
    <RowLine
      {...drag}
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
      onKeyDown={(event) => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault()
          onActivate()
        }
      }}
    >
      {row.kind === 'checkout' ? (
        <Icon name="branch" size={12} className="shrink-0 text-fg/40" />
      ) : folder && onToggle ? (
        <button
          type="button"
          className="flex shrink-0 text-fg/40 hover:text-fg"
          aria-label={row.open ? `Close ${label}` : `Open ${label}`}
          onClick={(event) => {
            event.stopPropagation()
            onToggle()
          }}
          onKeyDown={(event) => event.stopPropagation()}
        >
          <Icon name={row.open ? 'chevron-down' : 'chevron-right'} size={12} />
        </button>
      ) : folder ? (
        <Icon name={row.open ? 'chevron-down' : 'chevron-right'} size={12} className="shrink-0 text-fg/40" />
      ) : (
        <Icon name={icon} size={12} className="shrink-0" />
      )}
      <span className={`min-w-0 truncate ${dimmed ? 'opacity-50' : ''}`}>{label}</span>
      {action}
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
