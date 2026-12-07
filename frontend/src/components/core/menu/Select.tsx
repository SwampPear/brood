'use client'

import { Icon } from '@/components/core/icon/Icon'
import { Avatar } from '@/components/core/icon/Avatar'
import { Menu, type MenuAction, type MenuBadge } from './Menu'

export interface SelectOption {
  value: string
  label: string
  badge?: MenuBadge
}

interface SelectProps {
  label: string
  value: string
  options: SelectOption[]
  onChange: (value: string) => void
}

const FIELD =
  'flex w-full cursor-pointer items-center gap-2 rounded-sm border border-current/10 bg-current/5 px-[0.55rem] py-[0.35rem] text-left text-sm transition-colors hover:border-current/20 focus-visible:outline-none'

export function Select({ label, value, options, onChange }: SelectProps) {
  const chosen = options.find((option) => option.value === value)
  const actions: MenuAction[] = options.map((option) => ({
    id: option.value,
    label: option.label,
    badge: option.badge,
    selected: option.value === value,
    onSelect: () => onChange(option.value),
  }))

  return (
    <Menu label={label} anchorLabel={label} anchorClass={FIELD} sections={[{ actions }]}>
      {chosen?.badge && <Avatar initials={chosen.badge.text} color={chosen.badge.color} size={14} />}
      <span className="truncate">{chosen?.label ?? ''}</span>
      <Icon name="caret-down" size={14} className="ml-auto shrink-0 opacity-40" />
    </Menu>
  )
}
