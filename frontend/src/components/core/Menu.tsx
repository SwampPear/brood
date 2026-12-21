'use client'

import * as Dropdown from '@radix-ui/react-dropdown-menu'
import type { ReactNode } from 'react'
import { Avatar } from '@/components/profile/Avatar'
import { Icon } from '@/components/icon/Icon'
import type { MenuAction, MenuBranch, MenuEntry, MenuSection } from '@/types/Menu'

const isBranch = (entry: MenuEntry): entry is MenuBranch => 'sections' in entry

export const SURFACE =
  'z-50 flex min-w-40 max-w-80 origin-(--radix-popper-transform-origin) flex-col gap-px rounded-sm border border-fg/10 bg-surface-raised p-inset text-xs text-fg shadow-lg shadow-black/30 outline-none data-[state=open]:animate-menu-in'

export const ITEM =
  'flex cursor-default select-none items-center gap-tight rounded-sm px-tight py-[0.2rem] font-medium text-fg/78 outline-none data-highlighted:bg-fg/6 data-highlighted:text-fg'

export function MenuRow({ entry }: { entry: Pick<MenuAction, 'label' | 'icon' | 'badge'> }) {
  return (
    <>
      {entry.badge ? (
        <Avatar initials={entry.badge.text} color={entry.badge.color} size={14} />
      ) : (
        entry.icon && <Icon name={entry.icon} size={12} className="shrink-0" />
      )}
      <span className="min-w-0 truncate">{entry.label}</span>
    </>
  )
}

// The parts a menu is drawn from: a dropdown's, or a right click's, which Radix gives the same shape.
export type MenuKit = Pick<typeof Dropdown, 'Item' | 'RadioItem' | 'RadioGroup' | 'ItemIndicator' | 'Sub' | 'SubTrigger' | 'SubContent' | 'Portal'>

function MenuItemRow({ kit, action, radio }: { kit: MenuKit; action: MenuAction; radio: boolean }) {
  return radio ? (
    <kit.RadioItem value={action.id} className={ITEM} onSelect={action.onSelect}>
      <MenuRow entry={action} />
      <kit.ItemIndicator className="ml-auto flex shrink-0 pl-2">
        <Icon name="check" size={14} className="text-accent" />
      </kit.ItemIndicator>
    </kit.RadioItem>
  ) : (
    <kit.Item className={action.icon === 'trash' ? `${ITEM} text-danger data-highlighted:text-danger` : ITEM} onSelect={action.onSelect}>
      <MenuRow entry={action} />
    </kit.Item>
  )
}

export function MenuSections({ kit, sections }: { kit: MenuKit; sections: MenuSection[] }) {
  return sections.map((section, index) => {
    const actions = section.actions.filter((entry): entry is MenuAction => !isBranch(entry))
    const radio = actions.some((action) => action.selected !== undefined)
    const rows = section.actions.map((entry) =>
      isBranch(entry) ? (
        <kit.Sub key={entry.id}>
          <kit.SubTrigger className={`${ITEM} data-[state=open]:bg-fg/6 data-[state=open]:text-fg`}>
            <MenuRow entry={entry} />
            <Icon name="chevron-right" size={12} className="ml-auto shrink-0 pl-1 text-fg/40" />
          </kit.SubTrigger>
          <kit.Portal>
            <kit.SubContent className={SURFACE} sideOffset={4} alignOffset={-2} collisionPadding={8} loop>
              <MenuSections kit={kit} sections={entry.sections} />
            </kit.SubContent>
          </kit.Portal>
        </kit.Sub>
      ) : (
        <MenuItemRow key={entry.id} kit={kit} action={entry} radio={radio} />
      ),
    )
    return (
      <div key={index} className="flex flex-col gap-px">
        {radio ? <kit.RadioGroup value={actions.find((action) => action.selected)?.id}>{rows}</kit.RadioGroup> : rows}
      </div>
    )
  })
}

interface MenuProps {
  label: string
  sections: MenuSection[]
  align?: 'start' | 'end'
  anchorClass?: string
  onOpen?: () => void // As it opens, for a menu that reads what it lists.
  children: ReactNode
}

export function Menu({ label, sections, align = 'start', anchorClass, onOpen, children }: MenuProps) {
  return (
    <Dropdown.Root onOpenChange={(open) => open && onOpen?.()}>
      <Dropdown.Trigger asChild>
        <button type="button" className={anchorClass} aria-label={label}>
          {children}
        </button>
      </Dropdown.Trigger>
      <Dropdown.Portal>
        <Dropdown.Content className={SURFACE} aria-labelledby={undefined} aria-label={label} align={align} sideOffset={4} collisionPadding={8} loop>
          <MenuSections kit={Dropdown} sections={sections} />
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  )
}
