'use client'

import { Icon, type IconName } from '@/components/core/icon/Icon'
import { Avatar } from '@/components/core/icon/Avatar'
import { Menu, type MenuAction, type MenuBadge } from './Menu'

export interface SelectOption {
  value: string
  label: string
  icon?: IconName
  badge?: MenuBadge
}

interface SelectProps {
  label: string
  value: string
  options: SelectOption[]
  onChange: (value: string) => void
  // Drawn small, as wide as what is chosen, for a select that sits inside another control.
  compact?: boolean
}

const FIELD =
  'flex w-full cursor-pointer items-center gap-2 rounded-sm border border-current/10 bg-current/5 px-[0.55rem] py-[0.35rem] text-left text-sm transition-colors hover:border-current/20 focus-visible:outline-none'

export const COMPACT_FIELD =
  'flex h-row min-w-0 max-w-56 shrink cursor-default items-center gap-[0.35rem] rounded-sm border border-ink/10 px-[0.5rem] text-xs font-medium text-ink/60 hover:border-ink/20 hover:bg-raised hover:text-ink data-[state=open]:border-ink/20 data-[state=open]:bg-raised data-[state=open]:text-ink'

export function Select({ label, value, options, onChange, compact = false }: SelectProps) {
  const chosen = options.find((option) => option.value === value)
  const actions: MenuAction[] = options.map((option) => ({
    id: option.value,
    label: option.label,
    icon: option.icon,
    badge: option.badge,
    selected: option.value === value,
    onSelect: () => onChange(option.value),
  }))

  return (
    <Menu label={label} anchorLabel={label} anchorClass={compact ? COMPACT_FIELD : FIELD} sections={[{ actions }]}>
      {chosen?.badge && <Avatar initials={chosen.badge.text} color={chosen.badge.color} size={14} />}
      {chosen?.icon && <Icon name={chosen.icon} size={12} className="shrink-0" />}
      <span className="truncate">{chosen?.label ?? ''}</span>
      {compact ? (
        <Icon name="chevrons-up-down" size={12} className="shrink-0 opacity-75" />
      ) : (
        <Icon name="caret-down" size={14} className="ml-auto shrink-0 opacity-40" />
      )}
    </Menu>
  )
}
