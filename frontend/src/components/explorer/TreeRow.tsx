import { Icon } from '@/components/icon/Icon'
import { ROW_LAYOUT } from '@/components/core/Row'
import type { Row } from '@/utils/explorer/Rows'
import { displayName, fileTag, iconFor } from '@/utils/file/Files'

const INDENT = 0.85 // rem per level

interface TreeRowProps {
  row: Row
  selected: boolean
  onActivate: () => void
}

export function TreeRow({ row, selected, onActivate }: TreeRowProps) {
  const folder = row.kind !== 'file'
  const tag = row.kind === 'file' ? fileTag(row.name) : null
  return (
    <div
      role="treeitem"
      tabIndex={0}
      aria-level={row.depth + 1}
      aria-expanded={folder ? row.open : undefined}
      aria-selected={selected}
      className={`${ROW_LAYOUT} text-xs hover:bg-fg/6 hover:text-fg aria-selected:bg-fg/10 aria-selected:text-fg`}
      style={{ paddingLeft: `calc(0.4rem + ${row.depth * INDENT}rem)` }}
      onClick={onActivate}
      onKeyDown={(event) => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault()
          onActivate()
        }
      }}
    >
      {folder ? (
        <Icon name={row.open ? 'chevron-down' : 'chevron-right'} size={12} className="shrink-0 text-fg/40" />
      ) : (
        <Icon name={iconFor(row.name)} size={12} className="shrink-0" />
      )}
      <span className="min-w-0 truncate">{row.kind === 'file' ? displayName(row.name) : row.name}</span>
      {tag && <span className="ml-auto shrink-0 pl-1 text-[0.65rem] text-fg/40">{tag}</span>}
    </div>
  )
}
