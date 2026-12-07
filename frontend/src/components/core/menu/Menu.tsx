'use client'

import * as Dropdown from '@radix-ui/react-dropdown-menu'
import type { ReactNode } from 'react'
import { useTwoGestures } from '@/hooks/core/useTwoGestures'
import { cx } from '@/utils/Cx'
import { Icon, type IconName } from './Icon'
import { PANEL } from './Panel'

export interface MenuBadge {
  text: string
  color: string
}

export interface MenuAction {
  id: string
  label: string
  icon?: IconName
  badge?: MenuBadge
  // Present at all makes the section a radio group; true draws the check.
  selected?: boolean
  danger?: boolean
  disabled?: boolean
  onSelect: () => void
  // Reached by right click or double click. A row that has one holds its select for the double-click window.
  onSecondClick?: () => void
}

export interface MenuSection {
  heading?: string
  actions: MenuAction[]
}

export const SURFACE = cx(
  PANEL,
  'z-50 flex min-w-40 max-w-80 origin-(--radix-dropdown-menu-content-transform-origin) flex-col gap-px p-inset text-xs text-ink shadow-lg shadow-ink/10 outline-none data-[state=open]:animate-menu-in',
)

export const SECTION = 'flex flex-col gap-px'

export const HEADING = 'px-[0.35rem] pt-[0.25rem] pb-[0.1rem] text-[0.6rem] font-semibold tracking-[0.08em] text-ink/30'

export const ITEM =
  'flex cursor-default select-none items-center gap-[0.35rem] rounded-sm px-[0.35rem] py-[0.2rem] font-medium text-ink/78 outline-none data-highlighted:bg-ink/6 data-highlighted:text-ink data-disabled:pointer-events-none data-disabled:text-ink/30 data-danger:text-danger data-danger:data-highlighted:bg-danger/12 data-danger:data-highlighted:text-danger'

export function Badge({ badge }: { badge: MenuBadge }) {
  return (
    <span
      className="grid size-[1.05rem] shrink-0 place-items-center rounded-sm font-sans text-[0.58rem]/none font-bold text-neutral-900"
      style={{ background: badge.color }}
      aria-hidden
    >
      {badge.text}
    </span>
  )
}

export function MenuRow({ action }: { action: MenuAction }) {
  return (
    <>
      {action.badge ? <Badge badge={action.badge} /> : action.icon && <Icon name={action.icon} size={12} className="shrink-0" />}
      <span className="min-w-0 truncate">{action.label}</span>
    </>
  )
}

function Item({ action, radio }: { action: MenuAction; radio: boolean }) {
  const shared = {
    className: ITEM,
    disabled: action.disabled,
    'data-danger': action.danger || undefined,
    ...useTwoGestures(action),
  }
  return radio ? (
    <Dropdown.RadioItem value={action.id} {...shared}>
      <MenuRow action={action} />
      <Dropdown.ItemIndicator className="ml-auto flex shrink-0 pl-2">
        <Icon name="check" size={14} className="text-accent" />
      </Dropdown.ItemIndicator>
    </Dropdown.RadioItem>
  ) : (
    <Dropdown.Item {...shared}>
      <MenuRow action={action} />
    </Dropdown.Item>
  )
}

function Section({ section }: { section: MenuSection }) {
  const radio = section.actions.some((action) => action.selected !== undefined)
  const chosen = section.actions.find((action) => action.selected)?.id
  const rows = section.actions.map((action) => <Item key={action.id} action={action} radio={radio} />)

  return (
    <div className={SECTION}>
      {section.heading && <Dropdown.Label className={HEADING}>{section.heading}</Dropdown.Label>}
      {radio ? <Dropdown.RadioGroup value={chosen}>{rows}</Dropdown.RadioGroup> : rows}
    </div>
  )
}

interface MenuProps {
  label: string
  sections: MenuSection[]
  // Which edge of the trigger the menu lines up with.
  align?: 'start' | 'end'
  anchorClass?: string
  // Needed where the trigger is an icon with no text of its own.
  anchorLabel?: string
  open?: boolean
  onOpenChange?: (open: boolean) => void
  children: ReactNode
}

export function Menu({ label, sections, align = 'start', anchorClass, anchorLabel, open, onOpenChange, children }: MenuProps) {
  return (
    <Dropdown.Root open={open} onOpenChange={onOpenChange}>
      <Dropdown.Trigger asChild>
        <button type="button" className={anchorClass} aria-label={anchorLabel}>
          {children}
        </button>
      </Dropdown.Trigger>

      <Dropdown.Portal>
        <Dropdown.Content
          className={SURFACE}
          // The primitive names the surface after its trigger, which for a select is the current choice rather than what is on offer.
          aria-labelledby={undefined}
          aria-label={label}
          align={align}
          sideOffset={4}
          collisionPadding={8}
          loop
        >
          {sections.map((section, index) => (
            <Section key={section.heading ?? index} section={section} />
          ))}
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  )
}
