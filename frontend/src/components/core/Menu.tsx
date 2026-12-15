'use client'

import * as Dropdown from '@radix-ui/react-dropdown-menu'
import type { ReactNode } from 'react'
import { Avatar } from '@/components/profile/Avatar'
import { Icon } from '@/components/icon/Icon'
import type { MenuAction, MenuBranch, MenuEntry, MenuSection } from '@/types/Menu'

const isBranch = (entry: MenuEntry): entry is MenuBranch => 'sections' in entry

const SURFACE =
  'z-50 flex min-w-40 max-w-80 origin-(--radix-dropdown-menu-content-transform-origin) flex-col gap-px rounded-sm border border-fg/10 bg-surface-raised p-inset text-xs text-fg shadow-lg shadow-black/30 outline-none data-[state=open]:animate-menu-in'

const ITEM =
  'flex cursor-default select-none items-center gap-[0.35rem] rounded-sm px-[0.35rem] py-[0.2rem] font-medium text-fg/78 outline-none data-highlighted:bg-fg/6 data-highlighted:text-fg'

function MenuRow({ entry }: { entry: Pick<MenuAction, 'label' | 'icon' | 'badge'> }) {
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

function MenuSections({ sections }: { sections: MenuSection[] }) {
  return sections.map((section, index) => (
    <div key={index} className="flex flex-col gap-px">
      {section.actions.map((entry) =>
        isBranch(entry) ? (
          <Dropdown.Sub key={entry.id}>
            <Dropdown.SubTrigger className={`${ITEM} data-[state=open]:bg-fg/6 data-[state=open]:text-fg`}>
              <MenuRow entry={entry} />
              <Icon name="chevron-right" size={12} className="ml-auto shrink-0 pl-1 text-fg/40" />
            </Dropdown.SubTrigger>
            <Dropdown.Portal>
              <Dropdown.SubContent className={SURFACE} sideOffset={4} alignOffset={-2} collisionPadding={8} loop>
                <MenuSections sections={entry.sections} />
              </Dropdown.SubContent>
            </Dropdown.Portal>
          </Dropdown.Sub>
        ) : (
          <Dropdown.Item key={entry.id} className={ITEM} onSelect={entry.onSelect}>
            <MenuRow entry={entry} />
          </Dropdown.Item>
        ),
      )}
    </div>
  ))
}

interface MenuProps {
  label: string
  sections: MenuSection[]
  align?: 'start' | 'end'
  anchorClass?: string
  children: ReactNode
}

export function Menu({ label, sections, align = 'start', anchorClass, children }: MenuProps) {
  return (
    <Dropdown.Root>
      <Dropdown.Trigger asChild>
        <button type="button" className={anchorClass} aria-label={label}>
          {children}
        </button>
      </Dropdown.Trigger>
      <Dropdown.Portal>
        <Dropdown.Content className={SURFACE} aria-labelledby={undefined} aria-label={label} align={align} sideOffset={4} collisionPadding={8} loop>
          <MenuSections sections={sections} />
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  )
}
