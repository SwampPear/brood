import type { ReactNode } from 'react'

const CARD = 'm-0 flex list-none flex-col overflow-hidden rounded-sm border border-ink/10 p-0'

const ROW = 'flex items-center justify-between gap-3 px-[0.7rem] py-[0.55rem] [&+&]:border-t [&+&]:border-ink/10'

// The mark a row is picked out by, squared off so it reads as the thing's mark rather than part of the text beside it.
const TILE = 'grid size-8 shrink-0 place-items-center rounded-sm border border-ink/10'

export function PanelTable({ label, children }: { label?: string; children: ReactNode }) {
  return (
    <ul className={CARD} aria-label={label}>
      {children}
    </ul>
  )
}

interface PanelRowProps {
  label: string
  icon?: ReactNode
  // A second line under the name, read across: a command or an id.
  hint?: ReactNode
  // A standing fact about the row, held right ahead of whatever acts on it.
  meta?: ReactNode
  actions?: ReactNode
}

export function PanelRow({ label, icon, hint, meta, actions }: PanelRowProps) {
  return (
    <li className={ROW}>
      <span className="flex min-w-0 flex-1 items-center gap-[0.6rem]">
        {icon && <span className={TILE}>{icon}</span>}
        <span className="min-w-0 flex-1">
          <span className="block truncate font-semibold text-ink">{label}</span>
          {hint && <span className="block truncate font-mono text-[0.7rem] leading-[1.35] text-ink-faint">{hint}</span>}
        </span>
      </span>
      {(meta || actions) && (
        <span className="flex shrink-0 items-center gap-[0.5rem]">
          {meta && <span className="text-ink-faint">{meta}</span>}
          {actions}
        </span>
      )}
    </li>
  )
}
