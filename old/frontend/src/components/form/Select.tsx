'use client'

import { Menu } from '@/components/core/Menu'
import { Icon, type IconName } from '@/components/icon/Icon'
import { menuOf, section } from '@/utils/core/Menus'

interface SelectOption {
  value: string
  label: string
  icon?: IconName
}

interface SelectProps {
  label: string
  value: string
  options: SelectOption[]
  onChange: (value: string) => void
}

export const SELECT_ANCHOR =
  'flex h-row min-w-0 max-w-56 cursor-default items-center gap-tight rounded-sm border border-fg/10 px-pad text-xs font-medium text-fg/60 hover:border-fg/20 hover:text-fg data-[state=open]:border-fg/20 data-[state=open]:text-fg'

// One of a few, as wide as what is chosen. With nothing chosen it shows its label.
export function Select({ label, value, options, onChange }: SelectProps) {
  const chosen = options.find((option) => option.value === value)
  const entries = options.map((option) => ({
    id: option.value,
    label: option.label,
    icon: option.icon,
    selected: option.value === value,
    onSelect: () => onChange(option.value),
  }))
  return (
    <Menu label={label} sections={menuOf(section(...entries))} anchorClass={SELECT_ANCHOR}>
      {chosen?.icon && <Icon name={chosen.icon} size={12} className="shrink-0" />}
      <span className="truncate">{chosen?.label ?? label}</span>
      <Icon name="chevrons-up-down" size={12} className="shrink-0 opacity-75" />
    </Menu>
  )
}
