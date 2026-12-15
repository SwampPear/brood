import type { ReactNode } from 'react'
import { Icon, type IconName } from '@/components/icon/Icon'
import { Row as RowLine } from '@/components/core/Row'
import type { Row } from '@/utils/explorer/Rows'
import { displayName, iconFor } from '@/utils/file/Files'

const INDENT = 0.85 // rem per level

interface TreeRowProps {
  row: Row
  selected: boolean
  icon?: IconName // A file's, in place of the one for its kind.
  action?: ReactNode // At the row's end.
  onActivate: () => void
}

export function TreeRow({ row, selected, icon = iconFor(row.name), action, onActivate }: TreeRowProps) {
  const folder = row.kind !== 'file'
  return (
    <RowLine
      interactive
      role="treeitem"
      aria-label={row.kind === 'file' ? displayName(row.name) : row.name}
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
      ) : folder ? (
        <Icon name={row.open ? 'chevron-down' : 'chevron-right'} size={12} className="shrink-0 text-fg/40" />
      ) : (
        <Icon name={icon} size={12} className="shrink-0" />
      )}
      <span className="min-w-0 truncate">{row.kind === 'file' ? displayName(row.name) : row.name}</span>
      {action}
    </RowLine>
  )
}
