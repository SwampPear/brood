'use client'

import * as Context from '@radix-ui/react-context-menu'
import type { ReactNode } from 'react'
import { ITEM, MenuRow, SURFACE } from '@/components/core/Menu'
import type { MenuAction, MenuSection } from '@/types/Menu'

interface ContextMenuProps {
  label: string
  sections: MenuSection[]
  children: ReactNode // What the menu opens on, on a right click.
}

// A menu opened on its children by a right click, in the dropdown's look. Its actions are flat: a branch has no place in it yet.
export function ContextMenu({ label, sections, children }: ContextMenuProps) {
  return (
    <Context.Root>
      <Context.Trigger asChild>{children}</Context.Trigger>
      <Context.Portal>
        <Context.Content
          className={SURFACE.replace('--radix-dropdown-menu-content-transform-origin', '--radix-context-menu-content-transform-origin')}
          aria-label={label}
          collisionPadding={8}
          loop
        >
          {sections.map((section, index) => (
            <div key={index} className="flex flex-col gap-px">
              {section.actions
                .filter((entry): entry is MenuAction => 'onSelect' in entry)
                .map((action) => (
                  <Context.Item key={action.id} className={ITEM} onSelect={action.onSelect}>
                    <MenuRow entry={action} />
                  </Context.Item>
                ))}
            </div>
          ))}
        </Context.Content>
      </Context.Portal>
    </Context.Root>
  )
}
