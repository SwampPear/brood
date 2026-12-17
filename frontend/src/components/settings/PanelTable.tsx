import type { ReactNode } from 'react'
import { Icon, type IconName } from '@/components/icon/Icon'

export function PanelTable({ label, children }: { label: string; children: ReactNode }) {
  return (
    <ul className="m-0 flex list-none flex-col overflow-hidden rounded-sm border border-fg/10 p-0" aria-label={label}>
      {children}
    </ul>
  )
}

interface PanelRowProps {
  label: string
  icon: IconName
  hint?: string // A second line under the name: a command or an id.
  meta?: string // A standing fact about the row, ahead of whatever acts on it.
  actions?: ReactNode
}

export function PanelRow({ label, icon, hint, meta, actions }: PanelRowProps) {
  return (
    <li className="flex items-center gap-3 px-3 py-2 [&+&]:border-t [&+&]:border-fg/10" aria-label={label}>
      <span className="grid size-8 shrink-0 place-items-center rounded-sm border border-fg/10">
        <Icon name={icon} size={18} />
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate font-semibold text-fg">{label}</span>
        {hint && (
          <span className="block truncate font-mono text-[0.7rem] text-fg-faint" title={hint}>
            {hint}
          </span>
        )}
      </span>
      <span className="flex shrink-0 items-center gap-2">
        {meta && <span className="text-fg-faint">{meta}</span>}
        {actions}
      </span>
    </li>
  )
}
